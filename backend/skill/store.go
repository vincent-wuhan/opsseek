package skill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"opsseek/backend/authorization"
)

type Store interface {
	Import(context.Context, string, string, string, []packageImport) ([]Version, error)
	GetVersion(context.Context, string) (Version, error)
	ListVersions(context.Context, string) ([]Version, error)
	ReadFile(context.Context, string, string) (PackageFile, error)
	PublishVersion(context.Context, string, string) (Version, error)
	DisableVersion(context.Context, string, string) (Version, error)
	DeleteSkill(context.Context, string) error
	SetDefault(context.Context, Default, string) (Default, error)
	ResolveDefault(context.Context, string) (Default, error)
	InstallBuiltins(context.Context, []Package) (int, error)
}
type SkillReader interface {
	GetSkill(context.Context, string) (Skill, error)
	ListSkills(context.Context, string) ([]Skill, error)
}
type store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) Store         { return &store{pool} }
func NewCatalog(pool *pgxpool.Pool) SkillReader { return &store{pool} }

const skillSelect = `SELECT s.id::text,s.scope_id::text,s.name,s.identifier,s.description,s.source,
 COALESCE((SELECT id::text FROM skill_versions WHERE skill_id=s.id AND status='published' ORDER BY version DESC LIMIT 1),''),
 s.category,s.tags,s.maintainer,s.status,s.created_at,s.updated_at FROM skills s`

type rowScanner interface{ Scan(...any) error }

func scanSkill(row rowScanner) (Skill, error) {
	var s Skill
	var tags []byte
	err := row.Scan(&s.ID, &s.ScopeID, &s.Name, &s.Identifier, &s.Description, &s.Source, &s.DefaultVersionID, &s.Category, &tags, &s.Maintainer, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Skill{}, ErrNotFound
	}
	if err != nil {
		return Skill{}, fmt.Errorf("read skill: %w", err)
	}
	if err = json.Unmarshal(tags, &s.Tags); err != nil {
		return Skill{}, fmt.Errorf("decode skill tags: %w", err)
	}
	return s, nil
}
func (s *store) GetSkill(ctx context.Context, id string) (Skill, error) {
	return scanSkill(s.pool.QueryRow(ctx, skillSelect+` WHERE s.id=$1::uuid AND s.deleted_at IS NULL`, id))
}
func (s *store) ListSkills(ctx context.Context, scopeID string) ([]Skill, error) {
	rows, err := s.pool.Query(ctx, skillSelect+` WHERE s.deleted_at IS NULL AND resource_scope_contains(s.scope_id,$1::uuid) ORDER BY s.name,s.id`, scopeID)
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	defer rows.Close()
	items := []Skill{}
	for rows.Next() {
		item, err := scanSkill(rows)
		if err != nil {
			return nil, err
		}
		if filter, ok := authorization.ScopeFilterFromContext(ctx); ok && !filter.Allows(item.ScopeID) {
			continue
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Import creates all selected directories/versions atomically. Locking the
// destination scope serializes conflicting multi-package imports without deadlocks.
func (s *store) Import(ctx context.Context, scopeID, actorID, origin string, imports []packageImport) ([]Version, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin skill import: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "skill-import:"+scopeID); err != nil {
		return nil, err
	}
	results := make([]Version, 0, len(imports))
	for _, input := range imports {
		id := input.SkillID
		fm := input.Package.Document.FrontMatter
		if id == "" {
			source := input.Source
			if source == "" {
				source = "imported"
			}
			err = tx.QueryRow(ctx, `INSERT INTO skills(id,scope_id,name,identifier,description,source,maintainer)
    VALUES(gen_random_uuid(),$1::uuid,$2,$3,$4,$5,$6) RETURNING id::text`, scopeID, fm.Name, input.Identifier, fm.Description, source, actorID).Scan(&id)
		} else {
			var source, owner string
			err = tx.QueryRow(ctx, `SELECT source,scope_id::text FROM skills WHERE id=$1::uuid AND deleted_at IS NULL FOR UPDATE`, id).Scan(&source, &owner)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			if err == nil && (source == "built-in" || owner != scopeID) {
				return nil, authorization.ErrForbidden
			}
		}
		if err != nil {
			return nil, mapStoreError(err)
		}
		version, err := insertPackage(ctx, tx, id, actorID, origin, input.Package)
		if err != nil {
			return nil, err
		}
		results = append(results, version)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit skill import: %w", err)
	}
	return results, nil
}

// InstallBuiltins publishes embedded platform skills atomically. A user skill
// with the same identifier is a configuration conflict, never an overwrite.
func (s *store) InstallBuiltins(ctx context.Context, packages []Package) (int, error) {
	if len(packages) == 0 {
		return 0, invalid("built-in skill package list is empty")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin built-in skill install: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('skill-builtin-install'))`); err != nil {
		return 0, err
	}
	var scopeID string
	if err = tx.QueryRow(ctx, `SELECT id::text FROM scopes WHERE scope_type='platform' AND status='active' ORDER BY created_at,id LIMIT 1`).Scan(&scopeID); err != nil {
		return 0, fmt.Errorf("find platform scope for built-in skills: %w", err)
	}
	installed := 0
	for _, pkg := range packages {
		if pkg.HasErrors() || strings.TrimSpace(pkg.Document.Body) == "" {
			return 0, invalid("invalid built-in skill package: " + pkg.Root)
		}
		identifier := pkg.Document.FrontMatter.Name
		var skillID, source string
		err = tx.QueryRow(ctx, `SELECT id::text,source FROM skills WHERE scope_id=$1::uuid AND lower(identifier)=lower($2) AND deleted_at IS NULL FOR UPDATE`, scopeID, identifier).Scan(&skillID, &source)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `INSERT INTO skills(id,scope_id,name,identifier,description,source,maintainer)
 VALUES(gen_random_uuid(),$1::uuid,$2,$3,$4,'built-in','') RETURNING id::text`, scopeID, identifier, identifier, pkg.Document.FrontMatter.Description).Scan(&skillID)
			source = "built-in"
		}
		if err != nil {
			return 0, mapStoreError(err)
		}
		if source != "built-in" {
			return 0, invalid("built-in skill identifier conflicts with user skill: " + identifier)
		}
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM skill_versions WHERE skill_id=$1::uuid AND content_sha256=$2 AND status='published')`, skillID, pkg.SHA256).Scan(&exists); err != nil {
			return 0, err
		}
		if exists {
			continue
		}
		version, err := insertPackage(ctx, tx, skillID, "", "builtin", pkg)
		if err != nil {
			return 0, err
		}
		if _, err = tx.Exec(ctx, `UPDATE skill_versions SET status='published',published_at=now() WHERE id=$1::uuid`, version.ID); err != nil {
			return 0, mapStoreError(err)
		}
		if _, err = tx.Exec(ctx, `UPDATE skills SET name=$2,description=$3,status='active',updated_at=now() WHERE id=$1::uuid`, skillID, identifier, pkg.Document.FrontMatter.Description); err != nil {
			return 0, mapStoreError(err)
		}
		installed++
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit built-in skill install: %w", err)
	}
	return installed, nil
}
func insertPackage(ctx context.Context, tx pgx.Tx, id, actorID, origin string, p Package) (Version, error) {
	document, err := json.Marshal(p.Document)
	if err != nil {
		return Version{}, err
	}
	issues, err := json.Marshal(p.Issues)
	if err != nil {
		return Version{}, err
	}
	var versionID string
	err = tx.QueryRow(ctx, `INSERT INTO skill_versions(skill_id,version,document,content_sha256,origin,issues,created_by)
  SELECT $1::uuid,COALESCE(max(version),0)+1,$2::jsonb,$3,$4,$5::jsonb,NULLIF($6,'')::uuid
  FROM skill_versions WHERE skill_id=$1::uuid RETURNING id::text`, id, document, p.SHA256, origin, issues, actorID).Scan(&versionID)
	if err != nil {
		return Version{}, mapStoreError(err)
	}
	for _, file := range p.Files {
		if _, err = tx.Exec(ctx, `INSERT INTO skill_files(version_id,path,size,sha256,content) VALUES($1::uuid,$2,$3,$4,$5)`, versionID, file.Path, file.Size, file.SHA256, file.Content); err != nil {
			return Version{}, mapStoreError(err)
		}
	}
	return getVersion(ctx, tx, versionID)
}

