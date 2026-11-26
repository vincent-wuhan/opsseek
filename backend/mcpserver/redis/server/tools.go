package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	rt "opsseek/backend/tool/redis"
	"opsseek/backend/toolcatalog"
)

type input struct{ rt.ConnectionInput }
type queryInput struct {
	rt.ConnectionInput
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "redis_health", Description: toolcatalog.Description("redis_health"), InputSchema: toolcatalog.MCPInputSchema("redis_health", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.HealthOutput, error) {
		o, e := rt.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_memory", Description: toolcatalog.Description("redis_memory"), InputSchema: toolcatalog.MCPInputSchema("redis_memory", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.ValuesOutput, error) {
		o, e := rt.Memory(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_clients", Description: toolcatalog.Description("redis_clients"), InputSchema: toolcatalog.MCPInputSchema("redis_clients", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.ValuesOutput, error) {
		o, e := rt.Clients(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_replication", Description: toolcatalog.Description("redis_replication"), InputSchema: toolcatalog.MCPInputSchema("redis_replication", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.ValuesOutput, error) {
		o, e := rt.Replication(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_slowlog", Description: toolcatalog.Description("redis_slowlog"), InputSchema: toolcatalog.MCPInputSchema("redis_slowlog", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.SlowlogOutput, error) {
		o, e := rt.Slowlog(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_database_info", Description: toolcatalog.Description("redis_database_info"), InputSchema: toolcatalog.MCPInputSchema("redis_database_info", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, rt.DatabaseInfoOutput, error) {
		o, e := rt.DatabaseInfo(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "redis_query", Description: toolcatalog.Description("redis_query"), InputSchema: toolcatalog.MCPInputSchema("redis_query", rt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, rt.QueryOutput, error) {
		o, e := rt.Query(ctx, in.ConnectionInput, rt.QueryInput{Command: in.Command, Arguments: in.Arguments})
		return nil, o, e
	})
}
