# 多阶段构建
FROM docker.io/golang:1.23-alpine AS builder

WORKDIR /build

# 安装依赖
RUN apk add --no-cache git

# 复制 go mod 文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建
RUN CGO_ENABLED=0 GOOS=linux go build -o ovpn-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o init-admin ./cmd/init-admin

# 运行阶段
FROM docker.io/alpine:latest

WORKDIR /app

# 安装运行时依赖
RUN apk add --no-cache \
    ca-certificates \
    easy-rsa \
    openvpn \
    iptables

# 复制编译好的二进制
COPY --from=builder /build/ovpn-server /app/
COPY --from=builder /build/init-admin /app/

# 创建必要的目录
RUN mkdir -p /data /etc/openvpn /var/log

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["/app/ovpn-server"]
