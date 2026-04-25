package domain

import (
	"strings"
	"time"

	"errors"

	"github.com/google/uuid"
)

type (
	Role string
)

var ErrInvalidRole = errors.New("invalid role")

const (
	RoleAdmin      Role = "admin"
	RoleDispatcher Role = "dispatcher"
	RoleViewer     Role = "viewer"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (r *Role) IsValid() bool {
	switch *r {
	case RoleAdmin, RoleDispatcher, RoleViewer:
		return true
	}
	return false
}

func (r *Role) UnmarshalText(text []byte) error {
	roleStr := strings.TrimSpace(string(text))
	switch Role(roleStr) {
	case RoleAdmin, RoleDispatcher, RoleViewer:
		*r = Role(roleStr)
		return nil
	}
	return ErrInvalidRole
}
