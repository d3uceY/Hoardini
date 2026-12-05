package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
	"github.com/d3uceY/Hoardini/backend/internal/platform/mailer"
	"github.com/d3uceY/Hoardini/backend/internal/platform/password"
)

type refreshGrant struct {
	userID    uuid.UUID
	expiresAt time.Time
}

type flowGrant struct {
	userID    uuid.UUID
	expiresAt time.Time
}

type fakeRepository struct {
	accounts      map[uuid.UUID]Account
	emails        map[string]uuid.UUID
	refreshTokens map[string]refreshGrant
	verifyTokens  map[string]flowGrant
	resetTokens   map[string]flowGrant
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		accounts:      make(map[uuid.UUID]Account),
		emails:        make(map[string]uuid.UUID),
		refreshTokens: make(map[string]refreshGrant),
		verifyTokens:  make(map[string]flowGrant),
		resetTokens:   make(map[string]flowGrant),
	}
}

func (r *fakeRepository) CreateAccount(_ context.Context, params CreateAccountParams) (Account, error) {
	email := strings.ToLower(params.Email)
	if _, exists := r.emails[email]; exists {
		return Account{}, ErrDuplicateEmail
	}
	now := time.Now().UTC()
	account := Account{
		ID:           uuid.New(),
		Name:         params.Name,
		Email:        email,
		PasswordHash: params.PasswordHash,
		Role:         params.Role,
		SiteID:       params.SiteID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	r.accounts[account.ID] = account
	r.emails[email] = account.ID
	return account, nil
}

func (r *fakeRepository) CreateAccountWithOrganization(ctx context.Context, _, _ string, params CreateAccountParams) (Account, error) {
	params.SiteID = uuid.New()
	return r.CreateAccount(ctx, params)
}

func (r *fakeRepository) GetAccountByID(_ context.Context, id uuid.UUID) (Account, error) {
	account, ok := r.accounts[id]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	return account, nil
}

func (r *fakeRepository) GetAccountByEmail(_ context.Context, email string) (Account, error) {
	id, ok := r.emails[strings.ToLower(email)]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	return r.accounts[id], nil
}

func (r *fakeRepository) MarkEmailVerified(_ context.Context, id uuid.UUID) error {
	account, ok := r.accounts[id]
	if !ok {
		return ErrAccountNotFound
	}
	now := time.Now().UTC()
	account.EmailVerifiedAt = &now
	account.UpdatedAt = now
	r.accounts[id] = account
	return nil
}

func (r *fakeRepository) UpdatePassword(_ context.Context, id uuid.UUID, hash string) error {
	account, ok := r.accounts[id]
	if !ok {
		return ErrAccountNotFound
	}
	account.PasswordHash = hash
	account.UpdatedAt = time.Now().UTC()
	r.accounts[id] = account
	return nil
}

func (r *fakeRepository) CreateRefreshToken(_ context.Context, userID uuid.UUID, hash []byte, expiresAt time.Time) error {
	r.refreshTokens[string(hash)] = refreshGrant{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *fakeRepository) ConsumeRefreshToken(_ context.Context, hash []byte) (uuid.UUID, error) {
	key := string(hash)
	grant, ok := r.refreshTokens[key]
	if !ok {
		return uuid.Nil, ErrTokenInvalid
	}
	delete(r.refreshTokens, key)
	return grant.userID, nil
}

func (r *fakeRepository) RevokeRefreshToken(_ context.Context, hash []byte) error {
	delete(r.refreshTokens, string(hash))
	return nil
}

func (r *fakeRepository) RevokeAllRefreshTokens(_ context.Context, userID uuid.UUID) error {
	for key, grant := range r.refreshTokens {
		if grant.userID == userID {
			delete(r.refreshTokens, key)
		}
	}
	return nil
}

func (r *fakeRepository) ReplaceEmailVerificationToken(_ context.Context, userID uuid.UUID, hash []byte, expiresAt time.Time) error {
	r.deleteFlowTokens(r.verifyTokens, userID)
	r.verifyTokens[string(hash)] = flowGrant{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *fakeRepository) ConsumeEmailVerificationToken(_ context.Context, hash []byte) (uuid.UUID, error) {
	return r.consumeFlowToken(r.verifyTokens, hash)
}

func (r *fakeRepository) ReplacePasswordResetToken(_ context.Context, userID uuid.UUID, hash []byte, expiresAt time.Time) error {
	r.deleteFlowTokens(r.resetTokens, userID)
	r.resetTokens[string(hash)] = flowGrant{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *fakeRepository) ConsumePasswordResetToken(_ context.Context, hash []byte) (uuid.UUID, error) {
	return r.consumeFlowToken(r.resetTokens, hash)
}

func (r *fakeRepository) deleteFlowTokens(tokens map[string]flowGrant, userID uuid.UUID) {
	for key, grant := range tokens {
		if grant.userID == userID {
			delete(tokens, key)
		}
	}
}

func (r *fakeRepository) consumeFlowToken(tokens map[string]flowGrant, hash []byte) (uuid.UUID, error) {
	key := string(hash)
	grant, ok := tokens[key]
	if !ok {
		return uuid.Nil, ErrTokenInvalid
	}
	delete(tokens, key)
	return grant.userID, nil
}

type sentMessage struct {
	kind  string
	to    string
	name  string
	token string
}

type fakeMailer struct {
	messages []sentMessage
	err      error
}

func (m *fakeMailer) SendEmailVerification(_ context.Context, to, name, token string) error {
	if m.err != nil {
		return m.err
	}
	m.messages = append(m.messages, sentMessage{kind: "verify", to: to, name: name, token: token})
	return nil
}

func (m *fakeMailer) SendPasswordReset(_ context.Context, to, name, token string) error {
	if m.err != nil {
		return m.err
	}
	m.messages = append(m.messages, sentMessage{kind: "reset", to: to, name: name, token: token})
	return nil
}

func (m *fakeMailer) take(kind string) (sentMessage, bool) {
	for i, message := range m.messages {
		if message.kind == kind {
			m.messages = append(m.messages[:i], m.messages[i+1:]...)
			return message, true
		}
	}
	return sentMessage{}, false
}

var _ mailer.Mailer = (*fakeMailer)(nil)

type testFixture struct {
	service *Service
	repo    *fakeRepository
	mail    *fakeMailer
}

func newTestFixture(t *testing.T) *testFixture {
	t.Helper()
	repo := newFakeRepository()
	fakeMail := &fakeMailer{}
	tokens, err := authn.NewManager(strings.Repeat("k", 32), "test", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	service, err := NewService(repo, tokens, password.NewHasher(4), fakeMail, logger, Options{
		AccessTTL:            15 * time.Minute,
		RefreshTTL:           24 * time.Hour,
		EmailVerificationTTL: time.Hour,
		PasswordResetTTL:     time.Hour,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	service.now = func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) }
	return &testFixture{service: service, repo: repo, mail: fakeMail}
}

func (f *testFixture) register(t *testing.T) AuthResponse {
	t.Helper()
	response, err := f.service.Register(context.Background(), RegisterRequest{
		Name:     "  Test User  ",
		Email:    "Test.User@Example.com",
		Password: "correct horse battery staple",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	return response
}

func requireAppError(t *testing.T, err error, status int, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s error, got nil", code)
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error type = %T: %v", err, err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("error = status %d code %s, want %d %s", appErr.Status, appErr.Code, status, code)
	}
}

func TestRegisterCreatesAccountSessionAndVerificationEmail(t *testing.T) {
	fixture := newTestFixture(t)
	result := fixture.register(t)

	if result.User.Email != "test.user@example.com" {
		t.Fatalf("email = %q", result.User.Email)
	}
	if result.User.Name != "Test User" {
		t.Fatalf("name = %q", result.User.Name)
	}
	if result.Tokens.AccessToken == "" || result.Tokens.RefreshToken == "" {
		t.Fatal("expected a complete session")
	}
	if result.Tokens.TokenType != "Bearer" || result.Tokens.ExpiresIn != 900 {
		t.Fatalf("tokens = %+v", result.Tokens)
	}

	account, err := fixture.repo.GetAccountByID(context.Background(), uuid.MustParse(result.User.ID))
	if err != nil {
		t.Fatalf("GetAccountByID() error = %v", err)
	}
	hasher := password.NewHasher(4)
	if err := hasher.Verify(account.PasswordHash, "correct horse battery staple"); err != nil {
		t.Fatalf("stored password did not verify: %v", err)
	}

	message, ok := fixture.mail.take("verify")
	if !ok || message.to != "test.user@example.com" || message.token == "" {
		t.Fatalf("verification message = %+v", message)
	}
	if err := fixture.service.VerifyEmail(context.Background(), VerifyEmailRequest{Token: message.token}); err != nil {
		t.Fatalf("VerifyEmail() error = %v", err)
	}
	self, err := fixture.service.Me(context.Background(), uuid.MustParse(result.User.ID))
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if !self.EmailVerified {
		t.Fatal("email should be verified")
	}
	if err := fixture.service.VerifyEmail(context.Background(), VerifyEmailRequest{Token: message.token}); err == nil {
		t.Fatal("verification token should be single-use")
	}
}

func TestRegisterRejectsDuplicateEmailCaseInsensitively(t *testing.T) {
	fixture := newTestFixture(t)
	fixture.register(t)

	_, err := fixture.service.Register(context.Background(), RegisterRequest{
		Name:     "Another User",
		Email:    "TEST.USER@example.com",
		Password: "another secure password",
	})
	requireAppError(t, err, 409, "CONFLICT")
}

func TestRegisterValidatesNameAndPassword(t *testing.T) {
	fixture := newTestFixture(t)
	_, err := fixture.service.Register(context.Background(), RegisterRequest{
		Name:     "   ",
		Email:    "a@example.com",
		Password: "correct horse battery staple",
	})
	requireAppError(t, err, 400, "VALIDATION_FAILED")

	_, err = fixture.service.Register(context.Background(), RegisterRequest{
		Name:     "Ada",
		Email:    "b@example.com",
		Password: "short",
	})
	requireAppError(t, err, 400, "VALIDATION_FAILED")
}

func TestLoginAcceptsCaseInsensitiveEmailAndRejectsBadCredentials(t *testing.T) {
	fixture := newTestFixture(t)
	fixture.register(t)

	result, err := fixture.service.Login(context.Background(), LoginRequest{
		Email:    "TEST.USER@example.com",
		Password: "correct horse battery staple",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.User.ID == "" || result.Tokens.AccessToken == "" {
		t.Fatal("expected login session")
	}

	_, err = fixture.service.Login(context.Background(), LoginRequest{
		Email:    "test.user@example.com",
		Password: "wrong password",
	})
	requireAppError(t, err, 401, "UNAUTHORIZED")

	_, err = fixture.service.Login(context.Background(), LoginRequest{
		Email:    "missing@example.com",
		Password: "wrong password",
	})
	requireAppError(t, err, 401, "UNAUTHORIZED")
}

func TestRefreshRotatesAndRejectsReuse(t *testing.T) {
	fixture := newTestFixture(t)
	initial := fixture.register(t)

	refreshed, err := fixture.service.Refresh(context.Background(), RefreshRequest{RefreshToken: initial.Tokens.RefreshToken})
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if refreshed.Tokens.RefreshToken == initial.Tokens.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	_, err = fixture.service.Refresh(context.Background(), RefreshRequest{RefreshToken: initial.Tokens.RefreshToken})
	requireAppError(t, err, 401, "UNAUTHORIZED")
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	fixture := newTestFixture(t)
	result := fixture.register(t)

	if err := fixture.service.Logout(context.Background(), LogoutRequest{RefreshToken: result.Tokens.RefreshToken}); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	_, err := fixture.service.Refresh(context.Background(), RefreshRequest{RefreshToken: result.Tokens.RefreshToken})
	requireAppError(t, err, 401, "UNAUTHORIZED")
}

func TestPasswordResetRevokesSessionsAndChangesPassword(t *testing.T) {
	fixture := newTestFixture(t)
	initial := fixture.register(t)

	if err := fixture.service.ForgotPassword(context.Background(), ForgotPasswordRequest{Email: "test.user@example.com"}); err != nil {
		t.Fatalf("ForgotPassword() error = %v", err)
	}
	message, ok := fixture.mail.take("reset")
	if !ok || message.token == "" {
		t.Fatal("expected password reset email")
	}

	if err := fixture.service.ResetPassword(context.Background(), ResetPasswordRequest{
		Token:    message.token,
		Password: "a brand new secure passphrase",
	}); err != nil {
		t.Fatalf("ResetPassword() error = %v", err)
	}

	if _, err := fixture.service.Refresh(context.Background(), RefreshRequest{RefreshToken: initial.Tokens.RefreshToken}); err == nil {
		t.Fatal("refresh token should be revoked after password reset")
	}
	if _, err := fixture.service.Login(context.Background(), LoginRequest{
		Email:    "test.user@example.com",
		Password: "correct horse battery staple",
	}); err == nil {
		t.Fatal("old password should no longer work")
	}
	if _, err := fixture.service.Login(context.Background(), LoginRequest{
		Email:    "test.user@example.com",
		Password: "a brand new secure passphrase",
	}); err != nil {
		t.Fatalf("new password login error = %v", err)
	}
	if err := fixture.service.ResetPassword(context.Background(), ResetPasswordRequest{
		Token:    message.token,
		Password: "yet another secure password",
	}); err == nil {
		t.Fatal("reset token should be single-use")
	}
}

func TestForgotPasswordDoesNotDiscloseUnknownAccounts(t *testing.T) {
	fixture := newTestFixture(t)
	if err := fixture.service.ForgotPassword(context.Background(), ForgotPasswordRequest{Email: "nobody@example.com"}); err != nil {
		t.Fatalf("ForgotPassword() error = %v", err)
	}
	if len(fixture.mail.messages) != 0 {
		t.Fatal("no mail should be sent for an unknown account")
	}
}

func TestResendVerificationReplacesPreviousToken(t *testing.T) {
	fixture := newTestFixture(t)
	result := fixture.register(t)
	first, _ := fixture.mail.take("verify")

	if err := fixture.service.ResendVerification(context.Background(), uuid.MustParse(result.User.ID)); err != nil {
		t.Fatalf("ResendVerification() error = %v", err)
	}
	second, ok := fixture.mail.take("verify")
	if !ok || second.token == first.token {
		t.Fatal("expected a new verification token")
	}
	if err := fixture.service.VerifyEmail(context.Background(), VerifyEmailRequest{Token: first.token}); err == nil {
		t.Fatal("old verification token should fail")
	}
	if err := fixture.service.VerifyEmail(context.Background(), VerifyEmailRequest{Token: second.token}); err != nil {
		t.Fatalf("new verification token error = %v", err)
	}
	if err := fixture.service.ResendVerification(context.Background(), uuid.MustParse(result.User.ID)); err == nil {
		t.Fatal("resend should fail once verified")
	}
}

func TestRefreshRejectsUnknownToken(t *testing.T) {
	fixture := newTestFixture(t)
	_, err := fixture.service.Refresh(context.Background(), RefreshRequest{RefreshToken: "a-token-that-is-long-enough-to-pass-validation-but-invalid"})
	requireAppError(t, err, 401, "UNAUTHORIZED")
}
