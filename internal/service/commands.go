package service

import (
	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

type CreateBatchCommand struct {
	domain.CommandMeta
	ID          string `json:"id,omitempty"`
	Title       string `json:"title"`
	EditionNote string `json:"edition_note"`
	PageStart   int    `json:"page_start"`
	PageEnd     int    `json:"page_end"`
	Owner       string `json:"owner"`
}

type SubmitTranscriptionCommand struct {
	domain.CommandMeta
	BatchID   string            `json:"-"`
	PageNo    int               `json:"page_no"`
	Slot      string            `json:"slot"`
	Submitter string            `json:"submitter"`
	Lines     []domain.TextLine `json:"lines"`
}

type AddOpinionCommand struct {
	domain.CommandMeta
	BatchID       string  `json:"-"`
	DiscrepancyID string  `json:"discrepancy_id"`
	Expert        string  `json:"expert"`
	Adopt         string  `json:"adopt"`
	Evidence      string  `json:"evidence"`
	Confidence    float64 `json:"confidence"`
}

type DecideCommand struct {
	domain.CommandMeta
	BatchID       string `json:"-"`
	DiscrepancyID string `json:"discrepancy_id"`
	Decision      string `json:"decision"`
	Reason        string `json:"reason"`
}

type PrepareSampleCommand struct {
	domain.CommandMeta
	BatchID string `json:"-"`
}

type InspectCommand struct {
	domain.CommandMeta
	BatchID   string                 `json:"-"`
	Inspector string                 `json:"inspector"`
	Results   []workflow.PointResult `json:"results"`
}

type CloseDefectCommand struct {
	domain.CommandMeta
	BatchID    string `json:"-"`
	DefectID   string `json:"defect_id"`
	Resolution string `json:"resolution"`
}

type BeginReinspectionCommand struct {
	domain.CommandMeta
	BatchID string `json:"-"`
}

type SealCommand struct {
	domain.CommandMeta
	BatchID  string `json:"-"`
	SignedBy string `json:"signed_by"`
}
