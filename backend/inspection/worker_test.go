package inspection

import (
	"context"
	"testing"
	"time"
)

type timeoutStore struct {
	Store
	saved    ExecutionResult
	saveErr  error
	finished bool
}

func (*timeoutStore) ClaimJob(context.Context, string, time.Duration) (Job, bool, error) {
	return Job{ID: "job", RunID: "run", Attempt: 2}, true, nil
}
func (*timeoutStore) GetRun(context.Context, string) (Run, Task, []string, error) {
	return Run{ID: "run"}, Task{Timeout: time.Millisecond}, nil, nil
}
func (*timeoutStore) StartRun(context.Context, string) error { return nil }
func (s *timeoutStore) CompleteRun(ctx context.Context, _, _, _ string, result ExecutionResult, _ error) error {
	s.saved = result
	s.saveErr = ctx.Err()
	return ctx.Err()
}
func (s *timeoutStore) FinishJob(ctx context.Context, _, _ string, _ error) error {
	s.finished = true
	return ctx.Err()
}

type timeoutRunner struct{ t *testing.T }

func (r timeoutRunner) Run(ctx context.Context, run Run, _ Task, _ []string) (ExecutionResult, error) {
	if run.Attempt != 2 {
		r.t.Fatalf("retry attempt not passed to engine runner: %d", run.Attempt)
	}
	<-ctx.Done()
	return ExecutionResult{ReportMarkdown: "中断前已有输出"}, ctx.Err()
}

func TestTimeoutPersistsPartialOutputWithLiveSaveContext(t *testing.T) {
	store := &timeoutStore{}
	claimed, err := NewWorker(store, timeoutRunner{t}, "worker", time.Minute).RunOnce(context.Background())
	if !claimed || err != nil || store.saveErr != nil || store.saved.ReportMarkdown != "中断前已有输出" || !store.finished {
		t.Fatalf("claim=%v err=%v saved=%+v", claimed, err, store)
	}
}

func TestRunAvailableDrainsClaimsUntilQueueIsEmpty(t *testing.T) {
	calls := 0
	err := RunAvailable(context.Background(), func(context.Context) (bool, error) {
		calls++
		return calls < 3, nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d, want 3 claims including empty check", err, calls)
	}
}
