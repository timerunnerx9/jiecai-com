-- Help-request progress stages (stepper) + stage change history.
-- Terminal case outcomes (resolved/closed/cancelled) stay on status, not in the stepper.
-- Duplicate of internal/store/migrations/007_help_request_stages.sql (not applied at startup).

ALTER TABLE help_requests
  ADD COLUMN IF NOT EXISTS stage TEXT NOT NULL DEFAULT 'received';

UPDATE help_requests
SET stage = CASE status
  WHEN 'contacted' THEN 'callback_confirm'
  WHEN 'in_progress' THEN 'gathering_info'
  WHEN 'resolved' THEN 'follow_up'
  WHEN 'closed' THEN 'follow_up'
  WHEN 'cancelled' THEN 'received'
  ELSE 'received'
END
WHERE stage = 'received' OR stage IS NULL OR stage = '';

ALTER TABLE help_requests
  DROP CONSTRAINT IF EXISTS help_requests_stage_check;

ALTER TABLE help_requests
  ADD CONSTRAINT help_requests_stage_check
  CHECK (stage IN (
    'received',
    'callback_confirm',
    'gathering_info',
    'filed_police',
    'under_investigation',
    'follow_up'
  ));

ALTER TABLE help_requests
  DROP CONSTRAINT IF EXISTS help_requests_status_check;

ALTER TABLE help_requests
  ADD CONSTRAINT help_requests_status_check
  CHECK (status IN (
    'new',
    'contacted',
    'in_progress',
    'resolved',
    'closed',
    'cancelled'
  ));

CREATE TABLE IF NOT EXISTS help_request_stage_events (
  id UUID PRIMARY KEY,
  help_request_id UUID NOT NULL REFERENCES help_requests (id) ON DELETE CASCADE,
  from_stage TEXT NOT NULL DEFAULT '',
  to_stage TEXT NOT NULL,
  changed_by_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
  changed_by_name TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_help_request_stage_events_req
  ON help_request_stage_events (help_request_id, created_at ASC);

INSERT INTO help_request_stage_events (
  id, help_request_id, from_stage, to_stage, changed_by_user_id, changed_by_name, created_at
)
SELECT
  gen_random_uuid(),
  h.id,
  '',
  h.stage,
  NULL,
  '',
  h.created_at
FROM help_requests h
WHERE NOT EXISTS (
  SELECT 1 FROM help_request_stage_events e WHERE e.help_request_id = h.id
);
