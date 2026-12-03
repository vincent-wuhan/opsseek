package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	rmq "opsseek/backend/tool/rocketmq"
	"opsseek/backend/toolcatalog"
)

type input struct{ rmq.ConnectionInput }
type topicInput struct {
	rmq.ConnectionInput
	Topic string `json:"topic"`
}

func RegisterTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "rocketmq_health", Description: toolcatalog.Description("rocketmq_health"), InputSchema: toolcatalog.MCPInputSchema("rocketmq_health", rmq.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rmq.HealthOutput, error) {
		out, err := rmq.Health(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "rocketmq_topics", Description: toolcatalog.Description("rocketmq_topics"), InputSchema: toolcatalog.MCPInputSchema("rocketmq_topics", rmq.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rmq.TopicsOutput, error) {
		out, err := rmq.Topics(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "rocketmq_topic_routes", Description: toolcatalog.Description("rocketmq_topic_routes"), InputSchema: toolcatalog.MCPInputSchema("rocketmq_topic_routes", rmq.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in topicInput) (*mcp.CallToolResult, rmq.TopicRoutesOutput, error) {
		out, err := rmq.TopicRoutes(ctx, in.ConnectionInput, rmq.TopicRouteInput{Topic: in.Topic})
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "rocketmq_subscription_groups", Description: toolcatalog.Description("rocketmq_subscription_groups"), InputSchema: toolcatalog.MCPInputSchema("rocketmq_subscription_groups", rmq.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rmq.SubscriptionGroupsOutput, error) {
		out, err := rmq.SubscriptionGroups(ctx, in.ConnectionInput)
		return nil, out, err
	})
}
