package store

import (
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	WeChatOpenID string    `json:"wechatOpenId,omitempty"`
	AuthProvider string    `json:"authProvider"`
	PasswordHash string    `json:"-"`
	IsVolunteer  bool      `json:"isVolunteer"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Volunteer struct {
	UserID      string    `json:"userId"`
	FullName    string    `json:"fullName"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email,omitempty"`
	City        string    `json:"city,omitempty"`
	Languages   string    `json:"languages,omitempty"`
	Bio         string    `json:"bio,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type HelpRequest struct {
	ID          string     `json:"id"`
	UserID      string     `json:"userId,omitempty"`
	Story       string     `json:"story"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email,omitempty"`
	ContactName string     `json:"contactName,omitempty"`
	Status      string     `json:"status"`
	Notes       string     `json:"notes,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  auth_provider TEXT NOT NULL DEFAULT 'password',
  password_hash TEXT NOT NULL DEFAULT '',
  is_volunteer INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email) WHERE email != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone ON users(phone) WHERE phone != '';

CREATE TABLE IF NOT EXISTS volunteers (
  user_id TEXT PRIMARY KEY REFERENCES users(id),
  full_name TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  languages TEXT NOT NULL DEFAULT '',
  bio TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS help_requests (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL DEFAULT '',
  story TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL DEFAULT '',
  contact_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'new',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_help_requests_created ON help_requests(created_at DESC);
`)
	if err != nil {
		return err
	}
	return s.ensureWeChatColumn()
}

func (s *Store) ensureWeChatColumn() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('users') WHERE name = 'wechat_openid'`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err := s.db.Exec(`ALTER TABLE users ADD COLUMN wechat_openid TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	_, err := s.db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_wechat ON users(wechat_openid) WHERE wechat_openid != ''`)
	return err
}

func (s *Store) CreateUser(u *User) error {
	_, err := s.db.Exec(
		`INSERT INTO users (id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Name, u.Email, u.Phone, u.WeChatOpenID, u.AuthProvider, u.PasswordHash, boolToInt(u.IsVolunteer), u.CreatedAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) GetUserByID(id string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func (s *Store) GetUserByEmail(email string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE email = ?`, email)
	return scanUser(row)
}

func (s *Store) GetUserByPhone(phone string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE phone = ?`, phone)
	return scanUser(row)
}

func (s *Store) GetUserByWeChatOpenID(openID string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE wechat_openid = ?`, openID)
	return scanUser(row)
}

func (s *Store) SetVolunteer(userID string, isVolunteer bool) error {
	_, err := s.db.Exec(`UPDATE users SET is_volunteer = ? WHERE id = ?`, boolToInt(isVolunteer), userID)
	return err
}

func (s *Store) UpsertVolunteer(v *Volunteer) error {
	_, err := s.db.Exec(
		`INSERT INTO volunteers (user_id, full_name, phone, email, city, languages, bio, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   full_name = excluded.full_name,
		   phone = excluded.phone,
		   email = excluded.email,
		   city = excluded.city,
		   languages = excluded.languages,
		   bio = excluded.bio`,
		v.UserID, v.FullName, v.Phone, v.Email, v.City, v.Languages, v.Bio, v.CreatedAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) GetVolunteer(userID string) (*Volunteer, error) {
	row := s.db.QueryRow(
		`SELECT user_id, full_name, phone, email, city, languages, bio, created_at FROM volunteers WHERE user_id = ?`,
		userID,
	)
	var v Volunteer
	var created string
	if err := row.Scan(&v.UserID, &v.FullName, &v.Phone, &v.Email, &v.City, &v.Languages, &v.Bio, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	t, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	v.CreatedAt = t
	return &v, nil
}

func (s *Store) CreateHelpRequest(r *HelpRequest) error {
	_, err := s.db.Exec(
		`INSERT INTO help_requests (id, user_id, story, phone, email, contact_name, status, notes, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.UserID, r.Story, r.Phone, r.Email, r.ContactName, r.Status, r.Notes,
		r.CreatedAt.UTC().Format(time.RFC3339), r.UpdatedAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) ListHelpRequests() ([]HelpRequest, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, story, phone, email, contact_name, status, notes, created_at, updated_at
		 FROM help_requests ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HelpRequest
	for rows.Next() {
		r, err := scanHelpRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func (s *Store) GetHelpRequest(id string) (*HelpRequest, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, story, phone, email, contact_name, status, notes, created_at, updated_at
		 FROM help_requests WHERE id = ?`,
		id,
	)
	return scanHelpRequest(row)
}

func (s *Store) UpdateHelpRequestStatus(id, status, notes string) error {
	res, err := s.db.Exec(
		`UPDATE help_requests SET status = ?, notes = ?, updated_at = ? WHERE id = ?`,
		status, notes, time.Now().UTC().Format(time.RFC3339), id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (*User, error) {
	var u User
	var created string
	var isVolunteer int
	if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.WeChatOpenID, &u.AuthProvider, &u.PasswordHash, &isVolunteer, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.IsVolunteer = isVolunteer == 1
	t, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = t
	return &u, nil
}

func scanHelpRequest(row scanner) (*HelpRequest, error) {
	var r HelpRequest
	var created, updated string
	if err := row.Scan(&r.ID, &r.UserID, &r.Story, &r.Phone, &r.Email, &r.ContactName, &r.Status, &r.Notes, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	ct, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	ut, err := time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	r.CreatedAt = ct
	r.UpdatedAt = ut
	return &r, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
