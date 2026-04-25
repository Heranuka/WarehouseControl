// Package validation provides request validation utilities.
package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func Validate(req interface{}) error {
	v := validator.New()

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := fld.Tag.Get("json")
		if name == "" {
			return fld.Name
		}
		name = strings.Split(name, ",")[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})

	return v.Struct(req)
}

func FormatError(err error) map[string]string {
	errs := make(map[string]string)

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, e := range validationErrors {
			field := e.Field()

			switch e.Tag() {
			case "required":
				errs[field] = "field is required"
			case "email":
				errs[field] = "invalid email format"
			case "min":
				errs[field] = fmt.Sprintf("must be at least %s characters", e.Param())
			case "oneof":
				errs[field] = fmt.Sprintf("must be one of: %s", e.Param())
			default:
				errs[field] = "invalid value"
			}
		}
	}

	return errs
}
