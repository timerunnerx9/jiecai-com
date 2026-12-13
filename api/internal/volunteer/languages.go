package volunteer

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const DialectOtherMaxLen = 40

var (
	ErrLanguagesRequired = errors.New("at least one language required")
	ErrLanguageInvalid   = errors.New("invalid language")
	ErrDialectsRequired  = errors.New("dialect required when Chinese selected")
	ErrDialectInvalid    = errors.New("invalid dialect")
	ErrDialectOtherRequired = errors.New("dialect other text required")
	ErrDialectOtherLength   = errors.New("dialect other too long")
)

// Allowed language codes.
const (
	LangZH = "zh"
	LangEN = "en"
)

// Allowed dialect codes (only when zh is selected).
const (
	DialectMandarin     = "mandarin"
	DialectCantonese    = "cantonese"
	DialectTaishanese   = "taishanese"
	DialectHokkien      = "hokkien"
	DialectShanghainese = "shanghainese"
	DialectHakka        = "hakka"
	DialectTeochew      = "teochew"
	DialectOther        = "other"
)

var allowedLanguages = map[string]struct{}{
	LangZH: {},
	LangEN: {},
}

var allowedDialects = map[string]struct{}{
	DialectMandarin:     {},
	DialectCantonese:    {},
	DialectTaishanese:   {},
	DialectHokkien:      {},
	DialectShanghainese: {},
	DialectHakka:        {},
	DialectTeochew:      {},
	DialectOther:        {},
}

var languageLabels = map[string]string{
	LangZH: "中文/Chinese",
	LangEN: "英语/English",
}

var dialectLabels = map[string]string{
	DialectMandarin:     "普通话 Mandarin",
	DialectCantonese:    "粤语 Cantonese",
	DialectTaishanese:   "台山话 Taishanese",
	DialectHokkien:      "闽南语 Hokkien/Minnan",
	DialectShanghainese: "上海话 Shanghainese",
	DialectHakka:        "客家话 Hakka",
	DialectTeochew:      "潮汕话 Teochew",
	DialectOther:        "其他 Other",
}

type LanguageFields struct {
	Languages   []string
	Dialects    []string
	DialectOther string
}

func normalizeUnique(values []string, allowed map[string]struct{}) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" {
			continue
		}
		if _, ok := allowed[code]; !ok {
			return nil, ErrLanguageInvalid
		}
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out, nil
}

func normalizeDialects(values []string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" {
			continue
		}
		if _, ok := allowedDialects[code]; !ok {
			return nil, ErrDialectInvalid
		}
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out, nil
}

// ValidateAndNormalizeLanguages checks allowed lists and returns cleaned fields.
// At least one language is required. Dialects are required iff zh is selected;
// dialect_other (max 40, trimmed) is required iff "other" dialect is selected.
// When zh is not selected, dialects and dialect_other are cleared.
func ValidateAndNormalizeLanguages(languages, dialects []string, dialectOther string) (LanguageFields, error) {
	langs, err := normalizeUnique(languages, allowedLanguages)
	if err != nil {
		if errors.Is(err, ErrLanguageInvalid) {
			return LanguageFields{}, ErrLanguageInvalid
		}
		return LanguageFields{}, err
	}
	if len(langs) == 0 {
		return LanguageFields{}, ErrLanguagesRequired
	}

	hasZH := false
	for _, l := range langs {
		if l == LangZH {
			hasZH = true
			break
		}
	}

	other := strings.TrimSpace(dialectOther)
	if utf8.RuneCountInString(other) > DialectOtherMaxLen {
		return LanguageFields{}, ErrDialectOtherLength
	}

	if !hasZH {
		return LanguageFields{
			Languages:    langs,
			Dialects:     nil,
			DialectOther: "",
		}, nil
	}

	dias, err := normalizeDialects(dialects)
	if err != nil {
		return LanguageFields{}, err
	}
	if len(dias) == 0 {
		return LanguageFields{}, ErrDialectsRequired
	}

	hasOther := false
	for _, d := range dias {
		if d == DialectOther {
			hasOther = true
			break
		}
	}
	if hasOther {
		if other == "" {
			return LanguageFields{}, ErrDialectOtherRequired
		}
	} else {
		other = ""
	}

	return LanguageFields{
		Languages:    langs,
		Dialects:     dias,
		DialectOther: other,
	}, nil
}

// FormatLanguagesDisplay builds the legacy free-text languages summary for UI/admin.
func FormatLanguagesDisplay(f LanguageFields) string {
	parts := make([]string, 0, len(f.Languages))
	for _, code := range f.Languages {
		label := languageLabels[code]
		if label == "" {
			label = code
		}
		if code == LangZH && len(f.Dialects) > 0 {
			dias := make([]string, 0, len(f.Dialects))
			for _, d := range f.Dialects {
				if d == DialectOther && f.DialectOther != "" {
					dias = append(dias, dialectLabels[d]+": "+f.DialectOther)
					continue
				}
				if dl := dialectLabels[d]; dl != "" {
					dias = append(dias, dl)
				} else {
					dias = append(dias, d)
				}
			}
			label = label + " (" + strings.Join(dias, ", ") + ")"
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, "; ")
}

func ContainsLanguage(languages []string, code string) bool {
	for _, l := range languages {
		if l == code {
			return true
		}
	}
	return false
}
