# Docker 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## docker_container_file

Read a bounded regular file from a Docker container.

```json
{
  "properties": {
    "container_id": {
      "description": "Docker container ID only (12 or 64 hexadecimal characters); never use a container name here.",
      "type": "string"
    },
    "container_name": {
      "description": "Docker container name; use this field for names such as /opsseek-postgres.",
      "type": "string"
    },
    "path": {
      "description": "Absolute path of a regular file inside the container.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_container_inspect

Inspect one concrete Docker container instance, including its state and configuration. Use container_name for a human-readable name.

```json
{
  "properties": {
    "container_id": {
      "description": "Docker container ID only (12 or 64 hexadecimal characters); never use a container name here.",
      "type": "string"
    },
    "container_name": {
      "description": "Docker container name; use this field for names such as /opsseek-postgres.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_container_listeners

Read Docker-reported addressable port mappings for one concrete container. Unpublished ports use the container network address.

```json
{
  "properties": {
    "container_id": {
      "description": "Docker container ID only (12 or 64 hexadecimal characters); never use a container name here.",
      "type": "string"
    },
    "container_name": {
      "description": "Docker container name; use this field for names such as /opsseek-postgres.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_container_logs

Read bounded, non-following logs from a Docker container.

```json
{
  "properties": {
    "container_id": {
      "description": "Docker container ID only (12 or 64 hexadecimal characters); never use a container name here.",
      "type": "string"
    },
    "container_name": {
      "description": "Docker container name; use this field for names such as /opsseek-postgres.",
      "type": "string"
    },
    "details": {
      "description": "Include extra Docker log attributes.",
      "type": "boolean"
    },
    "keyword": {
      "description": "Case-insensitive keyword filter. Separate terms with \u0026 to require all terms on the same line, or | to match any term; AND binds tighter than OR.",
      "type": "string"
    },
    "since": {
      "description": "Only show logs since this timestamp or duration.",
      "type": "string"
    },
    "tail": {
      "description": "Number of lines requested from the end; defaults to 1000. Keyword filtering is applied first, then output is limited to the most recent 200 lines.",
      "type": "string"
    },
    "timestamps": {
      "description": "Include timestamps in log lines.",
      "type": "boolean"
    },
    "until": {
      "description": "Only show logs until this timestamp.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_container_stats

Read one snapshot of CPU and memory statistics for one concrete Docker container instance. Use container_name for a human-readable name.

```json
{
  "properties": {
    "container_id": {
      "description": "Docker container ID only (12 or 64 hexadecimal characters); never use a container name here.",
      "type": "string"
    },
    "container_name": {
      "description": "Docker container name; use this field for names such as /opsseek-postgres.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_containers

List Docker containers and their states. Use the returned id as container_id only when it is a hexadecimal Docker ID; use a returned Names value as container_name.

```json
{
  "properties": {
    "all": {
      "description": "Include stopped containers.",
      "type": "boolean"
    },
    "filters": {
      "description": "Optional comma-separated Docker filters in key:value or key=value format.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of containers to return; 0 uses the Docker default and the maximum is 500.",
      "type": "integer"
    }
  },
  "type": "object"
}
```

## docker_images

List Docker images.

```json
{
  "properties": {
    "all": {
      "description": "Include intermediate and dangling images.",
      "type": "boolean"
    },
    "filters": {
      "description": "Optional comma-separated Docker filters in key:value or key=value format.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## docker_info

Read Docker Engine information only; this does not report any container's state or resource usage. For an application instance use docker_container_inspect or docker_container_stats.

```json
{
  "properties": {},
  "type": "object"
}
```
