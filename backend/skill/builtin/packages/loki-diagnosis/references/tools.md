# Loki 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## connector.query_logs

Query bounded logs.

```json
{
  "additionalProperties": false,
  "properties": {
    "end": {
      "description": "Exclusive end time for the requested metric or log interval, in the documented timestamp format.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "query": {
      "description": "LogQL expression used to select the log streams and entries to inspect.",
      "type": "string"
    },
    "start": {
      "description": "Inclusive start time for the requested metric or log interval, in the documented timestamp format.",
      "type": "string"
    }
  },
  "required": [
    "query",
    "start",
    "end",
    "limit"
  ],
  "type": "object"
}
```
