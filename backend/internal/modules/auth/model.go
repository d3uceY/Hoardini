package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

const (
	RoleUser  = authn.RoleUser
	RoleAdmin = authn.RoleAdmin
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrDuplicateEmail  = errors.New("email already registered")
	ErrTokenInvalid    = errors.New("token is invalid or expired")
)

type Account struct {
	ID              uuid.UUID
	Name            string
	Email           string
	PasswordHash    string
	Role            string
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (a Account) EmailVerified() bool {
	return a.EmailVerifiedAt != nil
}

type CreateAccountParams struct {
	Name         string
	Email        string
	PasswordHash string
	Role         string
}
