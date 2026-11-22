# PostgreSQL 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## postgresql_active_queries

Read bounded details about active PostgreSQL queries.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_capacity

Read the current database size.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_connection_groups

Group PostgreSQL connections by state, user and client.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_connection_stats

Read PostgreSQL connection counts and utilization.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_database_info

Read PostgreSQL database identity and general information.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_explain

Read a safe, read-only PostgreSQL SELECT query plan.

```json
{
  "additionalProperties": false,
  "properties": {
    "query": {
      "description": "Read-only SQL statement to explain or inspect; write statements are not allowed.",
      "maxLength": 10000,
      "minLength": 1,
      "type": "string"
    },
    "schema": {
      "description": "Database schema containing the requested table or object.",
      "type": "string"
    }
  },
  "required": [
    "query"
  ],
  "type": "object"
}
```

## postgresql_extensions

List installed and available PostgreSQL extensions and versions.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_health

Check PostgreSQL connectivity and server health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_idle_sessions

Read the oldest bounded PostgreSQL idle sessions.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_lock_waits

Read blocked PostgreSQL sessions and their blockers.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_locks

Read PostgreSQL locks waiting to be granted.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_long_running_queries

Read active PostgreSQL queries running longer than five seconds.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_performance

Read PostgreSQL performance counters and configuration parameters.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_replication

Read the number of connected PostgreSQL replicas.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_sessions

Read the number of active PostgreSQL sessions.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_slow_queries

Rank normalized PostgreSQL queries by execution cost using pg_stat_statements.

```json
{
  "additionalProperties": false,
  "properties": {
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "maximum": 100,
      "minimum": 1,
      "type": "integer"
    },
    "min_total_ms": {
      "description": "Minimum cumulative query duration in milliseconds used to filter results.",
      "minimum": 0,
      "type": "number"
    }
  },
  "type": "object"
}
```

## postgresql_table_columns

Read columns, types, defaults and comments for one user table.

```json
{
  "additionalProperties": false,
  "properties": {
    "schema": {
      "description": "Database schema containing the requested table or object.",
      "type": "string"
    },
    "table": {
      "description": "Exact database table name within the specified schema.",
      "type": "string"
    }
  },
  "required": [
    "schema",
    "table"
  ],
  "type": "object"
}
```

## postgresql_table_schema_lookup

Find visible PostgreSQL schemas containing a table.

```json
{
  "additionalProperties": false,
  "properties": {
    "table": {
      "description": "Exact database table name within the specified schema.",
      "type": "string"
    }
  },
  "required": [
    "table"
  ],
  "type": "object"
}
```

## postgresql_table_structure

Read constraints and indexes for one user table.

```json
{
  "additionalProperties": false,
  "properties": {
    "schema": {
      "description": "Database schema containing the requested table or object.",
      "type": "string"
    },
    "table": {
      "description": "Exact database table name within the specified schema.",
      "type": "string"
    }
  },
  "required": [
    "schema",
    "table"
  ],
  "type": "object"
}
```

## postgresql_tables

List user tables with size, row and scan/write statistics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_vacuum

Read PostgreSQL VACUUM and autovacuum configuration.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## postgresql_vacuum_table_stats

Read per-table PostgreSQL vacuum and dead-tuple statistics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
