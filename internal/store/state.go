package store

import (
	"sort"
	"time"

	"collation-sealer/internal/domain"
)

type diskState struct {
	Version      int                                 `json:"version"`
	Batches      map[string]*domain.CollationBatch   `json:"batches"`
	Idempotency  map[string]domain.IdempotencyRecord `json:"idempotency"`
	LastSequence int64                               `json:"last_sequence"`
	LastDigest   string                              `json:"last_digest"`
	UpdatedAt    time.Time                           `json:"updated_at"`
}

func newDiskState() diskState {
	return diskState{Version: 1, Batches: make(map[string]*domain.CollationBatch), Idempotency: make(map[string]domain.IdempotencyRecord)}
}

func cloneState(source diskState) (diskState, error) {
	copyState := newDiskState()
	copyState.LastSequence = source.LastSequence
	copyState.LastDigest = source.LastDigest
	copyState.UpdatedAt = source.UpdatedAt
	for id, batch := range source.Batches {
		clone, err := domain.CloneBatch(batch)
		if err != nil {
			return diskState{}, err
		}
		copyState.Batches[id] = clone
	}
	for id, record := range source.Idempotency {
		copyState.Idempotency[id] = record
	}
	return copyState, nil
}

func sortedBatches(source map[string]*domain.CollationBatch) ([]*domain.CollationBatch, error) {
	ids := make([]string, 0, len(source))
	for id := range source {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]*domain.CollationBatch, 0, len(ids))
	for _, id := range ids {
		clone, err := domain.CloneBatch(source[id])
		if err != nil {
			return nil, err
		}
		result = append(result, clone)
	}
	return result, nil
}
