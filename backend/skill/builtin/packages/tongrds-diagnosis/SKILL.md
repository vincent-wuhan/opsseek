---
name: tongrds-diagnosis
description: Diagnose TongRDS only through explicitly available adapters or discovered MCP tools; do not treat its key-value classification as Redis compatibility.
metadata:
  platform: opsseek
  resource-kind: TongRDS
---

# TongRDS 诊断

TongRDS 的资源标签为键值库，但当前没有原生 Direct 工具，也没有固定 Agent 工具映射。不得因为分类相近而调用 Redis 工具。

先检查本轮是否确实发现并授权了 TongRDS 相关 MCP 工具；若没有，只能利用关联运行时、日志或监控进行间接取证，并说明无法直接读取连接、内存、复制或键空间状态。任何产品特有的参数和结果都应以发现 Schema 为准。
