package store

import (
	"database/sql"
	"encoding/json"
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
	Locale       string    `json:"locale,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty"`
}

const (
	VolunteerStatusPending  = "pending"
	VolunteerStatusApproved = "approved"
	VolunteerStatusRejected = "rejected"
)

type Volunteer struct {
	UserID                    string     `json:"userId"`
	FullName                  string     `json:"fullName"`
	Phone                     string     `json:"phone"`
	Email                     string     `json:"email,omitempty"`
	State                     string     `json:"state,omitempty"`
	City                      string     `json:"city,omitempty"`
	Languages                 string     `json:"languages,omitempty"`
	VolunteerLanguages        []string   `json:"volunteerLanguages,omitempty"`
	VolunteerDialects         []string   `json:"volunteerDialects,omitempty"`
	DialectOther              string     `json:"dialectOther,omitempty"`
	Bio                       string     `json:"bio,omitempty"`
	Status                    string     `json:"status"`
	ConfidentialityAcceptedAt *time.Time `json:"confidentialityAcceptedAt,omitempty"`
	CreatedAt                 time.Time  `json:"createdAt"`
	UpdatedAt                 time.Time  `json:"updatedAt,omitempty"`
}

type HelpRequest struct {
	ID               string     `json:"id"`
	ShortID          string     `json:"shortId,omitempty"`
	UserID           string     `json:"userId,omitempty"`
	Story            string     `json:"story"`
	Phone            string     `json:"phone"`
	Email            string     `json:"email,omitempty"`
	ContactName      string     `json:"contactName,omitempty"`
	Status           string     `json:"status"`
	Stage            string     `json:"stage"`
	State            string     `json:"state,omitempty"`
	City             string     `json:"city,omitempty"`
	Notes            string     `json:"notes,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	DaysOpen         int        `json:"daysOpen"`
	ConsentAgeAt     *time.Time `json:"consentAgeAt,omitempty"`
	ConsentContactAt *time.Time `json:"consentContactAt,omitempty"`
	ConsentTruthAt   *time.Time `json:"consentTruthAt,omitempty"`
	SubmitterRole    string     `json:"submitterRole,omitempty"`
	PIIMasked        bool       `json:"piiMasked,omitempty"`
}

// StageEvent records a help-request stage change (who/when).
type StageEvent struct {
	ID                 string    `json:"id"`
	HelpRequestID      string    `json:"helpRequestId"`
	FromStage          string    `json:"fromStage"`
	ToStage            string    `json:"toStage"`
	ChangedByUserID    string    `json:"changedByUserId,omitempty"`
	ChangedByName      string    `json:"changedByName,omitempty"`
	Note               string    `json:"note,omitempty"`
	PoliceReportNumber string    `json:"policeReportNumber,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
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

const userSelectCols = `id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, locale, created_at, updated_at`

func (s *Store) CreateUser(u *User) error {
	u.Email = normalizeEmail(u.Email)
	if u.Locale == "" {
		u.Locale = "zh"
	}
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	if u.UpdatedAt.IsZero() {
		u.UpdatedAt = u.CreatedAt
	}
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO users (id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, locale, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		u.ID, u.Name, u.Email, u.Phone, u.WeChatOpenID, u.AuthProvider, u.PasswordHash, u.IsVolunteer, u.Locale,
		s.timeArg(u.CreatedAt), s.timeArg(u.UpdatedAt),
	)
	return err
}

func (s *Store) GetUserByID(id string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT `+userSelectCols+` FROM users WHERE id = ?`),
		id,
	)
	return scanUser(row)
}

// GetUserByEmail matches case-insensitively (emails are stored lowercase).
func (s *Store) GetUserByEmail(email string) (*User, error) {
	email = normalizeEmail(email)
	row := s.db.QueryRow(s.rebind(
		`SELECT `+userSelectCols+` FROM users WHERE email = ?`),
		email,
	)
	return scanUser(row)
}

func (s *Store) GetUserByPhone(phone string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT `+userSelectCols+` FROM users WHERE phone = ?`),
		phone,
	)
	return scanUser(row)
}

