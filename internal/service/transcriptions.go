package service

import (
	"context"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

func (s *Service) SubmitTranscription(command SubmitTranscriptionCommand) (domain.CommandResult, error) {
	return s.SubmitTranscriptionContext(context.Background(), command)
}

func (s *Service) SubmitTranscriptionContext(ctx context.Context, command SubmitTranscriptionCommand) (domain.CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.CommandResult{}, err
	}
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
	if batch.Status != domain.StatusTranscribing {
		return domain.CommandResult{}, domain.Conflict("wrong_status", "批次不在双录阶段")
	}
	if err := batch.ValidatePage(command.PageNo); err != nil {
		return domain.CommandResult{}, err
	}
	page := domain.TranscriptionPage{BatchID: batch.ID, PageNo: command.PageNo, Slot: command.Slot, Submitter: command.Submitter, Lines: command.Lines}
	if err := domain.ValidateTranscription(page); err != nil {
		return domain.CommandResult{}, err
	}
	if batch.Transcriptions[command.PageNo] == nil {
		batch.Transcriptions[command.PageNo] = make(map[string]domain.TranscriptionPage)
	}
	if _, exists := batch.Transcriptions[command.PageNo][command.Slot]; exists {
		return domain.CommandResult{}, domain.Conflict("transcription_exists", "该页录文槽位已经提交")
	}
	other := "A"
	if command.Slot == "A" {
		other = "B"
	}
	if existing, ok := batch.Transcriptions[command.PageNo][other]; ok && existing.Submitter == command.Submitter {
		return domain.CommandResult{}, domain.Conflict("submitter_not_independent", "同页两份录文必须由不同录入者提交")
	}
	page.ContentHash, err = domain.TranscriptionDigest(page.PageNo, page.Slot, page.Submitter, page.Lines)
	if err != nil {
		return domain.CommandResult{}, err
	}
	page.Lines = domain.CanonicalLines(page.Lines)
	page.SubmittedAt = s.now().UTC().Truncate(time.Microsecond)
	batch.Transcriptions[command.PageNo][command.Slot] = page
	completed := batch.DoubleEntryComplete()
	if completed {
		batch.Discrepancies, err = workflow.GenerateDiscrepancies(batch)
		if err != nil {
			return domain.CommandResult{}, err
		}
		if err := batch.Transition(domain.StatusDisputeReview); err != nil {
			return domain.CommandResult{}, err
		}
	}
	increment(batch)
	data := map[string]any{"transcription": page, "double_entry_complete": completed, "discrepancy_count": len(batch.Discrepancies), "coverage": workflow.Coverage(batch)}
	result := resultFor(batch, data)
	if err := s.repo.Commit(batch, command.RequestID, hash, "TRANSCRIPTION_SUBMITTED", data, result); err != nil {
		return domain.CommandResult{}, err
	}
	return result, nil
}
