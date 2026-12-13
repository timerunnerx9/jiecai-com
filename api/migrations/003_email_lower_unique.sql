-- Case-insensitive unique emails: dedupe mixed-case duplicates, store lowercased,
-- then unique on lower(email). Empty email stays non-unique (partial index).

DELETE FROM users u
WHERE u.email <> ''
  AND EXISTS (
    SELECT 1
    FROM users keeper
    WHERE keeper.email <> ''
      AND lower(keeper.email) = lower(u.email)
      AND (
        keeper.created_at < u.created_at
        OR (keeper.created_at = u.created_at AND keeper.id::text < u.id::text)
      )
  );

UPDATE users
SET email = lower(email)
WHERE email <> ''
  AND email <> lower(email);

DROP INDEX IF EXISTS idx_users_email;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower
  ON users (lower(email)) WHERE email <> '';
