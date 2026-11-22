---
name: application-diagnosis
description: Route application diagnosis through instances, runtime resources, bound business resources, and declared dependencies based on the question.
metadata:
  platform: opsseek
  resource-kind: application
---

# 应用诊断

应用、实例、承载运行时、关联资源与应用依赖是不同对象。此技能负责按问题建立调查路径，不替代各资源技能的工具手册。

## 调查方法

1. 使用应用上下文、项目拓扑或关系信息确认目标应用、实例、运行时和关联资源。配置关系只是调查入口，不是实时状态或调用链。
2. 依据问题选择相关证据源：进程/容器/Pod 状态、监听地址、日志、指标、数据库、消息或代码仓库。相关工具由已关联资源和当前授权决定。
3. 先完成有依赖的定位步骤，再继续实例级或资源级取证。主机或节点级数据不能冒充应用实例数据；数据库或共享资源的实例统计不能直接归因于单个应用。
4. 当工具仍能安全、授权且直接回答未解决问题时继续调查；不要以“建议检查日志”代替可用工具调用。

## 业务目标与边界

数据库资源凭据的入口库与应用绑定的目标库可不同。适配器保留诊断账户，绑定只指定业务 database、Service Name、SID、schema、表或路径等目标；目标冲突时先缩小范围，不回退到默认库。代码仓库快照只能说明源码，不能替代运行时证据。

说明每项结论的对象范围、采集时间、关系来源和未核验项。缺少关联、权限或专用工具时应明确缺口，而不凭名称猜测连接信息。
