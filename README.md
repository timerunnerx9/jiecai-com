# Jiecai 杰财

纪念梁杰财（Jacky Jie Cai Liang）。

中文协助报警平台：在美华人用中文描述情况，志愿者回电核实并协助正式报警。

## 结构

- `web/` — Next.js 前端
- `api/` — Go API（SQLite）

## 本地运行

### API

```bash
cd api
go run ./cmd/server
```

默认监听 `:8080`，数据库文件 `api/jiecai.db`。

### Web

```bash
cd web
npm install
npm run dev
```

打开 [http://localhost:3000](http://localhost:3000)。

可选环境变量：

```bash
# web/.env.local
NEXT_PUBLIC_API_BASE=http://localhost:8080/api
```

### 微信登录

默认**演示模式**：填写微信昵称即可登录，无需开放平台资质。

以后若有微信开放平台网站应用，设置以下变量后会自动切换为正式扫码 OAuth：

```bash
export WECHAT_APP_ID=你的AppID
export WECHAT_APP_SECRET=你的AppSecret
export WECHAT_REDIRECT_URI=https://你的API域名/api/auth/wechat/callback
export JIECAI_WEB_ORIGIN=https://你的前端域名
```

## 流程

1. 注册 / 登录（邮箱、电话或 Google 演示登录）
2. 选择 **我是志愿者** 或 **我需要帮助**
3. 求助者：打字或浏览器语音口述（普通话），电话必填
4. 志愿者：注册后进入仪表盘，查看请求、回电、更新状态
