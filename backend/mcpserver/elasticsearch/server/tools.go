package server

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	es "opsseek/backend/tool/elasticsearch"
	"opsseek/backend/toolcatalog"
)

type input struct{ es.ConnectionInput }
type indexInput struct {
	es.ConnectionInput
	Index string `json:"index"`
}
type queryInput struct {
	es.ConnectionInput
	Index  string         `json:"index"`
	Query  map[string]any `json:"query"`
	Source []string       `json:"source,omitempty"`
	Sort   []any          `json:"sort,omitempty"`
	Limit  int            `json:"limit,omitempty"`
}

func RegisterTools(s *mcp.Server) {
	for _, t := range es.ListTools() {
		_ = t
	}
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_health", Description: toolcatalog.Description("elasticsearch_health"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_health", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.Health(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_cluster_info", Description: toolcatalog.Description("elasticsearch_cluster_info"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_cluster_info", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.ClusterInfo(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_nodes", Description: toolcatalog.Description("elasticsearch_nodes"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_nodes", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.Nodes(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_indices", Description: toolcatalog.Description("elasticsearch_indices"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_indices", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.Indices(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_shards", Description: toolcatalog.Description("elasticsearch_shards"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_shards", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.Shards(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_settings", Description: toolcatalog.Description("elasticsearch_settings"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_settings", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.Settings(c)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_index_mapping", Description: toolcatalog.Description("elasticsearch_index_mapping"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_index_mapping", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in indexInput) (*mcp.CallToolResult, any, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, nil, e
		}
		o, e := x.IndexMapping(c, in.Index)
		return nil, o, e
	})
	mcp.AddTool(s, &mcp.Tool{Name: "elasticsearch_query", Description: toolcatalog.Description("elasticsearch_query"), InputSchema: toolcatalog.MCPInputSchema("elasticsearch_query", es.InputSchema(nil))}, func(c context.Context, _ *mcp.CallToolRequest, in queryInput) (*mcp.CallToolResult, es.QueryOutput, error) {
		x, e := es.New(in.ConnectionInput)
		if e != nil {
			return nil, es.QueryOutput{}, e
		}
		o, e := x.Query(c, es.QueryInput{Index: in.Index, Query: in.Query, Source: in.Source, Sort: in.Sort, Limit: in.Limit})
		return nil, o, e
	})
}
