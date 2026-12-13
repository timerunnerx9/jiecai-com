-- Jiecai core schema (PostgreSQL)

CREATE TABLE IF NOT EXISTS schema_migrations (
  version TEXT PRIMARY KEY,
  applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  wechat_openid TEXT NOT NULL DEFAULT '',
  auth_provider TEXT NOT NULL DEFAULT 'password',
  password_hash TEXT NOT NULL DEFAULT '',
  is_volunteer BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email
  ON users (email) WHERE email <> '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone
  ON users (phone) WHERE phone <> '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_wechat
  ON users (wechat_openid) WHERE wechat_openid <> '';

CREATE TABLE IF NOT EXISTS volunteers (
  user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  full_name TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  state VARCHAR(2) NOT NULL,
  city TEXT NOT NULL DEFAULT '',
  languages TEXT NOT NULL DEFAULT '',
  bio TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_volunteers_state ON volunteers (state);

CREATE TABLE IF NOT EXISTS help_requests (
  id UUID PRIMARY KEY,
  short_id TEXT NOT NULL DEFAULT '',
  user_id UUID REFERENCES users (id) ON DELETE SET NULL,
  story TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  contact_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'new'
    CHECK (status IN ('new', 'contacted', 'in_progress', 'resolved')),
  state VARCHAR(2) NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '', -- legacy; prefer request_notes
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_help_requests_short
  ON help_requests (short_id) WHERE short_id <> '';
CREATE INDEX IF NOT EXISTS idx_help_requests_created
  ON help_requests (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_help_requests_status_created
  ON help_requests (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_help_requests_state_status_created
  ON help_requests (state, status, created_at DESC);

CREATE TABLE IF NOT EXISTS request_notes (
  id UUID PRIMARY KEY,
  help_request_id UUID NOT NULL REFERENCES help_requests (id) ON DELETE CASCADE,
  volunteer_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  volunteer_name TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_request_notes_req
  ON request_notes (help_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_request_notes_volunteer
  ON request_notes (volunteer_user_id);

CREATE TABLE IF NOT EXISTS request_participants (
  help_request_id UUID NOT NULL REFERENCES help_requests (id) ON DELETE CASCADE,
  volunteer_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  full_name TEXT NOT NULL DEFAULT '',
  joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (help_request_id, volunteer_user_id)
);

CREATE INDEX IF NOT EXISTS idx_request_participants_user
  ON request_participants (volunteer_user_id);
