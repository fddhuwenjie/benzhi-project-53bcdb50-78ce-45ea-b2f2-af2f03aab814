package workflow

import (
	"fmt"
	"sort"
	"unicode/utf8"

	"collation-sealer/internal/domain"
)

func GenerateDiscrepancies(batch *domain.CollationBatch) ([]domain.Discrepancy, error) {
	if !batch.DoubleEntryComplete() {
		return nil, domain.Conflict("transcription_incomplete", "全部页面的双录尚未齐备")
	}
	var result []domain.Discrepancy
	for pageNo := batch.PageStart; pageNo <= batch.PageEnd; pageNo++ {
		left := lineMap(batch.Transcriptions[pageNo]["A"].Lines)
		right := lineMap(batch.Transcriptions[pageNo]["B"].Lines)
		lineNos := unionLineNos(left, right)
		for _, lineNo := range lineNos {
			l, lok := left[lineNo]
			r, rok := right[lineNo]
			if !lok {
				l = domain.TextLine{LineNo: lineNo, X: r.X, Y: r.Y}
			}
			if !rok {
				r = domain.TextLine{LineNo: lineNo, X: l.X, Y: l.Y}
			}
			ln := domain.NormalizeText(l.Text)
			rn := domain.NormalizeText(r.Text)
			if ln == rn {
				continue
			}
			start, end, lr, rr := changedSegment(ln, rn)
			idInput := fmt.Sprintf("%s:%d:%d:%d:%s:%s", batch.ID, pageNo, lineNo, start, lr, rr)
			id := "D-" + domain.DigestBytes([]byte(idInput))[:12]
			result = append(result, domain.Discrepancy{
				ID: id, BatchID: batch.ID, PageNo: pageNo, LineNo: lineNo,
				CharStart: start, CharEnd: end, X: coordinate(l.X, r.X), Y: coordinate(l.Y, r.Y),
				LeftReading: lr, RightReading: rr, Context: contextFor(ln, rn, start), Status: "OPEN",
			})
		}
	}
	return result, nil
}

func lineMap(lines []domain.TextLine) map[int]domain.TextLine {
	result := make(map[int]domain.TextLine, len(lines))
	for _, line := range domain.CanonicalLines(lines) {
		result[line.LineNo] = line
	}
	return result
}

func unionLineNos(a, b map[int]domain.TextLine) []int {
	seen := make(map[int]bool)
	for n := range a {
		seen[n] = true
	}
	for n := range b {
		seen[n] = true
	}
	result := make([]int, 0, len(seen))
	for n := range seen {
		result = append(result, n)
	}
	sort.Ints(result)
	return result
}

func changedSegment(left, right string) (int, int, string, string) {
	lr, rr := []rune(left), []rune(right)
	prefix := 0
	for prefix < len(lr) && prefix < len(rr) && lr[prefix] == rr[prefix] {
		prefix++
	}
	ls, rs := len(lr), len(rr)
	for ls > prefix && rs > prefix && lr[ls-1] == rr[rs-1] {
		ls--
		rs--
	}
	end := ls
	if rs > end {
		end = rs
	}
	return prefix, end, string(lr[prefix:ls]), string(rr[prefix:rs])
}

func contextFor(left, right string, start int) string {
	lr := []rune(left)
	from := start - 6
	if from < 0 {
		from = 0
	}
	to := start + 6
	if to > len(lr) {
		to = len(lr)
	}
	context := string(lr[from:to])
	if context == "" {
		context = right
	}
	if utf8.RuneCountInString(context) > 20 {
		return string([]rune(context)[:20])
	}
	return context
}

func coordinate(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}
