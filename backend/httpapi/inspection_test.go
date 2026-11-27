package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"opsseek/backend/authorization"
	"opsseek/backend/inspection"
)

type stubInspectionHTTPService struct {
	createCalls int
	created     inspection.Task
}

func (s *stubInspectionHTTPService) CreateTask(_ context.Context, task inspection.Task, _ string) (inspection.Task, error) {
	s.createCalls++
	s.created = task
	return task, nil
}
func (*stubInspectionHTTPService) ListTasks(context.Context, string) ([]inspection.Task, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) StartManualRun(context.Context, string, string, time.Time) (string, error) {
	return "", nil
}
func (*stubInspectionHTTPService) ListRuns(context.Context, string, int) ([]inspection.Run, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) ListAlerts(context.Context, string, int) ([]inspection.Alert, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) Summary(context.Context, string) (inspection.Summary, error) {
	return inspection.Summary{}, nil
}
func (*stubInspectionHTTPService) ListChannels(context.Context, string) ([]inspection.NotificationChannel, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) SetTaskStatus(context.Context, string, string, string) error {
	return nil
}

func TestInspectionRejectsExplicitSelectionWithoutUsePermission(t *testing.T) {
	for _, test := range []struct{ name, body string }{
		{"skill", `{"scope_id":"scope-1","name":"health","description":"检查状态","cron":"0 * * * *","timezone":"UTC","skill_id":"skill-1"}`},
		{"expert", `{"scope_id":"scope-1","name":"health","description":"检查状态","cron":"0 * * * *","timezone":"UTC","expert_id":"expert-1"}`},
		{"expert group", `{"scope_id":"scope-1","name":"health","description":"检查状态","cron":"0 * * * *","timezone":"UTC","expert_group_id":"group-1"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &stubInspectionHTTPService{}
			handler := inspectionHandler{service: service, authorization: selectiveUseAuthorization{allowed: map[authorization.Permission]bool{}}}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/inspection-tasks", strings.NewReader(test.body)).WithContext(context.WithValue(context.Background(), authenticatedUserContextKey{}, testDiagnosisHTTPUser))
			response := httptest.NewRecorder()
			handler.createTask(response, request)
			if response.Code != http.StatusForbidden || service.createCalls != 0 {
				t.Fatalf("response=%d createCalls=%d body=%s", response.Code, service.createCalls, response.Body.String())
			}
		})
	}
}

func TestInspectionTaskPassesScopeTargets(t *testing.T) {
	service := &stubInspectionHTTPService{}
	handler := inspectionHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/inspection-tasks", strings.NewReader(`{"scope_id":"scope-1","name":"health","description":"检查状态","cron":"0 * * * *","timezone":"UTC","target_scope_ids":["team-1","project-1"]}`))
	request = request.WithContext(context.WithValue(request.Context(), authenticatedUserContextKey{}, testDiagnosisHTTPUser))
	response := httptest.NewRecorder()

	handler.createTask(response, request)

	if response.Code != http.StatusCreated || len(service.created.TargetScopeIDs) != 2 || service.created.TargetScopeIDs[0] != "team-1" {
		t.Fatalf("response=%d task=%#v body=%s", response.Code, service.created, response.Body.String())
	}
}
