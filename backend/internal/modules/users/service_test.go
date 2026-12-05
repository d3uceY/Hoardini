package users

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/d3uceY/Hoardini/backend/internal/modules/auth"
	"github.com/d3uceY/Hoardini/backend/internal/platform/apperror"
	"github.com/d3uceY/Hoardini/backend/internal/platform/authn"
)

type fakeRepository struct {
	users map[uuid.UUID]auth.Account
	order []uuid.UUID
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{users: make(map[uuid.UUID]auth.Account)}
}

func (r *fakeRepository) add(name, email, role string) auth.Account {
	user := auth.Account{
		ID:        uuid.New(),
		Name:      name,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	r.users[user.ID] = user
	r.order = append([]uuid.UUID{user.ID}, r.order...)
	return user
}

func (r *fakeRepository) List(_ context.Context, limit, offset int32) ([]auth.Account, error) {
	start := int(offset)
	if start >= len(r.order) {
		return []auth.Account{}, nil
	}
	end := start + int(limit)
	if end > len(r.order) {
		end = len(r.order)
	}
	result := make([]auth.Account, 0, end-start)
	for _, id := range r.order[start:end] {
		result = append(result, r.users[id])
	}
	return result, nil
}

func (r *fakeRepository) Count(_ context.Context) (int64, error) {
	return int64(len(r.users)), nil
}

func (r *fakeRepository) GetByID(_ context.Context, id uuid.UUID) (auth.Account, error) {
	user, ok := r.users[id]
	if !ok {
		return auth.Account{}, ErrNotFound
	}
	return user, nil
}

func (r *fakeRepository) UpdateName(_ context.Context, id uuid.UUID, name string) (auth.Account, error) {
	user, ok := r.users[id]
	if !ok {
		return auth.Account{}, ErrNotFound
	}
	user.Name = name
	user.UpdatedAt = time.Now().UTC()
	r.users[id] = user
	return user, nil
}

func (r *fakeRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.users[id]; !ok {
		return ErrNotFound
	}
	delete(r.users, id)
	return nil
}

func requireAppError(t *testing.T, err error, status int, code string) {
	t.Helper()
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %T %v", err, err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("error = %d %s, want %d %s", appErr.Status, appErr.Code, status, code)
	}
}

func TestGetEnforcesOwnershipUnlessAdmin(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	owner := repo.add("Owner", "owner@example.com", authn.RoleStaff)
	other := repo.add("Other", "other@example.com", authn.RoleStaff)

	if _, err := service.Get(context.Background(), owner.ID, owner.ID, authn.RoleStaff); err != nil {
		t.Fatalf("owner Get() error = %v", err)
	}
	if _, err := service.Get(context.Background(), other.ID, owner.ID, authn.RoleStaff); err == nil {
		t.Fatal("expected forbidden error")
	} else {
		requireAppError(t, err, 403, "FORBIDDEN")
	}
	if _, err := service.Get(context.Background(), other.ID, owner.ID, authn.RoleAdmin); err != nil {
		t.Fatalf("admin Get() error = %v", err)
	}
	if _, err := service.Get(context.Background(), other.ID, owner.ID, authn.RoleOwner); err != nil {
		t.Fatalf("owner role Get() error = %v", err)
	}
}

func TestUpdateProfileTrimsName(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	user := repo.add("Old", "old@example.com", authn.RoleStaff)

	updated, err := service.UpdateProfile(context.Background(), user.ID, UpdateUserRequest{Name: "  New Name  "})
	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}
	if updated.Name != "New Name" {
		t.Fatalf("name = %q", updated.Name)
	}

	if _, err := service.UpdateProfile(context.Background(), user.ID, UpdateUserRequest{Name: " "}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestListPaginatesAndValidates(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	for _, name := range []string{"One", "Two", "Three"} {
		repo.add(name, name+"@example.com", authn.RoleStaff)
	}

	page, meta, err := service.List(context.Background(), 2, 2)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(page) != 1 || meta.Total != 3 || meta.Page != 2 || meta.Limit != 2 {
		t.Fatalf("page = %d meta = %+v", len(page), meta)
	}
	if _, _, err := service.List(context.Background(), 0, 20); err == nil {
		t.Fatal("expected invalid page error")
	}
	if _, _, err := service.List(context.Background(), 1, 101); err == nil {
		t.Fatal("expected invalid limit error")
	}
}

func TestDeleteReportsRepositoryErrors(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo)
	user := repo.add("Delete Me", "delete@example.com", authn.RoleStaff)

	if err := service.Delete(context.Background(), user.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.GetByID(context.Background(), user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted user lookup error = %v", err)
	}
	requireAppError(t, service.Delete(context.Background(), user.ID), 404, "NOT_FOUND")
}
