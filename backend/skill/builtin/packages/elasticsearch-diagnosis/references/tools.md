# Elasticsearch 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## elasticsearch_cluster_info

Read Elasticsearch cluster metadata.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## elasticsearch_health

Read Elasticsearch cluster health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## elasticsearch_index_mapping

Read one index mapping.

```json
{
  "additionalProperties": false,
  "properties": {
    "index": {
      "description": "Exact Elasticsearch index name whose mapping is requested.",
      "minLength": 1,
      "type": "string"
    }
  },
  "required": [
    "index"
  ],
  "type": "object"
}
```

## elasticsearch_indices

List user indices and storage/document metrics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## elasticsearch_nodes

List Elasticsearch nodes and roles.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## elasticsearch_settings

Read selected cluster settings.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## elasticsearch_shards

Read shard allocation summary.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```
