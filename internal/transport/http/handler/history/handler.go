// Package history provides HTTP handlers for managing item history.
package history

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	"wb-l3.7/internal/transport/http/helpers"
	"wb-l3.7/internal/transport/http/response"
)

// Handler - Gin handlers for items and their history
type Handler struct {
	svc    Service
	logger *logger.ZerologAdapter
}

// New creates new handler instance
func New(
	svc Service,
	logger *logger.ZerologAdapter,

) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger,
	}
}

// GetItemHistory returns the history of an item by its ID.
// @Summary История изменений предмета
// @Description Возвращает историю изменений выбранного предмета
// @Tags items
// @Accept json
// @Produce json
// @Param id path int true "ID предмета"
// @Success 200 {array} domain.ItemHistoryRecord
// @Failure 404 {object} map[string]string "История не найдена"
// @Failure 500 {object} map[string]string "Ошибка сервиса"
// @Router /items/history/{id} [get]
func (h *Handler) GetItemHistory(c *ginext.Context) {
	itemID, err := helpers.ParseUUIDParam(c, "id")
	if err != nil {
		h.logger.Warn("Invalid item ID for history request")
		_ = response.Fail(c.Writer, http.StatusBadRequest, ErrInvalidID)
		return
	}

	history, err := h.svc.GetItemHistory(c.Request.Context(), itemID)
	if err != nil {
		h.logger.Error("Failed to get item history", "error", err)
		_ = response.Fail(c.Writer, http.StatusInternalServerError, ErrBadRequest)
		return
	}

	h.logger.Info("Item history retrieved successfully")
	c.JSON(http.StatusOK, history)
}
