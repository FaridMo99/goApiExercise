package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/service"
)

const maxCarBodyBytes int64 = 1 << 20 // 1 MiB

type CarHandler struct {
	cars service.CarOperations
}

func NewCarHandler(cars service.CarOperations) *CarHandler {
	return &CarHandler{cars: cars}
}

func (h *CarHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	cars, err := h.cars.GetAll(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	if cars == nil {
		cars = []domain.Car{}
	}

	writeJSON(w, http.StatusOK, cars)
}

func (h *CarHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	car, err := h.cars.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, car)
}

func (h *CarHandler) Create(w http.ResponseWriter, r *http.Request) {
	var car domain.Car
	if err := decodeCarBody(w, r, &car); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if err := h.cars.Create(r.Context(), car); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, car)
}

func (h *CarHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	var car domain.Car
	if err := decodeCarBody(w, r, &car); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if car.Id != "" && car.Id != id {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "path id and body id do not match"})
		return
	}
	car.Id = id

	if err := h.cars.Update(r.Context(), car); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, car)
}

func (h *CarHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	if err := h.cars.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeCarBody(w http.ResponseWriter, r *http.Request, dst *domain.Car) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxCarBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON payload")
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}
