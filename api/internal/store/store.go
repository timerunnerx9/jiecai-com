package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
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

const (
	VolunteerStatusPending  = "pending"
	VolunteerStatusApproved = "approved"
	VolunteerStatusRejected = "rejected"
)

type Volunteer struct {
	UserID    string    `json:"userId"`
	FullName  string    `json:"fullName"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email,omitempty"`
	State     string    `json:"state,omitempty"`
	City      string    `json:"city,omitempty"`
	Languages string    `json:"languages,omitempty"`
	Bio       string    `json:"bio,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

type HelpRequest struct {
	ID          string    `json:"id"`
	ShortID     string    `json:"shortId,omitempty"`
	UserID      string    `json:"userId,omitempty"`
	Story       string    `json:"story"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email,omitempty"`
	ContactName string    `json:"contactName,omitempty"`
	Status      string    `json:"status"`
	State       string    `json:"state,omitempty"`
	City        string    `json:"city,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	DaysOpen    int       `json:"daysOpen"`
}

type Store struct {
	db     *sql.DB
	driver string
}

// OpenFromEnv prefers DATABASE_URL (Postgres). Falls back to JIECAI_DB / path SQLite.
func OpenFromEnv(sqliteFallback string) (*Store, error) {
	if url := strings.TrimSpace(os.Getenv("DATABASE_URL")); url != "" {
		return OpenPostgres(url)
	}
	path := strings.TrimSpace(os.Getenv("JIECAI_DB"))
	if path == "" {
		path = sqliteFallback
	}
	return OpenSQLite(path)
}

func OpenPostgres(databaseURL string) (*Store, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	s := &Store{db: db, driver: driverPostgres}
	if err := s.migratePostgres(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func OpenSQLite(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, driver: driverSQLite}
	if err := s.migrateSQLite(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Open keeps the old SQLite signature for seed/tools.
func Open(path string) (*Store, error) {
	return OpenSQLite(path)
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Driver() string {
	return s.driver
}

// Exec runs a raw SQL statement. Intended for tooling (e.g. cmd/seed -mock).
func (s *Store) Exec(query string, args ...any) (sql.Result, error) {
	return s.db.Exec(query, args...)
}

// QueryRow runs a raw SQL query that returns at most one row. Tooling only.
func (s *Store) QueryRow(query string, args ...any) *sql.Row {
	return s.db.QueryRow(query, args...)
}

// Ping reads feature_requests. /health/ready uses it to prove the migrated
// schema is reachable (Neon when DATABASE_URL is set).
func (s *Store) Ping() error {
	var n int
	return s.db.QueryRow(`SELECT COUNT(*) FROM feature_requests`).Scan(&n)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Store) CreateUser(u *User) error {
	u.Email = normalizeEmail(u.Email)
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO users (id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		u.ID, u.Name, u.Email, u.Phone, u.WeChatOpenID, u.AuthProvider, u.PasswordHash, u.IsVolunteer, s.timeArg(u.CreatedAt),
	)
	return err
}

func (s *Store) GetUserByID(id string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE id = ?`),
		id,
	)
	return scanUser(row)
}

func (s *Store) GetUserByEmail(email string) (*User, error) {
	email = normalizeEmail(email)
	row := s.db.QueryRow(s.rebind(
		`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE email = ?`),
		email,
	)
	return scanUser(row)
}

func (s *Store) GetUserByPhone(phone string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE phone = ?`),
		phone,
	)
	return scanUser(row)
}

func (s *Store) GetUserByWeChatOpenID(openID string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at FROM users WHERE wechat_openid = ?`),
		openID,
	)
	return scanUser(row)
}

func (s *Store) SetVolunteer(userID string, isVolunteer bool) error {
	_, err := s.db.Exec(s.rebind(`UPDATE users SET is_volunteer = ? WHERE id = ?`), isVolunteer, userID)
	return err
}

func (s *Store) UpsertVolunteer(v *Volunteer) error {
	now := time.Now().UTC()
	if v.CreatedAt.IsZero() {
		v.CreatedAt = now
	}
	v.UpdatedAt = now
	if strings.TrimSpace(v.Status) == "" {
		v.Status = VolunteerStatusPending
	}
	v.Email = normalizeEmail(v.Email)
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO volunteers (user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   full_name = excluded.full_name,
		   phone = excluded.phone,
		   email = excluded.email,
		   state = excluded.state,
		   city = excluded.city,
		   languages = excluded.languages,
		   bio = excluded.bio,
		   updated_at = excluded.updated_at`),
		v.UserID, v.FullName, v.Phone, v.Email, v.State, v.City, v.Languages, v.Bio, v.Status, s.timeArg(v.CreatedAt), s.timeArg(v.UpdatedAt),
	)
	return err
}

func (s *Store) GetVolunteer(userID string) (*Volunteer, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at FROM volunteers WHERE user_id = ?`),
		userID,
	)
	return scanVolunteer(row)
}

