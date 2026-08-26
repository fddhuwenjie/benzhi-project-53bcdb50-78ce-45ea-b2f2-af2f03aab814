package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"collation-sealer/internal/domain"
)

type pendingTransaction struct {
	Version int               `json:"version"`
	State   diskState         `json:"state"`
	Event   domain.AuditEvent `json:"event"`
}

func (s *LocalStore) writePending(next diskState, event domain.AuditEvent) error {
	transaction := pendingTransaction{Version: 1, State: next, Event: event}
	if err := writeJSONAtomic(s.transactionPath, transaction); err != nil {
		return fmt.Errorf("写入待提交事务: %w", err)
	}
	return nil
}

func (s *LocalStore) clearPending() error {
	err := os.Remove(s.transactionPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("删除待提交事务: %w", err)
	}
	dir, err := os.Open(filepath.Dir(s.transactionPath))
	if err != nil {
		return fmt.Errorf("打开事务目录: %w", err)
	}
	defer dir.Close()
	if err := dir.Sync(); err != nil {
		return fmt.Errorf("同步事务目录: %w", err)
	}
	return nil
}

func (s *LocalStore) recoverPending() error {
	data, err := os.ReadFile(s.transactionPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("读取待提交事务: %w", err)
	}
	var transaction pendingTransaction
	if err := json.Unmarshal(data, &transaction); err != nil {
		return fmt.Errorf("解析待提交事务: %w", err)
	}
	if transaction.Version != 1 {
		return fmt.Errorf("不支持的待提交事务版本 %d", transaction.Version)
	}
	if err := validatePending(s.state, transaction); err != nil {
		return err
	}
	eventPresent := false
	if len(s.events) > 0 && s.events[len(s.events)-1].EventDigest == transaction.Event.EventDigest {
		eventPresent = true
	}
	if !eventPresent {
		if int64(len(s.events))+1 != transaction.Event.Sequence {
			return fmt.Errorf("待提交事务无法衔接当前审计链")
		}
		if err := appendEvent(s.auditPath, transaction.Event); err != nil {
			return fmt.Errorf("恢复事务审计事件: %w", err)
		}
		s.events = append(s.events, transaction.Event)
	}
	if s.state.LastSequence < transaction.State.LastSequence {
		if err := writeJSONAtomic(s.statePath, transaction.State); err != nil {
			return fmt.Errorf("恢复事务快照: %w", err)
		}
		s.state = transaction.State
	}
	if err := s.clearPending(); err != nil {
		return err
	}
	return nil
}

func validatePending(current diskState, transaction pendingTransaction) error {
	event := transaction.Event
	if event.EventDigest == "" || domain.EventDigest(event) != event.EventDigest {
		return fmt.Errorf("待提交事务的事件摘要无效")
	}
	if transaction.State.LastSequence != event.Sequence || transaction.State.LastDigest != event.EventDigest {
		return fmt.Errorf("待提交事务的快照末尾与事件不一致")
	}
	if current.LastSequence > event.Sequence {
		return fmt.Errorf("待提交事务落后于当前快照")
	}
	if current.LastSequence+1 < event.Sequence {
		return fmt.Errorf("待提交事务与当前快照之间存在序号空洞")
	}
	batch := transaction.State.Batches[event.BatchID]
	if batch == nil || batch.Revision != event.Revision {
		return fmt.Errorf("待提交事务缺少对应批次修订")
	}
	record := transaction.State.Idempotency[event.RequestID]
	if record.RequestID == "" || record.Result.BatchID != event.BatchID || record.Result.Revision != event.Revision {
		return fmt.Errorf("待提交事务缺少对应幂等结果")
	}
	return nil
}
