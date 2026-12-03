// Package rocketmq exposes bounded, read-only RocketMQ administration calls.
package rocketmq

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/apache/rocketmq-client-go/v2/admin"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

type ConnectionInput struct {
	NameServerAddrs []string `json:"namesrv_addrs"`
	BrokerAddr      string   `json:"broker_addr,omitempty"`
	AccessKey       string   `json:"access_key,omitempty"`
	SecretKey       string   `json:"secret_key,omitempty"`
	Namespace       string   `json:"namespace,omitempty"`
	TimeoutSeconds  int      `json:"timeout_seconds,omitempty"`
}

type HealthOutput struct {
	NameServerCount int   `json:"namesrv_count"`
	TopicCount      int   `json:"topic_count"`
	LatencyMS       int64 `json:"latency_ms"`
}

type TopicInfo struct {
	Name string `json:"name"`
}
type TopicsOutput struct {
	Topics []TopicInfo `json:"topics"`
}

type TopicRouteInput struct {
	Topic string `json:"topic"`
}
type TopicRouteInfo struct {
	Broker  string `json:"broker"`
	QueueID int    `json:"queue_id"`
}
type TopicRoutesOutput struct {
	Topic  string           `json:"topic"`
	Queues []TopicRouteInfo `json:"queues"`
}

type SubscriptionGroupInfo struct {
	Name          string `json:"name"`
	ConsumeEnable bool   `json:"consume_enable"`
	RetryMaxTimes int    `json:"retry_max_times"`
}
type SubscriptionGroupsOutput struct {
	Broker string                  `json:"broker"`
	Groups []SubscriptionGroupInfo `json:"groups"`
}

type ToolInfo struct{ Name, Description string }

var tools = []ToolInfo{
	{"rocketmq_health", "检查 RocketMQ NameServer 连通性并返回有界主题汇总。"},
	{"rocketmq_topics", "列出有界的 RocketMQ Topic。"},
	{"rocketmq_topic_routes", "读取指定 RocketMQ Topic 的队列路由。"},
	{"rocketmq_subscription_groups", "通过已配置 Broker 列出 RocketMQ 订阅组。"},
}

func ListTools() []ToolInfo { return append([]ToolInfo(nil), tools...) }

func InputSchema(extra map[string]any) map[string]any {
	properties := map[string]any{
		"namesrv_addrs":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": 1},
		"broker_addr":     map[string]any{"type": "string"},
		"access_key":      map[string]any{"type": "string"},
		"secret_key":      map[string]any{"type": "string"},
		"namespace":       map[string]any{"type": "string"},
		"timeout_seconds": map[string]any{"type": "integer", "minimum": 1, "maximum": 300},
	}
	for key, value := range extra {
		properties[key] = value
	}
	return map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
}

func open(in ConnectionInput) (admin.Admin, error) {
	addresses := make([]string, 0, len(in.NameServerAddrs))
	for _, address := range in.NameServerAddrs {
		if address = strings.TrimSpace(address); address != "" {
			addresses = append(addresses, address)
		}
	}
	if len(addresses) == 0 {
		return nil, errors.New("at least one NameServer address is required")
	}
	if (strings.TrimSpace(in.AccessKey) == "") != (in.SecretKey == "") {
		return nil, errors.New("access key and secret key must be configured together")
	}
	options := []admin.AdminOption{admin.WithResolver(primitive.NewPassthroughResolver(addresses))}
	if namespace := strings.TrimSpace(in.Namespace); namespace != "" {
		options = append(options, admin.WithNamespace(namespace))
	}
	if strings.TrimSpace(in.AccessKey) != "" {
		options = append(options, admin.WithCredentials(primitive.Credentials{AccessKey: strings.TrimSpace(in.AccessKey), SecretKey: in.SecretKey}))
	}
	return admin.NewAdmin(options...)
}

