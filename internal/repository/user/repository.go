package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"wb-l3.7/internal/models/domain"
)

type User struct {
	pool *pgxdriver.Postgres
}

// New creates a new User instance.
func New(pool *pgxdriver.Postgres) *User {
	return &User{pool: pool}
}

// Save saves a user into db.
func (u *User) Save(ctx context.Context, user domain.User) (uuid.UUID, error) {
	const q = `
		INSERT INTO users (email, password_hash, role) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at
	`
	err := u.pool.QueryRow(ctx, q, user.Email, user.PasswordHash, user.Role).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return uuid.Nil, fmt.Errorf("db request canceled: %w", err)
		}

		if errors.Is(err, context.DeadlineExceeded) {
			return uuid.Nil, fmt.Errorf("db request timeout: %w", err)
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return uuid.Nil, ErrUserAlreadyExists
		}

		return uuid.Nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user.ID, nil
}

// GetByEmail retrieves a user by Email.
func (u *User) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	const q = `
        SELECT id, email, password_hash, role, created_at, updated_at
        FROM users 
        WHERE email = $1`

	var user domain.User

	err := u.pool.QueryRow(ctx, q, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return domain.User{}, fmt.Errorf("db request canceled: %w", err)
		}

		if errors.Is(err, context.DeadlineExceeded) {
			return domain.User{}, fmt.Errorf("db request timeout: %w", err)
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetByID retrieves a user by id.
func (u *User) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	err := u.pool.QueryRow(ctx, q, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return domain.User{}, fmt.Errorf("db request canceled: %w", err)
		}

		if errors.Is(err, context.DeadlineExceeded) {
			return domain.User{}, fmt.Errorf("db request timeout: %w", err)
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("failed to get user by id: %w", err)
	}

	return user, nil
}

// Exists checks if a user with the given email already exists in the database.
func (u *User) Exists(ctx context.Context, email string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := u.pool.QueryRow(ctx, q, email).Scan(&exists)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return false, fmt.Errorf("db request canceled: %w", err)
		}

		if errors.Is(err, context.DeadlineExceeded) {
			return false, fmt.Errorf("db request timeout: %w", err)
		}

		return false, fmt.Errorf("failed to check if user exists: %w", err)
	}

	return exists, nil
}

func (u *User) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM users WHERE id = $1`

	cmd, err := u.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}
