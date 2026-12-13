-- Structured volunteer language / dialect fields for matching.
-- Duplicate of internal/store/migrations/006_volunteer_languages.sql (embedded copy is applied).
-- Stored as JSON text arrays for dual SQLite/Postgres support
-- (semantic equivalent of Postgres text[]).

ALTER TABLE volunteers
  ADD COLUMN IF NOT EXISTS volunteer_languages TEXT NOT NULL DEFAULT '[]';

ALTER TABLE volunteers
  ADD COLUMN IF NOT EXISTS volunteer_dialects TEXT NOT NULL DEFAULT '[]';

ALTER TABLE volunteers
  ADD COLUMN IF NOT EXISTS dialect_other TEXT NOT NULL DEFAULT '';
