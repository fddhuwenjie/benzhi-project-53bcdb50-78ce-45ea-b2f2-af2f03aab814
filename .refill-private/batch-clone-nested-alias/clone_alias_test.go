package batchclonenestedalias_test

import (
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func TestReturnedBatchCannotMutateStoredNestedState(t *testing.T) {
	repository, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("打开测试仓库: %v", err)
	}
	application := service.New(repository)

	created, err := application.CreateBatch(service.CreateBatchCommand{
		CommandMeta: domain.CommandMeta{RequestID: "create-alias-case", ExpectedRevision: 0},
		ID:          "B-CLONE-ALIAS",
		Title:       "嵌套别名复现",
		EditionNote: "测试本",
		PageStart:   1,
		PageEnd:     1,
		Owner:       "负责人",
	})
	if err != nil {
		t.Fatalf("创建批次: %v", err)
	}
	_, err = application.SubmitTranscription(service.SubmitTranscriptionCommand{
		CommandMeta: domain.CommandMeta{RequestID: "submit-alias-case", ExpectedRevision: created.Revision},
		BatchID:     "B-CLONE-ALIAS",
		PageNo:      1,
		Slot:        "A",
		Submitter:   "录入甲",
		Lines:       []domain.TextLine{{LineNo: 1, Text: "天地玄黄", X: 10, Y: 20}},
	})
	if err != nil {
		t.Fatalf("提交录文: %v", err)
	}

	returned, err := application.GetBatch("B-CLONE-ALIAS")
	if err != nil {
		t.Fatalf("第一次查询批次: %v", err)
	}
	page := returned.Transcriptions[1]["A"]
	page.Lines[0].Text = "调用方篡改"

	again, err := application.GetBatch("B-CLONE-ALIAS")
	if err != nil {
		t.Fatalf("第二次查询批次: %v", err)
	}
	got := again.Transcriptions[1]["A"].Lines[0].Text
	if got != "天地玄黄" {
		t.Fatalf("TestReturnedBatchCannotMutateStoredNestedState: 查询返回值污染了仓库录文，got=%q", got)
	}
}
