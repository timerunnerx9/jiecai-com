# Not applied at startup

The API does not read this directory.

When `DATABASE_URL` is set, startup applies the SQL embedded from
[`../internal/store/migrations/`](../internal/store/migrations/) in filename
order (`001_init.sql` … through the highest numbered file present) and records
each filename in `schema_migrations`. That is the schema an empty Neon database
`jiecai` receives. No manual SQL is required.

Legal/compliance adds `008_help_request_consent.sql`,
`009_stage_filing_note.sql`, and `010_volunteer_pii_access.sql` after `007`.

The `.sql` files here are a duplicate of that embedded set. Change
`internal/store/migrations/` when the schema changes. If the two copies
differ, the embedded files are the ones that run.
