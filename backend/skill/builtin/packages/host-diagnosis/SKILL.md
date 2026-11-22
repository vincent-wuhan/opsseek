---
name: host-diagnosis
description: Investigate Linux host state, processes, listening ports, and bounded host log files when a Host resource is in scope.
metadata:
  platform: opsseek
  resource-kind: Host
---

# 主机诊断

用于已关联 Host 的 Linux 主机问题。先确认问题是主机级还是进程级：主机 CPU、内存和健康状态不能证明某个应用实例的状态。

## 调查方法

1. 先用 `host_info`、`host_health` 或 `host_metrics` 建立主机事实；采样秒数只在需要短窗口变化时使用。
2. 对应用问题，使用已知 PID 或命令行关键字调用 `host_processes`，记录 PID、启动时间、命令行、状态、CPU 和内存。
3. 仅对已定位的 PID 调用 `host_process_listeners`。不要把应用 UUID、端口或名称当成 PID。
4. 只在关联配置给出实际文件路径时调用 `host_file_logs`，并用时间和关键词缩小范围。`stdout` 是输出目标而不是宿主文件路径。

进程不存在、权限不足、路径不是普通文件、结果被截断均是证据限制，不可改写为“应用正常”。如已得到足以回答问题的实例级事实，不机械遍历无关进程。

## 结果解释

工具结果包含采集时间、目标主机和可能的 `partial` 标记。CPU、内存与监听端口有不同对象范围；报告时说明是否为主机整体、某个进程或某次有界日志读取。具体参数见 [工具参考](references/tools.md)。
