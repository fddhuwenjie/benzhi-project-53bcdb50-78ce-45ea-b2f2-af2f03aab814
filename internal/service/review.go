package service

import (
	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

func (s *Service) AddOpinion(command AddOpinionCommand) (domain.CommandResult, error) {
	return s.mutateOpinion(command)
}

func (s *Service) mutateOpinion(command AddOpinionCommand) (domain.CommandResult, error) {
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
	if err := workflow.AddOpinion(batch, command.DiscrepancyID, command.Expert, command.Adopt, command.Evidence, command.Confidence, s.now()); err != nil {
		return domain.CommandResult{}, err
	}
	increment(batch)
	result := resultFor(batch, findDiscrepancy(batch, command.DiscrepancyID))
	if err := s.repo.Commit(batch, command.RequestID, hash, "OPINION_ADDED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}

func (s *Service) Decide(command DecideCommand) (domain.CommandResult, error) {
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
	if err := workflow.Decide(batch, command.DiscrepancyID, command.Decision, command.Reason); err != nil {
		return domain.CommandResult{}, err
	}
	if batch.DecisionsComplete() && (batch.Inspection == nil || batch.Inspection.Result != "FAILED") {
		if err := prepareSample(batch); err != nil {
			return domain.CommandResult{}, err
		}
	}
	increment(batch)
	result := resultFor(batch, findDiscrepancy(batch, command.DiscrepancyID))
	if err := s.repo.Commit(batch, command.RequestID, hash, "DISCREPANCY_DECIDED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}

func (s *Service) PrepareSample(command PrepareSampleCommand) (domain.CommandResult, error) {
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
	if batch.Status != domain.StatusDisputeReview {
		return domain.CommandResult{}, domain.Conflict("wrong_status", "批次不在差异复核阶段")
	}
	if err := prepareSample(batch); err != nil {
		return domain.CommandResult{}, err
	}
	increment(batch)
	result := resultFor(batch, batch.Inspection)
	if err := s.repo.Commit(batch, command.RequestID, hash, "SAMPLE_PREPARED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}

func prepareSample(batch *domain.CollationBatch) error {
	candidate, err := workflow.BuildCandidate(batch)
	if err != nil {
		return err
	}
	batch.CandidatePages = candidate
	inspection, err := workflow.NewInspection(batch)
	if err != nil {
		return err
	}
	batch.Inspection = inspection
	return batch.Transition(domain.StatusSampleCheck)
}

func findDiscrepancy(batch *domain.CollationBatch, id string) *domain.Discrepancy {
	for i := range batch.Discrepancies {
		if batch.Discrepancies[i].ID == id {
			return &batch.Discrepancies[i]
		}
	}
	return nil
}
