package httpapi

import (
	"net/http"

	"collation-sealer/internal/service"
)

func (h *Handler) SubmitTranscription(w http.ResponseWriter, r *http.Request) {
	var command service.SubmitTranscriptionCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.SubmitTranscriptionContext(r.Context(), command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) AddOpinion(w http.ResponseWriter, r *http.Request) {
	var command service.AddOpinionCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.AddOpinion(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) Decide(w http.ResponseWriter, r *http.Request) {
	var command service.DecideCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.Decide(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) PrepareSample(w http.ResponseWriter, r *http.Request) {
	var command service.PrepareSampleCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.PrepareSample(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) RecordInspection(w http.ResponseWriter, r *http.Request) {
	var command service.InspectCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.Inspect(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) CloseDefect(w http.ResponseWriter, r *http.Request) {
	var command service.CloseDefectCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.CloseDefect(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) BeginReinspection(w http.ResponseWriter, r *http.Request) {
	var command service.BeginReinspectionCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.BeginReinspection(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (h *Handler) Seal(w http.ResponseWriter, r *http.Request) {
	var command service.SealCommand
	if err := decodeJSON(w, r, &command); err != nil {
		writeError(w, err)
		return
	}
	command.BatchID = r.PathValue("batch_id")
	result, err := h.service.Seal(command)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
}
