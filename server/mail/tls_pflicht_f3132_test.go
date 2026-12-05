package mail

// F-3132: Ohne STARTTLS (und ohne TLS) darf weder IMAP noch SMTP Zugangsdaten
// im Klartext übertragen — außer das Ziel ist Loopback. Die Attrappen-Server
// hören auf 127.0.0.1; für den "fremdes Ziel"-Fall wird die Loopback-Prüfung
// per istLoopbackFn auf "nein" gestellt (Laufzeitfunktion nachgebaut statt
// ein echtes Nicht-Loopback-Ziel zu brauchen).

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// attrappe startet einen TCP-Server, der pro Verbindung handler(zeile, schreibe)
// je gelesener Zeile aufruft; greeting wird zuerst gesendet.
func attrappe(t *testing.T, greeting string, handler func(zeile string, schreibe func(string))) (host string, port int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	return attrappeAuf(t, ln, greeting, handler)
}

// attrappeAuf bedient einen schon geöffneten Listener (F-3183: Adresse frei
// wählbar, etwa 127.0.0.2, das Gos smtp.PlainAuth nicht als localhost kennt).
func attrappeAuf(t *testing.T, ln net.Listener, greeting string, handler func(zeile string, schreibe func(string))) (host string, port int) {
	t.Helper()
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
				w := func(s string) { _, _ = c.Write([]byte(s)) }
				w(greeting)
				r := bufio.NewReader(c)
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					handler(strings.TrimRight(l, "\r\n"), w)
				}
			}(c)
		}
	}()
	a := ln.Addr().(*net.TCPAddr)
	return a.IP.String(), a.Port
}

func fremdesZiel(t *testing.T, fremd bool) {
	t.Helper()
	alt, altIMAP := istLoopbackFn, istLoopbackFnIMAP
	if fremd {
		istLoopbackFn = func(string) bool { return false }
		istLoopbackFnIMAP = func(string) bool { return false }
	}
	t.Cleanup(func() { istLoopbackFn, istLoopbackFnIMAP = alt, altIMAP })
}

func imapOhneStarttls(t *testing.T) (string, int, *atomic.Int32) {
	var logins atomic.Int32
	h, p := attrappe(t, "* OK IMAP4rev1 attrappe\r\n", func(z string, w func(string)) {
		f := strings.Fields(z)
		if len(f) < 2 {
			return
		}
		switch strings.ToUpper(f[1]) {
		case "CAPABILITY":
			w("* CAPABILITY IMAP4rev1\r\n" + f[0] + " OK fertig\r\n")
		case "LOGIN":
			logins.Add(1)
			w(f[0] + " OK angemeldet\r\n")
		default:
			w(f[0] + " OK\r\n")
		}
	})
	return h, p, &logins
}

