# OceanBase 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## oceanbase_active_queries

Read active sessions from the OceanBase tenant process list; availability depends on tenant mode, version and privileges.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_connection_stats

Read OceanBase tenant session counts; maximum connection capacity may not be exposed.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_database_info

Read OceanBase database identity and configuration.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_health

Check OceanBase connectivity and server health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_lock_waits

Read OceanBase transaction lock waits and blocker sessions when supported by the tenant mode, version and privileges.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_performance

Read OceanBase performance counters and configuration.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_slow_queries

Rank non-internal SQL Audit statements from the last 30 minutes by cumulative execution time; threshold is per SQL ID and availability depends on tenant mode, version and privileges.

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

## oceanbase_status

Read OceanBase server status counters.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## oceanbase_table_columns

Read columns, types, defaults and comments for one table.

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

## oceanbase_table_structure

Read indexes and constraints for one table.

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

## oceanbase_tables

List OceanBase user tables with row counts and size.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
