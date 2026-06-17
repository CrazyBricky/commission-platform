# ========================================
# OpenBlog 后端 Dockerfile (优化版)
# ========================================

# -------- 阶段 1：构建 (Builder) --------
# 解决之前报错：将版本提升至 1.26 以匹配 go.mod 要求
FROM golang:1.26-alpine AS builder

WORKDIR /app

# [镜像加速] 修改 Alpine 软件源为阿里云，提升 apk 安装速度
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 安装 git（部分 Go 模块依赖需要）
RUN apk add --no-cache git

# [镜像加速] 设置 Go 代理，解决国内服务器拉取依赖失败的问题
ENV GOPROXY=https://goproxy.cn,direct

# 先复制依赖清单，利用 Docker 缓存层
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# -------- 阶段 2：运行 (Runner) --------
FROM alpine:latest

WORKDIR /app

# [镜像加速] 运行环境同样切换为阿里云源
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 安装 CA 证书（支持 HTTPS，邮件服务等需要）
RUN apk --no-cache add ca-certificates

# 从构建阶段复制编译好的二进制文件
COPY --from=builder /app/main .

# 创建上传文件目录并确保权限（对应代码中的 ./uploads）
RUN mkdir -p /app/uploads && chmod 777 /app/uploads

EXPOSE 8080

CMD ["./main"]