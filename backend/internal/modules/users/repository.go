package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	generated "github.com/d3uceY/Hoardini/backend/internal/database/generated"
)

type Repository interface {
	List(ctx context.Context, limit, offset int32) ([]User, error)
	Count(ctx context.Context) (int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	UpdateName(ctx context.Context, id uuid.UUID, name string) (User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	q *generated.Queries
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{q: generated.New(db)}
}

func (r *PostgresRepository) List(ctx context.Context, limit, offset int32) ([]User, error) {
	rows, err := r.q.ListUsers(ctx, generated.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, userFromRow(row))
	}
	return users, nil
}

func (r *PostgresRepository) Count(ctx context.Context) (int64, error) {
	count, err := r.q.CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return userFromRow(row), nil
}

func (r *PostgresRepository) UpdateName(ctx context.Context, id uuid.UUID, name string) (User, error) {
	row, err := r.q.UpdateUser(ctx, generated.UpdateUserParams{ID: id, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}
	return userFromRow(row), nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	deleted, err := r.q.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

func userFromRow(row generated.User) User {
	var verifiedAt *time.Time
	if row.EmailVerifiedAt.Valid {
		value := row.EmailVerifiedAt.Time
		verifiedAt = &value
	}
	return User{
		ID:              row.ID,
		Name:            row.Name,
		Email:           row.Email,
		Role:            row.Role,
		EmailVerifiedAt: verifiedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
