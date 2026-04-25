package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"wb-l3.7/internal/models/domain"
)

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		RoleAdmin  = domain.RoleAdmin
		RoleUser   = domain.RoleDispatcher
		RoleViewer = domain.RoleViewer
	)

	tests := []struct {
		name           string
		roleVal        any
		requiredRoles  []domain.Role
		expectedStatus int
		expectedBody   string
		withRoleInCtx  bool
	}{
		{
			name:           "Context missing role key",
			withRoleInCtx:  false,
			requiredRoles:  []domain.Role{RoleAdmin},
			expectedStatus: http.StatusForbidden,
			expectedBody:   `{"error":"role not found in context"}`,
		},
		{
			name:           "Context has wrong type (not domain.Role)",
			withRoleInCtx:  true,
			roleVal:        12345,
			requiredRoles:  []domain.Role{RoleAdmin},
			expectedStatus: http.StatusForbidden,
			expectedBody:   `{"error":"invalid role type in context"}`,
		},
		{
			name:           "Access Denied (Role mismatch)",
			withRoleInCtx:  true,
			roleVal:        RoleUser,
			requiredRoles:  []domain.Role{RoleAdmin},
			expectedStatus: http.StatusForbidden,
			expectedBody:   `{"error":"access denied: insufficient permissions"}`,
		},
		{
			name:           "Success (Role matches)",
			withRoleInCtx:  true,
			roleVal:        RoleAdmin,
			requiredRoles:  []domain.Role{RoleAdmin, RoleUser},
			expectedStatus: http.StatusOK,
			expectedBody:   "success",
		},
		{
			name:           "Success (Viewer role matches)",
			withRoleInCtx:  true,
			roleVal:        RoleViewer,
			requiredRoles:  []domain.Role{RoleViewer},
			expectedStatus: http.StatusOK,
			expectedBody:   "success",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()

			router.Use(func(c *gin.Context) {
				if tt.withRoleInCtx {
					c.Set("role", tt.roleVal)
				}
				c.Next()
			})

			router.Use(RequireRole(tt.requiredRoles...))

			router.GET("/", func(c *gin.Context) {
				c.String(http.StatusOK, "success")
			})

			req := httptest.NewRequest("GET", "/", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			body := strings.TrimSpace(w.Body.String())
			if body != tt.expectedBody {
				t.Errorf("expected body %q, got %q", tt.expectedBody, body)
			}
		})
	}
}
