# Oracle 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## oracle_active_queries

Read bounded details about active Oracle user sessions and SQL.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_connection_stats

Read Oracle user-session counts and process utilization.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_database_info

Read Oracle database identity, role, mode and character set.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_health

Check Oracle connectivity and instance health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_lock_waits

Read Oracle sessions waiting on blocking sessions.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_performance

Read Oracle performance counters and configuration parameters.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_slow_queries

Rank Oracle SQL cursors by cumulative execution time.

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

## oracle_status

Read Oracle instance and session status.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oracle_table_columns

Read columns, types, defaults and comments for one user table.

```json
{
  "additionalProperties": false,
  "properties": {
    "schema": {
      "description": "Database schema containing the requested table or object.",
      "maxLength": 128,
      "minLength": 1,
      "type": "string"
    },
    "table": {
      "description": "Exact database table name within the specified schema.",
      "maxLength": 128,
      "minLength": 1,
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

## oracle_table_structure

Read constraints and indexes for one user table.

```json
{
  "additionalProperties": false,
  "properties": {
    "schema": {
      "description": "Database schema containing the requested table or object.",
      "maxLength": 128,
      "minLength": 1,
      "type": "string"
    },
    "table": {
      "description": "Exact database table name within the specified schema.",
      "maxLength": 128,
      "minLength": 1,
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

## oracle_tables

List user tables with statistics, tablespace and segment size.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
