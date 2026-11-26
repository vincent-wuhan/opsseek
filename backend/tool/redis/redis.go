package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	client "github.com/redis/go-redis/v9"
)

type ConnectionInput struct {
	Host           string `json:"host,omitempty"`
	Port           int    `json:"port,omitempty"`
	Database       int    `json:"database,omitempty"`
	Username       string `json:"username,omitempty"`
	Password       string `json:"password,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

type HealthOutput struct {
	Version   string `json:"version"`
	Mode      string `json:"mode"`
	Role      string `json:"role"`
	LatencyMS int64  `json:"latency_ms"`
}
type ValuesOutput struct {
	Values map[string]any `json:"values"`
}
type SlowlogEntry struct {
	ID         int64  `json:"id"`
	Timestamp  int64  `json:"timestamp"`
	DurationUS int64  `json:"duration_us"`
	Command    string `json:"command"`
}
type SlowlogOutput struct {
	Entries []SlowlogEntry `json:"entries"`
}
type DatabaseInfoOutput struct {
	Database int            `json:"database"`
	Keyspace map[string]any `json:"keyspace"`
	Keys     int64          `json:"keys"`
}
type QueryInput struct {
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}
type QueryOutput struct {
	Command string `json:"command"`
	Value   any    `json:"value"`
}
type ToolInfo struct{ Name, Description string }

var tools = []ToolInfo{
	{Name: "redis_health", Description: "检查 Redis 的连接状态与服务健康状况。"},
	{Name: "redis_memory", Description: "读取 Redis 内存统计。"},
	{Name: "redis_clients", Description: "读取 Redis 客户端统计。"},
	{Name: "redis_replication", Description: "读取 Redis 复制状态。"},
	{Name: "redis_slowlog", Description: "读取数量受限的 Redis 最新慢日志条目。"},
	{Name: "redis_database_info", Description: "读取 Redis 键空间和所选数据库信息。"},
	{Name: "redis_query", Description: "执行一条有界且位于只读白名单中的 Redis 命令。"},
}

func ListTools() []ToolInfo { return append([]ToolInfo(nil), tools...) }
func InputSchema(extra map[string]any) map[string]any {
	p := map[string]any{"host": map[string]any{"type": "string"}, "port": map[string]any{"type": "integer", "minimum": 1, "maximum": 65535}, "database": map[string]any{"type": "integer", "minimum": 0}, "username": map[string]any{"type": "string"}, "password": map[string]any{"type": "string"}, "timeout_seconds": map[string]any{"type": "integer", "minimum": 1, "maximum": 300}}
	for k, v := range extra {
		p[k] = v
	}
	return map[string]any{"type": "object", "properties": p, "additionalProperties": false}
}

func open(ctx context.Context, in ConnectionInput) (*client.Client, error) {
	host := strings.TrimSpace(in.Host)
	if host == "" {
		return nil, errors.New("host is required")
	}
	port := in.Port
	if port <= 0 {
		port = 6379
	}
	if port > 65535 {
		return nil, errors.New("port must be between 1 and 65535")
	}
	t := time.Duration(in.TimeoutSeconds) * time.Second
	o := &client.Options{Addr: net.JoinHostPort(host, strconv.Itoa(port)), DB: in.Database, Username: in.Username, Password: in.Password}
	if t > 0 {
		o.DialTimeout = t
		o.ReadTimeout = t
		o.WriteTimeout = t
	}
	c := client.NewClient(o)
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}
func withClient[T any](ctx context.Context, in ConnectionInput, fn func(context.Context, *client.Client) (T, error)) (T, error) {
	var zero T
	c, err := open(ctx, in)
	if err != nil {
		return zero, err
	}
	defer c.Close()
	return fn(ctx, c)
}

func parseInfo(raw string) map[string]any {
	out := map[string]any{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		kv := strings.SplitN(line, ":", 2)
		if len(kv) != 2 {
			continue
		}
		k, v := kv[0], kv[1]
		if n, e := strconv.ParseInt(v, 10, 64); e == nil {
			out[k] = n
		} else {
			out[k] = v
		}
	}
	return out
}
func info(ctx context.Context, c *client.Client, section string) (map[string]any, error) {
	s, e := c.Info(ctx, section).Result()
	if e != nil {
		return nil, e
	}
	return parseInfo(s), nil
}
func Health(ctx context.Context, in ConnectionInput) (HealthOutput, error) {
	started := time.Now()
	return withClient(ctx, in, func(ctx context.Context, c *client.Client) (HealthOutput, error) {
		v, e := info(ctx, c, "server")
		if e != nil {
			return HealthOutput{}, e
		}
		o := HealthOutput{LatencyMS: time.Since(started).Milliseconds()}
		if x, ok := v["redis_version"].(string); ok {
			o.Version = x
		}
		if x, ok := v["redis_mode"].(string); ok {
			o.Mode = x
		}
		if x, ok := v["role"].(string); ok {
			o.Role = x
		}
		return o, nil
	})
}
func section(ctx context.Context, in ConnectionInput, name string) (ValuesOutput, error) {
	return withClient(ctx, in, func(ctx context.Context, c *client.Client) (ValuesOutput, error) {
		v, e := info(ctx, c, name)
		return ValuesOutput{Values: v}, e
	})
}
func Memory(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return section(ctx, in, "memory")
}
func Clients(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return section(ctx, in, "clients")
}
func Replication(ctx context.Context, in ConnectionInput) (ValuesOutput, error) {
	return section(ctx, in, "replication")
}
func Slowlog(ctx context.Context, in ConnectionInput) (SlowlogOutput, error) {
	return withClient(ctx, in, func(ctx context.Context, c *client.Client) (SlowlogOutput, error) {
		entries, e := c.SlowLogGet(ctx, 20).Result()
		if e != nil {
			return SlowlogOutput{}, e
		}
		out := SlowlogOutput{Entries: []SlowlogEntry{}}
		for _, x := range entries {
			cmd := ""
			if len(x.Args) > 0 {
				cmd = x.Args[0]
				if len(x.Args) > 1 {
					cmd += " (" + strconv.Itoa(len(x.Args)-1) + " args)"
				}
			}
			out.Entries = append(out.Entries, SlowlogEntry{ID: x.ID, Timestamp: x.Time.Unix(), DurationUS: int64(x.Duration), Command: cmd})
		}
		return out, nil
	})
}
func DatabaseInfo(ctx context.Context, in ConnectionInput) (DatabaseInfoOutput, error) {
	return withClient(ctx, in, func(ctx context.Context, c *client.Client) (DatabaseInfoOutput, error) {
		v, e := info(ctx, c, "keyspace")
		if e != nil {
			return DatabaseInfoOutput{}, e
		}
		keys := int64(0)
		if n, e := c.DBSize(ctx).Result(); e == nil {
			keys = n
		}
		return DatabaseInfoOutput{Database: in.Database, Keyspace: v, Keys: keys}, nil
	})
}

func Query(ctx context.Context, in ConnectionInput, input QueryInput) (QueryOutput, error) {
	command, arguments, err := ValidateReadOnlyCommand(input)
	if err != nil {
		return QueryOutput{}, err
	}
	return withClient(ctx, in, func(ctx context.Context, redisClient *client.Client) (QueryOutput, error) {
		args := make([]any, 0, len(arguments)+1)
		args = append(args, command)
		for _, argument := range arguments {
			args = append(args, argument)
		}
		value, err := redisClient.Do(ctx, args...).Result()
		if err != nil {
			if errors.Is(err, client.Nil) {
				return QueryOutput{Command: command, Value: nil}, nil
			}
			return QueryOutput{}, err
		}
		value = normalizeCommandValue(value)
		encoded, err := json.Marshal(value)
		if err != nil {
			return QueryOutput{}, err
		}
		if len(encoded) > 256*1024 {
			return QueryOutput{}, errors.New("command response exceeds 262144 bytes")
		}
		return QueryOutput{Command: command, Value: value}, nil
	})
}

func ValidateReadOnlyCommand(input QueryInput) (string, []string, error) {
	command := strings.ToUpper(strings.TrimSpace(input.Command))
	arguments := make([]string, 0, len(input.Arguments))
	for _, argument := range input.Arguments {
		argument = strings.TrimSpace(argument)
		if argument == "" {
			return "", nil, errors.New("command arguments must not be empty")
		}
		arguments = append(arguments, argument)
	}
	switch command {
	case "GET", "HLEN", "SCARD", "ZCARD", "LLEN", "STRLEN", "TTL", "PTTL", "TYPE":
		if len(arguments) != 1 {
			return "", nil, fmt.Errorf("%s requires one argument", command)
		}
	case "HGET", "HEXISTS", "SISMEMBER", "ZSCORE", "LINDEX":
		if len(arguments) != 2 {
			return "", nil, fmt.Errorf("%s requires two arguments", command)
		}
	case "MGET", "EXISTS":
		if len(arguments) < 1 || len(arguments) > 100 {
			return "", nil, fmt.Errorf("%s requires between one and 100 arguments", command)
		}
	case "HMGET":
		if len(arguments) < 2 || len(arguments) > 101 {
			return "", nil, errors.New("HMGET requires one key and between one and 100 fields")
		}
	case "LRANGE", "ZRANGE":
		if len(arguments) != 3 {
			return "", nil, fmt.Errorf("%s requires key, start and stop", command)
		}
		start, startErr := strconv.Atoi(arguments[1])
		stop, stopErr := strconv.Atoi(arguments[2])
		if startErr != nil || stopErr != nil || start < -500 || start > 500 || stop < -500 || stop > 500 {
			return "", nil, errors.New("range start and stop must be integers between -500 and 500")
		}
	default:
		return "", nil, fmt.Errorf("Redis command %q is not an allowed read-only command", command)
	}
	return command, arguments, nil
}

func normalizeCommandValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	case []any:
		items := make([]any, len(typed))
		for index, item := range typed {
			items[index] = normalizeCommandValue(item)
		}
		return items
	case []string:
		items := make([]string, len(typed))
		copy(items, typed)
		return items
	case map[string]any:
		items := make(map[string]any, len(typed))
		for key, item := range typed {
			items[key] = normalizeCommandValue(item)
		}
		return items
	default:
		return value
	}
}
