package workflow

import (
	"fmt"
	"strings"
	"time"

	"collation-sealer/internal/domain"
)

type PointResult struct {
	PointID string `json:"point_id"`
	Passed  bool   `json:"passed"`
	Note    string `json:"note"`
}

func RecordInspection(batch *domain.CollationBatch, inspector string, results []PointResult, now time.Time) (bool, error) {
	if batch.Status != domain.StatusSampleCheck || batch.Inspection == nil {
		return false, domain.Conflict("wrong_status", "批次不在抽检阶段")
	}
	if strings.TrimSpace(inspector) == "" {
		return false, domain.Invalid("inspector", "质检人员不能为空")
	}
	if len(results) != len(batch.Inspection.SamplePoints) {
		return false, domain.Invalid("results", "必须提交全部抽检点结果")
	}
	valid := make(map[string]bool)
	for _, p := range batch.Inspection.SamplePoints {
		valid[p.ID] = true
	}
	seen := make(map[string]bool)
	findings := make([]domain.InspectionFinding, 0, len(results))
	passed := true
	for i, result := range results {
		if !valid[result.PointID] || seen[result.PointID] {
			return false, domain.Invalid("results.point_id", "抽检点不存在或重复")
		}
		seen[result.PointID] = true
		finding := domain.InspectionFinding{PointID: result.PointID, Passed: result.Passed, Note: strings.TrimSpace(result.Note)}
		if !result.Passed {
			if finding.Note == "" {
				return false, domain.Invalid("results.note", "失败抽检点必须说明缺陷")
			}
			finding.DefectID = fmt.Sprintf("F-%s-%02d", batch.Inspection.SeedDigest[:8], i+1)
			passed = false
		} else {
			finding.Closed = true
		}
		findings = append(findings, finding)
	}
	batch.Inspection.Findings = findings
	batch.Inspection.Inspector = strings.TrimSpace(inspector)
	batch.Inspection.VerifiedAt = nil
	if passed {
		at := now.UTC()
		batch.Inspection.Result = "PASSED"
		batch.Inspection.VerifiedAt = &at
		return true, nil
	}
	batch.Inspection.Result = "FAILED"
	return false, nil
}

func CloseDefect(batch *domain.CollationBatch, defectID, resolution string) error {
	if batch.Status != domain.StatusDisputeReview || batch.Inspection == nil || batch.Inspection.Result != "FAILED" {
		return domain.Conflict("wrong_status", "仅抽检失败回退后允许关闭缺陷")
	}
	if strings.TrimSpace(resolution) == "" {
		return domain.Invalid("resolution", "整改说明不能为空")
	}
	for i := range batch.Inspection.Findings {
		finding := &batch.Inspection.Findings[i]
		if finding.DefectID == defectID {
			if finding.Closed {
				return domain.Conflict("defect_already_closed", "缺陷已经关闭")
			}
			finding.Closed = true
			finding.Resolution = strings.TrimSpace(resolution)
			return nil
		}
	}
	for _, round := range batch.InspectionRounds {
		for _, finding := range round.Findings {
			if finding.DefectID == defectID {
				return domain.Conflict("historical_defect", "历史轮次缺陷不可关闭")
			}
		}
	}
	return domain.NewError("defect_not_found", "未找到指定缺陷", nil)
}

func DefectsClosed(inspection *domain.SampleInspection) bool {
	if inspection == nil || inspection.Result != "FAILED" {
		return false
	}
	for _, finding := range inspection.Findings {
		if finding.DefectID != "" && !finding.Closed {
			return false
		}
	}
	return true
}

func BeginReinspection(batch *domain.CollationBatch) error {
	if !DefectsClosed(batch.Inspection) {
		return domain.Conflict("defects_open", "仍有抽检缺陷未关闭")
	}
	return nil
}
