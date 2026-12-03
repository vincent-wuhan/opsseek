---
name: redis-builtin
description: 使用只读 Redis INFO、慢日志和受限读命令调查可用性、内存、客户端、复制、逻辑数据库与已明确键值。
metadata:
  display: Redis 运维
  version: 1.0.0
  objects: Redis
  tags: 诊断,巡检,报告,优化,数据库,查询,连接,慢查询
license: MIT
compatibility: ""
allowed-tools: ""
---

# Redis 运维

此技能用于 Redis 实例的只读调查。应用绑定中的 database 是逻辑编号，内存、客户端、复制和多数 INFO 指标仍属于实例范围，不能直接视为单个应用占用。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于连接健康、内存压力、客户端数量、复制状态、慢日志和逻辑数据库基础信息。`redis_query` 仅允许 GET、MGET、HGET、HMGET、长度/成员判断和有界 LRANGE/ZRANGE 等白名单读命令；不扫描全量键、不执行写命令、不执行 Lua、不更改复制、淘汰与配置。

## 调查路径

先用 `redis_health` 确认可达性，再根据问题读取 `redis_memory`、`redis_clients`、`redis_replication`、`redis_database_info`。性能线索使用 `redis_slowlog`，并结合同一实例的内存、客户端或复制状态判断是否存在可进一步调查的风险。

如果应用绑定了逻辑 database，应明确它只缩小数据库编号语义；除 `redis_database_info` 和已明确键的 `redis_query` 外，其他实例级信号不能自动归属于该 database 或应用。

## 工具协同

`redis_memory` 说明实例内存及相关状态，`redis_clients` 说明客户端连接背景，`redis_replication` 说明主从或副本事实，`redis_database_info` 提供逻辑库信息，`redis_slowlog` 提供有限的最近慢操作记录。`redis_query` 只在键名和读取范围已被明确授权时使用；应按相近采集时间综合，不把单一慢日志条目作为全局性能结论。

## 证据边界

慢日志是有界最近记录，无法证明完整历史；未看到慢日志不等于没有性能问题。实例级内存、连接与复制数据可由多个应用共享，无法仅凭这些数值判定某应用责任。

不能用 `redis_query` 枚举或猜测键名、前缀、业务数据或过期策略；命令响应过大、权限不足、版本差异和采集时刻均应保留为限制。

## 巡检要点

巡检应关注实例可达性、内存压力、异常客户端数量、复制风险、逻辑库可见性和最近慢日志。对于未绑定具体逻辑库的应用，应将结果标为实例风险而非应用专属风险。

## 报告口径

报告注明实例与逻辑 database 的不同范围、采集时间及慢日志返回数量。将即时 INFO 状态、近期操作线索与待核验的键空间问题分开表达。
