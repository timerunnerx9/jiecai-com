# Jiecai 杰财

纪念梁杰财（Jacky Jie Cai Liang）。中文协助报警平台：在美华人用中文描述情况，志愿者回电核实并协助正式报警。本站不代替 911，也不保证一定立案。

**Repository:** https://github.com/timerunnerx9/jiecai-com

Issues and pull requests are welcome. A maintainer reviews them before they reach `main`. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Tech stack

| Layer | Stack (versions from the repo) |
| --- | --- |
| **Frontend** (`web/`) | [Next.js](https://nextjs.org/) **16.5.1**, React **19.3.1**, React DOM **19.3.1**, TypeScript (`^5`; lockfile **5.9.3**), Tailwind CSS **4.3.3** with `@tailwindcss/turbopack` **4.3.3**, ESLint **^10** / `eslint-config-next` **16.5.1**. Config: `web/next.config.ts` (rewrites `/api/*`, Turbopack CSS). |
| **Backend** (`api/`) | Go **1.27.4** (`api/go.mod`), [chi](https://github.com/go-chi/chi) **v5.5.0**, [chi/cors](https://github.com/go-chi/cors) **v1.2.2**, [pgx](https://github.com/jackc/pgx) **v5.13.0** (`database/sql` driver), [golang-jwt](https://github.com/golang-jwt/jwt) **v5.4.0**, embedded SQL migrations via `embed.FS` (`api/internal/store/migrations/`), SQLite fallback via `modernc.org/sqlite` **v1.64.0** (local only). |
| **Database** | Neon serverless Postgres **18**, project **`jiecai-com`**, region **`aws-us-east-2`** (US East, Ohio), database **`jiecai`**, Free plan. |
| **Hosting / deploy** | **Web:** Vercel project, root directory `web/`, live at https://jiecai-com.vercel.app. Build-time env `JIECAI_API_ORIGIN=https://jiecai-api.onrender.com`. **API:** Render free web service **`jiecai-api`** (region Ohio) from root `render.yaml`, root directory `api`, auto-deploys from **`main`**, live at https://jiecai-api.onrender.com. Health: `GET /health`, ready: `GET /health/ready`. |

### Request flow

```text
Browser → Vercel (Next.js) → /api rewrite → Render (Go API) → Neon (Postgres)
```

The browser calls same-origin `/api/*`. Next.js rewrites those paths to `JIECAI_API_ORIGIN` (see `web/next.config.ts`). There are no Next.js API route handlers and no second backend — Render runs the existing Go process in `api/`.

## Live URLs

| What | URL |
| --- | --- |
| Web (Vercel) | https://jiecai-com.vercel.app |
| API (Render) | https://jiecai-api.onrender.com |
| API health | https://jiecai-api.onrender.com/health |
| API ready (DB) | https://jiecai-api.onrender.com/health/ready |

## Architecture

Three pieces, one repository.

| Piece | Where it runs | What it is |
| --- | --- | --- |
| `web/` | Vercel — https://jiecai-com.vercel.app (root directory `web/`) | Next.js UI |
| `api/` | Render free web service `jiecai-api` (`render.yaml`, region Ohio) — https://jiecai-api.onrender.com | Go chi API |
| Postgres | Neon project **`jiecai-com`** | Database **`jiecai`**, Postgres 18, Free plan, region `aws-us-east-2` |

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

For the full sandbox Neon dataset (fixed UUIDs, all statuses), see [Seeding sandbox data](#seeding-sandbox-data).

### Product flow

1. Register or sign in (email or phone). The Google/WeChat demo forms stay off unless `JIECAI_ENABLE_DEMO_AUTH` is set locally.
2. Choose **我是志愿者** or **我需要帮助**.
3. Someone who needs help types or dictates a story (Mandarin, browser speech). Phone is required.
4. A volunteer completes a profile (status starts as pending). An admin listed in `JIECAI_ADMIN_EMAILS` approves them at `/admin/volunteers`, then they can use the dashboard to read requests, call back, and update status.

## Database migrations

One path. When `DATABASE_URL` is set, `api/cmd/server` embeds and runs `api/internal/store/migrations/*.sql` in filename order, one transaction per file. Applied names are stored in `schema_migrations`, so a restart does not re-run them.

`api/migrations/` is a duplicate for reading. The process ignores it. If the two copies drift, the embedded files are the ones that run.

Do not point Render at SQLite. Its disk is wiped when the free service restarts or sleeps. If `RENDER=true` and `DATABASE_URL` is empty, the process exits.

## Neon

Do not create another Neon project. Production already uses:

- Name: `jiecai-com`
- Region: `aws-us-east-2` (US East, Ohio)
- Postgres 18
- Database: `jiecai`
- Plan: Free

To rotate or re-copy the connection string for Render:

1. Sign in at https://console.neon.tech and open project **`jiecai-com`**.
2. Click **Connect**.
3. Choose the default branch, database **`jiecai`**, and the owner role for that database.
4. Turn **Connection pooling** off. The hostname must not contain `-pooler`. This API keeps its own pool and applies migrations when it starts, so it needs the direct string.
5. Copy the connection string. It must include `sslmode=require` and the path `/jiecai`. Neon often also adds `channel_binding=require`; leave that in. pgx accepts it.

Shape only (not a real password):

```text
postgresql://USER:PASSWORD@ep-example.us-east-2.aws.neon.tech/jiecai?sslmode=require
```

Paste that string into Render as `DATABASE_URL` if you need to update the secret. Do not commit it, do not put it in `.env` in git, and do not add it to `render.yaml`.

## Render

Production API is the free web service **`jiecai-api`** in region **Ohio**, defined by `render.yaml`. It auto-deploys from **`main`**, listens on `$PORT`, and is live at https://jiecai-api.onrender.com.

- Runtime: native Go (Render’s latest stable Go 1.x; as of December 2026 that is 1.27.5, newer than `go 1.27.4` in `api/go.mod`). A Dockerfile is not required; native Go cannot pin the patch release.
- Root directory: `api`
- Build: `CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/server ./cmd/server`
- Start: `./bin/server`
- Health check path: `/health`
- Secrets / env (dashboard + Blueprint): `DATABASE_URL` (`sync: false`), `JIECAI_JWT_SECRET` (`generateValue: true`), `JIECAI_CORS_ORIGINS`, `JIECAI_WEB_ORIGIN`

Smoke checks after a deploy:

- `GET https://jiecai-api.onrender.com/health` → `{"status":"ok"}`
- `GET https://jiecai-api.onrender.com/health/ready` → `{"status":"ok","db":"postgres"}`
- `GET https://jiecai-api.onrender.com/api/feature-requests` → public list (`{"items":[]}` when empty)

Leave `JIECAI_ADDR` and `PORT` unset in the Blueprint so Render injects `$PORT`. Do not put secrets in git or in `render.yaml`.

If you ever recreate the service from the Blueprint: **New → Blueprint** → connect `timerunnerx9/jiecai-com` → branch **`main`** → path `render.yaml` → paste Neon `DATABASE_URL` when asked → deploy. Or create the service by hand with the same settings as above and set `JIECAI_CORS_ORIGINS` to `https://jiecai-com.vercel.app,http://localhost:3000,http://127.0.0.1:3000`.

## Vercel

The frontend project already exists at https://jiecai-com.vercel.app. Do not create a new one, and do not change its root directory (`web/`).

Production build-time env (already set):

- `JIECAI_API_ORIGIN=https://jiecai-api.onrender.com` — `https://`, no path, no trailing slash. `web/next.config.ts` strips a trailing slash if one is present, then rewrites `/api/:path*` to that origin.

If you change the Render host, update `JIECAI_API_ORIGIN` under **Settings → Environment Variables** (Production) and **redeploy** so Next.js rebuilds the rewrite.

Same-origin `/api` calls from the site do not need CORS. Direct browser calls to the Render host are allowed from `https://jiecai-com.vercel.app` and from localhost (`JIECAI_CORS_ORIGINS`).

## Environment variables

| Variable | Where | Value |
| --- | --- | --- |
| `DATABASE_URL` | Render only, secret | Neon direct string, database `jiecai`, `sslmode=require`. Never commit it. |
| `JIECAI_JWT_SECRET` | Render (generated) | Signing secret. The code reads this name, not `JWT_SECRET`. Placeholder in `api/.env.example` only. |
| `JIECAI_ADMIN_EMAILS` | Render / local | Comma-separated admin emails (case-insensitive). Can approve/reject volunteers at `/admin/volunteers`. |
| `JIECAI_CORS_ORIGINS` | Render, set by `render.yaml` | `https://jiecai-com.vercel.app,http://localhost:3000,http://127.0.0.1:3000` |
| `JIECAI_WEB_ORIGIN` | Render, set by `render.yaml` | `https://jiecai-com.vercel.app` (WeChat return URL, if WeChat is turned on later) |
| `JIECAI_API_ORIGIN` | Vercel project (build time) | `https://jiecai-api.onrender.com`, no trailing slash |
| `JIECAI_ADDR` | Local only | Default listen is `:8080`. Leave unset on Render so `$PORT` is used. |
| `PORT` | Render injects this | Do not set it in the Blueprint. |

Placeholders: [api/.env.example](api/.env.example), [web/.env.example](web/.env.example). No `.env` files belong in git.

## Free-tier limits

**Render**

- A free web service sleeps after 15 minutes without inbound traffic. The next request takes about a minute while it starts. Render may show a loading page during that minute. The first call through the Vercel proxy after a sleep can fail if it gives up before the process is listening; try again once `/health` answers.
- The disk is ephemeral. Files written on the instance, including a SQLite database, disappear on restart or spin-down. Use Neon.
- Each workspace gets 750 free instance hours per calendar month. One service fits in that budget. Hours do not roll over. A sleeping service does not consume hours. Outbound bandwidth and build minutes are also capped. Without a payment method, going over them suspends free services or blocks new builds until the next month.

**Neon** (this project is on the Free plan)

- 100 CU-hours of compute per project per month. Compute scales to zero after 5 minutes idle (that cannot be turned off on Free) and wakes on the next connection, usually within a few seconds.
- 1 GB of Postgres storage for the project. 5 GB of public network transfer per project per month.
- Using up CU-hours or transfer suspends compute until the next month. Data is kept. Storage above 1 GB rejects writes that would grow the database.
- No credit card is required for this Free plan.
- A cold Render instance plus a sleeping Neon compute stack: about a minute for Render, then a short database wake.

## Seeding sandbox data

Idempotent mock data for the **sandbox** Neon project only. Do **not** run this against production.

| Neon project | Role | Seed allowed? |
| --- | --- | --- |
| **`jiecai-com`** (`floral-block-39483452`) | Sandbox DB used by the live Render API | Yes |
| **`jiecai-com-prod`** (`gentle-violet-17805467`) | Production | **Never** |

The seed inserts fixed UUIDs with `ON CONFLICT DO NOTHING` (safe to re-run): **7** users (including `volunteer@jiecai.test` / `user@jiecai.test` with the public demo password from [MOCK_ACCOUNTS.md](MOCK_ACCOUNTS.md); other users get unusable random bcrypt hashes generated the same way as `api/internal/auth`), **4** volunteers, **8** help requests across `new` / `contacted` / `in_progress` / `resolved`, **6** request notes, **6** request participants, **5** feature requests. Sample content is Chinese/English.

```bash
cd api
# Paste the sandbox Neon direct connection string for project jiecai-com only.
# Never commit it. Never use the jiecai-com-prod connection string.
export DATABASE_URL='postgresql://USER:PASSWORD@ep-….us-east-2.aws.neon.tech/jiecai?sslmode=require'
go run ./cmd/seed -mock
```

`-mock` requires `DATABASE_URL` (Postgres). It checks `SHOW neon.project_id` and **refuses** `jiecai-com-prod`. For local non-Neon Postgres only, add `-allow-local` (still never point at prod).

Default `go run ./cmd/seed` (without `-mock`) remains the smaller local-dev seed.

## Checks

| Request | Meaning |
| --- | --- |
| `GET /health` | Go process is up. Render uses this path. It does not query Postgres. |
| `GET /health/ready` | Reads `feature_requests`. `{"status":"ok","db":"postgres"}` means Neon and the embedded migrations are in place. |
| `GET /api/feature-requests` | Existing public list. Same table, no extra product API. |
