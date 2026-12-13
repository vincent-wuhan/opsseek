package diagnosis

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"opsseek/backend/engine"
)

// executionEventCoordinator owns the ordering between streamed assistant text,
// durable messages, and terminal events for one diagnosis execution.
type executionEventCoordinator struct {
	orchestrator *Orchestrator
	sessionID    string
	requireProof bool
	onSkillEvent func(engine.Event) error

	mu                       sync.Mutex
	assistantPersisted       bool
	assistantPersistErr      error
	assistantText            string
	assistantTurnText        map[int]string
	toolDecisionTurns        map[int]bool
	pendingAssistantComplete *engine.Event
	pendingTerminalEvents    []engine.Event
}

func newExecutionEventCoordinator(orchestrator *Orchestrator, sessionID string, requireProof bool, onSkillEvent func(engine.Event) error) *executionEventCoordinator {
	return &executionEventCoordinator{
		orchestrator:      orchestrator,
		sessionID:         sessionID,
		requireProof:      requireProof,
		onSkillEvent:      onSkillEvent,
		assistantTurnText: make(map[int]string),
		toolDecisionTurns: make(map[int]bool),
	}
}

func (c *executionEventCoordinator) Handle(ctx context.Context, event engine.Event) error {
	if strings.EqualFold(strings.TrimSpace(event.Type), "execution.skill.activated") && c.onSkillEvent != nil {
		if err := c.onSkillEvent(event); err != nil {
			return err
		}
	}

	switch event.Type {
	case "assistant.delta":
		if text, ok := event.Payload["text"].(string); ok && text != "" {
			iteration := eventIteration(event.Payload)
			c.mu.Lock()
			c.assistantTurnText[iteration] += text
			c.mu.Unlock()
		}
	case "assistant.progress":
		if strings.EqualFold(strings.TrimSpace(engineEventString(event.Payload["kind"])), "tool_decision") {
			c.markToolDecision(event.Payload)
		}
	case "tool.requested":
		// Some adapters expose the tool lifecycle before the explanatory
		// progress event. Treat that iteration as process narration too.
		c.markToolDecision(event.Payload)
	case "assistant.completed":
		return c.persistCompletionEvent(ctx, event)
	case "execution.completed", "execution.failed", "execution.cancelled":
		c.mu.Lock()
		defer c.mu.Unlock()
		if !c.assistantPersisted {
			c.pendingTerminalEvents = append(c.pendingTerminalEvents, event)
			return nil
		}
	}
	return c.appendEvent(context.Background(), event)
}

func (c *executionEventCoordinator) markToolDecision(payload map[string]any) {
	c.mu.Lock()
	c.toolDecisionTurns[eventIteration(payload)] = true
	c.mu.Unlock()
}

func (c *executionEventCoordinator) persistCompletionEvent(ctx context.Context, event engine.Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.assistantPersisted {
		return nil
	}
	text, _ := event.Payload["text"].(string)
	canonical := c.partialAnswerTextLocked()
	if !c.requireProof && event.Payload["evidence_validated"] != true && strings.TrimSpace(canonical) != "" {
		text = canonical
	}
	if c.assistantPersistErr == nil {
		if strings.TrimSpace(text) == "" {
			copy := event
			c.pendingAssistantComplete = &copy
			return nil
		}
		c.assistantText = safeText(text, 0)
		_, c.assistantPersistErr = c.orchestrator.store.AppendMessage(context.WithoutCancel(ctx), c.sessionID, AppendMessageInput{
			Role: "assistant", Content: c.assistantText,
		})
		if c.assistantPersistErr == nil {
			c.assistantPersisted = true
			c.pendingAssistantComplete = nil
		}
	}
	if c.assistantPersistErr != nil {
		return c.assistantPersistErr
	}
	payload := event.Payload
	if text != "" {
		payload = cloneEventPayload(event.Payload)
		payload["text"] = text
	}
	return c.appendEvent(context.Background(), engine.Event{Type: event.Type, Payload: payload})
}

