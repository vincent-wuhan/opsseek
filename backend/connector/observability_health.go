package connector

import (
	"context"
	"net/http"
)

// observabilityHealthAdapter keeps resources that currently expose only a
// health probe on the same bounded HTTP connector path as other observability
// resources. Query capabilities are added only with real native adapters.
type observabilityHealthAdapter struct {
	kind       string
	executor   *httpExecutor
	healthPath string
}

func newObservabilityHealthAdapter(kind, healthPath string, target Target, client *http.Client, limits Limits) (Adapter, error) {
	executor, err := newHTTPExecutor(target, client, limits.MaxResponseBytes, limits.Timeout)
	if err != nil {
		return nil, err
	}
	return &observabilityHealthAdapter{kind: kind, executor: executor, healthPath: healthPath}, nil
}

func (a *observabilityHealthAdapter) Kind() string { return a.kind }

func (*observabilityHealthAdapter) Capabilities() []Capability { return nil }

func (a *observabilityHealthAdapter) Test(ctx context.Context) error {
	_, err := a.executor.get(ctx, "test "+a.kind+" connection", a.healthPath, nil)
	return err
}
