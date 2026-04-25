// Package auth provides HTTP handlers for authentication and user registration.
package auth

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	svcuser "wb-l3.7/internal/service/user"
	"wb-l3.7/internal/transport/http/helpers"
	"wb-l3.7/internal/transport/http/response"
	"wb-l3.7/internal/transport/http/validation"
)

type Handler struct {
	svc    Service
	logger *logger.ZerologAdapter
}

func New(svc Service, logger *logger.ZerologAdapter) *Handler {
	return &Handler{
		logger: logger,
		svc:    svc,
	}
}

// Register registers a new admin user.
// @Summary Register a new admin
// @Description Register a new user with admin role. Currently restricted to 'admin' role only.
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body registerRequest true "Registration credentials"
// @Success 201 {object} tokensResponse
// @Failure 400 {object} response.Error "Invalid input or role validation error"
// @Failure 409 {object} response.Error "User or session already exists"
// @Failure 500 {object} response.Error "Internal server error"
// @Router /api/v1/auth/register [post]
func (h *Handler) Register(c *ginext.Context) {
	var req registerRequest
	if err := helpers.DecodeJSON(c.Request, &req); err != nil {
		h.handleError(c, http.StatusBadRequest, ErrBadRequest, "failed to decode register request", err)
		return
	}
	if req.Role != "admin" {
		h.handleError(c, http.StatusBadRequest, errors.New("only admin registration allowed"), "only admin registration allowed", nil)
		return
	}

	tokens, err := h.svc.Register(c, req.Email, req.Role, req.Password)
	if err != nil {
		h.handleRegisterServiceError(c, err)
		return
	}

	h.logger.Info("user registered", "status", http.StatusCreated)

	if err = response.Created(c.Writer, tokensResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
	}); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}

func (h *Handler) handleRegisterServiceError(c *ginext.Context, err error) {
	if errors.Is(err, svcuser.ErrInvalidRole) {
		h.handleError(c, http.StatusBadRequest, err, "register rejected", err)
		return
	}

	if errors.Is(err, svcuser.ErrUserAlreadyExists) || errors.Is(err, svcuser.ErrSessionAlreadyExists) {
		h.handleError(c, http.StatusConflict, err, "register conflict", err)
		return
	}

	h.handleError(c, http.StatusInternalServerError, ErrInternalServerError, "register service failed", err)
}

func (h *Handler) handleError(c *ginext.Context, status int, errToReturn error, logMsg string, errToLog error) {
	h.logger.Warn(logMsg, "error", errToLog, "status", status)
	if err := response.Fail(c.Writer, status, errToReturn); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}

func (h *Handler) handleValidationError(c *ginext.Context, err error, logMsg string) {
	details := validation.FormatError(err)
	h.logger.Warn(logMsg, "error", err, "details", details, "status", http.StatusBadRequest)
	if err := response.FailWithDetails(c.Writer, http.StatusBadRequest, "validation failed", details); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}

// Login authenticates a user by email and password.
func (h *Handler) Login(c *ginext.Context) {
	var req loginRequest
	if err := helpers.DecodeJSON(c.Request, &req); err != nil {
		h.handleError(c, http.StatusBadRequest, ErrBadRequest, "failed to decode login request", err)
		return
	}

	if err := validation.Validate(&req); err != nil {
		h.handleValidationError(c, err, "login validation failed")
		return
	}

	tokens, err := h.svc.Login(c, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, svcuser.ErrInvalidCredentials) {
			h.handleError(c, http.StatusUnauthorized, err, "invalid login attempt", err)
			return
		}

		if errors.Is(err, svcuser.ErrSessionAlreadyExists) {
			h.handleError(c, http.StatusConflict, err, "login rejected", err)
			return
		}

		h.handleError(c, http.StatusInternalServerError, ErrInternalServerError, "login service failed", err)
		return
	}

	h.logger.Info("user successfully logged in", "status", http.StatusOK)

	if err = response.OK(c.Writer, tokensResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
	}); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}

