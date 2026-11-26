package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	pt "opsseek/backend/tool/postgresql"
	"opsseek/backend/toolcatalog"
)

type input struct{ pt.ConnectionInput }
type columnsInput struct {
	pt.ConnectionInput
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
type lookupInput struct {
	pt.ConnectionInput
	Table string `json:"table"`
}
type slowQueriesInput struct {
	pt.ConnectionInput
	Limit      int     `json:"limit,omitempty"`
	MinTotalMS float64 `json:"min_total_ms,omitempty"`
}
type explainInput struct {
	pt.ConnectionInput
	Schema string `json:"schema,omitempty"`
	Query  string `json:"query"`
}
type queryInput struct {
	pt.ConnectionInput
	Query    string `json:"query"`
	MaxRows  int    `json:"max_rows,omitempty"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_health", Description: toolcatalog.Description("postgresql_health"), InputSchema: toolcatalog.MCPInputSchema("postgresql_health", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.HealthOutput, error) {
		o, e := pt.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_sessions", Description: toolcatalog.Description("postgresql_sessions"), InputSchema: toolcatalog.MCPInputSchema("postgresql_sessions", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.SessionsOutput, error) {
		o, e := pt.Sessions(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_long_running_queries", Description: toolcatalog.Description("postgresql_long_running_queries"), InputSchema: toolcatalog.MCPInputSchema("postgresql_long_running_queries", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.LongRunningQueriesOutput, error) {
		o, e := pt.LongRunningQueries(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_locks", Description: toolcatalog.Description("postgresql_locks"), InputSchema: toolcatalog.MCPInputSchema("postgresql_locks", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.LocksOutput, error) {
		o, e := pt.Locks(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_replication", Description: toolcatalog.Description("postgresql_replication"), InputSchema: toolcatalog.MCPInputSchema("postgresql_replication", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.ReplicationOutput, error) {
		o, e := pt.Replication(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_capacity", Description: toolcatalog.Description("postgresql_capacity"), InputSchema: toolcatalog.MCPInputSchema("postgresql_capacity", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.CapacityOutput, error) {
		o, e := pt.Capacity(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_tables", Description: toolcatalog.Description("postgresql_tables"), InputSchema: toolcatalog.MCPInputSchema("postgresql_tables", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.TablesOutput, error) {
		o, e := pt.Tables(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_performance", Description: toolcatalog.Description("postgresql_performance"), InputSchema: toolcatalog.MCPInputSchema("postgresql_performance", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.PerformanceOutput, error) {
		o, e := pt.Performance(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_vacuum", Description: toolcatalog.Description("postgresql_vacuum"), InputSchema: toolcatalog.MCPInputSchema("postgresql_vacuum", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.VacuumOutput, error) {
		o, e := pt.Vacuum(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_extensions", Description: toolcatalog.Description("postgresql_extensions"), InputSchema: toolcatalog.MCPInputSchema("postgresql_extensions", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.ExtensionsOutput, error) {
		o, e := pt.Extensions(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_database_info", Description: toolcatalog.Description("postgresql_database_info"), InputSchema: toolcatalog.MCPInputSchema("postgresql_database_info", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.DatabaseInfoOutput, error) {
		o, e := pt.DatabaseInfo(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_table_columns", Description: toolcatalog.Description("postgresql_table_columns"), InputSchema: toolcatalog.MCPInputSchema("postgresql_table_columns", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in columnsInput) (*mcp.CallToolResult, pt.TableColumnsOutput, error) {
		o, e := pt.TableColumns(ctx, in.ConnectionInput, pt.TableColumnsInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_table_structure", Description: toolcatalog.Description("postgresql_table_structure"), InputSchema: toolcatalog.MCPInputSchema("postgresql_table_structure", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in columnsInput) (*mcp.CallToolResult, pt.TableStructureOutput, error) {
		o, e := pt.TableStructure(ctx, in.ConnectionInput, pt.TableStructureInput{Schema: in.Schema, Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_table_schema_lookup", Description: toolcatalog.Description("postgresql_table_schema_lookup"), InputSchema: toolcatalog.MCPInputSchema("postgresql_table_schema_lookup", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in lookupInput) (*mcp.CallToolResult, pt.SchemaLookupOutput, error) {
		o, e := pt.TableSchemaLookup(ctx, in.ConnectionInput, pt.SchemaLookupInput{Table: in.Table})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_slow_queries", Description: toolcatalog.Description("postgresql_slow_queries"), InputSchema: toolcatalog.MCPInputSchema("postgresql_slow_queries", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in slowQueriesInput) (*mcp.CallToolResult, pt.SlowQueriesOutput, error) {
		o, e := pt.SlowQueries(ctx, in.ConnectionInput, pt.SlowQueriesInput{Limit: in.Limit, MinTotalMS: in.MinTotalMS})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_query", Description: toolcatalog.Description("postgresql_query"), InputSchema: toolcatalog.MCPInputSchema("postgresql_query", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, pt.ReadOnlyQueryOutput, error) {
		o, e := pt.Query(ctx, in.ConnectionInput, pt.ReadOnlyQueryInput{Query: in.Query, MaxRows: in.MaxRows, MaxBytes: in.MaxBytes})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_explain", Description: toolcatalog.Description("postgresql_explain"), InputSchema: toolcatalog.MCPInputSchema("postgresql_explain", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in explainInput) (*mcp.CallToolResult, pt.ExplainOutput, error) {
		o, e := pt.Explain(ctx, in.ConnectionInput, pt.ExplainInput{Schema: in.Schema, Query: in.Query})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_active_queries", Description: toolcatalog.Description("postgresql_active_queries"), InputSchema: toolcatalog.MCPInputSchema("postgresql_active_queries", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.ActiveQueriesOutput, error) {
		o, e := pt.ActiveQueries(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_lock_waits", Description: toolcatalog.Description("postgresql_lock_waits"), InputSchema: toolcatalog.MCPInputSchema("postgresql_lock_waits", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.LockWaitsOutput, error) {
		o, e := pt.LockWaits(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_vacuum_table_stats", Description: toolcatalog.Description("postgresql_vacuum_table_stats"), InputSchema: toolcatalog.MCPInputSchema("postgresql_vacuum_table_stats", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.VacuumTableStatsOutput, error) {
		o, e := pt.VacuumTableStats(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_connection_stats", Description: toolcatalog.Description("postgresql_connection_stats"), InputSchema: toolcatalog.MCPInputSchema("postgresql_connection_stats", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.ConnectionStatsOutput, error) {
		o, e := pt.ConnectionStats(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_connection_groups", Description: toolcatalog.Description("postgresql_connection_groups"), InputSchema: toolcatalog.MCPInputSchema("postgresql_connection_groups", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.ConnectionGroupsOutput, error) {
		o, e := pt.ConnectionGroups(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "postgresql_idle_sessions", Description: toolcatalog.Description("postgresql_idle_sessions"), InputSchema: toolcatalog.MCPInputSchema("postgresql_idle_sessions", pt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, pt.IdleSessionsOutput, error) {
		o, e := pt.IdleSessions(ctx, in.ConnectionInput)
		return nil, o, e
	})
}
