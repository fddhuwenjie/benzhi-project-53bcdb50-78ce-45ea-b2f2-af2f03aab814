package workflow

import (
	"sort"

	"collation-sealer/internal/domain"
)

func BuildCandidate(batch *domain.CollationBatch) (map[int][]domain.TextLine, error) {
	if !batch.DoubleEntryComplete() {
		return nil, domain.Conflict("transcription_incomplete", "双录尚未齐备")
	}
	if !batch.DecisionsComplete() {
		return nil, domain.Conflict("decision_incomplete", "仍有差异项未完成裁决")
	}
	result := make(map[int][]domain.TextLine)
	for page := batch.PageStart; page <= batch.PageEnd; page++ {
		base := lineMap(batch.Transcriptions[page]["A"].Lines)
		for _, d := range batch.Discrepancies {
			if d.PageNo != page {
				continue
			}
			line := base[d.LineNo]
			line.LineNo = d.LineNo
			line.Text = applyDecision(domain.NormalizeText(line.Text), d)
			base[d.LineNo] = line
		}
		lineNos := make([]int, 0, len(base))
		for n := range base {
			lineNos = append(lineNos, n)
		}
		sort.Ints(lineNos)
		for _, n := range lineNos {
			result[page] = append(result[page], base[n])
		}
	}
	return result, nil
}

func applyDecision(text string, d domain.Discrepancy) string {
	runes := []rune(text)
	start := d.CharStart
	end := start + len([]rune(d.LeftReading))
	if start < 0 || start > len(runes) {
		return text
	}
	if end > len(runes) {
		end = len(runes)
	}
	updated := make([]rune, 0, len(runes)+len([]rune(d.Decision)))
	updated = append(updated, runes[:start]...)
	updated = append(updated, []rune(d.Decision)...)
	updated = append(updated, runes[end:]...)
	return string(updated)
}
