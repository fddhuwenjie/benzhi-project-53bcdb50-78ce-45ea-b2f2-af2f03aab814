package service

import (
	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

func (s *Service) Seal(command SealCommand) (domain.CommandResult, error) {
	replayed, hash, err := s.replay(command.CommandMeta, command)
	if err != nil {
		return domain.CommandResult{}, err
	}
	if replayed != nil {
		return *replayed, nil
	}
	unlock := s.locks.lock(command.BatchID)
	defer unlock()
	if replayed, err = s.repo.LookupRequest(command.RequestID, hash); err != nil {
		return domain.CommandResult{}, err
	} else if replayed != nil {
		return *replayed, nil
	}
	batch, err := s.loadMutable(command.BatchID, command.CommandMeta)
	if err != nil {
		return domain.CommandResult{}, err
	}
	manifest, err := workflow.BuildManifest(batch, command.SignedBy, s.now())
	if err != nil {
		return domain.CommandResult{}, err
	}
	if err := batch.Transition(domain.StatusSealed); err != nil {
		return domain.CommandResult{}, err
	}
	increment(batch)
	sealedAt := manifest.SealedAt
	batch.SealedAt = &sealedAt
	batch.Manifest = manifest
	result := resultFor(batch, manifest)
	if err := s.repo.Commit(batch, command.RequestID, hash, "BATCH_SEALED", manifest, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}
