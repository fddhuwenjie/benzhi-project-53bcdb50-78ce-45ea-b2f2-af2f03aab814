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
		copiedSlots := make(map[string]TranscriptionPage, len(slots))
		for slot, page := range slots {
			page.Lines = cloneTextLines(page.Lines)
			copiedSlots[slot] = page
		}
		clone.Transcriptions[pageNo] = copiedSlots
	}
	clone.Discrepancies = make([]Discrepancy, len(batch.Discrepancies))
	for i := range batch.Discrepancies {
		d := batch.Discrepancies[i]
		d.Opinions = append([]ExpertOpinion(nil), batch.Discrepancies[i].Opinions...)
		clone.Discrepancies[i] = d
	}
	clone.CandidatePages = make(map[int][]TextLine, len(batch.CandidatePages))
	for pageNo, lines := range batch.CandidatePages {
		clone.CandidatePages[pageNo] = cloneTextLines(lines)
	}
	if batch.Inspection != nil {
		clone.Inspection = cloneInspection(batch.Inspection)
	}
	clone.InspectionRounds = make([]SampleInspection, len(batch.InspectionRounds))
	for i := range batch.InspectionRounds {
		clone.InspectionRounds[i] = *cloneInspection(&batch.InspectionRounds[i])
	}
	if batch.Manifest != nil {
		manifest := *batch.Manifest
		manifest.PageDigests = append([]PageDigest(nil), batch.Manifest.PageDigests...)
		clone.Manifest = &manifest
	}
	if batch.SealedAt != nil {
		sealedAt := *batch.SealedAt
		clone.SealedAt = &sealedAt
	}
	return &clone, nil
}

func cloneTextLines(lines []TextLine) []TextLine {
	if lines == nil {
		return nil
	}
	return append([]TextLine(nil), lines...)
}

func cloneInspection(inspection *SampleInspection) *SampleInspection {
	if inspection == nil {
		return nil
	}
	copyInspection := *inspection
	copyInspection.SamplePoints = append([]SamplePoint(nil), inspection.SamplePoints...)
	copyInspection.Findings = append([]InspectionFinding(nil), inspection.Findings...)
	if inspection.VerifiedAt != nil {
		verifiedAt := *inspection.VerifiedAt
		copyInspection.VerifiedAt = &verifiedAt
	}
	return &copyInspection
}
