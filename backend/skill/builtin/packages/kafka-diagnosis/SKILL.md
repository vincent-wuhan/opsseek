---
name: kafka-diagnosis
description: Diagnose Kafka broker, topic, partition, consumer group, and bounded consumer lag state without consuming or changing offsets.
metadata:
  platform: opsseek
  resource-kind: Kafka
---

# Kafka 诊断

用于 Kafka 可用性、主题、分区、消费组和积压调查。工具只读，不消费消息、不提交或重置 offset。

## 调查方法

先用 health、brokers 或 cluster info 确认集群背景。主题问题读取 topics 与 topic partitions；积压问题读取 consumer groups 后调用 consumer lag，并逐分区比较 current offset、end offset 和 lag。`limit` 有上限，当前积压工具不支持按应用专属筛选。

没有消费组、空积压或截断都需要结合实际查询范围说明，不能据此推断业务端到端健康。参数与结果见 [工具参考](references/tools.md)。
