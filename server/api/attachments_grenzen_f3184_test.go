package api_test

// F-3182 / F-3184 (#1249): Upload-Grenzen, zweite Runde.
//
//   - F-3182: Die Antwort „Karte voll“ trägt die Kennung kind=card-full; die
//     Spiegel-Sperre (ebenfalls 422) trägt sie nicht. Der Browser wählt seine
//     Meldung nach der Kennung.
//   - F-3184 (1): Uploads nur auf Karten, die im gespeicherten Board-Stand
//     stehen (sonst umgeht jede erfundene Karten-id die Grenze je Karte).
//   - F-3184 (2): Bytes je Board und Stunde (ABOARD_ATTACHMENT_MB_PER_HOUR).
//
// GEGENPROBE: gegen 896900ff übersetzt die Datei nicht (WithUploadVolumen,
// UploadKind* fehlen) — rot. Einzeln: ohne die KarteBesteht-Prüfung in
// uploadNach ist TestF3184_NurBestehendeKarten rot (201 statt 404), ohne
// buche() TestF3184_BytesJeBoardUndStunde (201 statt 429), ohne Kennung
// TestF3182_KarteVollMitKennung.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Andiministrator/aBoard/server/api"
	"github.com/Andiministrator/aBoard/server/storage"
)

// kartenLageFake: Karten, die „im Stand“ stehen; fehlt das Board → ErrBoardNotFound.
type kartenLageFake struct{ karten map[string]bool }

func (f kartenLageFake) KarteBesteht(_ context.Context, boardID, cardID string) (bool, error) {
	if boardID == "board-fehlt" {
		return false, storage.ErrBoardNotFound
	}
	return f.karten[boardID+"/"+cardID], nil
}

type spiegelGesperrtFake struct{}

func (spiegelGesperrtFake) UploadGesperrt(context.Context, string, string) (bool, error) {
	return true, nil
}

func f3184Env(t *testing.T, a *api.AttachmentsAPI, dir string) *attachTestEnv {
	t.Helper()
	mux := http.NewServeMux()
	a.Register(mux)
	return &attachTestEnv{srv: httptest.NewServer(mux), attachDir: dir}
}

func kennung(t *testing.T, r *http.Response) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(mustReadAll(t, r.Body), &body); err != nil {
		t.Fatalf("Antwort kein JSON: %v", err)
	}
	k, _ := body["kind"].(string)
	return k
}

func TestF3182_KarteVollMitKennung(t *testing.T) {
	dir := t.TempDir()
	env := f3184Env(t, api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithUploadGrenzen(0, 1), dir)
	defer env.close()
	r := hochladen(t, env, "board-1", "card-1", "att-0")
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("erster Upload: %d", r.StatusCode)
	}
	r = hochladen(t, env, "board-1", "card-1", "att-1")
	defer r.Body.Close()
	if r.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("zweiter Upload: %d, erwartet 422", r.StatusCode)
	}
	if k := kennung(t, r); k != "card-full" { // = api.UploadKindKarteVoll, Vertrag mit src/attachments.js
		t.Errorf("Kennung %q, erwartet card-full", k)
	}
}

// Die zweite 422-Quelle trägt die Kennung nicht — sonst hieße sie im Browser „Karte voll“.
func TestF3182_SpiegelSperreOhneKennungKarteVoll(t *testing.T) {
	dir := t.TempDir()
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithSpiegelUploadRecht(spiegelGesperrtFake{})
	env := f3184Env(t, a, dir)
	defer env.close()
	r := hochladen(t, env, "board-1", "card-1", "att-0")
	defer r.Body.Close()
	if r.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("Spiegel: %d, erwartet 422", r.StatusCode)
	}
	if k := kennung(t, r); k == "card-full" {
		t.Errorf("Spiegel-Sperre trägt die Kennung card-full")
	}
}

