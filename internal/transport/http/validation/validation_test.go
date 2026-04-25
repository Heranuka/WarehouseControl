package validation

import (
	"errors"
	"testing"
)

type TestStruct struct {
	RequiredField string `validate:"required"`
	EmailField    string `validate:"email"`
	MinField      string `validate:"min=5"`
	OneOfField    string `validate:"oneof=red blue"`
	DefaultField  int    `validate:"max=10"`
}

func TestValidateAndFormatError(t *testing.T) {
	tests := []struct {
		name         string
		input        TestStruct
		expectValid  bool
		expectedErrs map[string]string
	}{
		{
			name: "Valid Input",
			input: TestStruct{
				RequiredField: "exists",
				EmailField:    "test@example.com",
				MinField:      "12345",
				OneOfField:    "red",
				DefaultField:  5,
			},
			expectValid:  true,
			expectedErrs: nil,
		},
		{
			name: "All Validation Errors Triggered",
			input: TestStruct{
				RequiredField: "",
				EmailField:    "not-email",
				MinField:      "123",
				OneOfField:    "green",
				DefaultField:  20,
			},
			expectValid: false,
			expectedErrs: map[string]string{
				"RequiredField": "field is required",
				"EmailField":    "invalid email format",
				"MinField":      "must be at least 5 characters",
				"OneOfField":    "must be one of: red blue",
				"DefaultField":  "invalid value",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.input)

			if tt.expectValid {
				if err != nil {
					t.Errorf("Validate() expected no error, got %v", err)
				}

				return
			}

			if err == nil {
				t.Error("Validate() expected error, got nil")
				return
			}

			formatted := FormatError(err)

			if len(formatted) != len(tt.expectedErrs) {
				t.Errorf("FormatError() returned %d errors, want %d", len(formatted), len(tt.expectedErrs))
			}

			for field, msg := range tt.expectedErrs {
				if gotMsg, ok := formatted[field]; !ok || gotMsg != msg {
					t.Errorf("FormatError() for field '%s' = '%s', want '%s'", field, gotMsg, msg)
				}
			}
		})
	}
}

func TestFormatErrorNonValidation(t *testing.T) {
	err := errors.New("some db error")

	formatted := FormatError(err)

	if formatted == nil {
		t.Error("FormatError() returned nil map, expected empty map")
	}

	if len(formatted) != 0 {
		t.Errorf("FormatError() expected empty map for non-validation error, got %v", formatted)
	}
}
