package service

import "errors"

var (
	ErrMissingField     = errors.New("missing required field")
	ErrInvalidField     = errors.New("invalid field value")
	ErrInvalidAge       = errors.New("user must be at least 18")
	ErrNoChangedFields  = errors.New("no fields provided to update")
	ErrNotFound         = errors.New("resource not found")
	ErrInvalidYear      = errors.New("invalid year")
	ErrInvalidCarID     = errors.New("invalid car id")
	ErrInvalidUserID    = errors.New("invalid user id")
	ErrCarNotFound      = errors.New("car not found")
	ErrCarAlreadyExists = errors.New("car alreday exists")
)
