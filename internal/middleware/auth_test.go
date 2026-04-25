package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/logger"
	"wb-l3.7/internal/models/domain"
)

type MockUserRepo struct {
}

func (m *MockUserRepo) GetByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return domain.User{}, nil
}

func generateToken(secret string, method jwt.SigningMethod, claims jwt.MapClaims) string {
	token := jwt.NewWithClaims(method, claims)
	tokenString, _ := token.SignedString([]byte(secret))
	return tokenString
}

func TestNewContainer(t *testing.T) {
	log := logger.NewZerologAdapter("test", "test")
	repo := &MockUserRepo{}
	c := NewContainer(repo, log)

	if c.Logger != log {
		t.Error("NewContainer: Logger mismatch")
	}
	if c.UserRepo != repo {
		t.Error("NewContainer: UserRepo mismatch")
	}
}

func TestGetUserID(t *testing.T) {
	targetID := uuid.New()

	ctx := context.WithValue(context.Background(), CtxUserID, targetID)
	gotID, ok := GetUserID(ctx)
	if !ok || gotID != targetID {
		t.Errorf("GetUserID: expected %v, got %v (ok: %v)", targetID, gotID, ok)
	}

	gotID, ok = GetUserID(context.Background())
	if ok {
		t.Error("GetUserID: expected false for missing ID")
	}
	if gotID != uuid.Nil {
		t.Errorf("GetUserID: expected Nil UUID, got %v", gotID)
	}

	ctxInvalid := context.WithValue(context.Background(), CtxUserID, "not-a-uuid")
	_, ok = GetUserID(ctxInvalid)
	if ok {
		t.Error("GetUserID: expected false for invalid type")
	}
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := "mysecret"
	log := logger.NewZerologAdapter("test", "test")
	c := NewContainer(&MockUserRepo{}, log)
	validUUID := uuid.New()

	tests := []struct {
		name           string
		authHeader     string
		tokenGen       func() string
		expectedStatus int
		expectedBody   string
		checkCtx       bool
	}{
		{
			name:           "No Token",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrNoToken.Error(),
		},
		{
			name:           "Invalid Format - No Bearer",
			authHeader:     "Basic 123456",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidTokenFormat.Error(),
		},
		{
			name:           "Invalid Format - Wrong parts count",
			authHeader:     "Bearer",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidTokenFormat.Error(),
		},
		{
			name:       "Invalid Signing Method (None)",
			authHeader: "Bearer ",
			tokenGen: func() string {
				token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"user_id": validUUID.String(), "role": "admin"})
				str, _ := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
				return str
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "Expired Token",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": validUUID.String(),
					"role":    "admin",
					"exp":     time.Now().Add(-1 * time.Hour).Unix(),
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrExpiredToken.Error(),
		},
		{
			name:       "Invalid Signature",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken("wrong-secret", jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": validUUID.String(),
					"role":    "admin",
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "signature is invalid",
		},
		{
			name:       "Missing user_id Claim",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"role": "admin",
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "user_id Claim is not string",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": 12345,
					"role":    "admin",
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "user_id Claim is invalid UUID",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": "not-uuid",
					"role":    "admin",
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "Missing role Claim",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": validUUID.String(),
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "Missing role Claim (not string)",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": validUUID.String(),
					"role":    123,
				})
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   ErrInvalidToken.Error(),
		},
		{
			name:       "Valid Token",
			authHeader: "Bearer ",
			tokenGen: func() string {
				return generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": validUUID.String(),
					"role":    "admin",
				})
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "OK",
			checkCtx:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()

			router.Use(c.Auth(secret))
			router.GET("/", func(ctx *gin.Context) {
				if tt.checkCtx {
					uidVal, ok := ctx.Get(string(CtxUserID))
					if !ok {
						t.Fatal("missing userID in gin context")
					}
					uid, ok := uidVal.(uuid.UUID)
					if !ok || uid != validUUID {
						t.Errorf("Context UserID mismatch. Got %v, want %v", uidVal, validUUID)
					}

					roleVal, ok := ctx.Get(string(CtxRole))
					if !ok {
						t.Fatal("missing role in gin context")
					}
					if roleVal != domain.RoleAdmin {
						t.Errorf("Context Role mismatch. Got %v", roleVal)
					}
				}
				ctx.String(http.StatusOK, "OK")
			})

			req := httptest.NewRequest("GET", "/", nil)

			headerVal := tt.authHeader
			if tt.tokenGen != nil && headerVal == "Bearer " {
				headerVal += tt.tokenGen()
			}
			if headerVal != "" {
				req.Header.Set("Authorization", headerVal)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Status code mismatch: got %d, want %d", w.Code, tt.expectedStatus)
			}

			if w.Code != http.StatusOK && !strings.Contains(strings.TrimSpace(w.Body.String()), tt.expectedBody) {
				t.Errorf("Body mismatch: got '%s', want to contain '%s'", w.Body.String(), tt.expectedBody)
			}
		})
	}
}

func TestWrappers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := "secret"
	c := NewContainer(&MockUserRepo{}, logger.NewZerologAdapter("test", "test"))
	validUUID := uuid.New()

	t.Run("AdminOnly", func(t *testing.T) {
		token := generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": validUUID.String(),
			"role":    string(domain.RoleAdmin),
		})

		router := gin.New()
		router.Use(c.AdminOnly(secret))
		router.GET("/", func(ctx *gin.Context) {
			ctx.String(http.StatusOK, "OK")
		})

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("AdminOnly failed, status: %d, body: %s", w.Code, w.Body.String())
		}
	})

	t.Run("DispatcherOrAdmin", func(t *testing.T) {
		token := generateToken(secret, jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": validUUID.String(),
			"role":    string(domain.RoleDispatcher),
		})

		router := gin.New()
		router.Use(c.DispatcherOrAdmin(secret))
		router.GET("/", func(ctx *gin.Context) {
			ctx.String(http.StatusOK, "OK")
		})

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("DispatcherOrAdmin failed, status: %d, body: %s", w.Code, w.Body.String())
		}
	})
}