// Logout revokes active refresh token session.
func (h *Handler) Logout(c *ginext.Context) {
	var req logoutRequest
	if err := helpers.DecodeJSON(c.Request, &req); err != nil {
		h.handleError(c, http.StatusBadRequest, ErrBadRequest, "failed to decode logout request", err)
		return
	}

	if err := validation.Validate(&req); err != nil {
		h.handleValidationError(c, err, "logout validation failed")
		return
	}

	if err := h.svc.Logout(c, req.RefreshToken); err != nil {
		if errors.Is(err, svcuser.ErrInvalidToken) {
			h.logger.Warn("logout rejected",
				"error", err,
				"refresh_token_hash", fmt.Sprintf("%x", sha256.Sum256([]byte(req.RefreshToken)))[:16],
				"status", http.StatusUnauthorized,
			)

			if err = response.Fail(c.Writer, http.StatusUnauthorized, err); err != nil {
				h.logger.Warn("failed to send response", "error", err)
			}
			return
		}

		h.logger.Warn("logout failed",
			"error", err,
			"refresh_token_hash", fmt.Sprintf("%x", sha256.Sum256([]byte(req.RefreshToken)))[:16],
			"status", http.StatusInternalServerError,
		)

		if err = response.Fail(c.Writer, http.StatusInternalServerError, ErrInternalServerError); err != nil {
			h.logger.Warn("failed to send response", "error", err)
		}
		return
	}

	h.logger.Info("user logged out successfully",
		"refresh_token_prefix", helpers.SafePrefix(req.RefreshToken, 8),
		"status", http.StatusOK,
	)

	if err := response.OK(c.Writer, response.MessageResult{
		Message: "Logged out successfully",
	}); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}

// Refresh issues new tokens using a refresh token.
// @Summary Refresh tokens
// @Description Get new access/refresh tokens using a valid refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body refreshRequest true "Refresh token"
// @Success 200 {object} tokensResponse
// @Failure 400 {object} response.Error "Invalid input"
// @Failure 401 {object} response.Error "Invalid token"
// @Failure 409 {object} response.Error "Session conflict"
// @Failure 500 {object} response.Error "Internal server error"
// @Router /api/v1/auth/refresh [post]
// Refresh issues new tokens using a refresh token.
func (h *Handler) Refresh(c *ginext.Context) {
	var req refreshRequest
	if err := helpers.DecodeJSON(c.Request, &req); err != nil {
		h.handleError(c, http.StatusBadRequest, ErrBadRequest, "failed to decode refresh request", err)
		return
	}

	if err := validation.Validate(&req); err != nil {
		h.handleValidationError(c, err, "refresh validation failed")
		return
	}

	newTokens, err := h.svc.Refresh(c, req.RefreshToken)
	if err != nil {
		if errors.Is(err, svcuser.ErrInvalidToken) {
			h.logger.Warn("refresh rejected",
				"error", err,
				"token_prefix", helpers.SafePrefix(req.RefreshToken, 8),
				"status", http.StatusUnauthorized,
			)

			if err = response.Fail(c.Writer, http.StatusUnauthorized, err); err != nil {
				h.logger.Warn("failed to send response", "error", err)
			}
			return
		}

		if errors.Is(err, svcuser.ErrSessionAlreadyExists) {
			h.handleError(c, http.StatusConflict, err, "refresh rejected", err)
			return
		}

		h.handleError(c, http.StatusInternalServerError, ErrInternalServerError, "refresh service failed", err)
		return
	}

	h.logger.Info("tokens refreshed successfully",
		"token_ttl", time.Until(newTokens.ExpiresAt),
		"status", http.StatusOK,
	)

	if err = response.OK(c.Writer, tokensResponse{
		AccessToken:  newTokens.AccessToken,
		RefreshToken: newTokens.RefreshToken,
		ExpiresAt:    newTokens.ExpiresAt,
	}); err != nil {
		h.logger.Warn("failed to send response", "error", err)
	}
}
