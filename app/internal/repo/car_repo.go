package repo

import (
	"context"
	"database/sql"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
)

type CarRepository struct {
	db *sql.DB
}

func NewCarRepository(db *sql.DB) *CarRepository {
	return &CarRepository{db: db}
}

type CarStore interface {
	GetAll(ctx context.Context) ([]domain.Car, error)
	GetByID(ctx context.Context, carID string) (domain.Car, error)
	Create(ctx context.Context, car domain.Car) error
	Update(ctx context.Context, car domain.Car) error
	Delete(ctx context.Context, carID string) error
}

func (ur *CarRepository) GetAll(ctx context.Context) ([]domain.Car, error){
 return nil,nil
}

func (ur *CarRepository) GetByID(ctx context.Context, carId string) (domain.Car, error){
 return domain.Car{},nil
}

func (ur *CarRepository) Create(ctx context.Context, car domain.Car) error{
 return nil
}

func (ur *CarRepository) Update(ctx context.Context, car domain.Car) error{
 return nil
}

func (ur *CarRepository) Delete(ctx context.Context, carId string) error{
 return nil
}