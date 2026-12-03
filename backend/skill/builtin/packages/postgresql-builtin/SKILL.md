---
name: postgresql-builtin
description: 通过固定只读 PostgreSQL 工具调查连接、会话、阻塞、性能、容量、复制与表结构，区分入口库和业务目标。
metadata:
  display: PostgreSQL 运维
  version: 1.0.0
  objects: PostgreSQL
  tags: 诊断,巡检,报告,优化,数据库,查询,连接,慢查询
license: MIT
compatibility: ""
allowed-tools: ""
---

# PostgreSQL 运维

此技能用于 PostgreSQL 实例、业务数据库、schema 与表的只读调查。资源凭据连接到诊断入口库，应用绑定可指向不同的业务 database、schema 或表；二者不同不表示配置错误。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于可达性、连接与会话、锁等待、长查询、慢查询、容量、复制、扩展、vacuum 统计和表结构问题。`postgresql_query` 可执行一条有行数和字节上限的受限只读 `SELECT`、`WITH` 或 `SHOW 参数名`；允许普通注释和末尾一个分号，字符串中的分号和美元符号不是额外语句。不能执行写入、结构修改、维护命令、锁定查询、可执行注释或多语句 SQL。`postgresql_explain` 仅接收受限只读查询的计划分析，不接受 `SHOW`，不执行 `ANALYZE`。

只读公共表表达式、内置类型转换、聚合与窗口函数可用于报表；允许表中的 `pg_catalog` 系统函数可用于容量或阻塞调查。未知函数、自定义类型和特殊转义语法可能被拒绝，应根据错误改写为受支持的查询或使用现有固定工具，不绕过检查。普通咨询可以展示修改语句，但不能交给只读查询工具执行。

## 调查路径

先用 `postgresql_health`、`postgresql_database_info`、`postgresql_sessions` 与 `postgresql_connection_stats` 确认连接和实例背景。并发或阻塞问题依次读取 `postgresql_active_queries`、`postgresql_long_running_queries`、`postgresql_lock_waits`、`postgresql_locks`、`postgresql_idle_sessions` 和 `postgresql_connection_groups`。

性能问题结合 `postgresql_slow_queries`、`postgresql_performance` 与 `postgresql_explain`；需要业务状态报表时，在已确认业务库、schema 和表后使用 `postgresql_query`。容量、复制和维护问题使用 `postgresql_capacity`、`postgresql_replication`、`postgresql_extensions`、`postgresql_vacuum`、`postgresql_vacuum_table_stats`。结构问题先用 `postgresql_table_schema_lookup` 和 `postgresql_tables` 确认 schema、表名，再读 `postgresql_table_columns` 或 `postgresql_table_structure`。

## 工具协同

schema 与 database 不同。同名表应先由 `postgresql_table_schema_lookup` 确认实际 schema，不能默认 `public`。`postgresql_slow_queries` 的 `limit`、`min_total_ms` 用于有限、累计统计筛选；`postgresql_query` 的 `query`、`max_rows`、`max_bytes` 仅用于已确认对象的最小必要数据读取，返回被截断时不能把结果当作全量；`postgresql_explain` 的查询、schema 和对象必须来自绑定或已发现表，不把用户输入的写入 SQL 送入工具。

数据库级或实例级连接、容量和复制统计不等于某一应用专属用量。只有将应用绑定的业务目标与查询对象对齐，才能说明其相关性。

## 证据边界

慢查询依赖 `pg_stat_statements`；不可用、权限不足或无结果都不能写成“没有慢查询”。累计执行次数和总耗时不是当前瞬时负载；锁、会话与活动查询是采集瞬间的快照。

容量未知、分页或结果截断、共享实例统计和不同入口/目标库均需保留为限制。不要输出连接凭据、完整 SQL 文本或不必要的对象定义。

## 巡检要点

巡检应关注连接可用性、连接接近上限、持续长查询或锁等待、显著的累计慢查询、容量增长、复制异常及业务目标表的维护风险。没有业务库或 schema 绑定时，应将结果表述为实例层面巡检。

## 报告口径

报告注明目标 database、schema、表或实例范围、采集时间和统计窗口。分别呈现即时快照、累计统计和结构事实；对共享实例风险说明无法仅凭该统计归因某个应用。
