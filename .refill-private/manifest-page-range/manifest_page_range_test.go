package manifest_page_range

import (
	"testing"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
)

type repository struct{ batch *domain.CollationBatch }

func (r *repository) GetBatch(string) (*domain.CollationBatch, error) {
	return domain.CloneBatch(r.batch)
}
func (r *repository) ListBatches() ([]*domain.CollationBatch, error) {
	return []*domain.CollationBatch{r.batch}, nil
}
func (r *repository) LookupRequest(string, string) (*domain.CommandResult, error) { return nil, nil }
func (r *repository) Commit(*domain.CollationBatch, string, string, string, any, domain.CommandResult) error {
	return nil
}
func (r *repository) AuditForBatch(string) ([]domain.AuditEvent, error) { return nil, nil }
func (r *repository) Verify() error                                     { return nil }

// TestSealRejectsCandidateOutsidePageRange reproduces sealing a state whose
// candidate map contains an out-of-range page. BuildManifest truncates the
// sorted keys to the configured count, so Service.Seal silently drops page 3
// and marks the batch SEALED.
func TestSealRejectsCandidateOutsidePageRange(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	line := domain.TextLine{LineNo: 1, Text: "正文"}
	transcriptions := map[int]map[string]domain.TranscriptionPage{}
	for page := 1; page <= 2; page++ {
		transcriptions[page] = map[string]domain.TranscriptionPage{
			"A": {BatchID: "B-range", PageNo: page, Slot: "A", Submitter: "甲", Lines: []domain.TextLine{line}},
			"B": {BatchID: "B-range", PageNo: page, Slot: "B", Submitter: "乙", Lines: []domain.TextLine{line}},
		}
	}
	verified := now
	batch := &domain.CollationBatch{
		ID: "B-range", Title: "书", EditionNote: "本", PageStart: 1, PageEnd: 2,
		Owner: "负责人", Status: domain.StatusSampleCheck, Revision: 3,
		Transcriptions: transcriptions, Discrepancies: []domain.Discrepancy{},
		CandidatePages: map[int][]domain.TextLine{1: {line}, 2: {line}, 3: {line}},
		Inspection:     &domain.SampleInspection{BatchID: "B-range", Round: 1, SeedDigest: "0123456789abcdef", Result: "PASSED", VerifiedAt: &verified},
	}
	svc := service.New(&repository{batch: batch})
	_, err := svc.Seal(service.SealCommand{CommandMeta: domain.CommandMeta{RequestID: "seal-1", ExpectedRevision: 3}, BatchID: "B-range", SignedBy: "负责人"})
	if err == nil {
		t.Fatal("expected sealing to reject candidate page outside configured range")
	}
}
