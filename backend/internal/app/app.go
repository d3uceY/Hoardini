// Package app is the composition root: it constructs dependencies, wires routes,
// and owns process-scoped resources.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	redisstorage "github.com/gofiber/storage/redis/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d3uceY/Hoardini/backend/internal/config"
	"github.com/d3uceY/Hoardini/backend/internal/database"
	"github.com/d3uceY/Hoardini/backend/internal/middleware"
	"github.com/d3uceY/Hoardini/backend/internal/modules/auth"
	"github.com/d3uceY/Hoardini/backend/internal/modules/users"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authz"
	"github.com/d3uceY/Hoardini/backend/internal/platform/mailer"
	"github.com/d3uceY/Hoardini/backend/internal/platform/password"
)

type Application struct {
	HTTP  *fiber.App
	DB    *pgxpool.Pool
	Redis *redisstorage.Storage
}

func New(cfg config.Config, logger *slog.Logger) (_ *Application, err error) {
	startupCtx, cancel := context.WithTimeout(context.Background(), cfg.Database.ConnectTimeout)
	defer cancel()

	db, err := database.Connect(startupCtx, cfg.Database)
	if err != nil {
		return nil, err
	}

	var redisStore *redisstorage.Storage
	var storage fiber.Storage
	if cfg.Redis.URL != "" {
		redisStore = redisstorage.New(redisstorage.Config{
			URL:                 cfg.Redis.URL,
			SkipConnectionCheck: true,
		})
		redisCtx, redisCancel := context.WithTimeout(context.Background(), cfg.Database.ConnectTimeout)
		pingErr := redisStore.Conn().Ping(redisCtx).Err()
		redisCancel()
		if pingErr != nil {
			_ = redisStore.Close()
			db.Close()
			return nil, fmt.Errorf("ping redis: %w", pingErr)
		}
		storage = redisStore
	}

	cleanup := func() {
		if redisStore != nil {
			_ = redisStore.Close()
		}
		db.Close()
	}

	// The authorization catalogue lives in code; bring the database in line with
	// it on every boot so role and permission edits need a restart, not a migration.
	syncCtx, syncCancel := context.WithTimeout(context.Background(), cfg.Database.ConnectTimeout)
	syncErr := authz.Sync(syncCtx, db)
	syncCancel()
	if syncErr != nil {
		cleanup()
		return nil, fmt.Errorf("sync authorization catalogue: %w", syncErr)
	}

	tokens, err := authn.NewManager(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.AccessTTL)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("configure token manager: %w", err)
	}
	hasher := password.NewHasher(cfg.Auth.BcryptCost)

	mail, err := buildMailer(cfg, logger)
	if err != nil {
		cleanup()
		return nil, err
	}

	authService, err := auth.NewService(
		auth.NewRepository(db),
		tokens,
		hasher,
		mail,
		logger,
		auth.Options{
			AccessTTL:            cfg.Auth.AccessTTL,
			RefreshTTL:           cfg.Auth.RefreshTTL,
			EmailVerificationTTL: cfg.Auth.EmailVerificationTTL,
			PasswordResetTTL:     cfg.Auth.PasswordResetTTL,
		},
	)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("configure auth service: %w", err)
	}
	usersService := users.NewService(users.NewRepository(db))

	appConfig := fiber.Config{
		AppName:      cfg.App.Name,
		BodyLimit:    1 * 1024 * 1024,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
		IdleTimeout:  cfg.App.IdleTimeout,
		ErrorHandler: apperror.Handler(logger),
	}
	if len(cfg.App.TrustedProxies) > 0 {
		appConfig.TrustProxy = true
		appConfig.TrustProxyConfig = fiber.TrustProxyConfig{Proxies: cfg.App.TrustedProxies}
		appConfig.ProxyHeader = "X-Forwarded-For"
		appConfig.EnableIPValidation = true
	}

	httpApp := fiber.New(appConfig)
	middleware.Register(httpApp, cfg, logger, storage)

	authMiddleware := middleware.AuthRequired(tokens)
	permissionResolver := authz.NewResolver(db)
	registerRoutes(httpApp, routeDependencies{
		authHandler:  auth.NewHandler(authService),
		usersHandler: users.NewHandler(usersService),
		authRequired: authMiddleware,
		userRead:     middleware.RequirePermission(permissionResolver, authz.PermUserRead),
		userDelete:   middleware.RequirePermission(permissionResolver, authz.PermUserDelete),
		rateLimit:    cfg.RateLimit,
		storage:      storage,
		dbPing:       db.Ping,
	})

	return &Application{HTTP: httpApp, DB: db, Redis: redisStore}, nil
}

func (a *Application) Close() error {
	var errs []error
	if a.Redis != nil {
		if err := a.Redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close redis: %w", err))
		}
	}
	if a.DB != nil {
		a.DB.Close()
	}
	return errors.Join(errs...)
}

func buildMailer(cfg config.Config, logger *slog.Logger) (mailer.Mailer, error) {
	switch cfg.Mail.Driver {
	case "log":
		return mailer.NewLogMailer(logger, cfg.App.FrontendURL), nil
	case "smtp":
		return mailer.NewSMTPMailer(cfg.Mail, cfg.App.Name, cfg.App.FrontendURL)
	default:
		return nil, fmt.Errorf("unsupported MAIL_DRIVER %q", cfg.Mail.Driver)
	}
}
