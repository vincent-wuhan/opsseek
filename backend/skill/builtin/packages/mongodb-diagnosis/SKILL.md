---
name: mongodb-diagnosis
description: Diagnose MongoDB connectivity, database statistics, collections, indexes, and bounded sampled field schemas.
metadata:
  platform: opsseek
  resource-kind: MongoDB
---

# MongoDB 诊断

用于 MongoDB 数据库与集合元数据调查。`auth_source` 是认证库，不等于要分析的业务 database。

## 调查方法

先检查 health 和 database info。结构或容量问题先列出 collections，再对明确集合读取 collection stats、indexes 或 collection schema。collection schema 来自有界顶层样本，`sample_size`、字段类型与计数只能说明样本观察，不能宣称完整 Schema。

当前工具不提供任意文档读取、慢查询、连接数或写操作。Agent 模式只有远端实际发现同名并获授权的工具时才具备等价能力。详细参数见 [工具参考](references/tools.md)。
