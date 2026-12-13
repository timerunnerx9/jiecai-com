package volunteer

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateLanguagesOK(t *testing.T) {
	f, err := ValidateAndNormalizeLanguages(
		[]string{"zh", "en", "ZH"},
		[]string{"mandarin", "cantonese", "other"},
		"  吴语  ",
	)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(f.Languages) != 2 || f.Languages[0] != "zh" || f.Languages[1] != "en" {
		t.Fatalf("languages: %#v", f.Languages)
	}
	if len(f.Dialects) != 3 {
		t.Fatalf("dialects: %#v", f.Dialects)
	}
	if f.DialectOther != "吴语" {
		t.Fatalf("other: %q", f.DialectOther)
	}
	display := FormatLanguagesDisplay(f)
	if !strings.Contains(display, "中文/Chinese") || !strings.Contains(display, "英语/English") {
		t.Fatalf("display: %q", display)
	}
}

func TestValidateLanguagesEnglishOnlyClearsDialects(t *testing.T) {
	f, err := ValidateAndNormalizeLanguages([]string{"en"}, []string{"mandarin"}, "x")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(f.Dialects) != 0 || f.DialectOther != "" {
		t.Fatalf("expected cleared dialects, got %#v", f)
	}
}

func TestValidateLanguagesErrors(t *testing.T) {
	cases := []struct {
		name     string
		langs    []string
		dias     []string
		other    string
		wantErr  error
	}{
		{"empty", nil, nil, "", ErrLanguagesRequired},
		{"bad lang", []string{"fr"}, nil, "", ErrLanguageInvalid},
		{"zh no dialect", []string{"zh"}, nil, "", ErrDialectsRequired},
		{"bad dialect", []string{"zh"}, []string{"swahili"}, "", ErrDialectInvalid},
		{"other missing text", []string{"zh"}, []string{"other"}, "", ErrDialectOtherRequired},
		{"other too long", []string{"zh"}, []string{"other"}, strings.Repeat("字", 41), ErrDialectOtherLength},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateAndNormalizeLanguages(tc.langs, tc.dias, tc.other)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v want %v", err, tc.wantErr)
			}
		})
	}
}
