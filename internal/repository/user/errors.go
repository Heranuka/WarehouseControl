// Package user provides a PostgreSQL implementation of the user repository.
package user

import "errors"

var (
	ErrUserAlreadyExists      = errors.New("user already exists")
	ErrUserNotFound           = errors.New("user not found")
	ErrInvalidResetToken      = errors.New("invalid or expired reset token")
	ErrInvalidCurrentPassword = errors.New("invalid current password")
)
