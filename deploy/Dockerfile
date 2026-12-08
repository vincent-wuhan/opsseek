# Package artifacts built on the host; no source compilation in this file.
FROM alpine:3.22 AS runtime-base
ARG ALPINE_MIRROR=https://mirrors.tuna.tsinghua.edu.cn/alpine
RUN sed -i "s|https://dl-cdn.alpinelinux.org/alpine|${ALPINE_MIRROR}|g" /etc/apk/repositories
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 65532 nonroot \
    && adduser -D -u 65532 -G nonroot nonroot
USER 65532:65532
ENV HOME=/home/nonroot TZ=Asia/Shanghai
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.version=${VERSION} \
      org.opencontainers.image.revision=${COMMIT} \
      org.opencontainers.image.created=${BUILD_TIME}
HEALTHCHECK --interval=15s --timeout=3s --start-period=60s --retries=3 CMD health_base=${OPSK_BASE_PATH:-/opsseek}; wget -q -O /dev/null "http://127.0.0.1:${OPSK_LISTEN_PORT:-8080}${health_base%/}/health/ready" || exit 1

FROM runtime-base AS app
EXPOSE 8080
COPY backend/bin/opsseek-app /app/opsseek-app
ENTRYPOINT ["/app/opsseek-app"]

FROM runtime-base AS server
EXPOSE 8080
COPY backend/bin/opsseek-server /app/opsseek-server
ENTRYPOINT ["/app/opsseek-server"]

FROM server AS worker
ENV OPSK_SERVICE_ROLES=worker

FROM server AS scheduler
ENV OPSK_SERVICE_ROLES=scheduler

FROM nginx:stable-alpine-slim AS frontend
COPY frontend/dist/ /usr/share/nginx/html/
COPY deploy/nginx/frontend.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]

FROM runtime-base AS docker-mcp
HEALTHCHECK NONE
EXPOSE 8811
COPY backend/bin/opsseek-docker-mcp /app/opsseek-docker-mcp
ENTRYPOINT ["/app/opsseek-docker-mcp"]

FROM runtime-base AS host-mcp
HEALTHCHECK NONE
EXPOSE 8813
COPY backend/bin/opsseek-host-mcp-agent /app/opsseek-host-mcp-agent
ENTRYPOINT ["/app/opsseek-host-mcp-agent"]

FROM runtime-base AS kubernetes-mcp
HEALTHCHECK NONE
EXPOSE 8812
COPY backend/bin/opsseek-kubernetes-mcp /app/opsseek-kubernetes-mcp
ENTRYPOINT ["/app/opsseek-kubernetes-mcp"]

FROM runtime-base AS nats-mcp
HEALTHCHECK NONE
EXPOSE 8819
COPY backend/bin/opsseek-nats-mcp /app/opsseek-nats-mcp
ENTRYPOINT ["/app/opsseek-nats-mcp"]
