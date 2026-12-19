package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
)

type UserRepository struct {
	Db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{Db: db}
}

type UserStore interface {
	GetAll(ctx context.Context) ([]domain.User, error)
	GetByID(ctx context.Context, userID string) (domain.User, error)
	Create(ctx context.Context, user domain.User) error
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, userID string) error
}

func (ur *UserRepository) GetAll(ctx context.Context) ([]domain.User, error) {
	const query = `SELECT id, username, age FROM users ORDER BY id`

	rows, err := ur.Db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.Id, &u.Username, &u.Age); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (ur *UserRepository) GetByID(ctx context.Context, userID string) (domain.User, error) {
	const query = `SELECT id, username, age FROM users WHERE id = $1`

	var user domain.User
	err := ur.Db.QueryRowContext(ctx, query, userID).Scan(&user.Id, &user.Username, &user.Age)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user %s: %w", userID, err)
		}
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (ur *UserRepository) Create(ctx context.Context, user domain.User) error {
	const query = `INSERT INTO users (id, username, age) VALUES ($1, $2, $3)`
	if _, err := ur.Db.ExecContext(ctx, query, user.Id, user.Username, user.Age); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (ur *UserRepository) Update(ctx context.Context, user domain.User) error {
	const query = `UPDATE users SET username = $1, age = $2 WHERE id = $3`
	res, err := ur.Db.ExecContext(ctx, query, user.Username, user.Age, user.Id)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (ur *UserRepository) Delete(ctx context.Context, userID string) error {
	const query = `DELETE FROM users WHERE id = $1`
	res, err := ur.Db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
