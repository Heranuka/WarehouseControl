// Package history defines interfaces and services for managing item history.
package history

import (
	"context"

	"github.com/google/uuid"
	"wb-l3.7/internal/models/domain"
)

type Repository interface {
	LogChange(ctx context.Context, userID, itemID uuid.UUID, changeDesc string, changeDiff map[string]domain.ChangeDiff) error
	GetItemHistory(ctx context.Context, itemID uuid.UUID) ([]*domain.ItemHistoryRecord, error)
}
