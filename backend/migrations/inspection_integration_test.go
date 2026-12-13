//go:build integration

package migrations

import (
	"context"
	"errors"
	"fmt"
	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/inspection"
	"testing"
	"time"
)

func TestExecutionEvidenceReadsRespectSourcePermissions(t *testing.T) {
	pool := integrationPool(t)
	ctx := t.Context()
	if err := Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var scope, source string
	if err := pool.QueryRow(ctx, `SELECT id FROM scopes WHERE scope_type='platform' LIMIT 1`).Scan(&scope); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO resources(scope_id,kind,name) VALUES($1,'PostgreSQL','evidence-db') RETURNING id`, scope).Scan(&source); err != nil {
		t.Fatal(err)
	}
	store := engine.NewPostgresStore(pool)
	if err := store.EnsureExecution(ctx, engine.Request{ExecutionID: "inspection-evidence", ScopeID: scope, ActorID: "actor", Purpose: engine.PurposeInspection}); err != nil {
		t.Fatal(err)
	}
	id, err := store.SaveExecutionEvidence(ctx, "inspection-evidence", scope, engine.ToolObservation{
		Type: "tool", ResourceID: source, ToolName: "database_status", CallID: "call-1", CallSequence: 2, CollectedAt: time.Now(),
		Status: engine.StatusFailed, ErrorCode: "timeout", Result: engine.ToolResult{Output: map[string]any{"error": "timeout"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	ungranted := authorization.WithResourceReadFilter(ctx, authorization.ResourceFilter{})
	if records, err := store.ListExecutionEvidence(ungranted, "inspection-evidence", id, 0, 1); err != nil || len(records) != 0 {
		t.Fatalf("unauthorized records: %+v %v", records, err)
	}
	granted := authorization.WithResourceReadFilter(ctx, authorization.ResourceFilter{ResourceIDs: []string{source}})
	records, err := store.ListExecutionEvidence(granted, "inspection-evidence", id, 0, 1)
	if err != nil || len(records) != 1 || records[0].ErrorCode != "timeout" || records[0].CallID != "call-1" || len(records[0].Content) == 0 {
		t.Fatalf("evidence readback: %+v %v", records, err)
	}
}

func TestInspectionDraftDebugAndRetryPersistence(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	if err := Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var scope, resource, channel string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM scopes WHERE scope_type='platform' LIMIT 1`).Scan(&scope); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO resources(scope_id,kind,name) VALUES($1::text,'PostgreSQL','test-db') RETURNING id::text`, scope).Scan(&resource); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO notification_channels(scope_id,name,kind,webhook_url) VALUES($1::text,'test-channel','webhook','https://example.test') RETURNING id::text`, scope).Scan(&channel); err != nil {
		t.Fatal(err)
	}
	store := inspection.NewStore(pool)
	task := inspection.Task{ScopeID: scope, Name: "草稿", Status: inspection.TaskDraft, TargetLabels: map[string]string{}, Labels: map[string]string{"env": "test"}, Timeout: time.Minute, MaxTokens: 1000, MaxToolCalls: 2}
	saved, err := store.CreateTask(ctx, task, "")
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ListTasks(ctx, scope)
	if err != nil || len(items) != 1 || items[0].Labels["env"] != "test" {
		t.Fatalf("task readback: %#v %v", items, err)
	}
	if n, err := store.ScheduleDue(ctx, time.Now()); err != nil || n != 0 {
		t.Fatalf("draft scheduled: %d %v", n, err)
	}
	saved.TargetResourceIDs = []string{resource}
	saved.Description = "输出状态报告"
	saved.Cron = "0 * * * *"
	if _, err = store.UpdateTask(ctx, saved, ""); err != nil {
		t.Fatal(err)
	}
	saved.ID = ""
	saved.Retries = 1
	targets, err := store.ResolveTargets(ctx, saved)
	if err != nil || len(targets) != 1 {
		t.Fatalf("snapshot targets: %v %v", targets, err)
	}
	id, err := store.CreateManualRun(ctx, saved, time.Now(), targets)
	if err != nil {
		t.Fatal(err)
	}
	run, _, _, err := store.GetRun(ctx, id)
	if err != nil || run.Trigger != "debug" || run.TaskID != "" {
		t.Fatalf("debug: %#v %v", run, err)
	}
	job, ok, err := store.ClaimJob(ctx, "test-worker", time.Minute)
	if err != nil || !ok {
		t.Fatalf("claim: %v %v", ok, err)
	}
	if err = store.StartRun(ctx, job); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("test timeout")
	stale := job
	stale.Attempt--
	if err = store.CompleteRun(ctx, stale, inspection.ExecutionResult{}, failure); err == nil {
		t.Fatal("stale lease attempt saved report")
	}
	if err = store.CompleteRun(ctx, job, inspection.ExecutionResult{ReportMarkdown: "已有输出", ResultLevel: inspection.ResultCritical, Alerts: []inspection.AlertInput{{Severity: inspection.ResultCritical, Title: "严重异常"}}}, failure); err != nil {
		t.Fatal(err)
	}
	run, _, _, err = store.GetRun(ctx, id)
	if err != nil || run.ReportMarkdown != "已有输出" || run.Status != inspection.RunQueued {
		t.Fatalf("retry lost partial output: %#v %v", run, err)
	}
	if _, err = pool.Exec(ctx, `UPDATE inspection_jobs SET available_at=now() WHERE id=$1::text`, job.ID); err != nil {
		t.Fatal(err)
	}
	job, ok, err = store.ClaimJob(ctx, "test-worker", time.Minute)
	if err != nil || !ok {
		t.Fatalf("reclaim: %v %v", ok, err)
	}
	if err = store.StartRun(ctx, job); err != nil {
		t.Fatal(err)
	}
	if err = store.CompleteRun(ctx, job, inspection.ExecutionResult{}, failure); err != nil {
		t.Fatal(err)
	}
	run, _, _, err = store.GetRun(ctx, id)
	if err != nil || run.ReportMarkdown != "已有输出" || !run.Partial || run.Status != inspection.RunFailed || run.ResultLevel != inspection.ResultCritical {
		t.Fatalf("empty retry lost previous report: %#v %v", run, err)
	}
	alerts, err := store.ListAlerts(ctx, scope, 10)
	if err != nil || len(alerts) != 1 || alerts[0].Title != "严重异常" {
		t.Fatalf("retry lost alert: %+v %v", alerts, err)
	}
}

