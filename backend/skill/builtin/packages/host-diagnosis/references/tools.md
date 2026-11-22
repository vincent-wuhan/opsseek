# Host 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## host_file_logs

Read bounded logs from a regular Linux host file path. This tool does not capture a process's stdout stream; do not pass output targets such as stdout as file paths.

```json
{
  "properties": {
    "keyword": {
      "description": "Name or content filter interpreted by this tool; use the documented matching syntax.",
      "type": "string"
    },
    "path": {
      "description": "Absolute regular-file path on the host; this is not a stream name such as stdout.",
      "type": "string"
    },
    "since": {
      "description": "Return logs at or after this timestamp or duration.",
      "type": "string"
    },
    "tail": {
      "description": "Maximum number of recent log lines to request, subject to the tool's output limit.",
      "type": "string"
    },
    "timestamps": {
      "description": "When true, include timestamps with returned log lines.",
      "type": "boolean"
    },
    "until": {
      "description": "Return logs up to this timestamp.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## host_health

Check Linux host health and availability.

```json
{
  "properties": {},
  "type": "object"
}
```

## host_info

Read Linux host identity and system information.

```json
{
  "properties": {},
  "type": "object"
}
```

## host_metrics

Read host-wide Linux CPU and memory metrics as structured JSON. These values describe the machine, not an individual application process.

```json
{
  "properties": {
    "sample_seconds": {
      "description": "Sampling duration in seconds; zero requests a single current snapshot.",
      "maximum": 10,
      "minimum": 0,
      "type": "integer"
    }
  },
  "type": "object"
}
```

## host_process_listeners

Read TCP and UDP listening ports owned by one concrete Linux process. Pass a process pid returned by host_processes.

```json
{
  "properties": {
    "pid": {
      "description": "Exact process ID returned by host_processes.",
      "minimum": 1,
      "type": "integer"
    }
  },
  "type": "object"
}
```

## host_processes

Read matched Linux process identity, start time, state, command line, CPU and memory details. Use this for process-level facts; use host_metrics for machine-wide CPU and memory. Filter against a known process locator when available. A keyword supports case-insensitive terms joined by & for AND or | for OR; commas and spaces imply AND, and quoted terms stay intact.

```json
{
  "properties": {
    "keyword": {
      "description": "Case-insensitive process filter. A\u0026B means AND, A|B means OR, commas/spaces imply AND, and single/double quoted terms are not split.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "maximum": 100,
      "minimum": 1,
      "type": "integer"
    },
    "pid": {
      "description": "Exact operating-system process ID returned by a host process listing; never an OpsSeek database ID.",
      "minimum": 1,
      "type": "integer"
    }
  },
  "type": "object"
}
```
