package store

import (
	"fmt"

	"collation-sealer/internal/domain"
)

func (s *LocalStore) Verify() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.poisoned {
		return fmt.Errorf("%w: %v", ErrStorePoisoned, s.poisonCause)
	}
	if err := verifyEvents(s.events); err != nil {
		return err
	}
	if int64(len(s.events)) != s.state.LastSequence {
		return fmt.Errorf("快照与审计链的末尾序号不一致")
	}
	lastDigest := ""
	if len(s.events) > 0 {
		lastDigest = s.events[len(s.events)-1].EventDigest
	}
	if lastDigest != s.state.LastDigest {
		return fmt.Errorf("快照与审计链的末尾摘要不一致")
	}
	lastRevision := make(map[string]int64)
	for _, event := range s.events {
		lastRevision[event.BatchID] = event.Revision
	}
	for id, batch := range s.state.Batches {
		if batch.ID != id {
			return fmt.Errorf("快照批次键与批次标识不一致")
		}
		if lastRevision[id] != batch.Revision {
			return fmt.Errorf("批次 %s 的快照修订与审计链不一致", id)
		}
		if batch.Status == domain.StatusSealed {
			if batch.Manifest == nil || batch.SealedAt == nil {
				return fmt.Errorf("封存批次 %s 缺少清单或封存时间", id)
			}
			if batch.Manifest.Revision != batch.Revision {
				return fmt.Errorf("封存批次 %s 的清单修订不匹配", id)
			}
		}
	}
	for requestID, record := range s.state.Idempotency {
		if requestID == "" || record.RequestID != requestID || record.CommandHash == "" {
			return fmt.Errorf("幂等索引记录无效")
		}
		if s.state.Batches[record.Result.BatchID] == nil {
			return fmt.Errorf("幂等记录引用不存在的批次")
		}
	}
	return nil
}
