---
name: elasticsearch-diagnosis
description: Diagnose Elasticsearch cluster, nodes, indices, shards, settings, and mappings using scoped read-only resource tools.
metadata:
  platform: opsseek
  resource-kind: Elasticsearch
---

# Elasticsearch 诊断

用于 Elasticsearch 集群、索引和分片调查。先用 health、cluster info 与 nodes 判断整体状态，再按索引或分片问题读取 indices、shards、settings 或 index mapping。

`yellow` 不必然表示不可读，应检查主副本分配及相关索引。mapping 需要明确 index。当前没有 search 或文档读取工具，索引统计不是检索内容；原始 JSON/数组按实际字段解释，不虚构统一结果。参数见 [工具参考](references/tools.md)。
