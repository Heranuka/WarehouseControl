package history

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"wb-l3.7/internal/models/domain"
)

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) GetItemHistory(ctx context.Context, itemID uuid.UUID) ([]*domain.ItemHistoryRecord, error) {
	history, err := s.repo.GetItemHistory(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("item service: get item history failed: %w", err)
	}
	return history, nil
}

func (s *Service) LogChange(ctx context.Context, userID, itemID uuid.UUID, changeDesc string, changeDiff map[string]domain.ChangeDiff) error {
	return s.repo.LogChange(ctx, userID, itemID, changeDesc, changeDiff)
}
