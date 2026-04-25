// Package user provides business logic for user management and authentication.
package user

import (
	"errors"
	"fmt"
	"time"

	"context"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/logger"
	"wb-l3.7/internal/config"
	"wb-l3.7/internal/models/domain"
	reposession "wb-l3.7/internal/repository/session"
	repouser "wb-l3.7/internal/repository/user"
	"wb-l3.7/internal/service/helpers"
)

// Service implements user/auth business logic.
type Service struct {
	repo        Repository
	sessionRepo SessionRepository
	jwtMaker    JWTMaker
	cfg         *config.Config
	logger      *logger.ZerologAdapter
}

// NewService creates a new user service with the provided repository and configuration.
func NewService(
	repo Repository,
	sessionRepo SessionRepository,
	jwtMaker JWTMaker,
	cfg *config.Config,
	logger *logger.ZerologAdapter,
) *Service {
	return &Service{
		repo:        repo,
		sessionRepo: sessionRepo,
		jwtMaker:    jwtMaker,
		cfg:         cfg,
		logger:      logger,
	}
}

// Register creates a user and returns access/refresh tokens.
// It returns:
// - ErrInvalidRole if role is invalid
// - ErrUserAlreadyExists if user already exists
func (s *Service) Register(ctx context.Context, email, role, password string) (domain.Tokens, error) {
	r := domain.Role(role)
	if !r.IsValid() {
		return domain.Tokens{}, ErrInvalidRole
	}

	exists, err := s.repo.Exists(ctx, email)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("check user existence: %w", err)
	}

	if exists {
		return domain.Tokens{}, ErrUserAlreadyExists
	}

	hashedPassword, err := helpers.HashPassword(password)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		Email:        email,
		Role:         r,
		PasswordHash: hashedPassword,
	}

	userID, err := s.repo.Save(ctx, user)
	if err != nil {
		if errors.Is(err, repouser.ErrUserAlreadyExists) {
			return domain.Tokens{}, ErrUserAlreadyExists
		}

		return domain.Tokens{}, fmt.Errorf("save user: %w", err)
	}

	tokens, err := s.jwtMaker.Generate(userID, email, r)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("issue tokens: %w", err)
	}

	if err := s.createSession(ctx, userID, tokens.RefreshToken, tokens.ExpiresAt); err != nil {
		return domain.Tokens{}, err
	}

	return tokens, nil
}

// Login authenticates a user by email and password.
func (s *Service) Login(ctx context.Context, email, password string) (domain.Tokens, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repouser.ErrUserNotFound) {
			return domain.Tokens{}, ErrInvalidCredentials
		}

		return domain.Tokens{}, ErrInvalidCredentials
	}

	if err := helpers.VerifyPassword(password, user.PasswordHash); err != nil {
		return domain.Tokens{}, ErrInvalidCredentials
	}

	tokens, err := s.jwtMaker.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("generate tokens: %w", err)
	}

	sessionExpiresAt := time.Now().Add(s.cfg.Auth.RefreshTokenTTL)

	if err := s.createSession(ctx, user.ID, tokens.RefreshToken, sessionExpiresAt); err != nil {
		return domain.Tokens{}, err
	}

	return tokens, nil
}

// GetByID returns user info by ID.
func (s *Service) GetByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repouser.ErrUserNotFound) {
			return domain.User{}, ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

// Logout revokes active refresh token session. Idempotent.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return ErrInvalidToken
	}

	session, err := s.sessionRepo.FindActiveByToken(ctx, refreshToken)
	if err != nil {
		return ErrInvalidToken
	}

	if err := s.sessionRepo.Revoke(ctx, session.ID); err != nil {
		if errors.Is(err, reposession.ErrTokenAlreadyRevoked) {
			return nil
		}

		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

// Refresh rotates refresh token: revoke old → issue new access+refresh.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (domain.Tokens, error) {
	if refreshToken == "" {
		return domain.Tokens{}, ErrInvalidToken
	}

	session, err := s.sessionRepo.FindActiveByToken(ctx, refreshToken)
	if err != nil {
		return domain.Tokens{}, ErrInvalidToken
	}

	user, err := s.repo.GetByID(ctx, session.UserID)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("get user: %w", err)
	}

	if err := s.sessionRepo.Revoke(ctx, session.ID); err != nil {
		if errors.Is(err, reposession.ErrTokenAlreadyRevoked) {
			return domain.Tokens{}, ErrInvalidToken
		}

		return domain.Tokens{}, fmt.Errorf("revoke old session: %w", err)
	}

	tokens, err := s.jwtMaker.Generate(session.UserID, user.Email, user.Role)
	if err != nil {
		return domain.Tokens{}, fmt.Errorf("generate tokens: %w", err)
	}

	sessionExpiresAt := time.Now().Add(s.cfg.Auth.RefreshTokenTTL)

	if err := s.createSession(ctx, session.UserID, tokens.RefreshToken, sessionExpiresAt); err != nil {
		return domain.Tokens{}, err
	}

	return tokens, nil
}

func (s *Service) createSession(ctx context.Context, userID uuid.UUID, refreshToken string, expiresAt time.Time) error {
	session := domain.Session{
		UserID:       userID,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		if errors.Is(err, reposession.ErrSessionAlreadyExists) {
			return ErrSessionAlreadyExists
		}

		return fmt.Errorf("create session: %w", err)
	}
	return nil
}
