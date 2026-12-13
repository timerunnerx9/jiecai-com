package store

import (
	"time"
)

type FeatureRequest struct {
	ID         string    `json:"id"`
	Body       string    `json:"body"`
	AuthorName string    `json:"authorName,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (s *Store) CreateFeatureRequest(f *FeatureRequest) error {
	_, err := s.db.Exec(s.rebind(
		`INSERT INTO feature_requests (id, body, author_name, created_at) VALUES (?, ?, ?, ?)`),
		f.ID, f.Body, f.AuthorName, s.timeArg(f.CreatedAt),
	)
	return err
}

func (s *Store) ListFeatureRequests() ([]FeatureRequest, error) {
	idExpr := "id"
	if s.driver == driverPostgres {
		idExpr = "id::text"
	}
	rows, err := s.db.Query(
		`SELECT ` + idExpr + `, body, author_name, created_at FROM feature_requests ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []FeatureRequest
	for rows.Next() {
		var f FeatureRequest
		var created any
		if err := rows.Scan(&f.ID, &f.Body, &f.AuthorName, &created); err != nil {
			return nil, err
		}
		t, err := coerceTime(created)
		if err != nil {
			return nil, err
		}
		f.CreatedAt = t
		out = append(out, f)
	}
	if out == nil {
		out = []FeatureRequest{}
	}
	return out, rows.Err()
}
