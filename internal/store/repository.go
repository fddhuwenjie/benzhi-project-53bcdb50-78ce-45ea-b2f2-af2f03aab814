package store

import "collation-sealer/internal/domain"

type Repository interface {
	GetBatch(id string) (*domain.CollationBatch, error)
	ListBatches() ([]*domain.CollationBatch, error)
	LookupRequest(requestID, commandHash string) (*domain.CommandResult, error)
	Commit(batch *domain.CollationBatch, requestID, commandHash, eventType string, payload any, result domain.CommandResult) error
	AuditForBatch(batchID string) ([]domain.AuditEvent, error)
	Verify() error
}
