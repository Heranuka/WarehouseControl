package helpers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
)

func TestDecodeJSON(t *testing.T) {
	type TestPayload struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name      string
		body      string
		expectErr bool
	}{
		{
			name:      "Valid JSON",
			body:      `{"name": "Alice"}`,
			expectErr: false,
		},
		{
			name:      "Unknown Field (DisallowUnknownFields)",
			body:      `{"name": "Alice", "age": 30}`,
			expectErr: true,
		},
		{
			name:      "Malformed JSON",
			body:      `{"name": "Ali`,
			expectErr: true,
		},
		{
			name:      "Empty Body",
			body:      ``,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var dst TestPayload

			err := DecodeJSON(req, &dst)

			if (err != nil) != tt.expectErr {
				t.Errorf("DecodeJSON() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr && dst.Name != "Alice" {
				t.Errorf("expected Name 'Alice', got '%s'", dst.Name)
			}
		})
	}
}

func TestSafePrefix(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{
			name: "String shorter than N",
			s:    "hello",
			n:    10,
			want: "hello",
		},
		{
			name: "String equal to N",
			s:    "hello",
			n:    5,
			want: "hello",
		},
		{
			name: "String longer than N",
			s:    "helloworld",
			n:    5,
			want: "hello...",
		},
		{
			name: "Empty string",
			s:    "",
			n:    5,
			want: "",
		},
		{
			name: "N is zero",
			s:    "abc",
			n:    0,
			want: "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SafePrefix(tt.s, tt.n); got != tt.want {
				t.Errorf("SafePrefix() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSafeCodePrefix(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{
			name: "Long code (>3)",
			code: "123456",
			want: "123***",
		},
		{
			name: "Code length exactly 3",
			code: "123",
			want: "123***",
		},
		{
			name: "Short code (<3)",
			code: "12",
			want: "***",
		},
		{
			name: "Single char",
			code: "1",
			want: "***",
		},
		{
			name: "Empty code",
			code: "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SafeCodePrefix(tt.code); got != tt.want {
				t.Errorf("SafeCodePrefix() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseUUIDParam(t *testing.T) {
	validUUID := uuid.New()

	router := ginext.New("")
	router.GET("/items/:id", func(c *ginext.Context) {
		got, err := ParseUUIDParam(c, "id")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != validUUID {
			t.Fatalf("got %v, want %v", got, validUUID)
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/items/"+validUUID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}