func (c *executionEventCoordinator) PersistPartial(fallback string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.assistantPersisted || c.assistantPersistErr != nil {
		return ""
	}
	text := strings.TrimSpace(c.partialAnswerTextLocked())
	if text == "" {
		text = strings.TrimSpace(fallback)
	}
	if text == "" {
		return ""
	}
	c.assistantText = safeText(text, 0)
	_, c.assistantPersistErr = c.orchestrator.store.AppendMessage(context.Background(), c.sessionID, AppendMessageInput{
		Role: "assistant", Content: c.assistantText,
	})
	if c.assistantPersistErr != nil {
		return ""
	}
	c.assistantPersisted = true
	c.pendingAssistantComplete = nil
	return c.assistantText
}

func (c *executionEventCoordinator) PersistFinal(output string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.assistantPersisted {
		return nil
	}
	if c.assistantPersistErr != nil {
		return c.assistantPersistErr
	}
	c.assistantText = safeText(output, 0)
	_, c.assistantPersistErr = c.orchestrator.store.AppendMessage(context.Background(), c.sessionID, AppendMessageInput{
		Role: "assistant", Content: c.assistantText,
	})
	if c.assistantPersistErr == nil {
		c.assistantPersisted = true
	}
	return c.assistantPersistErr
}

func (c *executionEventCoordinator) EmitPartial(fallback string) {
	if text := c.PersistPartial(fallback); text != "" {
		_ = c.orchestrator.appendEvent(context.Background(), c.sessionID, CreateEventInput{
			Type: "assistant.partial", Payload: map[string]any{"text": text},
		})
	}
}

func (c *executionEventCoordinator) FlushPendingTerminalEvents() {
	c.mu.Lock()
	events := append([]engine.Event(nil), c.pendingTerminalEvents...)
	c.pendingTerminalEvents = nil
	c.mu.Unlock()
	for _, event := range events {
		_ = c.appendEvent(context.Background(), event)
	}
}

func (c *executionEventCoordinator) AssistantState() (persistErr error, persisted bool, text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.assistantPersistErr, c.assistantPersisted, c.assistantText
}

func (c *executionEventCoordinator) Finalize(output string) error {
	if err := c.PersistFinal(output); err != nil {
		return err
	}

	c.mu.Lock()
	pendingAssistant := c.pendingAssistantComplete
	c.pendingAssistantComplete = nil
	pendingTerminal := append([]engine.Event(nil), c.pendingTerminalEvents...)
	c.pendingTerminalEvents = nil
	c.mu.Unlock()
	if pendingAssistant != nil {
		payload := cloneEventPayload(pendingAssistant.Payload)
		payload["text"] = safeText(output, 0)
		if err := c.appendEvent(context.Background(), engine.Event{Type: "assistant.completed", Payload: payload}); err != nil {
			return err
		}
	}
	for _, event := range pendingTerminal {
		if err := c.appendEvent(context.Background(), event); err != nil {
			return err
		}
	}
	return nil
}

func (c *executionEventCoordinator) partialAnswerTextLocked() string {
	iterations := make([]int, 0, len(c.assistantTurnText))
	for iteration := range c.assistantTurnText {
		if !c.toolDecisionTurns[iteration] {
			iterations = append(iterations, iteration)
		}
	}
	sort.Ints(iterations)
	var text strings.Builder
	for _, iteration := range iterations {
		text.WriteString(c.assistantTurnText[iteration])
	}
	return text.String()
}

func (c *executionEventCoordinator) appendEvent(ctx context.Context, event engine.Event) error {
	return c.orchestrator.appendEvent(ctx, c.sessionID, CreateEventInput{Type: event.Type, Payload: event.Payload})
}

func eventIteration(payload map[string]any) int {
	switch value := payload["iteration"].(type) {
	case int:
		return value
	case float64:
		return int(value)
	default:
		return 0
	}
}

func engineEventString(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func cloneEventPayload(payload map[string]any) map[string]any {
	copy := make(map[string]any, len(payload)+1)
	for key, value := range payload {
		copy[key] = value
	}
	return copy
}
