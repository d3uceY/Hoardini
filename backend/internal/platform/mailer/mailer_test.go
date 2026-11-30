package mailer

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestLogMailerBuildsLinks(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	mail := NewLogMailer(logger, "http://localhost:5173")

	if err := mail.SendEmailVerification(context.Background(), "ada@example.com", "Ada", "verify-token"); err != nil {
		t.Fatalf("SendEmailVerification() error = %v", err)
	}
	if err := mail.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "reset-token"); err != nil {
		t.Fatalf("SendPasswordReset() error = %v", err)
	}

	logged := output.String()
	if !strings.Contains(logged, "verify-email?token=verify-token") {
		t.Fatalf("verification link missing from log: %s", logged)
	}
	if !strings.Contains(logged, "reset-password?token=reset-token") {
		t.Fatalf("reset link missing from log: %s", logged)
	}
}
