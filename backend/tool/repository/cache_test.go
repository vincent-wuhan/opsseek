package repository

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"opsseek/backend/gitrepo"
)

func TestBundleCacheReusesExactVersionAndInvalidatesReplacement(t *testing.T) {
	cache := NewBundleCache(t.TempDir(), 4<<20)
	var populated int
	populate := func(repo string) error {
		populated++
		return gitrepo.Init(repo)
	}

	first, releaseFirst, err := cache.Materialize(context.Background(), "postgres\x00repository-1", "2026-11-27T00:00:00Z", populate)
	if err != nil {
		t.Fatal(err)
	}
	releaseFirst()
	second, releaseSecond, err := cache.Materialize(context.Background(), "postgres\x00repository-1", "2026-11-27T00:00:00Z", populate)
	if err != nil {
		t.Fatal(err)
	}
	releaseSecond()
	if populated != 1 || first != second {
		t.Fatalf("exact-version cache = populated %d, paths %q and %q; want one materialization and one path", populated, first, second)
	}

	replacement, releaseReplacement, err := cache.Materialize(context.Background(), "postgres\x00repository-1", "2026-11-27T00:01:00Z", populate)
	if err != nil {
		t.Fatal(err)
	}
	releaseReplacement()
	if populated != 2 || replacement == first {
		t.Fatalf("replacement cache = populated %d, path %q; want a distinct second materialization", populated, replacement)
	}
}

func TestBundleCacheEvictsOnlyUnreferencedEntries(t *testing.T) {
	cache := NewBundleCache(t.TempDir(), 600<<10)
	populate := func(repo string) error {
		if err := gitrepo.Init(repo); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(repo, "cache-payload"), make([]byte, 400<<10), 0600)
	}

	first, releaseFirst, err := cache.Materialize(context.Background(), "postgres\x00repository-1", "first", populate)
	if err != nil {
		t.Fatal(err)
	}
	if _, releaseSecond, err := cache.Materialize(context.Background(), "postgres\x00repository-2", "second", populate); err != nil {
		t.Fatal(err)
	} else {
		releaseSecond()
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("referenced entry was evicted: %v", err)
	}
	releaseFirst()

	if _, releaseThird, err := cache.Materialize(context.Background(), "postgres\x00repository-3", "third", populate); err != nil {
		t.Fatal(err)
	} else {
		releaseThird()
	}
	if _, _, ok := cache.Open("postgres\x00repository-1", "first"); ok {
		t.Fatal("released entry remained after capacity eviction")
	}
}

func TestBundleCacheSerializesSameVersionMaterialization(t *testing.T) {
	cache := NewBundleCache(t.TempDir(), 4<<20)
	var populated atomic.Int32
	populate := func(repo string) error {
		populated.Add(1)
		time.Sleep(20 * time.Millisecond)
		return gitrepo.Init(repo)
	}

	paths := make(chan string, 2)
	errs := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			repository, release, err := cache.Materialize(context.Background(), "postgres\x00repository-1", "version-1", populate)
			if err == nil {
				release()
				paths <- repository
			}
			errs <- err
		}()
	}
	group.Wait()
	close(paths)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var pathsSeen []string
	for path := range paths {
		pathsSeen = append(pathsSeen, path)
	}
	if populated.Load() != 1 || len(pathsSeen) != 2 || pathsSeen[0] != pathsSeen[1] {
		t.Fatalf("concurrent materialization = populated %d, paths %v; want one materialization and one path", populated.Load(), pathsSeen)
	}
}
