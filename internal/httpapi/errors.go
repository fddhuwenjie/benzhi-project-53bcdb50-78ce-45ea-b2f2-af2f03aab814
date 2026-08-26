package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"collation-sealer/internal/domain"
)

func writeError(w http.ResponseWriter, err error) {
	var de *domain.Error
	if errors.As(err, &de) {
		status := statusForCode(de.Code)
		body := apiError{Code: de.Code, Message: de.Message, Details: de.Details}
		if de.Code == "revision_conflict" && de.Details != nil {
			if revision, ok := de.Details["current_revision"].(int64); ok {
				body.CurrentRevision = &revision
			} else if number, ok := de.Details["current_revision"].(float64); ok {
				value := int64(number)
				body.CurrentRevision = &value
			}
		}
		writeJSON(w, status, errorEnvelope{Error: body})
		return
	}
	if strings.Contains(err.Error(), "request body too large") || strings.Contains(err.Error(), "http: request body too large") {
		writeJSON(w, http.StatusRequestEntityTooLarge, errorEnvelope{Error: apiError{Code: "body_too_large", Message: "请求体超过 2 MiB 限制"}})
		return
	}
	var decodeErr *decodeError
	if errors.As(err, &decodeErr) {
		writeJSON(w, http.StatusBadRequest, errorEnvelope{Error: apiError{Code: "invalid_json", Message: "请求体必须是字段严格匹配的 JSON 对象", Details: map[string]any{"cause": err.Error()}}})
		return
	}
	slog.Error("HTTP 请求处理失败", "error", err)
	writeJSON(w, http.StatusInternalServerError, errorEnvelope{Error: apiError{Code: "internal_error", Message: "服务内部错误"}})
}

func statusForCode(code string) int {
	switch code {
	case "not_found", "discrepancy_not_found", "defect_not_found":
		return http.StatusNotFound
	case "validation_error":
		return http.StatusBadRequest
	case "revision_conflict", "request_id_reused", "batch_exists", "transcription_exists", "submitter_not_independent", "opinion_exists", "opinion_required", "wrong_status", "invalid_transition", "transcription_incomplete", "decision_incomplete", "candidate_incomplete", "seal_gate_failed", "page_incomplete", "defects_open", "not_sealed", "owner_required", "defect_already_closed", "historical_defect", "manifest_digest_mismatch":
		return http.StatusConflict
	case "batch_sealed":
		return http.StatusLocked
	default:
		return http.StatusUnprocessableEntity
	}
}
