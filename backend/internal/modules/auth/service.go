package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
	"github.com/d3uceY/Hoardini/backend/internal/platform/mailer"
	"github.com/d3uceY/Hoardini/backend/internal/platform/password"
)

type Options struct {
	AccessTTL            time.Duration
	RefreshTTL           time.Duration
	EmailVerificationTTL time.Duration
	PasswordResetTTL     time.Duration
}

type Service struct {
	repo      Repository
	tokens    *authn.Manager
	hasher    *password.Hasher
	mailer    mailer.Mailer
	logger    *slog.Logger
	opts      Options
	dummyHash string
	now       func() time.Time
}

func NewService(
	repo Repository,
	tokens *authn.Manager,
	hasher *password.Hasher,
	mail mailer.Mailer,
	logger *slog.Logger,
	opts Options,
) (*Service, error) {
	if repo == nil || tokens == nil || hasher == nil || mail == nil || logger == nil {
		return nil, errors.New("auth service requires repository, token manager, hasher, mailer, and logger")
	}
	if opts.AccessTTL <= 0 || opts.RefreshTTL <= 0 || opts.EmailVerificationTTL <= 0 || opts.PasswordResetTTL <= 0 {
		return nil, errors.New("auth token TTLs must be positive")
	}
	dummy, err := hasher.Hash("placeholder-password-never-used")
	if err != nil {
		return nil, fmt.Errorf("create timing-safe password hash: %w", err)
	}
	return &Service{
		repo:      repo,
		tokens:    tokens,
		hasher:    hasher,
		mailer:    mail,
		logger:    logger,
		opts:      opts,
		dummyHash: dummy,
		now:       time.Now,
	}, nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (AuthResponse, error) {
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 100 {
		return AuthResponse{}, apperror.Validation(map[string]string{
			"name": "name must be between 2 and 100 characters",
		})
	}

	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return AuthResponse{}, err
	}

	// The account that creates the organization owns it.
	account, err := s.repo.CreateAccountWithOrganization(ctx, defaultTenantName(name, "'s organization"), defaultTenantName(name, "'s site"), CreateAccountParams{
		Name:         name,
		Email:        normalizeEmail(req.Email),
		PasswordHash: hash,
		Role:         authn.RoleOwner,
	})
	if errors.Is(err, ErrDuplicateEmail) {
		return AuthResponse{}, apperror.Conflict("An account with that email already exists")
	}
	if err != nil {
		return AuthResponse{}, apperror.Internal(err)
	}

	if err := s.sendVerification(ctx, account); err != nil {
		s.logger.ErrorContext(ctx, "could not queue verification email", "user_id", account.ID, "error", err)
	}

	session, err := s.issueSession(ctx, account)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: NewAccountResponse(account), Tokens: session}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (AuthResponse, error) {
	account, err := s.repo.GetAccountByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, ErrAccountNotFound) {
		// Burn roughly the same work as a real bcrypt comparison so account
		// existence is not obvious from response timing.
		_ = s.hasher.Verify(s.dummyHash, req.Password)
		return AuthResponse{}, apperror.Unauthorized("Invalid email or password")
	}
	if err != nil {
		return AuthResponse{}, apperror.Internal(err)
	}

	if err := s.hasher.Verify(account.PasswordHash, req.Password); err != nil {
		if errors.Is(err, password.ErrMismatch) {
			return AuthResponse{}, apperror.Unauthorized("Invalid email or password")
		}
		return AuthResponse{}, apperror.Internal(err)
	}

	session, err := s.issueSession(ctx, account)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: NewAccountResponse(account), Tokens: session}, nil
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (AuthResponse, error) {
	userID, err := s.repo.ConsumeRefreshToken(ctx, authn.HashOpaqueToken(req.RefreshToken))
	if errors.Is(err, ErrTokenInvalid) {
		return AuthResponse{}, apperror.Unauthorized("The refresh token is invalid or has expired")
	}
	if err != nil {
		return AuthResponse{}, apperror.Internal(err)
	}

	account, err := s.repo.GetAccountByID(ctx, userID)
	if errors.Is(err, ErrAccountNotFound) {
		return AuthResponse{}, apperror.Unauthorized("The account is no longer available")
	}
	if err != nil {
		return AuthResponse{}, apperror.Internal(err)
	}

	session, err := s.issueSession(ctx, account)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: NewAccountResponse(account), Tokens: session}, nil
}

