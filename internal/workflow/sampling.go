package workflow

import (
	"encoding/hex"
	"fmt"
	"sort"

	"collation-sealer/internal/domain"
)

func NewInspection(batch *domain.CollationBatch) (*domain.SampleInspection, error) {
	if len(batch.CandidatePages) == 0 || !batch.DecisionsComplete() {
		return nil, domain.Conflict("candidate_incomplete", "候选定稿尚未完整生成")
	}
	type candidate struct {
		PageNo int    `json:"page_no"`
		LineNo int    `json:"line_no"`
		Text   string `json:"text"`
	}
	var all []candidate
	for page, lines := range batch.CandidatePages {
		for _, line := range lines {
			all = append(all, candidate{PageNo: page, LineNo: line.LineNo, Text: domain.NormalizeText(line.Text)})
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].PageNo != all[j].PageNo {
			return all[i].PageNo < all[j].PageNo
		}
		return all[i].LineNo < all[j].LineNo
	})
	seed, err := domain.DigestValue(all)
	if err != nil {
		return nil, err
	}
	count := len(all) / 5
	if count < 1 {
		count = 1
	}
	if count > 20 {
		count = 20
	}
	chosen := make(map[int]bool)
	points := make([]domain.SamplePoint, 0, count)
	for offset := 0; len(points) < count; offset += 4 {
		segment := seed[offset%len(seed):]
		if len(segment) < 4 {
			segment += seed
		}
		value, _ := hex.DecodeString(segment[:4])
		idx := int(value[0])<<8 | int(value[1])
		idx = (idx + len(points)*17) % len(all)
		if chosen[idx] {
			continue
		}
		chosen[idx] = true
		item := all[idx]
		points = append(points, domain.SamplePoint{
			ID: fmt.Sprintf("S-%02d-%s", len(points)+1, seed[:8]), PageNo: item.PageNo,
			LineNo: item.LineNo, Expected: item.Text,
		})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].PageNo != points[j].PageNo {
			return points[i].PageNo < points[j].PageNo
		}
		return points[i].LineNo < points[j].LineNo
	})
	round := len(batch.InspectionRounds) + 1
	if batch.Inspection != nil {
		round++
	}
	return &domain.SampleInspection{BatchID: batch.ID, Round: round, SeedDigest: seed, SamplePoints: points, Result: "PENDING"}, nil
}
