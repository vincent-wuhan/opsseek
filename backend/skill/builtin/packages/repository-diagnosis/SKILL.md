---
name: repository-diagnosis
description: Inspect a pinned Git or Bundle repository snapshot through bounded read-only tree, file, search, branch, status, and metadata tools.
metadata:
  platform: opsseek
  resource-kind: Repository
---

# 代码仓库诊断

用于从已关联 Git 或 Bundle 仓库快照提取源码证据。源码可证明实现与配置，不可证明线上当前运行事实。

## 调查方法

先用 branches、status 或 metadata 确认固定 revision。按问题逐步调用 tree、search 与 file：`repository_path` 是仓库根的相对目录，可省略或为空；`file_path` 也是相对路径，不能填写平台资源 ID 或外部定位符。

树、搜索和文件读取都有 offset、next_offset、done/complete/truncated 语义。只有 `done` 且搜索 `complete=true` 才能称为已读完范围。回答必须交代检查的 branch/commit、目录或文件范围及截断情况。参数见 [工具参考](references/tools.md)。
