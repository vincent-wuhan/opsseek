# MySQL 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## mysql_active_queries

Read bounded details about active MySQL statements.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_connection_stats

Read MySQL connection counts and utilization.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_database_info

Read MySQL database identity and general information.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_health

Check MySQL connectivity and server health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_lock_waits

Read waiting and blocking MySQL transactions.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_performance

Read MySQL performance counters and configuration parameters.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_slow_queries

Rank normalized MySQL statements by execution cost.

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

## mysql_status

Read MySQL server status counters.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mysql_table_columns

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

## mysql_table_structure

Read the CREATE TABLE definition and indexes for one user table.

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

## mysql_tables

List user tables with row counts, size and metadata.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
