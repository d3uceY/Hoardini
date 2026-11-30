package users

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID              uuid.UUID
	Name            string
	Email           string
	Role            string
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (u User) EmailVerified() bool {
	return u.EmailVerifiedAt != nil
}
