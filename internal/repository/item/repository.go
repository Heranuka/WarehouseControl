// Package item provides a PostgreSQL implementation of the item repository.
package item

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"wb-l3.7/internal/infra/transaction"
	"wb-l3.7/internal/models/domain"
)

const setUserIDQuery = `SELECT set_config('myapp.current_user_id', $1, true)`

// Item provides item storage operations backed by PostgreSQL.
type Item struct {
	pool *pgxdriver.Postgres
	tm   transaction.Manager
}

// New creates a new Item repository.
func New(pool *pgxdriver.Postgres, tm transaction.Manager) *Item {
	return &Item{pool: pool, tm: tm}
}

// Create creates a new item and stores the current user ID in session-local settings
// for database triggers or auditing logic.
func (i *Item) Create(ctx context.Context, item *domain.Item, userID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := i.tm.ExecuteInTransaction(ctx, "CreateItem", func(tx pgxdriver.QueryExecuter) error {
		if _, err := tx.Exec(ctx, setUserIDQuery, userID.String()); err != nil {
			return err
		}

		const query = `
			INSERT INTO items (name, description, price, stock)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`

		if err := tx.QueryRow(ctx, query, item.Name, item.Description, item.Price, item.Stock).Scan(&id); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

// Get returns an item by its ID.
// If the item is not found, it returns (nil, domain.ErrNotFound).
func (i *Item) Get(ctx context.Context, itemID uuid.UUID) (*domain.Item, error) {
	const query = `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM items
		WHERE id = $1
	`

	item := &domain.Item{}
	row := i.pool.QueryRow(ctx, query, itemID)

	err := row.Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Stock,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return item, nil
}

// GetItems returns all items ordered by name.
func (i *Item) GetItems(ctx context.Context) ([]*domain.Item, error) {
	const query = `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM items
		ORDER BY name
	`

	rows, err := i.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*domain.Item
	for rows.Next() {
		item := &domain.Item{}
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Stock,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// Update updates an existing item and stores the current user ID in session-local settings
// for database triggers or auditing logic.
func (i *Item) Update(ctx context.Context, item *domain.Item, userID uuid.UUID) error {
	return i.tm.ExecuteInTransaction(ctx, "UpdateItem", func(tx pgxdriver.QueryExecuter) error {
		item.UpdatedAt = time.Now().UTC()

		if _, err := tx.Exec(ctx, setUserIDQuery, userID.String()); err != nil {
			return err
		}

		const query = `
			UPDATE items
			SET name = $1, description = $2, price = $3, stock = $4, updated_at = $5
			WHERE id = $6
		`

		res, err := tx.Exec(ctx, query,
			item.Name,
			item.Description,
			item.Price,
			item.Stock,
			item.UpdatedAt,
			item.ID,
		)
		if err != nil {
			return err
		}

		rowsAffected := res.RowsAffected()

		if rowsAffected == 0 {
			return domain.ErrNotFound
		}

		return nil
	})
}

// Delete deletes an item by its ID and stores the current user ID for auditing.
func (i *Item) Delete(ctx context.Context, itemID uuid.UUID, userID uuid.UUID) error {
	return i.tm.ExecuteInTransaction(ctx, "DeleteItem", func(tx pgxdriver.QueryExecuter) error {
		if _, err := tx.Exec(ctx, setUserIDQuery, userID.String()); err != nil {
			return err
		}

		const query = `DELETE FROM items WHERE id = $1`

		res, err := tx.Exec(ctx, query, itemID)
		if err != nil {
			return err
		}

		rowsAffected := res.RowsAffected()

		if rowsAffected == 0 {
			return domain.ErrNotFound
		}

		return nil
	})
}
