package db

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Tenant represents a logical tenant in the system. Tenants allow multi-tenant
// separation of devices, rollouts, artifacts and policies. Each tenant has
// a unique ID and a name. Settings is a JSON map reserved for future use.
type Tenant struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Settings  map[string]any `json:"settings"`
	CreatedAt time.Time      `json:"created_at"`
}

// ApiToken represents an API token used for authenticating requests. Each
// token belongs to a tenant and may have an associated human-friendly name
// and a list of scopes (free-form strings). The ID field stores the token
// value itself. CreatedAt records when the token was created.
type ApiToken struct {
	ID        string    `json:"id"`
	Tenant    string    `json:"tenant"`
	Name      string    `json:"name"`
	Scopes    []string  `json:"scopes"`
	CreatedAt time.Time `json:"created_at"`
}

// MigrateTenants creates the tenants and api_tokens tables if they do not
// already exist. Tenants table stores basic tenant info. Api_tokens table
// stores token strings (ID) and associates them with tenants. Scopes are
// stored as text array for convenience. Both tables are indexed by tenant.
func (s *Store) MigrateTenants(ctx context.Context) error {
	if s == nil || !s.Enabled {
		return errors.New("store disabled")
	}
	sql := `
    CREATE TABLE IF NOT EXISTS tenants (
        id TEXT PRIMARY KEY,
        name TEXT NOT NULL,
        settings JSONB NOT NULL DEFAULT '{}',
        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );
    CREATE INDEX IF NOT EXISTS idx_tenants_name ON tenants(name);
    
    CREATE TABLE IF NOT EXISTS api_tokens (
        id TEXT PRIMARY KEY,
        tenant TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
        name TEXT NOT NULL,
        scopes TEXT[] NOT NULL DEFAULT '{}',
        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );
    CREATE INDEX IF NOT EXISTS idx_api_tokens_tenant ON api_tokens(tenant);
    `
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := s.pool.Exec(ctx, sql)
	return err
}

// CreateTenant inserts a new tenant into the database. The caller must set
// ID and Name. Settings may be nil; a default empty JSON object will be used.
// CreatedAt is optional; if zero it will be set to now(). Returns error on
// failure or if the store is disabled.
func (s *Store) CreateTenant(ctx context.Context, t Tenant) error {
	if s == nil || !s.Enabled {
		return errors.New("store disabled")
	}
	if t.ID == "" || t.Name == "" {
		return errors.New("missing tenant id or name")
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	// ensure settings is non-nil
	if t.Settings == nil {
		t.Settings = map[string]any{}
	}
	// marshal settings to JSONB
	settingsJSON, _ := json.Marshal(t.Settings)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := s.pool.Exec(ctx, `
        INSERT INTO tenants (id, name, settings, created_at)
        VALUES ($1, $2, $3, $4);
    `, t.ID, t.Name, settingsJSON, t.CreatedAt)
	return err
}

// ListTenants returns all tenants in the system. If the store is disabled
// an empty slice and nil error are returned. Tenants are ordered by
// creation time descending then by id.
func (s *Store) ListTenants(ctx context.Context) ([]Tenant, error) {
	if s == nil || !s.Enabled {
		return []Tenant{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `
        SELECT id, name, settings, created_at
        FROM tenants
        ORDER BY created_at DESC, id ASC;
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tenant
	for rows.Next() {
		var t Tenant
		var settingsBytes []byte
		if err := rows.Scan(&t.ID, &t.Name, &settingsBytes, &t.CreatedAt); err != nil {
			return nil, err
		}
		if len(settingsBytes) > 0 {
			// decode JSON into map; ignore error
			_ = json.Unmarshal(settingsBytes, &t.Settings)
		} else {
			t.Settings = map[string]any{}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateApiToken inserts a new API token into the database. The caller must
// set ID (the token value itself), Tenant and Name. Scopes may be nil or
// empty. CreatedAt is optional; if zero it is set to now(). Returns error
// on failure or if the store is disabled.
func (s *Store) CreateApiToken(ctx context.Context, tok ApiToken) error {
	if s == nil || !s.Enabled {
		return errors.New("store disabled")
	}
	if tok.ID == "" || tok.Tenant == "" || tok.Name == "" {
		return errors.New("missing token id, tenant or name")
	}
	if tok.CreatedAt.IsZero() {
		tok.CreatedAt = time.Now().UTC()
	}
	if tok.Scopes == nil {
		tok.Scopes = []string{}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := s.pool.Exec(ctx, `
        INSERT INTO api_tokens (id, tenant, name, scopes, created_at)
        VALUES ($1,$2,$3,$4,$5);
    `, tok.ID, tok.Tenant, tok.Name, tok.Scopes, tok.CreatedAt)
	return err
}

// ListApiTokens returns all tokens, optionally filtered by tenant. If the store
// is disabled an empty slice and nil error are returned. Tokens are ordered
// newest first then by id.
func (s *Store) ListApiTokens(ctx context.Context, tenant string) ([]ApiToken, error) {
	if s == nil || !s.Enabled {
		return []ApiToken{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `
        SELECT id, tenant, name, scopes, created_at
        FROM api_tokens
        WHERE ($1 = '' OR tenant = $1)
        ORDER BY created_at DESC, id ASC;
    `, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ApiToken
	for rows.Next() {
		var t ApiToken
		if err := rows.Scan(&t.ID, &t.Tenant, &t.Name, &t.Scopes, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// FindToken looks up an API token by its ID. If found, the token is returned
// and a nil error. If not found, an error is returned. If the store is
// disabled, an error is returned.
func (s *Store) FindToken(ctx context.Context, id string) (ApiToken, error) {
	var t ApiToken
	if s == nil || !s.Enabled {
		return t, errors.New("store disabled")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Prefer hashed lookup; fall back to plain for legacy rows.
	hashed := hashToken(id)
	err := s.pool.QueryRow(ctx, `
        SELECT id, tenant, name, scopes, created_at
        FROM api_tokens
        WHERE id = $1
    `, hashed).Scan(&t.ID, &t.Tenant, &t.Name, &t.Scopes, &t.CreatedAt)
	if err == nil {
		return t, nil
	}
	if errors.Is(err, pgx.ErrNoRows) && hashed != id {
		err = s.pool.QueryRow(ctx, `
            SELECT id, tenant, name, scopes, created_at
            FROM api_tokens
            WHERE id = $1
        `, id).Scan(&t.ID, &t.Tenant, &t.Name, &t.Scopes, &t.CreatedAt)
	}
	return t, err
}

// HasTenant returns true if a tenant with the given id exists.
func (s *Store) HasTenant(ctx context.Context, id string) (bool, error) {
	if s == nil || !s.Enabled {
		return false, errors.New("store disabled")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var dummy string
	err := s.pool.QueryRow(ctx, `SELECT id FROM tenants WHERE id = $1`, id).Scan(&dummy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// CreateApiTokenHashed stores the SHA-256 hash of the raw token.
func (s *Store) CreateApiTokenHashed(ctx context.Context, raw string, tok ApiToken) error {
	tok.ID = hashToken(raw)
	return s.CreateApiToken(ctx, tok)
}

func hashToken(raw string) string {
	if raw == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
