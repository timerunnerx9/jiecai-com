package store

import (
	"time"
)

type PIIAccessLog struct {
	ID              string
	VolunteerUserID string
	HelpRequestID   string
	Action          string
	CreatedAt       time.Time
}

func (s *Store) CreatePIIAccessLog(e *PIIAccessLog) error {
	if e.Action == "" {
		e.Action = "view"
	}
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO pii_access_log (id, volunteer_user_id, help_request_id, action, created_at)
		 VALUES (?, ?, ?, ?, ?)`),
		e.ID, e.VolunteerUserID, e.HelpRequestID, e.Action, s.timeArg(e.CreatedAt),
	)
	return err
}

func (s *Store) CountPIIAccessLogs(helpRequestID, volunteerUserID string) (int, error) {
	var n int
	err := s.db.QueryRow(s.rebind(
		`SELECT COUNT(*) FROM pii_access_log WHERE help_request_id = ? AND volunteer_user_id = ?`),
		helpRequestID, volunteerUserID,
	).Scan(&n)
	return n, err
}

func (s *Store) ListJoinedRequestIDs(volunteerUserID string, requestIDs []string) (map[string]bool, error) {
	out := make(map[string]bool, len(requestIDs))
	if volunteerUserID == "" || len(requestIDs) == 0 {
		return out, nil
	}
	for _, id := range requestIDs {
		ok, err := s.IsParticipant(id, volunteerUserID)
		if err != nil {
			return nil, err
		}
		if ok {
			out[id] = true
		}
	}
	return out, nil
}
