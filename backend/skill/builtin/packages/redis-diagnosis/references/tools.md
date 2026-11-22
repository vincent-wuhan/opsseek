# Redis 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## redis_clients

Read Redis client statistics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## redis_database_info

Read Redis keyspace and selected database information.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## redis_health

Check Redis connectivity and server health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## redis_memory

Read Redis memory statistics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## redis_replication

Read Redis replication status.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## redis_slowlog

Read the latest bounded Redis slowlog entries.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
