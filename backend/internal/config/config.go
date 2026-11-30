package config

import (
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the complete, validated configuration for the API process.
type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Auth      AuthConfig
	CORS      CORSConfig
	RateLimit RateLimitConfig
	Redis     RedisConfig
	Mail      MailConfig
}

type AppConfig struct {
	Name            string
	Env             string
	Port            string
	FrontendURL     string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	TrustedProxies  []string
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	ConnectTimeout  time.Duration
}

type AuthConfig struct {
	JWTSecret            string
	JWTIssuer            string
	AccessTTL            time.Duration
	RefreshTTL           time.Duration
	EmailVerificationTTL time.Duration
	PasswordResetTTL     time.Duration
	BcryptCost           int
}

type CORSConfig struct {
	AllowedOrigins []string
	MaxAge         int
}

type RateLimitConfig struct {
	Max              int
	Window           time.Duration
	LoginMax         int
	RegisterMax      int
	PasswordResetMax int
	VerificationMax  int
}

type RedisConfig struct {
	URL string
}

type MailConfig struct {
	Driver       string
	From         string
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPTLS      bool
	Timeout      time.Duration
}

// Load reads configuration from the process environment and validates it.
// It never silently falls back when a value is present but malformed.
func Load() (Config, error) {
	var errs []error

	getString := func(key, fallback string) string {
		value, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(value) == "" {
			return fallback
		}
		return strings.TrimSpace(value)
	}
	getInt := func(key string, fallback int) int {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		value, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be an integer: %w", key, err))
			return fallback
		}
		return value
	}
	getInt32 := func(key string, fallback int32) int32 {
		value := getInt(key, int(fallback))
		if int64(value) < 0 || int64(value) > 1<<31-1 {
			errs = append(errs, fmt.Errorf("%s is outside the supported integer range", key))
			return fallback
		}
		return int32(value)
	}
	getBool := func(key string, fallback bool) bool {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		value, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be a boolean", key))
			return fallback
		}
		return value
	}
	getDuration := func(key string, fallback time.Duration) time.Duration {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		value, err := time.ParseDuration(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be a duration such as 15m or 24h: %w", key, err))
			return fallback
		}
		return value
	}
	getList := func(key string, fallback []string) []string {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		parts := strings.Split(raw, ",")
		values := make([]string, 0, len(parts))
		for _, part := range parts {
			if value := strings.TrimSpace(part); value != "" {
				values = append(values, value)
			}
		}
		return values
	}

	cfg := Config{
		App: AppConfig{
			Name:            getString("APP_NAME", "hoardini-api"),
			Env:             getString("APP_ENV", "development"),
			Port:            getString("APP_PORT", "8080"),
			FrontendURL:     strings.TrimRight(getString("APP_FRONTEND_URL", "http://localhost:5173"), "/"),
			ReadTimeout:     getDuration("APP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    getDuration("APP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     getDuration("APP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: getDuration("APP_SHUTDOWN_TIMEOUT", 10*time.Second),
			TrustedProxies:  getList("TRUSTED_PROXIES", nil),
		},
		Database: DatabaseConfig{
			URL:             getString("DATABASE_URL", ""),
			MaxConns:        getInt32("DB_MAX_CONNS", 20),
			MinConns:        getInt32("DB_MIN_CONNS", 2),
			MaxConnLifetime: getDuration("DB_MAX_CONN_LIFETIME", time.Hour),
			ConnectTimeout:  getDuration("DB_CONNECT_TIMEOUT", 5*time.Second),
		},
		Auth: AuthConfig{
			JWTSecret:            getString("JWT_SECRET", ""),
			JWTIssuer:            getString("JWT_ISSUER", "hoardini"),
			AccessTTL:            getDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTTL:           getDuration("JWT_REFRESH_TOKEN_TTL", 30*24*time.Hour),
			EmailVerificationTTL: getDuration("EMAIL_VERIFICATION_TTL", 24*time.Hour),
			PasswordResetTTL:     getDuration("PASSWORD_RESET_TTL", time.Hour),
			BcryptCost:           getInt("BCRYPT_COST", 12),
		},
		CORS: CORSConfig{
			AllowedOrigins: getList("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"}),
			MaxAge:         getInt("CORS_MAX_AGE", 600),
		},
		RateLimit: RateLimitConfig{
			Max:              getInt("RATE_LIMIT_MAX", 100),
			Window:           getDuration("RATE_LIMIT_WINDOW", time.Minute),
			LoginMax:         getInt("RATE_LIMIT_LOGIN_MAX", 5),
			RegisterMax:      getInt("RATE_LIMIT_REGISTER_MAX", 5),
			PasswordResetMax: getInt("RATE_LIMIT_PASSWORD_RESET_MAX", 3),
			VerificationMax:  getInt("RATE_LIMIT_VERIFICATION_MAX", 5),
		},
		Redis: RedisConfig{
			URL: getString("REDIS_URL", ""),
		},
		Mail: MailConfig{
			Driver:       lower(getString("MAIL_DRIVER", "log")),
			From:         getString("MAIL_FROM", "Hoardini <no-reply@localhost>"),
			SMTPHost:     getString("SMTP_HOST", ""),
			SMTPPort:     getInt("SMTP_PORT", 587),
			SMTPUsername: getString("SMTP_USERNAME", ""),
			SMTPPassword: getString("SMTP_PASSWORD", ""),
			SMTPTLS:      getBool("SMTP_TLS", true),
			Timeout:      getDuration("SMTP_TIMEOUT", 10*time.Second),
		},
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func lower(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// Validate checks constraints that cannot be enforced by parsing alone.
func (c Config) Validate() error {
	var errs []error

	switch c.App.Env {
	case "development", "test", "production":
	default:
		errs = append(errs, errors.New("APP_ENV must be development, test, or production"))
	}
	if c.App.Name == "" {
		errs = append(errs, errors.New("APP_NAME is required"))
	}
	port, err := strconv.Atoi(c.App.Port)
	if err != nil || port < 1 || port > 65535 {
		errs = append(errs, errors.New("APP_PORT must be a number between 1 and 65535"))
	}
	if err := validateHTTPURL("APP_FRONTEND_URL", c.App.FrontendURL); err != nil {
		errs = append(errs, err)
	}
	if c.App.ReadTimeout <= 0 || c.App.WriteTimeout <= 0 || c.App.IdleTimeout <= 0 || c.App.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("APP_READ_TIMEOUT, APP_WRITE_TIMEOUT, APP_IDLE_TIMEOUT, and APP_SHUTDOWN_TIMEOUT must be positive"))
	}
	for _, proxy := range c.App.TrustedProxies {
		if net.ParseIP(proxy) == nil {
			if _, _, parseErr := net.ParseCIDR(proxy); parseErr != nil {
				errs = append(errs, fmt.Errorf("TRUSTED_PROXIES contains %q, which is not an IP or CIDR", proxy))
			}
		}
	}

	databaseURL, err := url.Parse(c.Database.URL)
	if err != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") || databaseURL.Host == "" {
		errs = append(errs, errors.New("DATABASE_URL must be a valid postgres:// or postgresql:// URL"))
	}
	if c.Database.MaxConns < 1 {
		errs = append(errs, errors.New("DB_MAX_CONNS must be at least 1"))
	}
	if c.Database.MinConns < 0 || c.Database.MinConns > c.Database.MaxConns {
		errs = append(errs, errors.New("DB_MIN_CONNS must be between 0 and DB_MAX_CONNS"))
	}
	if c.Database.MaxConnLifetime <= 0 || c.Database.ConnectTimeout <= 0 {
		errs = append(errs, errors.New("DB_MAX_CONN_LIFETIME and DB_CONNECT_TIMEOUT must be positive"))
	}

	if len(c.Auth.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	if strings.TrimSpace(c.Auth.JWTIssuer) == "" {
		errs = append(errs, errors.New("JWT_ISSUER is required"))
	}
	if c.Auth.AccessTTL <= 0 || c.Auth.RefreshTTL <= 0 || c.Auth.EmailVerificationTTL <= 0 || c.Auth.PasswordResetTTL <= 0 {
		errs = append(errs, errors.New("token TTL values must be positive"))
	}
	if c.Auth.BcryptCost < 4 || c.Auth.BcryptCost > 31 {
		errs = append(errs, errors.New("BCRYPT_COST must be between 4 and 31"))
	}

	if len(c.CORS.AllowedOrigins) == 0 {
		errs = append(errs, errors.New("CORS_ALLOWED_ORIGINS must contain at least one origin"))
	}
	for _, origin := range c.CORS.AllowedOrigins {
		if origin == "*" {
			if c.App.Env == "production" {
				errs = append(errs, errors.New("CORS_ALLOWED_ORIGINS cannot contain * in production"))
			}
			continue
		}
		if err := validateOrigin(origin); err != nil {
			errs = append(errs, err)
		}
	}
	if c.CORS.MaxAge < 0 {
		errs = append(errs, errors.New("CORS_MAX_AGE cannot be negative"))
	}

	if c.RateLimit.Max < 1 || c.RateLimit.LoginMax < 1 || c.RateLimit.RegisterMax < 1 || c.RateLimit.PasswordResetMax < 1 || c.RateLimit.VerificationMax < 1 {
		errs = append(errs, errors.New("rate limit values must be at least 1"))
	}
	if c.RateLimit.Window <= 0 {
		errs = append(errs, errors.New("RATE_LIMIT_WINDOW must be positive"))
	}

	if c.Redis.URL != "" {
		redisURL, parseErr := url.Parse(c.Redis.URL)
		if parseErr != nil || (redisURL.Scheme != "redis" && redisURL.Scheme != "rediss") || redisURL.Host == "" {
			errs = append(errs, errors.New("REDIS_URL must be a valid redis:// or rediss:// URL"))
		}
	}

	switch c.Mail.Driver {
	case "log":
		if c.App.Env == "production" {
			errs = append(errs, errors.New("MAIL_DRIVER=log is not allowed in production; configure SMTP"))
		}
	case "smtp":
		if c.Mail.SMTPHost == "" {
			errs = append(errs, errors.New("SMTP_HOST is required when MAIL_DRIVER=smtp"))
		}
		if c.Mail.SMTPPort < 1 || c.Mail.SMTPPort > 65535 {
			errs = append(errs, errors.New("SMTP_PORT must be a number between 1 and 65535"))
		}
		if _, addressErr := mail.ParseAddress(c.Mail.From); addressErr != nil {
			errs = append(errs, errors.New("MAIL_FROM must be a valid email address"))
		}
		if c.Mail.Timeout <= 0 {
			errs = append(errs, errors.New("SMTP_TIMEOUT must be positive"))
		}
	default:
		errs = append(errs, errors.New("MAIL_DRIVER must be log or smtp"))
	}

	return errors.Join(errs...)
}

func validateHTTPURL(name, value string) error {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%s must be a valid http:// or https:// URL", name)
	}
	return nil
}

func validateOrigin(origin string) error {
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Path != "" && parsed.Path != "/" {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS contains invalid origin %q", origin)
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS contains invalid origin %q", origin)
	}
	return nil
}
