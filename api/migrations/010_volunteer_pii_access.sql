-- Volunteer confidentiality acceptance and PII view access log.

ALTER TABLE volunteers
  ADD COLUMN IF NOT EXISTS confidentiality_accepted_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS pii_access_log (
  id UUID PRIMARY KEY,
  volunteer_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  help_request_id UUID NOT NULL REFERENCES help_requests (id) ON DELETE CASCADE,
  action TEXT NOT NULL DEFAULT 'view',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_pii_access_log_req
  ON pii_access_log (help_request_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_pii_access_log_vol
  ON pii_access_log (volunteer_user_id, created_at DESC);
