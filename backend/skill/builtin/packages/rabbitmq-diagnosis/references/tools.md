# RabbitMQ 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## rabbitmq_channels

List RabbitMQ channels and consumer counts.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_connections

List RabbitMQ client connections.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_consumers

List RabbitMQ consumers.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_exchanges

List RabbitMQ exchanges.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_health

Check RabbitMQ Management API health and overview.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_nodes

List RabbitMQ nodes and resource usage.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_overview

Read RabbitMQ cluster overview and message totals.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_queues

List bounded RabbitMQ queues and message rates.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## rabbitmq_vhosts

List RabbitMQ virtual hosts.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
