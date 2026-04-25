// Package repository provides implementations of various repositories.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"wb-l3.7/internal/models/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSessionAlreadyExists = errors.New("session already exists")
	ErrSessionNotFound      = errors.New("session not found")
	ErrTokenAlreadyRevoked  = errors.New("token already revoked")
)

type Session struct {
	pool *pgxpool.Pool
}

func NewSession(pool *pgxpool.Pool) *Session {
	return &Session{pool: pool}
}

// Create stores a new refresh session in the database.
// Returns ErrDuplicateSession if token already exists (unique constraint).
func (s *Session) Create(ctx context.Context, session domain.Session) error {
	const q = `
        INSERT INTO refresh_sessions (user_id, refresh_token, expires_at) 
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

	err := s.pool.QueryRow(ctx, q,
		session.UserID,
		session.RefreshToken,
		session.ExpiresAt,
	).Scan(&session.ID, &session.CreatedAt)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("db request canceled: %w", err)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("db request timeout: %w", err)
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrSessionAlreadyExists
		}

		return fmt.Errorf("failed to create session: %w", err)
	}

	return nil
}

// FindActiveByToken returns only active sessions (not revoked, not expired).
// Used for Logout and Refresh operations.
func (s *Session) FindActiveByToken(ctx context.Context, token string) (domain.Session, error) {
	const q = `
        SELECT id, user_id, refresh_token, expires_at, created_at, revoked_at 
        FROM refresh_sessions 
        WHERE refresh_token = $1 
          AND revoked_at IS NULL 
          AND expires_at > NOW()
    `

	var session domain.Session
	err := s.pool.QueryRow(ctx, q, token).Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshToken,
		&session.ExpiresAt,
		&session.CreatedAt,
		&session.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return domain.Session{}, fmt.Errorf("db request canceled: %w", err)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return domain.Session{}, fmt.Errorf("db request timeout: %w", err)
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, ErrSessionNotFound
		}

		return domain.Session{}, fmt.Errorf("failed to find active session: %w", err)
	}

	return session, nil
}

// Revoke marks session as revoked atomically.
// Only succeeds if session is not already revoked.
func (s *Session) Revoke(ctx context.Context, sessionID uuid.UUID) error {
	const q = `
		UPDATE refresh_sessions 
        SET revoked_at = NOW() 
        WHERE id = $1 AND revoked_at IS NULL
	`

	result, err := s.pool.Exec(ctx, q, sessionID)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("db request canceled: %w", err)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("db request timeout: %w", err)
		}

		return fmt.Errorf("failed to revoke session: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrTokenAlreadyRevoked
	}

	return nil
}

func (s *Session) CleanupExpired(ctx context.Context) error {
	query := `
        DELETE FROM refresh_sessions 
        WHERE expires_at < NOW() 
           OR revoked_at IS NOT NULL
    `

	_, err := s.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("cleanup expired sessions: %w", err)
	}

	return nil
}
