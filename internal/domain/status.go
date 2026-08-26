package domain

type BatchStatus string

const (
	StatusDraft         BatchStatus = "DRAFT"
	StatusTranscribing  BatchStatus = "TRANSCRIBING"
	StatusDisputeReview BatchStatus = "DISPUTE_REVIEW"
	StatusSampleCheck   BatchStatus = "SAMPLE_CHECK"
	StatusSealed        BatchStatus = "SEALED"
)

var transitions = map[BatchStatus]map[BatchStatus]bool{
	StatusDraft:         {StatusTranscribing: true},
	StatusTranscribing:  {StatusDisputeReview: true},
	StatusDisputeReview: {StatusSampleCheck: true},
	StatusSampleCheck:   {StatusDisputeReview: true, StatusSealed: true},
	StatusSealed:        {},
}

func CanTransition(from, to BatchStatus) bool {
	return transitions[from][to]
}

func (b *CollationBatch) Transition(to BatchStatus) error {
	if b.Status == StatusSealed {
		return ErrSealed
	}
	if !CanTransition(b.Status, to) {
		return NewError("invalid_transition", "不允许从当前状态迁移到目标状态", map[string]any{"from": b.Status, "to": to})
	}
	b.Status = to
	return nil
}
