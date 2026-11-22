---
name: docker-diagnosis
description: Investigate Docker or containerd-backed container state through an associated Docker resource without assuming unsupported daemon capabilities.
metadata:
  platform: opsseek
  resource-kind: Docker
---

# 容器诊断

用于 Docker 类型资源中的容器、镜像、运行状态、端口、日志与资源用量调查。先从容器列表定位具体实例，再读取实例细节；不要把平台应用 ID 当成容器 ID。

## 调查方法

1. 用 `docker_info` 确认引擎与容量背景，用 `docker_containers` 根据已知名称、标签或应用线索找容器。
2. 使用返回的十六进制 ID 填 `container_id`，人类可读名称填 `container_name`；用 `docker_container_inspect` 确认状态、启动时间、环境与挂载。
3. 对已定位容器按问题调用 `docker_container_stats`、`docker_container_listeners`、`docker_container_logs` 或 `docker_container_file`。日志与文件读取都是有界快照，不跟随输出流。

## 接入差异

`dockerd` 支持日志、容器文件、统计和监听端口。`containerd` 当前仅支持引擎信息、镜像、容器列表和 inspect；缺少的日志、文件、统计或监听能力必须说明，而不能以宿主文件读取代替。

端口映射是 Docker 报告的可访问地址，不一定等于进程真实监听。工具参数与范围见 [工具参考](references/tools.md)。
