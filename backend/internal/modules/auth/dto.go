package auth

import "time"

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=12,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,max=72"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required,min=32,max=512"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required,min=32,max=512"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" validate:"required,min=32,max=512"`
	Password string `json:"password" validate:"required,min=12,max=72"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required,min=32,max=512"`
}

type SessionResponse struct {
	AccessToken      string `json:"accessToken"`
	RefreshToken     string `json:"refreshToken"`
	TokenType        string `json:"tokenType"`
	ExpiresIn        int64  `json:"expiresIn"`
	RefreshExpiresIn int64  `json:"refreshExpiresIn"`
}

type AccountResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	SiteID        string    `json:"siteId"`
	EmailVerified bool      `json:"emailVerified"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type AuthResponse struct {
	User   AccountResponse `json:"user"`
	Tokens SessionResponse `json:"tokens"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func NewAccountResponse(account Account) AccountResponse {
	return AccountResponse{
		ID:            account.ID.String(),
		Name:          account.Name,
		Email:         account.Email,
		Role:          account.Role,
		SiteID:        account.SiteID.String(),
		EmailVerified: account.EmailVerified(),
		CreatedAt:     account.CreatedAt,
		UpdatedAt:     account.UpdatedAt,
	}
}
