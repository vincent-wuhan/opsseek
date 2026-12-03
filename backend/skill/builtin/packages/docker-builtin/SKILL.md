---
name: docker-builtin
description: 通过关联 Docker 资源调查 dockerd 或 containerd 承载的容器状态，并如实保留各守护进程的能力差异。
metadata:
  display: Docker 运维
  version: 1.0.0
  objects: Docker
  tags: 诊断,巡检,报告,优化,进程,容器,CPU,内存,监听
license: MIT
compatibility: ""
allowed-tools: ""
---

# 容器诊断

此技能用于 Docker 类型资源中的容器、镜像、运行状态、端口、日志和资源用量调查。应先定位具体容器，再读取实例细节，不把平台应用 ID 当作容器 ID。

## 适用范围

本技能可用于诊断排障、定期巡检、报告和优化分析。以当前任务目标为准按需取证，不要求必须发现故障，也不将检查项固化为必走流程。

适用于容器是否运行、启动时间、镜像、环境与挂载、端口映射、瞬时资源用量以及有限日志或文件内容的问题。所有工具只读，不跟随日志流、不进入容器执行命令，也不更改容器、镜像或网络。

## 调查路径

先用 `docker_health` 确认容器 daemon 可连接，再用 `docker_info` 了解引擎与容量背景，必要时用 `docker_images` 核对镜像线索。再用 `docker_containers` 根据名称、标签、应用线索或状态定位候选容器；从返回结果取得真实十六进制 ID 或人类可读名称后，用 `docker_container_inspect` 确认状态、启动时间、环境和挂载。

实例已确认后，按问题调用 `docker_container_stats`、`docker_container_listeners`、`docker_container_logs` 或 `docker_container_file`。日志和文件读取都应限定数量、时间或关键词；不要在未定位容器时直接读取大范围日志。

## 工具协同

`docker_containers` 的 ID 只在它是实际 Docker 十六进制 ID 时填入 `container_id`，返回的名称填入 `container_name`。`docker_container_inspect` 建立实例事实，`docker_container_stats` 给出一次快照，`docker_container_listeners` 读取 Docker 报告的可访问端口映射，`docker_container_logs` 与 `docker_container_file` 分别读取有界日志与明确路径的普通文件。

端口映射是引擎可见地址，不必然是容器内进程真实监听；若需要进程级事实，应结合关联 Host 或其他运行时证据。

## 证据边界

`dockerd` 可提供日志、容器文件、统计和监听端口；`containerd` 当前仅支持引擎信息、镜像、容器列表和 inspect。containerd 缺少的能力必须报告为不可用，不能通过宿主文件读取进行替代。

容器状态、一次统计和有限日志都带时间边界；停止容器的历史、滚动更新前实例以及未返回的分页/截断内容不能被视为已核验。环境变量、挂载与日志可能含敏感信息，引用时只保留必要事实。

## 巡检要点

巡检应关注目标容器是否存在、运行状态与重启迹象、已知镜像是否符合预期、端口映射是否存在，以及在可支持的引擎上是否出现持续资源压力或异常日志。对 containerd 资源，应明确哪些项目因适配限制未检查。

## 报告口径

报告应写明守护进程类型、实际容器标识、采集时间和查询范围。将“未发现容器”限定为所使用的名称、标签或状态过滤条件，避免将容器级事实泛化为整个应用。