func Health(ctx context.Context, in ConnectionInput) (HealthOutput, error) {
	started := time.Now()
	ctx, cancel := withTimeout(ctx, in.TimeoutSeconds)
	defer cancel()
	client, err := open(in)
	if err != nil {
		return HealthOutput{}, err
	}
	defer client.Close()
	topics, err := client.FetchAllTopicList(ctx)
	if err != nil {
		return HealthOutput{}, err
	}
	return HealthOutput{NameServerCount: len(nonEmpty(in.NameServerAddrs)), TopicCount: len(topics.TopicList), LatencyMS: time.Since(started).Milliseconds()}, nil
}

func Topics(ctx context.Context, in ConnectionInput) (TopicsOutput, error) {
	ctx, cancel := withTimeout(ctx, in.TimeoutSeconds)
	defer cancel()
	client, err := open(in)
	if err != nil {
		return TopicsOutput{}, err
	}
	defer client.Close()
	list, err := client.FetchAllTopicList(ctx)
	if err != nil {
		return TopicsOutput{}, err
	}
	names := nonEmpty(list.TopicList)
	sort.Strings(names)
	if len(names) > 1000 {
		names = names[:1000]
	}
	output := TopicsOutput{Topics: make([]TopicInfo, 0, len(names))}
	for _, name := range names {
		output.Topics = append(output.Topics, TopicInfo{Name: name})
	}
	return output, nil
}

func TopicRoutes(ctx context.Context, in ConnectionInput, input TopicRouteInput) (TopicRoutesOutput, error) {
	topic := strings.TrimSpace(input.Topic)
	if topic == "" {
		return TopicRoutesOutput{}, errors.New("topic is required")
	}
	client, err := open(in)
	ctx, cancel := withTimeout(ctx, in.TimeoutSeconds)
	defer cancel()
	if err != nil {
		return TopicRoutesOutput{}, err
	}
	defer client.Close()
	queues, err := client.FetchPublishMessageQueues(ctx, topic)
	if err != nil {
		return TopicRoutesOutput{}, err
	}
	output := TopicRoutesOutput{Topic: topic, Queues: make([]TopicRouteInfo, 0, len(queues))}
	for _, queue := range queues {
		output.Queues = append(output.Queues, TopicRouteInfo{Broker: queue.BrokerName, QueueID: queue.QueueId})
	}
	sort.Slice(output.Queues, func(i, j int) bool {
		if output.Queues[i].Broker != output.Queues[j].Broker {
			return output.Queues[i].Broker < output.Queues[j].Broker
		}
		return output.Queues[i].QueueID < output.Queues[j].QueueID
	})
	return output, nil
}

func SubscriptionGroups(ctx context.Context, in ConnectionInput) (SubscriptionGroupsOutput, error) {
	broker := strings.TrimSpace(in.BrokerAddr)
	if broker == "" {
		return SubscriptionGroupsOutput{}, errors.New("broker_addr is required to list subscription groups")
	}
	client, err := open(in)
	ctx, cancel := withTimeout(ctx, in.TimeoutSeconds)
	defer cancel()
	if err != nil {
		return SubscriptionGroupsOutput{}, err
	}
	defer client.Close()
	timeout := 10 * time.Second
	if in.TimeoutSeconds > 0 {
		timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	groups, err := client.GetAllSubscriptionGroup(ctx, broker, timeout)
	if err != nil {
		return SubscriptionGroupsOutput{}, err
	}
	output := SubscriptionGroupsOutput{Broker: broker, Groups: make([]SubscriptionGroupInfo, 0, len(groups.SubscriptionGroupTable))}
	for name, group := range groups.SubscriptionGroupTable {
		output.Groups = append(output.Groups, SubscriptionGroupInfo{Name: name, ConsumeEnable: group.ConsumeEnable, RetryMaxTimes: group.RetryMaxTimes})
	}
	sort.Slice(output.Groups, func(i, j int) bool { return output.Groups[i].Name < output.Groups[j].Name })
	if len(output.Groups) > 1000 {
		output.Groups = output.Groups[:1000]
	}
	return output, nil
}

func nonEmpty(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func withTimeout(ctx context.Context, seconds int) (context.Context, context.CancelFunc) {
	if seconds <= 0 {
		seconds = 10
	}
	return context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
}
