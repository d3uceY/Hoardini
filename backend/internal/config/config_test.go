package config

import (
	"strings"
	"testing"
	"time"
)

func setValidEnvironment(t *testing.T) {
	t.Helper()
	values := map[string]string{
		"APP_ENV":                       "test",
		"APP_NAME":                      "hoardini-api-test",
		"APP_PORT":                      "8080",
		"APP_FRONTEND_URL":              "http://localhost:5173",
		"DATABASE_URL":                  "postgres://postgres:postgres@localhost:5432/hoardini_test?sslmode=disable",
		"JWT_SECRET":                    strings.Repeat("s", 32),
		"JWT_ISSUER":                    "hoardini-test",
		"BCRYPT_COST":                   "4",
		"CORS_ALLOWED_ORIGINS":          "http://localhost:5173",
		"RATE_LIMIT_MAX":                "100",
		"RATE_LIMIT_WINDOW":             "1m",
		"MAIL_DRIVER":                   "log",
		"MAIL_FROM":                     "Hoardini <no-reply@example.com>",
		"REDIS_URL":                     "",
		"TRUSTED_PROXIES":               "",
		"RATE_LIMIT_LOGIN_MAX":          "5",
		"RATE_LIMIT_REGISTER_MAX":       "5",
		"RATE_LIMIT_PASSWORD_RESET_MAX": "3",
		"RATE_LIMIT_VERIFICATION_MAX":   "5",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	setValidEnvironment(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.App.Name != "hoardini-api-test" {
		t.Fatalf("app name = %q", cfg.App.Name)
	}
	if cfg.Auth.BcryptCost != 4 {
		t.Fatalf("bcrypt cost = %d", cfg.Auth.BcryptCost)
	}
	if cfg.RateLimit.Window != time.Minute {
		t.Fatalf("rate window = %v", cfg.RateLimit.Window)
	}
	if cfg.Database.MaxConns != 20 || cfg.Database.MinConns != 2 {
		t.Fatalf("database defaults = max %d min %d", cfg.Database.MaxConns, cfg.Database.MinConns)
	}
	if cfg.Mail.Driver != "log" {
		t.Fatalf("mail driver = %q", cfg.Mail.Driver)
	}
}

func TestLoadRejectsMalformedDuration(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("RATE_LIMIT_WINDOW", "one-minute")

	if _, err := Load(); err == nil {
		t.Fatal("expected malformed duration to fail")
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("JWT_SECRET", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected missing JWT secret to fail")
	}
}

func TestValidateRejectsProductionLogMailer(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	cfg.App.Env = "production"
	cfg.Mail.Driver = "log"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production log mailer to be rejected")
	}
}

func TestValidateRejectsProductionWildcardCORS(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	cfg.App.Env = "production"
	cfg.CORS.AllowedOrigins = []string{"*"}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected wildcard production CORS to be rejected")
	}
}

func TestValidateRejectsInvalidTrustedProxy(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	cfg.App.TrustedProxies = []string{"not-an-ip"}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid trusted proxy to be rejected")
	}
}

func TestValidateRejectsOriginWithPath(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	cfg.CORS.AllowedOrigins = []string{"https://example.com/path"}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected origin with a path to be rejected")
	}
}
