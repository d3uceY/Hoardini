package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/d3uceY/Hoardini/backend/internal/app"
	"github.com/d3uceY/Hoardini/backend/internal/config"
	"github.com/d3uceY/Hoardini/backend/internal/database"
	"github.com/d3uceY/Hoardini/backend/internal/platform/password"
)

type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *apiError       `json:"error"`
	Meta    json.RawMessage `json:"meta"`
}

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields"`
}

type userPayload struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	EmailVerified bool   `json:"emailVerified"`
}

type tokensPayload struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	ExpiresIn    int64  `json:"expiresIn"`
}

type authPayload struct {
	User   userPayload   `json:"user"`
	Tokens tokensPayload `json:"tokens"`
}

func testConfig(databaseURL string) config.Config {
	return config.Config{
		App: config.AppConfig{
			Name:            "hoardini-integration",
			Env:             "test",
			Port:            "8080",
			FrontendURL:     "http://localhost:5173",
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    5 * time.Second,
			IdleTimeout:     30 * time.Second,
			ShutdownTimeout: 5 * time.Second,
		},
		Database: config.DatabaseConfig{
			URL:             databaseURL,
			MaxConns:        5,
			MinConns:        0,
			MaxConnLifetime: time.Hour,
			ConnectTimeout:  5 * time.Second,
		},
		Auth: config.AuthConfig{
			JWTSecret:            strings.Repeat("s", 32),
			JWTIssuer:            "hoardini-integration",
			AccessTTL:            15 * time.Minute,
			RefreshTTL:           24 * time.Hour,
			EmailVerificationTTL: time.Hour,
			PasswordResetTTL:     time.Hour,
			BcryptCost:           4,
		},
		CORS: config.CORSConfig{AllowedOrigins: []string{"http://localhost:5173"}, MaxAge: 0},
		RateLimit: config.RateLimitConfig{
			Max: 10_000, Window: time.Minute,
			LoginMax: 1_000, RegisterMax: 1_000,
			PasswordResetMax: 1_000, VerificationMax: 1_000,
		},
		Mail: config.MailConfig{
			Driver: "log", From: "Hoardini <no-reply@example.com>",
			SMTPTLS: true, Timeout: time.Second,
		},
	}
}

func doJSON(t *testing.T, app *fiber.App, method, path string, body any, token string) (int, envelope) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var parsed envelope
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("decode response %q: %v", raw, err)
		}
	}
	return res.StatusCode, parsed
}

func decodeData[T any](t *testing.T, data json.RawMessage) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	return value
}

