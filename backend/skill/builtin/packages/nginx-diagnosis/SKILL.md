---
name: nginx-diagnosis
description: Investigate Nginx-related runtime, log, configuration, and monitoring evidence without assuming an Nginx control-plane adapter exists.
metadata:
  platform: opsseek
  resource-kind: Nginx
---

# Nginx 诊断

当前没有 Nginx 专用原生诊断适配器或固定 Agent 映射。应通过关联 Host、Docker、Kubernetes、Loki、Prometheus 或已发现 MCP 工具调查进程、容器、Pod、日志、端口和指标。

先依据实际运行时定位 Nginx 实例，再按问题读取有界日志或指标。不要假定配置文件路径、模块、状态页、访问日志格式或已有 Nginx API；缺少运行时关系或工具时必须说明不能直接验证。
