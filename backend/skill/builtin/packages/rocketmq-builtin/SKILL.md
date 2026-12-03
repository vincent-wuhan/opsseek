---
name: rocketmq-builtin
description: 使用只读 RocketMQ NameServer 与 Broker 管理工具调查 Topic、队列路由、订阅组和已配置范围内的集群可用性。
metadata:
  display: RocketMQ 运维
  version: 1.0.0
  objects: RocketMQ
  tags: 诊断,巡检,报告,优化,消息队列,Topic,订阅组,路由
license: MIT
compatibility: ""
allowed-tools: ""
---

# RocketMQ 运维

此技能面向 RocketMQ NameServer、Broker 与其关联的应用。NameServer 用于发现和 Topic 路由，订阅组查询需要资源配置中明确的 Broker 地址；两类范围不可混淆。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。适用于 NameServer 可达性、Topic 可见性、队列路由和已配置 Broker 的订阅组元数据调查。

资源凭据可包含 AccessKey 与 SecretKey，二者必须同时存在。技能只读取元数据，不发送、消费、重试、重置位点、创建或删除 Topic、订阅组和 Broker 配置。

## 调查路径

先通过 `rocketmq_health` 确认 NameServer 可达并获取有界 Topic 汇总；再使用 `rocketmq_topics` 定位候选 Topic。需要确认发布队列与 Broker 归属时，使用 `rocketmq_topic_routes` 查询已确认的 Topic。

只有资源明确配置 `broker_addr` 时，才可使用 `rocketmq_subscription_groups` 获取该 Broker 的订阅组配置。没有 Broker 地址时，应将订阅组覆盖标记为未配置，而不是假定 NameServer 查询等价于 Broker 管理查询。

## 工具协同

Topic 清单和路由信息用于确认命名、Broker 名称和队列分布；它们不等于消息积压、消费速率或端到端投递成功。订阅组配置表也不等于当前在线消费者数、消费位点或实际消费延迟。

工具结果均有上限。需要定位单个 Topic 时优先使用精确名称；不因 Topic 或订阅组不存在就推断整个集群不可用。跨应用共享 Topic 或 Broker 的统计不能直接归因于一个应用。

## 证据边界

未配置 Broker 地址、Broker 权限不足、NameServer 只能部分返回数据或结果被截断时，必须记录未覆盖范围。NameServer、Broker 与应用侧连接状态属于不同层级，不能相互替代。

不要输出 AccessKey、SecretKey、认证令牌或不必要的业务消息内容。资源配置中的 Namespace 仅用于协议隔离，不代表业务租户权限边界。

## 巡检要点

巡检应关注 NameServer 可达性、关键 Topic 是否可定位、Topic 是否具有可见队列路由，以及在已配置 Broker 上订阅组配置是否可读取。没有业务确认的阈值时，只能报告可见性、趋势线索和未覆盖项，不能伪造积压或消费延迟结论。

## 报告口径

报告应注明 NameServer、Namespace、Broker 地址、Topic 与订阅组的实际查询范围、采集时间和权限限制。分别描述 NameServer 发现、Topic 路由和 Broker 订阅组事实，避免将管理面信息表述为端到端消息可用性。
