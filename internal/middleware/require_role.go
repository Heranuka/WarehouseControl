package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"wb-l3.7/internal/models/domain"
)

// RequireRole returns a middleware that checks if the authenticated user has
// one of the required roles. It expects the role to be present in the request
// context (set by Auth middleware) and returns 403 Forbidden if the user lacks
// the necessary permissions.
func RequireRole(requiredRoles ...domain.Role) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		roleVal, ok := ctx.Get(string(CtxRole))
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "role not found in context",
			})
			return
		}

		role, ok := roleVal.(domain.Role)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "invalid role type in context",
			})
			return
		}

		hasRequiredRole := false
		for _, reqRole := range requiredRoles {
			if role == reqRole {
				hasRequiredRole = true
				break
			}
		}

		if !hasRequiredRole {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "access denied: insufficient permissions",
			})
			return
		}

		ctx.Next()
	}
}
