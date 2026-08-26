package domain

import (
	"strings"
)

func NewBatch(id, title, edition string, start, end int, owner string) (*CollationBatch, error) {
	if strings.TrimSpace(id) == "" {
		return nil, Invalid("id", "批次标识不能为空")
	}
	if strings.TrimSpace(title) == "" {
		return nil, Invalid("title", "古籍题名不能为空")
	}
	if strings.TrimSpace(edition) == "" {
		return nil, Invalid("edition_note", "版本说明不能为空")
	}
	if start <= 0 || end < start || end-start > 10000 {
		return nil, Invalid("page_range", "页序范围必须为有效的正整数闭区间")
	}
	if strings.TrimSpace(owner) == "" {
		return nil, Invalid("owner", "负责人不能为空")
	}
	return &CollationBatch{
		ID: id, Title: strings.TrimSpace(title), EditionNote: strings.TrimSpace(edition),
		PageStart: start, PageEnd: end, Owner: strings.TrimSpace(owner), Status: StatusDraft,
		Transcriptions: make(map[int]map[string]TranscriptionPage),
		CandidatePages: make(map[int][]TextLine),
	}, nil
}

func (b *CollationBatch) ValidateMutable(expected int64) error {
	if b.Status == StatusSealed {
		return ErrSealed
	}
	if expected != b.Revision {
		return RevisionConflict(expected, b.Revision)
	}
	return nil
}

func ValidateMeta(meta CommandMeta) error {
	if strings.TrimSpace(meta.RequestID) == "" || len(meta.RequestID) > 128 {
		return Invalid("request_id", "request_id 必须为 1 至 128 个字符")
	}
	if meta.ExpectedRevision < 0 {
		return Invalid("expected_revision", "expected_revision 不能为负数")
	}
	return nil
}

func (b *CollationBatch) ValidatePage(page int) error {
	if page < b.PageStart || page > b.PageEnd {
		return Invalid("page_no", "页码不在批次页序范围内")
	}
	return nil
}

func ValidateTranscription(page TranscriptionPage) error {
	if page.Slot != "A" && page.Slot != "B" {
		return Invalid("slot", "录文槽位只能为 A 或 B")
	}
	if strings.TrimSpace(page.Submitter) == "" {
		return Invalid("submitter", "录入者不能为空")
	}
	if len(page.Lines) == 0 {
		return Invalid("lines", "每页至少包含一个行位")
	}
	seen := make(map[int]bool)
	for _, line := range page.Lines {
		if line.LineNo <= 0 || seen[line.LineNo] {
			return Invalid("lines.line_no", "行号必须为不重复的正整数")
		}
		if strings.TrimSpace(line.Text) == "" {
			return Invalid("lines.text", "行文不能为空")
		}
		if line.X < 0 || line.Y < 0 {
			return Invalid("lines.coordinate", "版面坐标不能为负数")
		}
		seen[line.LineNo] = true
	}
	return nil
}

func (b *CollationBatch) DoubleEntryComplete() bool {
	for page := b.PageStart; page <= b.PageEnd; page++ {
		slots := b.Transcriptions[page]
		if len(slots) != 2 || slots["A"].Submitter == "" || slots["B"].Submitter == "" {
			return false
		}
		if slots["A"].Submitter == slots["B"].Submitter {
			return false
		}
	}
	return true
}

func (b *CollationBatch) DecisionsComplete() bool {
	for _, d := range b.Discrepancies {
		if d.Status != "DECIDED" || d.Decision == "" || d.DecisionReason == "" {
			return false
		}
	}
	return true
}

func (b *CollationBatch) InspectionPassed() bool {
	return b.Inspection != nil && b.Inspection.Result == "PASSED" && b.Inspection.VerifiedAt != nil
}
