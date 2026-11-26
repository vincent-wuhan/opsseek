package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	host "opsseek/backend/tool/host"
	"opsseek/backend/toolcatalog"
)

type HostInfoInput = host.InfoInput
type HostMetricsInput = host.MetricsInput
type HostProcessesInput = host.ProcessesInput
type HostListenersInput = host.ListenersInput
type HostFileLogsInput = host.FileLogsInput
type HostInfoOutput = host.InfoOutput
type HostMetricsOutput = host.MetricsOutput
type HostProcessesOutput = host.ProcessesOutput
type HostListenersOutput = host.ListenersOutput
type HostFileLogsOutput = host.FileLogsOutput
type HostHealthOutput = host.HealthOutput

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "host_info", Description: toolcatalog.Description("host_info"), InputSchema: toolcatalog.MCPInputSchema("host_info", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input HostInfoInput) (*mcp.CallToolResult, any, error) {
		output, err := host.Info(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "host_metrics", Description: toolcatalog.Description("host_metrics"), InputSchema: toolcatalog.MCPInputSchema("host_metrics", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input HostMetricsInput) (*mcp.CallToolResult, any, error) {
		output, err := host.Metrics(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "host_processes", Description: toolcatalog.Description("host_processes"), InputSchema: toolcatalog.MCPInputSchema("host_processes", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input HostProcessesInput) (*mcp.CallToolResult, any, error) {
		output, err := host.Processes(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "host_process_listeners", Description: toolcatalog.Description("host_process_listeners"), InputSchema: toolcatalog.MCPInputSchema("host_process_listeners", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input HostListenersInput) (*mcp.CallToolResult, any, error) {
		output, err := host.Listeners(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "host_file_logs", Description: toolcatalog.Description("host_file_logs"), InputSchema: toolcatalog.MCPInputSchema("host_file_logs", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input HostFileLogsInput) (*mcp.CallToolResult, any, error) {
		output, err := host.FileLogs(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "host_health", Description: toolcatalog.Description("host_health"), InputSchema: toolcatalog.MCPInputSchema("host_health", host.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input host.ConnectionInput) (*mcp.CallToolResult, any, error) {
		output, err := host.Health(ctx, input)
		return nil, output, err
	})
}
