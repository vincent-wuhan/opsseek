package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	nt "opsseek/backend/tool/nacos"
	"opsseek/backend/toolcatalog"
)

type input struct{ nt.ConnectionInput }
type servicesInput struct {
	nt.ConnectionInput
	NamespaceID string `json:"namespace_id,omitempty"`
	GroupName   string `json:"group_name,omitempty"`
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
}
type instancesInput struct {
	nt.ConnectionInput
	ServiceName string `json:"service_name"`
	GroupName   string `json:"group_name,omitempty"`
	NamespaceID string `json:"namespace_id,omitempty"`
	HealthyOnly bool   `json:"healthy_only,omitempty"`
}
type configsInput struct {
	nt.ConnectionInput
	NamespaceID string `json:"namespace_id,omitempty"`
	GroupName   string `json:"group_name,omitempty"`
	Search      string `json:"search,omitempty"`
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
}
type detailInput struct {
	nt.ConnectionInput
	DataID      string `json:"data_id"`
	GroupName   string `json:"group_name,omitempty"`
	NamespaceID string `json:"namespace_id,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_health", Description: toolcatalog.Description("nacos_health"), InputSchema: toolcatalog.MCPInputSchema("nacos_health", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_server_state", Description: toolcatalog.Description("nacos_server_state"), InputSchema: toolcatalog.MCPInputSchema("nacos_server_state", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.Health(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_namespaces", Description: toolcatalog.Description("nacos_namespaces"), InputSchema: toolcatalog.MCPInputSchema("nacos_namespaces", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.Namespaces(ctx, in.ConnectionInput)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_services", Description: toolcatalog.Description("nacos_services"), InputSchema: toolcatalog.MCPInputSchema("nacos_services", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in servicesInput) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.Services(ctx, in.ConnectionInput, nt.ServicesInput{NamespaceID: in.NamespaceID, GroupName: in.GroupName, Page: in.Page, PageSize: in.PageSize})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_service_instances", Description: toolcatalog.Description("nacos_service_instances"), InputSchema: toolcatalog.MCPInputSchema("nacos_service_instances", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in instancesInput) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.ServiceInstances(ctx, in.ConnectionInput, nt.ServiceInstancesInput{ServiceName: in.ServiceName, GroupName: in.GroupName, NamespaceID: in.NamespaceID, HealthyOnly: in.HealthyOnly})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_configs", Description: toolcatalog.Description("nacos_configs"), InputSchema: toolcatalog.MCPInputSchema("nacos_configs", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in configsInput) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.Configs(ctx, in.ConnectionInput, nt.ConfigsInput{NamespaceID: in.NamespaceID, GroupName: in.GroupName, Search: in.Search, Page: in.Page, PageSize: in.PageSize})
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "nacos_config_detail", Description: toolcatalog.Description("nacos_config_detail"), InputSchema: toolcatalog.MCPInputSchema("nacos_config_detail", nt.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, in detailInput) (*mcp.CallToolResult, nt.JSONOutput, error) {
		o, e := nt.ConfigDetail(ctx, in.ConnectionInput, nt.ConfigDetailInput{DataID: in.DataID, GroupName: in.GroupName, NamespaceID: in.NamespaceID})
		return nil, o, e
	})
}
