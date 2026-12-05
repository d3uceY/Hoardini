package authz

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d3uceY/Hoardini/backend/internal/database/generated"
)

// PermissionSet is the set of permission keys a user holds.
type PermissionSet map[string]struct{}

// Has reports whether key is in the set.
func (s PermissionSet) Has(key string) bool {
	_, ok := s[key]
	return ok
}

// Resolver answers what a user actually holds: the default grants of their role
// (from this package) unioned with any extra grants stored per user. Extras are
// read from the database and cached per user for a short window, so an extra
// grant takes effect on the next request without a query on every request.
type Resolver struct {
	q     *generated.Queries
	mu    sync.RWMutex
	cache map[uuid.UUID]cachedPermissionSet
	ttl   time.Duration
	now   func() time.Time
}

type cachedPermissionSet struct {
	keys    PermissionSet
	expires time.Time
}

// NewResolver builds a resolver backed by the given database pool.
func NewResolver(db *pgxpool.Pool) *Resolver {
	return &Resolver{
		q:     generated.New(db),
		cache: make(map[uuid.UUID]cachedPermissionSet),
		ttl:   30 * time.Second,
		now:   time.Now,
	}
}

// Effective returns role grants plus the user's extra grants.
func (r *Resolver) Effective(ctx context.Context, userID uuid.UUID, role string) (PermissionSet, error) {
	if keys, ok := r.cached(userID); ok {
		return keys, nil
	}
	extras, err := r.q.ListPermissionKeysForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load user permissions: %w", err)
	}
	keys := make(PermissionSet, 48)
	for _, key := range PermissionsForRole(role) {
		keys[key] = struct{}{}
	}
	for _, key := range extras {
		keys[key] = struct{}{}
	}
	r.store(userID, keys)
	return keys, nil
}

// Invalidate forgets a user's cached set. Call it after granting or revoking a
// permission, and after a user's role changes, so the next request re-reads.
func (r *Resolver) Invalidate(userID uuid.UUID) {
	r.mu.Lock()
	delete(r.cache, userID)
	r.mu.Unlock()
}

func (r *Resolver) cached(userID uuid.UUID) (PermissionSet, bool) {
	r.mu.RLock()
	entry, ok := r.cache[userID]
	r.mu.RUnlock()
	if !ok || !r.now().Before(entry.expires) {
		return nil, false
	}
	return entry.keys, true
}

func (r *Resolver) store(userID uuid.UUID, keys PermissionSet) {
	r.mu.Lock()
	r.cache[userID] = cachedPermissionSet{keys: keys, expires: r.now().Add(r.ttl)}
	r.mu.Unlock()
}
