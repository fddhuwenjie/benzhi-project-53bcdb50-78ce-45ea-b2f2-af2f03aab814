package service

import (
	"strings"

	"collation-sealer/internal/domain"
)

func (s *Service) CreateBatch(command CreateBatchCommand) (domain.CommandResult, error) {
	replayed, hash, err := s.replay(command.CommandMeta, command)
	if err != nil {
		return domain.CommandResult{}, err
	}
	if replayed != nil {
		return *replayed, nil
	}
	id := strings.TrimSpace(command.ID)
	if id == "" {
		id = "B-" + domain.DigestBytes([]byte(command.RequestID + "\n" + command.Title))[:16]
	}
	unlock := s.locks.lock(id)
	defer unlock()
	if replayed, err = s.repo.LookupRequest(command.RequestID, hash); err != nil {
		return domain.CommandResult{}, err
	} else if replayed != nil {
		return *replayed, nil
	}
	if _, err := s.repo.GetBatch(id); err == nil {
		return domain.CommandResult{}, domain.Conflict("batch_exists", "批次标识已经存在")
	} else if err != domain.ErrNotFound {
		return domain.CommandResult{}, err
	}
	if command.ExpectedRevision != 0 {
		return domain.CommandResult{}, domain.RevisionConflict(command.ExpectedRevision, 0)
	}
	batch, err := domain.NewBatch(id, command.Title, command.EditionNote, command.PageStart, command.PageEnd, command.Owner)
	if err != nil {
		return domain.CommandResult{}, err
	}
	batch.CreatedAt = s.now().UTC()
	if err := batch.Transition(domain.StatusTranscribing); err != nil {
		return domain.CommandResult{}, err
	}
	batch.Revision = 1
	result := resultFor(batch, batch)
	if err := s.repo.Commit(batch, command.RequestID, hash, "BATCH_CREATED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}