func TestInspectionTaskTargetsLoadForListsAndDirectReads(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	if err := Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var scope, firstResource, secondResource string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM scopes WHERE scope_type='platform' LIMIT 1`).Scan(&scope); err != nil {
		t.Fatal(err)
	}
	for index, target := range []*string{&firstResource, &secondResource} {
		if err := pool.QueryRow(ctx, `INSERT INTO resources(scope_id,kind,name) VALUES($1::text,'PostgreSQL',$2) RETURNING id::text`, scope, fmt.Sprintf("task-target-%d", index)).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	store := inspection.NewStore(pool)
	first, err := store.CreateTask(ctx, inspection.Task{
		ScopeID: scope, Name: "目标读取一", Status: inspection.TaskDraft,
		TargetResourceIDs: []string{firstResource}, TargetLabels: map[string]string{}, Labels: map[string]string{},
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateTask(ctx, inspection.Task{
		ScopeID: scope, Name: "目标读取二", Status: inspection.TaskDraft,
		TargetResourceIDs: []string{secondResource}, TargetScopeIDs: []string{scope},
		TargetLabels: map[string]string{}, Labels: map[string]string{},
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ListTasks(ctx, scope)
	if err != nil || len(items) != 2 {
		t.Fatalf("tasks=%d error=%v", len(items), err)
	}
	byID := make(map[string]inspection.Task, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	if got := byID[first.ID]; len(got.TargetResourceIDs) != 1 || got.TargetResourceIDs[0] != firstResource || len(got.TargetScopeIDs) != 0 {
		t.Fatalf("first task targets = %+v", got)
	}
	if got := byID[second.ID]; len(got.TargetResourceIDs) != 1 || got.TargetResourceIDs[0] != secondResource || len(got.TargetScopeIDs) != 1 || got.TargetScopeIDs[0] != scope {
		t.Fatalf("second task targets = %+v", got)
	}
	direct, err := store.GetTask(ctx, scope, second.ID)
	if err != nil || len(direct.TargetResourceIDs) != 1 || direct.TargetResourceIDs[0] != secondResource || len(direct.TargetScopeIDs) != 1 {
		t.Fatalf("direct task read = %+v error=%v", direct, err)
	}
	if _, err := store.GetTask(ctx, scope, first.ID+"-missing"); err != inspection.ErrNotFound {
		t.Fatalf("missing task error = %v, want ErrNotFound", err)
	}
}

func TestToolAndWorkflowNodeEventsDoNotCloseExecution(t *testing.T) {
	pool := integrationPool(t)
	ctx := t.Context()
	if err := Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	store := engine.NewPostgresStore(pool)
	for _, eventType := range []string{"tool.completed", "tool.failed", "workflow.node.completed"} {
		executionID := "execution-" + eventType
		if err := store.AppendEvent(ctx, engine.Event{ExecutionID: executionID, ScopeID: "scope", ActorID: "actor", Sequence: 1, Type: eventType, Status: engine.StatusSucceeded, Timestamp: time.Now()}); err != nil {
			t.Fatal(err)
		}
		if err := store.RequestExecutionCancel(ctx, executionID); err != nil {
			t.Fatalf("%s closed a running execution: %v", eventType, err)
		}
		if err := store.AppendEvent(ctx, engine.Event{ExecutionID: executionID, ScopeID: "scope", ActorID: "actor", Sequence: 2, Type: "execution.cancelled", Status: engine.StatusCancelled, Timestamp: time.Now()}); err != nil {
			t.Fatal(err)
		}
		if err := store.RequestExecutionCancel(ctx, executionID); err == nil {
			t.Fatal("cancelled execution remained open")
		}
	}
}
