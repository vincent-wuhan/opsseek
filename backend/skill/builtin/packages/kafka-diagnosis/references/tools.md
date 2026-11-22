# Kafka 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## kafka_brokers

List Kafka brokers.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## kafka_cluster_info

Read Kafka controller and broker metadata.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## kafka_consumer_groups

List Kafka consumer groups.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## kafka_consumer_lag

Read bounded Kafka consumer lag.

```json
{
  "additionalProperties": false,
  "properties": {
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "maximum": 1000,
      "minimum": 1,
      "type": "integer"
    }
  },
  "type": "object"
}
```

## kafka_health

Check Kafka cluster health and exporter-style summary.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## kafka_topic_partitions

Read partitions for a specific Kafka topic.

```json
{
  "additionalProperties": false,
  "properties": {
    "topic": {
      "description": "Exact Kafka topic name to inspect.",
      "minLength": 1,
      "type": "string"
    }
  },
  "required": [
    "topic"
  ],
  "type": "object"
}
```

## kafka_topics

List bounded Kafka topic metrics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
