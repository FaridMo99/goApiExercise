package service

import (
	"context"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

type CarService struct {
	repo repo.CarRepository
}

type CarOperations interface {
	GetAll(ctx context.Context) ([]domain.Car, error)
	GetByID(ctx context.Context, carID string) (domain.Car, error)
	Create(ctx context.Context, car domain.Car) error
	Update(ctx context.Context, car domain.Car) error
	Delete(ctx context.Context, carID string) error
}

func NewCarService(repo repo.CarRepository) *CarService {
	return &CarService{repo:repo}
}

func (cs *CarService) GetAll(ctx context.Context) ([]domain.Car, error) {
	return nil, nil
}

func (cs *CarService) GetByID(ctx context.Context, carID string) (domain.Car, error) {
	return domain.Car{}, nil
}

func (cs *CarService) Create(ctx context.Context, car domain.Car) error {
	return nil
}

func (cs *CarService) Update(ctx context.Context, car domain.Car) error {
	return  nil
}

func (cs *CarService) Delete(ctx context.Context, carID string) error {
	return nil
}

// validate request and do ops