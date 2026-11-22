---
name: oracle-diagnosis
description: Diagnose Oracle availability, sessions, locks, SQL performance, schema objects, and capacity using bounded read-only resource tools.
metadata:
  platform: opsseek
  resource-kind: Oracle
---

# Oracle 诊断

用于 Oracle 实例和业务目标的只读调查。Service Name 或 SID 是连接定位符，schema 是对象 owner，两者不可互换。

## 调查方法

先确认 health 和 database info；并发或故障使用 status、connection stats、active queries、lock waits 和 slow/performance 工具。对象问题先明确 owner/schema 与表，再读取 tables、columns 或 structure。动态性能视图和 SQL 游标统计可能受版本及权限限制；累计 SQL 耗时不表示本次请求耗时。

结果中的不可用原因、空记录和权限错误必须保留。工具不提供任意 SQL 执行、数据修改或凭据展示。详细参数见 [工具参考](references/tools.md)。
