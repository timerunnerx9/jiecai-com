# Not applied at startup

The API does not read this directory.

When `DATABASE_URL` is set, startup applies the SQL embedded from
[`../internal/store/migrations/`](../internal/store/migrations/) in filename
order (`001_init.sql` … through the highest numbered file present) and records
each filename in `schema_migrations`. That is the schema an empty Neon database
`jiecai` receives. No manual SQL is required.

Sibling #27 adds `006_volunteer_languages.sql`. This change adds
`007_help_request_stages.sql` after that number and must not collide.

The `.sql` files here are a duplicate of that embedded set. Change
`internal/store/migrations/` when the schema changes. If the two copies
differ, the embedded files are the ones that run.
