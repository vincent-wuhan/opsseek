package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	docker "opsseek/backend/tool/docker"
	"opsseek/backend/toolcatalog"
)

const maxOutputLogLines = 200

type DockerInfoInput = docker.DockerInfoInput
type ListImagesInput = docker.ListImagesInput
type ListContainersInput = docker.ListContainersInput
type ContainerLogsInput = docker.ContainerLogsInput
type ContainerFileInput = docker.ContainerFileInput
type ContainerInspectInput = docker.ContainerInspectInput
type ContainerListenersInput = docker.ContainerListenersInput
type ContainerStatsInput = docker.ContainerStatsInput
type LogsOutput = docker.LogsOutput
type FileOutput = docker.FileOutput
type DockerInfoOutput = docker.DockerInfoOutput
type ImagesOutput = docker.ImagesOutput
type ContainersOutput = docker.ContainersOutput
type DockerInfoDTO = docker.DockerInfoDTO
type ImageDTO = docker.ImageDTO
type ContainerDTO = docker.ContainerDTO
type ContainerInspectDTO = docker.ContainerInspectDTO
type ContainerListenersOutput = docker.ContainerListenersOutput
type ContainerStatsDTO = docker.ContainerStatsDTO

func RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "docker_health", Description: toolcatalog.Description("docker_health"), InputSchema: toolcatalog.MCPInputSchema("docker_health", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input DockerInfoInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.Health(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_info", Description: toolcatalog.Description("docker_info"), InputSchema: toolcatalog.MCPInputSchema("docker_info", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input DockerInfoInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.Info(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_images", Description: toolcatalog.Description("docker_images"), InputSchema: toolcatalog.MCPInputSchema("docker_images", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ListImagesInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.Images(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_containers", Description: toolcatalog.Description("docker_containers"), InputSchema: toolcatalog.MCPInputSchema("docker_containers", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ListContainersInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.Containers(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_container_logs", Description: toolcatalog.Description("docker_container_logs"), InputSchema: toolcatalog.MCPInputSchema("docker_container_logs", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ContainerLogsInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.ContainerLogs(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_container_file", Description: toolcatalog.Description("docker_container_file"), InputSchema: toolcatalog.MCPInputSchema("docker_container_file", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input docker.ContainerFileInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.ContainerFile(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_container_inspect", Description: toolcatalog.Description("docker_container_inspect"), InputSchema: toolcatalog.MCPInputSchema("docker_container_inspect", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ContainerInspectInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.ContainerInspect(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_container_listeners", Description: toolcatalog.Description("docker_container_listeners"), InputSchema: toolcatalog.MCPInputSchema("docker_container_listeners", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ContainerListenersInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.ContainerListeners(ctx, input)
		return nil, output, err
	})
	mcp.AddTool(s, &mcp.Tool{Name: "docker_container_stats", Description: toolcatalog.Description("docker_container_stats"), InputSchema: toolcatalog.MCPInputSchema("docker_container_stats", docker.InputSchema(nil))}, func(ctx context.Context, _ *mcp.CallToolRequest, input ContainerStatsInput) (*mcp.CallToolResult, any, error) {
		output, err := docker.ContainerStats(ctx, input)
		return nil, output, err
	})
}
