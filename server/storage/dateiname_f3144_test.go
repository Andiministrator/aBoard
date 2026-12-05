package storage

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestF3144_KuerzeDateiname(t *testing.T) {
	kurz := "bericht.pdf"
	if got := KuerzeDateiname(kurz, MaxDateinameBytes); got != kurz {
		t.Fatalf("kurzer Name verändert: %q", got)
	}
	lang := strings.Repeat("€", 100) + ".txt" // 300 Byte (3 Byte je Zeichen)
	got := KuerzeDateiname(lang, MaxDateinameBytes)
	if len(got) > MaxDateinameBytes || !utf8.ValidString(got) || !strings.HasSuffix(got, ".txt") {
		t.Fatalf("falsch gekürzt: len=%d gültig=%v ende=%q", len(got), utf8.ValidString(got), got[len(got)-5:])
	}
	// Absurd lange Endung wird nicht geschont, Grenze gilt trotzdem.
	if g := KuerzeDateiname("a."+strings.Repeat("x", 400), MaxDateinameBytes); len(g) > MaxDateinameBytes {
		t.Fatalf("len=%d", len(g))
	}
}

func TestF3144_Save_LangerDateinameFuehrtNichtZu500(t *testing.T) {
	s := NewAttachmentStore(t.TempDir())
	name := strings.Repeat("ö", 200) + ".png" // 404 Byte
	if err := s.Save("b1", "c1", "a1", name, strings.NewReader("x")); err != nil {
		t.Fatalf("Save mit langem Namen: %v", err)
	}
}
