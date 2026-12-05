package authn

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestManagerIssuesAndParsesAccessToken(t *testing.T) {
	manager, err := NewManager(strings.Repeat("k", 32), "test-issuer", time.Minute)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	manager.now = func() time.Time { return fixed }

	userID := uuid.New()
	issued, err := manager.Issue(userID, RoleAdmin)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if issued == "" {
		t.Fatal("Issue() returned an empty token")
	}

	principal, err := manager.Parse(issued)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if principal.UserID != userID || principal.Role != RoleAdmin {
		t.Fatalf("principal = %+v", principal)
	}
}

func TestManagerRejectsExpiredAndTamperedTokens(t *testing.T) {
	manager, err := NewManager(strings.Repeat("k", 32), "test-issuer", time.Minute)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	manager.now = func() time.Time { return fixed }
	issued, err := manager.Issue(uuid.New(), RoleStaff)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	manager.now = func() time.Time { return fixed.Add(2 * time.Minute) }
	if _, err := manager.Parse(issued); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired token error = %v", err)
	}

	manager.now = func() time.Time { return fixed }
	if _, err := manager.Parse(issued + "x"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("tampered token error = %v", err)
	}
}

func TestManagerRejectsWrongIssuer(t *testing.T) {
	first, _ := NewManager(strings.Repeat("k", 32), "issuer-one", time.Minute)
	second, _ := NewManager(strings.Repeat("k", 32), "issuer-two", time.Minute)
	issued, err := first.Issue(uuid.New(), RoleStaff)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := second.Parse(issued); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong issuer error = %v", err)
	}
}

func TestNewOpaqueTokenIsRandomAndHashable(t *testing.T) {
	first, firstHash, err := NewOpaqueToken()
	if err != nil {
		t.Fatalf("NewOpaqueToken() error = %v", err)
	}
	second, _, err := NewOpaqueToken()
	if err != nil {
		t.Fatalf("NewOpaqueToken() error = %v", err)
	}
	if first == second {
		t.Fatal("opaque tokens should not repeat")
	}
	if len(first) < 40 {
		t.Fatalf("opaque token is too short: %q", first)
	}
	if string(firstHash) != string(HashOpaqueToken(first)) {
		t.Fatal("token hash is not stable")
	}
}
