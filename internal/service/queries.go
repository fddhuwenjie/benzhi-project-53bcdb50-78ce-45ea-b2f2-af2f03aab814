package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

type EvidenceVerification struct {
	Evidence      *domain.EvidencePackage `json:"evidence"`
	Verification  map[string]any          `json:"verification"`
	SelectedPages []domain.PageDigest     `json:"selected_pages"`
}

func (s *Service) VerifyEvidence(id string, from, to int, expected string) (*EvidenceVerification, error) {
	b, err := s.repo.GetBatch(id)
	if err != nil {
		return nil, err
	}
	if b.Status != domain.StatusSealed || b.Manifest == nil {
		return nil, domain.Conflict("not_sealed", "批次尚未封存，不能读取证据包")
	}
	if from == 0 {
		from = b.PageStart
	}
	if to == 0 {
		to = b.PageEnd
	}
	if from < b.PageStart || to > b.PageEnd || from > to {
		return nil, domain.Invalid("page_range", "页序范围越界或倒置")
	}
	if expected != "" && expected != b.Manifest.ManifestDigest {
		return nil, domain.Conflict("manifest_digest_mismatch", "预期清单摘要与封存清单不符")
	}
	events, err := s.repo.AuditForBatch(id)
	if err != nil {
		return nil, err
	}
	auditOK := true
	prevRev := int64(0)
	for _, e := range events {
		if e.Revision != prevRev+1 || e.EventDigest == "" || domain.EventDigest(e) != e.EventDigest {
			auditOK = false
			break
		}
		prevRev = e.Revision
	}
	pageOK := true
	var firstMismatch any
	selected := []domain.PageDigest{}
	for _, p := range b.Manifest.PageDigests {
		if p.PageNo >= from && p.PageNo <= to {
			selected = append(selected, p)
		}
		if p.PageNo >= from && p.PageNo <= to {
			digest, e := domain.DigestValue(domain.CanonicalLines(b.CandidatePages[p.PageNo]))
			if e != nil || digest != p.Digest {
				pageOK = false
				if firstMismatch == nil {
					firstMismatch = map[string]any{"page_no": p.PageNo, "kind": "page_digest"}
				}
			}
		}
	}
	decDigest, _ := domain.DigestValue(sortedDiscrepancies(b.Discrepancies))
	insDigest, _ := domain.DigestValue(b.Inspection)
	if decDigest != b.Manifest.DecisionDigest && firstMismatch == nil {
		firstMismatch = map[string]any{"kind": "decision_digest"}
	}
	if insDigest != b.Manifest.InspectionDigest && firstMismatch == nil {
		firstMismatch = map[string]any{"kind": "inspection_digest"}
	}
	manifestDigest, _ := domain.DigestValue(struct {
		BatchID    string              `json:"batch_id"`
		Revision   int64               `json:"revision"`
		Pages      []domain.PageDigest `json:"pages"`
		Decision   string              `json:"decision"`
		Inspection string              `json:"inspection"`
		SignedBy   string              `json:"signed_by"`
		SealedAt   time.Time           `json:"sealed_at"`
	}{b.Manifest.BatchID, b.Manifest.Revision, b.Manifest.PageDigests, b.Manifest.DecisionDigest, b.Manifest.InspectionDigest, b.Manifest.SignedBy, b.Manifest.SealedAt})
	if manifestDigest != b.Manifest.ManifestDigest && firstMismatch == nil {
		firstMismatch = map[string]any{"kind": "manifest_digest"}
	}
	if !auditOK && firstMismatch == nil {
		firstMismatch = map[string]any{"kind": "audit_chain"}
	}
	verification := map[string]any{"pages_match": pageOK, "decision_match": decDigest == b.Manifest.DecisionDigest, "inspection_match": insDigest == b.Manifest.InspectionDigest, "manifest_match": manifestDigest == b.Manifest.ManifestDigest, "audit_match": auditOK, "sealed_revision": b.Manifest.Revision, "signed_by": b.Manifest.SignedBy, "range": map[string]int{"from": from, "to": to}, "first_mismatch": firstMismatch}
	selectedBatch, _ := domain.CloneBatch(b)
	for page := range selectedBatch.CandidatePages {
		if page < from || page > to {
			delete(selectedBatch.CandidatePages, page)
		}
	}
	for page := range selectedBatch.Transcriptions {
		if page < from || page > to {
			delete(selectedBatch.Transcriptions, page)
		}
	}
	filteredDiff := selectedBatch.Discrepancies[:0]
	for _, d := range selectedBatch.Discrepancies {
		if d.PageNo >= from && d.PageNo <= to {
			filteredDiff = append(filteredDiff, d)
		}
	}
	selectedBatch.Discrepancies = filteredDiff
	return &EvidenceVerification{Evidence: &domain.EvidencePackage{Batch: selectedBatch, Manifest: b.Manifest, AuditEvents: events}, Verification: verification, SelectedPages: selected}, nil
}
func sortedDiscrepancies(ds []domain.Discrepancy) []domain.Discrepancy {
	cp := append([]domain.Discrepancy(nil), ds...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].ID < cp[j].ID })
	return cp
}

