//go:build integration

package expert

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"opsseek/backend/migrations"
)

func TestExpertCatalogAndVersionsUseCleanSchema(t *testing.T) {
	url := os.Getenv("OPSK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("OPSK_TEST_DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("expert_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var scopeID string
	if err := pool.QueryRow(ctx, "SELECT id::text FROM scopes WHERE scope_type='platform' LIMIT 1").Scan(&scopeID); err != nil {
		t.Fatal(err)
	}
	versions := NewVersionStore(pool)
	catalog := NewExpertCatalog(pool)
	service := NewService(versions, catalog)
	input := ExpertInput{ScopeID: scopeID, Identifier: "i008-expert", Name: "诊断专家", Tags: []string{}, Config: map[string]any{"version": 1, "instruction": "核实证据后解释结果。", "enabled": true}}
	item, err := service.CreateExpert(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	version, err := service.CreateVersion(ctx, "", item.ID, input.Config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.PublishVersion(ctx, item.ID, version.ID); err != nil {
		t.Fatal(err)
	}
	resolved, err := NewResolver(catalog, versions).Resolve(ctx, scopeID, item.ID)
	if err != nil || resolved.ExpertID != item.ID || resolved.Instruction != input.Config["instruction"] {
		t.Fatalf("resolve published expert: %#v, %v", resolved, err)
	}
	items, err := service.ListExperts(ctx, scopeID)
	if err != nil || len(items) == 0 {
		t.Fatalf("list experts: %#v, %v", items, err)
	}
	var permissionCount int
	if err := pool.QueryRow(ctx, "SELECT count(DISTINCT permission) FROM role_permissions WHERE permission LIKE 'expert:%'").Scan(&permissionCount); err != nil || permissionCount != 3 {
		t.Fatalf("expert permissions: %d, %v", permissionCount, err)
	}
}
