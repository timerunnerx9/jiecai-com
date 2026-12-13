# Jiecai 杰财

纪念梁杰财（Jacky Jie Cai Liang）。

中文协助报警平台：在美华人用中文描述情况，志愿者回电核实并协助正式报警。

**开源仓库：** https://github.com/timerunnerx9/jiecai-com  

欢迎提交 Issue / Pull Request。合并前需经维护者审核，详见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 结构

- `web/` — Next.js 前端
- `api/` — Go API（PostgreSQL 优先，未设 `DATABASE_URL` 时回退 SQLite）
- `api/migrations/` — PostgreSQL schema（与 `api/internal/store/migrations/` 同步）

## 本地运行

### API

```bash
cd api

# 推荐：PostgreSQL
export DATABASE_URL='postgres://USER:PASS@localhost:5432/jiecai?sslmode=disable'
go run ./cmd/server

# 或本地 SQLite 回退（无 DATABASE_URL）
go run ./cmd/server
```

默认监听 `:8080`。有 `DATABASE_URL` 时自动跑 migration；否则用 `api/jiecai.db`。

### Web

```bash
cd web
npm install
npm run dev
```

打开 [http://localhost:3000](http://localhost:3000)。

前端默认通过 Next 同源代理访问 API（`/api` → `http://localhost:8080/api`）。可选：

```bash
# web/.env.local
# NEXT_PUBLIC_API_BASE=/api          # 默认
# JIECAI_API_ORIGIN=http://localhost:8080
```

## Mock 账号

见 [MOCK_ACCOUNTS.md](MOCK_ACCOUNTS.md)。

```bash
cd api && go run ./cmd/seed
# volunteer@jiecai.test / password123
# user@jiecai.test / password123
```

## 流程

1. 注册 / 登录（邮箱、电话或 Google 演示登录；微信登录暂未开放）
2. 选择 **我是志愿者** 或 **我需要帮助**
3. 求助者：打字或浏览器语音口述（普通话），电话必填
4. 志愿者：注册后进入仪表盘，查看请求、回电、更新状态
