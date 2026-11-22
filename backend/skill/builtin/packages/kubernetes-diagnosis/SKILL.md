---
name: kubernetes-diagnosis
description: Investigate Kubernetes workloads, Pods, events, logs, metrics, and allowlisted resources through a scoped Kubernetes resource.
metadata:
  platform: opsseek
  resource-kind: Kubernetes
---

# Kubernetes 诊断

用于集群、工作负载和 Pod 级问题。先定位工作负载及其 Pod，再读取实例状态、日志或指标；配置的容器端口不能当作实际监听事实。

## 调查方法

1. 通过 `kubernetes_cluster_info` 与 `kubernetes_health` 确认集群可达性。使用命名空间、关键词和分页限制列表范围。
2. 对应用绑定的 Deployment、StatefulSet、DaemonSet 或 CafeDeployment，先调用 `kubernetes_workload_pods`，获取实际 Pod 与容器上下文。
3. 按问题读取 Pod 状态、事件、日志、指标、服务、Ingress、EndpointSlice 或配置。Metrics API 缺失应报告为指标不可取，不代表用量为零。
4. 仅在具备 exec 权限和容器命令条件时使用 Pod 文件读取；读取失败不改用猜测路径。

列表可分页且最多返回有限项；延续 `continue` 或 `next` 信息前不要声称已完整枚举。API 资源和自定义资源以当前集群发现结果为准。参数见 [工具参考](references/tools.md)。
