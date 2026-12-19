package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
)

type CarRepository struct {
	Db *sql.DB
}

func NewCarRepository(db *sql.DB) *CarRepository {
	return &CarRepository{Db: db}
}

type CarStore interface {
	GetAll(ctx context.Context) ([]domain.Car, error)
	GetByID(ctx context.Context, carID string) (domain.Car, error)
	Create(ctx context.Context, car domain.Car) error
	Update(ctx context.Context, car domain.Car) error
	Delete(ctx context.Context, carID string) error
}

func (cr *CarRepository) GetAll(ctx context.Context) ([]domain.Car, error) {
	rows, err := cr.Db.QueryContext(ctx, "SELECT * FROM car")

	if err != nil {
		return []domain.Car{}, fmt.Errorf("querying db failed: %w", err)
	}
	defer rows.Close()

	var cars []domain.Car

	for rows.Next() {
		var car domain.Car

		err := rows.Scan(&car)

		if err != nil {
			return []domain.Car{}, fmt.Errorf("scanning row failed: %w", err)
		}
		cars = append(cars, car)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cars: %w", err)
	}

	return cars, nil
}

func (cr *CarRepository) GetByID(ctx context.Context, carId string) (domain.Car, error) {
	row := cr.Db.QueryRowContext(ctx, "SELECT * FROM cars WHERE id = $1", carId)

	var car domain.Car

	err := row.Scan(&car)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Car{}, fmt.Errorf("car %s: %w", carId, err)
		}
		return domain.Car{}, fmt.Errorf("get car by id: %w", err)
	}

	return car, nil
}

func (cr *CarRepository) Create(ctx context.Context, car domain.Car) error {
	const query = `INSERT INTO cars (id, brand, year, model, color, imageUrl) VALUES ($1, $2, $3, $4, $5, $6)`
	if _, err := cr.Db.ExecContext(ctx, query, car.Id, car.Brand, car.Year, car.Model, car.Color, car.ImageUrl); err != nil {
		return fmt.Errorf("create car: %w", err)
	}
	return nil
}

func (cr *CarRepository) Update(ctx context.Context, car domain.Car) error {
	const query = `UPDATE cars SET brand = $2, model = $3, year = $4, color = $5, imageUrl = $6 WHERE id = $1`
	res, err := cr.Db.ExecContext(ctx, query, car.Id, car.Brand, car.Model, car.Year, car.Color, car.ImageUrl)
	if err != nil {
		return fmt.Errorf("update car: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (cr *CarRepository) Delete(ctx context.Context, carId string) error {
	const query = `DELETE FROM cars WHERE id = $1`
	res, err := cr.Db.ExecContext(ctx, query, carId)
	if err != nil {
		return fmt.Errorf("delete car: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
