package mail

// match.go — Ticket-Tag-Erkennung + Karten-Suche im Service-Board (#295,
// ADR-0093 §4, Nachtrag 2026-12-03).
//
// F-3127: Der Tag `[aBoard #NNN]` zählt nur im Betreff (kein Rückgriff auf den
// Mail-Text mehr), und die Karte wird nur im Service-Board gesucht — nicht mehr
// in allen Boards. Ob die Mail als Kommentar angehängt werden darf, entscheidet
// zusätzlich der Absenderabgleich in processor.go.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/Andiministrator/aBoard/server/storage"
)

// ticketTagRE matcht Ticket-Tags der Form `[aBoard #NNN]` (case-insensitive,
// Whitespace toleriert).
var ticketTagRE = regexp.MustCompile(`(?i)\[aBoard\s+#(\d+)\]`)

// FindTicketID sucht im Subject nach einem Ticket-Tag. Liefert
// (displayId, true) bei Treffer, sonst (0, false).
//
// F-3127: Der zweite Parameter (Mail-Text) wird bewusst nicht mehr
// ausgewertet — ein Tag im Text genügte bisher für die Zuordnung. Er bleibt in
// der Signatur, damit bestehende Aufrufer unverändert bleiben.
func FindTicketID(subject, _ string) (int, bool) {
	if m := ticketTagRE.FindStringSubmatch(subject); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n, true
		}
	}
	return 0, false
}

// CardLocation identifiziert eine Karte server-weit.
type CardLocation struct {
	BoardID   string
	SprintID  string
	CardID    string
	DisplayID int
	Title     string
	// SenderEmail ist das Karten-Feld senderEmail (ADR-0093 §10) — die
	// Adresse, mit der das Ticket eröffnet wurde. Leer bei Karten, die nicht
	// per Mail entstanden sind (F-3127: dann passt kein Absender).
	SenderEmail string
}

// FindCardByDisplayID liefert die Karte mit passender displayId aus dem
// Service-Board. Bei nichts Gefundenem (oder fehlendem Service-Board): nil, nil
// — der Caller legt die Mail dann als neue Service-Karte an.
//
// F-3127: Bis 03.12.2026 lief die Suche über alle Boards (alphabetisch erstes
// gewann) — eine Mail mit „[aBoard #N]“ landete so auch in Team-Boards.
func FindCardByDisplayID(ctx context.Context, boards *storage.BoardRepo, displayID int) (*CardLocation, error) {
	b, err := boards.Get(ctx, storage.ServiceBoardID)
	if err != nil {
		if errors.Is(err, storage.ErrBoardNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("match.FindCardByDisplayID: service-board: %w", err)
	}
	loc, found := findCardInState(b.StateJSON, displayID, storage.ServiceBoardID)
	if !found {
		return nil, nil
	}
	return loc, nil
}

// findCardInState parst state_json und sucht nach der Karte. Reine Funktion,
// damit testbar ohne DB.
func findCardInState(stateJSON []byte, displayID int, boardID string) (*CardLocation, bool) {
	var root struct {
		Board struct {
			Sprints []struct {
				ID    string `json:"id"`
				Cards []struct {
					ID        string  `json:"id"`
					DisplayID float64 `json:"displayId"`
					Title     string  `json:"title"`
					Sender    string  `json:"senderEmail"`
				} `json:"cards"`
			} `json:"sprints"`
		} `json:"board"`
	}
	if err := json.Unmarshal(stateJSON, &root); err != nil {
		return nil, false
	}
	for _, sp := range root.Board.Sprints {
		for _, c := range sp.Cards {
			if int(c.DisplayID) == displayID {
				return &CardLocation{
					BoardID:     boardID,
					SprintID:    sp.ID,
					CardID:      c.ID,
					DisplayID:   displayID,
					Title:       c.Title,
					SenderEmail: c.Sender,
				}, true
			}
		}
	}
	return nil, false
}
