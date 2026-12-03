---
name: oracle-builtin
description: 使用范围受控的只读 Oracle 工具调查可用性、会话、锁、性能和对象结构，区分 Service Name、SID 与对象 schema。
metadata:
  display: Oracle 运维
  version: 1.0.0
  objects: Oracle
  tags: 诊断,巡检,报告,优化,数据库,查询,连接,慢查询
license: MIT
compatibility: ""
allowed-tools: ""
---

# Oracle 运维

此技能用于 Oracle 数据库的只读调查。Service Name 或 SID 是连接定位符，schema 是对象 owner；资源诊断账户与应用绑定的目标服务或 schema 可以不同。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于健康、连接、活动语句、锁等待、慢 SQL、性能计数、表与列结构问题。`oracle_query` 可执行一条有行数和字节上限的受限只读 `SELECT` 或 `WITH` 查询；允许普通注释、末尾一个分号及 `v$session` 等动态视图名称。不能执行写入、结构修改、会话控制、序列推进、锁定查询、可执行注释或多语句 SQL。动态视图是否可读受 Oracle 版本和账户权限限制。

只读公共表表达式、内置类型转换、窗口函数与允许的系统函数可用于调查；允许表中的 `SYS` 限定函数也可使用。未知函数、自定义类型和特殊转义语法被拒绝时，可改写为受支持的形式或使用固定工具。平台先建立数据库只读事务，再执行查询；无法建立保护时会停止，不应建议降级为可写执行。

## 调查路径

先用 `oracle_health`、`oracle_database_info`、`oracle_status` 确认数据库背景。连接与会话风险依次查看 `oracle_connection_stats`、`oracle_active_queries`、`oracle_lock_waits`；性能与历史 SQL 使用 `oracle_slow_queries`、`oracle_performance`。

对象问题先用 `oracle_tables` 确认 schema owner 下的表，再通过 `oracle_table_columns` 和 `oracle_table_structure` 读取结构；业务状态报表仅在对象已确认后使用 `oracle_query`。目标 Service Name、SID、schema 和表名应来自绑定或前序发现，不能依据连接入口或显示名猜测。

## 工具协同

`oracle_active_queries` 与 `oracle_lock_waits` 需结合会话、对象与采集时间解释；`oracle_slow_queries` 和 `oracle_performance` 是视图可见范围内的历史或累计信号。`oracle_tables` 到表结构工具形成对象定位链，schema owner 必须明确；`oracle_query` 的截断结果不能视为完整业务集合。

实例或租户层面的连接、性能和锁信号可提示风险，但不能直接归因某应用。若一个应用绑定多个对象，应分别描述其范围。

## 证据边界

动态性能视图、慢 SQL 和对象元数据受权限与版本影响；失败、空结果和受限字段应如实保留。游标累计耗时不等于当前调用耗时，连接或锁的快照不等于历史全貌。

不要泄露连接描述、凭据、完整 SQL 或业务数据。无法访问目标 schema 时，不能以入口账户默认 schema 代替。

## 巡检要点

巡检可关注可达性、连接压力、阻塞、持续活动 SQL、明显的慢 SQL 与绑定 schema 的结构可见性。应报告使用的连接定位符和对象范围，未获视图权限时说明不能验证的项目。

## 报告口径

报告区分数据库实例、Service/SID、schema owner 和表对象，注明采集时间与统计范围。将即时会话状态、累计性能和结构事实分别表述。
