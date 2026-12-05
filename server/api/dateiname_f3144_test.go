package api

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// F-3144: Upload-Dateiname höchstens 200 Byte, an UTF-8-Grenze, Endung bleibt.
func TestF3144_AttachmentSafeFilename_Kuerzt(t *testing.T) {
	name := strings.Repeat("ß", 300) + ".docx"
	got := attachmentSafeFilename(name)
	if len(got) > 200 || !utf8.ValidString(got) || !strings.HasSuffix(got, ".docx") {
		t.Fatalf("len=%d gültig=%v ende=%q", len(got), utf8.ValidString(got), got[len(got)-6:])
	}
	if attachmentSafeFilename("a/b\\c.txt") != "abc.txt" {
		t.Fatal("Separatoren nicht entfernt")
	}
}