func (s *Service) Logout(ctx context.Context, req LogoutRequest) error {
	if err := s.repo.RevokeRefreshToken(ctx, authn.HashOpaqueToken(req.RefreshToken)); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, req ForgotPasswordRequest) error {
	account, err := s.repo.GetAccountByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, ErrAccountNotFound) {
		// Do not disclose whether an account exists.
		return nil
	}
	if err != nil {
		return apperror.Internal(err)
	}

	if err := s.sendPasswordReset(ctx, account); err != nil {
		s.logger.ErrorContext(ctx, "could not queue password reset email", "user_id", account.ID, "error", err)
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return err
	}

	userID, err := s.repo.ConsumePasswordResetToken(ctx, authn.HashOpaqueToken(req.Token))
	if errors.Is(err, ErrTokenInvalid) {
		return apperror.BadRequest("This password reset link is invalid or has expired")
	}
	if err != nil {
		return apperror.Internal(err)
	}

	if err := s.repo.UpdatePassword(ctx, userID, hash); err != nil {
		return apperror.Internal(err)
	}
	if err := s.repo.RevokeAllRefreshTokens(ctx, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, req VerifyEmailRequest) error {
	userID, err := s.repo.ConsumeEmailVerificationToken(ctx, authn.HashOpaqueToken(req.Token))
	if errors.Is(err, ErrTokenInvalid) {
		return apperror.BadRequest("This verification link is invalid or has expired")
	}
	if err != nil {
		return apperror.Internal(err)
	}
	if err := s.repo.MarkEmailVerified(ctx, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	account, err := s.repo.GetAccountByID(ctx, userID)
	if errors.Is(err, ErrAccountNotFound) {
		return apperror.Unauthorized("The account is no longer available")
	}
	if err != nil {
		return apperror.Internal(err)
	}
	if account.EmailVerified() {
		return apperror.Conflict("This email address is already verified")
	}
	if err := s.sendVerification(ctx, account); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (AccountResponse, error) {
	account, err := s.repo.GetAccountByID(ctx, userID)
	if errors.Is(err, ErrAccountNotFound) {
		return AccountResponse{}, apperror.NotFound("Account not found")
	}
	if err != nil {
		return AccountResponse{}, apperror.Internal(err)
	}
	return NewAccountResponse(account), nil
}

func (s *Service) issueSession(ctx context.Context, account Account) (SessionResponse, error) {
	access, err := s.tokens.Issue(account.ID, account.Role)
	if err != nil {
		return SessionResponse{}, apperror.Internal(err)
	}
	rawRefresh, refreshHash, err := authn.NewOpaqueToken()
	if err != nil {
		return SessionResponse{}, apperror.Internal(err)
	}
	refreshExpiresAt := s.now().UTC().Add(s.opts.RefreshTTL)
	if err := s.repo.CreateRefreshToken(ctx, account.ID, refreshHash, refreshExpiresAt); err != nil {
		return SessionResponse{}, apperror.Internal(err)
	}
	return SessionResponse{
		AccessToken:      access,
		RefreshToken:     rawRefresh,
		TokenType:        "Bearer",
		ExpiresIn:        int64(s.opts.AccessTTL.Seconds()),
		RefreshExpiresIn: int64(s.opts.RefreshTTL.Seconds()),
	}, nil
}

func (s *Service) sendVerification(ctx context.Context, account Account) error {
	raw, hash, err := authn.NewOpaqueToken()
	if err != nil {
		return err
	}
	expiresAt := s.now().UTC().Add(s.opts.EmailVerificationTTL)
	if err := s.repo.ReplaceEmailVerificationToken(ctx, account.ID, hash, expiresAt); err != nil {
		return err
	}
	return s.mailer.SendEmailVerification(ctx, account.Email, account.Name, raw)
}

func (s *Service) sendPasswordReset(ctx context.Context, account Account) error {
	raw, hash, err := authn.NewOpaqueToken()
	if err != nil {
		return err
	}
	expiresAt := s.now().UTC().Add(s.opts.PasswordResetTTL)
	if err := s.repo.ReplacePasswordResetToken(ctx, account.ID, hash, expiresAt); err != nil {
		return err
	}
	return s.mailer.SendPasswordReset(ctx, account.Email, account.Name, raw)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// defaultTenantName names the organization and site created for a self-serve
// signup. Both columns are VARCHAR(100), so the owner's name is trimmed to leave
// room for the suffix.
func defaultTenantName(owner, suffix string) string {
	const tenantNameMax = 100
	runes := []rune(owner)
	if limit := tenantNameMax - utf8.RuneCountInString(suffix); len(runes) > limit {
		runes = runes[:limit]
	}
	return string(runes) + suffix
}
