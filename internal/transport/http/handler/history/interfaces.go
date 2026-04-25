package history

import (
	"context"

	"github.com/google/uuid"
	domain2 "wb-l3.7/internal/models/domain"
)

type Service interface {
	LogChange(ctx context.Context, userID, itemID uuid.UUID, changeDesc string, changeDiff map[string]domain2.ChangeDiff) error
	GetItemHistory(ctx context.Context, itemID uuid.UUID) ([]*domain2.ItemHistoryRecord, error)
}
