---
name: oceanbase-builtin
description: 使用只读 OceanBase 工具调查 MySQL 或 Oracle 租户模式下的连接、查询、锁、性能与表结构，并保留模式差异。
metadata:
  display: OceanBase 运维
  version: 1.0.0
  objects: OceanBase
  tags: 诊断,巡检,报告,优化,数据库,查询,连接,慢查询
license: MIT
compatibility: ""
allowed-tools: ""
---

# OceanBase 运维

此技能用于 OceanBase 数据库或租户的只读调查。应先识别当前接入的 MySQL 或 Oracle 兼容模式，再解释查询、锁和对象结构，不能把某一上游数据库的全部视图能力直接假定为可用。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于健康、数据库信息、连接、活动查询、锁等待、慢查询、性能和表结构问题。`oceanbase_query` 可执行一条有行数和字节上限的受限只读 `SELECT` 或 `WITH` 查询；允许普通注释、末尾一个分号、内置类型转换及允许的聚合、窗口和系统函数。不能执行写入、租户修改、锁定查询、文件导出、可执行注释或多语句 SQL。不同版本、租户模式和账户权限可能影响可见字段。

检查规则使用资源配置的兼容模式，不由模型选择。MySQL 模式支持 `SHOW [GLOBAL|SESSION] VARIABLES/STATUS [LIKE '模式']`；Oracle 模式允许 `v$session` 等动态视图名称及允许表中的 `SYS` 函数。未知函数、自定义类型和特殊转义语法被拒绝时应改写查询或使用固定工具。平台建立只读事务失败时停止执行，不会降级为普通事务查询。

## 调查路径

先调用 `oceanbase_health`、`oceanbase_database_info`、`oceanbase_status` 确认连接、租户与兼容模式背景。连接或阻塞问题依次读取 `oceanbase_connection_stats`、`oceanbase_active_queries`、`oceanbase_lock_waits`；性能问题结合 `oceanbase_slow_queries` 与 `oceanbase_performance`。

结构问题先用 `oceanbase_tables` 确认当前目标库或 schema 下的对象，再调用 `oceanbase_table_columns`、`oceanbase_table_structure`；需要业务状态报表时才使用 `oceanbase_query`。目标库、租户、schema 或表应来自绑定和前一步结果。

## 工具协同

`oceanbase_active_queries`、`oceanbase_lock_waits` 与 `oceanbase_connection_stats` 都是当前范围的快照；`oceanbase_slow_queries` 为最近窗口内 SQL ID 聚合，需同当前快照区分。表结构工具和 `oceanbase_query` 仅对已确认对象使用；查询截断时不能因 MySQL 或 Oracle 相似语义而猜测缺失数据。

实例、租户和应用绑定库的范围需要明确。共享租户的统计不能直接说明某个应用独占了资源。

## 证据边界

SQL Audit、进程、锁视图与性能字段会随兼容模式、版本和权限变化；不可用不等于没有问题。最近三十分钟或工具返回的有限窗口不代表完整历史，累计耗时也不是瞬时速率。

不要输出连接凭据、完整业务 SQL 或数据。目标范围不明确时，应先报告需要的业务库或 schema，而不是回退到入口库。

## 巡检要点

巡检应关注连接可达性、租户模式、连接压力、持续锁等待、近期慢 SQL、性能异常和绑定对象的结构可见性。报告中应写明兼容模式及未能读取的视图或字段。

## 报告口径

报告按实例、租户、业务库/schema 和表对象划分范围，保留采集时间和历史窗口。把模式差异与权限缺口视为限制，避免将兼容模式误述为完整上游数据库能力。
