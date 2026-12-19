package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
)

type UserCarRepository struct {
	Db *sql.DB
}

func NewUserCarRepository(db *sql.DB) *UserCarRepository {
	return &UserCarRepository{Db: db}
}

type UserCarStore interface {
	GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error)
	GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error)
	CreateCar(ctx context.Context, car domain.Car, userID string) error
	UpdateCar(ctx context.Context, car domain.Car, userID string) error
	DeleteCar(ctx context.Context, carID string, userID string) error
}

func (ucr *UserCarRepository) GetAllCarsByUserID(ctx context.Context, userID string) ([]domain.Car, error) {
	const query = `
		SELECT c.id, c.brand, c.model, c.year, c.color, c.image_url
		FROM cars c
		INNER JOIN user_cars uc ON uc.car_id = c.id
		WHERE uc.user_id = $1
		ORDER BY c.id
	`

	rows, err := ucr.Db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query cars for user %s: %w", userID, err)
	}
	defer rows.Close()

	var cars []domain.Car
	for rows.Next() {
		var car domain.Car
		if err := rows.Scan(&car.Id, &car.Brand, &car.Model, &car.Year, &car.Color, &car.ImageUrl); err != nil {
			return nil, fmt.Errorf("scan user car: %w", err)
		}
		cars = append(cars, car)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user cars: %w", err)
	}

	return cars, nil
}

func (ucr *UserCarRepository) GetCarByUserIDandCarID(ctx context.Context, userID string, carID string) (domain.Car, error) {
	const query = `
		SELECT c.id, c.brand, c.model, c.year, c.color, c.image_url
		FROM cars c
		INNER JOIN user_cars uc ON uc.car_id = c.id
		WHERE uc.user_id = $1 AND c.id = $2
	`

	var car domain.Car
	err := ucr.Db.QueryRowContext(ctx, query, userID, carID).Scan(&car.Id, &car.Brand, &car.Model, &car.Year, &car.Color, &car.ImageUrl)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Car{}, fmt.Errorf("car %s for user %s: %w", carID, userID, err)
		}
		return domain.Car{}, fmt.Errorf("get car by user and car id: %w", err)
	}

	return car, nil
}

func (ucr *UserCarRepository) CreateCar(ctx context.Context, car domain.Car, userID string) error {
	tx, err := ucr.Db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx for create car: %w", err)
	}
	defer tx.Rollback()

	const insertCar = `
		INSERT INTO cars (id, brand, model, year, color, image_url)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.ExecContext(ctx, insertCar, car.Id, car.Brand, car.Model, car.Year, car.Color, car.ImageUrl); err != nil {
		return fmt.Errorf("insert car: %w", err)
	}

	const linkUserCar = `INSERT INTO user_cars (user_id, car_id) VALUES ($1, $2)`
	if _, err := tx.ExecContext(ctx, linkUserCar, userID, car.Id); err != nil {
		return fmt.Errorf("link car to user: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create car tx: %w", err)
	}

	return nil
}

func (ucr *UserCarRepository) UpdateCar(ctx context.Context, car domain.Car, userID string) error {
	const query = `
		UPDATE cars c
		SET brand = $1, model = $2, year = $3, color = $4, image_url = $5
		WHERE c.id = $6
		  AND EXISTS (
			SELECT 1 FROM user_cars uc WHERE uc.user_id = $7 AND uc.car_id = c.id
		  )
	`

	res, err := ucr.Db.ExecContext(ctx, query, car.Brand, car.Model, car.Year, car.Color, car.ImageUrl, car.Id, userID)
	if err != nil {
		return fmt.Errorf("update user car: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (ucr *UserCarRepository) DeleteCar(ctx context.Context, carID string, userID string) error {
	tx, err := ucr.Db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx for delete car: %w", err)
	}
	defer tx.Rollback()

	const unlinkQuery = `DELETE FROM user_cars WHERE user_id = $1 AND car_id = $2`
	res, err := tx.ExecContext(ctx, unlinkQuery, userID, carID)
	if err != nil {
		return fmt.Errorf("unlink user car: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete car tx: %w", err)
	}

	return nil
}
