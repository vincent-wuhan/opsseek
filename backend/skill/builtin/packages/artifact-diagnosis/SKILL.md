---
name: artifact-diagnosis
description: Investigate Artifact repository relationships and evidence boundaries without inventing package download or registry APIs that are not connected.
metadata:
  platform: opsseek
  resource-kind: Artifact
---

# 制品库诊断

当前没有 Artifact 专用的原生诊断工具或固定 Agent 映射。可使用已关联的运行时、代码仓库、监控或运行时发现的 MCP 工具进行取证，但必须以实际目录为准。

制品库配置、名称和关联关系只能说明调查线索，不能证明制品存在、版本已部署、下载成功或漏洞状态。若问题需要制品清单、元数据、下载或校验，而当前没有已授权工具，应明确说明能力缺口并保留可用关联证据。
