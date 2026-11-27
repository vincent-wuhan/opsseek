package process

import (
	"context"
	"errors"
	"testing"

	"opsseek/backend/authorization"
	"opsseek/backend/inspection"
	"opsseek/backend/resource"
)

type inspectionTestResources map[string]resource.Resource

func (r inspectionTestResources) Get(_ context.Context, id string) (resource.Resource, error) {
	item, ok := r[id]
	if !ok {
		return resource.Resource{}, resource.ErrNotFound
	}
	return item, nil
}

func TestInspectionResultConsumesInternalMarker(t *testing.T) {
	level, notify, reason, report := inspectionResult(
		inspection.Task{}, inspection.Run{},
		"# 数据库状态\n\n连接数正常。\n\n<!-- inspection-result: warning; notify; 任务描述要求通知 -->",
	)
	if level != inspection.ResultWarning || !notify || reason != "任务描述要求通知" {
		t.Fatalf("level=%q notify=%t reason=%q", level, notify, reason)
	}
	if report != "# 数据库状态\n\n连接数正常。" {
		t.Fatalf("report still contains marker: %q", report)
	}
}

func TestManualInspectionRunSuppressesNotification(t *testing.T) {
	level, notify, reason, report := inspectionResult(inspection.Task{}, inspection.Run{Trigger: "manual"}, "# 试运行")
	if level != inspection.ResultNormal || notify || reason != "手动试运行默认不通知" || report != "# 试运行" {
		t.Fatalf("manual level=%q notify=%t reason=%q report=%q", level, notify, reason, report)
	}
}

func TestInspectionRunnerRejectsTargetWithoutLiveResourceUsePermission(t *testing.T) {
	runner := inspectionRunner{resources: inspectionTestResources{
		"resource-1": {ID: "resource-1", ScopeID: "project-1"},
	}}
	ctx := authorization.WithResourceUseFilter(context.Background(), authorization.ResourceFilter{ScopeIDs: []string{"other-project"}})
	_, err := runner.authorizedTargets(ctx, []string{"resource-1"})
	if !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("authorizedTargets() error = %v, want forbidden", err)
	}
}

func TestInspectionAlertsExtractsStructuredMarkers(t *testing.T) {
	alerts, report := inspectionAlerts("# 巡检\n\n连接耗尽。\n<!-- inspection-alert: critical; 数据库连接池耗尽 -->\n<!-- inspection-alert: reminder; 复制延迟升高 -->")
	if len(alerts) != 2 || alerts[0].Severity != "critical" || alerts[1].Title != "复制延迟升高" {
		t.Fatalf("alerts = %#v", alerts)
	}
	if report != "# 巡检\n\n连接耗尽。" {
		t.Fatalf("report still contains alert markers: %q", report)
	}
}
