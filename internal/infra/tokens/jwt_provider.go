// Package tokens provides JWT token management.
package tokens

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"wb-l3.7/internal/config"
	domain2 "wb-l3.7/internal/models/domain"
)

// Manager handles JWT access token and refresh token generation.
type Manager struct {
	cfg *config.Auth
}

// NewManager creates a new token Manager with the given auth configuration.
func NewManager(cfg *config.Auth) *Manager {
	return &Manager{cfg: cfg}
}

// Generate creates a new JWT access token and refresh token pair for the given user.
// The access token contains user claims and is signed with HS256.
// The refresh token is a random UUID string.
func (m *Manager) Generate(userID uuid.UUID, email string, role domain2.Role) (domain2.Tokens, error) {
	now := time.Now()

	accessExp := now.Add(m.cfg.AccessTokenTTL)
	claims := domain2.UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(accessExp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(now),
		},
		UserID: userID,
		Email:  email,
		Role:   role,
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(m.cfg.JWTSecret))
	if err != nil {
		return domain2.Tokens{}, fmt.Errorf("sign jwt: %w", err)
	}

	refreshToken := uuid.NewString()

	return domain2.Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    accessExp,
	}, nil
}
