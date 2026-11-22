# Kubernetes 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## kubernetes_api_resources

List API resources supported by the connected cluster.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_cluster_info

Read Kubernetes version and connection information.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_configmaps

List Kubernetes ConfigMaps.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_endpoint_slices

List Kubernetes EndpointSlices.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_events

List Kubernetes events.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_health

Check Kubernetes API health.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_ingresses

List Kubernetes ingresses.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_namespaces

List Kubernetes namespaces.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_node_stat

Read current node CPU and memory usage from the Kubernetes Metrics API.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "node": {
      "description": "Exact Kubernetes node name returned by the cluster.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_nodes

List Kubernetes nodes.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_pod_file

Read a bounded regular file from a Kubernetes pod.

```json
{
  "properties": {
    "container_name": {
      "description": "Exact container name inside the selected Docker container or Kubernetes Pod; not a container ID.",
      "type": "string"
    },
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    },
    "path": {
      "description": "Resource-relative or absolute path as required by this tool; do not pass an OpsSeek database ID.",
      "type": "string"
    },
    "pod": {
      "description": "Exact Kubernetes Pod name in the specified namespace.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_pod_logs

Read bounded, non-following pod logs.

```json
{
  "properties": {
    "container_name": {
      "description": "Exact container name inside the selected Docker container or Kubernetes Pod; not a container ID.",
      "type": "string"
    },
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    },
    "pod": {
      "description": "Exact Kubernetes Pod name in the specified namespace.",
      "type": "string"
    },
    "tail": {
      "description": "Maximum number of recent log lines to request, subject to the tool's output limit.",
      "type": "integer"
    },
    "timestamps": {
      "description": "When true, include timestamps with returned log lines.",
      "type": "boolean"
    }
  },
  "type": "object"
}
```

## kubernetes_pod_stat

Read current pod CPU and memory usage from the Kubernetes Metrics API. Pod metrics are instance-level; kubernetes_node_stat reports node-level metrics. Metrics API availability depends on the cluster.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    },
    "pod": {
      "description": "Exact Kubernetes Pod name in the specified namespace.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_pods

List Kubernetes pods.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_resource_get

Get an allowlisted Kubernetes resource by name.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "namespace": {
      "description": "Namespace containing the object; omit only for cluster-scoped objects.",
      "type": "string"
    },
    "object_name": {
      "description": "Exact Kubernetes API object name; this is not an OpsSeek database ID.",
      "type": "string"
    },
    "resource": {
      "description": "Kubernetes API resource type, such as pods, deployments, or services.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_resource_search

Search Kubernetes resource names by keyword.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "keyword": {
      "description": "Case-insensitive name expression. Use \u0026 for AND, | for OR, * for any sequence, and ? for one character.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    },
    "resource": {
      "description": "Resource type, case-insensitive; workload searches all supported workload types.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_services

List Kubernetes services.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_workload_pods

Resolve the running Pods for one Kubernetes workload, including each Pod IP and declared container ports. Use this to map an application workload to concrete Pod instances before checking per-Pod state, logs or metrics; results are workload-scoped and may be paginated.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "maximum": 100,
      "minimum": 1,
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    },
    "workload_kind": {
      "description": "Kubernetes workload kind, such as Deployment, StatefulSet, DaemonSet, Job, or CronJob.",
      "enum": [
        "Deployment",
        "StatefulSet",
        "DaemonSet",
        "Job",
        "CronJob",
        "CafeDeployment"
      ],
      "type": "string"
    },
    "workload_name": {
      "description": "Exact Kubernetes workload name in the specified namespace.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## kubernetes_workloads

List Kubernetes workloads.

```json
{
  "properties": {
    "context": {
      "description": "Kubeconfig context for this call; defaults to the resource context or kubeconfig current-context.",
      "type": "string"
    },
    "continue": {
      "description": "Opaque Kubernetes continuation token returned by the previous page; do not invent one.",
      "type": "string"
    },
    "filters": {
      "description": "Resource-specific filter expression; use the syntax documented by this tool.",
      "type": "string"
    },
    "limit": {
      "description": "Maximum number of results to return; subject to the tool's documented maximum.",
      "type": "integer"
    },
    "namespace": {
      "description": "Namespace containing the Kubernetes object; omit only when the tool supports all namespaces.",
      "type": "string"
    }
  },
  "type": "object"
}
```