func TestAPIFlowAgainstPostgreSQL(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adminPool, err := database.Connect(ctx, config.DatabaseConfig{
		URL: databaseURL, MaxConns: 2, MinConns: 0,
		MaxConnLifetime: time.Hour, ConnectTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer adminPool.Close()
	if _, err := adminPool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	application, err := app.New(testConfig(databaseURL), logger)
	if err != nil {
		t.Fatalf("app.New() error = %v", err)
	}
	defer application.Close()
	httpApp := application.HTTP

	status, body := doJSON(t, httpApp, http.MethodGet, "/health", nil, "")
	if status != http.StatusOK || !body.Success {
		t.Fatalf("health = %d %+v", status, body)
	}
	status, body = doJSON(t, httpApp, http.MethodGet, "/ready", nil, "")
	if status != http.StatusOK || !body.Success {
		t.Fatalf("ready = %d %+v", status, body)
	}

	register := map[string]string{
		"name":     "Integration User",
		"email":    "Integration.User@Example.com",
		"password": "correct horse battery staple",
	}
	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/register", register, "")
	if status != http.StatusCreated || !body.Success {
		t.Fatalf("register = %d %+v", status, body)
	}
	created := decodeData[authPayload](t, body.Data)
	if created.User.Email != "integration.user@example.com" {
		t.Fatalf("email = %q", created.User.Email)
	}
	if created.Tokens.AccessToken == "" || created.Tokens.RefreshToken == "" {
		t.Fatal("missing tokens")
	}

	var email, hash string
	if err := adminPool.QueryRow(ctx, "SELECT email, password_hash FROM users WHERE id = $1", created.User.ID).Scan(&email, &hash); err != nil {
		t.Fatalf("query created user: %v", err)
	}
	if email != "integration.user@example.com" {
		t.Fatalf("database email = %q", email)
	}
	if err := password.NewHasher(4).Verify(hash, "correct horse battery staple"); err != nil {
		t.Fatalf("database password hash invalid: %v", err)
	}

	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"name": "Duplicate", "email": "INTEGRATION.USER@example.com", "password": "another secure password",
	}, "")
	if status != http.StatusConflict || body.Error == nil || body.Error.Code != "CONFLICT" {
		t.Fatalf("duplicate register = %d %+v", status, body)
	}

	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"name": "Unknown Field", "email": "unknown@example.com", "password": "another secure password", "role": "admin",
	}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("unknown field status = %d %+v", status, body)
	}

	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "integration.user@example.com", "password": "wrong password",
	}, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong login status = %d", status)
	}

	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "INTEGRATION.USER@EXAMPLE.COM", "password": "correct horse battery staple",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("login status = %d %+v", status, body)
	}
	login := decodeData[authPayload](t, body.Data)

	status, body = doJSON(t, httpApp, http.MethodGet, "/api/v1/auth/me", nil, login.Tokens.AccessToken)
	if status != http.StatusOK || decodeData[userPayload](t, body.Data).ID != created.User.ID {
		t.Fatalf("auth me = %d %+v", status, body)
	}
	status, body = doJSON(t, httpApp, http.MethodGet, "/api/v1/users/me", nil, login.Tokens.AccessToken)
	if status != http.StatusOK {
		t.Fatalf("users me = %d", status)
	}
	// The registrant becomes the owner of the site created with the account, so
	// listing users is allowed for them.
	status, body = doJSON(t, httpApp, http.MethodGet, "/api/v1/users", nil, login.Tokens.AccessToken)
	if status != http.StatusOK {
		t.Fatalf("owner list = %d %+v", status, body)
	}
	status, _ = doJSON(t, httpApp, http.MethodGet, "/api/v1/users/me", nil, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated me = %d", status)
	}

	status, body = doJSON(t, httpApp, http.MethodPatch, "/api/v1/users/me", map[string]string{"name": "Renamed User"}, login.Tokens.AccessToken)
	if status != http.StatusOK || decodeData[userPayload](t, body.Data).Name != "Renamed User" {
		t.Fatalf("update me = %d %+v", status, body)
	}

	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refreshToken": login.Tokens.RefreshToken}, "")
	if status != http.StatusOK {
		t.Fatalf("refresh = %d %+v", status, body)
	}
	refreshed := decodeData[authPayload](t, body.Data)
	if refreshed.Tokens.RefreshToken == login.Tokens.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	status, _ = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refreshToken": login.Tokens.RefreshToken}, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("reused refresh = %d", status)
	}

	status, _ = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/logout", map[string]string{"refreshToken": refreshed.Tokens.RefreshToken}, "")
	if status != http.StatusNoContent {
		t.Fatalf("logout = %d", status)
	}
	status, _ = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refreshToken": refreshed.Tokens.RefreshToken}, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("refresh after logout = %d", status)
	}

	if _, err := adminPool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE id = $1", created.User.ID); err != nil {
		t.Fatalf("promote user: %v", err)
	}
	status, body = doJSON(t, httpApp, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "integration.user@example.com", "password": "correct horse battery staple",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("admin login = %d %+v", status, body)
	}
	adminLogin := decodeData[authPayload](t, body.Data)

	status, body = doJSON(t, httpApp, http.MethodGet, "/api/v1/users?page=1&limit=10", nil, adminLogin.Tokens.AccessToken)
	if status != http.StatusOK {
		t.Fatalf("admin list = %d %+v", status, body)
	}
	var listed []userPayload
	if err := json.Unmarshal(body.Data, &listed); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listed) != 1 || listed[0].Role != "admin" {
		t.Fatalf("listed = %+v", listed)
	}
	var meta struct {
		Page  int   `json:"page"`
		Limit int   `json:"limit"`
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(body.Meta, &meta); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	if meta.Total != 1 {
		t.Fatalf("meta = %+v", meta)
	}

	status, _ = doJSON(t, httpApp, http.MethodDelete, "/api/v1/users/"+created.User.ID, nil, adminLogin.Tokens.AccessToken)
	if status != http.StatusNoContent {
		t.Fatalf("delete user = %d", status)
	}
	status, _ = doJSON(t, httpApp, http.MethodGet, "/api/v1/users/me", nil, adminLogin.Tokens.AccessToken)
	if status != http.StatusNotFound {
		t.Fatalf("me after delete = %d", status)
	}
}
