package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"collation-sealer/internal/domain"
	"collation-sealer/internal/service"
)

func (h *Handler) Readiness(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Ready(); err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) CreateBatch(w http.ResponseWriter, r *http.Request) {
	var command service.CreateBatchCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.service.CreateBatch(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, result)
}

func (h *Handler) ListBatches(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := parseLimit(q.Get("limit"))
	if err != nil {
		writeError(w, err)
		return
	}
	batches, err := h.service.QueryBatches(service.BatchListQuery{Status: q.Get("status"), Owner: q.Get("owner"), Title: q.Get("title"), Cursor: q.Get("cursor"), Limit: limit})
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, batches)
}

func parseLimit(value string) (int, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	n, e := strconv.Atoi(value)
	if e != nil {
		return 0, domain.Invalid("limit", "条数必须是整数")
	}
	if n == 0 {
		return -1, nil
	}
	return n, nil
}

func (h *Handler) GetBatch(w http.ResponseWriter, r *http.Request) {
	batch, err := h.service.GetBatch(r.PathValue("batch_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, batch)
}

func (h *Handler) GetDiscrepancies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := 0
	var err error
	if q.Get("page") != "" {
		page, err = strconv.Atoi(q.Get("page"))
		if err != nil {
			writeError(w, domain.Invalid("page", "页码必须是整数"))
			return
		}
	}
	limit, err := parseLimit(q.Get("limit"))
	if err != nil {
		writeError(w, err)
		return
	}
	var has, disputed *bool
	opinionValue := q.Get("has_opinion")
	if opinionValue == "" {
		opinionValue = q.Get("expert_submitted")
	}
	if opinionValue != "" {
		v, e := strconv.ParseBool(opinionValue)
		if e != nil {
			writeError(w, domain.Invalid("has_opinion", "必须是布尔值"))
			return
		}
		has = &v
	}
	if q.Get("disputed") != "" {
		v, e := strconv.ParseBool(q.Get("disputed"))
		if e != nil {
			writeError(w, domain.Invalid("disputed", "必须是布尔值"))
			return
		}
		disputed = &v
	}
	result, err := h.service.QueryDiscrepancies(r.PathValue("batch_id"), service.DiscrepancyQuery{Page: page, Status: q.Get("status"), HasOpinion: has, Expert: q.Get("expert"), Disputed: disputed, Cursor: q.Get("cursor"), Limit: limit})
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) GetCoverage(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Coverage(r.PathValue("batch_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) GetInspection(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.Quality(r.PathValue("batch_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, view)
}

func (h *Handler) GetEvidence(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, to := 0, 0
	var err error
	if q.Get("from") != "" {
		from, err = strconv.Atoi(q.Get("from"))
		if err != nil {
			writeError(w, domain.Invalid("from", "页码必须是整数"))
			return
		}
	}
	if q.Get("to") != "" {
		to, err = strconv.Atoi(q.Get("to"))
		if err != nil {
			writeError(w, domain.Invalid("to", "页码必须是整数"))
			return
		}
	}
	var evidence any
	expectedDigest := q.Get("expected_manifest_digest")
	if expectedDigest == "" {
		expectedDigest = q.Get("manifest_digest")
	}
	if from != 0 || to != 0 || expectedDigest != "" {
		evidence, err = h.service.VerifyEvidence(r.PathValue("batch_id"), from, to, expectedDigest)
	} else {
		evidence, err = h.service.Evidence(r.PathValue("batch_id"))
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, evidence)
}

func (h *Handler) GetAudit(w http.ResponseWriter, r *http.Request) {
	events, err := h.service.Audit(r.PathValue("batch_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, events)
}
