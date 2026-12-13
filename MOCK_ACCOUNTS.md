# Mock accounts

Seeded by `cd api && go run ./cmd/seed`.

| Role | Email | Password | Notes |
|------|-------|----------|--------|
| Volunteer | `volunteer@jiecai.test` | `password123` | Already a volunteer (CA / San Jose). Login → 互助工作台 |
| User | `user@jiecai.test` | `password123` | Regular account (not a volunteer) |
| Test | `test@jiecai.com` | `password123` | Regular account (not a volunteer). Same public demo password as the rows above |

## How to use

1. Start API (`cd api && go run ./cmd/server`) and web (`cd web && npm run dev`).
2. Open http://localhost:3000/login
3. Sign in with **email** using a row above.
4. Volunteer path: home → 我是志愿者 → 互助工作台 (mock help requests already seeded).
5. Help path does **not** need login: home → 我需要帮助.

## Seed sample help requests

After seed, the DB usually includes a few NY-area sample requests (statuses like `new` / `contacted`) so volunteers can browse the workspace without submitting first.
