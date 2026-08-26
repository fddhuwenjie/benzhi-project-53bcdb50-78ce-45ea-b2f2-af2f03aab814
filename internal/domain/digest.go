package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func DigestValue(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return DigestBytes(data), nil
}

func NormalizeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\u3000", " ")
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func CanonicalLines(lines []TextLine) []TextLine {
	copyLines := append([]TextLine(nil), lines...)
	sort.Slice(copyLines, func(i, j int) bool { return copyLines[i].LineNo < copyLines[j].LineNo })
	for i := range copyLines {
		copyLines[i].Text = NormalizeText(copyLines[i].Text)
	}
	return copyLines
}

func TranscriptionDigest(pageNo int, slot, submitter string, lines []TextLine) (string, error) {
	return DigestValue(struct {
		PageNo    int        `json:"page_no"`
		Slot      string     `json:"slot"`
		Submitter string     `json:"submitter"`
		Lines     []TextLine `json:"lines"`
	}{pageNo, slot, strings.TrimSpace(submitter), CanonicalLines(lines)})
}

func EventDigest(event AuditEvent) string {
	input := fmt.Sprintf("%d\n%s\n%s\n%s\n%d\n%s\n%s\n%s",
		event.Sequence, event.BatchID, event.RequestID, event.EventType, event.Revision,
		event.PayloadDigest, event.PreviousDigest, event.OccurredAt.UTC().Format("2006-01-02T15:04:05.000000000Z"))
	return DigestBytes([]byte(input))
}

func CloneBatch(batch *CollationBatch) (*CollationBatch, error) {
	if batch == nil {
		return nil, nil
	}
	clone := *batch
	clone.Transcriptions = make(map[int]map[string]TranscriptionPage, len(batch.Transcriptions))
	for pageNo, slots := range batch.Transcriptions {
		// 槽位集合在正常命令路径中只由服务层维护，复制页级索引即可避免重复分配。
		clone.Transcriptions[pageNo] = slots
	}
	clone.Discrepancies = append([]Discrepancy(nil), batch.Discrepancies...)
	clone.CandidatePages = make(map[int][]TextLine, len(batch.CandidatePages))
	for pageNo, lines := range batch.CandidatePages {
		clone.CandidatePages[pageNo] = lines
	}
	clone.InspectionRounds = append([]SampleInspection(nil), batch.InspectionRounds...)
	return &clone, nil
}
