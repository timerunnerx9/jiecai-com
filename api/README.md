# Jiecai API

Go + chi. Data store: **PostgreSQL** (preferred) or SQLite fallback.

## Database

### PostgreSQL

```bash
export DATABASE_URL='postgres://USER:PASS@localhost:5432/jiecai?sslmode=disable'
go run ./cmd/server
go run ./cmd/seed
```

Schema: [`migrations/001_init.sql`](migrations/001_init.sql)  
Embedded copy used at runtime: [`internal/store/migrations/`](internal/store/migrations/)

Tables: `users`, `volunteers`, `help_requests`, `request_notes`, `request_participants`.

### SQLite fallback

If `DATABASE_URL` is unset:

```bash
go run ./cmd/server   # uses ./jiecai.db or JIECAI_DB
```

## Env

| Variable | Purpose |
|----------|---------|
| `DATABASE_URL` | Postgres connection string |
| `JIECAI_DB` | SQLite path when no `DATABASE_URL` |
| `JWT_SECRET` | Auth signing secret (optional in dev) |
| `WECHAT_APP_ID` / `WECHAT_APP_SECRET` | WeChat OAuth (optional) |
