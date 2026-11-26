package process

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"opsseek/backend/logging"
	"opsseek/backend/observability"
)

type loopState struct {
	Running       bool      `json:"running"`
	Busy          bool      `json:"busy"`
	LastStarted   time.Time `json:"last_started,omitempty"`
	LastCompleted time.Time `json:"last_completed,omitempty"`
	LastSuccess   time.Time `json:"last_success,omitempty"`
	Failed        bool      `json:"failed"`
	LastError     string    `json:"last_error,omitempty"`
}

// Each loop owns its cadence and cancellation. Slow AI work cannot starve notifications.
type background struct {
	mu     sync.Mutex
	states map[string]loopState
	limits map[string]time.Duration
	wg     sync.WaitGroup
	logger *slog.Logger
	queues []queueState
}

func (b *background) details() any {
	states := b.snapshot()
	b.mu.Lock()
	defer b.mu.Unlock()
	return map[string]any{"modules": states, "queues": append([]queueState(nil), b.queues...)}
}

func newBackground(logger *slog.Logger) *background {
	return &background{states: map[string]loopState{}, limits: map[string]time.Duration{}, logger: logger}
}

func (b *background) start(ctx context.Context, name string, interval, timeout time.Duration, drain bool, work func(context.Context) (bool, error)) {
	b.mu.Lock()
	b.states[name] = loopState{Running: true, LastCompleted: time.Now()}
	b.limits[name] = interval*3 + timeout
	b.mu.Unlock()
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		defer func() {
			b.mu.Lock()
			state := b.states[name]
			state.Running, state.Busy = false, false
			b.states[name] = state
			b.mu.Unlock()
		}()
		for ctx.Err() == nil {
			started := time.Now()
			b.mu.Lock()
			state := b.states[name]
			state.Busy, state.LastStarted = true, started
			b.states[name] = state
			b.mu.Unlock()
			runCtx, cancel := context.WithTimeout(ctx, timeout)
			claimed, err := work(runCtx)
			if err == nil && runCtx.Err() != nil {
				err = runCtx.Err()
			}
			cancel()
			b.mu.Lock()
			state = b.states[name]
			state.Busy, state.LastCompleted, state.Failed = false, time.Now(), err != nil
			if err == nil {
				state.LastSuccess = state.LastCompleted
				state.LastError = ""
			} else {
				state.LastError = backgroundError(err)
			}
			b.states[name] = state
			b.mu.Unlock()
			if ctx.Err() != nil {
				return
			}
			result := "success"
			if err != nil {
				result = "failure"
				b.logger.Error("background cycle failed", "module", name, "error", err)
				observability.RecordError(ctx, name, "background")
			}
			if claimed || err != nil {
				observability.RecordTask(ctx, name, result, time.Since(started))
			}
			if drain && claimed && err == nil {
				continue
			}
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
}

// consume records a callback-driven worker in the same readiness model as
// polling loops. Consumers are healthy while idle; a handler failure remains
// visible until a later callback succeeds.
func (b *background) consume(name string, work func(context.Context) error) func(context.Context) error {
	b.mu.Lock()
	b.states[name] = loopState{Running: true, LastCompleted: time.Now(), LastSuccess: time.Now()}
	b.limits[name] = 0
	b.mu.Unlock()
	return func(ctx context.Context) error {
		started := time.Now()
		b.mu.Lock()
		state := b.states[name]
		state.Busy, state.LastStarted = true, started
		b.states[name] = state
		b.mu.Unlock()

		err := work(ctx)
		b.mu.Lock()
		state = b.states[name]
		state.Busy, state.LastCompleted, state.Failed = false, time.Now(), err != nil
		if err == nil {
			state.LastSuccess = state.LastCompleted
			state.LastError = ""
		} else {
			state.LastError = backgroundError(err)
		}
		b.states[name] = state
		b.mu.Unlock()

		if err != nil {
			b.logger.Error("background consumer failed", "module", name, "error", err)
			observability.RecordError(ctx, name, "background")
			observability.RecordTask(ctx, name, "failure", time.Since(started))
		}
		return err
	}
}

func backgroundError(err error) string {
	if err == nil {
		return ""
	}
	message := []rune(logging.SanitizeError(err.Error()))
	if len(message) > 600 {
		return string(message[:600]) + "..."
	}
	return string(message)
}

func (b *background) snapshot() map[string]loopState {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[string]loopState, len(b.states))
	for name, state := range b.states {
		out[name] = state
	}
	return out
}

func (b *background) check(context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, enabled := b.states["queue-monitor"]; enabled && len(b.queues) == 0 {
		return fmt.Errorf("background queue monitor has not completed its first snapshot")
	}
	for name, state := range b.states {
		last := state.LastCompleted
		if state.Busy {
			last = state.LastStarted
		}
		if !state.Running || (!state.Busy && state.LastSuccess.IsZero()) || state.Failed || (b.limits[name] > 0 && time.Since(last) > b.limits[name]) {
			return fmt.Errorf("background module %s is stopped, failing or overdue", name)
		}
	}
	return nil
}

func (b *background) wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() { b.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for background modules: %w", ctx.Err())
	}
}
