package mail

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// F-3144: Der Mail-Weg kürzte mit out[:200] mitten im UTF-8-Zeichen.
func TestF3144_SanitizeAttachmentFilename_KuerztAnZeichengrenzeMitEndung(t *testing.T) {
	name := strings.Repeat("ä", 150) + ".pdf" // 300 Byte + Endung
	out := sanitizeAttachmentFilename(name)
	if len(out) > 200 {
		t.Fatalf("len=%d > 200", len(out))
	}
	if !utf8.ValidString(out) {
		t.Fatalf("ungültiges UTF-8 nach dem Kürzen: %q", out)
	}
	if !strings.HasSuffix(out, ".pdf") {
		t.Fatalf("Endung verloren: %q", out[len(out)-10:])
	}
}
