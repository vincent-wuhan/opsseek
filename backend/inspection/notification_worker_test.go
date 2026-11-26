package inspection

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"opsseek/backend/secret"
)

type cancelledNotificationStore struct {
	Store
	cancel                        context.CancelFunc
	finished                      bool
	finishContextErr, deliveryErr error
}

func (*cancelledNotificationStore) ClaimNotification(context.Context, string, time.Duration) (NotificationJob, bool, error) {
	return NotificationJob{ID: "notification", RunID: "run"}, true, nil
}

func (s *cancelledNotificationStore) GetRun(ctx context.Context, _ string) (Run, Task, []string, error) {
	s.cancel()
	return Run{}, Task{}, nil, ctx.Err()
}

func (s *cancelledNotificationStore) FinishNotification(ctx context.Context, _, _ string, err error) error {
	s.finished, s.finishContextErr, s.deliveryErr = true, ctx.Err(), err
	return ctx.Err()
}

func TestCancelledNotificationStillFinishesLease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &cancelledNotificationStore{cancel: cancel}
	cipher, err := secret.NewLocalEncryptor(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := NewNotificationWorker(store, cipher, NotifySender{}, "worker", time.Minute).RunOnce(ctx)
	if !claimed || err != nil || !store.finished || store.finishContextErr != nil || !errors.Is(store.deliveryErr, context.Canceled) {
		t.Fatalf("claim=%v err=%v store=%+v", claimed, err, store)
	}
}

func TestShouldNotifyOnlyUsesTaskModeAndDecision(t *testing.T) {
	tests := []struct {
		mode, decision string
		want           bool
	}{
		{NotifyNone, "send", false},
		{NotifyAlways, "skip", false},
		{NotifyByInstruction, "send", true},
		{NotifyByInstruction, "skip", false},
		{NotifyByInstruction, "indeterminate", false},
	}
	for _, test := range tests {
		if got := shouldNotify(Task{NotificationMode: test.mode}, test.decision); got != test.want {
			t.Errorf("shouldNotify(%q, %q) = %t, want %t", test.mode, test.decision, got, test.want)
		}
	}
}

func TestNotificationMessagePreservesReport(t *testing.T) {
	message := notificationMessage(Run{Status: RunFailed, NotificationReason: "任务说明要求通知", ReportMarkdown: "## 已获得证据\n查询超时"}, Task{Name: "数据库状态"})
	for _, expected := range []string{"# 数据库状态", "执行状态：failed", "任务说明要求通知", "## 已获得证据"} {
		if !strings.Contains(message, expected) {
			t.Errorf("notification message does not contain %q: %s", expected, message)
		}
	}
}
