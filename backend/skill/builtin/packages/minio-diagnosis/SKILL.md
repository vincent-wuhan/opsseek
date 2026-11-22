---
name: minio-diagnosis
description: Diagnose MinIO health, buckets, bounded object metadata, versioning, and lifecycle settings without reading object contents or changing storage.
metadata:
  platform: opsseek
  resource-kind: MinIO
---

# MinIO 诊断

用于对象存储可达性、桶、对象元数据、版本与生命周期调查。先确定 health，再按目标桶和对象逐步读取。

## 调查方法

使用 buckets 确认桶名；用 bucket objects 配合 prefix 和 limit 查找对象；用 object stat 获取一个明确对象的元数据；需要时读取 bucket versioning 或 lifecycle。对象列表是有界返回且无通用 continuation 承诺，不能将一次列表当作完整库存。

结果可包含 key、大小、更新时间、ETag 和 version ID。工具不读取对象正文、不修改生命周期或删除数据。参数见 [工具参考](references/tools.md)。
