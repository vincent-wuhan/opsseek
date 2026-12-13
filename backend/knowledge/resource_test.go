package knowledge

import (
	"context"
	"errors"
	"testing"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/resource"
)

type resourceLookup map[string]resource.Resource

type sourceLookup map[string]resource.KnowledgeBaseSource

func (r sourceLookup) GetKnowledgeBaseSource(_ context.Context, id string) (resource.KnowledgeBaseSource, error) {
	item, ok := r[id]
	if !ok {
		return resource.KnowledgeBaseSource{}, resource.ErrNotFound
	}
	return item, nil
}

func (r resourceLookup) Get(_ context.Context, id string) (resource.Resource, error) {
	item, ok := r[id]
	if !ok {
		return resource.Resource{}, resource.ErrNotFound
	}
	return item, nil
}

func TestResourceRetrieverAuthorizesAllKnowledgeBasesBeforeSearch(t *testing.T) {
	resources := resourceLookup{}
	for _, id := range []string{"a", "b"} {
		resources[id] = resource.Resource{ID: id, ScopeID: "team", Kind: "KnowledgeBase", Status: "active", Config: map[string]any{
			"embedding_provider_id": "provider", "embedding_model": "model",
			"documents": []Document{{ID: "runbook", Title: "Incident", Content: "Verify database latency " + id}},
		}}
	}
	query := engine.KnowledgeQuery{ScopeID: "team", KnowledgeBaseIDs: []string{"a", "b"}, Query: "database latency"}
	retriever := ResourceRetriever{Resources: resources}
	limited := authorization.WithResourceUseFilter(t.Context(), authorization.ResourceFilter{ResourceIDs: []string{"a"}})
	if result, err := retriever.Retrieve(limited, query); !errors.Is(err, authorization.ErrForbidden) || len(result.Chunks) != 0 {
		t.Fatalf("partly unauthorized search = %+v, %v", result, err)
	}
	allowed := authorization.WithResourceUseFilter(t.Context(), authorization.ResourceFilter{ScopeIDs: []string{"team"}})
	result, err := retriever.Retrieve(allowed, query)
	if err == nil || errors.Is(err, authorization.ErrForbidden) || len(result.Chunks) != 0 {
		t.Fatalf("search without persistent index service = %+v, %v", result, err)
	}
}

func TestResourceRetrieverReadsPersistedSourceMetadataWithoutLoadingDocuments(t *testing.T) {
	retriever := ResourceRetriever{
		Sources: sourceLookup{"kb": {ID: "kb", ScopeID: "team", Kind: "KnowledgeBase", Status: "active", SourceHash: "hash", EmbeddingProviderID: "provider", EmbeddingModel: "model", DocumentCount: 42}},
	}
	filter := authorization.ResourceFilter{ScopeIDs: []string{"team"}}
	item, err := retriever.readKnowledgeBaseSource(t.Context(), filter, "kb")
	if err != nil {
		t.Fatal(err)
	}
	if item.SourceHash != "hash" || item.DocumentCount != 42 || item.EmbeddingProviderID != "provider" {
		t.Fatalf("source metadata = %+v", item)
	}
}
