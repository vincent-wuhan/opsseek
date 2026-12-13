package knowledge

import (
	"context"
	"strings"
	"testing"
	"time"

	"opsseek/backend/engine"
)

var evaluationDocuments = []Document{
	{ID: "bad-similarity", Title: "Redis 命令响应", Content: "正常运行时记录命令响应时间。", Metadata: map[string]any{"env": "prod"}},
	{ID: "postgres", Title: "PostgreSQL 连接池耗尽", Content: strings.Repeat("背景资料与部署版本。", 250) + "\n连接池耗尽时，检查等待队列与空闲连接数。", SourceURI: "runbook://postgres"},
	{ID: "redis", Title: "Redis 内存淘汰", Content: "核对 maxmemory 与内存淘汰策略，再读取 evicted_keys。", SourceURI: "runbook://redis", Metadata: map[string]any{"env": "prod"}},
	{ID: "redis-dev", Title: "Redis 内存淘汰", Content: "Redis 内存淘汰 Redis 内存淘汰仅用于开发演练。", Metadata: map[string]any{"env": "dev"}},
	{ID: "deploy", Title: "Deployment rollout", Content: "Inspect rollout status and unavailable replicas before rollback.", SourceURI: "runbook://deploy"},
}

func TestRetrievalEvaluation(t *testing.T) {
	type example struct {
		query, expected string
		filters         map[string]string
	}
	cases := []example{
		{"连接池耗尽等待队列", "postgres", nil},
		{"Redis 内存淘汰", "redis", map[string]string{"env": "prod"}},
		{"Deployment unavailable replicas", "deploy", nil},
	}
	documentSets := make([]sourceDocument, 0, len(evaluationDocuments))
	for _, doc := range evaluationDocuments {
		documentSets = append(documentSets, chunkDocuments("runbooks", []Document{doc})...)
	}
	strategies := []struct {
		name  string
		score keywordScore
	}{
		{"content-only", func(_, body string, terms []string) float64 {
			var count float64
			for _, term := range terms {
				count += float64(strings.Count(body, term))
			}
			return count
		}},
		{"weighted-keyword", weightedKeywordScore},
	}
	for _, strategy := range strategies {
		t.Run(strategy.name, func(t *testing.T) {
			start := time.Now()
			var hits int
			var reciprocalRank float64
			for _, item := range cases {
				query := engine.KnowledgeQuery{ScopeID: "scope", KnowledgeBaseIDs: []string{"runbooks"}, Query: item.query, MetadataFilters: item.filters, TopK: 3}
				result, err := search(t.Context(), query, documentSets, strategy.score)
				if err != nil {
					t.Fatal(err)
				}
				if err := result.Validate(query); err != nil {
					t.Fatal(err)
				}
				found := false
				for i, chunk := range result.Chunks {
					citation := result.Citations[i]
					for _, doc := range evaluationDocuments {
						if doc.ID == chunk.DocumentID && (doc.Content[citation.Start:citation.End] != chunk.Content || doc.SourceURI != citation.SourceURI) {
							t.Fatalf("citation does not match source document: %+v", citation)
						}
					}
					if !matchesKnowledgeMetadata(chunk.Metadata, item.filters) {
						t.Fatalf("filtered document returned: %s", chunk.DocumentID)
					}
					if chunk.DocumentID == item.expected && !found {
						hits++
						reciprocalRank += 1 / float64(i+1)
						found = true
					}
				}
			}
			recall, mrr := float64(hits)/float64(len(cases)), reciprocalRank/float64(len(cases))
			t.Logf("recall@3=%.2f MRR@3=%.2f elapsed=%s provider_calls=0", recall, mrr, time.Since(start))
			if strategy.name == "weighted-keyword" && (hits != len(cases) || mrr < 0.8) {
				t.Fatalf("retrieval quality fell below evaluation threshold")
			}
		})
	}
}

func BenchmarkKeywordRetrieval(b *testing.B) {
	documents := make([]sourceDocument, 0, len(evaluationDocuments))
	for _, doc := range evaluationDocuments {
		documents = append(documents, chunkDocuments("runbooks", []Document{doc})...)
	}
	for b.Loop() {
		_, err := search(context.Background(), engine.KnowledgeQuery{ScopeID: "scope", KnowledgeBaseIDs: []string{"runbooks"}, Query: "连接池耗尽等待队列", TopK: 3}, documents, weightedKeywordScore)
		if err != nil {
			b.Fatal(err)
		}
	}
}
