package inspection

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *store) CreateConfiguredChannel(ctx context.Context, item NotificationChannel, ciphertext []byte, keyVersion, configHash string) (NotificationChannel, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return NotificationChannel{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	err = tx.QueryRow(ctx, `INSERT INTO notification_channels(scope_id,name,kind,webhook_url,status,rate_limit_per_minute,share_with_children) VALUES($1::uuid,$2,$3,'configured',$4,$5,$6) RETURNING id::text`, item.ScopeID, item.Name, item.Kind, item.Status, item.RateLimitPerMinute, item.ShareWithChildren).Scan(&id)
	if err != nil {
		return NotificationChannel{}, mapError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notification_channel_versions(scope_id,channel_id,version,provider_config_ciphertext,provider_config_hash,key_version) VALUES($1::uuid,$2::uuid,1,$3,$4,$5)`, item.ScopeID, id, ciphertext, configHash, keyVersion); err != nil {
		return NotificationChannel{}, mapError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return NotificationChannel{}, err
	}
	item.ID = id
	item.ConfigVersion = 1
	return item, nil
}
func (s *store) ListConfiguredChannels(ctx context.Context, scopeID string) ([]encryptedChannel, error) {
	rows, err := s.pool.Query(ctx, `SELECT channel.id::text,channel.scope_id::text,channel.name,channel.kind,channel.status,channel.rate_limit_per_minute,channel.share_with_children,channel.config_version,version.provider_config_ciphertext,version.key_version FROM notification_channels channel JOIN notification_channel_versions version ON version.channel_id=channel.id AND version.scope_id=channel.scope_id AND version.version=channel.config_version WHERE channel.deleted_at IS NULL AND (channel.scope_id=$1::uuid OR (channel.share_with_children AND resource_scope_contains(channel.scope_id,$1::uuid))) ORDER BY lower(channel.name),channel.id`, scopeID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	items := []encryptedChannel{}
	for rows.Next() {
		var item encryptedChannel
		if err := rows.Scan(&item.Channel.ID, &item.Channel.ScopeID, &item.Channel.Name, &item.Channel.Kind, &item.Channel.Status, &item.Channel.RateLimitPerMinute, &item.Channel.ShareWithChildren, &item.Channel.ConfigVersion, &item.Ciphertext, &item.KeyVersion); err != nil {
			return nil, err
		}
		item.Channel.Inherited = item.Channel.ScopeID != scopeID
		items = append(items, item)
	}
	return items, rows.Err()
}
func (s *store) GetConfiguredChannel(ctx context.Context, id, scopeID string) (encryptedChannel, error) {
	var item encryptedChannel
	err := s.pool.QueryRow(ctx, `SELECT channel.id::text,channel.scope_id::text,channel.name,channel.kind,channel.status,channel.rate_limit_per_minute,channel.share_with_children,channel.config_version,version.provider_config_ciphertext,version.key_version FROM notification_channels channel JOIN notification_channel_versions version ON version.channel_id=channel.id AND version.scope_id=channel.scope_id AND version.version=channel.config_version WHERE channel.id=$1::uuid AND channel.scope_id=$2::uuid AND channel.deleted_at IS NULL`, id, scopeID).Scan(&item.Channel.ID, &item.Channel.ScopeID, &item.Channel.Name, &item.Channel.Kind, &item.Channel.Status, &item.Channel.RateLimitPerMinute, &item.Channel.ShareWithChildren, &item.Channel.ConfigVersion, &item.Ciphertext, &item.KeyVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return encryptedChannel{}, ErrNotFound
	}
	return item, mapError(err)
}
func (s *store) GetAccessibleConfiguredChannel(ctx context.Context, id, scopeID string) (encryptedChannel, error) {
	var item encryptedChannel
	err := s.pool.QueryRow(ctx, `SELECT channel.id::text,channel.scope_id::text,channel.name,channel.kind,channel.status,channel.rate_limit_per_minute,channel.share_with_children,channel.config_version,version.provider_config_ciphertext,version.key_version FROM notification_channels channel JOIN notification_channel_versions version ON version.channel_id=channel.id AND version.scope_id=channel.scope_id AND version.version=channel.config_version WHERE channel.id=$1::uuid AND channel.deleted_at IS NULL AND (channel.scope_id=$2::uuid OR (channel.share_with_children AND resource_scope_contains(channel.scope_id,$2::uuid)))`, id, scopeID).Scan(&item.Channel.ID, &item.Channel.ScopeID, &item.Channel.Name, &item.Channel.Kind, &item.Channel.Status, &item.Channel.RateLimitPerMinute, &item.Channel.ShareWithChildren, &item.Channel.ConfigVersion, &item.Ciphertext, &item.KeyVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return encryptedChannel{}, ErrNotFound
	}
	return item, mapError(err)
}
func (s *store) UpdateConfiguredChannel(ctx context.Context, item NotificationChannel, ciphertext []byte, keyVersion, configHash string) (NotificationChannel, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return NotificationChannel{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var version int
	err = tx.QueryRow(ctx, `UPDATE notification_channels SET name=$3,status=$4,rate_limit_per_minute=$5,share_with_children=$6,config_version=config_version+1,updated_at=now() WHERE id=$1::uuid AND scope_id=$2::uuid AND deleted_at IS NULL RETURNING config_version`, item.ID, item.ScopeID, item.Name, item.Status, item.RateLimitPerMinute, item.ShareWithChildren).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return NotificationChannel{}, ErrNotFound
	}
	if err != nil {
		return NotificationChannel{}, mapError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notification_channel_versions(scope_id,channel_id,version,provider_config_ciphertext,provider_config_hash,key_version) VALUES($1::uuid,$2::uuid,$3,$4,$5,$6)`, item.ScopeID, item.ID, version, ciphertext, configHash, keyVersion); err != nil {
		return NotificationChannel{}, mapError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return NotificationChannel{}, err
	}
	item.ConfigVersion = version
	return item, nil
}
func (s *store) DeleteConfiguredChannel(ctx context.Context, id, scopeID string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE notification_channels SET status='disabled',deleted_at=now(),updated_at=now() WHERE id=$1::uuid AND scope_id=$2::uuid AND deleted_at IS NULL`, id, scopeID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}
func (s *store) ReserveChannelTest(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO notification_channel_test_limits(channel_id,scope_id,window_started_at,attempts) SELECT id,scope_id,now(),1 FROM notification_channels WHERE id=$1::uuid ON CONFLICT(channel_id) DO UPDATE SET attempts=notification_channel_test_limits.attempts+1`, id)
	return mapError(err)
}
