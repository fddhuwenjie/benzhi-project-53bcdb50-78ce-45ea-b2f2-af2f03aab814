package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"collation-sealer/internal/domain"
)

type LocalStore struct {
	mu              sync.RWMutex
	dir             string
	statePath       string
	auditPath       string
	transactionPath string
	state           diskState
	events          []domain.AuditEvent
	poisoned        bool
	poisonCause     error
}

// ErrStorePoisoned 报告存储实例在提交过程中遇到不可恢复的故障：
// 审计事件已落盘，但仓库快照替换失败。内存状态可能与磁盘不一致，
// 因此实例拒绝继续写入，直至进程重启并完成待提交事务恢复。
var ErrStorePoisoned = errors.New("store poisoned: commit failed after audit append, restart required")

func Open(dir string) (*LocalStore, error) {
	if dir == "" {
		return nil, fmt.Errorf("数据目录不能为空")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建数据目录: %w", err)
	}
	s := &LocalStore{
		dir: dir, statePath: filepath.Join(dir, "repository.json"),
		auditPath: filepath.Join(dir, "audit.jsonl"), transactionPath: filepath.Join(dir, "pending-transaction.json"),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	if err := s.recoverPending(); err != nil {
		return nil, fmt.Errorf("恢复未完成事务: %w", err)
	}
	if err := s.Verify(); err != nil {
		return nil, fmt.Errorf("持久化完整性校验失败: %w", err)
	}
	return s, nil
}

func (s *LocalStore) load() error {
	data, err := os.ReadFile(s.statePath)
	if errors.Is(err, os.ErrNotExist) {
		s.state = newDiskState()
		if err := writeJSONAtomic(s.statePath, s.state); err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("读取仓库快照: %w", err)
	} else if err := json.Unmarshal(data, &s.state); err != nil {
		return fmt.Errorf("解析仓库快照: %w", err)
	}
	if s.state.Version != 1 {
		return fmt.Errorf("不支持的仓库版本 %d", s.state.Version)
	}
	if s.state.Batches == nil {
		s.state.Batches = make(map[string]*domain.CollationBatch)
	}
	if s.state.Idempotency == nil {
		s.state.Idempotency = make(map[string]domain.IdempotencyRecord)
	}
	events, err := readEvents(s.auditPath)
	if err != nil {
		return err
	}
	s.events = events
	return nil
}

func (s *LocalStore) GetBatch(id string) (*domain.CollationBatch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	batch := s.state.Batches[id]
	if batch == nil {
		return nil, domain.ErrNotFound
	}
	return domain.CloneBatch(batch)
}

func (s *LocalStore) ListBatches() ([]*domain.CollationBatch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return sortedBatches(s.state.Batches)
}

func (s *LocalStore) LookupRequest(requestID, commandHash string) (*domain.CommandResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.state.Idempotency[requestID]
	if !ok {
		return nil, nil
	}
	if record.CommandHash != commandHash {
		return nil, domain.Conflict("request_id_reused", "request_id 已用于不同命令")
	}
	result := record.Result
	return &result, nil
}

func (s *LocalStore) Commit(batch *domain.CollationBatch, requestID, commandHash, eventType string, payload any, result domain.CommandResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.poisoned {
		return fmt.Errorf("%w: %v", ErrStorePoisoned, s.poisonCause)
	}
	if record, ok := s.state.Idempotency[requestID]; ok {
		if record.CommandHash != commandHash {
			return domain.Conflict("request_id_reused", "request_id 已用于不同命令")
		}
		return nil
	}
	current := s.state.Batches[batch.ID]
	if current == nil {
		if batch.Revision != 1 {
			return fmt.Errorf("新批次首个修订必须为 1")
		}
	} else if batch.Revision != current.Revision+1 {
		return domain.RevisionConflict(batch.Revision-1, current.Revision)
	}
	next, err := cloneState(s.state)
	if err != nil {
		return err
	}
	clone, err := domain.CloneBatch(batch)
	if err != nil {
		return err
	}
	next.Batches[batch.ID] = clone
	next.Idempotency[requestID] = domain.IdempotencyRecord{RequestID: requestID, CommandHash: commandHash, Result: result, RecordedAt: time.Now().UTC()}
	event, err := makeEvent(s.state, batch, requestID, eventType, payload)
	if err != nil {
		return err
	}
	next.LastSequence = event.Sequence
	next.LastDigest = event.EventDigest
	next.UpdatedAt = time.Now().UTC()
	if err := s.writePending(next, event); err != nil {
		return err
	}
	if err := appendEvent(s.auditPath, event); err != nil {
		return err
	}
	// 从此处起审计事件已经落盘。若仓库快照原子替换或后续步骤失败，
	// 内存状态将落后于磁盘审计链。后续命令绝不能在陈旧序号上成功，
	// 否则重启时将因审计序号重复而无法通过完整性校验。因此一旦在此
	// 之后发生任何失败，即将实例标记为中毒：拒绝继续写入并暴露不可
	// 用状态，促使进程重启并借助待提交事务恢复到与磁盘一致的状态。
	if err := writeJSONAtomic(s.statePath, next); err != nil {
		s.poison(ErrStorePoisoned, err)
		return fmt.Errorf("%w: %v", ErrStorePoisoned, err)
	}
	if err := s.clearPending(); err != nil {
		s.poison(ErrStorePoisoned, err)
		return fmt.Errorf("%w: %v", ErrStorePoisoned, err)
	}
	s.state = next
	s.events = append(s.events, event)
	return nil
}

// poison 将存储实例标记为不可用，使后续提交与完整性校验立即失败。
// 这避免了在审计事件已落盘但仓库快照未替换时，内存状态落后于磁盘
// 而仍然接受写入，从而产生重复审计序号。
func (s *LocalStore) poison(cause error, detail error) {
	s.poisoned = true
	s.poisonCause = detail
	_ = cause
}

func (s *LocalStore) AuditForBatch(batchID string) ([]domain.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.AuditEvent, 0)
	for _, event := range s.events {
		if event.BatchID == batchID {
			result = append(result, event)
		}
	}
	return result, nil
}
