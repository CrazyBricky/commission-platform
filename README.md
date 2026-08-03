# OpenBlog Backend

OpenBlog 的 Go API 服务，包含邮箱验证码认证、委托订单、交付物水印保护、聊天、通知、画师个人空间（SaaS 化）与管理接口。

## 仓库定位

OpenBlog 后端仓库，负责 API 服务、数据库管理、WebSocket 实时通信、认证授权和业务逻辑处理。

## 快速开始

本地运行只需要 Docker Desktop：

```bash
make dev
```

命令会启动 MySQL、Redis 和后端服务。健康检查地址为 `http://127.0.0.1:8080/healthz`，API 前缀为 `/api/v1`。

开发环境未配置 Resend 邮件服务时，发送验证码接口会在 `data.debug_code` 中返回验证码，同时写入后端日志；生产环境不会回显。全新开发数据库还会创建 UID 为 `2601010001` 的示范画师，方便完成委托提交流程。

### 手动运行（不使用 Docker）

确保已安装 Go 1.26+，然后：

```bash
cp .env.example .env   # 按需编辑配置
go mod download        # 下载依赖
go run main.go         # 启动开发服务器
```

主要配置项：
- `DB_PASSWORD`：MySQL 数据库密码（**必需**）
- `DB_HOST` / `DB_PORT`：数据库地址（默认：`127.0.0.1:3306`）
- `REDIS_HOST` / `REDIS_PORT`：Redis 地址（默认：`127.0.0.1:6379`）
- `JWT_ACCESS_SECRET` / `JWT_REFRESH_SECRET`：JWT 签名密钥
- `RESEND_API_KEY` / `RESEND_FROM_EMAIL`：Resend 邮件服务（可选，用于验证码发送；未配置时验证码输出到日志）
- `QQ_APP_ID` / `QQ_APP_KEY` / `QQ_REDIRECT_URI`：QQ 互联登录（可选）

启动成功后访问 http://127.0.0.1:8080/health 即可看到健康检查响应。

### 联调前端（可选）

如需与前端联调，请确保：
1. 前端服务已启动（默认地址：http://127.0.0.1:3000）
2. 后端 CORS 默认允许所有来源（AllowAllOrigins），开发环境无需额外配置

---

## 项目结构

```
├── main.go              # 应用入口
├── internal/
│   ├── config/          # 环境配置加载
│   ├── database/        # MySQL 连接与迁移
│   ├── handler/         # HTTP 处理器（Gin）
│   ├── middleware/      # JWT 认证、上传限制等中间件
│   ├── model/           # GORM 数据模型
│   ├── service/         # 业务逻辑
│   ├── testutil/        # 内存 SQLite 测试基建
│   ├── websocket/       # WebSocket Hub
│   └── admin/           # 后台管理
├── docs/                # API 文档
├── uploads/             # 用户上传文件
└── go.mod               # Go 模块定义
```

---

## 常用命令

```bash
make dev    # 构建并启动本地依赖和 API
make check  # 在干净的 Go 容器中运行全部测试
make logs   # 查看后端日志
make down   # 停止本项目容器
```

不使用 Make 时：

```bash
go mod download    # 下载依赖
go run main.go     # 启动开发服务器
go build -o main   # 编译为二进制
go test ./...      # 运行测试
```

环境变量样板见 `.env.example`。生产环境必须替换数据库密码和两组 JWT 密钥，并配置 Resend 邮件服务；两组 JWT 密钥均需至少 32 个字符且不能相同。

---

## 上传代码

```bash
git status
git add .
git commit -m "feat: <变更摘要>"
git push origin main
```

- 推荐使用 `feat:`、`fix:`、`docs:`、`chore:` 作为提交前缀。
- 不要使用 `git push --force` 覆盖 `main` 历史。

---

## 更新代码

```bash
git status
git stash push -u
git checkout main
git pull --ff-only
git stash pop
```

- 如果当前没有未提交改动，可以直接执行 `git checkout main` 和 `git pull --ff-only`。
- 如果 `git pull --ff-only` 失败，先检查是否有未推送的本地提交，不要用强推覆盖远端。

---

## OpenBlog 集成

此仓库作为 OpenBlog 主仓的 `apps/backend` 子模块。稳定改动通过 `make check` 后推送到子仓，再由主仓记录对应 commit 并执行集成检查。

- `openblog-backend` 不单独打版本 tag，也不单独创建 Release 页面。
- 后端可发布状态以稳定 commit 的形式推送到 `main`。
- 当该 commit 通过后端自身检查后，由主仓更新 `apps/backend` 子模块指针并发布 OpenBlog 集成快照。
- 正式版本发布说明统一参考 `https://github.com/Edmundzhang1/OpenBlog/blob/main/docs/deployment.md`。

---

## 本地服务约定

- 本地默认访问地址为 `http://127.0.0.1:8080`
- 主仓联调时，主仓会默认把后端流量转发到该地址
- 技术栈：Go + Gin + GORM + Gorilla WebSocket

---

## 相关文档

- OpenBlog 主仓架构说明：`https://github.com/Edmundzhang1/OpenBlog/blob/main/docs/architecture.md`
- OpenBlog 主仓协作流程：`https://github.com/Edmundzhang1/OpenBlog/blob/main/docs/workflow.md`
