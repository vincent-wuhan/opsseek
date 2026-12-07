//go:build integration

package migrations

import (
	"context"
	"reflect"
	"testing"
	"time"

	"opsseek/backend/application"
	"opsseek/backend/authorization"
	"opsseek/backend/organization"
	"opsseek/backend/resource"
)

func TestApplicationInstanceEndpointPersistence(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	if err := Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	organizations := organization.NewStore(pool)
	team, err := organizations.CreateTeam(ctx, organization.CreateTeamInput{Name: "endpoint-team", Icon: "team", Labels: map[string]string{}, OwnerIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	project, err := organizations.CreateProject(ctx, organization.CreateProjectInput{TeamID: team.ID, Name: "Endpoints", Code: "endpoints", Icon: "project", Labels: map[string]string{}, ImportanceLevel: "ITP4", TechnicalOwnerIDs: []string{}, OperationsOwnerIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	host, err := resource.NewStore(pool).Create(ctx, resource.CreateInput{ScopeID: project.Scope.ID, Kind: "Host", Subtype: "Direct", SchemaVersion: 1, Name: "host", Labels: map[string]string{}, Config: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	store := application.NewStore(pool)
	app, err := store.Create(ctx, application.CreateInput{
		ProjectID: project.ID, Name: "Orders", Code: "orders", Description: "Processes orders", Icon: "AppWindow", Labels: map[string]string{"env": "prod"}, RuntimeKind: application.RuntimeHost,
		TechnicalOwnerIDs: []string{}, OperationsOwnerIDs: []string{},
		Instances: []application.CreateInstanceInput{
			{Name: "first", RuntimeKind: application.RuntimeHost, TargetResourceID: host.ID, Selector: map[string]any{"process_command_line": "first"}},
			{Name: "second", RuntimeKind: application.RuntimeHost, TargetResourceID: host.ID, Selector: map[string]any{"process_command_line": "second"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	writer := store.(interface {
		SetInstanceEndpoints(context.Context, string, time.Time, map[string][]string) error
	})
	values := map[string][]string{app.Instances[0].ID: {"[2001:db8::1]:8080", "service.example:8080", "10.0.0.1:8080"}, app.Instances[1].ID: {"10.0.0.2:8080", "10.0.0.2:9090"}}
	if err := writer.SetInstanceEndpoints(ctx, app.ID, app.UpdatedAt, values); err != nil {
		t.Fatal(err)
	}
	want := []string{"10.0.0.1:8080", "service.example:8080", "[2001:db8::1]:8080"}
	var stored []string
	if err := pool.QueryRow(ctx, "SELECT endpoints FROM application_instances WHERE id=$1::uuid", app.Instances[0].ID).Scan(&stored); err != nil || !reflect.DeepEqual(stored, want) {
		t.Fatalf("stored endpoint order=%v, error=%v", stored, err)
	}
	read, err := store.Get(ctx, project.ID, app.ID)
	if err != nil || read.Instances[0].EndpointsPending || !reflect.DeepEqual(read.Instances[0].Endpoints, values[read.Instances[0].ID]) || !reflect.DeepEqual(read.Instances[1].Endpoints, values[read.Instances[1].ID]) {
		t.Fatalf("endpoint persistence: %+v %v", read, err)
	}
	denied := authorization.WithScopeFilter(ctx, authorization.ScopeFilter{ScopeIDs: []string{}})
	for _, test := range []struct {
		ctx context.Context
		at  time.Time
	}{{ctx, app.UpdatedAt.Add(-time.Second)}, {denied, app.UpdatedAt}} {
		if err := writer.SetInstanceEndpoints(test.ctx, app.ID, test.at, map[string][]string{app.Instances[0].ID: {"stale"}}); err != nil {
			t.Fatal(err)
		}
	}
	read, err = store.Get(ctx, project.ID, app.ID)
	if err != nil || !reflect.DeepEqual(read.Instances[0].Endpoints, values[read.Instances[0].ID]) {
		t.Fatalf("unauthorized or stale write changed endpoints: %+v %v", read, err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO resource_connection_checks(resource_id,endpoint,status,message,latency_ms,checked_at) VALUES($1::uuid,'host:22','succeeded','ok',1,now()-interval '1 minute'),($1::uuid,'host:22','failed','failed',1,now())", host.ID); err != nil {
		t.Fatal(err)
	}
	topology, err := store.Topology(ctx, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	foundHost := false
	for _, node := range topology.Nodes {
		if node.ID == host.ID {
			foundHost = true
			if node.Metadata["status"] != "failed" {
				t.Fatalf("resource did not use latest connection check: %+v", node.Metadata)
			}
		}
		if node.ID == app.ID && (len(node.Instances) != 2 || !reflect.DeepEqual(node.Instances[0].Endpoints, values[node.Instances[0].ID])) {
			t.Fatalf("topology lost instance groups: %+v", node)
		}
	}
	if !foundHost {
		t.Fatal("resource node missing")
	}
	otherProject, err := organizations.CreateProject(ctx, organization.CreateProjectInput{TeamID: team.ID, Name: "Other", Code: "other", Icon: "project", Labels: map[string]string{}, ImportanceLevel: "ITP4", TechnicalOwnerIDs: []string{}, OperationsOwnerIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Create(ctx, application.CreateInput{ProjectID: otherProject.ID, Name: "Consumer", Code: "consumer", Icon: "AppWindow", Labels: map[string]string{}, RuntimeKind: application.RuntimeHost, TechnicalOwnerIDs: []string{}, OperationsOwnerIDs: []string{}, Relations: []application.CreateRelationInput{{TargetApplicationID: app.ID, RelationKind: "depends_on"}}})
	if err != nil {
		t.Fatal(err)
	}
	topology, err = store.Topology(ctx, otherProject.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, node := range topology.Nodes {
		if node.ID != app.ID {
			continue
		}
		found = true
		if node.Metadata["description"] != "Processes orders" || !reflect.DeepEqual(node.Metadata["labels"], map[string]string{"env": "prod"}) || node.Metadata["technical_owner_ids"] == nil || node.Metadata["operations_owner_ids"] == nil {
			t.Fatalf("external application detail incomplete: %+v", node.Metadata)
		}
		if len(node.Instances) != 2 || !reflect.DeepEqual(node.Instances[0].Endpoints, values[node.Instances[0].ID]) {
			t.Fatalf("external application lost instance groups: %+v", node)
		}
	}
	if !found {
		t.Fatal("external application missing")
	}
	if err := writer.SetInstanceEndpoints(ctx, app.ID, app.UpdatedAt, map[string][]string{app.Instances[1].ID: {}}); err != nil {
		t.Fatal(err)
	}
	read, err = store.Get(ctx, project.ID, app.ID)
	if err != nil || !reflect.DeepEqual(read.Instances[0].Endpoints, values[read.Instances[0].ID]) || len(read.Instances[1].Endpoints) != 0 {
		t.Fatalf("partial refresh did not preserve/clear instance independently: %+v %v", read, err)
	}
}
