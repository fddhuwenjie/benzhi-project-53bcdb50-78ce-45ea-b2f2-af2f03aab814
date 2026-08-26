package service

import (
	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

func (s *Service) Inspect(command InspectCommand) (domain.CommandResult, error) {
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
	passed, err := workflow.RecordInspection(batch, command.Inspector, command.Results, s.now())
	if err != nil {
		return domain.CommandResult{}, err
	}
	if !passed {
		if err := batch.Transition(domain.StatusDisputeReview); err != nil {
			return domain.CommandResult{}, err
		}
	}
	increment(batch)
	result := resultFor(batch, batch.Inspection)
	event := "INSPECTION_PASSED"
	if !passed {
		event = "INSPECTION_FAILED"
	}
	if err := s.repo.Commit(batch, command.RequestID, hash, event, command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}

func (s *Service) CloseDefect(command CloseDefectCommand) (domain.CommandResult, error) {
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
	if err := workflow.CloseDefect(batch, command.DefectID, command.Resolution); err != nil {
		return domain.CommandResult{}, err
	}
	increment(batch)
	result := resultFor(batch, batch.Inspection)
	if err := s.repo.Commit(batch, command.RequestID, hash, "DEFECT_CLOSED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}

func (s *Service) BeginReinspection(command BeginReinspectionCommand) (domain.CommandResult, error) {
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
	if err := workflow.BeginReinspection(batch); err != nil {
		return domain.CommandResult{}, err
	}
	candidate, err := workflow.BuildCandidate(batch)
	if err != nil {
		return domain.CommandResult{}, err
	}
	batch.CandidatePages = candidate
	if batch.Inspection != nil {
		batch.InspectionRounds = append(batch.InspectionRounds, *batch.Inspection)
	}
	inspection, err := workflow.NewInspection(batch)
	if err != nil {
		return domain.CommandResult{}, err
	}
	batch.Inspection = inspection
	if err := batch.Transition(domain.StatusSampleCheck); err != nil {
		return domain.CommandResult{}, err
	}
	increment(batch)
	result := resultFor(batch, batch.Inspection)
	if err := s.repo.Commit(batch, command.RequestID, hash, "REINSPECTION_STARTED", command, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}
