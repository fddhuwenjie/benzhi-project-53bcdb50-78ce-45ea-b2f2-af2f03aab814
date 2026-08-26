package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"collation-sealer/internal/domain"
)

func makeEvent(state diskState, batch *domain.CollationBatch, requestID, eventType string, payload any) (domain.AuditEvent, error) {
	payloadDigest, err := domain.DigestValue(payload)
	if err != nil {
		return domain.AuditEvent{}, fmt.Errorf("计算事件载荷摘要: %w", err)
	}
	event := domain.AuditEvent{
		Sequence: state.LastSequence + 1, BatchID: batch.ID, RequestID: requestID,
		EventType: eventType, Revision: batch.Revision, PayloadDigest: payloadDigest,
		PreviousDigest: state.LastDigest, OccurredAt: time.Now().UTC(),
	}
	event.EventDigest = domain.EventDigest(event)
	return event, nil
}

func appendEvent(path string, event domain.AuditEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("编码审计事件: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("打开审计链: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("追加审计事件: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("同步审计链: %w", err)
	}
	return nil
}

func readEvents(path string) ([]domain.AuditEvent, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("打开审计链: %w", err)
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	var events []domain.AuditEvent
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			var event domain.AuditEvent
			if err := json.Unmarshal(line, &event); err != nil {
				return nil, fmt.Errorf("解析审计事件 %d: %w", len(events)+1, err)
			}
			events = append(events, event)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("读取审计链: %w", readErr)
		}
	}
	return events, nil
}

func verifyEvents(events []domain.AuditEvent) error {
	previous := ""
	batchRevision := make(map[string]int64)
	for i, event := range events {
		sequence := int64(i + 1)
		if event.Sequence != sequence {
			return fmt.Errorf("审计事件序号不连续: 期望 %d，得到 %d", sequence, event.Sequence)
		}
		if event.PreviousDigest != previous {
			return fmt.Errorf("审计事件 %d 的前序摘要不匹配", sequence)
		}
		if domain.EventDigest(event) != event.EventDigest {
			return fmt.Errorf("审计事件 %d 摘要校验失败", sequence)
		}
		if event.Revision != batchRevision[event.BatchID]+1 {
			return fmt.Errorf("批次 %s 的审计修订不连续", event.BatchID)
		}
		batchRevision[event.BatchID] = event.Revision
		previous = event.EventDigest
	}
	return nil
}
