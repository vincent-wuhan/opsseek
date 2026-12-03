---
name: rabbitmq-builtin
description: 使用范围受控的 RabbitMQ Management API 只读工具调查集群、队列、连接、信道、消费者与虚拟主机。
metadata:
  display: RabbitMQ 运维
  version: 1.0.0
  objects: RabbitMQ
  tags: 诊断,巡检,报告,优化
license: MIT
compatibility: ""
allowed-tools: ""
---

# RabbitMQ 运维

此技能用于 RabbitMQ 集群、队列、连接、信道与消费者的只读调查。Management API 返回的是有界管理面数据，队列或连接存在不等于消息已被正确处理。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于健康、概览、节点、队列、交换机、连接、信道、消费者和 virtual host 问题。工具不发布或消费消息、不删除队列、不修改绑定、权限或策略。

## 调查路径

先用 `rabbitmq_health`、`rabbitmq_overview` 与 `rabbitmq_nodes` 确认集群背景。再按问题读取 `rabbitmq_vhosts`、`rabbitmq_queues`、`rabbitmq_exchanges`；连接与消费者问题组合 `rabbitmq_connections`、`rabbitmq_channels`、`rabbitmq_consumers`。

应用名称、队列、vhost 或连接线索通常需在返回结果中匹配，因为当前业务入参为空。不要假定服务端已按应用、queue 或 vhost 过滤。

## 工具协同

`rabbitmq_queues`、`rabbitmq_consumers` 和 `rabbitmq_channels` 可共同解释消费端是否可见及队列积压线索；`rabbitmq_connections` 和 `rabbitmq_nodes` 用于区分连接与节点背景。查询时应保留实际返回范围和条目数量。

交换机、队列、消费者之间的名字相似不构成绑定关系证据，只有返回的明确字段或已关联配置可建立关联。

## 证据边界

工具返回受 Management API 视图、权限和上限约束。空列表、无法看到 vhost 或有限分页都不能说明系统没有消息或消费者。队列管理面状态不证明消费者业务处理成功，也不能证明消息无丢失。

## 巡检要点

巡检应关注集群可达性、节点可见性、目标 vhost/队列/消费者是否可定位，以及队列深度、未确认或连接异常等可见风险线索。没有应用专属过滤条件时，要报告为集群或管理面范围。

## 报告口径

报告注明集群、vhost、队列或消费者对象、返回范围和采集时间。区分管理面观察、可能的业务影响和需要消息链路验证的部分。
