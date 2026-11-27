//go:build integration

package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBundleUploadLockRejectsConcurrentSessions(t *testing.T) {
	databaseURL := os.Getenv("OPSK_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("OPSK_TEST_DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	service := NewServiceWithStorage(StorageConfig{Postgres: pool}, 1, nil)
	release, err := service.LockBundleUpload(context.Background(), "repository-lock-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.LockBundleUpload(context.Background(), "repository-lock-test"); !errors.Is(err, ErrBundleUploadInProgress) {
		t.Fatalf("second lock error = %v, want ErrBundleUploadInProgress", err)
	}
	release()
	release, err = service.LockBundleUpload(context.Background(), "repository-lock-test")
	if err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	release()
}
