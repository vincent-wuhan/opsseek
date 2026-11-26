package inspection

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

type natsNames struct {
	stream               string
	inspectionSubject    string
	notificationSubject  string
	inspectionConsumer   string
	notificationConsumer string
}

func namesForNATS(prefix string) natsNames {
	prefix = strings.TrimSpace(prefix)
	streamPrefix := strings.ToUpper(strings.ReplaceAll(prefix, "-", "_"))
	return natsNames{
		stream:               streamPrefix + "_JOBS",
		inspectionSubject:    prefix + ".jobs.inspection",
		notificationSubject:  prefix + ".jobs.notification",
		inspectionConsumer:   prefix + "-inspection-workers",
		notificationConsumer: prefix + "-notification-workers",
	}
}

// NATSDispatcher carries durable wake-up messages only. PostgreSQL remains the
// source of truth for jobs, leases, retries and idempotency; this keeps an
// interrupted publish or a redelivered message from changing execution state.
type NATSDispatcher struct {
	nc    *nats.Conn
	js    nats.JetStreamContext
	names natsNames
}

func NewNATSDispatcher(url, prefix string) (*NATSDispatcher, error) {
	nc, err := nats.Connect(url, nats.Name("opsseek"), nats.Timeout(5*time.Second))
	if err != nil {
		return nil, fmt.Errorf("connect NATS: %w", err)
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("open NATS JetStream: %w", err)
	}
	names := namesForNATS(prefix)
	config := &nats.StreamConfig{
		Name:      names.stream,
		Subjects:  []string{names.inspectionSubject, names.notificationSubject},
		Storage:   nats.FileStorage,
		Retention: nats.WorkQueuePolicy,
	}
	if _, err = js.AddStream(config); err != nil && !errors.Is(err, nats.ErrStreamNameAlreadyInUse) {
		nc.Close()
		return nil, fmt.Errorf("create NATS JetStream stream: %w", err)
	}
	return &NATSDispatcher{nc: nc, js: js, names: names}, nil
}

func (d *NATSDispatcher) Close() {
	if d != nil && d.nc != nil {
		d.nc.Drain()
		d.nc.Close()
	}
}

func (d *NATSDispatcher) Healthy(ctx context.Context) error {
	if d == nil || d.nc == nil {
		return errors.New("NATS dispatcher is unavailable")
	}
	if err := d.nc.FlushWithContext(ctx); err != nil {
		return fmt.Errorf("flush NATS: %w", err)
	}
	if !d.nc.IsConnected() {
		return errors.New("NATS connection is unavailable")
	}
	return nil
}

func (d *NATSDispatcher) WakeInspection(ctx context.Context) error {
	return d.publish(ctx, d.names.inspectionSubject)
}

func (d *NATSDispatcher) WakeNotification(ctx context.Context) error {
	return d.publish(ctx, d.names.notificationSubject)
}

func (d *NATSDispatcher) WakeAll(ctx context.Context) error {
	if err := d.WakeInspection(ctx); err != nil {
		return err
	}
	return d.WakeNotification(ctx)
}

func (d *NATSDispatcher) publish(ctx context.Context, subject string) error {
	if err := d.Healthy(ctx); err != nil {
		return err
	}
	if _, err := d.js.Publish(subject, nil, nats.Context(ctx)); err != nil {
		return fmt.Errorf("publish %s: %w", subject, err)
	}
	return nil
}

// Consume starts durable queue consumers. A single wake drains all currently
// claimable rows, so duplicate JetStream delivery is harmless and only causes
// one additional empty PostgreSQL claim attempt.
func (d *NATSDispatcher) Consume(ctx context.Context, inspection func(context.Context) error, notification func(context.Context) error) error {
	if d == nil || d.js == nil {
		return errors.New("NATS dispatcher is unavailable")
	}
	var once sync.Once
	var firstErr error
	subscribe := func(subject, durable string, run func(context.Context) error) {
		sub, err := d.js.QueueSubscribe(subject, durable, func(message *nats.Msg) {
			// Wake messages carry no business state. The PostgreSQL worker owns
			// retry and leasing, so an attempted callback must never retain this
			// message as a second, unbounded retry queue.
			_ = consumeWake(ctx, run, func() error { return message.Ack() })
		}, nats.Durable(durable), nats.ManualAck(), nats.AckExplicit(), nats.AckWait(time.Hour), nats.DeliverAll())
		if err != nil {
			once.Do(func() { firstErr = err })
			return
		}
		go func() {
			<-ctx.Done()
			_ = sub.Drain()
		}()
	}
	subscribe(d.names.inspectionSubject, d.names.inspectionConsumer, inspection)
	subscribe(d.names.notificationSubject, d.names.notificationConsumer, notification)
	if firstErr != nil {
		return fmt.Errorf("subscribe NATS worker: %w", firstErr)
	}
	return nil
}

func consumeWake(ctx context.Context, run func(context.Context) error, acknowledge func() error) error {
	return errors.Join(run(ctx), acknowledge())
}

func RunAvailable(ctx context.Context, runOnce func(context.Context) (bool, error)) error {
	for {
		claimed, err := runOnce(ctx)
		if err != nil || !claimed {
			return err
		}
	}
}
