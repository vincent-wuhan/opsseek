# MongoDB 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## mongodb_collection_schema

Infer a bounded top-level field schema from a MongoDB collection sample.

```json
{
  "additionalProperties": false,
  "properties": {
    "collection": {
      "description": "Collection name; defaults to the application binding when configured.",
      "maxLength": 255,
      "minLength": 1,
      "type": "string"
    }
  },
  "type": "object"
}
```

## mongodb_collection_stats

Read bounded statistics for one MongoDB collection.

```json
{
  "additionalProperties": false,
  "properties": {
    "collection": {
      "description": "Collection name; defaults to the application binding when configured.",
      "maxLength": 255,
      "minLength": 1,
      "type": "string"
    }
  },
  "type": "object"
}
```

## mongodb_collections

List collections in the configured MongoDB database.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mongodb_database_info

Read MongoDB server and database statistics.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mongodb_health

Check MongoDB connectivity and server health.

```json
{
  "additionalProperties": false,
  "type": "object"
}
```

## mongodb_indexes

Read indexes for one MongoDB collection.

```json
{
  "additionalProperties": false,
  "properties": {
    "collection": {
      "description": "Collection name; defaults to the application binding when configured.",
      "maxLength": 255,
      "minLength": 1,
      "type": "string"
    }
  },
  "type": "object"
}
```
