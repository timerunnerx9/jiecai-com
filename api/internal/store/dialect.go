package store

import (
	"strconv"
	"strings"
	"time"
)

const (
	driverSQLite   = "sqlite"
	driverPostgres = "postgres"
)

func (s *Store) timeArg(t time.Time) any {
	if s.driver == driverPostgres {
		return t.UTC()
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func (s *Store) timeArgPtr(t *time.Time) any {
	if t == nil || t.IsZero() {
		if s.driver == driverSQLite {
			return ""
		}
		return nil
	}
	return s.timeArg(*t)
}

func (s *Store) rebind(query string) string {
	if s.driver != driverPostgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 8)
	n := 0
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}

func (s *Store) likeOp() string {
	if s.driver == driverPostgres {
		return "ILIKE"
	}
	return "LIKE"
}

// escapeLikePattern escapes \, %, and _ so user search input is matched
// literally when used with LIKE/ILIKE ... ESCAPE '\'.
func escapeLikePattern(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(s)
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
