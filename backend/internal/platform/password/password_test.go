package password

import (
	"errors"
	"strings"
	"testing"
)

func TestHasherRoundTrip(t *testing.T) {
	hasher := NewHasher(4)
	hash, err := hasher.Hash("a sufficiently long password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if hash == "a sufficiently long password" {
		t.Fatal("password was not hashed")
	}
	if err := hasher.Verify(hash, "a sufficiently long password"); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if err := hasher.Verify(hash, "the wrong password entirely"); !errors.Is(err, ErrMismatch) {
		t.Fatalf("wrong password error = %v", err)
	}
}

func TestHasherRejectsInvalidLengths(t *testing.T) {
	hasher := NewHasher(4)
	if _, err := hasher.Hash("short"); err == nil {
		t.Fatal("expected short password to fail")
	}
	if _, err := hasher.Hash(strings.Repeat("x", 73)); err == nil {
		t.Fatal("expected long password to fail")
	}
}
