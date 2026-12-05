package mail

import (
	"fmt"
	"net"
	"strings"
)

// istLoopbackHost meldet, ob host ausschließlich das eigene Gerät bedeutet.
// F-3132: Nur dorthin ist ein Klartext-Login ohne STARTTLS vertretbar (Tests,
// lokale Relays). F-3189: Die Liste (nur SMTP; IMAP siehe istLoopbackHostIMAP, F-3214) ist bewusst GENAU die von Gos
// smtp.PlainAuth akzeptierte (localhost, 127.0.0.1, ::1, exakte Schreibweise) —
// ein weiteres Loopback-Ziel wie 127.0.0.2 ließe die TLS-Pflicht durch, die
// Anmeldung scheiterte dann aber mit „unencrypted connection“ statt mit dem
// Abhilfetext von errKeinSTARTTLS.
func istLoopbackHost(host string) bool {
	switch strings.TrimSpace(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// istLoopbackHostIMAP ist die großzügige Fassung für IMAP (F-3214): Der
// IMAP-Client prüft den Host nicht selbst, daher gilt jede Loopback-Schreibweise
// (Groß-/Kleinschreibung, Punkt am Ende, eckige Klammern, 127.0.0.0/8, ::1).
// Die strenge Fassung istLoopbackHost gilt nur für SMTP (Gos smtp.PlainAuth).
func istLoopbackHostIMAP(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	h = strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// istLoopbackFn ist die SMTP-Prüfung, die Send/TestConnection aufrufen; Tests
// tauschen sie aus. istLoopbackFnIMAP ist das Gegenstück für den IMAP-Dial.
var (
	istLoopbackFn     = istLoopbackHost
	istLoopbackFnIMAP = istLoopbackHostIMAP
)

// errKeinSTARTTLS ist die Fehlermeldung, wenn der Server weder TLS noch
// STARTTLS anbietet und das Ziel nicht Loopback ist (F-3132): Zugangsdaten
// gehen dann nie im Klartext über das Netz, solange STARTTLS gewünscht ist
// (bei smtp.starttls=false geht der Inhalt bewusst im Klartext, F-3149).
// F-3146: Die Meldung nennt die Abhilfe.
func errKeinSTARTTLS(proto, host string) error {
	// F-3164: Die Abhilfe gehört zum Protokoll — imap.tls gibt es nur bei IMAP.
	// F-3183: smtp.starttls=false ist keine gleichwertige Abhilfe. Versand
	// gibt es nur mit Benutzer und Passwort (ADR-0091 §8), und ohne
	// Verschlüsselung lehnt Gos smtp.PlainAuth die Anmeldung zu jedem Rechner
	// außer localhost/127.0.0.1/::1 ab („unencrypted connection“). Der Schalter
	// hilft also nur bei einem Mailserver auf demselben Rechner — der Text sagt
	// das, statt ihn neben STARTTLS zu empfehlen (Beleg:
	// TestF3183_SMTP_StarttlsAusBelegt).
	abhilfe := "STARTTLS am Mailserver aktivieren. smtp.starttls=false hilft nur bei einem Mailserver auf demselben Rechner (localhost): Zu jedem anderen Rechner verweigert der Versand die Anmeldung ohne Verschlüsselung"
	if proto == "imap" {
		abhilfe = "imap.tls=true (Port 993) verwenden oder STARTTLS am Mailserver aktivieren; unverschlüsselt nur zu einem Mailserver auf demselben Rechner (localhost)"
	}
	return fmt.Errorf("%s: Server %s bietet kein STARTTLS an — Anmeldung im Klartext verweigert (F-3132). Abhilfe: %s", proto, host, abhilfe)
}
