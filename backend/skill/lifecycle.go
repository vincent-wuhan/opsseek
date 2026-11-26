package skill

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"opsseek/backend/authorization"
	"opsseek/backend/capability"
)

func (s *store) DeleteVersion(ctx context.Context, id, versionID string) error {
	err := capability.Delete(ctx, s.pool, "skill", id, versionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func (s *store) References(ctx context.Context, id, versionID string) ([]capability.Reference, error) {
	return capability.References(ctx, s.pool, "skill", id, versionID)
}
func (s *Service) References(ctx context.Context, id, versionID string) ([]capability.Reference, error) {
	item, err := s.catalog.GetSkill(ctx, id)
	if err != nil {
		return nil, err
	}
	if !allowsScope(ctx, item.ScopeID) {
		return nil, authorization.ErrForbidden
	}
	return s.store.(interface {
		References(context.Context, string, string) ([]capability.Reference, error)
	}).References(ctx, id, versionID)
}
func (s *Service) DeleteVersion(ctx context.Context, id, versionID string) error {
	if _, err := s.mutableSkill(ctx, id); err != nil {
		return err
	}
	if versionID == "" {
		return invalid("version_id is required")
	}
	return s.store.(interface {
		DeleteVersion(context.Context, string, string) error
	}).DeleteVersion(ctx, id, versionID)
}
