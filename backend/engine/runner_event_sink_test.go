package engine

import (
	"context"
	"errors"
	"testing"
)

func TestInstrumentRunnerEventSinkSequencesEventsAndCountsActions(t *testing.T) {
	var events []Event
	sink, failure := instrumentRunnerEventSink(Request{ExecutionID: "exec-1"}, func(event Event) error {
		events = append(events, event)
		return nil
	}, func() {})
	if err := sink(Event{Type: "tool.requested", Payload: map[string]any{"call_sequence": 7}}); err != nil {
		t.Fatal(err)
	}
	if err := sink(Event{Type: "tool.completed"}); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Sequence != 1 || events[1].Sequence != 2 {
		t.Fatalf("event sequence = %#v", events)
	}
	if events[0].ExecutionID != "exec-1" || events[0].Payload["action_index"] != int64(1) || events[1].Payload["action_count"] != int64(1) {
		t.Fatalf("instrumented event payloads = %#v", events)
	}
	if failure.get() != nil {
		t.Fatalf("unexpected sink failure: %v", failure.get())
	}
}

func TestInstrumentRunnerEventSinkCancelsAndRetainsFirstFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	want := errors.New("sink unavailable")
	sink, failure := instrumentRunnerEventSink(Request{}, func(Event) error { return want }, cancel)
	if err := sink(Event{Type: "execution.started"}); !errors.Is(err, want) {
		t.Fatalf("sink error = %v, want %v", err, want)
	}
	if !errors.Is(ctx.Err(), context.Canceled) || !errors.Is(failure.get(), want) {
		t.Fatalf("context error = %v, stored failure = %v", ctx.Err(), failure.get())
	}
}
