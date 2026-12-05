package mail

// F-3127 (#1221, ADR-0093 Nachtrag 2026-12-03): Ticket-Antworten nur im
// Service-Board, nur mit Tag im Betreff, nur vom Absender des Tickets; Spam-
// Prüfung (Blockliste, Ratenbremse) vor dem Ticket-Zweig; leerer From zählt
// in der Ratenbremse als eigener Schlüssel.
//
// GEGENPROBE: Auf dem Stand 3c8d10bb sind TagImText, TeamBoard, FalscherAbsender,
// SpamVorTicket, KarteOhneSender und LeererAbsender rot.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Andiministrator/aBoard/server/storage"
)

// f3127ServiceKarte legt per No-Match-Mail die Service-Karte #1 an.
func f3127ServiceKarte(t *testing.T, repo *storage.BoardRepo, from string) {
	t.Helper()
	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "Ursprung", From: from, Body: "Erste Mail", MessageID: "<ursprung@example.org>",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil || res.Action != "service-card" || res.DisplayID != 1 {
		t.Fatalf("Setup: erwartet Service-Karte #1, bekam %+v err=%v", res, err)
	}
}

// f3127Karte liest eine Karte (per id oder displayId) aus einem Board.
func f3127Karte(t *testing.T, repo *storage.BoardRepo, boardID string, displayID int) map[string]any {
	t.Helper()
	b, err := repo.Get(context.Background(), boardID)
	if err != nil {
		t.Fatalf("Get %s: %v", boardID, err)
	}
	var state map[string]any
	if err := json.Unmarshal(b.StateJSON, &state); err != nil {
		t.Fatalf("state_json: %v", err)
	}
	sprints, _ := state["board"].(map[string]any)["sprints"].([]any)
	for _, sp := range sprints {
		cards, _ := sp.(map[string]any)["cards"].([]any)
		for _, c := range cards {
			cm := c.(map[string]any)
			if d, _ := cm["displayId"].(float64); int(d) == displayID {
				return cm
			}
		}
	}
	t.Fatalf("Karte #%d nicht in %s", displayID, boardID)
	return nil
}

func f3127Kommentare(cm map[string]any) int {
	arr, _ := cm["comments"].([]any)
	return len(arr)
}

func TestF3127_TagImText_KeineZuordnung(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	f3127ServiceKarte(t, repo, "person.a@example.org")

	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "Neue Frage", From: "person.a@example.org",
		Body: "Guten Tag,\n[aBoard #1]\nbitte beachten", MessageID: "<text@example.org>",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "service-card" {
		t.Errorf("Tag nur im Text: erwartet neue Service-Karte, bekam %s (Karte %d)", res.Action, res.DisplayID)
	}
	if n := f3127Kommentare(f3127Karte(t, repo, storage.ServiceBoardID, 1)); n != 0 {
		t.Errorf("Karte #1 hat %d Kommentare, erwartet 0", n)
	}
}

func TestF3127_TeamBoardKarte_KeineZuordnung(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	// Team-Board, alphabetisch vor "service", mit Karte #7 und passendem
	// senderEmail — nur das Board darf nicht stimmen.
	team := []byte(`{"version":"2","board":{"id":"aaa-team","sprints":[{"id":"s1","cards":[` +
		`{"id":"c-team","displayId":7,"title":"Team-Karte","senderEmail":"person.a@example.org"}]}]}}`)
	if _, err := repo.Insert(context.Background(), "aaa-team", "Team", "2", team); err != nil {
		t.Fatalf("Team-Board: %v", err)
	}

	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "Re: [aBoard #7] Team-Karte", From: "person.a@example.org",
		Body: "Fremder Kommentar", MessageID: "<team@example.org>",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "service-card" || res.BoardID != storage.ServiceBoardID {
		t.Errorf("Karte im Team-Board: erwartet neue Service-Karte, bekam %s in %s", res.Action, res.BoardID)
	}
	if n := f3127Kommentare(f3127Karte(t, repo, "aaa-team", 7)); n != 0 {
		t.Errorf("Team-Karte hat %d Kommentare, erwartet 0", n)
	}
}

