package service

import (
	"errors"
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/store"
	"collation-sealer/internal/workflow"
)

func TestFailureRemediationSealAndRecovery(t *testing.T) {
	dir := t.TempDir()
	repository, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(repository)
	created, err := application.CreateBatch(CreateBatchCommand{CommandMeta: domain.CommandMeta{RequestID: "r-create", ExpectedRevision: 0}, ID: "B-TEST", Title: "测试古籍", EditionNote: "测试本", PageStart: 1, PageEnd: 1, Owner: "负责人"})
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := application.CreateBatch(CreateBatchCommand{CommandMeta: domain.CommandMeta{RequestID: "r-create", ExpectedRevision: 0}, ID: "B-TEST", Title: "测试古籍", EditionNote: "测试本", PageStart: 1, PageEnd: 1, Owner: "负责人"})
	if err != nil || replayed.Revision != created.Revision {
		t.Fatalf("建档重放失败: result=%#v err=%v", replayed, err)
	}
	left, err := application.SubmitTranscription(SubmitTranscriptionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-left", ExpectedRevision: created.Revision}, BatchID: "B-TEST", PageNo: 1, Slot: "A", Submitter: "录入甲", Lines: []domain.TextLine{{LineNo: 1, Text: "天地玄黄", X: 1, Y: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	right, err := application.SubmitTranscription(SubmitTranscriptionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-right", ExpectedRevision: left.Revision}, BatchID: "B-TEST", PageNo: 1, Slot: "B", Submitter: "录入乙", Lines: []domain.TextLine{{LineNo: 1, Text: "天地元黄", X: 1, Y: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	batch, err := application.GetBatch("B-TEST")
	if err != nil || len(batch.Discrepancies) != 1 {
		t.Fatalf("差异生成失败: batch=%#v err=%v", batch, err)
	}
	diffID := batch.Discrepancies[0].ID
	opinion, err := application.AddOpinion(AddOpinionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-opinion", ExpectedRevision: right.Revision}, BatchID: "B-TEST", DiscrepancyID: diffID, Expert: "专家", Adopt: "LEFT", Evidence: "底本依据", Confidence: 0.9})
	if err != nil {
		t.Fatal(err)
	}
	decided, err := application.Decide(DecideCommand{CommandMeta: domain.CommandMeta{RequestID: "r-decide", ExpectedRevision: opinion.Revision}, BatchID: "B-TEST", DiscrepancyID: diffID, Decision: "玄", Reason: "采用底本"})
	if err != nil {
		t.Fatal(err)
	}
	batch, _ = application.GetBatch("B-TEST")
	point := batch.Inspection.SamplePoints[0]
	failed, err := application.Inspect(InspectCommand{CommandMeta: domain.CommandMeta{RequestID: "r-fail", ExpectedRevision: decided.Revision}, BatchID: "B-TEST", Inspector: "质检员", Results: []workflow.PointResult{{PointID: point.ID, Passed: false, Note: "发现误字"}}})
	if err != nil || failed.Status != domain.StatusDisputeReview {
		t.Fatalf("抽检失败回退错误: result=%#v err=%v", failed, err)
	}
	_, err = application.BeginReinspection(BeginReinspectionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-too-early", ExpectedRevision: failed.Revision}, BatchID: "B-TEST"})
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != "defects_open" {
		t.Fatalf("未阻止缺陷未关闭时复验: %v", err)
	}
	batch, _ = application.GetBatch("B-TEST")
	defectID := batch.Inspection.Findings[0].DefectID
	closed, err := application.CloseDefect(CloseDefectCommand{CommandMeta: domain.CommandMeta{RequestID: "r-close", ExpectedRevision: failed.Revision}, BatchID: "B-TEST", DefectID: defectID, Resolution: "复核底本并更正裁决"})
	if err != nil {
		t.Fatal(err)
	}
	redecided, err := application.Decide(DecideCommand{CommandMeta: domain.CommandMeta{RequestID: "r-redecide", ExpectedRevision: closed.Revision}, BatchID: "B-TEST", DiscrepancyID: diffID, Decision: "元", Reason: "复验采用乙录"})
	if err != nil || redecided.Status != domain.StatusDisputeReview {
		t.Fatalf("整改裁决不应绕过复验: result=%#v err=%v", redecided, err)
	}
	reinspection, err := application.BeginReinspection(BeginReinspectionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-reinspect", ExpectedRevision: redecided.Revision}, BatchID: "B-TEST"})
	if err != nil || reinspection.Status != domain.StatusSampleCheck {
		t.Fatalf("开始复验失败: result=%#v err=%v", reinspection, err)
	}
	batch, _ = application.GetBatch("B-TEST")
	if got := batch.CandidatePages[1][0].Text; got != "天地元黄" {
		t.Fatalf("整改候选文本 = %q", got)
	}
	var passedPoints []workflow.PointResult
	for _, sample := range batch.Inspection.SamplePoints {
		passedPoints = append(passedPoints, workflow.PointResult{PointID: sample.ID, Passed: true})
	}
	passed, err := application.Inspect(InspectCommand{CommandMeta: domain.CommandMeta{RequestID: "r-pass", ExpectedRevision: reinspection.Revision}, BatchID: "B-TEST", Inspector: "质检员", Results: passedPoints})
	if err != nil {
		t.Fatal(err)
	}
	sealCommand := SealCommand{CommandMeta: domain.CommandMeta{RequestID: "r-seal", ExpectedRevision: passed.Revision}, BatchID: "B-TEST", SignedBy: "负责人"}
	sealed, err := application.Seal(sealCommand)
	if err != nil || sealed.Status != domain.StatusSealed {
		t.Fatalf("封存失败: result=%#v err=%v", sealed, err)
	}
	reopened, err := store.Open(dir)
	if err != nil {
		t.Fatalf("重启恢复失败: %v", err)
	}
	recoveredService := New(reopened)
	replayedSeal, err := recoveredService.Seal(sealCommand)
	if err != nil || replayedSeal.Revision != sealed.Revision {
		t.Fatalf("跨重启幂等失败: result=%#v err=%v", replayedSeal, err)
	}
	evidence, err := recoveredService.Evidence("B-TEST")
	if err != nil || evidence.Manifest.ManifestDigest == "" || len(evidence.AuditEvents) != int(sealed.Revision) {
		t.Fatalf("证据包错误: evidence=%#v err=%v", evidence, err)
	}
	_, err = recoveredService.SubmitTranscription(SubmitTranscriptionCommand{CommandMeta: domain.CommandMeta{RequestID: "r-locked", ExpectedRevision: sealed.Revision}, BatchID: "B-TEST", PageNo: 1, Slot: "A", Submitter: "甲", Lines: []domain.TextLine{{LineNo: 1, Text: "禁止写入"}}})
	if !errors.Is(err, domain.ErrSealed) {
		t.Fatalf("封存后写入错误 = %v", err)
	}
}

func TestRevisionConflictDoesNotCreateAuditEvent(t *testing.T) {
	repository, _ := store.Open(t.TempDir())
	application := New(repository)
	_, err := application.CreateBatch(CreateBatchCommand{CommandMeta: domain.CommandMeta{RequestID: "r1", ExpectedRevision: 0}, ID: "B", Title: "书", EditionNote: "本", PageStart: 1, PageEnd: 1, Owner: "甲"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = application.SubmitTranscription(SubmitTranscriptionCommand{CommandMeta: domain.CommandMeta{RequestID: "r2", ExpectedRevision: 0}, BatchID: "B", PageNo: 1, Slot: "A", Submitter: "甲", Lines: []domain.TextLine{{LineNo: 1, Text: "正文"}}})
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != "revision_conflict" {
		t.Fatalf("期望修订冲突，得到 %v", err)
	}
	events, _ := repository.AuditForBatch("B")
	if len(events) != 1 {
		t.Fatalf("失败命令产生了审计事件: %d", len(events))
	}
}
