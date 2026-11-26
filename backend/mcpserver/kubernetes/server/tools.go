package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"opsseek/backend/mcpserver/kubernetes/client"
	kt "opsseek/backend/tool/kubernetes"
	"opsseek/backend/toolcatalog"
)

type baseInput struct{ client.ConnectionInput }
type listInput struct {
	client.ConnectionInput
	Namespace string `json:"namespace,omitempty"`
	Filters   string `json:"filters,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Continue  string `json:"continue,omitempty"`
}
type getInput struct {
	client.ConnectionInput
	Resource   string `json:"resource"`
	Namespace  string `json:"namespace,omitempty"`
	ObjectName string `json:"object_name,omitempty"`
}
type searchInput struct {
	client.ConnectionInput
	Resource  string `json:"resource"`
	Keyword   string `json:"keyword"`
	Namespace string `json:"namespace,omitempty"`
	Filters   string `json:"filters,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}
type logsInput struct {
	client.ConnectionInput
	Namespace     string `json:"namespace"`
	Pod           string `json:"pod,omitempty"`
	ContainerName string `json:"container_name,omitempty"`
	Tail          int64  `json:"tail,omitempty"`
	Timestamps    bool   `json:"timestamps,omitempty"`
}
type fileInput struct {
	client.ConnectionInput
	Namespace     string `json:"namespace"`
	Pod           string `json:"pod"`
	ContainerName string `json:"container_name,omitempty"`
	Path          string `json:"path"`
}
type workloadPodsInput struct {
	client.ConnectionInput
	WorkloadKind string `json:"workload_kind"`
	Namespace    string `json:"namespace"`
	WorkloadName string `json:"workload_name"`
	Limit        int    `json:"limit,omitempty"`
}
type podStatInput struct {
	client.ConnectionInput
	Namespace string `json:"namespace,omitempty"`
	Pod       string `json:"pod,omitempty"`
	Filters   string `json:"filters,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Continue  string `json:"continue,omitempty"`
}
type nodeStatInput struct {
	client.ConnectionInput
	Node     string `json:"node,omitempty"`
	Filters  string `json:"filters,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Continue string `json:"continue,omitempty"`
}

func clusterInfoTool(ctx context.Context, _ *mcp.CallToolRequest, in baseInput) (*mcp.CallToolResult, any, error) {
	out, err := kt.ClusterInfo(ctx, in.ConnectionInput)
	return nil, out, err
}

func apiResourcesTool(ctx context.Context, _ *mcp.CallToolRequest, in baseInput) (*mcp.CallToolResult, any, error) {
	out, err := kt.APIResources(ctx, in.ConnectionInput)
	return nil, out, err
}

func RegisterTools(s *mcp.Server) {
	add := func(name string, handler any) {
		switch h := handler.(type) {
		case func(context.Context, *mcp.CallToolRequest, baseInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, listInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, getInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, searchInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, logsInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, fileInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, workloadPodsInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, podStatInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		case func(context.Context, *mcp.CallToolRequest, nodeStatInput) (*mcp.CallToolResult, any, error):
			mcp.AddTool(s, &mcp.Tool{Name: name, Description: toolcatalog.Description(name), InputSchema: toolcatalog.MCPInputSchema(name, kt.InputSchema(nil))}, h)
		}
	}
	add("kubernetes_cluster_info", clusterInfoTool)
	add("kubernetes_api_resources", apiResourcesTool)
	add("kubernetes_resource_search", func(ctx context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.Search(ctx, in.ConnectionInput, in.Resource, in.Namespace, in.Filters, in.Keyword, in.Limit)
		return nil, out, err
	})
	for _, tool := range kt.ListTools() {
		item := tool
		add(item.Name, func(ctx context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, any, error) {
			out, err := kt.List(ctx, in.ConnectionInput, item.Resource, in.Namespace, in.Filters, in.Continue, in.Limit)
			return nil, out, err
		})
	}
	add("kubernetes_workloads", func(ctx context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.Workloads(ctx, in.ConnectionInput, in.Namespace, in.Filters, in.Continue, in.Limit)
		return nil, out, err
	})
	add("kubernetes_workload_pods", func(ctx context.Context, _ *mcp.CallToolRequest, in workloadPodsInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.WorkloadPods(ctx, in.ConnectionInput, in.WorkloadKind, in.Namespace, in.WorkloadName, in.Limit)
		return nil, out, err
	})
	add("kubernetes_pod_stat", func(ctx context.Context, _ *mcp.CallToolRequest, in podStatInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.PodStats(ctx, in.ConnectionInput, in.Namespace, in.Pod, in.Filters, in.Continue, in.Limit)
		return nil, out, err
	})
	add("kubernetes_node_stat", func(ctx context.Context, _ *mcp.CallToolRequest, in nodeStatInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.NodeStats(ctx, in.ConnectionInput, in.Node, in.Filters, in.Continue, in.Limit)
		return nil, out, err
	})
	add("kubernetes_pod_logs", func(ctx context.Context, _ *mcp.CallToolRequest, in logsInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.PodLogs(ctx, in.ConnectionInput, in.Namespace, in.Pod, in.ContainerName, in.Tail, in.Timestamps)
		return nil, out, err
	})
	add("kubernetes_pod_file", func(ctx context.Context, _ *mcp.CallToolRequest, in fileInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.PodFile(ctx, in.ConnectionInput, in.Namespace, in.Pod, in.ContainerName, in.Path)
		return nil, out, err
	})
	add("kubernetes_resource_get", func(ctx context.Context, _ *mcp.CallToolRequest, in getInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.Get(ctx, in.ConnectionInput, in.Resource, in.Namespace, in.ObjectName)
		return nil, out, err
	})
	add("kubernetes_health", func(ctx context.Context, _ *mcp.CallToolRequest, in baseInput) (*mcp.CallToolResult, any, error) {
		out, err := kt.Health(ctx, in.ConnectionInput)
		return nil, out, err
	})
}
