---
name: elasticsearch-builtin
description: 使用只读 Elasticsearch 工具调查集群、节点、索引、分片、设置和映射，明确状态与文档内容的边界。
metadata:
  display: Elasticsearch 运维
  version: 1.0.0
  objects: Elasticsearch
  tags: 诊断,巡检,报告,优化
license: MIT
compatibility: ""
allowed-tools: ""
---

# Elasticsearch 运维

此技能用于 Elasticsearch 集群、索引和分片的只读调查。集群状态、分片分配和索引统计是不同层面的证据，不能从一个字段直接推出业务检索是否完全正常。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于集群健康、节点、索引、分片、设置、索引 mapping 和受限文档检索问题。不能修改索引、重分配分片或执行脚本。

## 调查路径

先用 `elasticsearch_health`、`elasticsearch_cluster_info` 和 `elasticsearch_nodes` 确认集群与节点背景。索引问题通过 `elasticsearch_indices` 缩小到具体索引，再用 `elasticsearch_shards` 观察分片状态；配置或字段问题仅对已确认索引调用 `elasticsearch_settings` 和 `elasticsearch_index_mapping`。

状态为 `yellow` 时，应进一步检查主副本分配和相关索引，而不是直接描述为不可读。出现节点、分片或索引异常时，再结合关联应用日志与指标确认实际影响。

## 工具协同

`elasticsearch_indices` 是索引定位入口，`elasticsearch_shards` 解释该索引的分片分布，`elasticsearch_settings` 与 `elasticsearch_index_mapping` 分别解释设置与字段定义。索引名必须来自应用绑定、用户明确目标或前一步结果，不能依据相似名称推测。

需要验证业务文档或检索条件时，使用 `elasticsearch_query`。它只接受一个确定索引和 Query DSL 的 `query` 对象，可选 `source` 字段清单、`sort` 与有界 `limit`；最多返回 500 个文档和 256 KiB。不要使用通配索引、脚本、运行时映射或无条件检索；先从用户目标、绑定或索引 mapping 确认字段，再构造尽可能小的查询。

`elasticsearch_health` 反映集群整体状态，不代替具体索引和查询路径的验证；节点信息与分片信息应共同使用以判断风险范围。

## 证据边界

索引统计不是检索结果，mapping 不是业务文档样本。HTTP 原始 JSON 和数组应按实际字段解释，避免假设统一字段。不可见索引、权限不足、数据截断和查询限制都需要明确说明。

## 巡检要点

巡检应关注集群健康、节点可见性、索引与分片异常、关键索引设置或 mapping 的可读性。若用户关心实际检索质量，可通过 `elasticsearch_query` 对已确认索引执行最小范围的只读验证；不能以集群 green/yellow/red 替代。

## 报告口径

报告注明集群、节点、索引和分片范围，区分整体健康、对象状态、配置事实和未覆盖的文档/检索验证。保留采集时间与任何权限或返回限制。
