# I0010-R005 Ingenimax 实验性 Adapter

**迭代：** [I0010](iteration.md)
**需求状态：** 待实施，依赖 R001–R004

## 1. 目标

以固定版本的 Ingenimax/`agent-sdk-go` 实现实验性 Go Runtime Adapter，只验证其是否能在不改变 OpsSeek 平台边界的前提下完成受控诊断与巡检执行。

## 2. 任务清单

| 任务 | 名称 | 主要产出 | 状态 |
| --- | --- | --- | --- |
| T01 | SDK 准入核验 | 许可、版本、Go 兼容性、依赖、漏洞和 API 稳定性结论 | 待实施 |
| T02 | Adapter 基础执行 | 受控 Agent Loop、模型调用、文本与流式事件映射 | 待实施 |
| T03 | 工具回调桥接 | SDK 工具请求经平台 Tool Gateway 执行并返回受限 Observation | 待实施 |
| T04 | 预算与取消 | 迭代、Token、工具、输出、超时和用户取消语义映射 | 待实施 |
| T05 | 技能与专家注入 | 只注入 OpsSeek 已解析的指令、版本和工具限制 | 待实施 |
| T06 | 内建能力禁用 | 默认不启用 SDK 的持久化、Memory、Session、后台任务、MCP、A2A、插件或危险工具 | 待实施 |

## 3. 验收标准

1. Ingenimax 只能由显式测试 Scope 或实验性 Engine 选择，不得成为默认 Runtime。
2. 候选 Adapter 不得直接读取资源、连接 Connector/MCP、访问资源凭据或创建第二套执行状态。
3. SDK 的内建主数据能力未完成映射前必须禁用，而非与 OpsSeek 双写或并存为权威来源。
4. 任一能力不满足统一契约时，该能力不宣称可用；严重不兼容时拒绝选择或明确回退 ADK。