type BatchListQuery struct {
	Status, Owner, Title, Cursor string
	Limit                        int
}
type BatchSummary struct {
	ID                   string                 `json:"id"`
	Title                string                 `json:"title"`
	Owner                string                 `json:"owner"`
	Status               domain.BatchStatus     `json:"status"`
	Revision             int64                  `json:"revision"`
	CreatedAt            time.Time              `json:"created_at"`
	Batch                *domain.CollationBatch `json:"batch"`
	TranscriptionSlots   int                    `json:"transcription_slots"`
	DecidedDiscrepancies int                    `json:"decided_discrepancies"`
	OpenDefects          int                    `json:"open_defects"`
}
type BatchListResult struct {
	Items       []BatchSummary             `json:"items"`
	StageCounts map[domain.BatchStatus]int `json:"stage_counts"`
	NextCursor  string                     `json:"next_cursor,omitempty"`
}

type listCursor struct {
	Filter string `json:"filter"`
	Offset int    `json:"offset"`
}

func (s *Service) QueryBatches(q BatchListQuery) (BatchListResult, error) {
	if q.Limit == 0 {
		q.Limit = 50
	}
	if q.Limit < 1 || q.Limit > 100 {
		return BatchListResult{}, domain.Invalid("limit", "条数必须位于 1 至 100")
	}
	items, err := s.repo.ListBatches()
	if err != nil {
		return BatchListResult{}, err
	}
	if q.Status != "" {
		valid := map[string]bool{string(domain.StatusDraft): true, string(domain.StatusTranscribing): true, string(domain.StatusDisputeReview): true, string(domain.StatusSampleCheck): true, string(domain.StatusSealed): true}
		if !valid[q.Status] {
			return BatchListResult{}, domain.Invalid("status", "未知批次状态")
		}
	}
	filterKey := fmt.Sprintf("%s\x00%s\x00%s", q.Status, q.Owner, strings.TrimSpace(q.Title))
	offset := 0
	if q.Cursor != "" {
		data, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil {
			return BatchListResult{}, domain.Invalid("cursor", "游标无效")
		}
		var c listCursor
		if json.Unmarshal(data, &c) != nil || c.Filter != filterKey || c.Offset < 0 {
			return BatchListResult{}, domain.Invalid("cursor", "游标与筛选条件不匹配")
		}
		offset = c.Offset
	}
	counts := map[domain.BatchStatus]int{domain.StatusDraft: 0, domain.StatusTranscribing: 0, domain.StatusDisputeReview: 0, domain.StatusSampleCheck: 0, domain.StatusSealed: 0}
	filtered := make([]*domain.CollationBatch, 0, len(items))
	for _, b := range items {
		counts[b.Status]++
		if q.Status != "" && string(b.Status) != q.Status {
			continue
		}
		if q.Owner != "" && b.Owner != q.Owner {
			continue
		}
		if q.Title != "" && !strings.Contains(strings.TrimSpace(b.Title), strings.TrimSpace(q.Title)) {
			continue
		}
		filtered = append(filtered, b)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].ID < filtered[j].ID
		}
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})
	if offset > len(filtered) {
		return BatchListResult{}, domain.Invalid("cursor", "游标超出结果范围")
	}
	end := offset + q.Limit
	if end > len(filtered) {
		end = len(filtered)
	}
	result := BatchListResult{Items: make([]BatchSummary, 0, end-offset), StageCounts: counts}
	for _, b := range filtered[offset:end] {
		summary := BatchSummary{ID: b.ID, Title: b.Title, Owner: b.Owner, Status: b.Status, Revision: b.Revision, CreatedAt: b.CreatedAt, Batch: b}
		for _, slots := range b.Transcriptions {
			summary.TranscriptionSlots += len(slots)
		}
		for _, d := range b.Discrepancies {
			if d.Status == "DECIDED" {
				summary.DecidedDiscrepancies++
			}
		}
		if b.Inspection != nil {
			for _, f := range b.Inspection.Findings {
				if f.DefectID != "" && !f.Closed {
					summary.OpenDefects++
				}
			}
		}
		result.Items = append(result.Items, summary)
	}
	if end < len(filtered) {
		data, _ := json.Marshal(listCursor{Filter: filterKey, Offset: end})
		result.NextCursor = base64.RawURLEncoding.EncodeToString(data)
	}
	return result, nil
}

