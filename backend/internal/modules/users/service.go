package users

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/modules/auth"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, page, limit int) ([]auth.AccountResponse, PaginationMeta, error) {
	if page < 1 {
		return nil, PaginationMeta{}, apperror.Validation(map[string]string{"page": "page must be at least 1"})
	}
	if limit < 1 || limit > 100 {
		return nil, PaginationMeta{}, apperror.Validation(map[string]string{"limit": "limit must be between 1 and 100"})
	}
	offset := int64(page-1) * int64(limit)
	if offset > int64(^uint32(0)>>1) {
		return nil, PaginationMeta{}, apperror.Validation(map[string]string{"page": "page is too large"})
	}

	users, err := s.repo.List(ctx, int32(limit), int32(offset))
	if err != nil {
		return nil, PaginationMeta{}, apperror.Internal(err)
	}
	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, PaginationMeta{}, apperror.Internal(err)
	}

	responses := make([]auth.AccountResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, auth.NewAccountResponse(user))
	}
	return responses, PaginationMeta{Page: page, Limit: limit, Total: total}, nil
}

func (s *Service) Get(ctx context.Context, id, requesterID uuid.UUID, requesterRole string) (auth.AccountResponse, error) {
	if id != requesterID && requesterRole != authn.RoleAdmin && requesterRole != authn.RoleOwner {
		return auth.AccountResponse{}, apperror.Forbidden("You may only access your own profile")
	}
	user, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return auth.AccountResponse{}, apperror.NotFound("User not found")
	}
	if err != nil {
		return auth.AccountResponse{}, apperror.Internal(err)
	}
	return auth.NewAccountResponse(user), nil
}

func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, req UpdateUserRequest) (auth.AccountResponse, error) {
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 100 {
		return auth.AccountResponse{}, apperror.Validation(map[string]string{
			"name": "name must be between 2 and 100 characters",
		})
	}
	user, err := s.repo.UpdateName(ctx, id, name)
	if errors.Is(err, ErrNotFound) {
		return auth.AccountResponse{}, apperror.NotFound("User not found")
	}
	if err != nil {
		return auth.AccountResponse{}, apperror.Internal(err)
	}
	return auth.NewAccountResponse(user), nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperror.NotFound("User not found")
		}
		return apperror.Internal(err)
	}
	return nil
}