func (s *Store) GetUserByWeChatOpenID(openID string) (*User, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT `+userSelectCols+` FROM users WHERE wechat_openid = ?`),
		openID,
	)
	return scanUser(row)
}

// EmailTakenByOther reports whether another user already owns this email
// (case-insensitive). Empty email is never taken.
func (s *Store) EmailTakenByOther(email, excludeUserID string) (bool, error) {
	email = normalizeEmail(email)
	if email == "" {
		return false, nil
	}
	var id string
	err := s.db.QueryRow(s.rebind(
		`SELECT id FROM users WHERE email = ? AND id <> ? LIMIT 1`),
		email, excludeUserID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// PhoneTakenByOther reports whether another user already owns this phone.
func (s *Store) PhoneTakenByOther(phone, excludeUserID string) (bool, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return false, nil
	}
	var id string
	err := s.db.QueryRow(s.rebind(
		`SELECT id FROM users WHERE phone = ? AND id <> ? LIMIT 1`),
		phone, excludeUserID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) UpdateUserProfile(u *User) error {
	u.Email = normalizeEmail(u.Email)
	u.UpdatedAt = time.Now().UTC()
	if u.Locale == "" {
		u.Locale = "zh"
	}
	res, err := s.db.Exec(s.rebind(
		`UPDATE users SET name = ?, email = ?, phone = ?, locale = ?, updated_at = ? WHERE id = ?`),
		u.Name, u.Email, u.Phone, u.Locale, s.timeArg(u.UpdatedAt), u.ID,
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

func (s *Store) UpdateUserPassword(userID, passwordHash string) error {
	res, err := s.db.Exec(s.rebind(
		`UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`),
		passwordHash, s.timeArg(time.Now().UTC()), userID,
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

func (s *Store) SetVolunteer(userID string, isVolunteer bool) error {
	_, err := s.db.Exec(s.rebind(
		`UPDATE users SET is_volunteer = ?, updated_at = ? WHERE id = ?`),
		isVolunteer, s.timeArg(time.Now().UTC()), userID,
	)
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
	langsJSON := encodeJSONStringSlice(v.VolunteerLanguages)
	diasJSON := encodeJSONStringSlice(v.VolunteerDialects)
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO volunteers (
		   user_id, full_name, phone, email, state, city, languages, bio,
		   volunteer_languages, volunteer_dialects, dialect_other,
		   status, confidentiality_accepted_at, created_at, updated_at
		 )
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   full_name = excluded.full_name,
		   phone = excluded.phone,
		   email = excluded.email,
		   state = excluded.state,
		   city = excluded.city,
		   languages = excluded.languages,
		   bio = excluded.bio,
		   volunteer_languages = excluded.volunteer_languages,
		   volunteer_dialects = excluded.volunteer_dialects,
		   dialect_other = excluded.dialect_other,
		   confidentiality_accepted_at = COALESCE(volunteers.confidentiality_accepted_at, excluded.confidentiality_accepted_at),
		   updated_at = excluded.updated_at`),
		v.UserID, v.FullName, v.Phone, v.Email, v.State, v.City, v.Languages, v.Bio,
		langsJSON, diasJSON, v.DialectOther,
		v.Status, s.timeArgPtr(v.ConfidentialityAcceptedAt), s.timeArg(v.CreatedAt), s.timeArg(v.UpdatedAt),
	)
	return err
}

