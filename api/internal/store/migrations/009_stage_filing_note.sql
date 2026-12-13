-- Confirmation note and optional police report number when advancing to filed_police.

ALTER TABLE help_request_stage_events
  ADD COLUMN IF NOT EXISTS note TEXT NOT NULL DEFAULT '';

ALTER TABLE help_request_stage_events
  ADD COLUMN IF NOT EXISTS police_report_number TEXT NOT NULL DEFAULT '';
