package connector

import (
	"context"
	"errors"
	"fmt"
	"strings"

	rmq "opsseek/backend/tool/rocketmq"
)

type rocketMQAdapter struct{ connection rmq.ConnectionInput }

func newRocketMQAdapter(target Target, _ Limits) (Adapter, error) {
	secret := secretFields(target.Secret)
	in := rmq.ConnectionInput{
		NameServerAddrs: brokerAddresses(target.Resource.Config["namesrv_addrs"]),
		BrokerAddr:      configString(target.Resource.Config, "broker_addr"),
		Namespace:       configString(target.Resource.Config, "namespace"),
		TimeoutSeconds:  configInt(target.Resource.Config, "timeout_seconds"),
		AccessKey:       strings.TrimSpace(secret["access_key"]),
		SecretKey:       secret["secret_key"],
	}
	if len(in.NameServerAddrs) == 0 {
		return nil, connectorError(CategoryConfiguration, "configure RocketMQ", false, errors.New("at least one NameServer address is required"))
	}
	if (in.AccessKey == "") != (in.SecretKey == "") {
		return nil, connectorError(CategoryConfiguration, "configure RocketMQ", false, errors.New("RocketMQ credential must contain both access key and secret key"))
	}
	return &rocketMQAdapter{connection: in}, nil
}

func (a *rocketMQAdapter) Kind() string               { return "RocketMQ" }
func (a *rocketMQAdapter) Capabilities() []Capability { return []Capability{CapabilityRocketMQInspect} }
func (a *rocketMQAdapter) Test(ctx context.Context) error {
	_, err := rmq.Health(ctx, a.connection)
	return rocketMQError("test RocketMQ connection", err)
}
func (a *rocketMQAdapter) InspectRocketMQ(ctx context.Context) (DiagnosticSnapshot, error) {
	health, err := rmq.Health(ctx, a.connection)
	if err != nil {
		return DiagnosticSnapshot{}, rocketMQError("inspect RocketMQ", err)
	}
	snapshot := DiagnosticSnapshot{Kind: "RocketMQ", Facts: map[string]any{"namesrv_count": health.NameServerCount, "topic_count": health.TopicCount}, Capabilities: []string{"topics", "topic_routes"}, Findings: []Finding{}, Unavailable: []string{}}
	if strings.TrimSpace(a.connection.BrokerAddr) == "" {
		snapshot.Unavailable = append(snapshot.Unavailable, "subscription_groups")
		return snapshot, nil
	}
	groups, err := rmq.SubscriptionGroups(ctx, a.connection)
	if err != nil {
		snapshot.Unavailable = append(snapshot.Unavailable, "subscription_groups")
		return snapshot, nil
	}
	snapshot.Capabilities = append(snapshot.Capabilities, "subscription_groups")
	snapshot.Facts["subscription_group_count"] = len(groups.Groups)
	return snapshot, nil
}

func rocketMQError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return connectorError(CategoryTimeout, operation, true, err)
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "auth") || strings.Contains(lower, "access key") || strings.Contains(lower, "permission") {
		return connectorError(CategoryAuthentication, operation, false, err)
	}
	return connectorError(CategoryUpstream, operation, true, fmt.Errorf("%w", err))
}
