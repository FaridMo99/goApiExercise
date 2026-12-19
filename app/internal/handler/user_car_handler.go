package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/service"
)

const maxUserCarBodyBytes int64 = 1 << 20

type UserCarHandler struct {
	userCars service.UserCarOperations
}

func NewUserCarHandler(userCars service.UserCarOperations) *UserCarHandler {
	return &UserCarHandler{userCars: userCars}
}

func (h *UserCarHandler) GetAllCars(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		writeError(w, service.ErrInvalidUserID)
		return
	}

	cars, err := h.userCars.GetAllCarsByUserID(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	if cars == nil {
		cars = []domain.Car{}
	}

	writeJSON(w, http.StatusOK, cars)
}

func (h *UserCarHandler) GetCarByUserIdandCarId(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		writeError(w, service.ErrInvalidUserID)
		return
	}

	carID := r.PathValue("carId")
	if carID == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	car, err := h.userCars.GetCarByUserIDandCarID(r.Context(), userID, carID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, car)
}

func (h *UserCarHandler) CreateCar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		writeError(w, service.ErrInvalidUserID)
		return
	}

	var car domain.Car
	if err := decodeUserCarBody(w, r, &car); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if err := h.userCars.CreateCar(r.Context(), car, userID); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, car)
}

func (h *UserCarHandler) UpdateCar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		writeError(w, service.ErrInvalidUserID)
		return
	}

	carID := r.PathValue("carId")
	if carID == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	var car domain.Car
	if err := decodeUserCarBody(w, r, &car); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if car.Id != "" && car.Id != carID {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "path carId and body id do not match"})
		return
	}
	car.Id = carID

	if err := h.userCars.UpdateCar(r.Context(), car, userID); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, car)
}

func (h *UserCarHandler) DeleteCar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		writeError(w, service.ErrInvalidUserID)
		return
	}

	carID := r.PathValue("carId")
	if carID == "" {
		writeError(w, service.ErrInvalidCarID)
		return
	}

	if err := h.userCars.DeleteCar(r.Context(), carID, userID); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeUserCarBody(w http.ResponseWriter, r *http.Request, dst *domain.Car) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxUserCarBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON payload")
	}

	// Reject trailing JSON values after the first object.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}
