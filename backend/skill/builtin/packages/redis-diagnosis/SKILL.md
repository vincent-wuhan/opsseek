---
name: redis-diagnosis
description: Diagnose Redis health, memory, clients, replication, slowlog, and selected database keyspace information without scanning keys.
metadata:
  platform: opsseek
  resource-kind: Redis
---

# Redis 诊断

用于 Redis 实例级健康、内存、连接、复制、慢日志及逻辑库 keyspace 信息。逻辑 database 编号不是独立的物理实例。

## 调查方法

先用 health 确认服务及角色，再按问题检查 memory、clients、replication、slowlog 或 database info。INFO、内存和复制大多是实例范围数据，不可把整体内存或键数写成某应用专属占用。slowlog 是有限的最近记录，需要说明时间与截断范围。

工具没有键值正文查询或全量扫描能力，不根据标签或“键值库”分类借用其他类型工具。参数与结果见 [工具参考](references/tools.md)。
