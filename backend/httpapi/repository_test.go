package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	repositorysvc "opsseek/backend/repository"
	repositorytool "opsseek/backend/tool/repository"
)

type repositoryUploadStub struct {
	lockErr      error
	uploadCalled bool
}

func (s *repositoryUploadStub) LockBundleUpload(context.Context, string) (func(), error) {
	return func() {}, s.lockErr
}

func (s *repositoryUploadStub) UploadBundle(context.Context, string, io.Reader, int64) (repositorysvc.UploadResult, error) {
	s.uploadCalled = true
	return repositorysvc.UploadResult{}, nil
}

func (*repositoryUploadStub) Preview(context.Context, string) (repositorysvc.PreviewResult, error) {
	return repositorysvc.PreviewResult{}, nil
}

func (*repositoryUploadStub) PreviewRevision(context.Context, string, string, string) (repositorysvc.PreviewResult, error) {
	return repositorysvc.PreviewResult{}, nil
}

func (*repositoryUploadStub) PreviewDraft(context.Context, string, string, string, string, string, string) (repositorysvc.PreviewResult, error) {
	return repositorysvc.PreviewResult{}, nil
}

func (*repositoryUploadStub) Revisions(context.Context, string) ([]repositorytool.BranchRevisions, error) {
	return nil, nil
}

func (*repositoryUploadStub) RevisionsDraft(context.Context, string, string, string, string) ([]repositorytool.BranchRevisions, error) {
	return nil, nil
}

func TestBundleUploadRejectsConcurrentUploadBeforeReadingMultipart(t *testing.T) {
	service := &repositoryUploadStub{lockErr: repositorysvc.ErrBundleUploadInProgress}
	router := chi.NewRouter()
	registerRepositoryRoutes(router, service, nil, 1<<20)
	request := httptest.NewRequest(http.MethodPost, "/resources/repository-id/bundle", nil)
	request.Header.Set("Content-Type", "multipart/form-data; boundary=missing")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("POST bundle response = %d, want %d", response.Code, http.StatusConflict)
	}
	if service.uploadCalled {
		t.Fatal("concurrent upload reached UploadBundle")
	}
	if !errors.Is(service.lockErr, repositorysvc.ErrBundleUploadInProgress) || !strings.Contains(response.Body.String(), "bundle_upload_in_progress") {
		t.Fatalf("concurrent upload response = %s", response.Body.String())
	}
}
