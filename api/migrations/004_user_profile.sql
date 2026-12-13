-- User profile fields: locale preference and updated_at for PATCH /api/me
-- Duplicate of internal/store/migrations/004_user_profile.sql (embedded copy is applied).

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT 'zh';
