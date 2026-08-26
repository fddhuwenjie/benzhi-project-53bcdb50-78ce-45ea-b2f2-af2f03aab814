package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/httpapi"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

type checkEnvelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code string `json:"code"`
	} `json:"error,omitempty"`
}

type checkResult struct {
	BatchID  string             `json:"batch_id"`
	Revision int64              `json:"revision"`
	Status   domain.BatchStatus `json:"status"`
}

func runSelfCheck(addr string) error {
	dir, err := os.MkdirTemp("", "collation-sealer-selfcheck-")
	if err != nil {
		return fmt.Errorf("创建自检数据目录: %w", err)
	}
	defer os.RemoveAll(dir)
	repository, err := store.Open(dir)
	if err != nil {
		return err
	}
	application := service.New(repository)
	server := httpapi.NewServer(addr, httpapi.NewHandler(application).Routes())
	listener, err := httpapi.Listen(server)
	if err != nil {
		return fmt.Errorf("自检监听 %s: %w", addr, err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() { _ = httpapi.Shutdown(server); <-done }()
	client := &http.Client{Timeout: 5 * time.Second}
	base := "http://" + addr
	if err := waitReady(client, base); err != nil {
		return err
	}
	create := map[string]any{"request_id": "sc-create", "expected_revision": 0, "id": "SELF-CHECK", "title": "自检古籍", "edition_note": "内置闭环验证本", "page_start": 1, "page_end": 1, "owner": "负责人甲"}
	result, status, err := checkCommand(client, http.MethodPost, base+"/api/v1/batches", create)
	if err != nil || status != http.StatusCreated {
		return fmt.Errorf("自检建档失败: status=%d err=%w", status, err)
	}
	replayed, replayStatus, err := checkCommand(client, http.MethodPost, base+"/api/v1/batches", create)
	if err != nil || replayStatus != http.StatusCreated || replayed.Revision != result.Revision {
		return fmt.Errorf("自检幂等重放失败")
	}
	result, err = selfCheckTranscription(client, base, result, "A", "录入甲", "天地玄黄")
	if err != nil {
		return err
	}
	result, err = selfCheckTranscription(client, base, result, "B", "录入乙", "天地元黄")
	if err != nil {
		return err
	}
	batch, err := fetchBatch(client, base)
	if err != nil || len(batch.Discrepancies) != 1 {
		return fmt.Errorf("自检差异生成失败: %w", err)
	}
	discrepancyID := batch.Discrepancies[0].ID
	opinion := map[string]any{"request_id": "sc-opinion", "expected_revision": result.Revision, "discrepancy_id": discrepancyID, "expert": "专家甲", "adopt": "LEFT", "evidence": "底本字形与文义一致", "confidence": 0.95}
	result, _, err = checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/opinions", opinion)
	if err != nil {
		return fmt.Errorf("自检专家意见失败: %w", err)
	}
	decision := map[string]any{"request_id": "sc-decision", "expected_revision": result.Revision, "discrepancy_id": discrepancyID, "decision": "玄", "reason": "采纳底本及专家依据"}
	result, _, err = checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/decisions", decision)
	if err != nil || result.Status != domain.StatusSampleCheck {
		return fmt.Errorf("自检裁决失败: %w", err)
	}
	batch, err = fetchBatch(client, base)
	if err != nil || batch.Inspection == nil || len(batch.Inspection.SamplePoints) == 0 {
		return fmt.Errorf("自检样本生成失败: %w", err)
	}
	var points []map[string]any
	for _, point := range batch.Inspection.SamplePoints {
		points = append(points, map[string]any{"point_id": point.ID, "passed": true, "note": "复核一致"})
	}
	inspection := map[string]any{"request_id": "sc-inspect", "expected_revision": result.Revision, "inspector": "质检甲", "results": points}
	result, _, err = checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/inspection/results", inspection)
	if err != nil {
		return fmt.Errorf("自检抽检失败: %w", err)
	}
	seal := map[string]any{"request_id": "sc-seal", "expected_revision": result.Revision, "signed_by": "负责人甲"}
	result, _, err = checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/seal", seal)
	if err != nil || result.Status != domain.StatusSealed {
		return fmt.Errorf("自检封存失败: %w", err)
	}
	if err := verifyEvidence(client, base); err != nil {
		return err
	}
	locked := map[string]any{"request_id": "sc-locked", "expected_revision": result.Revision, "page_no": 1, "slot": "A", "submitter": "录入甲", "lines": []map[string]any{{"line_no": 1, "text": "禁止改写"}}}
	_, lockedStatus, _ := checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/transcriptions", locked)
	if lockedStatus != http.StatusLocked {
		return fmt.Errorf("自检封存只读失败: status=%d", lockedStatus)
	}
	if err := repository.Verify(); err != nil {
		return fmt.Errorf("自检审计完整性失败: %w", err)
	}
	fmt.Println("自检通过：双录、差异、意见、裁决、抽检、封存、证据和只读门禁均有效")
	return nil
}

func waitReady(client *http.Client, base string) error {
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		response, err := client.Get(base + "/health/ready")
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("自检服务未能就绪")
}

func selfCheckTranscription(client *http.Client, base string, previous checkResult, slot, submitter, text string) (checkResult, error) {
	body := map[string]any{"request_id": "sc-transcription-" + slot, "expected_revision": previous.Revision, "page_no": 1, "slot": slot, "submitter": submitter, "lines": []map[string]any{{"line_no": 1, "text": text, "x": 10, "y": 20}}}
	result, _, err := checkCommand(client, http.MethodPost, base+"/api/v1/batches/SELF-CHECK/transcriptions", body)
	if err != nil {
		return checkResult{}, fmt.Errorf("自检录文 %s 失败: %w", slot, err)
	}
	return result, nil
}

func checkCommand(client *http.Client, method, url string, body any) (checkResult, int, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return checkResult{}, 0, err
	}
	request, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return checkResult{}, 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return checkResult{}, 0, err
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		return checkResult{}, response.StatusCode, err
	}
	var envelope checkEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return checkResult{}, response.StatusCode, err
	}
	if response.StatusCode >= 300 {
		code := "unknown"
		if envelope.Error != nil {
			code = envelope.Error.Code
		}
		return checkResult{}, response.StatusCode, fmt.Errorf("API 错误 %s", code)
	}
	var result checkResult
	if err := json.Unmarshal(envelope.Data, &result); err != nil {
		return checkResult{}, response.StatusCode, err
	}
	return result, response.StatusCode, nil
}

func fetchBatch(client *http.Client, base string) (*domain.CollationBatch, error) {
	response, err := client.Get(base + "/api/v1/batches/SELF-CHECK")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	var envelope checkEnvelope
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return nil, err
	}
	var batch domain.CollationBatch
	if err := json.Unmarshal(envelope.Data, &batch); err != nil {
		return nil, err
	}
	return &batch, nil
}

func verifyEvidence(client *http.Client, base string) error {
	response, err := client.Get(base + "/api/v1/batches/SELF-CHECK/evidence")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("自检证据查询状态为 %d", response.StatusCode)
	}
	var envelope checkEnvelope
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return err
	}
	var evidence domain.EvidencePackage
	if err := json.Unmarshal(envelope.Data, &evidence); err != nil {
		return err
	}
	if evidence.Manifest == nil || evidence.Manifest.ManifestDigest == "" || len(evidence.AuditEvents) < 1 {
		return errors.New("自检证据包不完整")
	}
	return nil
}
