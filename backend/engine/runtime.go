package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Runtime struct {
	runner             Runner
	resolver           ContextResolver
	expertResolver     ExpertResolver
	plans              PlanResolver
	gateway            *PolicyGateway
	store              EventStore
	active             sync.Map
	executionSlotsOnce sync.Once
	executionSlots     chan struct{}
}

const maxConcurrentExecutions = 8

type activeExecution struct{ cancel context.CancelFunc }

func New(runner Runner) *Runtime { return &Runtime{runner: runner} }

func NewWithContext(runner Runner, resolver ContextResolver, gateway *PolicyGateway) *Runtime {
	return &Runtime{runner: runner, resolver: resolver, gateway: gateway}
}

func NewWithContextAndStore(runner Runner, resolver ContextResolver, gateway *PolicyGateway, store EventStore) *Runtime {
	return &Runtime{runner: runner, resolver: resolver, gateway: gateway, store: store}
}

// WithExpertResolver attaches the independent expert resolver
// resolver without changing the existing constructor signatures.
func (r *Runtime) WithExpertResolver(resolver ExpertResolver) *Runtime {
	r.expertResolver = resolver
	return r
}

// ResolveExpert lets business orchestrators select an authorized expert without executing it.
func (r *Runtime) ResolveExpert(ctx context.Context, scopeID, expertID string) (Expert, error) {
	if r.expertResolver == nil {
		return Expert{}, errors.New("expert resolver is unavailable")
	}
	return r.expertResolver.Resolve(ctx, scopeID, expertID)
}

func (r *Runtime) ResolveExpertGroup(ctx context.Context, scopeID, groupID string) (ExpertGroup, error) {
	resolver, ok := r.expertResolver.(ExpertGroupResolver)
	if !ok {
		return ExpertGroup{}, errors.New("expert group resolver is unavailable")
	}
	return resolver.ResolveGroup(ctx, scopeID, groupID)
}

// WithPlanResolver attaches a side-effect-free source of execution plans.
// The resolver supplies prompt/tool/schema inputs; Engine still performs
// the only model and tool execution.
func (r *Runtime) WithPlanResolver(resolver PlanResolver) *Runtime {
	r.plans = resolver
	return r
}

func (r *Runtime) Name() string { return "Engine" }

