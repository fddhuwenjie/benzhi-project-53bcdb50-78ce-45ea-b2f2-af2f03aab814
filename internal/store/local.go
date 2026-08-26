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
}

func cloneCommandResult(result domain.CommandResult) domain.CommandResult {
	clone := result
	switch data := result.Data.(type) {
	case *domain.CollationBatch:
		clone.Data = data
	case *domain.Discrepancy:
		clone.Data = data
	case *domain.SampleInspection:
		clone.Data = data
	}
	return clone
}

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
	result := cloneCommandResult(record.Result)
	return &result, nil
}

func (s *LocalStore) Commit(batch *domain.CollationBatch, requestID, commandHash, eventType string, payload any, result domain.CommandResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	next.Idempotency[requestID] = domain.IdempotencyRecord{RequestID: requestID, CommandHash: commandHash, Result: cloneCommandResult(result), RecordedAt: time.Now().UTC()}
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
	if err := writeJSONAtomic(s.statePath, next); err != nil {
		return err
	}
	if err := s.clearPending(); err != nil {
		return err
	}
	s.state = next
	s.events = append(s.events, event)
	return nil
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
