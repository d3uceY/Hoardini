package validator

import (
	"errors"
	"testing"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
)

type sampleRequest struct {
	Name  string `json:"name" validate:"required,min=2,max=5"`
	Email string `json:"email" validate:"required,email"`
}

func TestStructReturnsFieldErrors(t *testing.T) {
	err := Struct(sampleRequest{Name: "A", Email: "not-an-email"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error type = %T", err)
	}
	if appErr.Code != "VALIDATION_FAILED" || appErr.Status != 400 {
		t.Fatalf("error = %+v", appErr)
	}
	if appErr.Fields["name"] == "" || appErr.Fields["email"] == "" {
		t.Fatalf("fields = %#v", appErr.Fields)
	}
}

func TestStructAcceptsValidRequest(t *testing.T) {
	if err := Struct(sampleRequest{Name: "Ada", Email: "ada@example.com"}); err != nil {
		t.Fatalf("Struct() error = %v", err)
	}
}
