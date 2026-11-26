package postgresql

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"opsseek/backend/tool/relational"
)

// ConnectionInput is transport-neutral. Direct resources fill it from their
// config and credential; MCP resources receive the same fields server-side.
type ConnectionInput struct {
	Host           string `json:"host,omitempty"`
	Port           int    `json:"port,omitempty"`
	Database       string `json:"database,omitempty"`
	Username       string `json:"username,omitempty"`
	Password       string `json:"password,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

type HealthOutput struct {
	ServerVersion string `json:"server_version"`
	Database      string `json:"database"`
	LatencyMS     int64  `json:"latency_ms"`
}
type SessionsOutput struct {
	Active int `json:"active_sessions"`
}
type LongRunningQueriesOutput struct {
	Count int `json:"long_running_queries"`
}
type LocksOutput struct {
	Waiting int `json:"waiting_locks"`
}
type ReplicationOutput struct {
	Replicas int `json:"replica_count"`
}
type CapacityOutput struct {
	DatabaseSizeBytes int64 `json:"database_size_bytes"`
}
type TableInfo struct {
	Schema          string `json:"schema"`
	Name            string `json:"name"`
	Rows            int64  `json:"rows"`
	DiskBytes       int64  `json:"disk_bytes"`
	SequentialScans int64  `json:"sequential_scans"`
	IndexScans      int64  `json:"index_scans"`
	Inserts         int64  `json:"inserts"`
	Updates         int64  `json:"updates"`
	Deletes         int64  `json:"deletes"`
}
type TablesOutput struct {
	Tables []TableInfo `json:"tables"`
}
type TableColumnsInput struct {
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
type ColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable string `json:"nullable"`
	Default  string `json:"default"`
	Comment  string `json:"comment"`
}
type TableColumnsOutput struct {
	Schema  string       `json:"schema"`
	Table   string       `json:"table"`
	Columns []ColumnInfo `json:"columns"`
}
type TableStructureInput = TableColumnsInput
type SchemaLookupInput struct {
	Table string `json:"table"`
}
type SchemaMatch struct {
	Schema string `json:"schema"`
	Table  string `json:"table"`
	Kind   string `json:"kind"`
}
type SchemaLookupOutput struct {
	Table   string        `json:"table"`
	Matches []SchemaMatch `json:"matches"`
}
type ConstraintInfo = relational.TableConstraint
type IndexInfo = relational.TableIndex
type TableStructureOutput = relational.TableStructureOutput
type SlowQueriesInput = relational.SlowQueriesInput
type SlowQueryInfo = relational.SlowQuery
type SlowQueriesOutput = relational.SlowQueriesOutput
type ExplainInput struct {
	Schema string `json:"schema,omitempty"`
	Query  string `json:"query"`
}
type ExplainOutput struct {
	Schema string `json:"schema,omitempty"`
	Plan   any    `json:"plan"`
}
type ReadOnlyQueryInput = relational.ReadOnlyQueryInput
type ReadOnlyQueryOutput = relational.ReadOnlyQueryOutput
type ActiveQueryInfo = relational.ActiveQuery
type ActiveQueriesOutput = relational.ActiveQueriesOutput
type LockWaitInfo = relational.LockWait
type LockWaitsOutput = relational.LockWaitsOutput
type VacuumTableStat struct {
	Schema                    string `json:"schema"`
	Table                     string `json:"table"`
	LiveTuples                int64  `json:"live_tuples"`
	DeadTuples                int64  `json:"dead_tuples"`
	ModificationsSinceAnalyze int64  `json:"modifications_since_analyze"`
	LastVacuum                string `json:"last_vacuum,omitempty"`
	LastAutovacuum            string `json:"last_autovacuum,omitempty"`
	LastAnalyze               string `json:"last_analyze,omitempty"`
	LastAutoanalyze           string `json:"last_autoanalyze,omitempty"`
	VacuumCount               int64  `json:"vacuum_count"`
	AutovacuumCount           int64  `json:"autovacuum_count"`
}
type VacuumTableStatsOutput struct {
	Tables []VacuumTableStat `json:"tables"`
}
type ConnectionStatsOutput = relational.ConnectionStatsOutput
type ConnectionGroup struct {
	Count           int64  `json:"count"`
	State           string `json:"state"`
	User            string `json:"user"`
	ApplicationName string `json:"application_name"`
	ClientAddress   string `json:"client_address"`
	WaitEventType   string `json:"wait_event_type"`
	WaitEvent       string `json:"wait_event"`
}
type ConnectionGroupsOutput struct {
	Groups []ConnectionGroup `json:"groups"`
}
type IdleSession struct {
	PID             int64  `json:"pid"`
	User            string `json:"user"`
	ApplicationName string `json:"application_name"`
	ClientAddress   string `json:"client_address"`
	State           string `json:"state"`
	StateChange     string `json:"state_change"`
	QueryStart      string `json:"query_start"`
	Query           string `json:"query"`
}
type IdleSessionsOutput struct {
	Sessions []IdleSession `json:"sessions"`
}
type PerformanceOutput struct {
	Values map[string]any `json:"values"`
}
type VacuumOutput struct {
	Values map[string]any `json:"values"`
}
type ExtensionInfo struct {
	Name             string `json:"name"`
	Version          string `json:"version"`
	AvailableVersion string `json:"available_version"`
	Installed        bool   `json:"installed"`
}
type ExtensionsOutput struct {
	Extensions []ExtensionInfo `json:"extensions"`
}
type DatabaseInfoOutput struct {
	Values map[string]any `json:"values"`
}

type ToolInfo struct{ Name, Description string }

var tools = []ToolInfo{
	{Name: "postgresql_health", Description: "检查 PostgreSQL 的连接状态与服务健康状况。"},
	{Name: "postgresql_sessions", Description: "读取当前 PostgreSQL 活跃会话数量。"},
	{Name: "postgresql_long_running_queries", Description: "读取运行时间超过 5 秒的 PostgreSQL 活跃查询。"},
	{Name: "postgresql_locks", Description: "读取正在等待授予的 PostgreSQL 锁。"},
	{Name: "postgresql_replication", Description: "读取已连接的 PostgreSQL 副本数量。"},
	{Name: "postgresql_capacity", Description: "读取当前数据库占用空间。"},
	{Name: "postgresql_tables", Description: "列出用户表及其大小、行数和扫描/写入统计。"},
	{Name: "postgresql_performance", Description: "读取 PostgreSQL 性能计数器和配置参数。"},
	{Name: "postgresql_vacuum", Description: "读取 PostgreSQL VACUUM 与自动清理配置。"},
	{Name: "postgresql_extensions", Description: "列出已安装和可用的 PostgreSQL 扩展及其版本。"},
	{Name: "postgresql_database_info", Description: "读取 PostgreSQL 数据库标识和基本信息。"},
	{Name: "postgresql_table_columns", Description: "读取指定用户表的列、类型、默认值和注释。"},
	{Name: "postgresql_table_structure", Description: "读取指定用户表的约束和索引。"},
	{Name: "postgresql_table_schema_lookup", Description: "查找当前账号可见且包含指定表的 PostgreSQL Schema。"},
	{Name: "postgresql_slow_queries", Description: "使用 pg_stat_statements 按执行开销排列归一化后的 PostgreSQL 查询。"},
	{Name: "postgresql_query", Description: "执行一条有界只读 PostgreSQL SELECT/WITH 查询或受支持的元数据 SHOW，并返回表格数据。"},
	{Name: "postgresql_explain", Description: "读取安全、只读的 PostgreSQL SELECT 查询计划。"},
	{Name: "postgresql_active_queries", Description: "读取有界的 PostgreSQL 活跃查询详情。"},
	{Name: "postgresql_lock_waits", Description: "读取被阻塞的 PostgreSQL 会话及其阻塞会话。"},
	{Name: "postgresql_vacuum_table_stats", Description: "读取各表的 VACUUM 和无效元组统计。"},
	{Name: "postgresql_connection_stats", Description: "读取 PostgreSQL 连接数量及使用率。"},
	{Name: "postgresql_connection_groups", Description: "按状态、用户和客户端汇总 PostgreSQL 连接。"},
	{Name: "postgresql_idle_sessions", Description: "读取数量受限且空闲时间最长的 PostgreSQL 会话。"},
}

func ListTools() []ToolInfo { return append([]ToolInfo(nil), tools...) }

func InputSchema(extra map[string]any) map[string]any {
	properties := map[string]any{
		"host":            map[string]any{"type": "string", "description": "PostgreSQL host."},
		"port":            map[string]any{"type": "integer", "minimum": 1, "maximum": 65535},
		"database":        map[string]any{"type": "string"},
		"username":        map[string]any{"type": "string"},
		"password":        map[string]any{"type": "string"},
		"timeout_seconds": map[string]any{"type": "integer", "minimum": 1, "maximum": 300},
	}
	for key, value := range extra {
		properties[key] = value
	}
	return map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
}

func open(ctx context.Context, input ConnectionInput) (*pgx.Conn, error) {
	host := strings.TrimSpace(input.Host)
	database := strings.TrimSpace(input.Database)
	username := strings.TrimSpace(input.Username)
	if host == "" || database == "" || username == "" || input.Password == "" {
		return nil, errors.New("host, database, username and password are required")
	}
	port := input.Port
	if port <= 0 {
		port = 5432
	}
	if port > 65535 {
		return nil, errors.New("port must be between 1 and 65535")
	}
	connectionURL := (&url.URL{Scheme: "postgres", User: url.UserPassword(username, input.Password), Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: database, RawQuery: "sslmode=prefer"}).String()
	config, err := pgx.ParseConfig(connectionURL)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL connection: %w", err)
	}
	config.RuntimeParams["default_transaction_read_only"] = "on"
	config.RuntimeParams["application_name"] = "opsseek-diagnostic"
	seconds := input.TimeoutSeconds
	if seconds <= 0 {
		seconds = 10
	}
	if seconds > 300 {
		return nil, errors.New("timeout_seconds must not exceed 300")
	}
	config.ConnectTimeout = time.Duration(seconds) * time.Second
	config.RuntimeParams["statement_timeout"] = strconv.Itoa(seconds * 1000)
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func withConn[T any](ctx context.Context, input ConnectionInput, fn func(context.Context, *pgx.Conn) (T, error)) (T, error) {
	var zero T
	conn, err := open(ctx, input)
	if err != nil {
		return zero, err
	}
	defer conn.Close(ctx)
	if err := conn.Ping(ctx); err != nil {
		return zero, err
	}
	return fn(ctx, conn)
}

func Query(ctx context.Context, input ConnectionInput, queryInput ReadOnlyQueryInput) (ReadOnlyQueryOutput, error) {
	query, maxRows, maxBytes, err := relational.NormalizeReadOnlyQuery(queryInput, relational.PostgreSQL)
	if err != nil {
		return ReadOnlyQueryOutput{}, err
	}
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (ReadOnlyQueryOutput, error) {
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
		if err != nil {
			return ReadOnlyQueryOutput{}, err
		}
		defer tx.Rollback(context.WithoutCancel(ctx))
		rows, err := tx.Query(ctx, query)
		if err != nil {
			return ReadOnlyQueryOutput{}, err
		}
		defer rows.Close()
		return relational.CollectPGXRows(rows, maxRows, maxBytes)
	})
}

func Health(ctx context.Context, input ConnectionInput) (HealthOutput, error) {
	started := time.Now()
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (HealthOutput, error) {
		var out HealthOutput
		if err := conn.QueryRow(ctx, "SHOW server_version").Scan(&out.ServerVersion); err != nil {
			return out, err
		}
		if err := conn.QueryRow(ctx, "SELECT current_database()").Scan(&out.Database); err != nil {
			return out, err
		}
		out.LatencyMS = time.Since(started).Milliseconds()
		return out, nil
	})
}
func Sessions(ctx context.Context, input ConnectionInput) (SessionsOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (SessionsOutput, error) {
		var out SessionsOutput
		err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE state = 'active'").Scan(&out.Active)
		return out, err
	})
}
func LongRunningQueries(ctx context.Context, input ConnectionInput) (LongRunningQueriesOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (LongRunningQueriesOutput, error) {
		var out LongRunningQueriesOutput
		err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE state = 'active' AND pid <> pg_backend_pid() AND query_start < clock_timestamp() - interval '5 seconds'").Scan(&out.Count)
		return out, err
	})
}
func Locks(ctx context.Context, input ConnectionInput) (LocksOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (LocksOutput, error) {
		var out LocksOutput
		err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_locks WHERE NOT granted").Scan(&out.Waiting)
		return out, err
	})
}
func Replication(ctx context.Context, input ConnectionInput) (ReplicationOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (ReplicationOutput, error) {
		var out ReplicationOutput
		err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_stat_replication").Scan(&out.Replicas)
		return out, err
	})
}
func Capacity(ctx context.Context, input ConnectionInput) (CapacityOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (CapacityOutput, error) {
		var out CapacityOutput
		err := conn.QueryRow(ctx, "SELECT pg_database_size(current_database())").Scan(&out.DatabaseSizeBytes)
		return out, err
	})
}

func Tables(ctx context.Context, input ConnectionInput) (TablesOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (TablesOutput, error) {
		rows, err := conn.Query(ctx, `SELECT n.nspname, c.relname, COALESCE(s.n_live_tup,0), pg_total_relation_size(c.oid), COALESCE(s.seq_scan,0), COALESCE(s.idx_scan,0), COALESCE(s.n_tup_ins,0), COALESCE(s.n_tup_upd,0), COALESCE(s.n_tup_del,0) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace LEFT JOIN pg_stat_user_tables s ON s.relid=c.oid WHERE c.relkind IN ('r','p') AND n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname !~ '^pg_toast' ORDER BY pg_total_relation_size(c.oid) DESC LIMIT 1000`)
		if err != nil {
			return TablesOutput{}, err
		}
		defer rows.Close()
		out := TablesOutput{Tables: []TableInfo{}}
		for rows.Next() {
			var t TableInfo
			if err := rows.Scan(&t.Schema, &t.Name, &t.Rows, &t.DiskBytes, &t.SequentialScans, &t.IndexScans, &t.Inserts, &t.Updates, &t.Deletes); err != nil {
				return out, err
			}
			out.Tables = append(out.Tables, t)
		}
		return out, rows.Err()
	})
}

func TableColumns(ctx context.Context, connection ConnectionInput, input TableColumnsInput) (TableColumnsOutput, error) {
	input.Schema, input.Table = strings.TrimSpace(input.Schema), strings.TrimSpace(input.Table)
	if input.Schema == "" || input.Table == "" {
		return TableColumnsOutput{}, errors.New("schema and table are required")
	}
	return withConn(ctx, connection, func(ctx context.Context, conn *pgx.Conn) (TableColumnsOutput, error) {
		rows, err := conn.Query(ctx, `SELECT c.column_name,c.data_type,CASE WHEN c.is_nullable='YES' THEN 'YES' ELSE 'NO' END,COALESCE(c.column_default,''),COALESCE(d.description,'') FROM information_schema.columns c LEFT JOIN pg_catalog.pg_class t ON t.relname=c.table_name LEFT JOIN pg_catalog.pg_namespace n ON n.oid=t.relnamespace AND n.nspname=c.table_schema LEFT JOIN pg_catalog.pg_description d ON d.objoid=t.oid AND d.objsubid=c.ordinal_position WHERE c.table_schema=$1 AND c.table_name=$2 AND c.table_schema NOT IN ('pg_catalog','information_schema') ORDER BY c.ordinal_position`, input.Schema, input.Table)
		if err != nil {
			return TableColumnsOutput{}, err
		}
		defer rows.Close()
		out := TableColumnsOutput{Schema: input.Schema, Table: input.Table, Columns: []ColumnInfo{}}
		for rows.Next() {
			var c ColumnInfo
			if err := rows.Scan(&c.Name, &c.Type, &c.Nullable, &c.Default, &c.Comment); err != nil {
				return out, err
			}
			out.Columns = append(out.Columns, c)
		}
		if err := rows.Err(); err != nil {
			return out, err
		}
		if len(out.Columns) == 0 {
			return out, fmt.Errorf("user table %s.%s not found", input.Schema, input.Table)
		}
		return out, nil
	})
}

func querySettings(ctx context.Context, input ConnectionInput, pattern string) (map[string]any, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (map[string]any, error) {
		rows, err := conn.Query(ctx, "SELECT name, setting, COALESCE(unit, ''), COALESCE(short_desc, '') FROM pg_settings WHERE name ~ $1 ORDER BY name LIMIT 200", pattern)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		values := map[string]any{}
		for rows.Next() {
			var n, s, u, d string
			if err := rows.Scan(&n, &s, &u, &d); err != nil {
				return nil, err
			}
			values[n] = map[string]string{"setting": s, "unit": u, "description": d}
		}
		return values, rows.Err()
	})
}
func Performance(ctx context.Context, input ConnectionInput) (PerformanceOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (PerformanceOutput, error) {
		values := map[string]any{}
		rows, err := conn.Query(ctx, "SELECT name, setting, COALESCE(unit, ''), COALESCE(short_desc, '') FROM pg_settings WHERE name ~ $1 ORDER BY name LIMIT 200", `^(shared_buffers|work_mem|max_connections|effective_cache_size|checkpoint_|bgwriter_|wal_|track_|log_)`)
		if err != nil {
			return PerformanceOutput{}, err
		}
		for rows.Next() {
			var n, s, u, d string
			if err := rows.Scan(&n, &s, &u, &d); err != nil {
				rows.Close()
				return PerformanceOutput{}, err
			}
			values[n] = map[string]string{"setting": s, "unit": u, "description": d}
		}
		rows.Close()
		var num int
		var commit, rollback, read, hit, returned, fetched, inserted, updated, deleted int64
		if err := conn.QueryRow(ctx, "SELECT numbackends,xact_commit,xact_rollback,blks_read,blks_hit,tup_returned,tup_fetched,tup_inserted,tup_updated,tup_deleted FROM pg_stat_database WHERE datname=current_database()").Scan(&num, &commit, &rollback, &read, &hit, &returned, &fetched, &inserted, &updated, &deleted); err == nil {
			values["database_stats"] = map[string]any{"numbackends": num, "xact_commit": commit, "xact_rollback": rollback, "blocks_read": read, "blocks_hit": hit, "tuples_returned": returned, "tuples_fetched": fetched, "tuples_inserted": inserted, "tuples_updated": updated, "tuples_deleted": deleted}
		}
		return PerformanceOutput{Values: values}, nil
	})
}
func Vacuum(ctx context.Context, input ConnectionInput) (VacuumOutput, error) {
	values, err := querySettings(ctx, input, `^(autovacuum|vacuum_cost|vacuum_freeze|maintenance_work_mem)`)
	return VacuumOutput{Values: values}, err
}
func Extensions(ctx context.Context, input ConnectionInput) (ExtensionsOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (ExtensionsOutput, error) {
		rows, err := conn.Query(ctx, "SELECT a.name,COALESCE(e.extversion,''),a.default_version,e.oid IS NOT NULL FROM pg_available_extensions a LEFT JOIN pg_extension e ON e.extname=a.name ORDER BY a.name LIMIT 1000")
		if err != nil {
			return ExtensionsOutput{}, err
		}
		defer rows.Close()
		out := ExtensionsOutput{Extensions: []ExtensionInfo{}}
		for rows.Next() {
			var e ExtensionInfo
			if err := rows.Scan(&e.Name, &e.Version, &e.AvailableVersion, &e.Installed); err != nil {
				return out, err
			}
			out.Extensions = append(out.Extensions, e)
		}
		return out, rows.Err()
	})
}
func DatabaseInfo(ctx context.Context, input ConnectionInput) (DatabaseInfoOutput, error) {
	return withConn(ctx, input, func(ctx context.Context, conn *pgx.Conn) (DatabaseInfoOutput, error) {
		var out DatabaseInfoOutput
		out.Values = map[string]any{}
		var v, enc, coll string
		var size int64
		if err := conn.QueryRow(ctx, "SELECT current_database(),pg_encoding_to_char(encoding),datcollate,pg_database_size(current_database()) FROM pg_database WHERE datname=current_database()").Scan(&v, &enc, &coll, &size); err != nil {
			return out, err
		}
		out.Values["database"] = v
		out.Values["encoding"] = enc
		out.Values["collation"] = coll
		out.Values["size_bytes"] = size
		return out, nil
	})
}
