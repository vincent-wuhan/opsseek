package server

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	natstool "opsseek/backend/tool/nats"
	"opsseek/backend/toolcatalog"
)

type input struct {
	natstool.ConnectionInput
	Stream   string `json:"stream,omitempty"`
	Consumer string `json:"consumer,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

func RegisterTools(server *mcp.Server) {
	for _, info := range natstool.ListTools() {
		name := info.Name
		mcp.AddTool(server, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, natstool.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, value input) (*mcp.CallToolResult, any, error) {
			connection := connectionFromEnv(value.ConnectionInput)
			switch name {
			case "nats_health":
				output, err := natstool.Health(ctx, connection)
				return nil, output, err
			case "nats_server_info":
				output, err := natstool.ServerInfo(ctx, connection)
				return nil, output, err
			case "nats_connections":
				output, err := natstool.Connections(ctx, connection)
				return nil, output, err
			case "nats_jetstream_status":
				output, err := natstool.JetStreamStatus(ctx, connection)
				return nil, output, err
			case "nats_streams":
				output, err := natstool.Streams(ctx, connection, value.Limit)
				return nil, output, err
			case "nats_stream_info":
				output, err := natstool.StreamInfo(ctx, connection, value.Stream)
				return nil, output, err
			case "nats_consumers":
				output, err := natstool.Consumers(ctx, connection, value.Stream, value.Limit)
				return nil, output, err
			case "nats_consumer_info":
				output, err := natstool.ConsumerInfo(ctx, connection, value.Stream, value.Consumer)
				return nil, output, err
			}
			return nil, nil, nil
		})
	}
}

func connectionFromEnv(input natstool.ConnectionInput) natstool.ConnectionInput {
	if strings.TrimSpace(input.URL) == "" {
		input.URL = strings.TrimSpace(os.Getenv("NATS_MCP_NATS_URL"))
	}
	if strings.TrimSpace(input.MonitoringURL) == "" {
		input.MonitoringURL = strings.TrimSpace(os.Getenv("NATS_MCP_MONITORING_URL"))
	}
	if strings.TrimSpace(input.Username) == "" {
		input.Username = strings.TrimSpace(os.Getenv("NATS_MCP_USERNAME"))
	}
	if input.Password == "" {
		input.Password = os.Getenv("NATS_MCP_PASSWORD")
	}
	if input.Token == "" {
		input.Token = os.Getenv("NATS_MCP_TOKEN")
	}
	if input.TimeoutSeconds == 0 {
		if value, err := strconv.Atoi(strings.TrimSpace(os.Getenv("NATS_MCP_TIMEOUT_SECONDS"))); err == nil && value > 0 {
			input.TimeoutSeconds = value
		}
	}
	if value, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("NATS_MCP_TLS_INSECURE"))); err == nil {
		input.TLSInsecure = input.TLSInsecure || value
	}
	return input
}
