package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	mt "opsseek/backend/tool/mysql"
	"opsseek/backend/toolcatalog"
)

type input struct{ mt.ConnectionInput }
type columnsInput struct {
	mt.ConnectionInput
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
type slowQueriesInput struct {
	mt.ConnectionInput
	Limit      int     `json:"limit,omitempty"`
	MinTotalMS float64 `json:"min_total_ms,omitempty"`
}
type queryInput struct {
	mt.ConnectionInput
	Query    string `json:"query"`
	MaxRows  int    `json:"max_rows,omitempty"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_health", Description: toolcatalog.Description("mysql_health"), InputSchema: toolcatalog.MCPInputSchema("mysql_health", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.HealthOutput, error) {
		o, e := mt.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_status", Description: toolcatalog.Description("mysql_status"), InputSchema: toolcatalog.MCPInputSchema("mysql_status", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.StatusOutput, error) {
		o, e := mt.Status(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_performance", Description: toolcatalog.Description("mysql_performance"), InputSchema: toolcatalog.MCPInputSchema("mysql_performance", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.PerformanceOutput, error) {
		o, e := mt.Performance(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_tables", Description: toolcatalog.Description("mysql_tables"), InputSchema: toolcatalog.MCPInputSchema("mysql_tables", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.TablesOutput, error) {
		o, e := mt.Tables(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_table_columns", Description: toolcatalog.Description("mysql_table_columns"), InputSchema: toolcatalog.MCPInputSchema("mysql_table_columns", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in columnsInput) (*mcp.CallToolResult, mt.TableColumnsOutput, error) {
		o, e := mt.TableColumns(ctx, in.ConnectionInput, mt.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_table_structure", Description: toolcatalog.Description("mysql_table_structure"), InputSchema: toolcatalog.MCPInputSchema("mysql_table_structure", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in columnsInput) (*mcp.CallToolResult, mt.TableStructureOutput, error) {
		o, e := mt.TableStructure(ctx, in.ConnectionInput, mt.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_database_info", Description: toolcatalog.Description("mysql_database_info"), InputSchema: toolcatalog.MCPInputSchema("mysql_database_info", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.DatabaseInfoOutput, error) {
		o, e := mt.DatabaseInfo(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_query", Description: toolcatalog.Description("mysql_query"), InputSchema: toolcatalog.MCPInputSchema("mysql_query", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, mt.ReadOnlyQueryOutput, error) {
		o, e := mt.Query(ctx, in.ConnectionInput, mt.ReadOnlyQueryInput{Query: in.Query, MaxRows: in.MaxRows, MaxBytes: in.MaxBytes})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_slow_queries", Description: toolcatalog.Description("mysql_slow_queries"), InputSchema: toolcatalog.MCPInputSchema("mysql_slow_queries", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in slowQueriesInput) (*mcp.CallToolResult, mt.SlowQueriesOutput, error) {
		o, e := mt.SlowQueries(ctx, in.ConnectionInput, mt.SlowQueriesInput{Limit: in.Limit, MinTotalMS: in.MinTotalMS})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_active_queries", Description: toolcatalog.Description("mysql_active_queries"), InputSchema: toolcatalog.MCPInputSchema("mysql_active_queries", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.ActiveQueriesOutput, error) {
		o, e := mt.ActiveQueries(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_lock_waits", Description: toolcatalog.Description("mysql_lock_waits"), InputSchema: toolcatalog.MCPInputSchema("mysql_lock_waits", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.LockWaitsOutput, error) {
		o, e := mt.LockWaits(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "mysql_connection_stats", Description: toolcatalog.Description("mysql_connection_stats"), InputSchema: toolcatalog.MCPInputSchema("mysql_connection_stats", mt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, mt.ConnectionStatsOutput, error) {
		o, e := mt.ConnectionStats(ctx, in.ConnectionInput)
		return nil, o, e
	})
}
