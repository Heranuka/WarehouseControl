// Package history provides a PostgreSQL implementation of the history repository.
package history

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"wb-l3.7/internal/models/domain"
)

// History provides notification storage operations backed by PostgreSQL.
type History struct {
	pool *pgxdriver.Postgres
}

// New creates a new History instance.
func New(pool *pgxdriver.Postgres) *History {
	return &History{pool: pool}
}

func (h *History) LogChange(ctx context.Context, userID, itemID uuid.UUID, changeDesc string, changeDiff map[string]domain.ChangeDiff) error {
	now := time.Now()

	// Сериализуем changeDiff в JSON
	diffJSON, err := json.Marshal(changeDiff)
	if err != nil {
		return err
	}

	query := `
        INSERT INTO item_history (item_id, changed_by_user_id, change_description, changed_at, change_diff)
        VALUES ($1, $2, $3, $4, $5)
    `
	_, err = h.pool.Exec(ctx, query, itemID, userID, changeDesc, now, diffJSON)
	if err != nil {
		return err
	}
	return nil
}

func (h *History) GetItemHistory(ctx context.Context, itemID uuid.UUID) ([]*domain.ItemHistoryRecord, error) {
	const query = `
        SELECT 
            h.id, 
            h.item_id, 
            COALESCE(u.email, 'deleted_user') as changed_by_user, 
            h.change_description, 
            h.changed_at, 
            h.version, 
            h.change_diff
        FROM item_history h
        LEFT JOIN users u ON h.changed_by_user_id = u.id
        WHERE h.item_id = $1
        ORDER BY h.version DESC
    `
	rows, err := h.pool.Query(ctx, query, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*domain.ItemHistoryRecord
	for rows.Next() {
		var entry domain.ItemHistoryRecord
		var changeDiffJSON *[]byte

		err = rows.Scan(
			&entry.ID,
			&entry.ItemID,
			&entry.ChangedByUser,
			&entry.ChangeDescription,
			&entry.ChangedAt,
			&entry.Version,
			&changeDiffJSON,
		)
		if err != nil {
			return nil, err
		}

		var changeDiff map[string]domain.ChangeDiff
		if changeDiffJSON != nil && len(*changeDiffJSON) > 0 {
			if err := json.Unmarshal(*changeDiffJSON, &changeDiff); err != nil {
				// Логируем, но не падаем
				changeDiff = nil
			}
		}
		entry.ChangeDiff = changeDiff

		history = append(history, &entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return history, nil
}
