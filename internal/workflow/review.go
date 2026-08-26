package workflow

import (
	"strings"
	"time"

	"collation-sealer/internal/domain"
)

func AddOpinion(batch *domain.CollationBatch, discrepancyID, expert, adopt, evidence string, confidence float64, now time.Time) error {
	if batch.Status != domain.StatusDisputeReview {
		return domain.Conflict("wrong_status", "仅差异复核阶段允许提交专家意见")
	}
	if strings.TrimSpace(expert) == "" || strings.TrimSpace(evidence) == "" {
		return domain.Invalid("opinion", "专家身份与文字依据不能为空")
	}
	if adopt != "LEFT" && adopt != "RIGHT" && adopt != "OTHER" {
		return domain.Invalid("adopt", "采用意见必须为 LEFT、RIGHT 或 OTHER")
	}
	if confidence < 0 || confidence > 1 {
		return domain.Invalid("confidence", "置信度必须位于 0 到 1 之间")
	}
	for i := range batch.Discrepancies {
		d := &batch.Discrepancies[i]
		if d.ID != discrepancyID {
			continue
		}
		for _, op := range d.Opinions {
			if op.Expert == expert {
				return domain.Conflict("opinion_exists", "该专家已经提交过此差异项的意见")
			}
		}
		d.Opinions = append(d.Opinions, domain.ExpertOpinion{
			Expert: strings.TrimSpace(expert), Adopt: adopt, Evidence: strings.TrimSpace(evidence),
			Confidence: confidence, SubmittedAt: now.UTC(),
		})
		return nil
	}
	return domain.NewError("discrepancy_not_found", "未找到差异项", nil)
}

func Decide(batch *domain.CollationBatch, discrepancyID, decision, reason string) error {
	if batch.Status != domain.StatusDisputeReview {
		return domain.Conflict("wrong_status", "仅差异复核阶段允许主校裁决")
	}
	if strings.TrimSpace(decision) == "" || strings.TrimSpace(reason) == "" {
		return domain.Invalid("decision", "最终读法与裁决理由不能为空")
	}
	for i := range batch.Discrepancies {
		d := &batch.Discrepancies[i]
		if d.ID != discrepancyID {
			continue
		}
		if len(d.Opinions) == 0 {
			return domain.Conflict("opinion_required", "主校裁决前至少需要一条专家意见")
		}
		d.Decision = domain.NormalizeText(decision)
		d.DecisionReason = strings.TrimSpace(reason)
		d.Status = "DECIDED"
		return nil
	}
	return domain.NewError("discrepancy_not_found", "未找到差异项", nil)
}
