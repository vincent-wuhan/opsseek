// Package tongrds exposes the Redis-compatible, read-only TongRDS toolkit.
package tongrds

import (
	"context"

	rt "opsseek/backend/tool/redis"
)

type ConnectionInput = rt.ConnectionInput
type HealthOutput = rt.HealthOutput
type ValuesOutput = rt.ValuesOutput
type SlowlogEntry = rt.SlowlogEntry
type SlowlogOutput = rt.SlowlogOutput
type DatabaseInfoOutput = rt.DatabaseInfoOutput
type QueryInput = rt.QueryInput
type QueryOutput = rt.QueryOutput
type ToolInfo = rt.ToolInfo

var tools = []ToolInfo{
	{Name: "tongrds_health", Description: "检查 TongRDS 的连接状态与服务健康状况。"},
	{Name: "tongrds_memory", Description: "读取 TongRDS 内存统计。"},
	{Name: "tongrds_clients", Description: "读取 TongRDS 客户端统计。"},
	{Name: "tongrds_replication", Description: "读取 TongRDS 复制状态。"},
	{Name: "tongrds_slowlog", Description: "读取数量受限的 TongRDS 最新慢日志条目。"},
	{Name: "tongrds_database_info", Description: "读取 TongRDS 键空间和所选数据库信息。"},
	{Name: "tongrds_query", Description: "执行一条有界且位于只读白名单中的 TongRDS 命令。"},
}

func ListTools() []ToolInfo                           { return append([]ToolInfo(nil), tools...) }
func InputSchema(extra map[string]any) map[string]any { return rt.InputSchema(extra) }

func Health(ctx context.Context, in ConnectionInput) (HealthOutput, error) {
	return rt.Health(ctx, in)
}
func Memory(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return rt.Memory(ctx, in)
}
func Clients(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return rt.Clients(ctx, in)
}
func Replication(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return rt.Replication(ctx, in)
}
func Slowlog(ctx context.Context, in ConnectionInput) (SlowlogOutput, error) {
	return rt.Slowlog(ctx, in)
}
func DatabaseInfo(ctx context.Context, in ConnectionInput) (DatabaseInfoOutput, error) {
	return rt.DatabaseInfo(ctx, in)
}
func Query(ctx context.Context, in ConnectionInput, input QueryInput) (QueryOutput, error) {
	return rt.Query(ctx, in, input)
}
