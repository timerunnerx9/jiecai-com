# Not applied at startup

The API does not read this directory.

When `DATABASE_URL` is set, startup applies the SQL embedded from
[`../internal/store/migrations/`](../internal/store/migrations/) in filename
order (`001_init.sql`, `002_feature_requests.sql`, `003_email_lower_unique.sql`,
`004_user_profile.sql`, `005_volunteer_status.sql`, …) and records each
filename in `schema_migrations`. That is the schema an empty Neon database
`jiecai` receives. No manual SQL is required.

The `.sql` files here are a duplicate of that embedded set. Change
`internal/store/migrations/` when the schema changes. If the two copies
differ, the embedded files are the ones that run.
