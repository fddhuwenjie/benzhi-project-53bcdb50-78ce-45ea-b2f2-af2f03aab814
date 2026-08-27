package discrepancycursor

import (
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
)

type repository struct {
	batch *domain.CollationBatch
}

func (r *repository) GetBatch(id string) (*domain.CollationBatch, error) {
	if id != r.batch.ID {
		return nil, domain.ErrNotFound
	}
	return domain.CloneBatch(r.batch)
}

func (r *repository) ListBatches() ([]*domain.CollationBatch, error) { return nil, nil }

func (r *repository) LookupRequest(string, string) (*domain.CommandResult, error) { return nil, nil }

func (r *repository) Commit(*domain.CollationBatch, string, string, string, any, domain.CommandResult) error {
	return nil
}

func (r *repository) AuditForBatch(string) ([]domain.AuditEvent, error) { return nil, nil }

func (r *repository) Verify() error { return nil }

func TestDiscrepancyCursorWithBooleanFilterIsReusable(t *testing.T) {
	batch := &domain.CollationBatch{
		ID: "B-CURSOR",
		Discrepancies: []domain.Discrepancy{
			{ID: "D-1", PageNo: 1, LineNo: 1, Status: "OPEN", Opinions: []domain.ExpertOpinion{{Expert: "甲", Adopt: "LEFT", Confidence: 0.8}}},
			{ID: "D-2", PageNo: 1, LineNo: 2, Status: "OPEN", Opinions: []domain.ExpertOpinion{{Expert: "乙", Adopt: "RIGHT", Confidence: 0.7}}},
		},
	}
	application := service.New(&repository{batch: batch})
	firstFilter := true
	secondFilter := true
	first, err := application.QueryDiscrepancies("B-CURSOR", service.DiscrepancyQuery{HasOpinion: &firstFilter, Limit: 1})
	if err != nil {
		t.Fatalf("首次查询失败: %v", err)
	}
	if first.NextCursor == "" {
		t.Fatal("首次查询未返回下一页游标")
	}
	_, err = application.QueryDiscrepancies("B-CURSOR", service.DiscrepancyQuery{
		HasOpinion: &secondFilter,
		Cursor:     first.NextCursor,
		Limit:      1,
	})
	if err != nil {
		t.Fatalf("复用带布尔筛选的游标不应失败: %v", err)
	}
}
