package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/service"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		log.Printf("encode json: %v", err)
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrMissingField),
		errors.Is(err, service.ErrInvalidField),
		errors.Is(err, service.ErrInvalidAge),
		errors.Is(err, service.ErrInvalidYear),
		errors.Is(err, service.ErrInvalidCarID),
		errors.Is(err, service.ErrInvalidUserID),
		errors.Is(err, service.ErrNoChangedFields):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})

	case errors.Is(err, service.ErrNotFound),
		errors.Is(err, service.ErrCarNotFound),
		errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})

	case errors.Is(err, service.ErrCarAlreadyExists):
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})

	default:
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}
