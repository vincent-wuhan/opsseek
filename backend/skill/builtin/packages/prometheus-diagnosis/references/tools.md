# Prometheus 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## connector.get_alerts

Read active Prometheus alerts.

```json
{
  "additionalProperties": false,
  "properties": {
    "active_only": {
      "description": "Value used to select or filter prometheus data for this tool; follow the tool description and do not use an OpsSeek database ID.",
      "type": "boolean"
    }
  },
  "type": "object"
}
```

## connector.query_metrics

Query bounded Prometheus metrics.

```json
{
  "additionalProperties": false,
  "properties": {
    "end": {
      "description": "Exclusive end time for the requested metric or log interval, in the documented timestamp format.",
      "type": "string"
    },
    "query": {
      "description": "PromQL expression used to select the metric series and values to inspect.",
      "type": "string"
    },
    "start": {
      "description": "Inclusive start time for the requested metric or log interval, in the documented timestamp format.",
      "type": "string"
    },
    "step_seconds": {
      "description": "Metric sampling interval in seconds.",
      "type": "integer"
    }
  },
  "required": [
    "query",
    "start",
    "end",
    "step_seconds"
  ],
  "type": "object"
}
```
