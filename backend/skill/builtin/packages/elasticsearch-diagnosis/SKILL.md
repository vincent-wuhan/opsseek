---
name: elasticsearch-diagnosis
description: 使用只读 Elasticsearch 工具调查集群、节点、索引、分片、设置和映射，明确状态与文档内容的边界。
metadata:
  platform: opsseek
  resource-kind: Elasticsearch
---

# Elasticsearch 诊断

此技能用于 Elasticsearch 集群、索引和分片的只读调查。集群状态、分片分配和索引统计是不同层面的证据，不能从一个字段直接推出业务检索是否完全正常。

## 适用范围

适用于集群健康、节点、索引、分片、设置和索引 mapping 问题。当前没有全文 search 或文档读取工具，不能读取业务文档、修改索引或重分配分片。

## 调查路径

先用 `elasticsearch_health`、`elasticsearch_cluster_info` 和 `elasticsearch_nodes` 确认集群与节点背景。索引问题通过 `elasticsearch_indices` 缩小到具体索引，再用 `elasticsearch_shards` 观察分片状态；配置或字段问题仅对已确认索引调用 `elasticsearch_settings` 和 `elasticsearch_index_mapping`。

状态为 `yellow` 时，应进一步检查主副本分配和相关索引，而不是直接描述为不可读。出现节点、分片或索引异常时，再结合关联应用日志与指标确认实际影响。

## 工具协同

`elasticsearch_indices` 是索引定位入口，`elasticsearch_shards` 解释该索引的分片分布，`elasticsearch_settings` 与 `elasticsearch_index_mapping` 分别解释设置与字段定义。索引名必须来自应用绑定、用户明确目标或前一步结果，不能依据相似名称推测。

`elasticsearch_health` 反映集群整体状态，不代替具体索引和查询路径的验证；节点信息与分片信息应共同使用以判断风险范围。

## 证据边界

索引统计不是检索结果，mapping 不是业务文档样本。HTTP 原始 JSON 和数组应按实际字段解释，避免假设统一字段。不可见索引、权限不足、数据截断和没有 search 工具都需要明确说明。

## 巡检要点

巡检应关注集群健康、节点可见性、索引与分片异常、关键索引设置或 mapping 的可读性。若用户关心实际检索质量，应报告需要业务查询或应用证据，不能以集群 green/yellow/red 替代。

## 报告口径

报告注明集群、节点、索引和分片范围，区分整体健康、对象状态、配置事实和未覆盖的文档/检索验证。保留采集时间与任何权限或返回限制。
