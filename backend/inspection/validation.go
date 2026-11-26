package inspection

import (
	"github.com/robfig/cron/v3"
	"strings"
	"time"
)

func normalizeTask(input Task) (Task, error) {
	input.ID, input.ScopeID, input.Name = strings.TrimSpace(input.ID), strings.TrimSpace(input.ScopeID), strings.TrimSpace(input.Name)
	input.Cron, input.Timezone, input.Status = strings.TrimSpace(input.Cron), strings.TrimSpace(input.Timezone), strings.TrimSpace(input.Status)
	input.ExpertID, input.ExpertGroupID = strings.TrimSpace(input.ExpertID), strings.TrimSpace(input.ExpertGroupID)
	if input.ExpertID != "" && input.ExpertGroupID != "" {
		return Task{}, invalid("expert_id and expert_group_id are mutually exclusive")
	}
	if input.ScopeID == "" || input.Name == "" || len([]rune(input.Name)) > 200 {
		return Task{}, invalid("task scope_id and name are required; name must not exceed 200 characters")
	}
	if input.Status == "" {
		input.Status = TaskActive
	}
	if input.Timezone == "" {
		input.Timezone = "UTC"
	}
	if input.Status != TaskDraft && input.Cron == "" {
		return Task{}, invalid("task cron and timezone are required")
	}
	if input.Cron != "" {
		if _, err := cron.ParseStandard(input.Cron); err != nil {
			return Task{}, invalid("task cron is invalid")
		}
	}
	if _, err := time.LoadLocation(input.Timezone); err != nil {
		return Task{}, invalid("task timezone is invalid")
	}
	if input.Status != TaskActive && input.Status != TaskDisabled && input.Status != TaskDraft {
		return Task{}, invalid("task status must be draft, active or disabled")
	}
	input.TargetResourceIDs = distinctIDs(input.TargetResourceIDs)
	if input.TargetLabels == nil {
		input.TargetLabels = map[string]string{}
	}
	input.TargetApplicationIDs = distinctIDs(input.TargetApplicationIDs)
	if input.Status != TaskDraft && len(input.TargetResourceIDs) == 0 && len(input.TargetApplicationIDs) == 0 && len(input.TargetLabels) == 0 {
		return Task{}, invalid("task requires resource, application or label targets")
	}
	input.Description = strings.TrimSpace(input.Description)
	input.SkillID = strings.TrimSpace(input.SkillID)
	input.NotificationMode = strings.TrimSpace(input.NotificationMode)
	input.NotificationChannelIDs = distinctIDs(input.NotificationChannelIDs)
	if len([]rune(input.Description)) > 20000 {
		return Task{}, invalid("task description must not exceed 20000 characters")
	}
	if input.Status != TaskDraft && input.Description == "" && input.SkillID == "" && input.ExpertID == "" && input.ExpertGroupID == "" {
		return Task{}, invalid("task requires a description, skill, expert or expert group")
	}
	if input.Timeout <= 0 || input.Timeout > time.Hour {
		return Task{}, invalid("task timeout must be between 1 second and 1 hour")
	}
	input.TimeoutSeconds = int(input.Timeout / time.Second)
	if input.Retries < 0 || input.Retries > 10 || input.MaxToolCalls < 1 || input.MaxToolCalls > 100 || input.MaxTokens < 1 || input.MaxTokens > 200000 {
		return Task{}, invalid("task retries or budget is out of range")
	}
	if input.NotificationMode == "" {
		input.NotificationMode = NotifyNone
	}
	if input.NotificationMode != NotifyNone && input.NotificationMode != NotifyAlways && input.NotificationMode != NotifyByInstruction {
		return Task{}, invalid("task notification mode is invalid")
	}
	if input.Status != TaskDraft && input.NotificationMode != NotifyNone && len(input.NotificationChannelIDs) == 0 {
		return Task{}, invalid("notifying tasks require at least one channel")
	}
	return input, nil
}
