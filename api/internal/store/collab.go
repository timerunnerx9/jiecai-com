package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type RequestNote struct {
	ID              string    `json:"id"`
	HelpRequestID   string    `json:"helpRequestId"`
	VolunteerUserID string    `json:"volunteerUserId"`
	VolunteerName   string    `json:"volunteerName"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"createdAt"`
}

type Participant struct {
	UserID   string    `json:"userId"`
	FullName string    `json:"fullName"`
	JoinedAt time.Time `json:"joinedAt"`
}

type HelpListFilter struct {
	Query    string
	Status   string
	State    string
	UserID   string // when set, only requests owned by this user
	Sort     string // newest | oldest | status
	Page     int
	PageSize int
}

type HelpListResult struct {
	Items []HelpRequest `json:"items"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Pages int           `json:"pages"`
}

type VolunteerStats struct {
	JoinedCount   int `json:"joinedCount"`
	ActiveCount   int `json:"activeCount"`
	ResolvedCount int `json:"resolvedCount"`
	NotesCount    int `json:"notesCount"`
}

func (s *Store) BackfillShortIDs() error {
	q := `SELECT id FROM help_requests WHERE short_id = '' OR short_id IS NULL`
	if s.driver == driverPostgres {
		q = `SELECT id::text FROM help_requests WHERE short_id = '' OR short_id IS NULL`
	}
	rows, err := s.db.Query(q)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		var lastErr error
		for n := shortIDMinHex; n <= shortIDMaxHex; n++ {
			short := shortIDFromUUID(id, n)
			_, err := s.db.Exec(s.rebind(`UPDATE help_requests SET short_id = ? WHERE id = ?`), short, id)
			if err == nil {
				lastErr = nil
				break
			}
			if !isUniqueViolation(err) {
				return err
			}
			lastErr = err
		}
		if lastErr != nil {
			return fmt.Errorf("backfill short_id for %s: %w", id, lastErr)
		}
	}
	return nil
}

const (
	shortIDMinHex = 6
	shortIDMaxHex = 8
)

// ShortIDFromUUID returns JC- plus the first 6 hex digits of id (uppercase).
func ShortIDFromUUID(id string) string {
	return shortIDFromUUID(id, shortIDMinHex)
}

func shortIDFromUUID(id string, hexLen int) string {
	clean := strings.ReplaceAll(id, "-", "")
	if hexLen < 1 {
		hexLen = shortIDMinHex
	}
	if len(clean) < hexLen {
		return "JC-" + strings.ToUpper(clean)
	}
	return "JC-" + strings.ToUpper(clean[:hexLen])
}

func (s *Store) CreateRequestNote(n *RequestNote) error {
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO request_notes (id, help_request_id, volunteer_user_id, volunteer_name, body, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`),
		n.ID, n.HelpRequestID, n.VolunteerUserID, n.VolunteerName, n.Body, s.timeArg(n.CreatedAt),
	)
	return err
}

func (s *Store) ListRequestNotes(helpRequestID string) ([]RequestNote, error) {
	rows, err := s.db.Query(s.rebind(
		`SELECT id, help_request_id, volunteer_user_id, volunteer_name, body, created_at
		 FROM request_notes WHERE help_request_id = ? ORDER BY created_at ASC`),
		helpRequestID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RequestNote
	for rows.Next() {
		var n RequestNote
		var created any
		if err := rows.Scan(&n.ID, &n.HelpRequestID, &n.VolunteerUserID, &n.VolunteerName, &n.Body, &created); err != nil {
			return nil, err
		}
		t, err := coerceTime(created)
		if err != nil {
			return nil, err
		}
		n.CreatedAt = t
		out = append(out, n)
	}
	if out == nil {
		out = []RequestNote{}
	}
	return out, rows.Err()
}

func (s *Store) AddParticipant(helpRequestID, userID, fullName string) error {
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO request_participants (help_request_id, volunteer_user_id, full_name, joined_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(help_request_id, volunteer_user_id) DO UPDATE SET full_name = excluded.full_name`),
		helpRequestID, userID, fullName, s.timeArg(time.Now().UTC()),
	)
	return err
}

func (s *Store) ListParticipants(helpRequestID string) ([]Participant, error) {
	rows, err := s.db.Query(s.rebind(
		`SELECT volunteer_user_id, full_name, joined_at FROM request_participants
		 WHERE help_request_id = ? ORDER BY joined_at ASC`),
		helpRequestID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Participant
	for rows.Next() {
		var p Participant
		var joined any
		if err := rows.Scan(&p.UserID, &p.FullName, &joined); err != nil {
			return nil, err
		}
		t, err := coerceTime(joined)
		if err != nil {
			return nil, err
		}
		p.JoinedAt = t
		out = append(out, p)
	}
	if out == nil {
		out = []Participant{}
	}
	return out, rows.Err()
}

func (s *Store) IsParticipant(helpRequestID, userID string) (bool, error) {
	var n int
	err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM request_participants
		 WHERE help_request_id = ? AND volunteer_user_id = ?`),
		helpRequestID, userID,
	).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) CreateStageEvent(e *StageEvent) error {
	var changedBy any
	if strings.TrimSpace(e.ChangedByUserID) == "" {
		changedBy = nil
		if s.driver == driverSQLite {
			changedBy = ""
		}
	} else {
		changedBy = e.ChangedByUserID
	}
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO help_request_stage_events
		 (id, help_request_id, from_stage, to_stage, changed_by_user_id, changed_by_name, note, police_report_number, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		e.ID, e.HelpRequestID, e.FromStage, e.ToStage, changedBy, e.ChangedByName,
		e.Note, e.PoliceReportNumber, s.timeArg(e.CreatedAt),
	)
	return err
}

