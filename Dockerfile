FROM golang:1.26.1-alpine AS dependencies

# 可通过 --build-arg GOPROXY=https://proxy.golang.org,direct 覆盖回官方源
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=$GOPROXY

# [镜像加速] 将 Alpine 软件源切换为阿里云镜像，提升 apk 安装速度
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

FROM dependencies AS test
RUN apk add --no-cache build-base
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go test ./...

FROM dependencies AS build
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/openblog-backend .

FROM alpine:3.23
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/openblog-backend /usr/local/bin/openblog-backend
# 创建上传文件目录（对应代码中的 ./uploads）
RUN mkdir -p /app/uploads && chmod 777 /app/uploads
EXPOSE 8080
CMD ["openblog-backend"]
