---
name: tong-http-server-diagnosis
description: Investigate TongHttpServer through its associated runtime and explicitly available observability or MCP evidence without assuming Nginx compatibility.
metadata:
  platform: opsseek
  resource-kind: TongHttpServer
---

# TongHttpServer 诊断

TongHttpServer 当前没有专用原生适配器或固定 Agent 映射。通过关联运行时的进程、容器、Pod、监听地址和日志，或通过实际发现的监控/MCP 工具调查。

不要将其视为 Nginx 或猜测其管理端口、配置格式和日志路径。关联关系仅提供入口；缺少可调用证据源时，说明不能直接验证服务状态或请求错误。
