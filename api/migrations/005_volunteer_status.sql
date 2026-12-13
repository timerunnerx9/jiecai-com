-- Volunteer vetting: pending until an admin approves.
-- Existing rows are treated as already-vetted (approved).

ALTER TABLE volunteers
  ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'pending';

ALTER TABLE volunteers DROP CONSTRAINT IF EXISTS volunteers_status_check;
ALTER TABLE volunteers
  ADD CONSTRAINT volunteers_status_check
  CHECK (status IN ('pending', 'approved', 'rejected'));

UPDATE volunteers SET status = 'approved';

CREATE INDEX IF NOT EXISTS idx_volunteers_status ON volunteers (status);
