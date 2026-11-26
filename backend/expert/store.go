package expert

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ExpertVersion is a publishable snapshot, immutable once referenced by an
// Expert contract. The expert remains the stable identity while this
// record pins the exact prompt and policy used by an execution.
type ExpertVersion struct {
	ID          string         `json:"id"`
	ExpertID    string         `json:"expert_id"`
	Version     int            `json:"version"`
	Config      map[string]any `json:"config"`
	Status      string         `json:"status"`
	CreatedBy   *string        `json:"created_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	Revision    int64          `json:"revision"`
}

type ExpertVersionStore interface {
	CreateExpertVersion(context.Context, string, map[string]any, string) (ExpertVersion, error)
	ListExpertVersions(context.Context, string) ([]ExpertVersion, error)
	GetPublishedExpertVersion(context.Context, string) (ExpertVersion, error)
	PublishExpertVersion(context.Context, string, string) (ExpertVersion, error)
	DisableExpertVersion(context.Context, string, string) (ExpertVersion, error)
}

type expertVersionStore struct{ pool *pgxpool.Pool }

type expertCatalog struct{ pool *pgxpool.Pool }

func NewExpertCatalog(pool *pgxpool.Pool) ExpertCatalog { return &expertCatalog{pool: pool} }

func (s *expertCatalog) GetExpert(ctx context.Context, id string) (Expert, error) {
	var item Expert
	var encoded, tags []byte
	err := s.pool.QueryRow(ctx, `SELECT id::text, scope_id::text, source, identifier, name, description, tags, config, status FROM experts WHERE id = $1::uuid AND deleted_at IS NULL`, id).
		Scan(&item.ID, &item.ScopeID, &item.Source, &item.Identifier, &item.Name, &item.Description, &tags, &encoded, &item.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Expert{}, ErrNotFound
	}
	if err != nil {
		return Expert{}, fmt.Errorf("get expert: %w", err)
	}
	if err := json.Unmarshal(encoded, &item.Config); err != nil {
		return Expert{}, fmt.Errorf("decode expert config: %w", err)
	}
	if err := json.Unmarshal(tags, &item.Tags); err != nil {
		return Expert{}, fmt.Errorf("decode expert tags: %w", err)
	}
	return item, nil
}

func (s *expertCatalog) ListExperts(ctx context.Context, scopeID string) ([]Expert, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id::text, p.scope_id::text, p.source, p.identifier, p.name, p.description, p.tags,
			COALESCE(published.config, p.config), p.status
		FROM experts p
		LEFT JOIN LATERAL (
			SELECT config FROM expert_versions
			WHERE expert_id = p.id AND status = 'published' AND deleted_at IS NULL
			ORDER BY version DESC LIMIT 1
		) published ON true
		WHERE p.deleted_at IS NULL AND resource_scope_contains(p.scope_id,$1::uuid)
		ORDER BY p.name`, scopeID)
	if err != nil {
		return nil, fmt.Errorf("list experts: %w", err)
	}
	defer rows.Close()
	items := make([]Expert, 0)
	for rows.Next() {
		var item Expert
		var encoded, tags []byte
		if err := rows.Scan(&item.ID, &item.ScopeID, &item.Source, &item.Identifier, &item.Name, &item.Description, &tags, &encoded, &item.Status); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(encoded, &item.Config); err != nil {
			return nil, fmt.Errorf("decode expert config: %w", err)
		}
		if err := json.Unmarshal(tags, &item.Tags); err != nil {
			return nil, fmt.Errorf("decode expert tags: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *expertCatalog) CreateExpert(ctx context.Context, input ExpertInput) (Expert, error) {
	tags, err := json.Marshal(input.Tags)
	if err != nil {
		return Expert{}, fmt.Errorf("encode expert tags: %w", err)
	}
	config, err := json.Marshal(input.Config)
	if err != nil {
		return Expert{}, fmt.Errorf("encode expert config: %w", err)
	}
	var id string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO experts (id, scope_id, source, identifier, name, description, tags, config, status)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2, $3, $4, $5::jsonb, $6::jsonb, $7)
		RETURNING id::text`, input.ScopeID, input.Identifier, input.Name, input.Description, tags, config, input.Status).Scan(&id)
	if err != nil {
		return Expert{}, mapStoreError(err)
	}
	return s.GetExpert(ctx, id)
}

func (s *expertCatalog) ValidateExpertReferences(ctx context.Context, scopeID string, config expertConfig) error {
	checks := []struct {
		name  string
		ids   []string
		query string
	}{
		{"project", config.ProjectIDs, `SELECT count(*) FROM projects p WHERE p.id=ANY($1::uuid[]) AND p.deleted_at IS NULL AND resource_scope_contains($2::uuid,p.scope_id)`},
		{"application", config.ApplicationIDs, `SELECT count(*) FROM applications a JOIN projects p ON p.id=a.project_id WHERE a.id=ANY($1::uuid[]) AND a.deleted_at IS NULL AND p.deleted_at IS NULL AND resource_scope_contains($2::uuid,p.scope_id)`},
		{"resource", config.ResourceIDs, `SELECT count(*) FROM resources r WHERE r.id=ANY($1::uuid[]) AND r.deleted_at IS NULL AND resource_scope_contains($2::uuid,r.scope_id)`},
	}
	for _, check := range checks {
		if len(check.ids) == 0 {
			continue
		}
		var count int
		if err := s.pool.QueryRow(ctx, check.query, check.ids, scopeID).Scan(&count); err != nil {
			return mapStoreError(err)
		}
		if count != len(check.ids) {
			return invalid("Expert " + check.name + " selection is unavailable in its scope")
		}
	}
	for _, binding := range config.SkillBindings {
		var valid bool
		err := s.pool.QueryRow(ctx, `SELECT EXISTS(
 SELECT 1 FROM skills s JOIN skill_versions v ON v.skill_id=s.id
 WHERE s.id=$1::uuid AND v.id=$2::uuid AND s.deleted_at IS NULL AND s.status='active'
   AND v.status='published' AND v.deleted_at IS NULL AND resource_scope_contains(s.scope_id,$3::uuid))`, binding.SkillID, binding.SkillVersionID, scopeID).Scan(&valid)
		if err != nil {
			return mapStoreError(err)
		}
		if !valid {
			return invalid("Expert skill binding is unavailable in its scope")
		}
	}
	return nil
}

func (s *expertCatalog) ResolveExpertResources(ctx context.Context, scopeID string, config expertConfig) ([]string, error) {
	if err := s.ValidateExpertReferences(ctx, scopeID, config); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `WITH selected_project_scopes AS (
 SELECT p.scope_id FROM projects p WHERE p.id=ANY($1::uuid[]) AND p.deleted_at IS NULL
), selected_apps AS (
 SELECT a.id FROM applications a JOIN projects p ON p.id=a.project_id
 WHERE (a.id=ANY($2::uuid[]) OR a.project_id=ANY($1::uuid[])) AND a.deleted_at IS NULL AND p.deleted_at IS NULL
), selected_resources AS (
 SELECT unnest($3::uuid[]) AS id
 UNION
 SELECT r.id FROM resources r WHERE r.deleted_at IS NULL AND EXISTS (
   SELECT 1 FROM selected_project_scopes project_scope WHERE resource_scope_contains(r.scope_id,project_scope.scope_id)
 )
 UNION
 SELECT instance.target_resource_id FROM application_instances instance JOIN selected_apps app ON app.id=instance.application_id
 UNION
 SELECT dependency.target_resource_id FROM application_dependencies dependency JOIN selected_apps app ON app.id=dependency.application_id
)
SELECT DISTINCT r.id::text FROM resources r JOIN selected_resources selected ON selected.id=r.id
WHERE r.deleted_at IS NULL ORDER BY r.id::text`, config.ProjectIDs, config.ApplicationIDs, config.ResourceIDs)
	if err != nil {
		return nil, mapStoreError(err)
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *expertCatalog) UpdateExpert(ctx context.Context, id string, patch ExpertPatch) (Expert, error) {
	set := make([]string, 0, 2)
	args := make([]any, 0, 3)
	arg := 1
	if patch.Description != nil {
		set = append(set, fmt.Sprintf("description = $%d", arg))
		args = append(args, *patch.Description)
		arg++
	}
	if patch.Tags != nil {
		encoded, err := json.Marshal(*patch.Tags)
		if err != nil {
			return Expert{}, fmt.Errorf("encode expert tags: %w", err)
		}
		set = append(set, fmt.Sprintf("tags = $%d::jsonb", arg))
		args = append(args, encoded)
		arg++
	}
	if len(set) == 0 {
		return s.GetExpert(ctx, id)
	}
	args = append(args, id)
	query := `UPDATE experts SET ` + strings.Join(set, ", ") + `, updated_at = now() WHERE id = $` + fmt.Sprint(arg) + `::uuid AND deleted_at IS NULL`
	result, err := s.pool.Exec(ctx, query, args...)
	if err != nil {
		return Expert{}, mapStoreError(err)
	}
	if result.RowsAffected() == 0 {
		return Expert{}, ErrNotFound
	}
	return s.GetExpert(ctx, id)
}

func NewExpertVersionStore(pool *pgxpool.Pool) ExpertVersionStore {
	return &expertVersionStore{pool: pool}
}

func NewVersionStore(pool *pgxpool.Pool) ExpertVersionStore {
	return NewExpertVersionStore(pool)
}

func (s *expertVersionStore) CreateExpertVersion(ctx context.Context, expertID string, config map[string]any, actorID string) (ExpertVersion, error) {
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertVersion{}, invalid("Expert config is invalid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertVersion{}, fmt.Errorf("begin Expert version: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, expertID); err != nil {
		return ExpertVersion{}, fmt.Errorf("lock Expert versions: %w", err)
	}
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO expert_versions (expert_id, version, config, status, created_by)
		SELECT $1::uuid, COALESCE(max(version), 0) + 1, $2::jsonb, 'draft', NULLIF($3, '')::uuid
		FROM expert_versions WHERE expert_id = $1::uuid
		RETURNING id::text`, expertID, encoded, actorID).Scan(&id); err != nil {
		return ExpertVersion{}, mapStoreError(err)
	}
	item, err := getExpertVersion(ctx, tx, id)
	if err != nil {
		return ExpertVersion{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ExpertVersion{}, fmt.Errorf("commit Expert version: %w", err)
	}
	return item, nil
}

func (s *expertVersionStore) ListExpertVersions(ctx context.Context, expertID string) ([]ExpertVersion, error) {
	rows, err := s.pool.Query(ctx, expertVersionSelect+` WHERE expert_id = $1::uuid AND deleted_at IS NULL ORDER BY version DESC`, expertID)
	if err != nil {
		return nil, fmt.Errorf("list Expert versions: %w", err)
	}
	defer rows.Close()
	items := make([]ExpertVersion, 0)
	for rows.Next() {
		item, scanErr := scanExpertVersion(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *expertVersionStore) GetExpertVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	item, err := getExpertVersion(ctx, s.pool, versionID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if item.ExpertID != expertID {
		return ExpertVersion{}, ErrNotFound
	}
	return item, nil
}

func (s *expertVersionStore) GetPublishedExpertVersion(ctx context.Context, expertID string) (ExpertVersion, error) {
	row := s.pool.QueryRow(ctx, expertVersionSelect+` WHERE expert_id = $1::uuid AND status = 'published' AND deleted_at IS NULL ORDER BY version DESC LIMIT 1`, expertID)
	return scanExpertVersion(row)
}

func (s *expertVersionStore) PublishExpertVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertVersion{}, fmt.Errorf("begin Expert publish: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, expertID); err != nil {
		return ExpertVersion{}, err
	}
	if tag, err := tx.Exec(ctx, `UPDATE expert_versions SET status = 'published', published_at = now() WHERE id = $1::uuid AND expert_id = $2::uuid AND status IN ('draft', 'disabled')`, versionID, expertID); err != nil {
		return ExpertVersion{}, mapStoreError(err)
	} else if tag.RowsAffected() == 0 {
		return ExpertVersion{}, ErrNotFound
	}
	item, err := getExpertVersion(ctx, tx, versionID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ExpertVersion{}, fmt.Errorf("commit Expert publish: %w", err)
	}
	return item, nil
}

func (s *expertVersionStore) DisableExpertVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE expert_versions SET status = 'disabled' WHERE id = $1::uuid AND expert_id = $2::uuid AND status <> 'disabled'`, versionID, expertID)
	if err != nil {
		return ExpertVersion{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ExpertVersion{}, ErrNotFound
	}
	return getExpertVersion(ctx, s.pool, versionID)
}

const expertVersionSelect = `SELECT id::text, expert_id::text, version, config, status, created_by::text, created_at, published_at,revision FROM expert_versions`

type rowScanner interface{ Scan(...any) error }

func scanExpertVersion(row rowScanner) (ExpertVersion, error) {
	var item ExpertVersion
	var encoded []byte
	if err := row.Scan(&item.ID, &item.ExpertID, &item.Version, &encoded, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.PublishedAt, &item.Revision); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ExpertVersion{}, ErrNotFound
		}
		return ExpertVersion{}, err
	}
	if err := json.Unmarshal(encoded, &item.Config); err != nil {
		return ExpertVersion{}, fmt.Errorf("decode Expert version: %w", err)
	}
	return item, nil
}

func getExpertVersion(ctx context.Context, query interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id string) (ExpertVersion, error) {
	return scanExpertVersion(query.QueryRow(ctx, expertVersionSelect+` WHERE id = $1::uuid AND deleted_at IS NULL`, id))
}
