package path_idempotency_collision_test

import (
	"errors"
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func TestPathBatchIDParticipatesInIdempotency(t *testing.T) {
	repository, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	application := service.New(repository)
	for _, id := range []string{"B-A", "B-B"} {
		_, err := application.CreateBatch(service.CreateBatchCommand{
			CommandMeta: domain.CommandMeta{RequestID: "create-" + id, ExpectedRevision: 0},
			ID:          id, Title: "测试古籍", EditionNote: "测试本", PageStart: 1, PageEnd: 1, Owner: "负责人",
		})
		if err != nil {
			t.Fatalf("创建 %s: %v", id, err)
		}
	}
	command := service.SubmitTranscriptionCommand{
		CommandMeta: domain.CommandMeta{RequestID: "shared-request", ExpectedRevision: 1},
		BatchID:     "B-A", PageNo: 1, Slot: "A", Submitter: "录入甲",
		Lines: []domain.TextLine{{LineNo: 1, Text: "天地玄黄"}},
	}
	if _, err := application.SubmitTranscription(command); err != nil {
		t.Fatalf("首次提交: %v", err)
	}
	command.BatchID = "B-B"
	result, err := application.SubmitTranscription(command)
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != "request_id_reused" {
		t.Fatalf("TestPathBatchIDParticipatesInIdempotency: 跨批次命令被错误重放: result=%#v err=%v", result, err)
	}
}