func TestF3132_IMAP_OhneStarttlsFremdesZielBrichtVorLoginAb(t *testing.T) {
	fremdesZiel(t, true)
	h, p, logins := imapOhneStarttls(t)
	_, err := dialMailbox(IMAPConfig{Host: h, Port: p, User: "u", Pass: "geheim", TLS: false, DialTimeout: 2 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("erwartet STARTTLS-Fehler, bekam %v", err)
	}
	if n := logins.Load(); n != 0 {
		t.Fatalf("%d LOGIN im Klartext gesendet", n)
	}
}

func TestF3132_IMAP_LoopbackOhneStarttlsDarfAnmelden(t *testing.T) {
	fremdesZiel(t, false)
	h, p, logins := imapOhneStarttls(t)
	mb, err := dialMailbox(IMAPConfig{Host: h, Port: p, User: "u", Pass: "x", TLS: false, DialTimeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("Loopback-Login: %v", err)
	}
	_ = mb
	if logins.Load() != 1 {
		t.Fatalf("erwartet 1 LOGIN, war %d", logins.Load())
	}
}

// F-3214: IMAP prüft den Host nicht selbst; jede Loopback-Adresse (hier
// 127.0.0.2) darf ohne STARTTLS anmelden. Seit F-3189 war die IMAP-Prüfung
// wortgenau und brach das ab.
func TestF3132_IMAP_LoopbackOhneStarttlsDarfAnmelden_Loopback2(t *testing.T) {
	fremdesZiel(t, false)
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("127.0.0.2 nicht verfügbar: %v", err)
	}
	var logins atomic.Int32
	h, p := attrappeAuf(t, ln, "* OK IMAP4rev1 attrappe\r\n", func(z string, w func(string)) {
		f := strings.Fields(z)
		if len(f) < 2 {
			return
		}
		switch strings.ToUpper(f[1]) {
		case "CAPABILITY":
			w("* CAPABILITY IMAP4rev1\r\n" + f[0] + " OK fertig\r\n")
		case "LOGIN":
			logins.Add(1)
			w(f[0] + " OK angemeldet\r\n")
		default:
			w(f[0] + " OK\r\n")
		}
	})
	if _, err := dialMailbox(IMAPConfig{Host: h, Port: p, User: "u", Pass: "x", TLS: false, DialTimeout: 2 * time.Second}); err != nil {
		t.Fatalf("Loopback-Login 127.0.0.2: %v", err)
	}
	if logins.Load() != 1 {
		t.Fatalf("erwartet 1 LOGIN, war %d", logins.Load())
	}
}

func TestF3214_IstLoopbackHostIMAP(t *testing.T) {
	for h, want := range map[string]bool{
		"127.0.0.1": true, "::1": true, "localhost": true, "Localhost": true,
		"localhost.": true, "127.0.0.2": true, "[::1]": true, "LOCALHOST.": true,
		"mail.example.org": false, "10.0.0.5": false, "": false,
	} {
		if got := istLoopbackHostIMAP(h); got != want {
			t.Errorf("istLoopbackHostIMAP(%q)=%v, erwartet %v", h, got, want)
		}
	}
}

func smtpOhneStarttls(t *testing.T) (string, int, *atomic.Int32) {
	var auths atomic.Int32
	var inData atomic.Bool
	h, p := attrappe(t, "220 attrappe ESMTP\r\n", func(z string, w func(string)) {
		u := strings.ToUpper(z)
		if inData.Load() {
			if z == "." {
				inData.Store(false)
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
	return h, p, &auths
}

func TestF3132_SMTP_OhneStarttlsFremdesZielBrichtVorAuthAb(t *testing.T) {
	fremdesZiel(t, true)
	h, p, auths := smtpOhneStarttls(t)
	cfg := Config{Host: h, Port: p, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second}
	err := SendMailContext(context.Background(), cfg, Message{To: []string{"b@example.org"}, Subject: "s", BodyText: "b"})
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("erwartet STARTTLS-Fehler, bekam %v", err)
	}
	if errors.Is(err, ErrAuthFailed) || auths.Load() != 0 {
		t.Fatalf("AUTH im Klartext gesendet (n=%d, err=%v)", auths.Load(), err)
	}
}

func TestF3132_SMTP_LoopbackOhneStarttlsDarfSenden(t *testing.T) {
	fremdesZiel(t, false)
	h, p, auths := smtpOhneStarttls(t)
	cfg := Config{Host: h, Port: p, User: "u", Pass: "x", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second}
	if err := SendMailContext(context.Background(), cfg, Message{To: []string{"b@example.org"}, Subject: "s", BodyText: "b"}); err != nil {
		t.Fatalf("Loopback-Versand: %v", err)
	}
	if auths.Load() != 1 {
		t.Fatalf("erwartet 1 AUTH, war %d", auths.Load())
	}
}

func TestF3132_IstLoopbackHost(t *testing.T) {
	for h, want := range map[string]bool{
		"127.0.0.1": true, "::1": true, "localhost": true,
		// F-3189: genau die Hosts, die Gos smtp.PlainAuth akzeptiert.
		"127.0.0.2": false, "127.5.5.5": false, "[::1]": false, "LOCALHOST.": false,
		"mail.example.org": false, "10.0.0.5": false, "": false,
	} {
		if got := istLoopbackHost(h); got != want {
			t.Errorf("istLoopbackHost(%q)=%v, erwartet %v", h, got, want)
		}
	}
}

// F-3145: Der Admin-Test folgt derselben STARTTLS-Pflicht wie der Versand.
func TestF3145_SMTP_TestConnection_OhneStarttlsFremdesZielSchlaegtFehl(t *testing.T) {
	fremdesZiel(t, true)
	h, p, auths := smtpOhneStarttls(t)
	err := TestConnection(Config{Host: h, Port: p, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("erwartet STARTTLS-Fehler, bekam %v", err)
	}
	if auths.Load() != 0 {
		t.Fatalf("AUTH im Klartext gesendet (n=%d)", auths.Load())
	}
}

func TestF3145_SMTP_TestConnection_LoopbackOhneStarttlsOK(t *testing.T) {
	fremdesZiel(t, false)
	h, p, _ := smtpOhneStarttls(t)
	if err := TestConnection(Config{Host: h, Port: p, User: "u", Pass: "x", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second}); err != nil {
		t.Fatalf("Loopback-Test: %v", err)
	}
}

// F-3146: Die Fehlermeldung nennt die Abhilfe.
func TestF3146_IMAP_FehlerNenntAbhilfe(t *testing.T) {
	fremdesZiel(t, true)
	h, p, _ := imapOhneStarttls(t)
	_, err := dialMailbox(IMAPConfig{Host: h, Port: p, User: "u", Pass: "x", TLS: false, DialTimeout: 2 * time.Second})
	if err == nil {
		t.Fatal("Fehler erwartet")
	}
	for _, s := range []string{"imap.tls=true", "993", "localhost"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("Abhilfe %q fehlt: %v", s, err)
		}
	}
}

// F-3164: Die Abhilfe im Fehlertext gehört zum Protokoll — SMTP-Versand und
// -Verbindungstest nennen smtp.starttls, nie die IMAP-Einstellung imap.tls.
func TestF3164_SMTP_FehlertextNenntSmtpAbhilfe(t *testing.T) {
	fremdesZiel(t, true)
	h, p, _ := smtpOhneStarttls(t)
	cfg := Config{Host: h, Port: p, User: "u", Pass: "geheim", From: "a@example.org", STARTTLS: true, Timeout: 2 * time.Second}
	fehler := map[string]error{
		"Versand": SendMailContext(context.Background(), cfg, Message{To: []string{"b@example.org"}, Subject: "s", BodyText: "b"}),
		"Test":    TestConnection(cfg),
	}
	for wo, err := range fehler {
		if err == nil {
			t.Fatalf("%s: Fehler erwartet", wo)
		}
		if strings.Contains(err.Error(), "imap.tls") || !strings.Contains(err.Error(), "smtp.starttls") {
			t.Errorf("%s: Abhilfe passt nicht zu SMTP: %v", wo, err)
		}
	}
}

// IMAP behält seine Abhilfe (imap.tls=true, Port 993).
func TestF3164_IMAP_FehlertextNenntImapAbhilfe(t *testing.T) {
	err := errKeinSTARTTLS("imap", "mail.example.org")
	if !strings.Contains(err.Error(), "imap.tls=true") || strings.Contains(err.Error(), "smtp.starttls") {
		t.Errorf("IMAP-Abhilfe falsch: %v", err)
	}
}