func TestF3184_NurBestehendeKarten(t *testing.T) {
	dir := t.TempDir()
	lage := kartenLageFake{karten: map[string]bool{"board-1/card-1": true}}
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithKartenLage(lage)
	env := f3184Env(t, a, dir)
	defer env.close()

	r := hochladen(t, env, "board-1", "card-1", "att-0")
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("bestehende Karte: %d, erwartet 201", r.StatusCode)
	}
	r = hochladen(t, env, "board-1", "erfunden", "att-1")
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("erfundene Karte: %d, erwartet 404", r.StatusCode)
	}
	if k := kennung(t, r); k != "card-unknown" {
		t.Errorf("Kennung %q, erwartet card-unknown", k)
	}
	r.Body.Close()
	if n, _ := storage.NewAttachmentStore(dir).Anzahl("board-1", "erfunden"); n != 0 {
		t.Errorf("Datei trotz Ablehnung abgelegt: %d", n)
	}
	r = hochladen(t, env, "board-fehlt", "card-1", "att-2")
	r.Body.Close()
	if r.StatusCode != http.StatusNotFound {
		t.Errorf("fehlendes Board: %d, erwartet 404", r.StatusCode)
	}
	// Board-weite Anhänge hängen an keiner Karte und bleiben möglich.
	req := buildUpload(t, env, "board-1", "x", "bg-0", "bg.png", []byte("x"))
	req.URL.Path = "/boards/board-1/board-attachments"
	r = mustDo(t, req)
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("Board-Anhang: %d, erwartet 201", r.StatusCode)
	}
}

func TestF3184_BytesJeBoardUndStunde(t *testing.T) {
	dir := t.TempDir()
	// 1 MB je Stunde, Dateien bis 1 MB.
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithUploadGrenzen(0, 0).WithUploadVolumen(1)
	env := f3184Env(t, a, dir)
	defer env.close()
	halb := bytes.Repeat([]byte("x"), 512*1024)

	for i := 0; i < 2; i++ {
		r := mustDo(t, buildUpload(t, env, "board-1", "card-1", fmt.Sprintf("att-%d", i), "a.bin", halb))
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("Upload %d: %d, erwartet 201", i, r.StatusCode)
		}
	}
	r := mustDo(t, buildUpload(t, env, "board-1", "card-1", "att-2", "a.bin", []byte("x")))
	if r.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("nach 1 MB: %d, erwartet 429", r.StatusCode)
	}
	if r.Header.Get("Retry-After") == "" {
		t.Error("Retry-After fehlt")
	}
	if k := kennung(t, r); k != "upload-volume" {
		t.Errorf("Kennung %q, erwartet upload-volume", k)
	}
	r.Body.Close()
	// Ein anderes Board hat sein eigenes Fenster.
	r = mustDo(t, buildUpload(t, env, "board-2", "card-1", "att-0", "a.bin", halb))
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("anderes Board: %d, erwartet 201", r.StatusCode)
	}
}

// Abgelehnte Uploads zählen nicht ins Volumen (nur gespeicherte Bytes).
func TestF3184_AbgelehnteZaehlenNicht(t *testing.T) {
	dir := t.TempDir()
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithUploadGrenzen(0, 0).WithUploadVolumen(1)
	env := f3184Env(t, a, dir)
	defer env.close()
	gross := bytes.Repeat([]byte("x"), 900*1024)
	for i := 0; i < 3; i++ {
		// SVG wird abgelehnt (415), nachdem der Body gelesen ist.
		r := mustDo(t, buildUpload(t, env, "board-1", "card-1", fmt.Sprintf("svg-%d", i), "a.svg", gross))
		r.Body.Close()
		if r.StatusCode == http.StatusCreated {
			t.Fatalf("SVG angenommen")
		}
	}
	r := mustDo(t, buildUpload(t, env, "board-1", "card-1", "ok", "a.bin", gross))
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("nach abgelehnten Versuchen: %d, erwartet 201", r.StatusCode)
	}
}

func TestF3184_VolumenNullSchaltetAus(t *testing.T) {
	dir := t.TempDir()
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithUploadGrenzen(0, 0).WithUploadVolumen(0)
	env := f3184Env(t, a, dir)
	defer env.close()
	halb := bytes.Repeat([]byte("x"), 512*1024)
	for i := 0; i < 4; i++ {
		r := mustDo(t, buildUpload(t, env, "board-1", "card-1", fmt.Sprintf("att-%d", i), "a.bin", halb))
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("Upload %d: %d", i, r.StatusCode)
		}
	}
}

func TestF3184_VorgabeUndVariable(t *testing.T) {
	if api.UploadMBProStundeEnvVar != "ABOARD_ATTACHMENT_MB_PER_HOUR" {
		t.Errorf("Variable %q", api.UploadMBProStundeEnvVar)
	}
	if api.DefaultUploadMBProBoardUndStunde != 2048 {
		t.Errorf("Vorgabe %d", api.DefaultUploadMBProBoardUndStunde)
	}
	if _, err := api.ParseUploadGrenze(api.UploadMBProStundeEnvVar, "viel", api.DefaultUploadMBProBoardUndStunde); err == nil ||
		!strings.Contains(err.Error(), api.UploadMBProStundeEnvVar) {
		t.Errorf("ungültiger Wert nicht abgelehnt: %v", err)
	}
}
