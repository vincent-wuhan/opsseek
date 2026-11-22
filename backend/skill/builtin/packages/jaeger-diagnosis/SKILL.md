---
name: jaeger-diagnosis
description: Investigate Jaeger traces only through available discovered trace tools, retaining trace-query scope and evidence limitations.
metadata:
  platform: opsseek
  resource-kind: Jaeger
---

# Jaeger 诊断

当前没有 Jaeger 专用原生查询适配器。使用已发现且授权的 MCP trace 工具时，严格遵循本轮 Schema 和结果范围；未发现时只能结合关联运行时、日志和指标取证。

不要把观测配置、服务注册或名称匹配描述为调用链事实。查询失败、无匹配、采样缺失和未接入工具分别表达，不虚构 Trace 查询能力。
