package api

// llm_mailverweis_f3165_internal_test.go — F-3165: loadCardForLLM markiert
// Verweise auf Mail-Karten, damit llm.buildLinksSection Betreff und Auszug nur
// im Fremddaten-Rahmen zeigt. Beide Richtungen: eine Karte ohne die
// Ingest-Schlüssel bleibt unmarkiert.
//
// F-3178: Merkmal ist der Schlüssel senderEmail/messageId, nicht sein Wert.
// Eine Mail mit ungültigem From wird Karte mit senderEmail "" — sie muss
// trotzdem markiert sein (c4, c5). GEGENPROBE: gegen 896900ff rot (c4/c5
// unmarkiert).

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/aBoard/server/storage"
)

func TestF3165_RefAufMailKarteIstMarkiert(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, storage.Config{DBPath: filepath.Join(t.TempDir(), "aboard.db")})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	karte := func(id string, mail map[string]any, ziele ...string) map[string]any {
		links := make([]any, 0, len(ziele))
		for _, z := range ziele {
			links = append(links, map[string]any{"type": "related", "targetId": z})
		}
		k := map[string]any{"id": id, "displayId": float64(1), "title": "Betreff " + id, "description": "Text", "links": links}
		for f, v := range mail {
			k[f] = v
		}
		return k
	}
	state := map[string]any{"version": "2", "board": map[string]any{"id": "b1", "sprints": []any{
		map[string]any{"id": "s1", "title": "S", "kind": "sprint", "cards": []any{
			karte("c1", nil, "c2", "c3", "c4", "c5"),
			karte("c2", map[string]any{"senderEmail": "kunde@example.org", "messageId": "<a@example.org>"}),
			karte("c3", nil),
			karte("c4", map[string]any{"senderEmail": "", "messageId": "<b@example.org>"}),
			karte("c5", map[string]any{"senderEmail": "", "messageId": ""}),
		}},
	}}}
	roh, _ := json.Marshal(state)
	boards := storage.NewBoardRepo(db)
	if _, err := boards.Insert(ctx, "b1", "b1", "2", roh); err != nil {
		t.Fatalf("board anlegen: %v", err)
	}

	lc, err := loadCardForLLM(httptest.NewRequest("GET", "/", nil), boards, "b1", "c1")
	if err != nil {
		t.Fatalf("loadCardForLLM: %v", err)
	}
	for _, id := range []string{"c2", "c4", "c5"} {
		if ref, da := lc.RefsByID[id]; !da || !ref.AusMail {
			t.Errorf("Verweis auf Mail-Karte %s nicht als AusMail markiert: %+v (da=%v)", id, ref, da)
		}
	}
	for _, id := range []string{"c3"} {
		if ref, da := lc.RefsByID[id]; !da || ref.AusMail {
			t.Errorf("Verweis auf %s fälschlich als Mail markiert oder fehlt: %+v (da=%v)", id, ref, da)
		}
	}
}
