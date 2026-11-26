package process

import (
	"context"
	"fmt"
	"opsseek/backend/application"
	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/inspection"
	"strings"
)

type inspectionRunner struct {
	engine       engine.Engine
	access       *authorization.Service
	applications interface {
		Get(context.Context, string) (application.Application, error)
		DiagnosticContext(context.Context, string, string) (application.DiagnosticContext, error)
	}
}

func (r inspectionRunner) Run(ctx context.Context, run inspection.Run, task inspection.Task, targets []string) (inspection.ExecutionResult, error) {
	if r.engine == nil {
		return inspection.ExecutionResult{}, fmt.Errorf("inspection Engine is unavailable")
	}
	if r.access == nil {
		return inspection.ExecutionResult{}, fmt.Errorf("inspection authorization is unavailable")
	}
	subject := authorization.Subject{UserID: task.CreatedBy}
	ctx, err := r.access.ExecutionContext(ctx, subject, authorization.InspectionExecute, task.ScopeID)
	if err != nil {
		return inspection.ExecutionResult{}, err
	}
	resourceIDs := append([]string(nil), targets...)
	bindings := map[string]map[string]any{}
	appContexts := make([]application.DiagnosticContext, 0, len(task.TargetApplicationIDs))
	if r.applications != nil {
		for _, appID := range task.TargetApplicationIDs {
			app, err := r.applications.Get(ctx, appID)
			if err != nil {
				return inspection.ExecutionResult{}, fmt.Errorf("read inspection application: %w", err)
			}
			appContext, err := r.applications.DiagnosticContext(ctx, appID, app.ProjectScopeID)
			if err != nil {
				return inspection.ExecutionResult{}, fmt.Errorf("resolve inspection application: %w", err)
			}
			appContexts = append(appContexts, appContext)
			for _, item := range appContext.Resources {
				if item.ID == "" {
					continue
				}
				resourceIDs = appendUnique(resourceIDs, item.ID)
				if len(item.Binding) > 0 {
					bindings[item.ID] = item.Binding
				}
			}
		}
	}
	instruction := "你正在执行一次计划巡检。请围绕巡检目标主动取证，而非等待固定规则提供异常。仅使用已授权的只读工具；明确区分已证实事实、合理推断、未覆盖项目和执行失败。报告使用清晰的 Markdown，内容以任务目标为准，可以是状态报告、查询结果或风险分析，不要求必须发现异常。"
	if task.Description != "" {
		instruction += "\n\n任务描述（对业务目标、调查重点、报告格式、判断口径和通知条件优先）：\n" + task.Description
	}
	if task.NotificationMode == inspection.NotifyByInstruction {
		instruction += "\n\n根据任务描述中的通知口径判断；若任务描述未定义，可参考所选技能或专家的通知要求。应通知时在报告最后单独添加 `<!-- inspection-notification: send; 原因 -->`；若明确不应通知则使用 skip；没有口径或无法判断则使用 indeterminate。该标记不应替代报告正文。"
	}
	objectKinds := []string{}
	if len(task.TargetApplicationIDs) > 0 {
		objectKinds = append(objectKinds, "application")
	}
	selection := &engine.SkillSelectionContext{ResourceIDs: resourceIDs, ObjectKinds: objectKinds, Purpose: engine.PurposeInspection, Question: task.Description}
	result, err := r.engine.Execute(ctx, engine.Request{ExecutionID: fmt.Sprintf("inspection-%s-attempt-%d", run.ID, run.Attempt), ActorID: task.CreatedBy, ScopeID: task.ScopeID, Profile: engine.ProfileInspection, Purpose: engine.PurposeInspection, SkillSelection: selection, Task: "执行巡检任务：" + task.Name, Instruction: instruction, SkillID: task.SkillID, SkillVersionID: task.SkillVersionID, ExpertID: task.ExpertID, ExpertVersionID: task.ExpertVersionID, ExpertGroupID: task.ExpertGroupID, ExpertGroupVersionID: task.ExpertGroupVersionID, Input: map[string]any{"inspection_run_id": run.ID, "task": task, "target_resource_ids": targets, "application_contexts": appContexts}, Context: engine.ContextRequest{ResourceIDs: resourceIDs, ResourceBindings: bindings}, Budget: engine.Budget{MaxToolCalls: task.MaxToolCalls, MaxTokens: task.MaxTokens, Timeout: task.Timeout}})
	decision, reason, report := inspectionNotificationDecision(task, run, result.Output)
	out := inspection.ExecutionResult{ReportMarkdown: report, NotificationDecision: decision, NotificationReason: reason, ToolCallCount: result.ToolCallCount, TotalTokens: result.TotalTokens, Partial: report != "" && (err != nil || result.Status != engine.StatusSucceeded)}
	if err != nil {
		return out, err
	}
	if result.Status != engine.StatusSucceeded {
		return out, fmt.Errorf("inspection Engine execution ended with status %s", result.Status)
	}
	return out, nil
}

func appendUnique(values []string, value string) []string {
	for _, item := range values {
		if item == value {
			return values
		}
	}
	return append(values, value)
}
func notificationDecision(mode, report string) (string, string, string) {
	if mode == inspection.NotifyNone {
		return "skip", "任务配置为不通知", report
	}
	if mode == inspection.NotifyAlways {
		return "send", "任务配置为每次发送", report
	}
	for _, value := range []string{"send", "skip", "indeterminate"} {
		marker := "<!-- inspection-notification: " + value
		if index := strings.LastIndex(report, marker); index >= 0 {
			rest := report[index+len(marker):]
			if end := strings.Index(rest, "-->"); end >= 0 {
				reason := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest[:end]), ";"))
				clean := strings.TrimSpace(report[:index] + rest[end+3:])
				return value, reason, clean
			}
		}
	}
	return "indeterminate", "任务描述未给出明确通知决策", report
}

func inspectionNotificationDecision(task inspection.Task, run inspection.Run, report string) (string, string, string) {
	if run.Trigger == "manual" || run.Trigger == "debug" {
		return "skip", "手动试运行默认不通知", report
	}
	return notificationDecision(task.NotificationMode, report)
}
