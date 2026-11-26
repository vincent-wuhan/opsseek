package expert

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (s *expertCatalog) ListExpertGroups(ctx context.Context, scopeID string) ([]ExpertGroup, error) {
	rows, err := s.pool.Query(ctx, `SELECT g.id::text,g.scope_id::text,g.source,g.identifier,g.name,g.description,g.tags,COALESCE(v.config,g.config),g.status
 FROM expert_groups g LEFT JOIN LATERAL (
   SELECT config FROM expert_group_versions WHERE group_id=g.id AND status='published' AND deleted_at IS NULL ORDER BY version DESC LIMIT 1
 ) v ON true WHERE g.deleted_at IS NULL AND resource_scope_contains(g.scope_id,$1::uuid) ORDER BY g.name`, scopeID)
	if err != nil {
		return nil, fmt.Errorf("list expert groups: %w", err)
	}
	defer rows.Close()
	items := make([]ExpertGroup, 0)
	for rows.Next() {
		item, err := scanExpertGroup(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *expertCatalog) GetExpertGroup(ctx context.Context, id string) (ExpertGroup, error) {
	return scanExpertGroup(s.pool.QueryRow(ctx, `SELECT id::text,scope_id::text,source,identifier,name,description,tags,config,status FROM expert_groups WHERE id=$1::uuid AND deleted_at IS NULL`, id))
}

func (s *expertCatalog) CreateExpertGroup(ctx context.Context, input ExpertGroupInput) (ExpertGroup, error) {
	tags, err := json.Marshal(input.Tags)
	if err != nil {
		return ExpertGroup{}, fmt.Errorf("encode expert group tags: %w", err)
	}
	config, err := json.Marshal(input.Config)
	if err != nil {
		return ExpertGroup{}, fmt.Errorf("encode expert group config: %w", err)
	}
	var id string
	if err := s.pool.QueryRow(ctx, `INSERT INTO expert_groups(scope_id,source,identifier,name,description,tags,config,status)
 VALUES($1::uuid,'user',$2,$3,$4,$5::jsonb,$6::jsonb,$7) RETURNING id::text`, input.ScopeID, input.Identifier, input.Name, input.Description, tags, config, input.Status).Scan(&id); err != nil {
		return ExpertGroup{}, mapStoreError(err)
	}
	return s.GetExpertGroup(ctx, id)
}

func (s *expertCatalog) UpdateExpertGroup(ctx context.Context, id string, patch ExpertGroupPatch) (ExpertGroup, error) {
	set, args := make([]string, 0, 2), make([]any, 0, 3)
	if patch.Description != nil {
		set, args = append(set, "description=$1"), append(args, *patch.Description)
	}
	if patch.Tags != nil {
		encoded, err := json.Marshal(*patch.Tags)
		if err != nil {
			return ExpertGroup{}, fmt.Errorf("encode expert group tags: %w", err)
		}
		set, args = append(set, fmt.Sprintf("tags=$%d::jsonb", len(args)+1)), append(args, encoded)
	}
	if len(set) == 0 {
		return s.GetExpertGroup(ctx, id)
	}
	args = append(args, id)
	query := `UPDATE expert_groups SET ` + strings.Join(set, ", ") + `,updated_at=now() WHERE id=$` + fmt.Sprint(len(args)) + `::uuid AND source<>'built-in' AND deleted_at IS NULL`
	tag, err := s.pool.Exec(ctx, query, args...)
	if err != nil {
		return ExpertGroup{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ExpertGroup{}, ErrNotFound
	}
	return s.GetExpertGroup(ctx, id)
}

func (s *expertCatalog) ValidateExpertGroupMembers(ctx context.Context, scopeID string, members []ExpertGroupMember) error {
	for _, member := range members {
		var valid bool
		err := s.pool.QueryRow(ctx, `SELECT EXISTS(
 SELECT 1 FROM experts e JOIN expert_versions v ON v.expert_id=e.id
 WHERE e.id=$1::uuid AND v.id=$2::uuid AND e.deleted_at IS NULL AND e.status='active'
   AND v.status='published' AND v.deleted_at IS NULL AND resource_scope_contains(e.scope_id,$3::uuid))`, member.ExpertID, member.ExpertVersionID, scopeID).Scan(&valid)
		if err != nil {
			return mapStoreError(err)
		}
		if !valid {
			return invalid("Expert group member is unavailable in its scope")
		}
	}
	return nil
}

func (s *expertCatalog) CreateExpertGroupVersion(ctx context.Context, groupID string, config map[string]any, members []ExpertGroupMember, actorID string) (ExpertGroupVersion, error) {
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertGroupVersion{}, invalid("Expert group config is invalid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("begin expert group version: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, groupID); err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("lock expert group versions: %w", err)
	}
	var versionID string
	if err = tx.QueryRow(ctx, `INSERT INTO expert_group_versions(group_id,version,config,status,created_by)
 SELECT $1::uuid,COALESCE(max(version),0)+1,$2::jsonb,'draft',NULLIF($3,'')::uuid FROM expert_group_versions WHERE group_id=$1::uuid
 RETURNING id::text`, groupID, encoded, actorID).Scan(&versionID); err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	}
	for _, member := range members {
		if _, err = tx.Exec(ctx, `INSERT INTO expert_group_members(group_version_id,position,expert_id,expert_version_id,responsibility)
 VALUES($1::uuid,$2,$3::uuid,$4::uuid,$5)`, versionID, member.Position, member.ExpertID, member.ExpertVersionID, member.Responsibility); err != nil {
			return ExpertGroupVersion{}, mapStoreError(err)
		}
	}
	item, err := getExpertGroupVersion(ctx, tx, versionID)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("commit expert group version: %w", err)
	}
	return item, nil
}

