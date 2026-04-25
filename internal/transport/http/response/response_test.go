package response

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSuccessResponses(t *testing.T) {
	tests := []struct {
		name           string
		method         func(http.ResponseWriter, any) error
		input          any
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "OK Response",
			method:         OK,
			input:          map[string]string{"foo": "bar"},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"foo":"bar"}`,
		},
		{
			name:           "Created Response",
			method:         Created,
			input:          "something created",
			expectedStatus: http.StatusCreated,
			expectedBody:   `"something created"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			err := tt.method(w, tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Error("invalid content type header")
			}

			if strings.TrimSpace(w.Body.String()) != tt.expectedBody {
				t.Errorf("expected body %s, got %s", tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestFail(t *testing.T) {
	tests := []struct {
		name           string
		errInput       error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Standard Error",
			errInput:       errors.New("bad request"),
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"bad request"}`,
		},
		{
			name:           "Nil Error (fallback)",
			errInput:       nil,
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"unknown error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			err := Fail(w, tt.expectedStatus, tt.errInput)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if strings.TrimSpace(w.Body.String()) != tt.expectedBody {
				t.Errorf("expected body %s, got %s", tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestFailWithDetails(t *testing.T) {
	tests := []struct {
		name           string
		msg            string
		details        any
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "With Message and Details",
			msg:            "validation failed",
			details:        map[string]int{"field": 1},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"validation failed","details":{"field":1}}`,
		},
		{
			name:           "Empty Message (fallback)",
			msg:            "",
			details:        nil,
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"unknown error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			err := FailWithDetails(w, tt.expectedStatus, tt.msg, tt.details)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if strings.TrimSpace(w.Body.String()) != tt.expectedBody {
				t.Errorf("expected body %s, got %s", tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestInternalWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := MessageResult{Message: "test"}

	err := writeJSON(w, http.StatusOK, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Error("content-type was not set")
	}

	if w.Code != http.StatusOK {
		t.Errorf("unexpected status: got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), `"message":"test"`) {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestJSONMarshalError(t *testing.T) {
	w := httptest.NewRecorder()

	invalidData := make(chan int)

	err := OK(w, invalidData)

	if err == nil {
		t.Error("expected error from json.Marshal, got nil")
	}

	unsupportedTypeError := &json.UnsupportedTypeError{}
	if !errors.As(err, &unsupportedTypeError) {
		t.Errorf("expected json.UnsupportedTypeError, got %T", err)
	}
}

type failWriter struct {
	headers http.Header
}

func (f *failWriter) Header() http.Header {
	if f.headers == nil {
		f.headers = make(http.Header)
	}
	return f.headers
}

func (f *failWriter) WriteHeader(statusCode int) {
}

func (f *failWriter) Write(b []byte) (int, error) {
	return 0, errors.New("simulated write error")
}

func TestResponseWriterError(t *testing.T) {
	w := &failWriter{}

	err := OK(w, "test")

	if err == nil {
		t.Error("expected error from w.Write, got nil")
	}

	if err.Error() != "simulated write error" {
		t.Errorf("expected 'simulated write error', got %v", err)
	}
}

func TestMessageResultStruct(t *testing.T) {
	msg := MessageResult{Message: "hello"}
	if msg.Message != "hello" {
		t.Error("struct mismatch")
	}

	bytes, _ := json.Marshal(msg)
	if string(bytes) != `{"message":"hello"}` {
		t.Errorf("unexpected json: %s", string(bytes))
	}
}

func TestFailWithDetailsMarshalError(t *testing.T) {
	w := httptest.NewRecorder()

	err := FailWithDetails(w, 500, "oops", math.NaN())

	if err == nil {
		t.Error("expected error due to NaN marshal, got nil")
	}
}
