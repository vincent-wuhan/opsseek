---
name: minio-diagnosis
description: 使用只读 MinIO 工具调查健康、桶、有限对象元数据、版本和生命周期，不读取对象正文或修改存储。
metadata:
  platform: opsseek
  resource-kind: MinIO
---

# MinIO 诊断

此技能用于对象存储的健康、桶和对象元数据调查。桶与对象是不同层级；对象清单是有界返回，不能用一次列表替代完整存储库存。

## 适用范围

适用于服务可达性、桶存在性、对象元数据、版本控制和生命周期设置问题。工具不读取对象正文、不上传、删除、恢复对象，也不修改生命周期。

## 调查路径

先调用 `minio_health` 确认服务，再通过 `minio_buckets` 定位实际桶名。对象问题使用 `minio_bucket_objects` 结合已知 prefix 和合理 limit 查找候选对象；仅对明确对象用 `minio_object_stat` 读取大小、更新时间、ETag 与 version ID。

当问题涉及版本或自动清理时，再调用 `minio_bucket_versioning` 或 `minio_bucket_lifecycle`。桶名、对象键和 prefix 应来自绑定、用户目标或前序结果。

## 工具协同

`minio_buckets` 到 `minio_bucket_objects` 再到 `minio_object_stat` 形成对象定位链。`minio_bucket_objects` 的 prefix 用于缩小范围，limit 用于控制返回；版本与生命周期工具应与同一桶关联解释，而不是泛化到所有桶。

对象元数据可以证明当前可见对象的属性，不能证明对象正文、业务内容、下载成功或客户端权限。

## 证据边界

对象列表没有通用 continuation 承诺，有限返回不代表完整桶。ETag、大小和更新时间是对象元数据，不是业务数据完整性或使用成功的证明。无对象、权限不足和 prefix 过窄应分别说明。

不要回显对象正文、访问密钥或路径中可能出现的敏感信息。版本和生命周期配置存在也不等于其效果已经在对象上执行。

## 巡检要点

巡检应关注服务健康、目标桶可见性、关键对象元数据是否可获取、版本与生命周期设置是否可读取。没有明确桶或对象目标时，应报告为存储服务级检查，不输出业务文件完整性结论。

## 报告口径

报告注明桶、prefix、对象键、返回上限和采集时间。将服务状态、桶配置、对象元数据和未覆盖的对象正文/完整库存分开表达。
