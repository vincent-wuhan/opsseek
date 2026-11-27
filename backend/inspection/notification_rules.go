package inspection

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"text/template"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *store) CreateNotificationRule(ctx context.Context, input NotificationRule) (NotificationRule, error) {
	return s.saveNotificationRule(ctx, input, false)
}

func (s *store) UpdateNotificationRule(ctx context.Context, input NotificationRule) (NotificationRule, error) {
	return s.saveNotificationRule(ctx, input, true)
}

func (s *store) saveNotificationRule(ctx context.Context, input NotificationRule, update bool) (NotificationRule, error) {
	conditions, err := json.Marshal(input.Conditions)
	if err != nil {
		return NotificationRule{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return NotificationRule{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	if update {
		err = tx.QueryRow(ctx, `UPDATE inspection_notification_rules SET name=$3,status=$4,conditions=$5::jsonb,condition_match=$6,active_start=$7,active_end=$8,timezone=$9,priority=$10,subject_template=$11,body_template=$12,updated_at=now() WHERE id=$1::uuid AND scope_id=$2::uuid AND deleted_at IS NULL RETURNING id::text`, input.ID, input.ScopeID, input.Name, input.Status, conditions, input.ConditionMatch, input.ActiveStart, input.ActiveEnd, input.Timezone, input.Priority, input.SubjectTemplate, input.BodyTemplate).Scan(&id)
	} else {
		err = tx.QueryRow(ctx, `INSERT INTO inspection_notification_rules(scope_id,name,status,conditions,condition_match,active_start,active_end,timezone,priority,subject_template,body_template) VALUES($1::uuid,$2,$3,$4::jsonb,$5,$6,$7,$8,$9,$10,$11) RETURNING id::text`, input.ScopeID, input.Name, input.Status, conditions, input.ConditionMatch, input.ActiveStart, input.ActiveEnd, input.Timezone, input.Priority, input.SubjectTemplate, input.BodyTemplate).Scan(&id)
	}
	if err != nil {
		return NotificationRule{}, mapError(err)
	}
	if update {
		if _, err = tx.Exec(ctx, `DELETE FROM inspection_notification_rule_channels WHERE rule_id=$1::uuid`, id); err != nil {
			return NotificationRule{}, err
		}
	}
	for _, channelID := range input.ChannelIDs {
		if _, err = tx.Exec(ctx, `INSERT INTO inspection_notification_rule_channels(rule_id,channel_id) VALUES($1::uuid,$2::uuid)`, id, channelID); err != nil {
			return NotificationRule{}, mapError(err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return NotificationRule{}, err
	}
	input.ID = id
	return input, nil
}

func (s *store) ListNotificationRules(ctx context.Context, scopeID string) ([]NotificationRule, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text,scope_id::text,name,status,conditions,condition_match,active_start,active_end,timezone,priority,subject_template,body_template FROM inspection_notification_rules WHERE scope_id=$1::uuid AND deleted_at IS NULL ORDER BY priority DESC,created_at,id`, scopeID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	items := []NotificationRule{}
	for rows.Next() {
		item, err := scanNotificationRule(rows)
		if err != nil {
			return nil, err
		}
		if err = s.pool.QueryRow(ctx, `SELECT COALESCE(array_agg(channel_id::text ORDER BY channel_id::text),'{}') FROM inspection_notification_rule_channels WHERE rule_id=$1::uuid`, item.ID).Scan(&item.ChannelIDs); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *store) DeleteNotificationRule(ctx context.Context, id, scopeID string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE inspection_notification_rules SET status='disabled',deleted_at=now(),updated_at=now() WHERE id=$1::uuid AND scope_id=$2::uuid AND deleted_at IS NULL`, id, scopeID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

type notificationRuleScanner interface{ Scan(...any) error }

func scanNotificationRule(row notificationRuleScanner) (NotificationRule, error) {
	var item NotificationRule
	var conditions []byte
	if err := row.Scan(&item.ID, &item.ScopeID, &item.Name, &item.Status, &conditions, &item.ConditionMatch, &item.ActiveStart, &item.ActiveEnd, &item.Timezone, &item.Priority, &item.SubjectTemplate, &item.BodyTemplate); err != nil {
		return NotificationRule{}, err
	}
	if err := json.Unmarshal(conditions, &item.Conditions); err != nil {
		return NotificationRule{}, err
	}
	return item, nil
}

func (s *store) matchNotificationRule(ctx context.Context, tx pgx.Tx, task Task, level string) (NotificationRule, []string, string, error) {
	rows, err := tx.Query(ctx, `WITH RECURSIVE ancestors(scope_id,distance) AS (
		SELECT $1::uuid,0
		UNION ALL SELECT scope.parent_scope_id,ancestors.distance+1 FROM scopes scope JOIN ancestors ON scope.id=ancestors.scope_id WHERE scope.parent_scope_id IS NOT NULL
	) SELECT rule.id::text,rule.scope_id::text,rule.name,rule.status,rule.conditions,rule.condition_match,rule.active_start,rule.active_end,rule.timezone,rule.priority,rule.subject_template,rule.body_template,task_scope.scope_type,ancestors.distance
	FROM inspection_notification_rules rule JOIN ancestors ON ancestors.scope_id=rule.scope_id JOIN scopes task_scope ON task_scope.id=$1::uuid
	WHERE rule.status='active' AND rule.deleted_at IS NULL
	AND EXISTS (SELECT 1 FROM inspection_notification_rule_channels route JOIN notification_channels channel ON channel.id=route.channel_id WHERE route.rule_id=rule.id AND channel.status='active' AND channel.deleted_at IS NULL AND (channel.scope_id=$1::uuid OR (channel.share_with_children AND resource_scope_contains(channel.scope_id,$1::uuid))))
	ORDER BY jsonb_array_length(rule.conditions) DESC,ancestors.distance ASC,rule.priority DESC,rule.created_at,rule.id`, task.ScopeID)
	if err != nil {
		return NotificationRule{}, nil, "", mapError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var item NotificationRule
		var conditions []byte
		var scopeType string
		var distance int
		if err = rows.Scan(&item.ID, &item.ScopeID, &item.Name, &item.Status, &conditions, &item.ConditionMatch, &item.ActiveStart, &item.ActiveEnd, &item.Timezone, &item.Priority, &item.SubjectTemplate, &item.BodyTemplate, &scopeType, &distance); err != nil {
			return NotificationRule{}, nil, "", err
		}
		if err = json.Unmarshal(conditions, &item.Conditions); err != nil {
			return NotificationRule{}, nil, "", err
		}
		if !ruleIsActiveAt(item, time.Now()) || !ruleMatches(item, task, level, scopeType) {
			continue
		}
		channelRows, queryErr := tx.Query(ctx, `SELECT route.channel_id::text FROM inspection_notification_rule_channels route JOIN notification_channels channel ON channel.id=route.channel_id WHERE route.rule_id=$1::uuid AND channel.status='active' AND channel.deleted_at IS NULL AND (channel.scope_id=$2::uuid OR (channel.share_with_children AND resource_scope_contains(channel.scope_id,$2::uuid))) ORDER BY route.channel_id`, item.ID, task.ScopeID)
		if queryErr != nil {
			return NotificationRule{}, nil, "", mapError(queryErr)
		}
		for channelRows.Next() {
			var channelID string
			if err = channelRows.Scan(&channelID); err != nil {
				channelRows.Close()
				return NotificationRule{}, nil, "", err
			}
			item.ChannelIDs = append(item.ChannelIDs, channelID)
		}
		channelRows.Close()
		if err = channelRows.Err(); err != nil {
			return NotificationRule{}, nil, "", err
		}
		return item, item.ChannelIDs, scopeType, nil
	}
	return NotificationRule{}, nil, "", rows.Err()
}

func ruleMatches(rule NotificationRule, task Task, level, scopeType string) bool {
	if len(rule.Conditions) == 0 {
		return true
	}
	matched := rule.ConditionMatch == "all"
	for _, condition := range rule.Conditions {
		value := level
		switch condition.Field {
		case "scope_type":
			value = scopeType
		case "task_label":
			value = task.Labels[condition.LabelKey]
		}
		conditionMatched := conditionMatches(value, condition)
		if rule.ConditionMatch == "all" {
			matched = matched && conditionMatched
		} else {
			matched = matched || conditionMatched
		}
	}
	return matched
}

func conditionMatches(actual string, condition RuleCondition) bool {
	matches := func(expected string) bool {
		switch condition.Operator {
		case "equals":
			return actual == expected
		case "not_equals":
			return actual != expected
		case "contains":
			return strings.Contains(actual, expected)
		case "not_contains":
			return !strings.Contains(actual, expected)
		case "prefix":
			return strings.HasPrefix(actual, expected)
		case "suffix":
			return strings.HasSuffix(actual, expected)
		default:
			return false
		}
	}
	if condition.ValueMatch == "all" {
		for _, value := range condition.Values {
			if !matches(value) {
				return false
			}
		}
		return true
	}
	for _, value := range condition.Values {
		if matches(value) {
			return true
		}
	}
	return false
}

func ruleIsActiveAt(rule NotificationRule, now time.Time) bool {
	if rule.ActiveStart == "" {
		return true
	}
	location, err := time.LoadLocation(rule.Timezone)
	if err != nil {
		return false
	}
	now = now.In(location)
	current := now.Hour()*60 + now.Minute()
	parse := func(value string) int {
		parsed, _ := time.Parse("15:04", value)
		return parsed.Hour()*60 + parsed.Minute()
	}
	start, end := parse(rule.ActiveStart), parse(rule.ActiveEnd)
	if start < end {
		return current >= start && current < end
	}
	return current >= start || current < end
}

type notificationTemplateScope struct {
	ID   string
	Type string
}

type notificationTemplateResult struct {
	Level                 string
	LevelLabel            string
	NotificationRequested bool
	Reason                string
	Content               string
	Partial               bool
	ErrorCode             string
	ErrorMessage          string
	ToolCallCount         int
	TotalTokens           int64
}

type notificationTemplateData struct {
	Task    Task
	Scope   notificationTemplateScope
	Run     Run
	Result  notificationTemplateResult
	Targets []string
	Alerts  []AlertInput
}

func validateNotificationTemplate(name, value string) error {
	_, err := template.New(name).Option("missingkey=error").Parse(normalizeNotificationTemplateSyntax(value))
	return err
}

func renderNotificationTemplate(rule NotificationRule, task Task, run Run, scopeType string, targets []string, alerts []AlertInput) (string, string) {
	levelLabel := map[string]string{ResultNormal: "正常", ResultReminder: "提醒", ResultWarning: "警告", ResultCritical: "严重"}[run.ResultLevel]
	if levelLabel == "" {
		levelLabel = run.ResultLevel
	}
	data := notificationTemplateData{Task: task, Scope: notificationTemplateScope{ID: task.ScopeID, Type: scopeType}, Run: run, Result: notificationTemplateResult{Level: run.ResultLevel, LevelLabel: levelLabel, NotificationRequested: run.NotificationRequested, Reason: run.NotificationReason, Content: run.ReportMarkdown, Partial: run.Partial, ErrorCode: run.ErrorCode, ErrorMessage: run.ErrorMessage, ToolCallCount: run.ToolCallCount, TotalTokens: run.TotalTokens}, Targets: targets, Alerts: alerts}
	subject, subjectErr := executeNotificationTemplate("subject", rule.SubjectTemplate, data)
	message, messageErr := executeNotificationTemplate("body", rule.BodyTemplate, data)
	if subjectErr != nil || strings.TrimSpace(subject) == "" {
		subject = "OpsSeek 巡检 · " + task.Name + " · " + levelLabel
	}
	if messageErr != nil || strings.TrimSpace(message) == "" {
		message = notificationMessage(run, task)
	}
	return subject, message
}

func executeNotificationTemplate(name, value string, data notificationTemplateData) (string, error) {
	template, err := template.New(name).Option("missingkey=error").Parse(normalizeNotificationTemplateSyntax(value))
	if err != nil {
		return "", err
	}
	var output bytes.Buffer
	if err = template.Execute(&output, data); err != nil {
		return "", err
	}
	return output.String(), nil
}

func normalizeNotificationTemplateSyntax(value string) string {
	return strings.NewReplacer(
		"{{task.name}}", "{{ .Task.Name }}",
		"{{task.scope}}", "{{ .Scope.ID }}",
		"{{result.level}}", "{{ .Result.LevelLabel }}",
		"{{result.reason}}", "{{ .Result.Reason }}",
		"{{run.status}}", "{{ .Run.Status }}",
		"{{report}}", "{{ .Result.Content }}",
	).Replace(value)
}
