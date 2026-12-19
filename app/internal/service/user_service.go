package service

import (
	"context"

	"github.com/FaridMo99/goApiExercise/app/internal/domain"
	"github.com/FaridMo99/goApiExercise/app/internal/repo"
)

type UserService struct {
	repo repo.UserRepository
}

type UserOperations interface {
	GetAll(ctx context.Context) ([]domain.User, error)
	GetByID(ctx context.Context, userID string) (domain.User, error)
	Create(ctx context.Context, user domain.User) error
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, userID string) error
}

func NewUserService(repo repo.UserRepository) *UserService {
	return &UserService{repo:repo}
}

func (us *UserService) GetAll(ctx context.Context) ([]domain.User, error) {
	return nil, nil
}

func (us *UserService) GetByID(ctx context.Context, userID string) (domain.User, error) {
	return domain.User{}, nil
}

func (us *UserService) Create(ctx context.Context, user domain.User) error {
	return nil
}

func (us *UserService) Update(ctx context.Context, user domain.User) error {
	return  nil
}

func (us *UserService) Delete(ctx context.Context, userID string) error {
	return nil
}

// validate request and do ops