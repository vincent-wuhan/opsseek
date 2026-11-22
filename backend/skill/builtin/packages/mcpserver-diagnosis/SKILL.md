---
name: mcpserver-diagnosis
description: Use dynamically discovered and authorized MCP Server tools safely when their runtime schemas and read-only properties are known.
metadata:
  platform: opsseek
  resource-kind: MCPServer
---

# MCP Server 诊断

MCPServer 没有固定的静态工具表。每次执行只能使用当前远端发现、资源类型允许列表和授权策略同时允许的工具。

先阅读本轮工具目录的名称、描述和输入 Schema，再决定是否调用。动态元数据不证明工具只读；诊断任务也不会自动获得写入权限。发现失败、空目录、策略拒绝和工具执行失败应分别说明，不能用另一个资源类型的工具名替代。不要在静态技能中承诺某个远端一定存在特定能力。
