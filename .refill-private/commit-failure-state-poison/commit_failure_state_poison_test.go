package commit_failure_state_poison_test

import (
	"os"
	"path/filepath"
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func TestCommitFailureCannotLeaveFalseHealthyStore(t *testing.T) {
	dir := t.TempDir()
	repository, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	application := service.New(repository)
	statePath := filepath.Join(dir, "repository.json")
	backupPath := filepath.Join(dir, "repository.backup")
	if err := os.Rename(statePath, backupPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(statePath, 0o700); err != nil {
		t.Fatal(err)
	}
	_, firstErr := application.CreateBatch(newCreate("first-request", "B-FIRST"))
	if firstErr == nil {
		t.Fatal("未触发快照替换失败")
	}
	if err := os.Remove(statePath); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(backupPath, statePath); err != nil {
		t.Fatal(err)
	}

	if _, err := application.CreateBatch(newCreate("second-request", "B-SECOND")); err != nil {
		// 拒绝继续写入是安全结果；不得在内存显示成功而留下不可重启的数据。
		return
	}
	if _, err := store.Open(dir); err != nil {
		t.Fatalf("TestCommitFailureCannotLeaveFalseHealthyStore: 后续命令报告成功，但持久化仓库无法重启: %v", err)
	}
}

func newCreate(requestID, batchID string) service.CreateBatchCommand {
	return service.CreateBatchCommand{
		CommandMeta: domain.CommandMeta{RequestID: requestID, ExpectedRevision: 0},
		ID:          batchID, Title: "测试古籍", EditionNote: "测试本", PageStart: 1, PageEnd: 1, Owner: "负责人",
	}
}
