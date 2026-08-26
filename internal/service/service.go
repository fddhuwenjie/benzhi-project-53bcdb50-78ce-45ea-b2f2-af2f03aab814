package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/store"
)

type Service struct {
	repo  store.Repository
	locks *lockRegistry
	now   func() time.Time
}

func New(repo store.Repository) *Service {
	return &Service{repo: repo, locks: newLockRegistry(), now: time.Now}
}

func commandHash(command any) (string, error) {
	data, err := json.Marshal(command)
	if err != nil {
		return "", fmt.Errorf("编码命令: %w", err)
	}
	return domain.DigestBytes(data), nil
}

func (s *Service) replay(meta domain.CommandMeta, command any) (*domain.CommandResult, string, error) {
	if err := domain.ValidateMeta(meta); err != nil {
		return nil, "", err
	}
	hash, err := commandHash(command)
	if err != nil {
		return nil, "", err
	}
	result, err := s.repo.LookupRequest(meta.RequestID, hash)
	return result, hash, err
}

func (s *Service) loadMutable(batchID string, meta domain.CommandMeta) (*domain.CollationBatch, error) {
	if strings.TrimSpace(batchID) == "" {
		return nil, domain.Invalid("batch_id", "批次标识不能为空")
	}
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return nil, err
	}
	if err := batch.ValidateMutable(meta.ExpectedRevision); err != nil {
		return nil, err
	}
	return batch, nil
}

func resultFor(batch *domain.CollationBatch, data any) domain.CommandResult {
	return domain.CommandResult{BatchID: batch.ID, Revision: batch.Revision, Status: batch.Status, Data: data}
}

func increment(batch *domain.CollationBatch) { batch.Revision++ }

func (s *Service) GetBatch(id string) (*domain.CollationBatch, error) {
	batch, err := s.repo.GetBatch(id)
	if err != nil {
		var domainErr *domain.Error
		if errors.As(err, &domainErr) {
			return nil, err
		}
		return nil, fmt.Errorf("读取批次: %v", err)
	}
	return batch, nil
}

func (s *Service) ListBatches() ([]*domain.CollationBatch, error) {
	batches, err := s.repo.ListBatches()
	if err != nil {
		return nil, fmt.Errorf("列出批次: %v", err)
	}
	return batches, nil
}

func (s *Service) Evidence(id string) (*domain.EvidencePackage, error) {
	batch, err := s.repo.GetBatch(id)
	if err != nil {
		var domainErr *domain.Error
		if errors.As(err, &domainErr) {
			return nil, err
		}
		return nil, fmt.Errorf("读取证据批次: %v", err)
	}
	if batch.Status != domain.StatusSealed || batch.Manifest == nil {
		return nil, domain.Conflict("not_sealed", "批次尚未封存，不能读取证据包")
	}
	events, err := s.repo.AuditForBatch(id)
	if err != nil {
		return nil, fmt.Errorf("读取证据审计链: %v", err)
	}
	return &domain.EvidencePackage{Batch: batch, Manifest: batch.Manifest, AuditEvents: events}, nil
}

func (s *Service) Audit(id string) ([]domain.AuditEvent, error) {
	if _, err := s.repo.GetBatch(id); err != nil {
		var domainErr *domain.Error
		if errors.As(err, &domainErr) {
			return nil, err
		}
		return nil, fmt.Errorf("读取审计批次: %v", err)
	}
	events, err := s.repo.AuditForBatch(id)
	if err != nil {
		return nil, fmt.Errorf("读取批次审计链: %v", err)
	}
	return events, nil
}

func (s *Service) Ready() error {
	if err := s.repo.Verify(); err != nil {
		return fmt.Errorf("验证仓库: %v", err)
	}
	return nil
}
