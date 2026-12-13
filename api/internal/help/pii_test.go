package help

import (
	"strings"
	"testing"
)

func TestMaskPhoneAndEmail(t *testing.T) {
	if got := MaskPhone("+1 (555) 000-1234"); got != "***1234" {
		t.Fatalf("phone = %q", got)
	}
	if got := MaskEmail("alex@example.com"); got != "a***@example.com" {
		t.Fatalf("email = %q", got)
	}
	if got := MaskContactName("张三"); got != "张***" {
		t.Fatalf("name = %q", got)
	}
	sum := StorySummary(strings.Repeat("事", 90))
	if !strings.HasSuffix(sum, "…") || len([]rune(sum)) != 81 {
		t.Fatalf("summary = %q runes=%d", sum, len([]rune(sum)))
	}
}
