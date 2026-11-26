package engine

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"opsseek/backend/capability"
)

func recordCapabilityUse(ctx context.Context, tx pgx.Tx, event Event) error {
	kind, idKey, versionKey := "", "", ""
	switch event.Type {
	case "execution.skill.activated":
		kind, idKey, versionKey = "skill", "skill_id", "skill_version_id"
	case "execution.plan.resolved":
		kind, idKey, versionKey = "skill", "source_skill_id", "source_version_id"
	case "expert.resolved":
		kind, idKey, versionKey = "expert", "expert_id", "expert_version_id"
	case "expert_group.resolved":
		kind, idKey, versionKey = "expert_group", "expert_group_id", "expert_group_version_id"
	default:
		return nil
	}
	id, _ := event.Payload[idKey].(string)
	versionID, _ := event.Payload[versionKey].(string)
	if id == "" || versionID == "" {
		return fmt.Errorf("activated capability must have an exact version")
	}
	if err := capability.Lock(ctx, tx); err != nil {
		return err
	}
	var resolved string
	if err := tx.QueryRow(ctx, `SELECT resolve_capability_version($1,$2,$3)::text`, kind, id, versionID).Scan(&resolved); err != nil {
		return err
	}
	// Detect an edit between reading content and activation; never record one
	// version while sending different content to the model.
	var actual string
	expected := fmt.Sprint(event.Payload["revision"])
	query := `SELECT revision::text FROM expert_versions WHERE id=$1::uuid`
	if kind == "skill" {
		expected = fmt.Sprint(event.Payload["content_sha256"])
		query = `SELECT content_sha256 FROM skill_versions WHERE id=$1::uuid`
	}
	if kind == "expert_group" {
		query = `SELECT revision::text FROM expert_group_versions WHERE id=$1::uuid`
	}
	if err := tx.QueryRow(ctx, query, versionID).Scan(&actual); err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("能力版本在加载期间发生变化，请重新执行")
	}
	_, err := tx.Exec(ctx, `INSERT INTO capability_uses(kind,object_id,version_id,execution_id) VALUES($1,$2::uuid,$3::uuid,$4) ON CONFLICT DO NOTHING`, kind, id, versionID, event.ExecutionID)
	return err
}
