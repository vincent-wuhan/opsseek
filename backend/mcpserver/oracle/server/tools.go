package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"opsseek/backend/tool/oracle"
	"opsseek/backend/toolcatalog"
)

type input struct{ oracle.ConnectionInput }
type tableInput struct {
	oracle.ConnectionInput
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
type slowQueriesInput struct {
	oracle.ConnectionInput
	Limit      int     `json:"limit,omitempty"`
	MinTotalMS float64 `json:"min_total_ms,omitempty"`
}
type queryInput struct {
	oracle.ConnectionInput
	Query    string `json:"query"`
	MaxRows  int    `json:"max_rows,omitempty"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_health", Description: toolcatalog.Description("oracle_health"), InputSchema: toolcatalog.MCPInputSchema("oracle_health", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.HealthOutput, error) {
		o, e := oracle.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_status", Description: toolcatalog.Description("oracle_status"), InputSchema: toolcatalog.MCPInputSchema("oracle_status", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.StatusOutput, error) {
		o, e := oracle.Status(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_performance", Description: toolcatalog.Description("oracle_performance"), InputSchema: toolcatalog.MCPInputSchema("oracle_performance", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.PerformanceOutput, error) {
		o, e := oracle.Performance(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_database_info", Description: toolcatalog.Description("oracle_database_info"), InputSchema: toolcatalog.MCPInputSchema("oracle_database_info", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.DatabaseInfoOutput, error) {
		o, e := oracle.DatabaseInfo(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_tables", Description: toolcatalog.Description("oracle_tables"), InputSchema: toolcatalog.MCPInputSchema("oracle_tables", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.TablesOutput, error) {
		o, e := oracle.Tables(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_table_columns", Description: toolcatalog.Description("oracle_table_columns"), InputSchema: toolcatalog.MCPInputSchema("oracle_table_columns", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in tableInput) (*mcp.CallToolResult, oracle.TableColumnsOutput, error) {
		o, e := oracle.TableColumns(ctx, in.ConnectionInput, oracle.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_table_structure", Description: toolcatalog.Description("oracle_table_structure"), InputSchema: toolcatalog.MCPInputSchema("oracle_table_structure", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in tableInput) (*mcp.CallToolResult, oracle.TableStructureOutput, error) {
		o, e := oracle.TableStructure(ctx, in.ConnectionInput, oracle.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_query", Description: toolcatalog.Description("oracle_query"), InputSchema: toolcatalog.MCPInputSchema("oracle_query", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, oracle.ReadOnlyQueryOutput, error) {
		o, e := oracle.Query(ctx, in.ConnectionInput, oracle.ReadOnlyQueryInput{Query: in.Query, MaxRows: in.MaxRows, MaxBytes: in.MaxBytes})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_slow_queries", Description: toolcatalog.Description("oracle_slow_queries"), InputSchema: toolcatalog.MCPInputSchema("oracle_slow_queries", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in slowQueriesInput) (*mcp.CallToolResult, oracle.SlowQueriesOutput, error) {
		o, e := oracle.SlowQueries(ctx, in.ConnectionInput, oracle.SlowQueriesInput{Limit: in.Limit, MinTotalMS: in.MinTotalMS})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_active_queries", Description: toolcatalog.Description("oracle_active_queries"), InputSchema: toolcatalog.MCPInputSchema("oracle_active_queries", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.ActiveQueriesOutput, error) {
		o, e := oracle.ActiveQueries(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_lock_waits", Description: toolcatalog.Description("oracle_lock_waits"), InputSchema: toolcatalog.MCPInputSchema("oracle_lock_waits", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.LockWaitsOutput, error) {
		o, e := oracle.LockWaits(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "oracle_connection_stats", Description: toolcatalog.Description("oracle_connection_stats"), InputSchema: toolcatalog.MCPInputSchema("oracle_connection_stats", oracle.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, oracle.ConnectionStatsOutput, error) {
		o, e := oracle.ConnectionStats(ctx, in.ConnectionInput)
		return nil, o, e
	})
}
