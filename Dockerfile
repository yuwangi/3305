# 使用国内镜像加速构建
# 构建阶段 - 使用 Debian 基础镜像避免 Alpine musl 兼容性问题
FROM golang:1.23-bookworm AS builder

# 设置 Go 国内代理加速依赖下载
RUN go env -w GOPROXY=https://goproxy.cn,direct && \
    go env -w GOSUMDB=sum.golang.google.cn

WORKDIR /app

# 安装构建依赖（sqlite3 需要 CGO）
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    libc6-dev \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

# 复制整个仓库内容
COPY repo/ .

# 进入后端目录进行构建
WORKDIR /app/backend
RUN go mod download

# 启用 CGO 构建（sqlite3 需要）
ENV CGO_ENABLED=1
RUN go build -o /daemon-manager main.go

# 运行阶段 - 使用更小的 Debian slim 镜像
FROM debian:bookworm-slim

WORKDIR /app

# 安装运行时依赖
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    tzdata \
    libsqlite3-0 \
    && rm -rf /var/lib/apt/lists/*

# 设置时区
ENV TZ=Asia/Shanghai

# 从构建阶段复制二进制文件
COPY --from=builder /daemon-manager /usr/local/bin/daemon-manager
# 复制项目代码
COPY --from=builder /app /app

# 创建非 root 用户运行服务
RUN useradd -m -s /bin/sh appuser && \
    mkdir -p /app/data && \
    chown -R appuser:appuser /app

# 切换到非 root 用户
USER appuser

# 暴露非标准端口 8207
EXPOSE 8207

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8207/api/processes || exit 1

# 启动命令
CMD ["daemon-manager"]
