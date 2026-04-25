package auth

import (
	"context"

	"wb-l3.7/internal/models/domain"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type Service interface {
	Register(ctx context.Context, email, role, password string) (domain.Tokens, error)
	Login(ctx context.Context, email, password string) (domain.Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, token string) (domain.Tokens, error)
}