func (s *Store) SetVolunteerStatus(userID, status string) error {
	status = strings.TrimSpace(status)
	switch status {
	case VolunteerStatusPending, VolunteerStatusApproved, VolunteerStatusRejected:
	default:
		return fmt.Errorf("invalid volunteer status %q", status)
	}
	res, err := s.db.Exec(s.rebind(
		`UPDATE volunteers SET status = ?, updated_at = ? WHERE user_id = ?`),
		status, s.timeArg(time.Now().UTC()), userID,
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

func (s *Store) ListVolunteers(status string) ([]Volunteer, error) {
	status = strings.TrimSpace(status)
	var (
		rows *sql.Rows
		err  error
	)
	if status == "" || status == "all" {
		rows, err = s.db.Query(s.rebind(
			`SELECT user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at
			 FROM volunteers ORDER BY created_at ASC`))
	} else {
		rows, err = s.db.Query(s.rebind(
			`SELECT user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at
			 FROM volunteers WHERE status = ? ORDER BY created_at ASC`),
			status,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Volunteer
	for rows.Next() {
		v, err := scanVolunteer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

func scanVolunteer(row scanner) (*Volunteer, error) {
	var v Volunteer
	var created, updated any
	if err := row.Scan(&v.UserID, &v.FullName, &v.Phone, &v.Email, &v.State, &v.City, &v.Languages, &v.Bio, &v.Status, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if strings.TrimSpace(v.Status) == "" {
		v.Status = VolunteerStatusPending
	}
	ct, err := coerceTime(created)
	if err != nil {
		return nil, err
	}
	ut, err := coerceTime(updated)
	if err != nil {
		return nil, err
	}
	v.CreatedAt = ct
	v.UpdatedAt = ut
	return &v, nil
}

func (s *Store) CreateHelpRequest(r *HelpRequest) error {
	if r.ShortID == "" {
		r.ShortID = ShortIDFromUUID(r.ID)
	}
	userID := nullIfEmpty(r.UserID)
	if s.driver == driverSQLite {
		userID = r.UserID // sqlite schema uses TEXT NOT NULL DEFAULT ''
	}
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO help_requests (id, user_id, story, phone, email, contact_name, status, state, city, notes, created_at, updated_at, short_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		r.ID, userID, r.Story, r.Phone, r.Email, r.ContactName, r.Status, r.State, r.City, r.Notes,
		s.timeArg(r.CreatedAt), s.timeArg(r.UpdatedAt), r.ShortID,
	)
	return err
}

func (s *Store) ListHelpRequests() ([]HelpRequest, error) {
	res, err := s.QueryHelpRequests(HelpListFilter{Page: 1, PageSize: 1000, Sort: "newest"})
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

func (s *Store) GetHelpRequest(id string) (*HelpRequest, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT id, COALESCE(user_id::text, ''), story, phone, email, contact_name, status, notes, created_at, updated_at, short_id, state, city
		 FROM help_requests WHERE id::text = ? OR short_id = ?`),
		id, id,
	)
	if s.driver == driverSQLite {
		row = s.db.QueryRow(
			`SELECT id, user_id, story, phone, email, contact_name, status, notes, created_at, updated_at, short_id, state, city
			 FROM help_requests WHERE id = ? OR short_id = ?`,
			id, id,
		)
	}
	return scanHelpRequest(row)
}

func (s *Store) UpdateHelpRequestStatus(id, status string) error {
	res, err := s.db.Exec(s.rebind(
		`UPDATE help_requests SET status = ?, updated_at = ? WHERE id = ?`),
		status, s.timeArg(time.Now().UTC()), id,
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
	var isVol any
	var created any
	if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.WeChatOpenID, &u.AuthProvider, &u.PasswordHash, &isVol, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	switch v := isVol.(type) {
	case bool:
		u.IsVolunteer = v
	case int64:
		u.IsVolunteer = v == 1
	case int:
		u.IsVolunteer = v == 1
	case []byte:
		u.IsVolunteer = string(v) == "1" || string(v) == "t" || string(v) == "true"
	}
	t, err := coerceTime(created)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = t
	return &u, nil
}

func parseTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05.999999-07:00",
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999 -0700 MST",
	}
	var err error
	for _, layout := range layouts {
		var t time.Time
		t, err = time.Parse(layout, value)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, err
}
