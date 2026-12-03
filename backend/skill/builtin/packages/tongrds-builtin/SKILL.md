---
name: tongrds-builtin
description: 使用只读 TongRDS 工具调查可用性、内存、客户端、复制、慢日志、逻辑数据库与已明确键值。
metadata:
  display: TongRDS 运维
  version: 1.0.0
  objects: TongRDS
  tags: 诊断,巡检,报告,优化,数据库,查询,连接,慢查询
license: MIT
compatibility: ""
allowed-tools: ""
---

# TongRDS 运维

此技能用于采用 Redis 兼容协议的 TongRDS 实例。应用绑定中的 database 是逻辑编号，内存、客户端、复制和多数 INFO 指标仍属于实例范围，不能直接视为单个应用占用。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于连通性、服务版本、内存、客户端、复制、慢日志、键空间和已明确键值问题。工具使用 TongRDS 前缀，不能改调 Redis 工具；不执行写命令、Lua、扫描全量键或管理操作。

## 调查路径

先使用 `tongrds_health` 确认连接、版本、模式和角色，再按问题使用 `tongrds_memory`、`tongrds_clients`、`tongrds_replication`、`tongrds_slowlog` 或 `tongrds_database_info`。先读实例级状态，再缩小到用户明确的键或业务绑定；空慢日志、空键或未提供指标不等于整个业务正常。

## 工具协同

`tongrds_memory` 与 `tongrds_clients` 说明实例资源和连接压力，`tongrds_replication` 用于理解角色与复制，`tongrds_slowlog` 用于检查近期受限慢操作，`tongrds_database_info` 用于逻辑数据库和键空间背景。它们都可能覆盖多个应用，报告时不能把实例级结果直接归因于单个应用。

需要读取已知键值时，使用 `tongrds_query`。它只接受 `GET`、`MGET`、`HGET`、`HMGET`、集合基数/成员、排序集合、列表、TTL、TYPE、EXISTS 等白名单只读命令，并限制参数数量和范围。键名必须来自用户明确目标、应用绑定或前一步证据；不要猜测键前缀，也不要用范围查询代替键扫描。

## 证据边界

`INFO`、内存、客户端、复制和慢日志是实例级事实。逻辑 database 也不保证应用独占，慢日志缺失不代表没有性能问题。查询返回 null、权限不足、命令不支持和结果截断必须分别说明；不会因为数据为空而自动推断业务状态。

## 巡检要点

巡检可关注连通性、角色和复制异常、内存压力、客户端数量、慢操作和关键键的存在或 TTL。需要检查业务数据时，应由任务说明明确给出键和报告口径；不能对未知键空间做全量枚举。

## 报告口径

报告注明实例级与业务级证据、逻辑数据库编号、采集时间、返回限制和权限缺口。将直接工具结果与应用侧错误、延迟或日志证据分开陈述，避免把关联关系当成因果结论。
