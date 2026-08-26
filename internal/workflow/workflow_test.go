package workflow

import (
	"reflect"
	"testing"

	"collation-sealer/internal/domain"
)

func TestGenerateDiscrepanciesDeterministic(t *testing.T) {
	batch, err := domain.NewBatch("B-1", "书名", "版本", 1, 1, "负责人")
	if err != nil {
		t.Fatal(err)
	}
	batch.Transcriptions[1] = map[string]domain.TranscriptionPage{
		"A": {BatchID: "B-1", PageNo: 1, Slot: "A", Submitter: "甲", Lines: []domain.TextLine{{LineNo: 1, Text: "天地玄黄", X: 10, Y: 20}, {LineNo: 2, Text: "宇宙洪荒"}}},
		"B": {BatchID: "B-1", PageNo: 1, Slot: "B", Submitter: "乙", Lines: []domain.TextLine{{LineNo: 1, Text: "天地元黄", X: 10, Y: 20}, {LineNo: 2, Text: "宇宙洪荒"}}},
	}
	first, err := GenerateDiscrepancies(batch)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateDiscrepancies(batch)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("差异生成不稳定: %#v != %#v", first, second)
	}
	if len(first) != 1 {
		t.Fatalf("差异数 = %d，期望 1", len(first))
	}
	if first[0].LeftReading != "玄" || first[0].RightReading != "元" || first[0].CharStart != 2 {
		t.Fatalf("差异定位错误: %#v", first[0])
	}
}

func TestBuildCandidateAppliesDecision(t *testing.T) {
	batch, _ := domain.NewBatch("B-2", "书名", "版本", 1, 1, "负责人")
	batch.Transcriptions[1] = map[string]domain.TranscriptionPage{
		"A": {Submitter: "甲", Lines: []domain.TextLine{{LineNo: 1, Text: "天地玄黄"}}},
		"B": {Submitter: "乙", Lines: []domain.TextLine{{LineNo: 1, Text: "天地元黄"}}},
	}
	diffs, err := GenerateDiscrepancies(batch)
	if err != nil {
		t.Fatal(err)
	}
	diffs[0].Decision = "玄"
	diffs[0].DecisionReason = "依据"
	diffs[0].Status = "DECIDED"
	batch.Discrepancies = diffs
	candidate, err := BuildCandidate(batch)
	if err != nil {
		t.Fatal(err)
	}
	if got := candidate[1][0].Text; got != "天地玄黄" {
		t.Fatalf("候选文本 = %q", got)
	}
	batch.Discrepancies[0].Decision = "元"
	candidate, err = BuildCandidate(batch)
	if err != nil {
		t.Fatal(err)
	}
	if got := candidate[1][0].Text; got != "天地元黄" {
		t.Fatalf("候选文本 = %q", got)
	}
}
