// Package items provides HTTP handlers for managing items.
package items

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"

	"wb-l3.7/internal/middleware"
	domain2 "wb-l3.7/internal/models/domain"
)

// Handler - Gin handlers for items and their history.
type Handler struct {
	svc    Service
	logger *logger.ZerologAdapter
}

// New creates new handler instance.
func New(
	svc Service,
	logger *logger.ZerologAdapter,
) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger,
	}
}

// GetUserProfile returns the current user profile.
// @Summary Получение профиля пользователя
// @Description Возвращает информацию о текущем пользователе по токену
// @Tags items
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Информация о пользователе"
// @Failure 500 {object} map[string]string "Ошибка сервера"
// @Router /profile [get]
func (h *Handler) GetUserProfile(c *ginext.Context) {
	userID, exists := middleware.GetUserID(c.Request.Context())
	if !exists {
		h.logger.Error("authentication info not found in context")
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "authentication info not found"})
		return
	}

	h.logger.Info("User profile requested", "userID", userID)

	c.JSON(http.StatusOK, ginext.H{
		"id": userID,
	})
}

// Create creates a new item.
// @Summary Create a new item
// @Description Creates a new item with the provided details.
// @Tags Items
// @Accept json
// @Produce json
// @Param item body domain.Item true "Item data to create"
// @Param Authorization header string true "Bearer JWT Token"
// @Security BearerAuth
// @Success 201 {object} ginext.H{"message": string, "id": integer} "Item created successfully"
// @Failure 400 {object} ginext.H{"error": string} "Invalid request body or missing user ID"
// @Failure 401 {object} ginext.H{"error": string} "Unauthorized - Missing or invalid authentication token"
// @Failure 403 {object} ginext.H{"error": string} "Forbidden - User does not have the required permissions"
// @Failure 500 {object} ginext.H{"error": string} "Internal server error"
// @Router /items/create [post]
func (h *Handler) Create(c *ginext.Context) {
	var req domain2.Item

	userID, exists := middleware.GetUserID(c.Request.Context())
	if !exists {
		h.logger.Warn("user_id is not correct")
		c.JSON(http.StatusBadRequest, ginext.H{"error": "user_id is not correct"})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid create item request", "error", err)
		c.JSON(http.StatusBadRequest, ginext.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	itemID, err := h.svc.Create(c.Request.Context(), &req, userID)
	if err != nil {
		h.logger.Error("Failed to create item", "error", err)
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "failed to create item"})
		return
	}

	h.logger.Info("Item created successfully", "itemID", itemID)

	c.JSON(http.StatusCreated, ginext.H{"message": "Item created successfully", "id": itemID})
}

// GetItems returns all available items.
// @Summary Get all items
// @Description Retrieves a list of all items available in the system.
// @Tags Items
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Item "A list of items"
// @Failure 401 {object} ginext.H{"error": string} "Unauthorized - Missing or invalid authentication token"
// @Failure 403 {object} ginext.H{"error": string} "Forbidden - User does not have the required permissions"
// @Failure 500 {object} ginext.H{"error": string} "Internal server error"
// @Router /items/getall [get]
func (h *Handler) GetItems(c *ginext.Context) {
	items, err := h.svc.GetItems(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to retrieve items", "error", err)
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "failed to get items"})
		return
	}

	c.JSON(http.StatusOK, items)
}

// Update updates an existing item.
// @Summary Update an item by ID
// @Description Updates an existing item in the system.
// @Tags Items
// @Accept json
// @Produce json
// @Param id path int true "The unique identifier of the item to update"
// @Param item body domain.Item true "The item data to update"
// @Security BearerAuth
// @Success 200 {object} ginext.H{"message": string} "Item updated successfully"
// @Failure 400 {object} ginext.H{"error": string} "Invalid item ID supplied or invalid request body"
// @Failure 401 {object} ginext.H{"error": string} "Unauthorized - Missing or invalid authentication token"
// @Failure 403 {object} ginext.H{"error": string} "Forbidden - User does not have the required permissions"
// @Failure 404 {object} ginext.H{"error": string} "Item not found"
// @Failure 500 {object} ginext.H{"error": string} "Internal server error"
// @Router /items/update/{id} [put]
func (h *Handler) Update(c *ginext.Context) {
	userID, exists := middleware.GetUserID(c.Request.Context())
	if !exists {
		h.logger.Warn("authentication info missing")
		c.JSON(http.StatusBadRequest, ginext.H{"error": "authentication info missing"})
		return
	}

	itemIDStr := c.Param("id")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		h.logger.Warn("Invalid item ID parameter", "error", err, "param", itemIDStr)
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid item ID"})
		return
	}

	var req domain2.Item
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update request body", "error", err)
		c.JSON(http.StatusBadRequest, ginext.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if req.ID != uuid.Nil && req.ID != itemID {
		h.logger.Warn("Item ID mismatch between param and body", "bodyID", req.ID, "paramID", itemID)
		c.JSON(http.StatusBadRequest, ginext.H{"error": "item ID mismatch"})
		return
	}
	req.ID = itemID

	err = h.svc.Update(c.Request.Context(), &req, userID)
	if err != nil {
		if errors.Is(err, domain2.ErrNotFound) {
			h.logger.Info("Item to update not found", "itemID", itemID)
			c.JSON(http.StatusNotFound, ginext.H{"error": "item not found"})
			return
		}

		h.logger.Error("Failed to update item", "error", err, "itemID", itemID)
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "failed to update item"})
		return
	}

	h.logger.Info("Item updated successfully", "itemID", itemID)
	c.JSON(http.StatusOK, ginext.H{"message": "Item updated successfully"})
}

// Delete deletes an item by ID.
// @Summary Delete an item by ID
// @Description Deletes a specific item from the system by its unique identifier.
// @Tags Items
// @Accept json
// @Produce json
// @Param id path int true "The unique identifier of the item to delete"
// @Security BearerAuth
// @Success 200 {object} object{message=string} "Item deleted successfully"
// @Failure 400 {object} ginext.H{"error": string} "Invalid item ID supplied"
// @Failure 401 {object} ginext.H{"error": string} "Unauthorized - Missing or invalid authentication token"
// @Failure 403 {object} ginext.H{"error": string} "Forbidden - User does not have the required permissions"
// @Failure 404 {object} ginext.H{"error": string} "Item not found"
// @Failure 500 {object} ginext.H{"error": string} "Internal server error"
// @Router /items/delete/{id} [delete]
func (h *Handler) Delete(c *ginext.Context) {
	userID, exists := middleware.GetUserID(c.Request.Context())
	if !exists {
		h.logger.Warn("authentication info missing")
		c.JSON(http.StatusUnauthorized, ginext.H{"error": "unauthorized"})
		return
	}

	itemIDStr := c.Param("id")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		h.logger.Warn("Invalid item ID parameter", "error", err, "param", itemIDStr)
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid item ID"})
		return
	}

	err = h.svc.Delete(c.Request.Context(), itemID, userID)
	if err != nil {
		if errors.Is(err, domain2.ErrNotFound) {
			h.logger.Info("Item to delete not found", "itemID", itemID)
			c.JSON(http.StatusNotFound, ginext.H{"error": "item not found"})
			return
		}

		h.logger.Error("Failed to delete item", "error", err, "itemID", itemID)
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "failed to delete item"})
		return
	}

	h.logger.Info("Item deleted successfully", "itemID", itemID)
	c.JSON(http.StatusOK, ginext.H{"message": "Item deleted successfully"})
}
