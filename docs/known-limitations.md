# 已知限制与容量边界

- 首版为单地域模块化单体，不提供跨地域容灾、商业多租户和计费。
- API 单请求正文默认上限 5 MiB（可通过 `OPSK_HTTP_MAX_BODY_SIZE` 调整），Repository Bundle 使用独立的 `OPSK_REPOSITORY_MAX_BUNDLE_SIZE` 上限、`OPSK_HTTP_READ_TIMEOUT` 上传读超时及 `OPSK_REPOSITORY_TIMEOUT` 预览/读取超时；预览最多返回 1,000 个文件。JSON 业务对象仍使用更严格的 1 MiB 解码上限。单客户端默认限制为每分钟 600 请求。
- 诊断会话最多 20 个目标；Connector 默认单进程并发 8、超时 10 秒、响应 4 MiB（可通过 `OPSK_CONNECTOR_MAX_RESPONSE_SIZE` 调整）。增大限制前必须执行负载验证。
- Scheduler 建议单副本；Worker 可水平扩展，但数据库连接和外部系统配额是共享瓶颈。
- PostgreSQL 和 S3 Bundle 首次读取、上传后或缓存淘汰后需物化为本地裸 Git 仓库；后续相同 Bundle 版本的预览、连接测试和诊断读取命中进程本地缓存。缓存默认位于 `/tmp/opsseek-repository-cache`，受 `OPSK_REPOSITORY_CACHE_MAX_SIZE`（每个进程默认合计 4 GiB）约束并按最近最少使用淘汰；版本变化不会复用旧条目。缓存目录应使用进程/Pod 本地可写目录；多副本部署各 Pod 分别缓存，无法共享命中率。
- `OPSK_CREDENTIAL_KEY` 尚无在线双密钥重加密工具，不得直接替换。
- 不支持无人值守高风险处置、任意 Shell/SQL 和任意生产脚本。
