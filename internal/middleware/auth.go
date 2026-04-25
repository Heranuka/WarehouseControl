// Package middleware provides HTTP middleware for authentication and authorization.
package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/logger"
	"go.uber.org/zap"
	"wb-l3.7/internal/models/domain"
)

var (
	ErrNoToken            = errors.New("missing token")
	ErrInvalidToken       = errors.New("invalid token")
	ErrInvalidTokenFormat = errors.New("invalid token format")
	ErrExpiredToken       = errors.New("token had expired")
)

type UserRepository interface {
	GetByID(ctx context.Context, userID uuid.UUID) (domain.User, error)
}

// Container holds dependencies for authentication middleware.
type Container struct {
	UserRepo UserRepository
	Logger   *logger.ZerologAdapter
}

// NewContainer creates a new middleware Container with the given dependencies.
func NewContainer(userRepo UserRepository, l *logger.ZerologAdapter) *Container {
	return &Container{
		UserRepo: userRepo,
		Logger:   l,
	}
}

type contextKey string

const (
	CtxUserID contextKey = "user_id"
	CtxRole   contextKey = "role"
)

// Auth returns a middleware that validates JWT tokens from the Authorization header.
func (c *Container) Auth(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.authenticate(ctx, secret); err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		ctx.Next()
	}
}

func (c *Container) authenticate(ctx *gin.Context, secret string) error {
	tokenStr := ctx.GetHeader("Authorization")
	if tokenStr == "" {
		return ErrNoToken
	}

	parts := strings.Split(tokenStr, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ErrInvalidTokenFormat
	}

	userID, role, err := c.validateToken(parts[1], secret)
	if err != nil {
		return err
	}

	// Set for Gin handlers
	ctx.Set(string(CtxUserID), userID)
	ctx.Set(string(CtxRole), domain.Role(role))

	// Set for standard context (used by services/repositories)
	reqCtx := context.WithValue(ctx.Request.Context(), CtxUserID, userID)
	reqCtx = context.WithValue(reqCtx, CtxRole, domain.Role(role))
	ctx.Request = ctx.Request.WithContext(reqCtx)

	return nil
}

// validateToken parses and validates a JWT token string.
// Returns the user ID and role extracted from token claims.
func (c *Container) validateToken(tokenStr, secret string) (uuid.UUID, string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return uuid.Nil, "", ErrExpiredToken
		}
		return uuid.Nil, "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		c.Logger.Error("JWT claims error", zap.Bool("ok", ok), zap.Bool("valid", token.Valid))
		return uuid.Nil, "", ErrInvalidToken
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		c.Logger.Error("Missing user_id claim", zap.Any("claims", claims))
		return uuid.Nil, "", ErrInvalidToken
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, "", ErrInvalidToken
	}

	role, ok := claims["role"].(string)
	if !ok {
		return uuid.Nil, "", ErrInvalidToken
	}

	return userID, role, nil
}

// GetUserID extracts the user ID from the request context.
// Returns the user ID and a boolean indicating whether it was found.
func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(CtxUserID).(uuid.UUID)
	return userID, ok
}

// GetRole extracts the user role from the request context.
func GetRole(ctx context.Context) (domain.Role, bool) {
	role, ok := ctx.Value(CtxRole).(domain.Role)
	return role, ok
}

// AdminOnly returns a middleware that requires admin role.
func (c *Container) AdminOnly(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.authenticate(ctx, secret); err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		role, _ := ctx.Get(string(CtxRole))
		if role != domain.RoleAdmin {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied: admin only"})
			return
		}

		ctx.Next()
	}
}

// DispatcherOrAdmin returns a middleware that requires either dispatcher or admin role.
func (c *Container) DispatcherOrAdmin(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.authenticate(ctx, secret); err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		role, _ := ctx.Get(string(CtxRole))
		if role != domain.RoleAdmin && role != domain.RoleDispatcher {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied: insufficient permissions"})
			return
		}

		ctx.Next()
	}
}
