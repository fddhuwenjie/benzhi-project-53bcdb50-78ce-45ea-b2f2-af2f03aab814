package idempotency_result_alias

import (
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func TestIdempotencyReplayResultIsolated(t *testing.T) {
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	application := service.New(repo)
	command := service.CreateBatchCommand{
		CommandMeta: domain.CommandMeta{RequestID: "req-alias", ExpectedRevision: 0},
		ID:          "B-ALIAS",
		Title:       "原始题名",
		EditionNote: "版本说明",
		PageStart:   1,
		PageEnd:     1,
		Owner:       "负责人",
	}
	first, err := application.CreateBatch(command)
	if err != nil {
		t.Fatal(err)
	}
	payload, ok := first.Data.(*domain.CollationBatch)
	if !ok {
		t.Fatalf("首次响应 Data 类型 = %T，期望 *domain.CollationBatch", first.Data)
	}
	payload.Title = "调用方篡改"

	replayed, err := application.CreateBatch(command)
	if err != nil {
		t.Fatal(err)
	}
	replayedPayload, ok := replayed.Data.(*domain.CollationBatch)
	if !ok {
		t.Fatalf("重放响应 Data 类型 = %T，期望 *domain.CollationBatch", replayed.Data)
	}
	if replayedPayload.Title != "原始题名" {
		t.Fatalf("幂等重放读到被调用方修改的缓存结果: title=%q", replayedPayload.Title)
	}
}
