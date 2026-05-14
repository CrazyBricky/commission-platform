# openblog-backend

## 仓库定位

OpenBlog 后端仓库，负责 API 服务、数据库管理、WebSocket 实时通信、认证授权和业务逻辑处理。

## 快速开始

### 1. 克隆仓库

```bash
git clone https://github.com/CrazyBricky/openblog-backend.git
cd openblog-backend
```

### 2. 检查环境

确保已安装 Go 1.26+：

```bash
go version
```

如果未安装，请前往 https://go.dev/dl/ 下载并安装。

### 3. 配置环境变量

```bash
cp .env.example .env
```

根据需要编辑 `.env` 文件，主要配置项：
- `DB_PASSWORD`：MySQL 数据库密码（**必需**）
- `DB_HOST` / `DB_PORT`：数据库地址（默认：`127.0.0.1:3306`）
- `REDIS_HOST` / `REDIS_PORT`：Redis 地址（默认：`127.0.0.1:6379`）
- `JWT_ACCESS_SECRET` / `JWT_REFRESH_SECRET`：JWT 签名密钥
- `SMTP_USER` / `SMTP_PASSWORD`：邮件服务（可选，用于验证码发送）

### 4. 安装依赖

```bash
go mod download
```

### 5. 启动开发服务器

```bash
go run main.go
```

启动成功后，会显示如下信息：

```
✅ MySQL 数据库连接成功！
✅ Redis 连接成功！
✅ WebSocket Hub 已启动
📁 静态文件服务已配置: /uploads -> ./uploads
[GIN-debug] Listening and serving HTTP on :8080
```

打开浏览器访问 http://127.0.0.1:8080/health 即可看到健康检查响应。

### 6. 联调前端（可选）

如需与前端联调，请确保：
1. 前端服务已启动（默认地址：http://127.0.0.1:3000）
2. `.env` 文件中的 `AllowOrigins` 包含前端地址
3. 后端 CORS 默认允许 `http://localhost:3000`

---

## 项目结构

```
├── main.go              # 应用入口
├── internal/
│   ├── config/          # 环境配置加载
│   ├── database/        # MySQL 连接与迁移
│   ├── handler/         # HTTP 处理器（Gin）
│   ├── middleware/      # JWT 认证、CORS 中间件
│   ├── model/           # GORM 数据模型
│   ├── service/         # 业务逻辑
│   ├── websocket/       # WebSocket Hub
│   └── admin/           # 后台管理
├── docs/                # API 文档
├── uploads/             # 用户上传文件
└── go.mod               # Go 模块定义
```

---

## 环境文件

- 使用 `.env.example` 作为本地环境变量样板。
- 首次开发前复制为 `.env`，再按本地需要调整。
- 主要配置项：
  - `DB_PASSWORD`：数据库密码（**必需**）
  - `JWT_ACCESS_SECRET` / `JWT_REFRESH_SECRET`：Token 签名密钥
  - `SMTP_USER` / `SMTP_PASSWORD`：邮件服务（可选）

---

## 常用命令

```bash
go mod download    # 下载依赖
go run main.go     # 启动开发服务器
go build -o main   # 编译为二进制
go test ./...      # 运行测试
```

- `go run main.go`：启动后端本地开发服务，默认监听 `http://127.0.0.1:8080`
- `go build -o main`：编译为可执行文件，适合部署到服务器

---

## 上传代码

```bash
git status
git add .
git commit -m "feat: <变更摘要>"
git push origin main
```

- 推荐使用 `feat:`、`fix:`、`docs:`、`chore:` 作为提交前缀。
- 默认直接推送到 `main`：`git push origin main`。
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

## 版本发布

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
