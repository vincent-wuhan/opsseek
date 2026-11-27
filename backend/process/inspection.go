package process

import (
	"context"
	"fmt"
	"opsseek/backend/application"
	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/inspection"
	"opsseek/backend/resource"
	"strings"
)

type inspectionRunner struct {
	engine    engine.Engine
	access    *authorization.Service
	resources interface {
		Get(context.Context, string) (resource.Resource, error)
	}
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
	resourceIDs, err := r.authorizedTargets(ctx, targets)
	if err != nil {
		return inspection.ExecutionResult{}, err
	}
	bindings := map[string]map[string]any{}
	appContexts := make([]application.DiagnosticContext, 0, len(task.TargetApplicationIDs))
	if r.applications != nil {
		for _, appID := range task.TargetApplicationIDs {
			app, err := r.applications.Get(ctx, appID)
			if err != nil {
				return inspection.ExecutionResult{}, fmt.Errorf("read inspection application: %w", err)
			}
			if filter, ok := authorization.ResourceUseFilterFromContext(ctx); ok && !filter.Allows(app.ProjectScopeID, "") {
				return inspection.ExecutionResult{}, authorization.ErrForbidden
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
	instruction += "\n\n在报告最后添加一个结果标记：`<!-- inspection-result: normal|reminder|warning|critical; notify|skip; 原因 -->`。normal 表示未发现需关注问题，reminder 表示低风险关注或后续检查建议，warning 表示已证实且需要处理的问题，critical 仅用于服务不可用、数据丢失或安全等紧急风险。结果级别与是否通知独立；仅在有证据且需要投递时使用 notify。该标记不应替代报告正文。"
	instruction += "\n\n仅对有证据支撑、需要人工关注的问题，在报告最后每行添加一个告警标记：`<!-- inspection-alert: critical; 简短标题 -->`、`warning` 或 `reminder`。不要为推测、未覆盖项或正常状态添加告警。"
	objectKinds := []string{}
	if len(task.TargetApplicationIDs) > 0 {
		objectKinds = append(objectKinds, "application")
	}
	selection := &engine.SkillSelectionContext{ResourceIDs: resourceIDs, ObjectKinds: objectKinds, Purpose: engine.PurposeInspection, Question: task.Description}
	result, err := r.engine.Execute(ctx, engine.Request{ExecutionID: fmt.Sprintf("inspection-%s-attempt-%d", run.ID, run.Attempt), ActorID: task.CreatedBy, ScopeID: task.ScopeID, Profile: engine.ProfileInspection, Purpose: engine.PurposeInspection, SkillSelection: selection, Task: "执行巡检任务：" + task.Name, Instruction: instruction, SkillID: task.SkillID, SkillVersionID: task.SkillVersionID, ExpertID: task.ExpertID, ExpertVersionID: task.ExpertVersionID, ExpertGroupID: task.ExpertGroupID, ExpertGroupVersionID: task.ExpertGroupVersionID, Input: map[string]any{"inspection_run_id": run.ID, "task": task, "target_resource_ids": targets, "application_contexts": appContexts}, Context: engine.ContextRequest{ResourceIDs: resourceIDs, ResourceBindings: bindings}, Budget: engine.Budget{MaxToolCalls: task.MaxToolCalls, MaxTokens: task.MaxTokens, Timeout: task.Timeout}})
	level, notify, reason, report := inspectionResult(task, run, result.Output)
	alerts, report := inspectionAlerts(report)
	out := inspection.ExecutionResult{ReportMarkdown: report, ResultLevel: level, NotificationRequested: notify, NotificationReason: reason, ToolCallCount: result.ToolCallCount, TotalTokens: result.TotalTokens, Partial: report != "" && (err != nil || result.Status != engine.StatusSucceeded), Alerts: alerts}
	if err != nil {
		return out, err
	}
	if result.Status != engine.StatusSucceeded {
		return out, fmt.Errorf("inspection Engine execution ended with status %s", result.Status)
	}
	return out, nil
}

func (r inspectionRunner) authorizedTargets(ctx context.Context, targets []string) ([]string, error) {
	if r.resources == nil {
		return nil, fmt.Errorf("inspection resource service is unavailable")
	}
	filter, restricted := authorization.ResourceUseFilterFromContext(ctx)
	result := make([]string, 0, len(targets))
	for _, id := range targets {
		item, err := r.resources.Get(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("read inspection target: %w", err)
		}
		if restricted && !filter.Allows(item.ScopeID, item.ID) {
			return nil, authorization.ErrForbidden
		}
		result = appendUnique(result, item.ID)
	}
	if len(result) == 0 {
		return nil, authorization.ErrForbidden
	}
	return result, nil
}

func appendUnique(values []string, value string) []string {
	for _, item := range values {
		if item == value {
			return values
		}
	}
	return append(values, value)
}
func inspectionResult(_ inspection.Task, run inspection.Run, report string) (string, bool, string, string) {
	if run.Trigger == "manual" || run.Trigger == "debug" {
		return inspection.ResultNormal, false, "手动试运行默认不通知", report
	}
	const prefix = "<!-- inspection-result:"
	if index := strings.LastIndex(report, prefix); index >= 0 {
		rest := report[index+len(prefix):]
		if end := strings.Index(rest, "-->"); end >= 0 {
			parts := strings.SplitN(strings.TrimSpace(rest[:end]), ";", 3)
			if len(parts) >= 2 {
				level, requested := strings.ToLower(strings.TrimSpace(parts[0])), strings.ToLower(strings.TrimSpace(parts[1]))
				if (level == inspection.ResultNormal || level == inspection.ResultReminder || level == inspection.ResultWarning || level == inspection.ResultCritical) && (requested == "notify" || requested == "skip") {
					reason := ""
					if len(parts) == 3 {
						reason = strings.TrimSpace(parts[2])
					}
					return level, requested == "notify", reason, strings.TrimSpace(report[:index] + rest[end+3:])
				}
			}
		}
	}
	return inspection.ResultNormal, false, "未声明需通知的巡检结果", report
}

func inspectionAlerts(report string) ([]inspection.AlertInput, string) {
	const prefix = "<!-- inspection-alert:"
	alerts := []inspection.AlertInput{}
	for {
		start := strings.Index(report, prefix)
		if start < 0 {
			break
		}
		end := strings.Index(report[start:], "-->")
		if end < 0 {
			break
		}
		end += start
		marker := strings.TrimSpace(report[start+len(prefix) : end])
		parts := strings.SplitN(marker, ";", 2)
		if len(parts) == 2 {
			severity, title := strings.ToLower(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
			if severity == "info" {
				severity = inspection.ResultReminder
			}
			if (severity == inspection.ResultCritical || severity == inspection.ResultWarning || severity == inspection.ResultReminder) && title != "" && len([]rune(title)) <= 500 {
				alerts = append(alerts, inspection.AlertInput{Severity: severity, Title: title})
			}
		}
		report = report[:start] + report[end+3:]
	}
	return alerts, strings.TrimSpace(report)
}
