-- Help-request consent (18+, contact, truthfulness) and submitter role.

ALTER TABLE help_requests
  ADD COLUMN IF NOT EXISTS consent_age_at TIMESTAMPTZ;

ALTER TABLE help_requests
  ADD COLUMN IF NOT EXISTS consent_contact_at TIMESTAMPTZ;

ALTER TABLE help_requests
  ADD COLUMN IF NOT EXISTS consent_truth_at TIMESTAMPTZ;

ALTER TABLE help_requests
  ADD COLUMN IF NOT EXISTS submitter_role TEXT NOT NULL DEFAULT '';

ALTER TABLE help_requests
  DROP CONSTRAINT IF EXISTS help_requests_submitter_role_check;

ALTER TABLE help_requests
  ADD CONSTRAINT help_requests_submitter_role_check
  CHECK (submitter_role IN ('', 'self', 'authorized'));
