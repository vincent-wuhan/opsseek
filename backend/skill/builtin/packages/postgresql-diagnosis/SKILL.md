---
name: postgresql-diagnosis
description: Diagnose PostgreSQL health, sessions, blocking, performance, replication, capacity, and schema through bounded read-only tools.
metadata:
  platform: opsseek
  resource-kind: PostgreSQL
---

# PostgreSQL 诊断

用于已关联 PostgreSQL 的健康、连接、阻塞、慢查询、表结构和容量问题。资源凭据连接的入口库与应用绑定的业务库可以不同；这是正常分层，不应自行回退到默认库。

## 调查方法

1. 先用 health、database info、sessions 或 connection stats 判断连接与并发背景。
2. 对阻塞或延迟依次检查 active/long-running queries、locks、slow queries 和 performance；慢查询统计是历史聚合，不能当作一次实时请求。
3. 对结构问题先定位 schema/table，再读取 tables、columns、structure 或 schema lookup。不要假定 schema 一定为 `public`。
4. 只有问题需要时检查 replication、capacity、vacuum 或 extensions。`explain` 仅用于受限 SELECT 计划，不执行 ANALYZE；vacuum 工具只读取统计与配置。

工具输出中的 `available=false`、`reason` 和 `capacity_known=false` 必须原样解释。连接、锁与实例统计通常不是某应用独占数据。参数见 [工具参考](references/tools.md)。
