package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	kt "opsseek/backend/tool/kafka"
	"opsseek/backend/toolcatalog"
)

type input struct{ kt.ConnectionInput }
type topicInput struct {
	kt.ConnectionInput
	Topic string `json:"topic"`
}
type lagInput struct {
	kt.ConnectionInput
	Limit int `json:"limit,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_health", Description: toolcatalog.Description("kafka_health"), InputSchema: toolcatalog.MCPInputSchema("kafka_health", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, kt.HealthOutput, error) {
		o, e := kt.Health(c, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_brokers", Description: toolcatalog.Description("kafka_brokers"), InputSchema: toolcatalog.MCPInputSchema("kafka_brokers", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, kt.BrokersOutput, error) {
		o, e := kt.Brokers(c, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_topics", Description: toolcatalog.Description("kafka_topics"), InputSchema: toolcatalog.MCPInputSchema("kafka_topics", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, kt.TopicsOutput, error) {
		o, e := kt.Topics(c, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_consumer_groups", Description: toolcatalog.Description("kafka_consumer_groups"), InputSchema: toolcatalog.MCPInputSchema("kafka_consumer_groups", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, kt.ConsumerGroupsOutput, error) {
		o, e := kt.ConsumerGroups(c, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_consumer_lag", Description: toolcatalog.Description("kafka_consumer_lag"), InputSchema: toolcatalog.MCPInputSchema("kafka_consumer_lag", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in lagInput) (*mcp.CallToolResult, kt.ConsumerLagOutput, error) {
		o, e := kt.ConsumerLag(c, in.ConnectionInput, kt.ConsumerLagInput{Limit: in.Limit})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_cluster_info", Description: toolcatalog.Description("kafka_cluster_info"), InputSchema: toolcatalog.MCPInputSchema("kafka_cluster_info", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, kt.ClusterInfoOutput, error) {
		o, e := kt.ClusterInfo(c, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "kafka_topic_partitions", Description: toolcatalog.Description("kafka_topic_partitions"), InputSchema: toolcatalog.MCPInputSchema("kafka_topic_partitions", kt.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in topicInput) (*mcp.CallToolResult, kt.TopicPartitionsOutput, error) {
		o, e := kt.TopicPartitions(c, in.ConnectionInput, kt.TopicPartitionsInput{Topic: in.Topic})
		return nil, o, e
	})
}
