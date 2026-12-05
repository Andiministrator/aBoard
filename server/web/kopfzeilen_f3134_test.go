package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// F-3134: Oberfläche (Index, Datei, SPA-Fallback) liefert nosniff und
// Referrer-Policy; statische Dateien bleiben cachebar (kein no-store).
func TestF3134_OberflaecheTraegtSchutzKopfzeilen(t *testing.T) {
	for _, pfad := range []string{"/", "/index.html", "/gibt-es-nicht/deep-link"} {
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, pfad, nil))
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options=%q", pfad, got)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "same-origin" {
			t.Errorf("%s: Referrer-Policy=%q", pfad, got)
		}
		if got := rec.Header().Get("Cache-Control"); got == "no-store" {
			t.Errorf("%s: Cache-Control no-store darf für statische Dateien nicht erzwungen werden", pfad)
		}
	}
}

// F-3134 (#1230): Die inhaltliche CSP wird durchgesetzt, in EINEM Kopf samt
// frame-ancestors (ADR-0133 §7); der Report-Only-Kopf ist entfallen.
func TestF3134_CSPWirdDurchgesetzt(t *testing.T) {
	for _, pfad := range []string{"/", "/index.html", "/gibt-es-nicht/deep-link"} {
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, pfad, nil))
		if _, da := rec.Header()["Content-Security-Policy-Report-Only"]; da {
			t.Errorf("%s: Content-Security-Policy-Report-Only darf nicht mehr gesetzt sein", pfad)
		}
		if n := len(rec.Header().Values("Content-Security-Policy")); n != 1 {
			t.Errorf("%s: %d Content-Security-Policy-Köpfe, erwartet genau 1", pfad, n)
		}
		csp := rec.Header().Get("Content-Security-Policy")
		for _, d := range []string{"default-src 'self'", "script-src 'self'", "connect-src 'self'",
			"base-uri 'none'", "form-action 'self'", "img-src 'self' data: blob:",
			"style-src 'self' 'unsafe-inline'", "frame-ancestors 'self'"} {
			if !strings.Contains(csp, d) {
				t.Errorf("%s: CSP fehlt %q (ist: %q)", pfad, d, csp)
			}
		}
	}
}

// Grundlage der Richtlinie ohne Hash: Die ausgelieferte index.html darf kein
// ausführbares Inline-Skript tragen. Kommt eines hinzu (Build-Änderung), würde
// script-src 'self' es melden — dann muss die Richtlinie einen Hash bekommen.
func TestF3134_IndexHatKeinInlineSkript(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	re := regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	for _, m := range re.FindAllStringSubmatch(rec.Body.String(), -1) {
		attr := m[1]
		if strings.Contains(attr, "src=") || strings.Contains(attr, `type="application/json"`) {
			continue
		}
		t.Errorf("Inline-Skript in index.html: <script%s> — script-src 'self' würde es melden", attr)
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), " onclick=") {
		t.Error("Inline-Ereignisattribut in index.html")
	}
}
