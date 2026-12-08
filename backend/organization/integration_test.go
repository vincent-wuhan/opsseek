//go:build integration

package organization_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"opsseek/backend/migrations"
	"opsseek/backend/organization"
)

func TestOrganizationLifecycle(t *testing.T) {
	pool := integrationPool(t)
	service := organization.NewService(organization.NewStore(pool))

	platform, err := service.GetPlatform(context.Background())
	if err != nil {
		t.Fatalf("GetPlatform() error = %v", err)
	}
	if platform.Scope.Type != "platform" || platform.Scope.ParentID != nil {
		t.Fatalf("GetPlatform() = %#v", platform)
	}

	team, err := service.CreateTeam(context.Background(), organization.CreateTeamInput{Name: "Payments", Description: "Billing team"})
	if err != nil {
		t.Fatalf("CreateTeam() error = %v", err)
	}
	if team.Scope.ParentID == nil || *team.Scope.ParentID != platform.Scope.ID {
		t.Fatalf("team scope = %#v, platform scope = %#v", team.Scope, platform.Scope)
	}

	project, err := service.CreateProject(context.Background(), organization.CreateProjectInput{
		TeamID:          team.ID,
		Name:            "Checkout",
		ID:              "checkout",
		ImportanceLevel: "ITP4",
	})
	if err != nil {
		t.Fatalf("CreateProject() error = %v", err)
	}
	if project.Scope.ParentID == nil || *project.Scope.ParentID != team.Scope.ID {
		t.Fatalf("project scope = %#v, team scope = %#v", project.Scope, team.Scope)
	}

	disabled := organization.StatusDisabled
	updatedTeam, err := service.UpdateTeam(context.Background(), team.ID, organization.UpdateTeamInput{Status: &disabled})
	if err != nil {
		t.Fatalf("UpdateTeam() error = %v", err)
	}
	if updatedTeam.Status != disabled || updatedTeam.Scope.Status != disabled {
		t.Fatalf("UpdateTeam() status = %q, scope status = %q", updatedTeam.Status, updatedTeam.Scope.Status)
	}
	_, err = service.CreateProject(context.Background(), organization.CreateProjectInput{
		TeamID:          team.ID,
		Name:            "Ledger",
		ID:              "ledger",
		ImportanceLevel: "ITP4",
	})
	if !errors.Is(err, organization.ErrParentInactive) {
		t.Fatalf("CreateProject() error = %v, want ErrParentInactive", err)
	}
}

func TestConcurrentTeamCreation(t *testing.T) {
	pool := integrationPool(t)
	service := organization.NewService(organization.NewStore(pool))

	var wait sync.WaitGroup
	errorsByCall := make(chan error, 2)
	for index := range 2 {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			_, err := service.CreateTeam(context.Background(), organization.CreateTeamInput{Name: fmt.Sprintf("Team %d", index)})
			errorsByCall <- err
		}(index)
	}
	wait.Wait()
	close(errorsByCall)

	var succeeded int
	for err := range errorsByCall {
		if err != nil {
			t.Fatalf("CreateTeam() unexpected error = %v", err)
		}
		succeeded++
	}
	if succeeded != 2 {
		t.Fatalf("concurrent create results: succeeded=%d", succeeded)
	}
}

func TestSuccessiveTeamCreation(t *testing.T) {
	pool := integrationPool(t)
	service := organization.NewService(organization.NewStore(pool))
	ctx := context.Background()
	for index := range 3 {
		started := time.Now()
		created, err := service.CreateTeam(ctx, organization.CreateTeamInput{Name: fmt.Sprintf("successive-%d", index)})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("create %d: %s", index+1, time.Since(started))
		page, err := service.ListTeams(ctx, organization.Pagination{Page: 1, PageSize: 100})
		if err != nil || page.Total != int64(index+1) || len(page.Items) != index+1 {
			t.Fatalf("team list after create: %+v %v", page, err)
		}
		if page.Items[0].ID != created.ID {
			t.Fatal("new team missing from list")
		}
	}
}

func TestDatabaseRejectsIllegalScopeHierarchy(t *testing.T) {
	pool := integrationPool(t)
	platform, err := organization.NewService(organization.NewStore(pool)).GetPlatform(context.Background())
	if err != nil {
		t.Fatalf("GetPlatform() error = %v", err)
	}
	_, err = pool.Exec(context.Background(), `
		INSERT INTO scopes (scope_type, parent_scope_id)
		VALUES ('project', $1::text)`, platform.Scope.ID)
	if err == nil {
		t.Fatal("illegal project scope parent was accepted")
	}
}

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("OPSK_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("OPSK_TEST_DATABASE_URL is required")
	}

	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect integration database: %v", err)
	}
	schema := fmt.Sprintf("opsseek_test_%d", time.Now().UnixNano())
	if _, err := adminPool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		adminPool.Close()
		t.Fatalf("create integration schema: %v", err)
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		adminPool.Close()
		t.Fatalf("parse integration database config: %v", err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		adminPool.Close()
		t.Fatalf("connect integration schema: %v", err)
	}
	if err := migrations.Apply(ctx, pool); err != nil {
		pool.Close()
		_, _ = adminPool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		adminPool.Close()
		t.Fatalf("apply migrations: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
		_, _ = adminPool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		adminPool.Close()
	})
	return pool
}
