package auth

import (
	"errors"
)

var (
	ErrBadRequest          = errors.New("invalid request body")
	ErrInternalServerError = errors.New("internal server error")
	ErrInvalidID           = errors.New("invalid ID format")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrUserNotFound        = errors.New("user not found")
	ErrTokenMissing        = errors.New("token missing")
)
