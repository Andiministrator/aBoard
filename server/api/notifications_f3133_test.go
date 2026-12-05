package api_test

import (
	"net/http"
	"testing"

	"github.com/Andiministrator/aBoard/server/notifications"
	"github.com/Andiministrator/aBoard/server/storage"
)

// F-3133: Empfänger ohne Rolle an DIESEM Board werden still verworfen —
// egal ob per recipient_emails, recipient_user_ids oder mentioned_user_ids.
func TestF3133_EmitBeschraenktEmpfaengerAufBoardMitglieder(t *testing.T) {
	env := newNotifEmitTestEnv(t)
	defer env.close()
	env.seedBoard(t, "B")
	env.seedBoard(t, "FREMD")
	env.upsertUser(t, "caller@example.org", "Person A", "B", storage.RoleEditor)
	mitgliedID := env.upsertUser(t, "mitglied@example.org", "Person B", "B", storage.RoleViewer)
	fremdID := env.upsertUser(t, "fremd@example.org", "Person C", "FREMD", storage.RoleOwner)
	ohneID := env.upsertUser(t, "ohne@example.org", "Person D", "", "")

	body := emitBody(notifications.EventCardMentioned, map[string]any{
		"recipient_emails":   []string{"mitglied@example.org", "fremd@example.org", "ohne@example.org"},
		"recipient_user_ids": []string{fremdID, ohneID},
		"mentioned_user_ids": []string{fremdID, mitgliedID},
	})
	resp := env.post(t, "/boards/B/notifications/events", "caller@example.org", body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status=%d, erwartet 202 (stilles Verwerfen, kein Orakel)", resp.StatusCode)
	}
	ev, _ := env.spy.last()
	if len(ev.ExplicitRecipientUserIDs) != 1 || ev.ExplicitRecipientUserIDs[0] != mitgliedID {
		t.Errorf("ExplicitRecipientUserIDs=%v, erwartet nur [%s]", ev.ExplicitRecipientUserIDs, mitgliedID)
	}
	if len(ev.MentionedUserIDs) != 1 || ev.MentionedUserIDs[0] != mitgliedID {
		t.Errorf("MentionedUserIDs=%v, erwartet nur [%s]", ev.MentionedUserIDs, mitgliedID)
	}
}
