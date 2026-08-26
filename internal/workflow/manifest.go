package workflow

import (
	"sort"
	"strings"
	"time"

	"collation-sealer/internal/domain"
)

func BuildManifest(batch *domain.CollationBatch, signer string, now time.Time) (*domain.SealManifest, error) {
	if batch.Status != domain.StatusSampleCheck {
		return nil, domain.Conflict("wrong_status", "仅抽检阶段允许封存")
	}
	if !batch.DoubleEntryComplete() || !batch.DecisionsComplete() || !batch.InspectionPassed() {
		return nil, domain.Conflict("seal_gate_failed", "页序、裁决或抽检门禁尚未满足")
	}
	if strings.TrimSpace(signer) == "" {
		return nil, domain.Invalid("signed_by", "签署人不能为空")
	}
	if strings.TrimSpace(signer) != batch.Owner {
		return nil, domain.Conflict("owner_required", "只有批次负责人可以签署封存")
	}
	pages := manifestPages(batch)
	if len(pages) != batch.PageEnd-batch.PageStart+1 {
		return nil, domain.Conflict("page_incomplete", "候选定稿页序不完整")
	}
	manifest := &domain.SealManifest{BatchID: batch.ID, Revision: batch.Revision + 1, SignedBy: strings.TrimSpace(signer), SealedAt: now.UTC()}
	for _, page := range pages {
		digest, err := domain.DigestValue(domain.CanonicalLines(batch.CandidatePages[page]))
		if err != nil {
			return nil, err
		}
		manifest.PageDigests = append(manifest.PageDigests, domain.PageDigest{PageNo: page, Digest: digest})
	}
	decisions := append([]domain.Discrepancy(nil), batch.Discrepancies...)
	sort.Slice(decisions, func(i, j int) bool { return decisions[i].ID < decisions[j].ID })
	var err error
	manifest.DecisionDigest, err = domain.DigestValue(decisions)
	if err != nil {
		return nil, err
	}
	manifest.InspectionDigest, err = domain.DigestValue(batch.Inspection)
	if err != nil {
		return nil, err
	}
	manifest.ManifestDigest, err = domain.DigestValue(struct {
		BatchID    string              `json:"batch_id"`
		Revision   int64               `json:"revision"`
		Pages      []domain.PageDigest `json:"pages"`
		Decision   string              `json:"decision"`
		Inspection string              `json:"inspection"`
		SignedBy   string              `json:"signed_by"`
		SealedAt   time.Time           `json:"sealed_at"`
	}{manifest.BatchID, manifest.Revision, manifest.PageDigests, manifest.DecisionDigest, manifest.InspectionDigest, manifest.SignedBy, manifest.SealedAt})
	if err != nil {
		return nil, err
	}
	return manifest, nil
}

func manifestPages(batch *domain.CollationBatch) []int {
	pages := make([]int, 0, len(batch.CandidatePages))
	for page := range batch.CandidatePages {
		pages = append(pages, page)
	}
	sort.Ints(pages)
	if expected := batch.PageEnd - batch.PageStart + 1; expected > 0 && len(pages) > expected {
		pages = pages[:expected]
	}
	return pages
}
