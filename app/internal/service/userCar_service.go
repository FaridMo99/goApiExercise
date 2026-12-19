package service

import (
	"context"
	"fmt"
	"time"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

type UserCarService struct {
	repo repo.UserCarRepository
}

type UserCarOperations interface{
	GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error)
	GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error)
	CreateCar(ctx context.Context, car domain.Car, userID string) error
	UpdateCar(ctx context.Context, car domain.Car, userID string) error
	DeleteCar(ctx context.Context, carID string, userID string) error
}

func NewUserCarService(repo repo.UserCarRepository) *UserCarService {
	return &UserCarService{repo:repo}
}

func (ucs *UserCarService) GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error) {
	if userID == "" {
		return nil,fmt.Errorf("%w: userId", ErrMissingField)
	}

	return ucs.repo.GetAllCarsByUserID(ctx, userID)
}

func (ucs *UserCarService) GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error) {

	if userID == "" {
		return domain.Car{}, fmt.Errorf("%w: userId", ErrMissingField)
	}

	if carID == "" {
		return domain.Car{}, fmt.Errorf("%w: carId", ErrMissingField)
	}

	return ucs.GetCarByUserIDandCarID(ctx, userID, carID)
}

func (ucs *UserCarService) CreateCar(ctx context.Context, car domain.Car, userID string) error {
		if userID == "" {
		return fmt.Errorf("%w: userId", ErrMissingField)
	}

	if car.Id == "" {
		return fmt.Errorf("%w: carId", ErrMissingField)
	}
	if car.Brand == "" {
		return fmt.Errorf("%w: brand", ErrMissingField)
	}

	if car.Color == "" {
		return fmt.Errorf("%w: color", ErrMissingField)
	}

	if car.ImageUrl == "" {
		return fmt.Errorf("%w: imageUrl", ErrMissingField)
	}

	if car.Model == "" {
		return fmt.Errorf("%w: model", ErrMissingField)
	}
	
	if car.Year > time.Now().Year() {
		return fmt.Errorf("%w: year", ErrMissingField)
	}


	return ucs.repo.CreateCar(ctx, car, userID)
}

func (ucs *UserCarService) UpdateCar(ctx context.Context, car domain.Car, userID string) error {
	if car.Id == "" {
		return fmt.Errorf("%w: carId", ErrMissingField)
	}

	if car.Id == "" {
		return fmt.Errorf("%w: userId", ErrMissingField)
	}

	if car.Brand == "" && car.Year == 0 && car.Color == "" && car.ImageUrl == "" && car.Model == "" {
		return ErrNoChangedFields
	}

	return ucs.repo.UpdateCar(ctx, car, userID)
}

func (ucs *UserCarService) DeleteCar(ctx context.Context, carID string, userID string) error {
	if carID == "" {
		return fmt.Errorf("%w: carId", ErrMissingField)
	}

		if userID == "" {
		return fmt.Errorf("%w: userId", ErrMissingField)
	}

	return ucs.repo.DeleteCar(ctx, carID, userID)
}
