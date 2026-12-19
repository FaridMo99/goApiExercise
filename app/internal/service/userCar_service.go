package service

import (
	"context"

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
	return nil, nil
}

func (ucs *UserCarService) GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error) {
	return domain.Car{}, nil
}

func (ucs *UserCarService) CreateCar(ctx context.Context, car domain.Car, userID string) error {
	return nil
}

func (ucs *UserCarService) UpdateCar(ctx context.Context, car domain.Car, userID string) error {
	return  nil
}

func (ucs *UserCarService) DeleteCar(ctx context.Context, carID string, userID string) error {
	return nil
}

// validate request and do ops