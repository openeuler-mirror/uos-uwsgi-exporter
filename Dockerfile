# 构建阶段
FROM docker.1ms.run/library/golang:1.22-alpine AS builder

# 设置工作目录
WORKDIR /app

# 安装必要的包
RUN apk add --no-cache git make

# 设置Go代理
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn

# 复制 go mod 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN make build

# 运行阶段
FROM docker.1ms.run/library/alpine:latest

# 安装 ca-certificates 用于 HTTPS 请求
RUN apk --no-cache add ca-certificates

# 创建非 root 用户
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/build/bin/uos_uwsgi_exporter .

# 创建配置目录
RUN mkdir -p /etc/uwsgi_exporter && \
    chown -R appuser:appgroup /app /etc/uwsgi_exporter

# 切换到非 root 用户
USER appuser

# 暴露端口
EXPOSE 9070

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:9070/healthz || exit 1

# 设置入口点
ENTRYPOINT ["./uos_uwsgi_exporter"]

# 默认参数
CMD ["--address", "0.0.0.0", "--port", "9070"] 