func (s *Service) Coverage(id string) (domain.CoverageSummary, error) {
	b, err := s.repo.GetBatch(id)
	if err != nil {
		return domain.CoverageSummary{}, err
	}
	return workflow.Coverage(b), nil
}

type QualityView struct {
	Current           *domain.SampleInspection  `json:"current,omitempty"`
	History           []domain.SampleInspection `json:"history,omitempty"`
	Defects           []map[string]any          `json:"defects"`
	ReinspectionReady bool                      `json:"reinspection_ready"`
	Blocking          []string                  `json:"blocking"`
}

func (s *Service) Quality(id string) (QualityView, error) {
	b, err := s.repo.GetBatch(id)
	if err != nil {
		return QualityView{}, err
	}
	v := QualityView{Current: b.Inspection, History: b.InspectionRounds, Defects: []map[string]any{}, Blocking: []string{}}
	rounds := append(append([]domain.SampleInspection(nil), b.InspectionRounds...), func() []domain.SampleInspection {
		if b.Inspection == nil {
			return nil
		}
		return []domain.SampleInspection{*b.Inspection}
	}()...)
	for _, inspection := range rounds {
		for _, f := range inspection.Findings {
			if f.DefectID != "" {
				status := "OPEN"
				if f.Closed {
					status = "CLOSED"
				}
				v.Defects = append(v.Defects, map[string]any{"defect_id": f.DefectID, "point_id": f.PointID, "page_no": pointPage(&inspection, f.PointID), "line_no": pointLine(&inspection, f.PointID), "status": status, "failure": f.Note, "resolution": f.Resolution, "round": inspection.Round})
				if !f.Closed && b.Inspection != nil && inspection.Round == b.Inspection.Round {
					v.Blocking = append(v.Blocking, f.DefectID)
				}
			}
		}
	}
	if b.Inspection != nil {
		v.ReinspectionReady = workflow.DefectsClosed(b.Inspection)
	}
	return v, nil
}
func pointPage(i *domain.SampleInspection, id string) int {
	for _, p := range i.SamplePoints {
		if p.ID == id {
			return p.PageNo
		}
	}
	return 0
}
func pointLine(i *domain.SampleInspection, id string) int {
	for _, p := range i.SamplePoints {
		if p.ID == id {
			return p.LineNo
		}
	}
	return 0
}

type DiscrepancyQuery struct {
	Page       int
	Status     string
	HasOpinion *bool
	Expert     string
	Disputed   *bool
	Cursor     string
	Limit      int
}
type DiscrepancyQueueItem struct {
	Discrepancy   domain.Discrepancy `json:"discrepancy"`
	OpinionCount  int                `json:"opinion_count"`
	Directions    map[string]int     `json:"directions"`
	ConfidenceMin float64            `json:"confidence_min"`
	ConfidenceMax float64            `json:"confidence_max"`
	Todo          string             `json:"todo"`
}
type DiscrepancyQueueResult struct {
	Items        []DiscrepancyQueueItem `json:"items"`
	Total        int                    `json:"total"`
	WithOpinions int                    `json:"with_opinions"`
	Decided      int                    `json:"decided"`
	Disputed     int                    `json:"disputed"`
	Ready        bool                   `json:"ready"`
	NextCursor   string                 `json:"next_cursor,omitempty"`
}

func pointerFilterToken(value *bool) string {
	if value == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%p", value)
}

