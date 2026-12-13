package help

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"jiecai.com/api/internal/store"
)

const storySummaryRunes = 80

func MaskPhone(phone string) string {
	var digits strings.Builder
	for _, r := range phone {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if d == "" {
		return "***"
	}
	if len(d) <= 4 {
		return "***" + d
	}
	return "***" + d[len(d)-4:]
}

func MaskEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return ""
	}
	local, domain, ok := strings.Cut(email, "@")
	if !ok || domain == "" {
		return "***"
	}
	if local == "" {
		return "***@" + domain
	}
	first, _ := utf8.DecodeRuneInString(local)
	return string(first) + "***@" + domain
}

func MaskContactName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(name)
	return string(first) + "***"
}

func StorySummary(story string) string {
	text := strings.Join(strings.Fields(strings.TrimSpace(story)), " ")
	runes := []rune(text)
	if len(runes) <= storySummaryRunes {
		return text
	}
	return string(runes[:storySummaryRunes]) + "…"
}

func MaskHelpRequest(r *store.HelpRequest) {
	if r == nil {
		return
	}
	r.Phone = MaskPhone(r.Phone)
	r.Email = MaskEmail(r.Email)
	r.ContactName = MaskContactName(r.ContactName)
	r.Story = StorySummary(r.Story)
	r.PIIMasked = true
}

func MaskDetail(d *Detail) {
	if d == nil {
		return
	}
	MaskHelpRequest(&d.HelpRequest)
	d.Notes = []store.RequestNote{}
}
