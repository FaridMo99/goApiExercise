package repo

import (
	"context"
	"database/sql"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
)

type UserCarRepository struct {
	db *sql.DB
}

func NewUserCarRepository(db *sql.DB) *UserCarRepository {
	return &UserCarRepository{db: db}
}

type UserCarStore interface {
	GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error)
	GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error)
	CreateCar(ctx context.Context, car domain.Car, userID string) error
	UpdateCar(ctx context.Context, car domain.Car, userID string) error
	DeleteCar(ctx context.Context, carID string, userID string) error
}

func (ucr *UserCarRepository) GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error){
 return nil,nil
}

func (ucr *UserCarRepository) GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error){
 return domain.Car{},nil
}

func (ucr *UserCarRepository) CreateCar(ctx context.Context, car domain.Car, userID string) error{
 return nil
}

func (ucr *UserCarRepository) UpdateCar(ctx context.Context, car domain.Car, userID string) error{
 return nil
}

func (ucr *UserCarRepository) DeleteCar(ctx context.Context, carID string, userID string) error{
 return nil
}