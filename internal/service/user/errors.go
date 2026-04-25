package user

import (
	"errors"
)

var (
	ErrSessionAlreadyExists = errors.New("session already exists")
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidToken         = errors.New("invalid token")
	ErrInvalidRole          = errors.New("invalid role")
	ErrUserAlreadyExists    = errors.New("user already exists")
)