func (r *Runtime) Execute(parent context.Context, request Request) (Result, error) {
	if err := request.Normalize(); err != nil {
		return Result{}, err
	}
	if r.runner == nil {
		return Result{}, ErrRunnerUnavailable
	}
	if parent == nil {
		parent = context.Background()
	}
	if request.ExecutionID == "" {
		request.ExecutionID = fmt.Sprintf("exec-%d", time.Now().UnixNano())
	}
	budget := executionBudgetFromContext(parent)
	nestedExecution := budget != nil
	if budget == nil {
		budget = newExecutionBudget(request.Budget)
	}
	parent = context.WithValue(parent, executionBudgetContextKey{}, budget)
	ctx, cancel := executionContext(parent, request.Budget)
	if !nestedExecution {
		r.executionSlotsOnce.Do(func() { r.executionSlots = make(chan struct{}, maxConcurrentExecutions) })
		select {
		case r.executionSlots <- struct{}{}:
			defer func() { <-r.executionSlots }()
		case <-ctx.Done():
			err := ctx.Err()
			cancel()
			return Result{ExecutionID: request.ExecutionID, Status: StatusCancelled, ErrorCode: "execution_queue_timeout", ErrorMessage: publicError(err)}, err
		}
	}
	if _, loaded := r.active.LoadOrStore(request.ExecutionID, activeExecution{cancel: cancel}); loaded {
		cancel()
		return Result{}, ErrAlreadyRunning
	}
	defer func() {
		cancel()
		r.active.Delete(request.ExecutionID)
	}()

	var sequence atomic.Int64
	executionStartedAt := time.Now()
	var sinkMu sync.Mutex
	var sinkErrMu sync.Mutex
	var sinkErr error
	recordSinkErr := func(err error) {
		if err == nil {
			return
		}
		sinkErrMu.Lock()
		if sinkErr == nil {
			sinkErr = err
		}
		sinkErrMu.Unlock()
	}
	originalSink := request.EventSink
	sink := func(event Event) error {
		sinkMu.Lock()
		defer sinkMu.Unlock()
		if event.ExecutionID == "" {
			event.ExecutionID = request.ExecutionID
		}
		if event.Timestamp.IsZero() {
			event.Timestamp = time.Now().UTC()
		}
		if event.Sequence <= 0 {
			event.Sequence = sequence.Add(1)
		} else {
			for {
				current := sequence.Load()
				next := event.Sequence
				if next <= current {
					next = current + 1
				}
				if sequence.CompareAndSwap(current, next) {
					event.Sequence = next
					break
				}
			}
		}
		if event.Payload == nil {
			event.Payload = make(map[string]any)
		}
		// Runtime owns the execution clock. Always replace a nested runner's
		// relative value so persisted/SSE events share the execution.started base.
		event.Payload["elapsed_ms"] = time.Since(executionStartedAt).Milliseconds()
		var persistenceErr error
		if r.store != nil {
			persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			if err := r.store.AppendEvent(persistCtx, event); err != nil {
				persistenceErr = fmt.Errorf("persist Engine event: %w", err)
				recordSinkErr(persistenceErr)
			}
			persistCancel()
		}
		if originalSink == nil {
			return persistenceErr
		}
		if err := originalSink(event); err != nil {
			recordSinkErr(err)
			return err
		}
		return persistenceErr
	}
	request.EventSink = sink
	// Keep the gateway available to the runner even when no context resources
	// were resolved. Besides normal tool dispatch, it owns the optional audit
	// sink used to record unknown or argument-invalid tool attempts.
	if r.gateway != nil {
		request.ToolGateway = r.gateway
	}
	if err := sink(Event{Type: "execution.started", Status: StatusRunning, Payload: map[string]any{"profile": request.Profile}}); err != nil {
		// Do not execute model or tool side effects when the durable event path
		// is already unavailable. A run without an auditable start cannot be
		// reported as successful or safely resumed.
		result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: "event_sink", ErrorMessage: publicError(err)}
		_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
		return result, err
	}
	if request.SkillID != "" || request.SkillVersionID != "" {
		if r.plans == nil {
			return failedRuntimeResult(request, sink, "plan_unavailable", "execution plan resolver is unavailable")
		}
		plan, planErr := r.plans.ResolvePlan(ctx, request.ScopeID, request.SkillID, request.SkillVersionID)
		if planErr != nil {
			return failedRuntimeError(request, sink, "plan_resolution", planErr)
		}
		if strings.TrimSpace(plan.Instruction) == "" {
			return failedRuntimeResult(request, sink, "plan_invalid", "execution plan instruction is required")
		}
		if request.Purpose == PurposeDiagnosis && strings.TrimSpace(request.Instruction) != "" {
			request.Instruction = strings.TrimSpace(request.Instruction) + "\n\n" + plan.Instruction
		} else {
			request.Instruction = plan.Instruction
		}
		request.InputSchema = plan.InputSchema
		request.OutputSchema = plan.OutputSchema
		request.Requirements.Capabilities = append(request.Requirements.Capabilities, plan.Capabilities...)
		_ = sink(Event{Type: "execution.plan.resolved", Status: StatusRunning, Payload: map[string]any{"source_skill_id": plan.SourceSkillID, "source_version_id": plan.SourceVersionID, "name": plan.Name, "tool_count": len(plan.Tools), "tool_hint_count": len(plan.ToolHints)}})
	}
	if request.ExpertID != "" {
		if r.expertResolver == nil {
			result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: "expert_unavailable", ErrorMessage: "expert resolver is unavailable"}
			_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
			return result, errors.New(result.ErrorMessage)
		}
		var profile Expert
		var profileErr error
		if request.ExpertVersionID != "" {
			resolver, ok := r.expertResolver.(ExpertVersionResolver)
			if !ok {
				return failedRuntimeResult(request, sink, "expert_version_unavailable", "expert version resolver is unavailable")
			}
			profile, profileErr = resolver.ResolveVersion(ctx, request.ScopeID, request.ExpertID, request.ExpertVersionID)
		} else {
			profile, profileErr = r.expertResolver.Resolve(ctx, request.ScopeID, request.ExpertID)
		}
		if profileErr != nil {
			message := publicError(profileErr)
			result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: "expert_resolution", ErrorMessage: message}
			_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
			return result, profileErr
		}
		request.ResolvedExpert = &profile
		if profile.Instruction != "" && request.Instruction != "" {
			request.Instruction = profile.Instruction + "\n\n" + request.Instruction
		} else if profile.Instruction != "" {
			request.Instruction = profile.Instruction
		}
		_ = sink(Event{Type: "expert.resolved", Status: StatusRunning, Payload: map[string]any{"expert_id": profile.ExpertID, "name": profile.Name, "version": profile.Version, "capabilities": profile.Capabilities, "allowed_tool_count": len(profile.AllowedTools)}})
		if len(profile.SkillBindings) > 0 {
			if r.plans == nil {
				return failedRuntimeResult(request, sink, "skill_unavailable", "expert skill resolver is unavailable")
			}
			for _, binding := range profile.SkillBindings {
				skillPlan, skillErr := r.plans.ResolvePlan(ctx, request.ScopeID, binding.SkillID, binding.SkillVersionID)
				if skillErr != nil {
					return failedRuntimeError(request, sink, "skill_resolution", skillErr)
				}
				if strings.TrimSpace(skillPlan.Instruction) == "" {
					return failedRuntimeResult(request, sink, "skill_invalid", "expert skill instruction is empty")
				}
				request.Instruction += "\n\n" + skillPlan.Instruction
				// allowed-tools in a portable SKILL.md is a requirement hint, not
				// an authorization grant. Expert and Engine policy remain authoritative.
				_ = sink(Event{Type: "execution.skill.activated", Status: StatusRunning, Payload: map[string]any{
					"skill_id": skillPlan.SourceSkillID, "skill_version_id": skillPlan.SourceVersionID,
					"name": skillPlan.Name,
				}})
			}
		}
	}
	if request.ExpertGroupID != "" {
		resolver, ok := r.expertResolver.(ExpertGroupResolver)
		if !ok {
			return failedRuntimeResult(request, sink, "expert_group_unavailable", "expert group resolver is unavailable")
		}
		group, groupErr := resolver.ResolveGroup(ctx, request.ScopeID, request.ExpertGroupID)
		if groupErr != nil {
			return failedRuntimeError(request, sink, "expert_group_resolution", groupErr)
		}
		request.ResolvedExpertGroup = &group
		if group.Instruction != "" {
			if request.Instruction != "" {
				request.Instruction = group.Instruction + "\n\n" + request.Instruction
			} else {
				request.Instruction = group.Instruction
			}
		}
		_ = sink(Event{Type: "expert_group.resolved", Status: StatusRunning, Payload: map[string]any{"expert_group_id": group.GroupID, "name": group.Name, "version": group.Version, "member_count": len(group.Members)}})
	}
	if request.ResolvedExpert != nil && request.ResolvedExpert.ScopeMode == "selected" {
		request.Context.ResourceIDs = intersectResourceIDs(request.Context.ResourceIDs, request.ResolvedExpert.ResolvedResourceIDs)
	}
	if request.ResolvedExpertGroup != nil && request.ResolvedExpertGroup.ScopeMode == "selected" {
		request.Context.ResourceIDs = intersectResourceIDs(request.Context.ResourceIDs, request.ResolvedExpertGroup.ResolvedResourceIDs)
	}
	if r.resolver != nil && len(request.Context.ResourceIDs) > 0 {
		resolved, resolveErr := r.resolver.Resolve(ctx, request.Context)
		if resolveErr != nil {
			message := publicError(resolveErr)
			result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: "context_resolution", ErrorMessage: message}
			_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
			return result, resolveErr
		}
		request.ResolvedContext = &resolved
		defer resolved.close()
		if r.gateway != nil {
			request.ToolGateway = r.gateway
		}
		_ = sink(Event{Type: "context.loaded", Status: StatusRunning, Payload: map[string]any{"resource_count": len(request.ResolvedContext.Resources), "tool_count": len(request.ResolvedContext.Tools), "fact_count": len(request.ResolvedContext.Facts)}})
	}
	if len(request.InternalTools) > 0 {
		request.Requirements.Capabilities = append(request.Requirements.Capabilities, "tool_calling")
	}

	var result Result
	var err error
	if streaming, ok := r.runner.(StreamingRunner); ok && request.Stream {
		result, err = streaming.RunStream(ctx, request, sink)
	} else {
		result, err = r.runner.Run(ctx, request)
	}
	if err != nil {
		sinkErrMu.Lock()
		eventErr := sinkErr
		sinkErrMu.Unlock()
		if eventErr != nil {
			result.ExecutionID, result.Status, result.ErrorCode = request.ExecutionID, StatusFailed, "event_sink"
			result.ErrorMessage = publicError(eventErr)
			_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
			return result, eventErr
		}
		status, code := result.Status, result.ErrorCode
		if status != StatusCancelled && status != StatusFailed {
			status = StatusFailed
		}
		if code == "" {
			code = "runtime"
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			status, code = StatusCancelled, "timeout"
		} else if errors.Is(ctx.Err(), context.Canceled) {
			status, code = StatusCancelled, "cancelled"
		}
		result.ExecutionID, result.Status, result.ErrorCode = request.ExecutionID, status, code
		if strings.TrimSpace(result.ErrorMessage) == "" {
			result.ErrorMessage = publicError(err)
		} else {
			result.ErrorMessage = publicError(errors.New(result.ErrorMessage))
		}
		eventType := "execution.failed"
		if status == StatusCancelled {
			eventType = "execution.cancelled"
		}
		_ = sink(Event{Type: eventType, Status: status, Payload: map[string]any{"error_code": code, "error": result.ErrorMessage}})
		return result, err
	}
	sinkErrMu.Lock()
	eventErr := sinkErr
	sinkErrMu.Unlock()
	if eventErr != nil {
		result.ExecutionID, result.Status, result.ErrorCode = request.ExecutionID, StatusFailed, "event_sink"
		result.ErrorMessage = publicError(eventErr)
		_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": result.ErrorCode, "error": result.ErrorMessage}})
		return result, eventErr
	}
	if err := ctx.Err(); err != nil {
		result.ExecutionID, result.Status, result.ErrorCode, result.ErrorMessage = request.ExecutionID, StatusCancelled, "cancelled", publicError(err)
		_ = sink(Event{Type: "execution.cancelled", Status: StatusCancelled, Payload: map[string]any{"error": publicError(err)}})
		return result, err
	}
	result.ExecutionID = request.ExecutionID
	if result.Status == "" {
		result.Status = StatusSucceeded
	}
	if result.Status == StatusFailed {
		_ = sink(Event{Type: "execution.failed", Status: result.Status, Payload: map[string]any{
			"error_code": result.ErrorCode, "error": result.ErrorMessage,
			"tool_call_count": result.ToolCallCount, "total_tokens": result.TotalTokens,
		}})
	} else if result.Status == StatusCancelled {
		_ = sink(Event{Type: "execution.cancelled", Status: result.Status, Payload: map[string]any{
			"error_code": result.ErrorCode, "error": result.ErrorMessage,
			"tool_call_count": result.ToolCallCount, "total_tokens": result.TotalTokens,
		}})
	} else {
		_ = sink(Event{Type: "execution.completed", Status: result.Status, Payload: map[string]any{"tool_call_count": result.ToolCallCount, "total_tokens": result.TotalTokens}})
	}
	return result, nil
}

