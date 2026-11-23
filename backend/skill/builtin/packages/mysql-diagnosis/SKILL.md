---
name: mysql-diagnosis
description: 使用范围受控的只读 MySQL 工具调查可用性、连接、阻塞、性能、容量与表结构，并保留实例和业务库边界。
metadata:
  platform: opsseek
  resource-kind: MySQL
---

# MySQL 诊断

此技能用于 MySQL 的数据库级只读诊断。资源账户由适配器持有，应用绑定中的 database 是业务目标，不要求模型填写密码或把绑定用户名当作登录凭据。

## 适用范围

适用于服务健康、连接数、活跃查询、锁等待、慢查询、性能计数、表与列结构问题。工具不提供任意 SQL、表数据读取或写入能力，不能用诊断结果执行修复操作。

## 调查路径

先以 `mysql_health`、`mysql_database_info`、`mysql_status` 建立连接、版本和实例背景。并发、连接或阻塞问题依次查看 `mysql_connection_stats`、`mysql_active_queries` 和 `mysql_lock_waits`；性能问题再结合 `mysql_slow_queries` 与 `mysql_performance`。

结构问题先用 `mysql_tables` 确认数据库中的实际表名，再调用 `mysql_table_columns` 或 `mysql_table_structure`。业务库、表名、数量与时间阈值必须来自应用绑定、用户问题或前一步结果。

## 工具协同

`mysql_connection_stats`、`mysql_active_queries` 与 `mysql_lock_waits` 分别提供连接、执行中语句和等待关系，应按同一实例与相近采集时间交叉解释。`mysql_slow_queries` 与 `mysql_performance` 通常是 performance_schema 的历史或累计统计，需要与当前活跃查询区分。

`mysql_tables` 是结构调查的入口；只有已确认库表才应查询列或结构。实例范围结果可用于判断风险，但不能直接等同于某一应用的连接或占用。

## 证据边界

慢查询与性能数据受 performance_schema 配置和权限影响；无返回不等于没有慢查询。连接、锁和活跃查询都是快照，累计调用与累计耗时不是实时速率。

当目标库不可见、权限不足或结构工具没有结果时，应明确能力限制，不回退到默认库或猜测表名。不要输出凭据、完整敏感 SQL 或业务数据。

## 巡检要点

巡检应检查服务可达性、连接压力、持续锁等待、显著慢查询、异常活跃语句和绑定业务库的结构可见性。对没有业务库绑定的资源，只报告实例健康与可采集风险，不冒充业务库巡检。

## 报告口径

报告标注实例与业务库范围、采集时间、统计类型和结构对象。将即时阻塞、累计性能、表结构观察和待核验项分开说明。
