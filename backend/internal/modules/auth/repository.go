package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	generated "github.com/d3uceY/Hoardini/backend/internal/database/generated"
)

type Repository interface {
	CreateAccount(ctx context.Context, params CreateAccountParams) (Account, error)
	CreateAccountWithOrganization(ctx context.Context, organizationName, siteName string, params CreateAccountParams) (Account, error)
	GetAccountByID(ctx context.Context, id uuid.UUID) (Account, error)
	GetAccountByEmail(ctx context.Context, email string) (Account, error)
	MarkEmailVerified(ctx context.Context, id uuid.UUID) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error

	CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	ConsumeRefreshToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error)
	RevokeRefreshToken(ctx context.Context, tokenHash []byte) error
	RevokeAllRefreshTokens(ctx context.Context, userID uuid.UUID) error

	ReplaceEmailVerificationToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	ConsumeEmailVerificationToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error)

	ReplacePasswordResetToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
	q    *generated.Queries
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: db, q: generated.New(db)}
}

func (r *PostgresRepository) CreateAccount(ctx context.Context, params CreateAccountParams) (Account, error) {
	row, err := r.q.CreateUser(ctx, generated.CreateUserParams{
		Name:         params.Name,
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
		Role:         params.Role,
		SiteID:       params.SiteID,
	})
	if err != nil {
		return Account{}, translateUserWriteError(err)
	}
	return AccountFromRow(row), nil
}

// CreateAccountWithOrganization provisions a tenant for a self-serve signup: the
// organization, its first site, and the first user are written in one transaction,
// so a rejected registration leaves no orphaned org or site behind.
func (r *PostgresRepository) CreateAccountWithOrganization(ctx context.Context, organizationName, siteName string, params CreateAccountParams) (Account, error) {
	var account Account
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		org, err := q.CreateOrganization(ctx, organizationName)
		if err != nil {
			return fmt.Errorf("create organization: %w", err)
		}
		site, err := q.CreateSite(ctx, generated.CreateSiteParams{
			OrganizationID: org.ID,
			Name:           siteName,
		})
		if err != nil {
			return fmt.Errorf("create site: %w", err)
		}
		row, err := q.CreateUser(ctx, generated.CreateUserParams{
			Name:         params.Name,
			Email:        params.Email,
			PasswordHash: params.PasswordHash,
			Role:         params.Role,
			SiteID:       site.ID,
		})
		if err != nil {
			return translateUserWriteError(err)
		}
		account = AccountFromRow(row)
		return nil
	})
	if err != nil {
		return Account{}, err
	}
	return account, nil
}

func translateUserWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicateEmail
	}
	return fmt.Errorf("create account: %w", err)
}

func (r *PostgresRepository) GetAccountByID(ctx context.Context, id uuid.UUID) (Account, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account by id: %w", err)
	}
	return AccountFromRow(row), nil
}

func (r *PostgresRepository) GetAccountByEmail(ctx context.Context, email string) (Account, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account by email: %w", err)
	}
	return AccountFromRow(row), nil
}

func (r *PostgresRepository) MarkEmailVerified(ctx context.Context, id uuid.UUID) error {
	if err := r.q.MarkEmailVerified(ctx, id); err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	if err := r.q.UpdateUserPassword(ctx, generated.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
	}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

func (r *PostgresRepository) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	_, err := r.q.CreateRefreshToken(ctx, generated.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ConsumeRefreshToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error) {
	userID, err := r.q.ConsumeRefreshToken(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTokenInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("consume refresh token: %w", err)
	}
	return userID, nil
}

func (r *PostgresRepository) RevokeRefreshToken(ctx context.Context, tokenHash []byte) error {
	if err := r.q.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (r *PostgresRepository) RevokeAllRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	if err := r.q.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
		return fmt.Errorf("revoke refresh tokens: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ReplaceEmailVerificationToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	if err := r.q.DeleteEmailVerificationTokensForUser(ctx, userID); err != nil {
		return fmt.Errorf("delete verification tokens: %w", err)
	}
	_, err := r.q.CreateEmailVerificationToken(ctx, generated.CreateEmailVerificationTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("create verification token: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ConsumeEmailVerificationToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error) {
	userID, err := r.q.ConsumeEmailVerificationToken(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTokenInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("consume verification token: %w", err)
	}
	return userID, nil
}

func (r *PostgresRepository) ReplacePasswordResetToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	if err := r.q.DeletePasswordResetTokensForUser(ctx, userID); err != nil {
		return fmt.Errorf("delete password reset tokens: %w", err)
	}
	_, err := r.q.CreatePasswordResetToken(ctx, generated.CreatePasswordResetTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("create password reset token: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ConsumePasswordResetToken(ctx context.Context, tokenHash []byte) (uuid.UUID, error) {
	userID, err := r.q.ConsumePasswordResetToken(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTokenInvalid
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("consume password reset token: %w", err)
	}
	return userID, nil
}

// AccountFromRow maps a users row to the auth account view.
func AccountFromRow(row generated.User) Account {
	var verifiedAt *time.Time
	if row.EmailVerifiedAt.Valid {
		value := row.EmailVerifiedAt.Time
		verifiedAt = &value
	}
	return Account{
		ID:              row.ID,
		Name:            row.Name,
		Email:           row.Email,
		PasswordHash:    row.PasswordHash,
		Role:            row.Role,
		SiteID:          row.SiteID,
		EmailVerifiedAt: verifiedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
