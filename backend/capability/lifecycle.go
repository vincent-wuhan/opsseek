// Package capability owns the shared lifecycle boundary for versioned AI content.
package capability

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"opsseek/backend/authorization"
)

type Reference struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ReferencedError struct{}

func (*ReferencedError) Error() string {
	return "该版本已被配置或执行引用，请发布新版本；删除整个对象前需要解除其所有版本的引用"
}

func Error(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "P0001" && pg.Message == "capability is referenced" {
		return &ReferencedError{}
	}
	return err
}

func References(ctx context.Context, pool *pgxpool.Pool, kind, id, versionID string) ([]Reference, error) {
	filter, filtered := authorization.ScopeFilterFromContext(ctx)
	rows, err := pool.Query(ctx, `SELECT kind,id,name,source_scope,private_owner FROM (
 SELECT DISTINCT kind,id,name,source_scope,private_owner FROM capability_reference_sources
 WHERE target_kind=$1 AND object_id=$2 AND ($3='' OR version_id IS NULL OR version_id=$3)
) r ORDER BY kind,id`, kind, id, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Reference{}
	for rows.Next() {
		var r Reference
		var scope, privateOwner *string
		if err := rows.Scan(&r.Kind, &r.ID, &r.Name, &scope, &privateOwner); err != nil {
			return nil, err
		}
		if filtered && ((scope != nil && !filter.Allows(*scope)) || (privateOwner != nil && *privateOwner != filter.SubjectID) || r.Kind == "execution") {
			r.ID = ""
			r.Name = "当前权限不可查看的引用"
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// Mutations and reference writers use the same transaction lock. Nothing holds
// it while contacting a model or resource.
func Lock(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(5715157343627166540)`)
	return err
}

func Delete(ctx context.Context, pool *pgxpool.Pool, kind, id, versionID string) error {
	root, versions, owner := "skills", "skill_versions", "skill_id"
	switch kind {
	case "skill":
	case "expert":
		root, versions, owner = "experts", "expert_versions", "expert_id"
	case "expert_group":
		root, versions, owner = "expert_groups", "expert_group_versions", "group_id"
	default:
		return fmt.Errorf("invalid capability kind")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err = Lock(ctx, tx); err != nil {
		return err
	}
	query := `UPDATE ` + root + ` SET deleted_at=now(),updated_at=now() WHERE id=$1::uuid AND deleted_at IS NULL AND source<>'built-in'`
	args := []any{id}
	if versionID != "" {
		query = `UPDATE ` + versions + ` SET deleted_at=now() WHERE id=$2::uuid AND ` + owner + `=$1::uuid AND deleted_at IS NULL`
		args = append(args, versionID)
	}
	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return Error(err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return tx.Commit(ctx)
}