const versionSelect = `SELECT id::text,skill_id::text,version,document,content_sha256,origin,issues,status,created_by::text,created_at,published_at FROM skill_versions`

func scanVersion(row rowScanner) (Version, error) {
	var v Version
	var document, issues []byte
	err := row.Scan(&v.ID, &v.SkillID, &v.Version, &document, &v.ContentSHA256, &v.Origin, &issues, &v.Status, &v.CreatedBy, &v.CreatedAt, &v.PublishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	if err != nil {
		return Version{}, fmt.Errorf("read skill version: %w", err)
	}
	if err = json.Unmarshal(document, &v.Document); err != nil {
		return Version{}, fmt.Errorf("decode skill document: %w", err)
	}
	if err = json.Unmarshal(issues, &v.Issues); err != nil {
		return Version{}, fmt.Errorf("decode skill issues: %w", err)
	}
	v.Files = []PackageFile{}
	return v, nil
}

type versionQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func getVersion(ctx context.Context, q versionQuery, id string) (Version, error) {
	v, err := scanVersion(q.QueryRow(ctx, versionSelect+` WHERE id=$1::uuid`, id))
	if err != nil {
		return Version{}, err
	}
	rows, err := q.Query(ctx, `SELECT path,size,sha256 FROM skill_files WHERE version_id=$1::uuid ORDER BY path`, id)
	if err != nil {
		return Version{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var f PackageFile
		if err = rows.Scan(&f.Path, &f.Size, &f.SHA256); err != nil {
			return Version{}, err
		}
		v.Files = append(v.Files, f)
	}
	return v, rows.Err()
}
func (s *store) GetVersion(ctx context.Context, id string) (Version, error) {
	return getVersion(ctx, s.pool, id)
}
func (s *store) ListVersions(ctx context.Context, id string) ([]Version, error) {
	rows, err := s.pool.Query(ctx, versionSelect+` WHERE skill_id=$1::uuid ORDER BY version DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Version{}
	for rows.Next() {
		v, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
func (s *store) ReadFile(ctx context.Context, id, name string) (PackageFile, error) {
	var f PackageFile
	err := s.pool.QueryRow(ctx, `SELECT path,size,sha256,content FROM skill_files WHERE version_id=$1::uuid AND path=$2`, id, name).Scan(&f.Path, &f.Size, &f.SHA256, &f.Content)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackageFile{}, ErrNotFound
	}
	if err != nil {
		return PackageFile{}, fmt.Errorf("read skill file: %w", err)
	}
	return f, nil
}
func (s *store) PublishVersion(ctx context.Context, id, versionID string) (Version, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Version{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var source string
	err = tx.QueryRow(ctx, `SELECT source FROM skills WHERE id=$1::uuid AND deleted_at IS NULL FOR UPDATE`, id).Scan(&source)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	if err != nil {
		return Version{}, err
	}
	if source == "built-in" {
		return Version{}, authorization.ErrForbidden
	}
	v, err := getVersion(ctx, tx, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.SkillID != id {
		return Version{}, ErrNotFound
	}
	if strings.TrimSpace(v.Document.Body) == "" {
		return Version{}, invalid("skill instructions are empty")
	}
	if _, err = tx.Exec(ctx, `UPDATE skill_versions SET status='published',published_at=COALESCE(published_at,now()) WHERE id=$1::uuid`, versionID); err != nil {
		return Version{}, mapStoreError(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE skills SET name=$2,description=$3,updated_at=now() WHERE id=$1::uuid`, id, v.Document.FrontMatter.Name, v.Document.FrontMatter.Description); err != nil {
		return Version{}, mapStoreError(err)
	}
	v, err = getVersion(ctx, tx, versionID)
	if err != nil {
		return Version{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Version{}, err
	}
	return v, nil
}
func (s *store) DisableVersion(ctx context.Context, id, versionID string) (Version, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE skill_versions v SET status='disabled' FROM skills s
 WHERE v.id=$1::uuid AND v.skill_id=$2::uuid AND s.id=v.skill_id AND s.source<>'built-in' AND s.deleted_at IS NULL`, versionID, id)
	if err != nil {
		return Version{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return Version{}, ErrNotFound
	}
	return s.GetVersion(ctx, versionID)
}
func (s *store) DeleteSkill(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE skills SET deleted_at=now(),updated_at=now() WHERE id=$1::uuid AND source<>'built-in' AND deleted_at IS NULL`, id)
	if err != nil {
		return mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *store) SetDefault(ctx context.Context, input Default, actorID string) (Default, error) {
	var item Default
	err := s.pool.QueryRow(ctx, `INSERT INTO skill_scope_defaults(scope_id,skill_id,skill_version_id,created_by)
 VALUES($1::uuid,$2::uuid,$3::uuid,NULLIF($4,'')::uuid)
 ON CONFLICT(scope_id) DO UPDATE SET skill_id=EXCLUDED.skill_id,skill_version_id=EXCLUDED.skill_version_id,created_by=EXCLUDED.created_by,updated_at=now()
 RETURNING scope_id::text,skill_id::text,skill_version_id::text,created_at,updated_at`, input.ScopeID, input.SkillID, input.SkillVersionID, actorID).Scan(&item.ScopeID, &item.SkillID, &item.SkillVersionID, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return Default{}, mapStoreError(err)
	}
	return item, nil
}
func (s *store) ResolveDefault(ctx context.Context, scopeID string) (Default, error) {
	var item Default
	err := s.pool.QueryRow(ctx, `WITH RECURSIVE chain(id,parent_scope_id,depth) AS (
 SELECT id,parent_scope_id,0 FROM scopes WHERE id=$1::uuid AND deleted_at IS NULL AND status='active'
 UNION ALL SELECT p.id,p.parent_scope_id,chain.depth+1 FROM scopes p JOIN chain ON p.id=chain.parent_scope_id WHERE p.deleted_at IS NULL AND p.status='active')
 SELECT d.scope_id::text,d.skill_id::text,d.skill_version_id::text,d.created_at,d.updated_at
 FROM chain JOIN skill_scope_defaults d ON d.scope_id=chain.id
 JOIN skill_versions v ON v.id=d.skill_version_id AND v.status='published'
 JOIN skills s ON s.id=v.skill_id AND s.deleted_at IS NULL AND s.status='active'
 ORDER BY chain.depth LIMIT 1`, scopeID).Scan(&item.ScopeID, &item.SkillID, &item.SkillVersionID, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Default{}, ErrNotFound
	}
	if err != nil {
		return Default{}, fmt.Errorf("resolve default skill: %w", err)
	}
	return item, nil
}
func mapStoreError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503", "23514", "22P02":
			return invalid("skill references invalid or unavailable data")
		case "23505":
			return ErrConflict
		}
	}
	return fmt.Errorf("store skill data: %w", err)
}
