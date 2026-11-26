package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	tt "opsseek/backend/tool/tongrds"
	"opsseek/backend/toolcatalog"
)

type input struct{ tt.ConnectionInput }
type queryInput struct {
	tt.ConnectionInput
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

func RegisterTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_health", Description: toolcatalog.Description("tongrds_health"), InputSchema: toolcatalog.MCPInputSchema("tongrds_health", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.HealthOutput, error) {
		out, err := tt.Health(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_memory", Description: toolcatalog.Description("tongrds_memory"), InputSchema: toolcatalog.MCPInputSchema("tongrds_memory", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.ValuesOutput, error) {
		out, err := tt.Memory(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_clients", Description: toolcatalog.Description("tongrds_clients"), InputSchema: toolcatalog.MCPInputSchema("tongrds_clients", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.ValuesOutput, error) {
		out, err := tt.Clients(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_replication", Description: toolcatalog.Description("tongrds_replication"), InputSchema: toolcatalog.MCPInputSchema("tongrds_replication", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.ValuesOutput, error) {
		out, err := tt.Replication(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_slowlog", Description: toolcatalog.Description("tongrds_slowlog"), InputSchema: toolcatalog.MCPInputSchema("tongrds_slowlog", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.SlowlogOutput, error) {
		out, err := tt.Slowlog(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_database_info", Description: toolcatalog.Description("tongrds_database_info"), InputSchema: toolcatalog.MCPInputSchema("tongrds_database_info", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, tt.DatabaseInfoOutput, error) {
		out, err := tt.DatabaseInfo(ctx, in.ConnectionInput)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "tongrds_query", Description: toolcatalog.Description("tongrds_query"), InputSchema: toolcatalog.MCPInputSchema("tongrds_query", tt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, tt.QueryOutput, error) {
		out, err := tt.Query(ctx, in.ConnectionInput, tt.QueryInput{Command: in.Command, Arguments: in.Arguments})
		return nil, out, err
	})
}
