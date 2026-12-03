---
name: nats-builtin
description: 使用只读 NATS 与 JetStream 工具调查服务连接、Stream、Consumer 和可见积压，不发布或消费消息。
metadata:
  display: NATS 消息
  version: 1.0.0
  objects: NATS
  tags: 诊断,巡检,报告,优化
license: MIT
compatibility: ""
allowed-tools: ""
---

# NATS 运维

此技能用于 NATS 服务和 JetStream 的只读调查。应区分服务连接、JetStream 账户状态、Stream 配置和 Consumer 进度；单次快照只能反映采集时刻，不等同于消息端到端可靠性证明。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以任务目标为准按需取证，不要求固定顺序，也不要求必须发现故障。

适用于服务连通性、集群背景、JetStream Stream、Consumer 和可见积压问题。工具不发布、消费、确认、删除消息，也不修改 Stream、Consumer、账户或服务配置。

## 调查路径

先用 `nats_health` 与 `nats_server_info` 确认连接服务器、JetStream 是否可用和集群背景。需要 JetStream 范围时，先调用 `nats_jetstream_status` 和 `nats_streams`，再用 `nats_stream_info` 查看明确 Stream；Consumer 问题先列出 `nats_consumers`，再读取 `nats_consumer_info`。

只有配置了 NATS 监控端点时才调用 `nats_connections`。未配置监控端点应记录为能力边界，不能表述为没有客户端连接。

## 工具协同

`nats_streams` 用于定位对象，`nats_stream_info` 说明单个 Stream 的存储和消息状态；`nats_consumers` 与 `nats_consumer_info` 共同说明 Consumer 的进度、待处理和确认状态。Stream 与 Consumer 名称必须来自用户上下文或前序工具结果。

集群连接、JetStream 账户和 Consumer 状态需要按同一采集时刻关联。不要把不同 Stream 或 Consumer 的状态合并为同一个应用结论，除非关联配置或返回事实明确建立关系。

## 证据边界

JetStream 未启用、账户无权限、监控端点未开放、列表受到上限约束，都属于未覆盖或能力限制。空 Stream、Consumer 或积压值不能证明业务未生产消息、未丢消息或已被下游正确处理。

连接摘要只来自可选监控端点，可能不覆盖跨网关、叶节点或受权限控制的客户端。不得将一次健康连接表述为整个集群或业务链路持续健康。

## 巡检要点

巡检可关注服务连通性、JetStream 是否启用、关键 Stream/Consumer 是否可定位，以及可见的消息、存储、待处理或确认风险。没有绑定关键对象时，只能输出账户或集群级状态报告。

## 报告口径

报告注明服务器、JetStream 账户、Stream、Consumer 和采集时间。区分已验证事实、推断、未覆盖范围和后续建议；说明观察的是管理面和进度快照，不是消息一致性审计。
