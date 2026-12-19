package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

var (
	ErrMissingField    = errors.New("missing required field")
	ErrInvalidAge      = errors.New("user must be at least 18")
	ErrNoChangedFields = errors.New("no fields provided to update")
)

type UserService struct {
	repo repo.UserStore
}

type UserOperations interface {
	GetAll(ctx context.Context) ([]domain.User, error)
	GetByID(ctx context.Context, userID string) (domain.User, error)
	Create(ctx context.Context, user domain.User) error
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, userID string) error
}

func NewUserService(repo repo.UserStore) *UserService {
	return &UserService{repo: repo}
}

func (us *UserService) GetAll(ctx context.Context) ([]domain.User, error) {
	return us.repo.GetAll(ctx)
}

func (us *UserService) GetByID(ctx context.Context, userID string) (domain.User, error) {
	if userID == "" {
		return domain.User{}, fmt.Errorf("%w: id", ErrMissingField)
	}
	return us.repo.GetByID(ctx, userID)
}

func (us *UserService) Create(ctx context.Context, user domain.User) error {
	if user.Id == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
	}
	if user.Username == "" {
		return fmt.Errorf("%w: username", ErrMissingField)
	}
	if user.Age < 18 {
		return fmt.Errorf("%w: got %d", ErrInvalidAge, user.Age)
	}

	return us.repo.Create(ctx, user)
}

func (us *UserService) Update(ctx context.Context, user domain.User) error {
	if user.Id == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
	}

	if user.Username == "" && user.Age == 0 {
		return ErrNoChangedFields
	}

	return us.repo.Update(ctx, user)
}

func (us *UserService) Delete(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("%w: id", ErrMissingField)
	}
	return us.repo.Delete(ctx, userID)
}