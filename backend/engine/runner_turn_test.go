package engine

import (
	"testing"

	"google.golang.org/genai"
)

func TestModelTurnStateResetsAndKeepsStreamedTextCanonical(t *testing.T) {
	var turn modelTurnState
	turn.begin()
	turn.addText("live answer", true, false, func(Event) error { return nil })
	turn.addText("aggregate answer", false, false, nil)
	if got := turn.output(true); got != "live answer" {
		t.Fatalf("streamed output = %q, want canonical live text", got)
	}
	if got := turn.output(false); got != "live answer" {
		t.Fatalf("non-streaming output = %q, want partial text", got)
	}

	turn.hasFunctionCall = true
	turn.toolNames = append(turn.toolNames, "inspect")
	turn.observeUsage(&genai.GenerateContentResponseUsageMetadata{TotalTokenCount: 20}, true)
	turn.observeUsage(&genai.GenerateContentResponseUsageMetadata{TotalTokenCount: 10}, true)
	if !turn.hasFunctionCall || len(turn.toolNames) != 1 || turn.usage.TotalTokenCount != 20 {
		t.Fatal("partial model turn state was not retained")
	}

	turn.begin()
	if !turn.open || turn.hasFunctionCall || len(turn.toolNames) != 0 || turn.usage != nil || turn.text.Len() != 0 || turn.partialText.Len() != 0 || turn.streamText.Len() != 0 {
		t.Fatal("new model turn retained state from the previous turn")
	}
}

func TestModelTurnStatePrefersFinalUsage(t *testing.T) {
	var turn modelTurnState
	turn.observeUsage(&genai.GenerateContentResponseUsageMetadata{TotalTokenCount: 32}, true)
	turn.observeUsage(&genai.GenerateContentResponseUsageMetadata{TotalTokenCount: 24}, false)
	turn.observeUsage(&genai.GenerateContentResponseUsageMetadata{TotalTokenCount: 40}, true)
	if turn.usage.TotalTokenCount != 24 || !turn.usageFinal {
		t.Fatalf("usage = %#v, final = %v; want final usage to win", turn.usage, turn.usageFinal)
	}
}
