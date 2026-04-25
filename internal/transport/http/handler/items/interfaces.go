package items

import (
	"context"

	"github.com/google/uuid"
	"wb-l3.7/internal/models/domain"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type Service interface {
	Create(ctx context.Context, item *domain.Item, userID uuid.UUID) (uuid.UUID, error)
	Get(ctx context.Context, itemID uuid.UUID) (*domain.Item, error)
	GetItems(ctx context.Context) ([]*domain.Item, error)
	Update(ctx context.Context, item *domain.Item, userID uuid.UUID) error
	Delete(ctx context.Context, itemID uuid.UUID, userID uuid.UUID) error
}
