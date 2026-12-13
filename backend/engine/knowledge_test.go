package engine

import (
	"context"
	"testing"
)

func TestKnowledgeQueryValidation(t *testing.T) {
	if err := (KnowledgeQuery{ScopeID: "scope-1", KnowledgeBaseIDs: []string{"kb-1"}, Query: "latency", TopK: 5}).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, query := range []KnowledgeQuery{{Query: "latency"}, {ScopeID: "scope-1"}, {ScopeID: "scope-1", Query: "latency", TopK: 101}} {
		if err := query.Validate(); err == nil {
			t.Fatalf("invalid query accepted: %#v", query)
		}
	}
}

func TestRetrievalResultNormalize(t *testing.T) {
	result := (RetrievalResult{}).Normalize()
	if result.RetrievedAt.IsZero() || result.Chunks == nil || result.Citations == nil {
		t.Fatalf("result was not normalized: %#v", result)
	}
}

func TestKnowledgeRetrievalEventsUseTheirOwnActivityType(t *testing.T) {
	if got := activityEventType("expert-knowledge", "tool.completed"); got != "knowledge.completed" {
		t.Fatalf("knowledge activity event = %q", got)
	}
	if got := activityEventType("resource", "tool.completed"); got != "tool.completed" {
		t.Fatalf("resource activity event = %q", got)
	}
}

func TestKnowledgeToolPersistsEachChunkAsUntrustedEvidence(t *testing.T) {
	var observations []ToolObservation
	tool := knowledgeSearchTool(KnowledgeRetrieverFunc(func(context.Context, KnowledgeQuery) (RetrievalResult, error) {
		return RetrievalResult{Chunks: []KnowledgeChunk{{ID: "chunk-1", KnowledgeBaseID: "kb-1", DocumentID: "doc-1", Content: "restart procedure", Score: .9, SourceURI: "runbook://one", Untrusted: true}}, Citations: []KnowledgeCitation{{ChunkID: "chunk-1", SourceURI: "runbook://one", Start: 10, End: 27, Score: .9}}}, nil
	}), "scope-1", "execution-1", []string{"kb-1"}, func(_ context.Context, observation ToolObservation) (string, error) {
		observations = append(observations, observation)
		return "evidence-1", nil
	})
	result, err := tool.Invoke(context.Background(), map[string]any{"knowledge_base_ids": []any{"kb-1"}, "query": "restart"})
	if err != nil || len(observations) != 1 {
		t.Fatalf("Invoke() = %#v, %v; observations=%d", result, err, len(observations))
	}
	if observations[0].Type != "knowledge" || observations[0].KnowledgeBaseID != "kb-1" || observations[0].DocumentID != "doc-1" || observations[0].PositionStart != 10 || observations[0].PositionEnd != 27 || !observations[0].Result.Untrusted {
		t.Fatalf("persisted observation = %#v", observations[0])
	}
	output := result.Output.(RetrievalResult)
	if output.Chunks[0].EvidenceID != "evidence-1" {
		t.Fatalf("chunk evidence ID = %q", output.Chunks[0].EvidenceID)
	}
}
