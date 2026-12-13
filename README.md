# Jiecai 杰财

纪念梁杰财（Jacky Jie Cai Liang）。中文协助报警平台：在美华人用中文描述情况，志愿者回电核实并协助正式报警。本站不代替 911，也不保证一定立案。

**Repository:** https://github.com/timerunnerx9/jiecai-com

Issues and pull requests are welcome. A maintainer reviews them before they reach `main`. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Architecture

Three pieces, one repository. The frontend stays on Vercel. This change does not redeploy it.

| Piece | Where it runs | What it is |
| --- | --- | --- |
| `web/` | Vercel (already live at https://jiecai-com.vercel.app). Root directory is `web/`. | Next.js UI |
| `api/` | Render free web service (`render.yaml`, region Ohio) | Existing Go chi API |
| Postgres | Neon project **`jiecai-com`** (already created) | Database **`jiecai`**, Postgres 18, Free plan, region `aws-us-east-2` (US East, Ohio) |

The API is already Go. Render runs that process. There is no second backend and there are no Next.js API routes. The browser keeps calling same-origin `/api/*`. Next proxies those paths to `JIECAI_API_ORIGIN`.

`web/next.config.ts` reads `JIECAI_API_ORIGIN` at **build** time (default `http://localhost:8080`) and strips a trailing slash. Until the Vercel project is rebuilt with the Render URL, the live site still proxies to localhost.

## Local development

### API

```bash
cd api

# Postgres, database name jiecai. Local TLS is optional.
export DATABASE_URL='postgres://USER:PASSWORD@localhost:5432/jiecai?sslmode=disable'
go run ./cmd/server

# SQLite fallback when DATABASE_URL is unset (api/jiecai.db or JIECAI_DB)
go run ./cmd/server
```

Listen address: `JIECAI_ADDR` if set, otherwise `:$PORT`, otherwise `:8080`.

With `DATABASE_URL` set, startup applies the SQL embedded in `api/internal/store/migrations/` (`001_init.sql`, then `002_feature_requests.sql`) and records each filename in `schema_migrations`. An empty database needs no manual SQL. The copy in `api/migrations/` is not what the server reads. Details: [api/README.md](api/README.md).

### Web

```bash
cd web
npm install
npm run dev
```

Open http://localhost:3000. The dev server proxies `/api` to `http://localhost:8080` unless `web/.env.local` sets `JIECAI_API_ORIGIN` (no trailing slash). See [web/.env.example](web/.env.example).

### Mock accounts

See [MOCK_ACCOUNTS.md](MOCK_ACCOUNTS.md).

```bash
cd api && go run ./cmd/seed
# volunteer@jiecai.test / password123
# user@jiecai.test / password123
# test@jiecai.com / password123
```

### Product flow

1. Register or sign in (email, phone, or the Google demo form; WeChat is not open).
2. Choose **我是志愿者** or **我需要帮助**.
3. Someone who needs help types or dictates a story (Mandarin, browser speech). Phone is required.
4. A volunteer completes a profile, then uses the dashboard to read requests, call back, and update status.

## Database migrations

One path. When `DATABASE_URL` is set, `api/cmd/server` embeds and runs `api/internal/store/migrations/*.sql` in filename order, one transaction per file. Applied names are stored in `schema_migrations`, so a restart does not re-run them.

`api/migrations/` is a duplicate for reading. The process ignores it. If the two copies drift, the embedded files are the ones that run.

Do not point Render at SQLite. Its disk is wiped when the free service restarts or sleeps. If `RENDER=true` and `DATABASE_URL` is empty, the process exits.

## Neon (already created)

Do not create another Neon project.

The project is already there:

- Name: `jiecai-com`
- Region: `aws-us-east-2` (US East, Ohio)
- Postgres 18
- Database: `jiecai`
- Plan: Free

Copy the connection string from the Neon Console:

1. Sign in at https://console.neon.tech and open project **`jiecai-com`**.
2. Click **Connect**.
3. In the dialog, choose the default branch, database **`jiecai`**, and the owner role for that database.
4. Turn **Connection pooling** off. The hostname must not contain `-pooler`. This API keeps its own pool and applies migrations when it starts, so it needs the direct string.
5. Copy the connection string. It must include `sslmode=require` and the path `/jiecai`. Neon often also adds `channel_binding=require`; leave that in. pgx accepts it.

Shape only (not a real password):

```text
postgresql://USER:PASSWORD@ep-example.us-east-2.aws.neon.tech/jiecai?sslmode=require
```

Paste that string into Render as `DATABASE_URL` (the next section). Do not commit it, do not put it in `.env` in git, and do not add it to `render.yaml`.

## Render

`render.yaml` defines one free web service, `jiecai-api`, in region **Ohio** (next to the Neon region). Runtime is native Go. Render's Go environment tracks the latest stable Go 1.x (1.27.5 as of December 2026), which is newer than `go 1.27.4` in `api/go.mod`, so a Dockerfile is not required. Native Go cannot pin the patch release.

Creating the account and the service is manual. This repository does not contain Render credentials.

1. Sign in at https://dashboard.render.com with GitHub. The free web service does not need a credit card.
2. Click **New → Blueprint**.
3. Connect `timerunnerx9/jiecai-com`. After this pull request is on `main`, choose branch **`main`**. Leave the Blueprint path as `render.yaml`.
4. Name the Blueprint (for example `jiecai`). The plan should show one web service: name `jiecai-api`, runtime Go, plan **Free**, region **Ohio**, root directory `api`, health check path `/health`.
5. When Render asks for `DATABASE_URL`, paste the Neon string from above. `sync: false` in `render.yaml` means Render stores it as a secret and the file does not contain it. Render asks only the first time the service is created.
6. Leave `JIECAI_JWT_SECRET` alone. The Blueprint generates it (`generateValue: true`). Do not copy that value into git.
7. Click **Deploy Blueprint**.
8. When the deploy is live, copy the service URL from the Render dashboard. Shape: `https://<name>.onrender.com` (often `https://jiecai-api.onrender.com`). No path, no trailing slash.
9. Open `https://<host>/health` and expect `{"status":"ok"}`. Open `https://<host>/health/ready` and expect `{"status":"ok","db":"postgres"}`. `GET /api/feature-requests` is the existing public read of the same table; an empty database returns `{"items":[]}`.

The service listens on `$PORT` because `JIECAI_ADDR` is not set. Do not set `PORT` yourself.

To create the web service by hand instead of a Blueprint, use the same settings: runtime Go, region Ohio, plan Free, root directory `api`, build command `CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/server ./cmd/server`, start command `./bin/server`, health check path `/health`. Set `DATABASE_URL` (secret) and a long random `JIECAI_JWT_SECRET` only in the dashboard. Set `JIECAI_CORS_ORIGINS` to `https://jiecai-com.vercel.app,http://localhost:3000,http://127.0.0.1:3000`.

## Vercel

The frontend project already exists. Do not create a new one, and do not change its root directory (`web/`).

The live site still rewrites `/api` to `http://localhost:8080` until this variable is present **at build time**.

1. Open the Vercel project that serves https://jiecai-com.vercel.app.
2. Go to **Settings → Environment Variables**.
3. Add `JIECAI_API_ORIGIN`.
4. Value shape: `https://<render-host>.onrender.com` — `https://`, no path, no trailing slash. Example: `https://jiecai-api.onrender.com`.
5. Apply it to **Production**.
6. Redeploy that Vercel project so Next.js rebuilds the rewrite. A trailing slash is stripped in `next.config.ts`, but the value should still omit it.

Same-origin `/api` calls from the site do not need CORS. Direct browser calls to the Render host are allowed from `https://jiecai-com.vercel.app` and from localhost (`JIECAI_CORS_ORIGINS`).

## Environment variables

| Variable | Where | Value |
| --- | --- | --- |
| `DATABASE_URL` | Render only, secret | Neon direct string, database `jiecai`, `sslmode=require`. Never commit it. |
| `JIECAI_JWT_SECRET` | Render (generated) | Signing secret. The code reads this name, not `JWT_SECRET`. Placeholder in `api/.env.example` only. |
| `JIECAI_CORS_ORIGINS` | Render, set by `render.yaml` | `https://jiecai-com.vercel.app,http://localhost:3000,http://127.0.0.1:3000` |
| `JIECAI_WEB_ORIGIN` | Render, set by `render.yaml` | `https://jiecai-com.vercel.app` (WeChat return URL, if WeChat is turned on later) |
| `JIECAI_API_ORIGIN` | Vercel project | `https://<render-host>.onrender.com`, no trailing slash |
| `JIECAI_ADDR` | Local only | Default listen is `:8080`. Leave unset on Render so `$PORT` is used. |
| `PORT` | Render injects this | Do not set it in the Blueprint. |

Placeholders: [api/.env.example](api/.env.example), [web/.env.example](web/.env.example). No `.env` files belong in git.

## Free-tier limits

**Render**

- A free web service sleeps after 15 minutes without inbound traffic. The next request takes about a minute while it starts. Render may show a loading page during that minute. The first call through the Vercel proxy after a sleep can fail if it gives up before the process is listening; try again once `/health` answers.
- The disk is ephemeral. Files written on the instance, including a SQLite database, disappear on restart or spin-down. Use Neon.
- Each workspace gets 750 free instance hours per calendar month. One service fits in that budget. Hours do not roll over. A sleeping service does not consume hours. Outbound bandwidth and build minutes are also capped. Without a payment method, going over them suspends free services or blocks new builds until the next month.
- This repository cannot prove the free service from CI. No Render account is created here.

**Neon** (this project is already on the Free plan)

- 100 CU-hours of compute per project per month. Compute scales to zero after 5 minutes idle (that cannot be turned off on Free) and wakes on the next connection, usually within a few seconds.
- 1 GB of Postgres storage for the project. 5 GB of public network transfer per project per month.
- Using up CU-hours or transfer suspends compute until the next month. Data is kept. Storage above 1 GB rejects writes that would grow the database.
- No credit card is required for this Free plan.
- A cold Render instance plus a sleeping Neon compute stack: about a minute for Render, then a short database wake.

## Checks

| Request | Meaning |
| --- | --- |
| `GET /health` | Go process is up. Render uses this path. It does not query Postgres. |
| `GET /health/ready` | Reads `feature_requests`. `{"status":"ok","db":"postgres"}` means Neon and the embedded migrations are in place. |
| `GET /api/feature-requests` | Existing public list. Same table, no extra product API. |
