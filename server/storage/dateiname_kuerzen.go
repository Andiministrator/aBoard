package storage

import (
	"path/filepath"
	"unicode/utf8"
)

// MaxDateinameBytes ist die Obergrenze für einen Anhang-Dateinamen (F-3144).
// Auf dem Datenträger heißt die Datei "<attId>__<name>" (+38 Byte); die meisten
// Dateisysteme erlauben 255 Byte je Namenskomponente — 200 lässt Platz.
const MaxDateinameBytes = 200

// KuerzeDateiname kürzt name auf höchstens max Byte, nie mitten in einem
// UTF-8-Zeichen, und erhält die Endung, wenn sie kurz genug ist (F-3144).
func KuerzeDateiname(name string, max int) string {
	if len(name) <= max {
		return name
	}
	ext := filepath.Ext(name)
	// Endung nur erhalten, wenn für den Namensanfang noch Platz bleibt.
	if len(ext) > 0 && len(ext) <= 16 && len(ext) < max/2 {
		return schneideAnZeichengrenze(name[:len(name)-len(ext)], max-len(ext)) + ext
	}
	return schneideAnZeichengrenze(name, max)
}

func schneideAnZeichengrenze(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}
