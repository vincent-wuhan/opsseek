package rocketmq

import (
	"context"
	"testing"
	"time"
)

func TestReadOnlyToolsValidateRequiredInputsBeforeDialing(t *testing.T) {
	if _, err := Health(context.Background(), ConnectionInput{}); err == nil {
		t.Fatal("missing nameserver address was accepted")
	}
	if _, err := TopicRoutes(context.Background(), ConnectionInput{AccessKey: "key"}, TopicRouteInput{}); err == nil {
		t.Fatal("missing topic was accepted")
	}
	if _, err := SubscriptionGroups(context.Background(), ConnectionInput{NameServerAddrs: []string{"namesrv:9876"}}); err == nil {
		t.Fatal("missing broker address was accepted")
	}
}

func TestWithTimeoutUsesDefaultAndConfiguredDurations(t *testing.T) {
	for _, seconds := range []int{0, 3} {
		ctx, cancel := withTimeout(context.Background(), seconds)
		defer cancel()
		deadline, ok := ctx.Deadline()
		if !ok {
			t.Fatalf("withTimeout(%d) did not set a deadline", seconds)
		}
		want := 10 * time.Second
		if seconds > 0 {
			want = time.Duration(seconds) * time.Second
		}
		if remaining := time.Until(deadline); remaining > want || remaining < want-time.Second {
			t.Fatalf("withTimeout(%d) remaining=%s, want about %s", seconds, remaining, want)
		}
	}
}

func TestListToolsIsDefensiveCopy(t *testing.T) {
	items := ListTools()
	items[0].Name = "changed"
	if ListTools()[0].Name == "changed" {
		t.Fatal("tool list must not expose mutable backing storage")
	}
}
