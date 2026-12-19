package service

import (
	"context"
	"fmt"
	"time"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

type CarService struct {
	repo repo.CarStore
}

type CarOperations interface {
	GetAll(ctx context.Context) ([]domain.Car, error)
	GetByID(ctx context.Context, carID string) (domain.Car, error)
	Create(ctx context.Context, car domain.Car) error
	Update(ctx context.Context, car domain.Car) error
	Delete(ctx context.Context, carID string) error
}

func NewCarService(repo repo.CarStore) *CarService {
	return &CarService{repo:repo}
}

func (cs *CarService) GetAll(ctx context.Context) ([]domain.Car, error) {
	return cs.repo.GetAll(ctx)
}

func (cs *CarService) GetByID(ctx context.Context, carID string) (domain.Car, error) {
		if carID == "" {
		return domain.Car{}, fmt.Errorf("%w: id", ErrMissingField)
	}
	return cs.repo.GetByID(ctx, carID)
}

func (cs *CarService) Create(ctx context.Context, car domain.Car) error {
	if car.Id == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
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


	return cs.repo.Create(ctx, car)
}

func (cs *CarService) Update(ctx context.Context, car domain.Car) error {
		if car.Id == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
	}

	if car.Brand == "" && car.Year == 0 && car.Color == "" && car.ImageUrl == "" && car.Model == "" {
		return ErrNoChangedFields
	}

	return cs.repo.Update(ctx, car)
}

func (cs *CarService) Delete(ctx context.Context, carID string) error {
	if carID == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
	}
	return cs.repo.Delete(ctx, carID)
}