func (s *Store) ListStageEvents(helpRequestID string) ([]StageEvent, error) {
	idExpr := "id"
	helpExpr := "help_request_id"
	userExpr := "COALESCE(changed_by_user_id, '')"
	if s.driver == driverPostgres {
		idExpr = "id::text"
		helpExpr = "help_request_id::text"
		userExpr = "COALESCE(changed_by_user_id::text, '')"
	}
	q := fmt.Sprintf(
		`SELECT %s, %s, from_stage, to_stage, %s, changed_by_name, note, police_report_number, created_at
		 FROM help_request_stage_events
		 WHERE help_request_id = ? ORDER BY created_at ASC`,
		idExpr, helpExpr, userExpr,
	)
	rows, err := s.db.Query(s.rebind(q), helpRequestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StageEvent
	for rows.Next() {
		var e StageEvent
		var created any
		if err := rows.Scan(
			&e.ID, &e.HelpRequestID, &e.FromStage, &e.ToStage,
			&e.ChangedByUserID, &e.ChangedByName, &e.Note, &e.PoliceReportNumber, &created,
		); err != nil {
			return nil, err
		}
		t, err := coerceTime(created)
		if err != nil {
			return nil, err
		}
		e.CreatedAt = t
		out = append(out, e)
	}
	if out == nil {
		out = []StageEvent{}
	}
	return out, rows.Err()
}

func (s *Store) ListStageEventsForRequests(ids []string) (map[string][]StageEvent, error) {
	out := make(map[string][]StageEvent, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	for _, id := range ids {
		events, err := s.ListStageEvents(id)
		if err != nil {
			return nil, err
		}
		out[id] = events
	}
	return out, nil
}

func (s *Store) QueryHelpRequests(f HelpListFilter) (*HelpListResult, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 50 {
		f.PageSize = 10
	}

	like := s.likeOp()
	where := []string{"1=1"}
	args := []any{}
	if q := strings.TrimSpace(f.Query); q != "" {
		where = append(where, fmt.Sprintf(
			`(story %s ? ESCAPE '\' OR phone %s ? ESCAPE '\' OR email %s ? ESCAPE '\' OR contact_name %s ? ESCAPE '\' OR short_id %s ? ESCAPE '\' OR CAST(id AS TEXT) %s ? ESCAPE '\' OR state %s ? ESCAPE '\' OR city %s ? ESCAPE '\')`,
			like, like, like, like, like, like, like, like,
		))
		pat := "%" + escapeLikePattern(q) + "%"
		args = append(args, pat, pat, pat, pat, pat, pat, pat, pat)
	}
	if st := strings.TrimSpace(f.Status); st != "" && st != "all" {
		where = append(where, `status = ?`)
		args = append(args, st)
	}
	if state := strings.ToUpper(strings.TrimSpace(f.State)); state != "" && state != "ALL" {
		where = append(where, `state = ?`)
		args = append(args, state)
	}
	if uid := strings.TrimSpace(f.UserID); uid != "" {
		where = append(where, `user_id = ?`)
		args = append(args, uid)
	}
	whereSQL := strings.Join(where, " AND ")

	order := `created_at DESC`
	switch f.Sort {
	case "oldest":
		order = `created_at ASC`
	case "status":
		order = `status ASC, created_at DESC`
	case "newest", "":
		order = `created_at DESC`
	}

	var total int
	countArgs := append([]any{}, args...)
	if err := s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM help_requests WHERE `+whereSQL), countArgs...).Scan(&total); err != nil {
		return nil, err
	}

	pages := total / f.PageSize
	if total%f.PageSize != 0 {
		pages++
	}
	if pages == 0 {
		pages = 1
	}
	if f.Page > pages {
		f.Page = pages
	}
	offset := (f.Page - 1) * f.PageSize

	idExpr := "id"
	userExpr := "user_id"
	if s.driver == driverPostgres {
		idExpr = "id::text"
		userExpr = "COALESCE(user_id::text, '')"
	}

	query := fmt.Sprintf(
		`SELECT %s, %s, story, phone, email, contact_name, status, stage, notes, created_at, updated_at, short_id, state, city,
		        consent_age_at, consent_contact_at, consent_truth_at, submitter_role
		 FROM help_requests WHERE %s ORDER BY %s LIMIT ? OFFSET ?`,
		idExpr, userExpr, whereSQL, order,
	)
	args = append(args, f.PageSize, offset)
	rows, err := s.db.Query(s.rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HelpRequest
	for rows.Next() {
		r, err := scanHelpRequest(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *r)
	}
	if items == nil {
		items = []HelpRequest{}
	}
	return &HelpListResult{Items: items, Total: total, Page: f.Page, Pages: pages}, rows.Err()
}

func (s *Store) GetVolunteerStats(userID string) (*VolunteerStats, error) {
	stats := &VolunteerStats{}
	if err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM request_participants WHERE volunteer_user_id = ?`),
		userID,
	).Scan(&stats.JoinedCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM request_participants p
		 JOIN help_requests h ON h.id = p.help_request_id
		 WHERE p.volunteer_user_id = ? AND h.status != 'resolved'`),
		userID,
	).Scan(&stats.ActiveCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM request_participants p
		 JOIN help_requests h ON h.id = p.help_request_id
		 WHERE p.volunteer_user_id = ? AND h.status = 'resolved'`),
		userID,
	).Scan(&stats.ResolvedCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM request_notes WHERE volunteer_user_id = ?`),
		userID,
	).Scan(&stats.NotesCount); err != nil {
		return nil, err
	}
	return stats, nil
}

func scanHelpRequest(row scanner) (*HelpRequest, error) {
	var r HelpRequest
	var created, updated, consentAge, consentContact, consentTruth any
	if err := row.Scan(
		&r.ID, &r.UserID, &r.Story, &r.Phone, &r.Email, &r.ContactName, &r.Status, &r.Stage, &r.Notes,
		&created, &updated, &r.ShortID, &r.State, &r.City,
		&consentAge, &consentContact, &consentTruth, &r.SubmitterRole,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if strings.TrimSpace(r.Stage) == "" {
		r.Stage = "received"
	}
	ct, err := coerceTime(created)
	if err != nil {
		return nil, err
	}
	ut, err := coerceTime(updated)
	if err != nil {
		return nil, err
	}
	r.CreatedAt = ct
	r.UpdatedAt = ut
	if r.ConsentAgeAt, err = coerceTimePtr(consentAge); err != nil {
		return nil, err
	}
	if r.ConsentContactAt, err = coerceTimePtr(consentContact); err != nil {
		return nil, err
	}
	if r.ConsentTruthAt, err = coerceTimePtr(consentTruth); err != nil {
		return nil, err
	}
	return &r, nil
}

func coerceTimePtr(v any) (*time.Time, error) {
	t, err := coerceTime(v)
	if err != nil {
		return nil, err
	}
	if t.IsZero() {
		return nil, nil
	}
	return &t, nil
}

func coerceTime(v any) (time.Time, error) {
	switch t := v.(type) {
	case time.Time:
		return t, nil
	case string:
		if strings.TrimSpace(t) == "" {
			return time.Time{}, nil
		}
		return parseTime(t)
	case []byte:
		if len(t) == 0 || strings.TrimSpace(string(t)) == "" {
			return time.Time{}, nil
		}
		return parseTime(string(t))
	case nil:
		return time.Time{}, nil
	default:
		return time.Time{}, fmt.Errorf("unsupported time type %T", v)
	}
}
