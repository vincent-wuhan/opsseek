package process

import (
	"testing"

	"opsseek/backend/inspection"
)

func TestNotificationDecisionConsumesInternalMarker(t *testing.T) {
	decision, reason, report := notificationDecision(
		inspection.NotifyByInstruction,
		"# 数据库状态\n\n连接数正常。\n\n<!-- inspection-notification: send; 任务描述要求通知 -->",
	)
	if decision != "send" || reason != "任务描述要求通知" {
		t.Fatalf("decision=%q reason=%q", decision, reason)
	}
	if report != "# 数据库状态\n\n连接数正常。" {
		t.Fatalf("report still contains marker: %q", report)
	}
}

func TestManualInspectionRunSuppressesNotification(t *testing.T) {
	decision, reason, report := inspectionNotificationDecision(
		inspection.Task{NotificationMode: inspection.NotifyAlways},
		inspection.Run{Trigger: "manual"},
		"# 试运行",
	)
	if decision != "skip" || reason != "手动试运行默认不通知" || report != "# 试运行" {
		t.Fatalf("manual decision=%q reason=%q report=%q", decision, reason, report)
	}
}
