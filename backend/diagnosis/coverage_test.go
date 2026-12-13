package diagnosis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"opsseek/backend/engine"
)

func TestCoverageBatchesSummarizeEvidenceAndRetainEveryFrozenTarget(t *testing.T) {
	var mu sync.Mutex
	assigned := make(map[string]bool)
	targets := make([]string, engine.TargetBatchSize+1)
	for i := range targets {
		targets[i] = fmt.Sprintf("resource-%d", i)
	}
	checked := targets[0]
	orchestrator := &Orchestrator{engine: fakeEngine{execute: func(_ context.Context, request engine.Request) (engine.Result, error) {
		mu.Lock()
		defer mu.Unlock()
		if request.ExecutionID == "diagnosis" {
			if len(assigned) != len(targets) || len(request.EvidenceReferences) != 1 ||
				request.EvidenceReferences[0].ID != "evidence-1" || request.Input["coverage_batches"] == nil {
				t.Fatalf("summary did not receive all batches and their evidence: %+v", request)
			}
			return engine.Result{Status: engine.StatusSucceeded, Output: "summary"}, nil
		}
		for _, id := range request.Context.ResourceIDs {
			if assigned[id] || !request.Context.RequireCoverage || len(request.Context.ResourceIDs) > engine.TargetBatchSize {
				t.Errorf("invalid batch assignment: %+v", request)
			}
			assigned[id] = true
		}
		if slices.Contains(request.Context.ResourceIDs, checked) {
			return engine.Result{
				Status: engine.StatusFailed, ErrorCode: "target_coverage_incomplete",
				TargetStates: []engine.TargetExecutionState{{ResourceID: checked, Status: "succeeded", EvidenceIDs: []string{"evidence-1"}}},
				Evidence:     []engine.EvidenceReference{{ID: "evidence-1", ResourceID: checked, Status: engine.StatusSucceeded}},
			}, nil
		}
		return engine.Result{Status: engine.StatusCancelled, ErrorCode: "timeout"}, context.DeadlineExceeded
	}}}
	result, err := orchestrator.executeCoverageBatches(t.Context(), engine.Request{
		ExecutionID: "diagnosis", Context: engine.ContextRequest{ResourceIDs: targets, RequireCoverage: true},
	})
	if err != nil || len(result.TargetStates) != len(targets) || result.TargetStates[0].Status != "succeeded" ||
		result.TargetStates[1].Status != "not_checked" || result.TargetStates[len(targets)-1].Status != "cancelled" {
		t.Fatalf("coverage result = %+v, %v", result, err)
	}
}

func TestCoverageBatchesForwardLifecycleEventsWithBatchIdentity(t *testing.T) {
	var mu sync.Mutex
	var events []engine.Event
	orchestrator := &Orchestrator{engine: fakeEngine{execute: func(_ context.Context, request engine.Request) (engine.Result, error) {
		if request.ExecutionID == "diagnosis" {
			return engine.Result{Status: engine.StatusSucceeded, Output: "summary"}, nil
		}
		for _, eventType := range []string{"execution.started", "tool.started", "execution.completed"} {
			if err := request.EventSink(engine.Event{ExecutionID: request.ExecutionID, Type: eventType}); err != nil {
				return engine.Result{}, err
			}
		}
		states := make([]engine.TargetExecutionState, 0, len(request.Context.ResourceIDs))
		for _, id := range request.Context.ResourceIDs {
			states = append(states, engine.TargetExecutionState{ResourceID: id, Status: "succeeded"})
		}
		return engine.Result{Status: engine.StatusSucceeded, TargetStates: states}, nil
	}}}
	targets := make([]string, engine.TargetBatchSize+1)
	for index := range targets {
		targets[index] = fmt.Sprintf("resource-%d", index)
	}
	_, err := orchestrator.executeCoverageBatches(t.Context(), engine.Request{
		ExecutionID: "diagnosis",
		Context:     engine.ContextRequest{ResourceIDs: targets, RequireCoverage: true},
		EventSink: func(event engine.Event) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, event)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("executeCoverageBatches() error = %v", err)
	}
	counts := map[string]int{}
	for _, event := range events {
		batch, ok := event.Payload["coverage_batch"].(int)
		if !ok || event.Payload["execution_id"] != fmt.Sprintf("diagnosis-batch-%d", batch) {
			t.Fatalf("event is missing batch identity: %+v", event)
		}
		counts[event.Type]++
	}
	for eventType, want := range map[string]int{
		"coverage.batch.started":   2,
		"tool.started":             2,
		"coverage.batch.completed": 2,
	} {
		if counts[eventType] != want {
			t.Errorf("%s event count = %d, want %d", eventType, counts[eventType], want)
		}
	}
}

func TestCoverageBatchesPreserveErrorsReturnedWithoutResultDetails(t *testing.T) {
	var summary []struct {
		Code  string `json:"error_code"`
		Error string `json:"error"`
	}
	orchestrator := &Orchestrator{engine: fakeEngine{execute: func(_ context.Context, request engine.Request) (engine.Result, error) {
		if request.ExecutionID == "diagnosis" {
			encoded, err := json.Marshal(request.Input["coverage_batches"])
			if err != nil {
				return engine.Result{}, err
			}
			if err := json.Unmarshal(encoded, &summary); err != nil {
				return engine.Result{}, err
			}
			return engine.Result{Status: engine.StatusSucceeded, Output: "summary"}, nil
		}
		return engine.Result{}, errors.New("backend transport failed")
	}}}
	result, err := orchestrator.executeCoverageBatches(t.Context(), engine.Request{
		ExecutionID: "diagnosis",
		Context:     engine.ContextRequest{ResourceIDs: []string{"resource-1"}, RequireCoverage: true},
	})
	if err != nil {
		t.Fatalf("executeCoverageBatches() error = %v", err)
	}
	if len(summary) != 1 || summary[0].Code != "engine" || summary[0].Error != "backend transport failed" {
		t.Fatalf("coverage error summary = %+v", summary)
	}
	if len(result.TargetStates) != 1 || result.TargetStates[0].Status != "not_checked" || result.TargetStates[0].ErrorCode != "engine" {
		t.Fatalf("target state did not preserve the batch failure: %+v", result.TargetStates)
	}
}
