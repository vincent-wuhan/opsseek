---
name: kafka-builtin
description: 使用只读 Kafka 工具调查 Broker、主题、分区、消费组和有界积压，不消费消息、不提交或重置位点。
metadata:
  display: Kafka 运维
  version: 1.0.0
  objects: Kafka
  tags: 诊断,巡检,报告,优化
license: MIT
compatibility: ""
allowed-tools: ""
---

# Kafka 运维

此技能用于 Kafka 集群、主题、分区与消费组的只读调查。应区分 Broker 或集群问题、主题分区问题和消费组积压问题，不能从单个主题或分区泛化全局状态。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于服务健康、Broker、主题、分区、消费组与积压问题。工具不生产或消费消息、不提交、回滚或重置 offset，也不会修改主题配置。

## 调查路径

先用 `kafka_health`、`kafka_cluster_info` 和 `kafka_brokers` 确认集群与 Broker 背景。主题问题使用 `kafka_topics` 定位主题，再用 `kafka_topic_partitions` 查看明确主题的分区；消费问题先用 `kafka_consumer_groups` 定位真实消费组，再调用 `kafka_consumer_lag` 分析分区级 current offset、end offset 和 lag。

积压应逐分区比较并结合消费者状态解释。一次无积压、没有消费组或有限返回并不证明业务端到端健康。

## 工具协同

`kafka_topics` 和 `kafka_consumer_groups` 提供对象定位，`kafka_topic_partitions` 和 `kafka_consumer_lag` 分别提供分区与消费进度事实。主题、消费组和 `limit` 必须来自绑定、用户问题或前一步返回；当前积压工具没有按应用专属筛选的能力。

Broker 背景、分区状态和消费积压应按同一集群、主题和采集窗口关联，避免把不同主题或消费组混为一个结论。

## 证据边界

offset 是采集时刻的进度快照，不能单凭一次 lag 判断持续故障。没有消费组、权限不足、被限制的返回数量和跨集群同名主题都要保留为限制。

工具不读取消息内容，也不证明生产端、消费者业务逻辑或下游处理成功。不要把“无积压”表述成没有丢消息或业务完全正常。

## 巡检要点

巡检应关注集群可达性、Broker 可见性、关键主题分区、消费组是否可定位以及持续积压风险。对于未绑定主题或消费组的应用，只能报告集群级或候选对象风险。

## 报告口径

报告注明集群、主题、消费组、分区和采集时间。列出当前 offset、末端 offset 与 lag 的范围，明确这是只读进度观察而非消息一致性审计。
