# MinIO 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## minio_bucket_lifecycle

Read lifecycle configuration for one bucket.

```json
{
  "additionalProperties": false,
  "properties": {
    "bucket": {
      "description": "Exact object-storage bucket name.",
      "type": "string"
    }
  },
  "required": [
    "bucket"
  ],
  "type": "object"
}
```

## minio_bucket_objects

List a bounded set of objects in a MinIO bucket.

```json
{
  "additionalProperties": false,
  "properties": {
    "bucket": {
      "description": "Exact object-storage bucket name.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "prefix": {
      "description": "Optional object-key prefix used to narrow the listing.",
      "type": "string"
    }
  },
  "required": [
    "bucket"
  ],
  "type": "object"
}
```

## minio_bucket_versioning

Read versioning configuration for one bucket.

```json
{
  "additionalProperties": false,
  "properties": {
    "bucket": {
      "description": "Exact object-storage bucket name.",
      "type": "string"
    }
  },
  "required": [
    "bucket"
  ],
  "type": "object"
}
```

## minio_buckets

List MinIO buckets visible to the configured credentials.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## minio_health

Check MinIO connectivity and return a bounded bucket summary.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## minio_object_stat

Read metadata for one MinIO object.

```json
{
  "additionalProperties": false,
  "properties": {
    "bucket": {
      "description": "Exact object-storage bucket name.",
      "type": "string"
    },
    "object": {
      "description": "Exact object key within the specified bucket.",
      "type": "string"
    }
  },
  "required": [
    "bucket",
    "object"
  ],
  "type": "object"
}
```
