---
name: skywalking-diagnosis
description: Investigate SkyWalking evidence only through explicitly available discovered tools and distinguish configuration from observed topology or traces.
metadata:
  platform: opsseek
  resource-kind: Skywalking
---

# SkyWalking 诊断

当前没有 SkyWalking 专用 GraphQL 或链路适配器。可调用的能力仅来自本轮发现并授权的 MCP 工具；否则使用关联运行时、日志或指标补充证据。

不要将资源配置或应用拓扑关系当成 SkyWalking 已采集的服务地图、调用链或告警。应说明实际工具、查询窗口、返回范围以及未能验证的部分。
