package repository_error_chain_loss_test

import (
	"errors"
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
)

var errStorageUnavailable = errors.New("private sentinel: storage unavailable")

type failingRepository struct {
	batch     *domain.CollationBatch
	getErr    error
	listErr   error
	auditErr  error
	verifyErr error
}

func (r *failingRepository) GetBatch(string) (*domain.CollationBatch, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.batch, nil
}

func (r *failingRepository) ListBatches() ([]*domain.CollationBatch, error) {
	return nil, r.listErr
}

func (r *failingRepository) LookupRequest(string, string) (*domain.CommandResult, error) {
	return nil, nil
}

func (r *failingRepository) Commit(*domain.CollationBatch, string, string, string, any, domain.CommandResult) error {
	return nil
}

func (r *failingRepository) AuditForBatch(string) ([]domain.AuditEvent, error) {
	return nil, r.auditErr
}

func (r *failingRepository) Verify() error { return r.verifyErr }

func requireCause(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, errStorageUnavailable) {
		t.Errorf("服务层错误链丢失：errors.Is(%v, sentinel) = false", err)
	}
}

func TestRepositoryErrorsRemainDiscoverable(t *testing.T) {
	sealed := &domain.CollationBatch{
		ID: "B-ERROR-CHAIN", Status: domain.StatusSealed,
		Manifest: &domain.SealManifest{},
	}

	t.Run("GetBatch", func(t *testing.T) {
		_, err := service.New(&failingRepository{getErr: errStorageUnavailable}).GetBatch("B-ERROR-CHAIN")
		requireCause(t, err)
	})
	t.Run("ListBatches", func(t *testing.T) {
		_, err := service.New(&failingRepository{listErr: errStorageUnavailable}).ListBatches()
		requireCause(t, err)
	})
	t.Run("EvidenceGetBatch", func(t *testing.T) {
		_, err := service.New(&failingRepository{getErr: errStorageUnavailable}).Evidence("B-ERROR-CHAIN")
		requireCause(t, err)
	})
	t.Run("EvidenceAudit", func(t *testing.T) {
		_, err := service.New(&failingRepository{batch: sealed, auditErr: errStorageUnavailable}).Evidence("B-ERROR-CHAIN")
		requireCause(t, err)
	})
	t.Run("AuditGetBatch", func(t *testing.T) {
		_, err := service.New(&failingRepository{getErr: errStorageUnavailable}).Audit("B-ERROR-CHAIN")
		requireCause(t, err)
	})
	t.Run("AuditEvents", func(t *testing.T) {
		_, err := service.New(&failingRepository{batch: sealed, auditErr: errStorageUnavailable}).Audit("B-ERROR-CHAIN")
		requireCause(t, err)
	})
	t.Run("Ready", func(t *testing.T) {
		err := service.New(&failingRepository{verifyErr: errStorageUnavailable}).Ready()
		requireCause(t, err)
	})
}
