package store

import (
	"embed"
	"fmt"
	"sort"
	"strings"
)

// migrationFS is the only schema the process applies. api/migrations/ is a
// duplicate copy and is not read. With DATABASE_URL set, files in this
// directory run in name order on startup and are recorded in schema_migrations.
//
//go:embed migrations/*.sql
var migrationFS embed.FS

func (s *Store) migratePostgres() error {
	if _, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
  version TEXT PRIMARY KEY,
  applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`); err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}

	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		var exists int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = $1`, name).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		body, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		// pgx prepares each Exec, and Postgres rejects multiple commands in one
		// prepared statement. The embedded files are multi-statement.
		stmts := splitSQL(string(body))
		if len(stmts) == 0 {
			return fmt.Errorf("apply %s: no statements", name)
		}
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		for _, stmt := range stmts {
			if _, err := tx.Exec(stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("apply %s: %w", name, err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return s.BackfillShortIDs()
}

func (s *Store) migrateSQLite() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  wechat_openid TEXT NOT NULL DEFAULT '',
  auth_provider TEXT NOT NULL DEFAULT 'password',
  password_hash TEXT NOT NULL DEFAULT '',
  is_volunteer INTEGER NOT NULL DEFAULT 0,
  locale TEXT NOT NULL DEFAULT 'zh',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(lower(email)) WHERE email != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone ON users(phone) WHERE phone != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_wechat ON users(wechat_openid) WHERE wechat_openid != '';

CREATE TABLE IF NOT EXISTS volunteers (
  user_id TEXT PRIMARY KEY REFERENCES users(id),
  full_name TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  languages TEXT NOT NULL DEFAULT '',
  bio TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending',
  volunteer_languages TEXT NOT NULL DEFAULT '[]',
  volunteer_dialects TEXT NOT NULL DEFAULT '[]',
  dialect_other TEXT NOT NULL DEFAULT '',
  confidentiality_accepted_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS help_requests (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL DEFAULT '',
  short_id TEXT NOT NULL DEFAULT '',
  story TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  contact_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'new',
  stage TEXT NOT NULL DEFAULT 'received',
  state TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  consent_age_at TEXT NOT NULL DEFAULT '',
  consent_contact_at TEXT NOT NULL DEFAULT '',
  consent_truth_at TEXT NOT NULL DEFAULT '',
  submitter_role TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS help_request_stage_events (
  id TEXT PRIMARY KEY,
  help_request_id TEXT NOT NULL REFERENCES help_requests(id),
  from_stage TEXT NOT NULL DEFAULT '',
  to_stage TEXT NOT NULL,
  changed_by_user_id TEXT NOT NULL DEFAULT '',
  changed_by_name TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  police_report_number TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pii_access_log (
  id TEXT PRIMARY KEY,
  volunteer_user_id TEXT NOT NULL,
  help_request_id TEXT NOT NULL,
  action TEXT NOT NULL DEFAULT 'view',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS request_notes (
  id TEXT PRIMARY KEY,
  help_request_id TEXT NOT NULL REFERENCES help_requests(id),
  volunteer_user_id TEXT NOT NULL,
  volunteer_name TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS request_participants (
  help_request_id TEXT NOT NULL REFERENCES help_requests(id),
  volunteer_user_id TEXT NOT NULL,
  full_name TEXT NOT NULL DEFAULT '',
  joined_at TEXT NOT NULL,
  PRIMARY KEY (help_request_id, volunteer_user_id)
);

CREATE TABLE IF NOT EXISTS feature_requests (
  id TEXT PRIMARY KEY,
  body TEXT NOT NULL,
  author_name TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
`)
	if err != nil {
		return err
	}
	if err := s.ensureSQLiteColumns(); err != nil {
		return err
	}
	// Refresh email uniqueness to lower(email) for case-insensitive matches.
	if _, err := s.db.Exec(`DROP INDEX IF EXISTS idx_users_email`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(lower(email)) WHERE email != '';
CREATE INDEX IF NOT EXISTS idx_volunteers_state ON volunteers(state);
CREATE INDEX IF NOT EXISTS idx_volunteers_status ON volunteers(status);
CREATE INDEX IF NOT EXISTS idx_help_requests_created ON help_requests(created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_help_requests_short ON help_requests(short_id) WHERE short_id != '';
CREATE INDEX IF NOT EXISTS idx_request_notes_req ON request_notes(help_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_request_participants_user ON request_participants(volunteer_user_id);
CREATE INDEX IF NOT EXISTS idx_feature_requests_created ON feature_requests(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_help_request_stage_events_req ON help_request_stage_events(help_request_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_pii_access_log_req ON pii_access_log(help_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pii_access_log_vol ON pii_access_log(volunteer_user_id, created_at DESC);
`); err != nil {
		return err
	}
	if err := s.backfillSQLiteStages(); err != nil {
		return err
	}
	return s.BackfillShortIDs()
}

func (s *Store) ensureSQLiteColumns() error {
	adds := []struct {
		table, column, ddl string
		onAdd              string
	}{
		{"volunteers", "state", `ALTER TABLE volunteers ADD COLUMN state TEXT NOT NULL DEFAULT ''`, ""},
		{"volunteers", "updated_at", `ALTER TABLE volunteers ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''`, ""},
		{"volunteers", "status", `ALTER TABLE volunteers ADD COLUMN status TEXT NOT NULL DEFAULT 'pending'`,
			`UPDATE volunteers SET status = 'approved'`},
		{"volunteers", "volunteer_languages", `ALTER TABLE volunteers ADD COLUMN volunteer_languages TEXT NOT NULL DEFAULT '[]'`, ""},
		{"volunteers", "volunteer_dialects", `ALTER TABLE volunteers ADD COLUMN volunteer_dialects TEXT NOT NULL DEFAULT '[]'`, ""},
		{"volunteers", "dialect_other", `ALTER TABLE volunteers ADD COLUMN dialect_other TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "short_id", `ALTER TABLE help_requests ADD COLUMN short_id TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "state", `ALTER TABLE help_requests ADD COLUMN state TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "city", `ALTER TABLE help_requests ADD COLUMN city TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "stage", `ALTER TABLE help_requests ADD COLUMN stage TEXT NOT NULL DEFAULT 'received'`, ""},
		{"help_requests", "consent_age_at", `ALTER TABLE help_requests ADD COLUMN consent_age_at TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "consent_contact_at", `ALTER TABLE help_requests ADD COLUMN consent_contact_at TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "consent_truth_at", `ALTER TABLE help_requests ADD COLUMN consent_truth_at TEXT NOT NULL DEFAULT ''`, ""},
		{"help_requests", "submitter_role", `ALTER TABLE help_requests ADD COLUMN submitter_role TEXT NOT NULL DEFAULT ''`, ""},
		{"help_request_stage_events", "note", `ALTER TABLE help_request_stage_events ADD COLUMN note TEXT NOT NULL DEFAULT ''`, ""},
		{"help_request_stage_events", "police_report_number", `ALTER TABLE help_request_stage_events ADD COLUMN police_report_number TEXT NOT NULL DEFAULT ''`, ""},
		{"volunteers", "confidentiality_accepted_at", `ALTER TABLE volunteers ADD COLUMN confidentiality_accepted_at TEXT NOT NULL DEFAULT ''`, ""},
		{"users", "wechat_openid", `ALTER TABLE users ADD COLUMN wechat_openid TEXT NOT NULL DEFAULT ''`, ""},
		{"users", "locale", `ALTER TABLE users ADD COLUMN locale TEXT NOT NULL DEFAULT 'zh'`, ""},
		{"users", "updated_at", `ALTER TABLE users ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''`, ""},
	}
	for _, a := range adds {
		var count int
		q := fmt.Sprintf(`SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name = '%s'`, a.table, a.column)
		if err := s.db.QueryRow(q).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := s.db.Exec(a.ddl); err != nil {
				return err
			}
			if a.onAdd != "" {
				if _, err := s.db.Exec(a.onAdd); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *Store) backfillSQLiteStages() error {
	// One-time: requests with no stage history get stage derived from legacy status.
	rows, err := s.db.Query(`
SELECT id, status, created_at FROM help_requests h
WHERE NOT EXISTS (
  SELECT 1 FROM help_request_stage_events e WHERE e.help_request_id = h.id
)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type pending struct {
		id, status, created string
	}
	var list []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.status, &p.created); err != nil {
			return err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range list {
		stage := stageFromLegacyStatus(p.status)
		if _, err := s.db.Exec(`UPDATE help_requests SET stage = ? WHERE id = ?`, stage, p.id); err != nil {
			return err
		}
		eventID := fmt.Sprintf("stage-init-%s", p.id)
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO help_request_stage_events
			 (id, help_request_id, from_stage, to_stage, changed_by_user_id, changed_by_name, created_at)
			 VALUES (?, ?, '', ?, '', '', ?)`,
			eventID, p.id, stage, p.created,
		); err != nil {
			return err
		}
	}
	return nil
}

func stageFromLegacyStatus(status string) string {
	switch strings.TrimSpace(status) {
	case "contacted":
		return "callback_confirm"
	case "in_progress":
		return "gathering_info"
	case "resolved", "closed":
		return "follow_up"
	default:
		return "received"
	}
}
