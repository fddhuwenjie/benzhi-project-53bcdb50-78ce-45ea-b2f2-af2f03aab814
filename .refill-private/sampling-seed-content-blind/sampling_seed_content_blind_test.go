package sampling_seed_content_blind_test

import (
	"testing"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/workflow"
)

func TestSamplingSeedChangesWithCandidateContent(t *testing.T) {
	makeBatch := func(text string) *domain.CollationBatch {
		batch, err := domain.NewBatch("B", "测试古籍", "测试本", 1, 1, "负责人")
		if err != nil {
			t.Fatal(err)
		}
		batch.CandidatePages[1] = []domain.TextLine{
			{LineNo: 1, Text: text},
			{LineNo: 2, Text: "共同第二行"},
			{LineNo: 3, Text: "共同第三行"},
			{LineNo: 4, Text: "共同第四行"},
			{LineNo: 5, Text: "共同第五行"},
		}
		return batch
	}
	first, err := workflow.NewInspection(makeBatch("甲本文字"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := workflow.NewInspection(makeBatch("乙本文字"))
	if err != nil {
		t.Fatal(err)
	}
	if first.SeedDigest == second.SeedDigest {
		t.Fatalf("TestSamplingSeedChangesWithCandidateContent: 不同候选正文得到相同抽检种子 %s", first.SeedDigest)
	}
}
