package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"collation-sealer/internal/service"
)

type Handler struct{ service *service.Service }

func NewHandler(application *service.Service) *Handler { return &Handler{service: application} }

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/ready", h.Readiness)
	mux.HandleFunc("POST /api/v1/batches", h.CreateBatch)
	mux.HandleFunc("GET /api/v1/batches", h.ListBatches)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}", h.GetBatch)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/transcriptions", h.SubmitTranscription)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}/transcriptions/coverage", h.GetCoverage)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}/discrepancies", h.GetDiscrepancies)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/opinions", h.AddOpinion)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/decisions", h.Decide)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/sample-check/prepare", h.PrepareSample)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}/inspection", h.GetInspection)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}/audit", h.GetAudit)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/inspection/results", h.RecordInspection)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/defects/close", h.CloseDefect)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/inspection/reinspect", h.BeginReinspection)
	mux.HandleFunc("POST /api/v1/batches/{batch_id}/seal", h.Seal)
	mux.HandleFunc("GET /api/v1/batches/{batch_id}/evidence", h.GetEvidence)
	return recoverMiddleware(&protocolMux{mux: mux})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("HTTP 处理发生 panic", "panic", recovered, "path", r.URL.Path)
				writeJSON(w, http.StatusInternalServerError, errorEnvelope{Error: apiError{Code: "internal_error", Message: "服务内部错误"}})
			}
			slog.Debug("HTTP 请求完成", "method", r.Method, "path", r.URL.Path, "duration", time.Since(started))
		}()
		next.ServeHTTP(w, r)
	})
}
