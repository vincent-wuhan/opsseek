package inspection

import (
	"context"
	"errors"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
)

func TestNamesForNATS(t *testing.T) {
	names := namesForNATS("team-a")
	if names.stream != "TEAM_A_JOBS" || names.inspectionSubject != "team-a.jobs.inspection" || names.notificationSubject != "team-a.jobs.notification" || names.inspectionConsumer != "team-a-inspection-workers" || names.notificationConsumer != "team-a-notification-workers" {
		t.Fatalf("unexpected NATS names: %+v", names)
	}
}

func TestConsumeWakeAcknowledgesFailedWork(t *testing.T) {
	called := false
	err := consumeWake(context.Background(), func(context.Context) error { return errors.New("worker unavailable") }, func() error {
		called = true
		return nil
	})
	if !called {
		t.Fatal("failed callback did not acknowledge the wake message")
	}
	if err == nil || err.Error() != "worker unavailable" {
		t.Fatalf("consumeWake() error = %v", err)
	}
}

func TestJetStreamFailedWakeDoesNotAccumulate(t *testing.T) {
	server, err := natsserver.NewServer(&natsserver.Options{JetStream: true, StoreDir: t.TempDir(), Port: -1})
	if err != nil {
		t.Fatal(err)
	}
	go server.Start()
	if !server.ReadyForConnections(5 * time.Second) {
		server.Shutdown()
		t.Fatal("embedded NATS server did not start")
	}
	defer server.Shutdown()

	dispatcher, err := NewNATSDispatcher(server.ClientURL(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer dispatcher.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	called := make(chan struct{}, 1)
	if err = dispatcher.Consume(ctx, func(context.Context) error {
		called <- struct{}{}
		return errors.New("database unavailable")
	}, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	wakeCtx, stopWake := context.WithTimeout(context.Background(), time.Second)
	defer stopWake()
	if err = dispatcher.WakeInspection(wakeCtx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-called:
	case <-time.After(5 * time.Second):
		t.Fatal("inspection callback was not invoked")
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		info, infoErr := dispatcher.js.StreamInfo(dispatcher.names.stream)
		if infoErr == nil && info.State.Msgs == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	info, infoErr := dispatcher.js.StreamInfo(dispatcher.names.stream)
	if infoErr != nil {
		t.Fatal(infoErr)
	}
	t.Fatalf("failed wake remained in JetStream: %+v", info.State)
}
