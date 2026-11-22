---
name: prometheus-diagnosis
description: Query bounded Prometheus metric ranges and active alert evidence through an associated Prometheus resource.
metadata:
  platform: opsseek
  resource-kind: Prometheus
---

# Prometheus 诊断

用于时间窗口内的指标和告警取证。查询必须有明确 PromQL、RFC3339 开始/结束时间与秒级步长；先用应用或资源绑定标签缩小对象，不猜测标签名。

计数器需要在窗口上计算速率，单位由指标定义。空序列不等于零，也可能是标签、权限或采集缺口。结果 Evidence 保留采集时间、窗口、摘要和原始 Prometheus envelope；告警工具当前不保证 `active_only` 已被服务端筛选。参数见 [工具参考](references/tools.md)。
