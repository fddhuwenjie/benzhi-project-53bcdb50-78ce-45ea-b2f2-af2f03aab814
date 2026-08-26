package workflow

import (
	"fmt"
	"sort"

	"collation-sealer/internal/domain"
)

func Coverage(batch *domain.CollationBatch) domain.CoverageSummary {
	result := domain.CoverageSummary{Pages: make([]domain.CoveragePage, 0, batch.PageEnd-batch.PageStart+1)}
	result.TotalSlots = (batch.PageEnd - batch.PageStart + 1) * 2
	for page := batch.PageStart; page <= batch.PageEnd; page++ {
		item := domain.CoveragePage{PageNo: page, Slots: map[string]domain.CoverageSlot{}}
		for _, slot := range []string{"A", "B"} {
			entry, ok := batch.Transcriptions[page][slot]
			if ok {
				item.Slots[slot] = domain.CoverageSlot{Present: true, Submitter: entry.Submitter, LineCount: len(entry.Lines), ContentHash: entry.ContentHash}
				result.CompletedSlots++
				if entry.Submitter == "" {
					item.Errors = append(item.Errors, fmt.Sprintf("%d:%s:submitter_missing", page, slot))
					result.Errors = append(result.Errors, map[string]any{"page_no": page, "slot": slot, "code": "submitter_missing"})
				}
				if entry.PageNo != page {
					item.Errors = append(item.Errors, fmt.Sprintf("%d:%s:page_mismatch", page, slot))
					result.Errors = append(result.Errors, map[string]any{"page_no": page, "slot": slot, "code": "page_mismatch"})
				}
				seen := map[int]bool{}
				for _, line := range entry.Lines {
					if line.LineNo <= 0 || seen[line.LineNo] {
						item.Errors = append(item.Errors, fmt.Sprintf("%d:%s:line_not_unique", page, slot))
						result.Errors = append(result.Errors, map[string]any{"page_no": page, "slot": slot, "code": "line_not_unique"})
						break
					}
					seen[line.LineNo] = true
				}
			} else {
				item.Slots[slot] = domain.CoverageSlot{}
				result.Missing = append(result.Missing, fmt.Sprintf("%d:%s", page, slot))
				item.MissingSlots = append(item.MissingSlots, slot)
			}
		}
		if a, ok := batch.Transcriptions[page]["A"]; ok {
			if b, ok := batch.Transcriptions[page]["B"]; ok && a.Submitter == b.Submitter {
				item.Errors = append(item.Errors, fmt.Sprintf("%d:%s:submitter_not_independent", page, "A/B"))
				result.Errors = append(result.Errors, map[string]any{"page_no": page, "code": "submitter_not_independent"})
			}
		}
		result.Pages = append(result.Pages, item)
	}
	if result.TotalSlots > 0 {
		result.CompletionRatio = float64(result.CompletedSlots) / float64(result.TotalSlots)
	}
	result.CanComplete = result.CompletedSlots == result.TotalSlots && len(result.Errors) == 0
	return result
}

func SortDiscrepancies(items []domain.Discrepancy) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.PageNo != b.PageNo {
			return a.PageNo < b.PageNo
		}
		if a.LineNo != b.LineNo {
			return a.LineNo < b.LineNo
		}
		if a.CharStart != b.CharStart {
			return a.CharStart < b.CharStart
		}
		return a.ID < b.ID
	})
}