func (s *Service) QueryDiscrepancies(id string, q DiscrepancyQuery) (DiscrepancyQueueResult, error) {
	b, err := s.repo.GetBatch(id)
	if err != nil {
		return DiscrepancyQueueResult{}, err
	}
	if q.Limit == 0 {
		q.Limit = 50
	}
	if q.Limit < 1 || q.Limit > 100 {
		return DiscrepancyQueueResult{}, domain.Invalid("limit", "条数必须位于 1 至 100")
	}
	if q.Page != 0 {
		if err := b.ValidatePage(q.Page); err != nil {
			return DiscrepancyQueueResult{}, err
		}
	}
	allowed := map[string]bool{"OPEN": true, "DECIDED": true}
	if q.Status != "" && !allowed[q.Status] {
		return DiscrepancyQueueResult{}, domain.Invalid("status", "未知差异状态")
	}
	key := fmt.Sprintf("%d\x00%s\x00%s\x00%s\x00%s", q.Page, q.Status, pointerFilterToken(q.HasOpinion), q.Expert, pointerFilterToken(q.Disputed))
	offset := 0
	if q.Cursor != "" {
		data, e := base64.RawURLEncoding.DecodeString(q.Cursor)
		if e != nil {
			return DiscrepancyQueueResult{}, domain.Invalid("cursor", "游标无效")
		}
		var c listCursor
		if json.Unmarshal(data, &c) != nil || c.Filter != key || c.Offset < 0 {
			return DiscrepancyQueueResult{}, domain.Invalid("cursor", "游标与筛选条件不匹配")
		}
		offset = c.Offset
	}
	all := append([]domain.Discrepancy(nil), b.Discrepancies...)
	workflow.SortDiscrepancies(all)
	result := DiscrepancyQueueResult{}
	filtered := make([]DiscrepancyQueueItem, 0)
	for _, d := range all {
		has := len(d.Opinions) > 0
		disputed := false
		dirs := map[string]int{}
		min, max := 1.0, 0.0
		for _, o := range d.Opinions {
			dirs[o.Adopt]++
			if o.Confidence < min {
				min = o.Confidence
			}
			if o.Confidence > max {
				max = o.Confidence
			}
		}
		if len(d.Opinions) == 0 {
			min = 0
		}
		if len(dirs) > 1 {
			disputed = true
		}
		if q.Page != 0 && d.PageNo != q.Page {
			continue
		}
		if q.Status != "" && d.Status != q.Status {
			continue
		}
		if q.HasOpinion != nil && has != *q.HasOpinion {
			continue
		}
		if q.Expert != "" {
			found := false
			for _, o := range d.Opinions {
				if o.Expert == q.Expert {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		if q.Disputed != nil && disputed != *q.Disputed {
			continue
		}
		todo := "待意见"
		if has {
			todo = "待裁决"
		}
		if disputed {
			todo = "意见分歧"
		}
		if d.Status == "DECIDED" {
			todo = "已裁决"
		}
		filtered = append(filtered, DiscrepancyQueueItem{Discrepancy: d, OpinionCount: len(d.Opinions), Directions: dirs, ConfidenceMin: min, ConfidenceMax: max, Todo: todo})
	}
	result.Total = len(all)
	for _, d := range all {
		if len(d.Opinions) > 0 {
			result.WithOpinions++
		}
		if d.Status == "DECIDED" {
			result.Decided++
		}
		dirs := map[string]bool{}
		for _, o := range d.Opinions {
			dirs[o.Adopt] = true
		}
		if len(dirs) > 1 {
			result.Disputed++
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		rank := func(v string) int {
			switch v {
			case "待意见":
				return 0
			case "意见分歧":
				return 1
			case "待裁决":
				return 2
			default:
				return 3
			}
		}
		ri, rj := rank(filtered[i].Todo), rank(filtered[j].Todo)
		if ri != rj {
			return ri < rj
		}
		a, b := filtered[i].Discrepancy, filtered[j].Discrepancy
		if a.PageNo != b.PageNo {
			return a.PageNo < b.PageNo
		}
		if a.LineNo != b.LineNo {
			return a.LineNo < b.LineNo
		}
		if a.CharStart != b.CharStart {
			return a.CharStart < b.CharStart
		}
		return a.ID < b.ID
	})
	result.Ready = result.Decided == result.Total
	if offset > len(filtered) {
		return DiscrepancyQueueResult{}, domain.Invalid("cursor", "游标超出结果范围")
	}
	end := offset + q.Limit
	if end > len(filtered) {
		end = len(filtered)
	}
	result.Items = filtered[offset:end]
	if end < len(filtered) {
		data, _ := json.Marshal(listCursor{Filter: key, Offset: end})
		result.NextCursor = base64.RawURLEncoding.EncodeToString(data)
	}
	return result, nil
}
