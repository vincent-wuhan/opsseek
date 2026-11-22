---
name: tempo-diagnosis
description: Investigate Tempo tracing only through dynamically discovered and authorized trace tools or corroborating runtime and log evidence.
metadata:
  platform: opsseek
  resource-kind: Tempo
---

# Tempo 诊断

当前没有 Tempo 专用链路查询适配器。仅当本轮发现并授权了相关 MCP 工具时，才根据其 Schema 查询 trace；否则只能使用关联日志、指标和运行时事实做交叉验证。

不能虚构 trace ID、服务名、标签或查询语法，也不能将日志时间相近直接表述为已追踪到调用链。要区分“未发现追踪工具”和“追踪查询无结果”。