func (s *Store) GetVolunteer(userID string) (*Volunteer, error) {
	row := s.db.QueryRow(s.rebind(
		`SELECT user_id, full_name, phone, email, state, city, languages, bio,
		        volunteer_languages, volunteer_dialects, dialect_other,
		        status, confidentiality_accepted_at, created_at, updated_at
		 FROM volunteers WHERE user_id = ?`),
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
			`SELECT user_id, full_name, phone, email, state, city, languages, bio,
			        volunteer_languages, volunteer_dialects, dialect_other,
			        status, confidentiality_accepted_at, created_at, updated_at
			 FROM volunteers ORDER BY created_at ASC`))
	} else {
		rows, err = s.db.Query(s.rebind(
			`SELECT user_id, full_name, phone, email, state, city, languages, bio,
			        volunteer_languages, volunteer_dialects, dialect_other,
			        status, confidentiality_accepted_at, created_at, updated_at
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
	var created, updated, confAt any
	var langsRaw, diasRaw string
	if err := row.Scan(
		&v.UserID, &v.FullName, &v.Phone, &v.Email, &v.State, &v.City, &v.Languages, &v.Bio,
		&langsRaw, &diasRaw, &v.DialectOther,
		&v.Status, &confAt, &created, &updated,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if strings.TrimSpace(v.Status) == "" {
		v.Status = VolunteerStatusPending
	}
	langs, err := decodeJSONStringSlice(langsRaw)
	if err != nil {
		return nil, err
	}
	dias, err := decodeJSONStringSlice(diasRaw)
	if err != nil {
		return nil, err
	}
	v.VolunteerLanguages = langs
	v.VolunteerDialects = dias
	ct, err := coerceTime(created)
	if err != nil {
		return nil, err
	}
	ut, err := coerceTime(updated)
	if err != nil {
		return nil, err
	}
	conf, err := coerceTimePtr(confAt)
	if err != nil {
		return nil, err
	}
	v.CreatedAt = ct
	v.UpdatedAt = ut
	v.ConfidentialityAcceptedAt = conf
	return &v, nil
}

func (s *Store) SetConfidentialityAccepted(userID string, at time.Time) error {
	res, err := s.db.Exec(s.rebind(
		`UPDATE volunteers SET confidentiality_accepted_at = ?, updated_at = ? WHERE user_id = ?`),
		s.timeArg(at), s.timeArg(time.Now().UTC()), userID,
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

func (s *Store) CreateHelpRequest(r *HelpRequest) error {
	userID := nullIfEmpty(r.UserID)
	if s.driver == driverSQLite {
		userID = r.UserID // sqlite schema uses TEXT NOT NULL DEFAULT ''
	}
	var lastErr error
	for n := shortIDMinHex; n <= shortIDMaxHex; n++ {
		r.ShortID = shortIDFromUUID(r.ID, n)
		if strings.TrimSpace(r.Stage) == "" {
			r.Stage = "received"
		}
		_, err := s.db.Exec(s.rebind(
			`INSERT INTO help_requests (id, user_id, story, phone, email, contact_name, status, stage, state, city, notes,
			   consent_age_at, consent_contact_at, consent_truth_at, submitter_role, created_at, updated_at, short_id)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			r.ID, userID, r.Story, r.Phone, r.Email, r.ContactName, r.Status, r.Stage, r.State, r.City, r.Notes,
			s.timeArgPtr(r.ConsentAgeAt), s.timeArgPtr(r.ConsentContactAt), s.timeArgPtr(r.ConsentTruthAt), r.SubmitterRole,
			s.timeArg(r.CreatedAt), s.timeArg(r.UpdatedAt), r.ShortID,
		)
		if err == nil {
			return nil
		}
		if !isUniqueViolation(err) {
			return err
		}
		lastErr = err
	}
	return fmt.Errorf("short_id collision exhausted for %s: %w", r.ID, lastErr)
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
		`SELECT id, COALESCE(user_id::text, ''), story, phone, email, contact_name, status, stage, notes, created_at, updated_at, short_id, state, city,
		        consent_age_at, consent_contact_at, consent_truth_at, submitter_role
		 FROM help_requests WHERE id::text = ? OR short_id = ?`),
		id, id,
	)
	if s.driver == driverSQLite {
		row = s.db.QueryRow(
			`SELECT id, user_id, story, phone, email, contact_name, status, stage, notes, created_at, updated_at, short_id, state, city,
			        consent_age_at, consent_contact_at, consent_truth_at, submitter_role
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

func (s *Store) UpdateHelpRequestStage(id, stage string) error {
	res, err := s.db.Exec(s.rebind(
		`UPDATE help_requests SET stage = ?, updated_at = ? WHERE id = ?`),
		stage, s.timeArg(time.Now().UTC()), id,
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
	var updated any
	if err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.Phone, &u.WeChatOpenID, &u.AuthProvider, &u.PasswordHash,
		&isVol, &u.Locale, &created, &updated,
	); err != nil {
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
	if strings.TrimSpace(u.Locale) == "" {
		u.Locale = "zh"
	}
	ct, err := coerceTime(created)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = ct
	ut, err := coerceTime(updated)
	if err != nil {
		return nil, err
	}
	u.UpdatedAt = ut
	if u.UpdatedAt.IsZero() {
		u.UpdatedAt = u.CreatedAt
	}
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

func encodeJSONStringSlice(vals []string) string {
	if vals == nil {
		vals = []string{}
	}
	b, err := json.Marshal(vals)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeJSONStringSlice(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("decode string slice: %w", err)
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}
