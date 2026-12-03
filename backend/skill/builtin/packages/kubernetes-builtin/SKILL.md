---
name: kubernetes-builtin
description: 通过范围受控的 Kubernetes 工具调查工作负载、Pod、事件、日志、指标与允许访问的 API 对象。
metadata:
  display: Kubernetes 运维
  version: 1.0.0
  objects: Kubernetes
  tags: 诊断,巡检,报告,优化,进程,容器,CPU,内存,监听
license: MIT
compatibility: ""
allowed-tools: ""
---

# Kubernetes 运维

此技能用于集群、工作负载与 Pod 级问题。应先确认命名空间和工作负载，再映射到真实 Pod，随后调查状态、事件、日志或指标；配置中的容器端口不能代替实际监听事实。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于 Deployment、StatefulSet、DaemonSet、CafeDeployment 及可发现工作负载的可用性、滚动发布、Pod 异常、服务端点、事件、日志、指标与对象配置问题。不会创建、删除、扩缩容或修改 Kubernetes 对象。

## 调查路径

先用 `kubernetes_cluster_info`、`kubernetes_health`、`kubernetes_nodes` 和 `kubernetes_namespaces` 确认集群可达性和范围。随后使用 `kubernetes_workloads` 或应用绑定定位工作负载，并用 `kubernetes_workload_pods` 获取实际 Pod 与容器上下文。

针对实例问题，优先读 `kubernetes_pods`、`kubernetes_events`、`kubernetes_pod_logs` 和 `kubernetes_pod_stat`；针对节点压力读 `kubernetes_node_stat`；针对访问链路读 `kubernetes_services`、`kubernetes_ingresses` 与 `kubernetes_endpoint_slices`。只有对象类型、名称和权限已确认时，才使用 `kubernetes_api_resources`、`kubernetes_resource_search`、`kubernetes_resource_get`、`kubernetes_configmaps` 或 `kubernetes_pod_file`。

## 工具协同

`kubernetes_workload_pods` 将声明式工作负载映射为真实 Pod，是日志、事件和 Pod 指标调查的优先入口。列表工具应携带已知 `namespace`、过滤条件和合理 `limit`，并延续返回的 `continue` 或下一页标记；单个对象查询只能使用先前发现或绑定提供的对象名。

`kubernetes_pod_stat` 与 `kubernetes_node_stat` 的对象层级不同，不能互相替代。`kubernetes_pod_file` 还依赖实际 exec 权限及容器内命令可用性，失败时不要猜测替代路径。

## 证据边界

Metrics API 缺失、没有权限、分页未完成、日志截断和对象不存在都要如实报告。没有指标不是资源用量为零；Pod Ready、Service 存在或配置了端口也不等于端到端请求成功。

自定义资源只在本次发现的 API 资源中成立，不能因名称相似假定其行为。集群级、命名空间级、工作负载级和 Pod 级结论必须明确区分。

## 巡检要点

巡检应关注集群基本健康、目标工作负载的期望与实际副本、异常事件、持续重启或不可就绪 Pod、服务端点与已授权的资源指标。结果应保留命名空间、对象、采集窗口和未完成分页，不将未授权对象列为已检查。

## 报告口径

报告以“集群→命名空间→工作负载→Pod”描述范围，给出实际对象名、容器名与采集时间。把配置、状态、事件、日志和指标分别作为不同证据；若无法访问某类对象，说明权限或适配缺口。
