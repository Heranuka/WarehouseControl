package domain

import (
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ChangeDiff struct {
	Old interface{} `json:"old,omitempty"` // старое значение
	New interface{} `json:"new,omitempty"` // новое значение
}

// ItemHistoryRecord представляет одну запись истории изменений товара
type ItemHistoryRecord struct {
	ID                int64                 `json:"id"`
	ItemID            uuid.UUID             `json:"item_id"`
	ChangedByUser     string                `json:"changed_by_user"`
	ChangeDescription string                `json:"change_description"`
	ChangedAt         time.Time             `json:"changed_at"`
	Version           int                   `json:"version"`
	ChangeDiff        map[string]ChangeDiff `json:"change_diff,omitempty"` // ключ - название поля
}
