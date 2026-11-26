package expert

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"opsseek/backend/authorization"
	"opsseek/backend/capability"
)

func (s *ExpertService) mutableCapability(ctx context.Context, kind, id string) error {
	if kind == "expert" {
		item, err := s.expert(ctx, id)
		if err != nil {
			return err
		}
		if item.Source == "built-in" {
			return authorization.ErrForbidden
		}
		return nil
	}
	if kind != "expert_group" {
		return invalid("invalid capability kind")
	}
	_, item, err := s.expertGroup(ctx, id)
	if err != nil {
		return err
	}
	if item.Source == "built-in" {
		return authorization.ErrForbidden
	}
	return nil
}
func (s *ExpertService) References(ctx context.Context, kind, id, versionID string) ([]capability.Reference, error) {
	if err := s.mutableCapability(ctx, kind, id); err != nil {
		return nil, err
	}
	return s.Catalog.(interface {
		References(context.Context, string, string, string) ([]capability.Reference, error)
	}).References(ctx, kind, id, versionID)
}
func (s *ExpertService) Delete(ctx context.Context, kind, id, versionID string) error {
	if err := s.mutableCapability(ctx, kind, id); err != nil {
		return err
	}
	return s.Catalog.(interface {
		Delete(context.Context, string, string, string) error
	}).Delete(ctx, kind, id, versionID)
}
func (s *expertCatalog) References(ctx context.Context, kind, id, versionID string) ([]capability.Reference, error) {
	return capability.References(ctx, s.pool, kind, id, versionID)
}
func (s *expertCatalog) Delete(ctx context.Context, kind, id, versionID string) error {
	err := capability.Delete(ctx, s.pool, kind, id, versionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func (s *expertVersionStore) UpdateExpertVersion(ctx context.Context, id, versionID string, config map[string]any) (ExpertVersion, error) {
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertVersion{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertVersion{}, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err = capability.Lock(ctx, tx); err != nil {
		return ExpertVersion{}, err
	}
	if _, err = tx.Exec(ctx, `SELECT assert_capability_mutable('expert',$1::uuid,$2::uuid)`, id, versionID); err != nil {
		return ExpertVersion{}, capability.Error(err)
	}
	tag, err := tx.Exec(ctx, `UPDATE expert_versions SET config=$3::jsonb WHERE expert_id=$1::uuid AND id=$2::uuid AND deleted_at IS NULL`, id, versionID, encoded)
	if err != nil {
		return ExpertVersion{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ExpertVersion{}, ErrNotFound
	}
	item, err := getExpertVersion(ctx, tx, versionID)
	if err != nil {
		return ExpertVersion{}, err
	}
	return item, tx.Commit(ctx)
}
func (s *expertCatalog) UpdateGroupVersion(ctx context.Context, id, versionID string, config map[string]any, members []ExpertGroupMember) (ExpertGroupVersion, error) {
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err = capability.Lock(ctx, tx); err != nil {
		return ExpertGroupVersion{}, err
	}
	if _, err = tx.Exec(ctx, `SELECT assert_capability_mutable('expert_group',$1::uuid,$2::uuid)`, id, versionID); err != nil {
		return ExpertGroupVersion{}, capability.Error(err)
	}
	tag, err := tx.Exec(ctx, `UPDATE expert_group_versions SET config=$3::jsonb WHERE group_id=$1::uuid AND id=$2::uuid AND deleted_at IS NULL`, id, versionID, encoded)
	if err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	}
	if tag.RowsAffected() == 0 {
		return ExpertGroupVersion{}, ErrNotFound
	}
	if _, err = tx.Exec(ctx, `DELETE FROM expert_group_members WHERE group_version_id=$1::uuid`, versionID); err != nil {
		return ExpertGroupVersion{}, mapStoreError(err)
	}
	for _, m := range members {
		if _, err = tx.Exec(ctx, `INSERT INTO expert_group_members(group_version_id,position,expert_id,expert_version_id,responsibility) VALUES($1::uuid,$2,$3::uuid,$4::uuid,$5)`, versionID, m.Position, m.ExpertID, m.ExpertVersionID, m.Responsibility); err != nil {
			return ExpertGroupVersion{}, mapStoreError(err)
		}
	}
	item, err := getExpertGroupVersion(ctx, tx, versionID)
	if err != nil {
		return ExpertGroupVersion{}, err
	}
	item.Members = members
	return item, tx.Commit(ctx)
}
