package items

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"wb-l3.7/internal/models/domain"
)

type Service struct {
	repo Repository
}

func NewItemService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) Create(ctx context.Context, item *domain.Item, userID uuid.UUID) (uuid.UUID, error) {
	itemID, err := s.repo.Create(ctx, item, userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("item service: create item failed: %w", err)
	}

	return itemID, nil
}
func (s *Service) Update(ctx context.Context, item *domain.Item, userID uuid.UUID) error {
	err := s.repo.Update(ctx, item, userID)
	if err != nil {
		return fmt.Errorf("item service: update item failed: %w", err)
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, itemID uuid.UUID, userID uuid.UUID) error {
	err := s.repo.Delete(ctx, itemID, userID)
	if err != nil {
		return fmt.Errorf("item service: delete item failed: %w", err)
	}

	return nil
}

func (s *Service) GenerateChangeDescriptionAndDiff(oldItem, newItem *domain.Item) (string, map[string]domain.ChangeDiff) {
	var changes []string
	changeDiff := make(map[string]domain.ChangeDiff)

	if oldItem.Name != newItem.Name {
		changes = append(changes, fmt.Sprintf("name changed from '%s' to '%s'", oldItem.Name, newItem.Name))
		changeDiff["name"] = domain.ChangeDiff{Old: oldItem.Name, New: newItem.Name}
	}
	if oldItem.Description != newItem.Description {
		changes = append(changes, fmt.Sprintf("description changed from '%s' to '%s'", oldItem.Description, newItem.Description))
		changeDiff["description"] = domain.ChangeDiff{Old: oldItem.Description, New: newItem.Description}
	}
	if oldItem.Price != newItem.Price {
		changes = append(changes, fmt.Sprintf("price changed from %.2f to %.2f", oldItem.Price, newItem.Price))
		changeDiff["price"] = domain.ChangeDiff{Old: oldItem.Price, New: newItem.Price}
	}
	if oldItem.Stock != newItem.Stock {
		changes = append(changes, fmt.Sprintf("stock changed from %d to %d", oldItem.Stock, newItem.Stock))
		changeDiff["stock"] = domain.ChangeDiff{Old: oldItem.Stock, New: newItem.Stock}
	}

	return strings.Join(changes, "; "), changeDiff
}

func (s *Service) GetItems(ctx context.Context) ([]*domain.Item, error) {
	return s.repo.GetItems(ctx)
}

func (s *Service) Get(ctx context.Context, itemID uuid.UUID) (*domain.Item, error) {
	return s.repo.Get(ctx, itemID)
}
