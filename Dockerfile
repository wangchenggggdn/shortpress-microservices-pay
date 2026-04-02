# 构建阶段
FROM golang:1.24-alpine AS builder

ARG BUILD_TIMESTAMP=default

WORKDIR /app

# 安装系统证书供后续 HTTPS 使用
RUN apk add --no-cache ca-certificates tzdata

# 复制依赖文件并下载
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o pay-server .

# 最终阶段 - 使用空镜像
FROM scratch

WORKDIR /app

# 复制 HTTPS 证书和时区数据进入纯净容器
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# 从构建阶段复制编译好的二进制文件
COPY --from=builder /app/pay-server .

EXPOSE 8081

CMD ["./pay-server"]