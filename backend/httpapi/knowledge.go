package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"opsseek/backend/authorization"
	"opsseek/backend/engine"
)

type knowledgeHandler struct{ retriever engine.KnowledgeRetriever }

type knowledgeIndexManager interface {
	IndexState(context.Context, string) (engine.KnowledgeIndexState, error)
	RequestIndex(context.Context, string) (engine.KnowledgeIndexState, error)
}

type knowledgeSearchRequest struct {
	Query    string            `json:"query"`
	TopK     int               `json:"top_k,omitempty"`
	Metadata map[string]string `json:"metadata_filters,omitempty"`
}

func registerKnowledgeRoutes(router chi.Router, retriever engine.KnowledgeRetriever, manager knowledgeIndexManager, requirePermission func(authorization.Permission) func(http.Handler) http.Handler) {
	if retriever == nil || requirePermission == nil {
		return
	}
	router.With(requirePermission(authorization.ResourceUse)).Post("/knowledge-bases/{knowledgeBaseID}/search", knowledgeHandler{retriever: retriever}.search)
	if manager == nil {
		return
	}
	handler := knowledgeIndexHandler{manager: manager}
	router.With(requirePermission(authorization.ResourceUse)).Get("/knowledge-bases/{knowledgeBaseID}/index", handler.state)
	router.With(requirePermission(authorization.ResourceUpdate)).Post("/knowledge-bases/{knowledgeBaseID}/index", handler.rebuild)
}

type knowledgeIndexHandler struct{ manager knowledgeIndexManager }

func (h knowledgeIndexHandler) state(w http.ResponseWriter, r *http.Request) {
	state, err := h.manager.IndexState(r.Context(), chi.URLParam(r, "knowledgeBaseID"))
	if err != nil {
		writeKnowledgeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h knowledgeIndexHandler) rebuild(w http.ResponseWriter, r *http.Request) {
	state, err := h.manager.RequestIndex(r.Context(), chi.URLParam(r, "knowledgeBaseID"))
	if err != nil {
		writeKnowledgeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, state)
}

func (h knowledgeHandler) search(w http.ResponseWriter, r *http.Request) {
	var body knowledgeSearchRequest
	if !decodeRequest(w, r, &body) {
		return
	}
	query := engine.KnowledgeQuery{
		KnowledgeBaseIDs: []string{chi.URLParam(r, "knowledgeBaseID")}, Query: strings.TrimSpace(body.Query), TopK: body.TopK, MetadataFilters: body.Metadata,
	}
	if err := query.Validate(); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	result, err := h.retriever.Retrieve(r.Context(), query)
	if err != nil {
		writeKnowledgeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeKnowledgeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, authorization.ErrForbidden) {
		writeError(w, r, http.StatusForbidden, "forbidden", "You do not have permission for this knowledge base")
		return
	}
	writeError(w, r, http.StatusInternalServerError, "internal_error", "Knowledge index operation failed")
}