func TestF3127_FalscherAbsender_NeueKarte(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	f3127ServiceKarte(t, repo, "person.a@example.org")

	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "Re: [aBoard #1] Ursprung", From: "person.b@example.org",
		Body: "Antwort von anderer Adresse", MessageID: "<b@example.org>",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "service-card" || res.DisplayID == 1 {
		t.Errorf("falscher Absender: erwartet neue Service-Karte, bekam %s (#%d)", res.Action, res.DisplayID)
	}
	if n := f3127Kommentare(f3127Karte(t, repo, storage.ServiceBoardID, 1)); n != 0 {
		t.Errorf("Karte #1 hat %d Kommentare, erwartet 0", n)
	}
}

func TestF3127_RichtigerAbsender_Kommentar(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	f3127ServiceKarte(t, repo, "person.a@example.org")

	// Groß-/Kleinschreibung und Leerraum spielen keine Rolle.
	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "Re: [aBoard #1] Ursprung", From: " Person.A@Example.org ",
		Body: "Antwort vom Absender", MessageID: "<a2@example.org>",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "comment" || res.DisplayID != 1 {
		t.Fatalf("richtiger Absender: erwartet Kommentar an #1, bekam %s (#%d)", res.Action, res.DisplayID)
	}
	if n := f3127Kommentare(f3127Karte(t, repo, storage.ServiceBoardID, 1)); n != 1 {
		t.Errorf("Karte #1 hat %d Kommentare, erwartet 1", n)
	}
}

func TestF3127_KarteOhneSender_LeererFrom_KeinKommentar(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	// Karte ohne senderEmail (z. B. von Hand im Service-Board angelegt).
	if _, _, err := CreateCardInServiceBoard(context.Background(), repo, NewServiceCard{
		Title: "Von Hand", Description: "x",
	}); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	res, err := IngestMessage(context.Background(), repo, &ParsedMail{
		Subject: "[aBoard #1] Von Hand", From: "", Body: "ohne Absender",
	}, IngestOptions{ServiceBoardEnabled: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action == "comment" {
		t.Errorf("leerer From an Karte ohne senderEmail wurde Kommentar")
	}
}

func TestF3127_SpamVorTicket(t *testing.T) {
	repo, done := newProcessorTestBoards(t)
	defer done()
	seedServiceBoardForTest(t, repo)
	f3127ServiceKarte(t, repo, "person.a@example.org")

	spam := []IngestFilter{func(*ParsedMail) (string, bool) { return "rate-limit", true }}
	antwort := func(id string) *ParsedMail {
		return &ParsedMail{
			Subject: "Re: [aBoard #1] Ursprung", From: "person.a@example.org",
			Body: "Antwort", MessageID: id,
		}
	}

	// Ohne spam_drop: als Spam-Karte abgelegt, kein Kommentar.
	res, err := IngestMessage(context.Background(), repo, antwort("<s1@example.org>"),
		IngestOptions{ServiceBoardEnabled: true, SpamDetectors: spam})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "service-spam-card" {
		t.Errorf("Spam-Treffer im Ticket-Zweig: erwartet service-spam-card, bekam %s", res.Action)
	}
	// Mit spam_drop: verworfen.
	res, err = IngestMessage(context.Background(), repo, antwort("<s2@example.org>"),
		IngestOptions{ServiceBoardEnabled: true, SpamDetectors: spam, SpamDrop: true})
	if err != nil {
		t.Fatalf("IngestMessage: %v", err)
	}
	if res.Action != "dropped" {
		t.Errorf("Spam-Treffer mit spam_drop: erwartet dropped, bekam %s", res.Action)
	}
	if n := f3127Kommentare(f3127Karte(t, repo, storage.ServiceBoardID, 1)); n != 0 {
		t.Errorf("Karte #1 hat %d Kommentare, erwartet 0", n)
	}
}

func TestF3127_LeererAbsender_Ratenbremse(t *testing.T) {
	f := RateLimitFilter(2)
	for i := 0; i < 2; i++ {
		if _, hit := f(&ParsedMail{From: ""}); hit {
			t.Fatalf("Mail %d ohne From schon gebremst", i+1)
		}
	}
	reason, hit := f(&ParsedMail{From: ""})
	if !hit {
		t.Fatalf("dritte Mail ohne From nicht gebremst (Limit 2/h)")
	}
	if reason == "rate-limit: " {
		t.Errorf("Grund ohne Kennzeichnung: %q", reason)
	}
	// Eigener Schlüssel: ein Absender mit Adresse ist davon unberührt.
	if _, hit := f(&ParsedMail{From: "person.a@example.org"}); hit {
		t.Errorf("Absender mit Adresse wurde vom Kontingent ohne Absender mitgebremst")
	}
}
