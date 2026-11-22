---
name: alertmanager-diagnosis
description: Investigate Alertmanager only through explicitly available tools and do not conflate Prometheus active alerts with routing, silences, or notification delivery.
metadata:
  platform: opsseek
  resource-kind: Alertmanager
---

# Alertmanager 诊断

当前没有 Alertmanager 专用告警、静默或通知查询适配器。Prometheus 的活跃告警不等同于 Alertmanager 的路由、抑制、静默或发送状态。

若本轮发现相关 MCP 工具，按其 Schema 调查并明确对象范围；否则可引用已关联 Prometheus 告警和运行时证据，但必须说明无法直接验证 Alertmanager 路由或通知投递。不得修改静默、路由或接收器配置。
