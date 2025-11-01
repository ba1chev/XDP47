package db

import (
    "context"
    "encoding/json"
    "errors"
    "time"
)

// Artifact represents a deployable artifact within the system. It is an aggregate root
// that encapsulates metadata describing a software bundle or other binary to be
// deployed to devices. Each artifact is scoped to a tenant and includes a URI for
// retrieval, a type and version string, a mandatory SHA256 checksum, an optional
// signature, arbitrary metadata and a creation timestamp.
type Artifact struct {
    ID        string                 `json:"id"`
    Tenant    string                 `json:"tenant"`
    URI       string                 `json:"uri"`
    Type      string                 `json:"type"`
    Version   string                 `json:"version"`
    SHA256    string                 `json:"sha256"`
    Signature string                 `json:"signature"`
    Metadata  map[string]interface{} `json:"metadata"`
    CreatedAt time.Time              `json:"created_at"`
}

// MigrateArtifacts creates the artifacts table if it doesn't already exist. It
// defines a primary key on the id and an index on tenant for efficient
// lookups. The metadata column is stored as JSONB to support arbitrary
// structured data. If the store is disabled, an error is returned.
func (s *Store) MigrateArtifacts(ctx context.Context) error {
    if s == nil || !s.Enabled {
        return errors.New("store disabled")
    }
    sql := `
    CREATE TABLE IF NOT EXISTS artifacts (
        id TEXT PRIMARY KEY,
        tenant TEXT NOT NULL,
        uri TEXT NOT NULL,
        type TEXT,
        version TEXT,
        sha256 TEXT NOT NULL,
        signature TEXT,
        metadata JSONB NOT NULL DEFAULT '{}',
        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );
    CREATE INDEX IF NOT EXISTS idx_artifacts_tenant ON artifacts(tenant);
    `
    // enforce a bounded context for schema migrations to avoid long locks
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()
    _, err := s.pool.Exec(ctx, sql)
    return err
}

// CreateArtifact inserts a new artifact into the database. The caller must
// provide a non-empty ID, tenant, URI and SHA256. Optional fields are type,
// version, signature and metadata. The created_at timestamp may be provided
// externally or left zero to default to now(). If the store is disabled, an
// error is returned. Errors from the database are passed through.
func (s *Store) CreateArtifact(ctx context.Context, a Artifact) error {
    if s == nil || !s.Enabled {
        return errors.New("store disabled")
    }
    // marshal metadata; nil map becomes null which the table default will turn
    // into an empty object
    metaBytes, _ := json.Marshal(a.Metadata)
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    _, err := s.pool.Exec(ctx, `
        INSERT INTO artifacts (id, tenant, uri, type, version, sha256, signature, metadata, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,COALESCE($9, now()));
    `,
        a.ID, a.Tenant, a.URI, a.Type, a.Version, a.SHA256, a.Signature, metaBytes, a.CreatedAt)
    return err
}

// ListArtifacts returns all artifacts for the given tenant. If tenant is an
// empty string, artifacts for all tenants are returned. Results are ordered
// descending by creation time then ascending by id to provide deterministic
// ordering. If the store is disabled, an error is returned.
func (s *Store) ListArtifacts(ctx context.Context, tenant string) ([]Artifact, error) {
    if s == nil || !s.Enabled {
        return nil, errors.New("store disabled")
    }
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    rows, err := s.pool.Query(ctx, `
        SELECT id, tenant, uri, type, version, sha256, signature, metadata, created_at
        FROM artifacts
        WHERE ($1 = '' OR tenant = $1)
        ORDER BY created_at DESC, id ASC;
    `, tenant)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []Artifact
    for rows.Next() {
        var a Artifact
        var metaBytes []byte
        if err := rows.Scan(&a.ID, &a.Tenant, &a.URI, &a.Type, &a.Version, &a.SHA256, &a.Signature, &metaBytes, &a.CreatedAt); err != nil {
            return nil, err
        }
        if metaBytes != nil {
            _ = json.Unmarshal(metaBytes, &a.Metadata)
        }
        out = append(out, a)
    }
    return out, rows.Err()
}

// GetArtifact fetches a single artifact by id. If no such artifact exists,
// an error will be returned. The metadata column is unmarshalled into the
// Metadata field. If the store is disabled, an error is returned.
func (s *Store) GetArtifact(ctx context.Context, id string) (Artifact, error) {
    var a Artifact
    if s == nil || !s.Enabled {
        return a, errors.New("store disabled")
    }
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    var metaBytes []byte
    err := s.pool.QueryRow(ctx, `
        SELECT id, tenant, uri, type, version, sha256, signature, metadata, created_at
        FROM artifacts
        WHERE id = $1
    `, id).Scan(&a.ID, &a.Tenant, &a.URI, &a.Type, &a.Version, &a.SHA256, &a.Signature, &metaBytes, &a.CreatedAt)
    if err != nil {
        return a, err
    }
    if metaBytes != nil {
        _ = json.Unmarshal(metaBytes, &a.Metadata)
    }
    return a, nil
}