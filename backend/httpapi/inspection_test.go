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

type stubInspectionHTTPService struct{ createCalls int }

func (s *stubInspectionHTTPService) CreatePolicy(_ context.Context, policy inspection.Policy, _ string) (inspection.Policy, error) {
	s.createCalls++
	return policy, nil
}
func (*stubInspectionHTTPService) ListPolicies(context.Context, string) ([]inspection.Policy, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) StartManualRun(context.Context, string, string, time.Time) (string, error) {
	return "", nil
}
func (*stubInspectionHTTPService) ListRuns(context.Context, string, int) ([]inspection.Run, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) ListFindings(context.Context, string, int) ([]inspection.Finding, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) CreateChannel(context.Context, inspection.NotificationChannel) (inspection.NotificationChannel, error) {
	return inspection.NotificationChannel{}, nil
}
func (*stubInspectionHTTPService) ListChannels(context.Context, string) ([]inspection.NotificationChannel, error) {
	return nil, nil
}
func (*stubInspectionHTTPService) SetPolicyStatus(context.Context, string, string, string) error {
	return nil
}

func TestInspectionRejectsExplicitSelectionWithoutUsePermission(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
	}{
		{name: "skill", body: `{"scope_id":"scope-1","name":"health","cron":"0 * * * *","timezone":"UTC","skill_id":"skill-1"}`},
		{name: "expert", body: `{"scope_id":"scope-1","name":"health","cron":"0 * * * *","timezone":"UTC","expert_id":"expert-1"}`},
		{name: "expert group", body: `{"scope_id":"scope-1","name":"health","cron":"0 * * * *","timezone":"UTC","expert_group_id":"group-1"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &stubInspectionHTTPService{}
			handler := inspectionHandler{service: service, authorization: selectiveUseAuthorization{allowed: map[authorization.Permission]bool{}}}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/inspection-policies", strings.NewReader(test.body))
			request = request.WithContext(context.WithValue(request.Context(), authenticatedUserContextKey{}, testDiagnosisHTTPUser))
			response := httptest.NewRecorder()

			handler.createPolicy(response, request)

			if response.Code != http.StatusForbidden || service.createCalls != 0 {
				t.Fatalf("response=%d createCalls=%d body=%s", response.Code, service.createCalls, response.Body.String())
			}
		})
	}
}
