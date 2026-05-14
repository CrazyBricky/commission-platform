# ========================================
# OpenBlog 后端 Dockerfile
# 多阶段构建：先编译 Go 二进制，再用最小化 Alpine 镜像运行
# ========================================

# -------- 阶段 1：构建 --------
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 安装 git（部分 Go 模块依赖需要）
RUN apk add --no-cache git

# 先复制依赖清单，利用 Docker 缓存层
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# -------- 阶段 2：运行 --------
FROM alpine:latest

WORKDIR /app

# 安装 CA 证书（支持 HTTPS，邮件服务等可能需要）
RUN apk --no-cache add ca-certificates

# 复制编译好的二进制文件
COPY --from=builder /app/main .

# 创建上传文件目录（与代码中的 UploadDir = "./uploads" 对应）
RUN mkdir -p /app/uploads

EXPOSE 8080

CMD ["./main"]