func executionContext(parent context.Context, budget Budget) (context.Context, context.CancelFunc) {
	if budget.NoExecutionTimeout {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, budget.Timeout)
}

func intersectResourceIDs(requested, allowed []string) []string {
	if len(allowed) == 0 {
		return []string{}
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, id := range allowed {
		if id = strings.TrimSpace(id); id != "" {
			allowedSet[id] = struct{}{}
		}
	}
	result := make([]string, 0, len(requested))
	for _, id := range requested {
		if _, ok := allowedSet[id]; ok {
			result = append(result, id)
		}
	}
	return result
}

func resourceKindMatches(expected, actual string) bool {
	normalize := func(value string) string {
		value = strings.ToLower(strings.TrimSpace(value))
		switch value {
		case "postgres", "postgresql":
			return "postgresql"
		case "k8s", "kubernetes":
			return "kubernetes"
		default:
			return value
		}
	}
	return normalize(expected) == normalize(actual)
}

func (r *Runtime) Stream(ctx context.Context, request Request) (<-chan Event, error) {
	if err := request.Normalize(); err != nil {
		return nil, err
	}
	if r.runner == nil {
		return nil, ErrRunnerUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	events := make(chan Event, 32)
	original := request.EventSink
	request.Stream = true
	request.EventSink = func(event Event) error {
		if original != nil {
			if err := original(event); err != nil {
				return err
			}
		}
		select {
		case events <- event:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	go func() {
		defer close(events)
		_, _ = r.Execute(ctx, request)
	}()
	return events, nil
}

func (r *Runtime) Cancel(_ context.Context, executionID string) error {
	if value, ok := r.active.Load(executionID); ok {
		value.(activeExecution).cancel()
		return nil
	}
	return fmt.Errorf("execution %q is not running", executionID)
}

func failedRuntimeResult(request Request, sink EventSink, code, message string) (Result, error) {
	result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: code, ErrorMessage: message}
	_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": code, "error": message}})
	return result, errors.New(message)
}

func failedRuntimeError(request Request, sink EventSink, code string, err error) (Result, error) {
	if err == nil {
		return failedRuntimeResult(request, sink, code, "execution plan resolution failed")
	}
	message := publicError(err)
	result := Result{ExecutionID: request.ExecutionID, Status: StatusFailed, ErrorCode: code, ErrorMessage: message}
	_ = sink(Event{Type: "execution.failed", Status: StatusFailed, Payload: map[string]any{"error_code": code, "error": message}})
	return result, err
}
