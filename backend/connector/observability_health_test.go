package connector

import (
	"context"
	"net/http"
	"testing"

	"opsseek/backend/resource"
)

func TestObservabilityHealthAdaptersUseCanonicalHealthPaths(t *testing.T) {
	tests := []struct {
		kind string
		path string
	}{
		{kind: "Tempo", path: "/ready"},
		{kind: "Jaeger", path: "/"},
		{kind: "Skywalking", path: "/healthCheck"},
		{kind: "Alertmanager", path: "/-/ready"},
	}
	for _, test := range tests {
		t.Run(test.kind, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				if request.URL.Path != test.path {
					t.Fatalf("health path = %q, want %q", request.URL.Path, test.path)
				}
				return response(http.StatusOK, "ready"), nil
			})}
			adapter, err := newObservabilityHealthAdapter(test.kind, test.path, Target{Resource: resource.Resource{Config: map[string]any{"url": "https://example.test"}}}, client, DefaultLimits())
			if err != nil {
				t.Fatalf("newObservabilityHealthAdapter() error = %v", err)
			}
			if err := adapter.Test(context.Background()); err != nil {
				t.Fatalf("Test() error = %v", err)
			}
		})
	}
}
