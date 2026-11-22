# Nacos 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## nacos_config_detail

Read one Nacos configuration value.

```json
{
  "additionalProperties": false,
  "properties": {
    "data_id": {
      "description": "Exact configuration data ID to retrieve from the configuration center.",
      "type": "string"
    },
    "group_name": {
      "description": "Registry or configuration group name; omit to use the service default.",
      "type": "string"
    },
    "namespace_id": {
      "description": "Value used to select or filter nacos data for this tool; follow the tool description and do not use an OpsSeek database ID.",
      "type": "string"
    }
  },
  "required": [
    "data_id"
  ],
  "type": "object"
}
```

## nacos_configs

List Nacos configuration metadata.

```json
{
  "additionalProperties": false,
  "properties": {
    "group_name": {
      "description": "Registry or configuration group name; omit to use the service default.",
      "type": "string"
    },
    "namespace_id": {
      "description": "Value used to select or filter nacos data for this tool; follow the tool description and do not use an OpsSeek database ID.",
      "type": "string"
    },
    "page": {
      "description": "One-based result page number.",
      "type": "integer"
    },
    "page_size": {
      "description": "Maximum number of results in one page.",
      "type": "integer"
    },
    "search": {
      "description": "Optional substring used to filter registry or configuration entries.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## nacos_namespaces

List Nacos namespaces.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## nacos_server_state

Read Nacos server state and metrics.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## nacos_service_instances

List instances of one Nacos service.

```json
{
  "additionalProperties": false,
  "properties": {
    "group_name": {
      "description": "Registry or configuration group name; omit to use the service default.",
      "type": "string"
    },
    "healthy_only": {
      "description": "When true, return only healthy service instances.",
      "type": "boolean"
    },
    "namespace_id": {
      "description": "Value used to select or filter nacos data for this tool; follow the tool description and do not use an OpsSeek database ID.",
      "type": "string"
    },
    "service_name": {
      "description": "Exact service name to inspect in the configured service registry.",
      "type": "string"
    }
  },
  "required": [
    "service_name"
  ],
  "type": "object"
}
```

## nacos_services

List registered Nacos services.

```json
{
  "additionalProperties": false,
  "properties": {
    "group_name": {
      "description": "Registry or configuration group name; omit to use the service default.",
      "type": "string"
    },
    "namespace_id": {
      "description": "Value used to select or filter nacos data for this tool; follow the tool description and do not use an OpsSeek database ID.",
      "type": "string"
    },
    "page": {
      "description": "One-based result page number.",
      "type": "integer"
    },
    "page_size": {
      "description": "Maximum number of results in one page.",
      "type": "integer"
    }
  },
  "type": "object"
}
```
