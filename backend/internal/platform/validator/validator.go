// Package validator wraps go-playground/validator and converts validation
// failures into the API's field-level error envelope.
package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	playvalidator "github.com/go-playground/validator/v10"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

var validate = newValidator()

func newValidator() *playvalidator.Validate {
	v := playvalidator.New(playvalidator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return field.Name
		}
		if name != "" {
			return name
		}
		return field.Name
	})
	return v
}

// Struct validates a DTO and returns an apperror with field-level messages.
func Struct(value any) error {
	err := validate.Struct(value)
	if err == nil {
		return nil
	}

	var validationErrors playvalidator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return apperror.BadRequest("Invalid request body")
	}

	fields := make(map[string]string, len(validationErrors))
	for _, fieldErr := range validationErrors {
		fields[fieldErr.Field()] = messageFor(fieldErr)
	}
	return apperror.Validation(fields)
}

func messageFor(fieldErr playvalidator.FieldError) string {
	field := fieldErr.Field()
	switch fieldErr.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fieldErr.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fieldErr.Param())
	case "uuid":
		return field + " must be a valid UUID"
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(fieldErr.Param(), " ", ", "))
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, fieldErr.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, fieldErr.Param())
	default:
		return field + " is invalid"
	}
}
