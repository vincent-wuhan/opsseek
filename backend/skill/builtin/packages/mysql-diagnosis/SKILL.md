---
name: mysql-diagnosis
description: Diagnose MySQL availability, sessions, locks, query performance, database structure, and capacity with scoped read-only tools.
metadata:
  platform: opsseek
  resource-kind: MySQL
---

# MySQL 诊断

用于 MySQL 资源的数据库级调查。应用绑定中的 database 是业务目标，资源凭据仍由适配器持有；不要要求模型填写密码或把绑定用户名当成登录账户。

## 调查方法

先确认 health/database info，再按问题选择 connection stats、active queries、lock waits、slow queries 或 performance。结构问题使用 tables、table columns、table structure；容量问题使用 capacity。慢查询依赖可用的 performance_schema 统计，累计调用数和耗时不是瞬时速率。

实例范围统计不能直接归因于某一应用。无结果、不可用字段或权限错误应作为限制说明；不可构造任意 SQL 或读取表数据。参数、上下限与结果字段见 [工具参考](references/tools.md)。
