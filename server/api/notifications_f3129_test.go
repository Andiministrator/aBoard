package api_test

// F-3129: card_id aus POST …/notifications/events landet als Kopfzeile der
// Benachrichtigungs-Mail — Werte außerhalb des ID-Musters werden mit 400
// abgelehnt, ohne Emit.

import (
	"net/http"
	"testing"

	"github.com/Andiministrator/aBoard/server/notifications"
	"github.com/Andiministrator/aBoard/server/storage"
)

func TestF3129_Emit_CardIDMitCRLF_400(t *testing.T) {
	env := newNotifEmitTestEnv(t)
	defer env.close()
	env.seedBoard(t, "B")
	env.upsertUser(t, "editor@example.com", "Editor", "B", storage.RoleEditor)

	for _, bad := range []string{"abc\r\nReply-To: x@example.org", "a b", "a\nb", "a/b", "ä"} {
		body := emitBody(notifications.EventCardCommented, map[string]any{"card_id": bad})
		resp := env.post(t, "/boards/B/notifications/events", "editor@example.com", body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("card_id=%q: status=%d, erwartet 400", bad, resp.StatusCode)
		}
	}
	if env.spy.count() != 0 {
		t.Errorf("unerwartetes Emit bei ungültiger card_id: %d", env.spy.count())
	}
}

func TestF3129_Emit_CardIDGueltigUndLeer_202(t *testing.T) {
	env := newNotifEmitTestEnv(t)
	defer env.close()
	env.seedBoard(t, "B")
	env.upsertUser(t, "editor@example.com", "Editor", "B", storage.RoleEditor)

	for _, ok := range []string{"card-1", "3f2a9c_B-7", ""} {
		body := emitBody(notifications.EventCardCommented, map[string]any{"card_id": ok})
		resp := env.post(t, "/boards/B/notifications/events", "editor@example.com", body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusAccepted {
			t.Errorf("card_id=%q: status=%d, erwartet 202", ok, resp.StatusCode)
		}
	}
}
