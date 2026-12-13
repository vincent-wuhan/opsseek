package engine

import "testing"

func TestCoverageRequiresExplicitCompletionAndMatchingEvidence(t *testing.T) {
	coverage := newExecutionCoverage()
	coverage.add("one", "target_1")
	coverage.add("two", "target_2")
	coverage.observe(ToolObservation{ResourceID: "one", EvidenceID: "one-ok", ToolName: "read", CallSequence: 1, Status: StatusSucceeded})
	coverage.observe(ToolObservation{ResourceID: "two", EvidenceID: "two-ok", ToolName: "read", CallSequence: 2, Status: StatusSucceeded})
	coverage.observe(ToolObservation{ResourceID: "one", EvidenceID: "one-timeout", ToolName: "read", Arguments: map[string]any{"attachment": "other"}, CallSequence: 3, Status: StatusFailed})
	if coverage.snapshot(false)[0].Status != "failed" {
		t.Fatal("a tool call was mistaken for a completed target")
	}
	finish := coverage.finishTool(map[string]string{"target_1": "one", "target_2": "two"})
	args := map[string]any{"resource_ref": "target_1", "status": "complete", "evidence_ids": []any{"two-ok"}}
	if _, err := finish.Invoke(t.Context(), args); err == nil {
		t.Fatal("accepted evidence from a different target")
	}
	args["evidence_ids"] = []any{"one-ok"}
	if _, err := finish.Invoke(t.Context(), args); err == nil {
		t.Fatal("accepted completion despite an unresolved tool failure")
	}
	coverage.observe(ToolObservation{ResourceID: "one", EvidenceID: "one-retry", ToolName: "read", Arguments: map[string]any{"attachment": "other"}, CallSequence: 4, Status: StatusSucceeded})
	args["evidence_ids"] = []any{"one-ok", "one-retry"}
	if _, err := finish.Invoke(t.Context(), args); err != nil {
		t.Fatal(err)
	}
	if got := coverage.snapshot(false)[0]; got.Status != "succeeded" || len(got.EvidenceIDs) != 2 {
		t.Fatalf("unexpected coverage result: %+v", got)
	}
}
