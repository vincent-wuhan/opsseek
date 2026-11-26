//go:build integration

package migrations

import (
	"context"
	"errors"
	"opsseek/backend/inspection"
	"testing"
	"time"
)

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
	if err := pool.QueryRow(ctx, `INSERT INTO resources(scope_id,kind,name) VALUES($1::uuid,'PostgreSQL','test-db') RETURNING id::text`, scope).Scan(&resource); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO notification_channels(scope_id,name,kind,webhook_url) VALUES($1::uuid,'test-channel','webhook','https://example.test') RETURNING id::text`, scope).Scan(&channel); err != nil {
		t.Fatal(err)
	}
	store := inspection.NewStore(pool)
	task := inspection.Task{ScopeID: scope, Name: "草稿", Status: inspection.TaskDraft, Timezone: "UTC", TargetLabels: map[string]string{}, NotificationMode: inspection.NotifyNone, Timeout: time.Minute, MaxTokens: 1000, MaxToolCalls: 2, NotificationChannelIDs: []string{channel}}
	saved, err := store.CreateTask(ctx, task, "")
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ListTasks(ctx, scope)
	if err != nil || len(items) != 1 || len(items[0].NotificationChannelIDs) != 1 {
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
	saved.NotificationChannelIDs = nil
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
	if err = store.StartRun(ctx, id); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("test timeout")
	if err = store.CompleteRun(ctx, id, job.ID, "other-worker", inspection.ExecutionResult{}, failure); err == nil {
		t.Fatal("wrong owner saved report")
	}
	if err = store.CompleteRun(ctx, id, job.ID, "test-worker", inspection.ExecutionResult{ReportMarkdown: "已有输出"}, failure); err != nil {
		t.Fatal(err)
	}
	if err = store.FinishJob(ctx, job.ID, "test-worker", failure); err != nil {
		t.Fatal(err)
	}
	run, _, _, err = store.GetRun(ctx, id)
	if err != nil || run.ReportMarkdown != "已有输出" || run.Status != inspection.RunQueued {
		t.Fatalf("retry lost partial output: %#v %v", run, err)
	}
	if err = store.StartRun(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE inspection_jobs SET available_at=now() WHERE id=$1::uuid`, job.ID); err != nil {
		t.Fatal(err)
	}
	job, ok, err = store.ClaimJob(ctx, "test-worker", time.Minute)
	if err != nil || !ok {
		t.Fatalf("reclaim: %v %v", ok, err)
	}
	if err = store.CompleteRun(ctx, id, job.ID, "test-worker", inspection.ExecutionResult{}, failure); err != nil {
		t.Fatal(err)
	}
	if err = store.FinishJob(ctx, job.ID, "test-worker", failure); err != nil {
		t.Fatal(err)
	}
	run, _, _, err = store.GetRun(ctx, id)
	if err != nil || run.ReportMarkdown != "已有输出" || !run.Partial || run.Status != inspection.RunFailed {
		t.Fatalf("empty retry lost previous report: %#v %v", run, err)
	}
}
