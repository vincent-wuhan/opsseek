package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeProviderConfigRemovesDeprecatedImageTag(t *testing.T) {
	config := ProviderConfig{Models: []ProviderModel{{
		Tags:         []string{"text", "image", "vision"},
		Capabilities: []string{"image"},
	}}}

	normalizeProviderConfig(&config)
	model := config.Models[0]
	if got := model.Tags; len(got) != 2 || got[0] != "text" || got[1] != "vision" {
		t.Fatalf("normalized model tags = %#v, want text and vision", got)
	}
	if got := model.Capabilities; len(got) != 2 || got[0] != "text" || got[1] != "vision" {
		t.Fatalf("normalized model capabilities = %#v, want text and vision", got)
	}
	for _, tag := range ModelTags {
		if tag == "image" {
			t.Fatal("deprecated image tag is still accepted")
		}
	}
}

type embeddingProviderStub struct{ provider Provider }

func (s embeddingProviderStub) GetProvider(context.Context, string) (Provider, error) {
	return s.provider, nil
}
func (embeddingProviderStub) ListProviders(context.Context, string) ([]Provider, error) {
	return nil, nil
}
func (embeddingProviderStub) RevealProviderSecret(context.Context, string) ([]byte, error) {
	return []byte(`{"token":"embedding-secret"}`), nil
}

type embeddingStoreStub struct{}

func (embeddingStoreStub) SetBinding(context.Context, ScopeProviderBinding, string) (ScopeProviderBinding, error) {
	return ScopeProviderBinding{}, nil
}
func (embeddingStoreStub) RemoveBinding(context.Context, string, Purpose) error { return nil }
func (embeddingStoreStub) ListBindings(context.Context, string) ([]ScopeProviderBinding, error) {
	return nil, nil
}
func (embeddingStoreStub) ResolveBinding(context.Context, string, Purpose) (ScopeProviderBinding, error) {
	return ScopeProviderBinding{}, nil
}

func TestEmbedUsesAuthorizedModelAndRestoresResponseOrder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" || r.Header.Get("Authorization") != "Bearer embedding-secret" {
			t.Errorf("embedding request path/header = %s/%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var body struct {
			Model      string   `json:"model"`
			Input      []string `json:"input"`
			Dimensions int      `json:"dimensions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode embedding request: %v", err)
		}
		if body.Model != "embed-test" || body.Dimensions != embeddingDimensions || len(body.Input) != 2 {
			t.Errorf("embedding request body = %+v", body)
		}
		vector := make([]float32, embeddingDimensions)
		vector[0] = 1
		other := make([]float32, embeddingDimensions)
		other[1] = 1
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{
			map[string]any{"index": 1, "embedding": other},
			map[string]any{"index": 0, "embedding": vector},
		}})
	}))
	defer server.Close()
	provider := Provider{
		ID: "provider-1", ScopeID: "team-1", Name: "Embedding", Status: "active",
		Config: ProviderConfig{
			ProviderType: "openai_compatible", BaseURL: server.URL, Enabled: true, DefaultModel: "embed-test",
			Models: []ProviderModel{{Name: "embed-test", ContextWindowTokens: 2048, Capabilities: []string{"embedding"}, Enabled: true, Status: "active"}},
		},
	}
	service := NewService(embeddingStoreStub{}, embeddingProviderStub{provider: provider})
	result, err := service.Embed(context.Background(), "team-1", "provider-1", "embed-test", []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 || result[0][0] != 1 || result[1][1] != 1 {
		t.Fatalf("embedding response order = (%v,%v), want indices 0 then 1", result[0][0], result[1][1])
	}
	provider.Config.Models[0].Capabilities = []string{"text"}
	service = NewService(embeddingStoreStub{}, embeddingProviderStub{provider: provider})
	if _, err := service.Embed(context.Background(), "team-1", "provider-1", "embed-test", []string{"first"}); err == nil {
		t.Fatal("model without embedding capability was accepted")
	}
}
