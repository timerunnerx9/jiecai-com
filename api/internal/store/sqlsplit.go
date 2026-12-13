package store

import "strings"

// splitSQL splits a migration file into single statements. pgx's default
// exec mode prepares each query, and Postgres rejects more than one command
// in a prepared statement. Line comments, block comments, and quoted strings
// are preserved. Dollar-quoting is not supported; the embedded migrations
// do not use it.
func splitSQL(sql string) []string {
	var stmts []string
	var b strings.Builder
	inSingle := false
	inDouble := false
	inLine := false
	inBlock := false

	flush := func() {
		stmt := strings.TrimSpace(b.String())
		b.Reset()
		if stmt == "" || onlyComments(stmt) {
			return
		}
		stmts = append(stmts, stmt)
	}

	for i := 0; i < len(sql); i++ {
		c := sql[i]
		var next byte
		if i+1 < len(sql) {
			next = sql[i+1]
		}

		switch {
		case inLine:
			b.WriteByte(c)
			if c == '\n' {
				inLine = false
			}
		case inBlock:
			b.WriteByte(c)
			if c == '*' && next == '/' {
				b.WriteByte(next)
				i++
				inBlock = false
			}
		case inSingle:
			b.WriteByte(c)
			if c == '\'' {
				if next == '\'' {
					b.WriteByte(next)
					i++
					continue
				}
				inSingle = false
			}
		case inDouble:
			b.WriteByte(c)
			if c == '"' {
				if next == '"' {
					b.WriteByte(next)
					i++
					continue
				}
				inDouble = false
			}
		case c == '-' && next == '-':
			inLine = true
			b.WriteByte(c)
		case c == '/' && next == '*':
			inBlock = true
			b.WriteByte(c)
		case c == '\'':
			inSingle = true
			b.WriteByte(c)
		case c == '"':
			inDouble = true
			b.WriteByte(c)
		case c == ';':
			flush()
		default:
			b.WriteByte(c)
		}
	}
	flush()
	return stmts
}

func onlyComments(stmt string) bool {
	s := stmt
	for {
		s = strings.TrimSpace(s)
		if s == "" {
			return true
		}
		if strings.HasPrefix(s, "--") {
			i := strings.IndexByte(s, '\n')
			if i < 0 {
				return true
			}
			s = s[i+1:]
			continue
		}
		if strings.HasPrefix(s, "/*") {
			end := strings.Index(s, "*/")
			if end < 0 {
				return true
			}
			s = s[end+2:]
			continue
		}
		return false
	}
}
