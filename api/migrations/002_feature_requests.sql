CREATE TABLE IF NOT EXISTS feature_requests (
  id UUID PRIMARY KEY,
  body TEXT NOT NULL,
  author_name TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_feature_requests_created
  ON feature_requests (created_at DESC);
