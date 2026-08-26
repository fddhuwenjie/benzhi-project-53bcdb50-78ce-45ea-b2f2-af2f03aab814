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
	data, err := json.Marshal(batch)
	if err != nil {
		return nil, err
	}
	var clone CollationBatch
	if err := json.Unmarshal(data, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}
