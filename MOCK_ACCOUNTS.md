# Mock accounts

**Local / small seed:** `cd api && go run ./cmd/seed`

**Sandbox Neon (full dataset):** `cd api && go run ./cmd/seed -mock` with sandbox `DATABASE_URL` only — see root README **Seeding sandbox data**. Never against Neon project `jiecai-com-prod`.

| Role | Email | Password | Notes |
|------|-------|----------|--------|
| Volunteer | `volunteer@jiecai.test` | `password123` | Already a volunteer (CA / San Jose). Login → 互助工作台 |
| User | `user@jiecai.test` | `password123` | Regular account (not a volunteer) |
| Test | `test@jiecai.com` | `password123` | Regular account (not a volunteer). Same public demo password as the rows above |

Other accounts created by `-mock` use unusable random bcrypt hashes (not for login).

## How to use

1. Start API (`cd api && go run ./cmd/server`) and web (`cd web && npm run dev`).
2. Open http://localhost:3000/login
3. Sign in with **email** using a row above.
4. Volunteer path: home → 我是志愿者 → 互助工作台 (mock help requests already seeded).
5. Help path does **not** need login: home → 我需要帮助.
6. Requester lookup: login as `user@jiecai.test`, submit help while logged in → header **我的求助** (`/help/mine`) or `GET /api/me/help-requests`.

## Seed sample help requests

After the local seed, the DB usually includes a few NY-area sample requests (statuses like `new` / `contacted`) so volunteers can browse the workspace without submitting first.

After `-mock` on sandbox Neon: 8 help requests across `new` / `contacted` / `in_progress` / `resolved`, plus notes and participants.
