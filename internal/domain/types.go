package domain

import "time"

type CollationBatch struct {
	ID               string                               `json:"id"`
	Title            string                               `json:"title"`
	EditionNote      string                               `json:"edition_note"`
	PageStart        int                                  `json:"page_start"`
	PageEnd          int                                  `json:"page_end"`
	Owner            string                               `json:"owner"`
	Status           BatchStatus                          `json:"status"`
	Revision         int64                                `json:"revision"`
	CreatedAt        time.Time                            `json:"created_at"`
	SealedAt         *time.Time                           `json:"sealed_at,omitempty"`
	Transcriptions   map[int]map[string]TranscriptionPage `json:"transcriptions"`
	Discrepancies    []Discrepancy                        `json:"discrepancies"`
	CandidatePages   map[int][]TextLine                   `json:"candidate_pages,omitempty"`
	Inspection       *SampleInspection                    `json:"inspection,omitempty"`
	InspectionRounds []SampleInspection                   `json:"inspection_rounds,omitempty"`
	Manifest         *SealManifest                        `json:"manifest,omitempty"`
}

type TextLine struct {
	LineNo int    `json:"line_no"`
	Text   string `json:"text"`
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
}

type TranscriptionPage struct {
	BatchID     string     `json:"batch_id"`
	PageNo      int        `json:"page_no"`
	Slot        string     `json:"slot"`
	Submitter   string     `json:"submitter"`
	Lines       []TextLine `json:"lines"`
	ContentHash string     `json:"content_hash"`
	SubmittedAt time.Time  `json:"submitted_at"`
}

type ExpertOpinion struct {
	Expert      string    `json:"expert"`
	Adopt       string    `json:"adopt"`
	Evidence    string    `json:"evidence"`
	Confidence  float64   `json:"confidence"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type Discrepancy struct {
	ID             string          `json:"id"`
	BatchID        string          `json:"batch_id"`
	PageNo         int             `json:"page_no"`
	LineNo         int             `json:"line_no"`
	CharStart      int             `json:"char_start"`
	CharEnd        int             `json:"char_end"`
	X              int             `json:"x,omitempty"`
	Y              int             `json:"y,omitempty"`
	LeftReading    string          `json:"left_reading"`
	RightReading   string          `json:"right_reading"`
	Context        string          `json:"context"`
	Opinions       []ExpertOpinion `json:"opinions"`
	Decision       string          `json:"decision,omitempty"`
	DecisionReason string          `json:"decision_reason,omitempty"`
	Status         string          `json:"status"`
}

type SamplePoint struct {
	ID       string `json:"id"`
	PageNo   int    `json:"page_no"`
	LineNo   int    `json:"line_no"`
	Expected string `json:"expected"`
}

type InspectionFinding struct {
	PointID    string `json:"point_id"`
	Passed     bool   `json:"passed"`
	Note       string `json:"note,omitempty"`
	DefectID   string `json:"defect_id,omitempty"`
	Closed     bool   `json:"closed"`
	Resolution string `json:"resolution,omitempty"`
}

type SampleInspection struct {
	BatchID      string              `json:"batch_id"`
	Round        int                 `json:"round"`
	SeedDigest   string              `json:"seed_digest"`
	SamplePoints []SamplePoint       `json:"sample_points"`
	Findings     []InspectionFinding `json:"findings,omitempty"`
	Result       string              `json:"result"`
	Inspector    string              `json:"inspector,omitempty"`
	VerifiedAt   *time.Time          `json:"verified_at,omitempty"`
}

type CoverageSlot struct {
	Present     bool   `json:"present"`
	Submitter   string `json:"submitter,omitempty"`
	LineCount   int    `json:"line_count"`
	ContentHash string `json:"content_hash,omitempty"`
}

type CoveragePage struct {
	PageNo       int                     `json:"page_no"`
	Slots        map[string]CoverageSlot `json:"slots"`
	MissingSlots []string                `json:"missing_slots,omitempty"`
	Errors       []string                `json:"errors,omitempty"`
}

type CoverageSummary struct {
	Pages           []CoveragePage   `json:"pages"`
	TotalSlots      int              `json:"total_slots"`
	CompletedSlots  int              `json:"completed_slots"`
	CompletionRatio float64          `json:"completion_ratio"`
	CanComplete     bool             `json:"can_complete"`
	Missing         []string         `json:"missing"`
	Errors          []map[string]any `json:"errors,omitempty"`
}

type PageDigest struct {
	PageNo int    `json:"page_no"`
	Digest string `json:"digest"`
}

type SealManifest struct {
	BatchID          string       `json:"batch_id"`
	Revision         int64        `json:"revision"`
	PageDigests      []PageDigest `json:"page_digests"`
	DecisionDigest   string       `json:"decision_digest"`
	InspectionDigest string       `json:"inspection_digest"`
	ManifestDigest   string       `json:"manifest_digest"`
	SignedBy         string       `json:"signed_by"`
	SealedAt         time.Time    `json:"sealed_at"`
}

type AuditEvent struct {
	Sequence       int64     `json:"sequence"`
	BatchID        string    `json:"batch_id"`
	RequestID      string    `json:"request_id"`
	EventType      string    `json:"event_type"`
	Revision       int64     `json:"revision"`
	PayloadDigest  string    `json:"payload_digest"`
	PreviousDigest string    `json:"previous_digest"`
	EventDigest    string    `json:"event_digest"`
	OccurredAt     time.Time `json:"occurred_at"`
}

type CommandMeta struct {
	RequestID        string `json:"request_id"`
	ExpectedRevision int64  `json:"expected_revision"`
}

type CommandResult struct {
	BatchID  string      `json:"batch_id"`
	Revision int64       `json:"revision"`
	Status   BatchStatus `json:"status"`
	Data     any         `json:"data,omitempty"`
}

type IdempotencyRecord struct {
	RequestID   string        `json:"request_id"`
	CommandHash string        `json:"command_hash"`
	Result      CommandResult `json:"result"`
	RecordedAt  time.Time     `json:"recorded_at"`
}

type EvidencePackage struct {
	Batch       *CollationBatch `json:"batch"`
	Manifest    *SealManifest   `json:"manifest"`
	AuditEvents []AuditEvent    `json:"audit_events"`
}
