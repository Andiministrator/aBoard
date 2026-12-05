package mail

// F-3128/F-3129/F-3130: Kopfzeilen-Einschleusung (CR/LF/NUL) in Versand und
// Parser. Nur Platzhalter-Adressen (example.org).

import (
	"errors"
	"strings"
	"testing"
)

func TestF3128_BuildMessage_LehntSteuerzeichenInKopfwertAb(t *testing.T) {
	for _, wert := range []string{"a\r\nReply-To: x@example.org", "a\nb", "a\rb", "a\x00b"} {
		msg := Message{
			To: []string{"person.b@example.org"}, Subject: "x", BodyText: "ok", BodyHTML: "<p>ok</p>",
			Headers: map[string]string{"X-Test": wert},
		}
		b, err := buildMessageBytes(Config{From: "board@example.org"}, msg)
		if !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("Wert %q: err=%v, erwartet ErrHeaderInjection", wert, err)
		}
		if b != nil {
			t.Errorf("Wert %q: Bytes trotz Fehler", wert)
		}
	}
}

func TestF3128_BuildMessage_LehntSteuerzeichenInKopfnameAb(t *testing.T) {
	for _, name := range []string{"X-A\r\nBcc: x@example.org", "X A", "X:A", ""} {
		msg := Message{To: []string{"person.b@example.org"}, Subject: "x", Headers: map[string]string{name: "v"}}
		if _, err := buildMessageBytes(Config{From: "board@example.org"}, msg); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("Name %q: err=%v, erwartet ErrHeaderInjection", name, err)
		}
	}
}

func TestF3128_BuildMessage_LehntSteuerzeichenInAdressenAb(t *testing.T) {
	cfgs := []Config{{From: "board@example.org\r\nBcc: x@example.org"}, {From: "board@example.org", FromName: "A\r\nB"}}
	for _, c := range cfgs {
		if _, err := buildMessageBytes(c, Message{To: []string{"p@example.org"}}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("Config %+v: err=%v", c, err)
		}
	}
	if _, err := buildMessageBytes(Config{From: "board@example.org"}, Message{To: []string{"p@example.org\r\nBcc: x@example.org"}}); !errors.Is(err, ErrHeaderInjection) {
		t.Errorf("To mit CRLF: err=%v", err)
	}
	if _, err := buildMessageBytes(Config{From: "board@example.org"}, Message{To: []string{"p@example.org"}, CC: []string{"q@example.org\nX: y"}}); !errors.Is(err, ErrHeaderInjection) {
		t.Errorf("CC mit LF: err=%v", err)
	}
}

func TestF3128_BuildMessage_NormalerKopfBleibtMoeglich(t *testing.T) {
	msg := Message{
		To: []string{"p@example.org"}, Subject: "Hallo", BodyText: "ok", BodyHTML: "<p>ok</p>",
		Headers: map[string]string{"X-aBoard-Notification-Card": "card-1", "In-Reply-To": "<x@example.org>"},
	}
	b, err := buildMessageBytes(Config{From: "board@example.org"}, msg)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(string(b), "\r\nX-aBoard-Notification-Card: card-1\r\n") {
		t.Errorf("Kopf fehlt")
	}
}

func TestF3128_ParseMail_MessageID_CRLFwirdVerworfen(t *testing.T) {
	roh := "From: Person A <person.a@example.org>\r\nSubject: Hallo\r\n" +
		"Message-ID: =?utf-8?q?<x@example.org>=0D=0AReply-To:_boese@example.org?=\r\n\r\nText\r\n"
	p, err := ParseMail(strings.NewReader(roh), 1<<20, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if p.MessageID != "" {
		t.Errorf("MessageID=%q, erwartet leer", p.MessageID)
	}
}

func TestF3128_ParseMail_MessageID_NurFormMitAt(t *testing.T) {
	cases := map[string]string{
		"<abc@example.org>":     "<abc@example.org>",
		"  <abc@example.org> ":  "<abc@example.org>",
		"abc@example.org":       "",
		"<abc>":                 "",
		"<a b@example.org>":     "",
		"<a@example.org> <b@c>": "",
	}
	for in, want := range cases {
		roh := "From: person.a@example.org\r\nMessage-ID: " + in + "\r\n\r\nText\r\n"
		p, err := ParseMail(strings.NewReader(roh), 1<<20, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if p.MessageID != want {
			t.Errorf("in=%q: MessageID=%q, erwartet %q", in, p.MessageID, want)
		}
	}
}

func TestF3130_ParseMail_UngueltigerFromWirdLeer(t *testing.T) {
	roh := "From: =?utf-8?q?kein_at_zeichen=0D=0ABcc:_x@example.org?=\r\nSubject: Hallo\r\n\r\nText\r\n"
	p, err := ParseMail(strings.NewReader(roh), 1<<20, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if p.From != "" {
		t.Errorf("From=%q, erwartet leer", p.From)
	}
	roh2 := "From: Person A <Person.A@Example.org>\r\nSubject: Hallo\r\n\r\nText\r\n"
	p2, _ := ParseMail(strings.NewReader(roh2), 1<<20, 1<<20)
	if p2.From != "person.a@example.org" {
		t.Errorf("gültiger From=%q", p2.From)
	}
}
