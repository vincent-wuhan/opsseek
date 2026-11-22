---
name: rabbitmq-diagnosis
description: Diagnose RabbitMQ management state for nodes, queues, exchanges, connections, channels, consumers, and vhosts through bounded read-only calls.
metadata:
  platform: opsseek
  resource-kind: RabbitMQ
---

# RabbitMQ 诊断

用于 RabbitMQ 集群与消息积压线索调查。先确认 health/overview，再按问题查看 nodes、queues、exchanges、connections、channels、consumers 或 vhosts。

当前业务工具参数通常不提供 vhost 或 queue 的服务端筛选；应在返回结果中匹配目标并说明结果可能有界或截断。不得发布或消费消息、删除队列、修改绑定或将消费者存在误写为业务处理成功。

参数及管理 API 返回范围见 [工具参考](references/tools.md)。