func (s *expertCatalog) ListExpertGroupVersions(ctx context.Context, groupID string) ([]ExpertGroupVersion, error) {
	rows, err := s.pool.Query(ctx, expertGroupVersionSelect+` WHERE group_id=$1::uuid AND deleted_at IS NULL ORDER BY version DESC`, groupID)
	if err != nil {
		return nil, fmt.Errorf("list expert group versions: %w", err)
	}
	defer rows.Close()
	items := make([]ExpertGroupVersion, 0)
	for rows.Next() {
		item, err := scanExpertGroupVersion(rows)
		if err != nil {
			return nil, err
		}
		item.Members, err = getExpertGroupMembers(ctx, s.pool, item.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *expertCatalog) PublishExpertGroupVersion(ctx context.Context, groupID, versionID string) (ExpertGroupVersion, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("begin expert group publish: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, groupID); err != nil {
		return ExpertGroupVersion{}, err
	}
	var members int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM expert_group_members WHERE group_version_id=$1::uuid`, versionID).Scan(&members); err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	}
	if members == 0 {
		return ExpertGroupVersion{}, invalid("Expert group version must contain at least one member")
	}
	if tag, err := tx.Exec(ctx, `UPDATE expert_group_versions SET status='published',published_at=now() WHERE id=$1::uuid AND group_id=$2::uuid AND status IN ('draft','disabled')`, versionID, groupID); err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	} else if tag.RowsAffected() == 0 {
		return ExpertGroupVersion{}, ErrNotFound
	}
	item, err := getExpertGroupVersion(ctx, tx, versionID)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	item.Members, err = getExpertGroupMembers(ctx, tx, item.ID)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("commit expert group publish: %w", err)
	}
	return item, nil
}

func (s *expertCatalog) DisableExpertGroupVersion(ctx context.Context, groupID, versionID string) (ExpertGroupVersion, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE expert_group_versions SET status='disabled' WHERE id=$1::uuid AND group_id=$2::uuid AND status<>'disabled'`, versionID, groupID)
	if err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ExpertGroupVersion{}, ErrNotFound
	}
	return getExpertGroupVersion(ctx, s.pool, versionID)
}

const expertGroupVersionSelect = `SELECT id::text,group_id::text,version,config,status,created_by::text,created_at,published_at,revision FROM expert_group_versions`

type groupRowScanner interface{ Scan(...any) error }

func scanExpertGroup(row groupRowScanner) (ExpertGroup, error) {
	var item ExpertGroup
	var tags, config []byte
	if err := row.Scan(&item.ID, &item.ScopeID, &item.Source, &item.Identifier, &item.Name, &item.Description, &tags, &config, &item.Status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ExpertGroup{}, ErrNotFound
		}
		return ExpertGroup{}, err
	}
	if err := json.Unmarshal(tags, &item.Tags); err != nil {
		return ExpertGroup{}, fmt.Errorf("decode expert group tags: %w", err)
	}
	if err := json.Unmarshal(config, &item.Config); err != nil {
		return ExpertGroup{}, fmt.Errorf("decode expert group config: %w", err)
	}
	return item, nil
}

func scanExpertGroupVersion(row groupRowScanner) (ExpertGroupVersion, error) {
	var item ExpertGroupVersion
	var config []byte
	if err := row.Scan(&item.ID, &item.GroupID, &item.Version, &config, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.PublishedAt, &item.Revision); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ExpertGroupVersion{}, ErrNotFound
		}
		return ExpertGroupVersion{}, err
	}
	if err := json.Unmarshal(config, &item.Config); err != nil {
		return ExpertGroupVersion{}, fmt.Errorf("decode expert group version: %w", err)
	}
	return item, nil
}

func getExpertGroupVersion(ctx context.Context, query interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id string) (ExpertGroupVersion, error) {
	return scanExpertGroupVersion(query.QueryRow(ctx, expertGroupVersionSelect+` WHERE id=$1::uuid AND deleted_at IS NULL`, id))
}

func getExpertGroupMembers(ctx context.Context, query interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, versionID string) ([]ExpertGroupMember, error) {
	rows, err := query.Query(ctx, `SELECT position,expert_id::text,expert_version_id::text,responsibility FROM expert_group_members WHERE group_version_id=$1::uuid ORDER BY position`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make([]ExpertGroupMember, 0)
	for rows.Next() {
		var member ExpertGroupMember
		if err := rows.Scan(&member.Position, &member.ExpertID, &member.ExpertVersionID, &member.Responsibility); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, rows.Err()
}
