---
name: oceanbase-diagnosis
description: Diagnose OceanBase health, sessions, locks, SQL performance, and schema while respecting MySQL or Oracle compatibility mode.
metadata:
  platform: opsseek
  resource-kind: OceanBase
---

# OceanBase 诊断

用于 OceanBase 租户的只读诊断。先识别资源配置的 MySQL 或 Oracle 兼容模式；兼容模式不等于上游数据库的全部视图、统计和行为都存在。

## 调查方法

从 health、database info 与 status 建立租户背景。再按问题选择 connection stats、active queries、lock waits、slow queries、performance、tables 或结构工具。应用绑定可指定业务 database、Service Name 或 SID；适配器使用资源诊断账户并拒绝相互冲突的目标。

SQL Audit、锁和进程信息会受版本、租户与授权影响。慢查询仅是近期有限聚合，不能报告为完整历史或应用独占事实。参数与结果见 [工具参考](references/tools.md)。
