package user

import (
	"context"

	"github.com/google/uuid"
	"wb-l3.7/internal/models/domain"
)

type JWTMaker interface {
	Generate(userID uuid.UUID, email string, role domain.Role) (domain.Tokens, error)
}

type Repository interface {
	Save(ctx context.Context, user domain.User) (uuid.UUID, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, userID uuid.UUID) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	Exists(ctx context.Context, email string) (bool, error)
}

type SessionRepository interface {
	Create(ctx context.Context, session domain.Session) error
	FindActiveByToken(ctx context.Context, token string) (domain.Session, error)
	Revoke(ctx context.Context, sessionID uuid.UUID) error
}
