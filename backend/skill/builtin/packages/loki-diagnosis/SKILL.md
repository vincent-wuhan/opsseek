---
name: loki-diagnosis
description: Query bounded Loki log evidence over a specified RFC3339 time window through an associated Loki resource.
metadata:
  platform: opsseek
  resource-kind: Loki
---

# Loki 日志诊断

用于关联应用、运行时或资源的日志调查。查询使用 LogQL 与 RFC3339 时间窗口；适配器转换时间格式，模型不能填毫秒或纳秒数字代替时间。

先利用已知标签、实例或工作负载信息缩小 query，再选择适当 limit。日志按 backward 顺序返回，limit 是条目上限而非完整日志承诺。结果 Evidence 的 `partial`、窗口、采集时间和摘要需随结论保留；不猜测应用标签名，也不把无匹配直接写成无故障。参数见 [工具参考](references/tools.md)。
