package mail

// F-3183 (#1249): Der SMTP-Abhilfetext (F-3164) empfahl „smtp.starttls=false
// setzen“ als gleichwertige Abhilfe und schloss mit dem IMAP-Satz
// „unverschlüsselt nur zu einem Mailserver auf demselben Rechner (localhost)“.
// Bei SMTP hilft starttls=false nur zu localhost: Versand gibt es nur mit
// Anmeldung (ADR-0091 §8), und die verweigert Gos smtp.PlainAuth ohne
// Verschlüsselung zu jedem Rechner außer localhost/127.0.0.1/::1. Der neue
// Text nennt STARTTLS als Abhilfe und starttls=false nur mit dieser Grenze.
//
// GEGENPROBE: TestF3183_SMTP_TextOhneImapSatz ist gegen 896900ff rot
// (localhost-Schlusssatz und „oder smtp.starttls=false setzen“ im SMTP-Text).
// TestF3183_SMTP_StarttlsAusBelegt belegt die Aussage des neuen Textes am
// Verhalten und ist auf beiden Ständen grün (er prüft keinen Code dieses
// Fixes, sondern dass der Text stimmt).

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestF3183_SMTP_TextOhneImapSatz(t *testing.T) {
	for _, proto := range []string{"mail", "mail-test"} {
		text := errKeinSTARTTLS(proto, "mail.example.org").Error()
		if strings.Contains(text, "unverschlüsselt nur zu einem Mailserver auf demselben Rechner") {
			t.Errorf("%s: IMAP-Schlusssatz im SMTP-Text: %s", proto, text)
		}
		if strings.Contains(text, "oder smtp.starttls=false setzen") {
			t.Errorf("%s: starttls=false als gleichwertige Abhilfe empfohlen: %s", proto, text)
		}
		for _, muss := range []string{"STARTTLS am Mailserver aktivieren", "smtp.starttls=false hilft nur bei einem Mailserver auf demselben Rechner (localhost)", "verweigert"} {
			if !strings.Contains(text, muss) {
				t.Errorf("%s: %q fehlt: %s", proto, muss, text)
			}
		}
	}
	// IMAP behält den localhost-Satz (Loopback ist dort von der Pflicht ausgenommen).
	imap := errKeinSTARTTLS("imap", "mail.example.org").Error()
	if !strings.Contains(imap, "unverschlüsselt nur zu einem Mailserver auf demselben Rechner (localhost)") {
		t.Errorf("IMAP-Text ohne localhost-Satz: %s", imap)
	}
}

// smtpAttrappeAuf startet eine SMTP-Attrappe ohne STARTTLS an adresse.
func smtpAttrappeAuf(t *testing.T, adresse string) (string, int, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	ln, err := net.Listen("tcp", adresse+":0")
	if err != nil {
		t.Skipf("Listen auf %s nicht möglich: %v", adresse, err)
	}
	var auths, mails atomic.Int32
	var inData atomic.Bool
	h, p := attrappeAuf(t, ln, "220 attrappe ESMTP\r\n", func(z string, w func(string)) {
		u := strings.ToUpper(z)
		if inData.Load() {
			if z == "." {
				inData.Store(false)
				mails.Add(1)
				w("250 angenommen\r\n")
			}
			return
		}
		switch {
		case u == "DATA":
			inData.Store(true)
			w("354 los\r\n")
		case strings.HasPrefix(u, "EHLO"), strings.HasPrefix(u, "HELO"):
			w("250-attrappe\r\n250 AUTH PLAIN\r\n")
		case strings.HasPrefix(u, "AUTH"):
			auths.Add(1)
			w("235 ok\r\n")
		case strings.HasPrefix(u, "QUIT"):
			w("221 tschuess\r\n")
		default:
			w("250 ok\r\n")
		}
	})
	return h, p, &auths, &mails
}

// Belegt die Aussagen des SMTP-Textes bei smtp.starttls=false.
func TestF3183_SMTP_StarttlsAusBelegt(t *testing.T) {
	msg := Message{To: []string{"b@example.org"}, Subject: "s", BodyText: "b"}

	// 1) Mit Anmeldedaten zu einem anderen Rechner: Anmeldung verweigert,
	//    kein AUTH auf der Leitung, keine Mail. 127.0.0.2 ist für Gos
	//    PlainAuth kein localhost.
	h, p, auths, mails := smtpAttrappeAuf(t, "127.0.0.2")
	cfg := Config{Host: h, Port: p, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: false, Timeout: 2 * time.Second}
	err := SendMailContext(context.Background(), cfg, msg)
	if err == nil || !errors.Is(err, ErrAuthFailed) || !strings.Contains(err.Error(), "unencrypted connection") {
		t.Errorf("Anmeldung ohne Verschlüsselung zu %s nicht verweigert: %v", h, err)
	}
	if auths.Load() != 0 || mails.Load() != 0 {
		t.Errorf("AUTH=%d, Mails=%d — erwartet 0/0", auths.Load(), mails.Load())
	}

	// 2) Ohne Anmeldedaten gibt es keinen Versand (ADR-0091 §8) — ein
	//    „Mailserver ohne Anmeldung“ ist also keine Ausweichmöglichkeit.
	h2, p2, auths2, mails2 := smtpAttrappeAuf(t, "127.0.0.2")
	cfg2 := Config{Host: h2, Port: p2, From: "a@example.org", STARTTLS: false, Timeout: 2 * time.Second}
	if err := SendMailContext(context.Background(), cfg2, msg); err == nil {
		t.Errorf("Versand ohne Anmeldung ging durch")
	}
	if auths2.Load() != 0 || mails2.Load() != 0 {
		t.Errorf("ohne Anmeldung: AUTH=%d, Mails=%d — erwartet 0/0", auths2.Load(), mails2.Load())
	}

	// 3) Mit Anmeldedaten zu localhost (127.0.0.1): Anmeldung und Versand gehen.
	h3, p3, auths3, mails3 := smtpAttrappeAuf(t, "127.0.0.1")
	cfg3 := Config{Host: h3, Port: p3, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: false, Timeout: 2 * time.Second}
	if err := SendMailContext(context.Background(), cfg3, msg); err != nil {
		t.Errorf("localhost mit Anmeldung: %v", err)
	}
	if auths3.Load() != 1 || mails3.Load() != 1 {
		t.Errorf("localhost: AUTH=%d, Mails=%d — erwartet 1/1", auths3.Load(), mails3.Load())
	}
}

// F-3189: STARTTLS gewünscht, Server bietet es nicht an, Ziel 127.0.0.2 (Loopback,
// aber für Gos PlainAuth kein localhost): Die TLS-Pflicht greift mit dem
// Abhilfetext — nicht erst die Anmeldung mit „unencrypted connection“.
func TestF3189_Loopback127002_TlsPflichtMitAbhilfetext(t *testing.T) {
	h, p, auths, mails := smtpAttrappeAuf(t, "127.0.0.2")
	cfg := Config{Host: h, Port: p, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second}
	err := SendMailContext(context.Background(), cfg, Message{To: []string{"b@example.org"}, Subject: "s", BodyText: "b"})
	if err == nil || !strings.Contains(err.Error(), "Abhilfe") || strings.Contains(err.Error(), "unencrypted connection") {
		t.Fatalf("erwartet TLS-Pflicht mit Abhilfetext, war: %v", err)
	}
	if auths.Load() != 0 || mails.Load() != 0 {
		t.Errorf("AUTH=%d, Mails=%d — erwartet 0/0", auths.Load(), mails.Load())
	}
}
