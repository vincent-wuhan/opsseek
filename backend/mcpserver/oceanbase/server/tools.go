package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	ot "opsseek/backend/tool/oceanbase"
	"opsseek/backend/toolcatalog"
)

type input struct{ ot.ConnectionInput }
type tableInput struct {
	ot.ConnectionInput
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
type slowQueriesInput struct {
	ot.ConnectionInput
	Limit      int     `json:"limit,omitempty"`
	MinTotalMS float64 `json:"min_total_ms,omitempty"`
}
type queryInput struct {
	ot.ConnectionInput
	Query    string `json:"query"`
	MaxRows  int    `json:"max_rows,omitempty"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_health", Description: toolcatalog.Description("oceanbase_health"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_health", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.HealthOutput, error) {
		o, e := ot.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	for _, d := range []struct {
		name, desc string
		fn         func(context.Context, ot.ConnectionInput) (ot.ValuesOutput, error)
	}{{"oceanbase_status", "Read OceanBase server status counters.", ot.Status}, {"oceanbase_performance", "Read OceanBase performance counters and configuration.", ot.Performance}, {"oceanbase_database_info", "Read OceanBase database identity and configuration.", ot.DatabaseInfo}} {
		d := d
		mcp.AddTool(s, &mcp.Tool{Name: d.name, Description: toolcatalog.Description(d.name), InputSchema: toolcatalog.MCPInputSchema(d.name, ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.ValuesOutput, error) {
			o, e := d.fn(ctx, in.ConnectionInput)
			return nil, o, e
		})
	}
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_tables", Description: toolcatalog.Description("oceanbase_tables"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_tables", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.TablesOutput, error) {
		o, e := ot.Tables(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_table_columns", Description: toolcatalog.Description("oceanbase_table_columns"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_table_columns", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in tableInput) (*mcp.CallToolResult, ot.TableColumnsOutput, error) {
		o, e := ot.TableColumns(ctx, in.ConnectionInput, ot.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_table_structure", Description: toolcatalog.Description("oceanbase_table_structure"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_table_structure", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in tableInput) (*mcp.CallToolResult, ot.TableStructureOutput, error) {
		o, e := ot.TableStructure(ctx, in.ConnectionInput, ot.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_query", Description: toolcatalog.Description("oceanbase_query"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_query", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, ot.ReadOnlyQueryOutput, error) {
		o, e := ot.Query(ctx, in.ConnectionInput, ot.ReadOnlyQueryInput{Query: in.Query, MaxRows: in.MaxRows, MaxBytes: in.MaxBytes})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_slow_queries", Description: toolcatalog.Description("oceanbase_slow_queries"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_slow_queries", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in slowQueriesInput) (*mcp.CallToolResult, ot.SlowQueriesOutput, error) {
		o, e := ot.SlowQueries(ctx, in.ConnectionInput, ot.SlowQueriesInput{Limit: in.Limit, MinTotalMS: in.MinTotalMS})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_active_queries", Description: toolcatalog.Description("oceanbase_active_queries"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_active_queries", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.ActiveQueriesOutput, error) {
		o, e := ot.ActiveQueries(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_lock_waits", Description: toolcatalog.Description("oceanbase_lock_waits"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_lock_waits", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.LockWaitsOutput, error) {
		o, e := ot.LockWaits(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oceanbase_connection_stats", Description: toolcatalog.Description("oceanbase_connection_stats"), InputSchema: toolcatalog.MCPInputSchema("oceanbase_connection_stats", ot.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, ot.ConnectionStatsOutput, error) {
		o, e := ot.ConnectionStats(ctx, in.ConnectionInput)
		return nil, o, e
	})
}
