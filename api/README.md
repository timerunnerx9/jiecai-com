# Jiecai API

Go + chi. Data store: **PostgreSQL** (preferred) or SQLite fallback.

The process that runs in production is this server. It is not a second backend
and it is not Next.js route handlers. Deploy notes for Render and Neon are in
the [repository README](../README.md).

## Database

### PostgreSQL

```bash
export DATABASE_URL='postgres://USER:PASSWORD@localhost:5432/jiecai?sslmode=disable'
go run ./cmd/server
go run ./cmd/seed
```

Sandbox Neon mock dataset (idempotent fixed UUIDs; bcrypt via Go `bcrypt.DefaultCost`):

```bash
# Sandbox Neon project jiecai-com only — never jiecai-com-prod. Do not commit the URL.
export DATABASE_URL='postgresql://USER:PASSWORD@ep-….us-east-2.aws.neon.tech/jiecai?sslmode=require'
go run ./cmd/seed -mock
```

`-mock` refuses Neon project `jiecai-com-prod` via `SHOW neon.project_id`. Details: root README **Seeding sandbox data**.

Neon (project `jiecai-com`, database `jiecai`) uses the same variable with
`sslmode=require`. Set that value only in the Render dashboard. Do not commit it.

**What runs on startup:** SQL embedded from [`internal/store/migrations/`](internal/store/migrations/),
in filename order, when `DATABASE_URL` is set. Each file is recorded in
`schema_migrations`. An empty database comes up with no manual SQL.

[`migrations/`](migrations/) is a duplicate and is **not** read by the server.
If the copies differ, the embedded files win.

Tables: `users`, `volunteers`, `help_requests`, `request_notes`, `request_participants`, `feature_requests`.

### SQLite fallback

If `DATABASE_URL` is unset and the process is not on Render:

```bash
go run ./cmd/server   # uses ./jiecai.db or JIECAI_DB
```

Do not use SQLite on Render. That disk is ephemeral. On Render the process
exits unless `DATABASE_URL` is set.

## Listen address

`JIECAI_ADDR` if set, otherwise `:$PORT` (Render injects `PORT`), otherwise `:8080`.

## HTTP checks

| Path | Role |
|------|------|
| `GET /health` | Process is up. Does not touch the database. Render `healthCheckPath`. |
| `GET /health/ready` | `SELECT COUNT(*) FROM feature_requests`. Proves Postgres and the migrated schema. |
| `GET /api/feature-requests` | Existing public list of the same table. |

## Rate limits

Per-client-IP limits via [`httprate`](https://github.com/go-chi/httprate) (separate counters per route). Over limit returns `429` with `{"error":"..."}`.

| Path | Limit |
|------|-------|
| `POST /api/auth/login` | 10 / minute |
| `POST /api/auth/register` | 10 / minute |
| `POST /api/help-requests` | 10 / minute |
| `POST /api/feature-requests` | 20 / minute |

## Env

| Variable | Purpose |
|----------|---------|
| `DATABASE_URL` | Postgres connection string. Neon: database `jiecai`, `sslmode=require`, direct host (no `-pooler`). Secret. |
| `JIECAI_DB` | SQLite path when no `DATABASE_URL` |
| `JIECAI_ADDR` | Listen address. Leave unset on Render. |
| `PORT` | Used when `JIECAI_ADDR` is unset. Render sets this. |
| `JIECAI_JWT_SECRET` | Auth signing secret. Not `JWT_SECRET`. Placeholder in dev; generated on Render. |
| `JIECAI_ENABLE_DEMO_AUTH` | Unverified Google/WeChat demo sign-in. Default off. Set `1`/`true` only locally. |
| `JIECAI_CORS_ORIGINS` | Comma-separated browser origins. Default includes `https://jiecai-com.vercel.app` and localhost. |
| `JIECAI_WEB_ORIGIN` | Frontend origin after WeChat login |
| `WECHAT_APP_ID` / `WECHAT_APP_SECRET` | WeChat OAuth (optional) |
| `WECHAT_REDIRECT_URI` | WeChat callback URL (optional) |
