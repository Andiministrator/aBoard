package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Andiministrator/aBoard/server/api"
	"github.com/Andiministrator/aBoard/server/storage"
)

func upGrenzenEnv(t *testing.T, proStunde, jeKarte int) *attachTestEnv {
	t.Helper()
	dir := t.TempDir()
	a := api.NewAttachmentsAPI(storage.NewAttachmentStore(dir), 1<<20).WithUploadGrenzen(proStunde, jeKarte)
	mux := http.NewServeMux()
	a.Register(mux)
	return &attachTestEnv{srv: httptest.NewServer(mux), attachDir: dir}
}

func hochladen(t *testing.T, env *attachTestEnv, board, karte, id string) *http.Response {
	t.Helper()
	return mustDo(t, buildUpload(t, env, board, karte, id, "a.txt", []byte("x")))
}

// F-3144: je Board und Stunde nur n Uploads; darüber 429 mit Retry-After.
// Ein anderes Board ist davon nicht betroffen.
func TestF3144_UploadsJeBoardUndStunde(t *testing.T) {
	env := upGrenzenEnv(t, 3, 0)
	defer env.close()
	for i := 0; i < 3; i++ {
		r := hochladen(t, env, "board-1", fmt.Sprintf("card-%d", i), fmt.Sprintf("att-%d", i))
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("Upload %d: %d, erwartet 201", i, r.StatusCode)
		}
	}
	r := hochladen(t, env, "board-1", "card-9", "att-9")
	defer r.Body.Close()
	if r.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("vierter Upload: %d, erwartet 429", r.StatusCode)
	}
	if r.Header.Get("Retry-After") == "" {
		t.Error("Retry-After fehlt")
	}
	if b := string(mustReadAll(t, r.Body)); !strings.Contains(b, "upload limit") {
		t.Errorf("Meldung ohne Grenze: %s", b)
	}
	r2 := hochladen(t, env, "board-2", "card-1", "att-x")
	r2.Body.Close()
	if r2.StatusCode != http.StatusCreated {
		t.Errorf("anderes Board: %d, erwartet 201", r2.StatusCode)
	}
}

// F-3144: je Karte höchstens n Anhänge; Board-Anhänge sind ausgenommen.
func TestF3144_AnhaengeJeKarte(t *testing.T) {
	env := upGrenzenEnv(t, 0, 2)
	defer env.close()
	for i := 0; i < 2; i++ {
		r := hochladen(t, env, "board-1", "card-1", fmt.Sprintf("att-%d", i))
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("Upload %d: %d", i, r.StatusCode)
		}
	}
	r := hochladen(t, env, "board-1", "card-1", "att-2")
	if r.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("dritter Anhang: %d, erwartet 422", r.StatusCode)
	}
	if b := string(mustReadAll(t, r.Body)); !strings.Contains(b, "card is full") {
		t.Errorf("Meldung: %s", b)
	}
	r.Body.Close()
	// andere Karte und Board-weiter Anhang bleiben möglich
	r = hochladen(t, env, "board-1", "card-2", "att-0")
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("andere Karte: %d", r.StatusCode)
	}
	for i := 0; i < 3; i++ {
		req := buildUpload(t, env, "board-1", "x", fmt.Sprintf("bg-%d", i), "bg.png", []byte("x"))
		req.URL.Path = "/boards/board-1/board-attachments"
		r = mustDo(t, req)
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Errorf("Board-Anhang %d: %d, erwartet 201 (nur Stundengrenze gilt)", i, r.StatusCode)
		}
	}
}

// 0 schaltet beide Grenzen aus.
func TestF3144_NullSchaltetAus(t *testing.T) {
	env := upGrenzenEnv(t, 0, 0)
	defer env.close()
	for i := 0; i < 8; i++ {
		r := hochladen(t, env, "board-1", "card-1", fmt.Sprintf("att-%d", i))
		r.Body.Close()
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("Upload %d: %d", i, r.StatusCode)
		}
	}
}

// Werkseinstellung greift ohne Zutun (Vorgabe je Karte = 100).
func TestF3144_VorgabeJeKarte(t *testing.T) {
	dir := t.TempDir()
	st := storage.NewAttachmentStore(dir)
	mux := http.NewServeMux()
	api.NewAttachmentsAPI(st, 1<<20).WithUploadGrenzen(0, api.DefaultAnhaengeJeKarte).Register(mux)
	env := &attachTestEnv{srv: httptest.NewServer(mux), attachDir: dir}
	defer env.close()
	for i := 0; i < api.DefaultAnhaengeJeKarte; i++ {
		if err := st.Save("board-1", "card-1", fmt.Sprintf("a%d", i), "f.txt", strings.NewReader("x")); err != nil {
			t.Fatal(err)
		}
	}
	r := hochladen(t, env, "board-1", "card-1", "uebrig")
	r.Body.Close()
	if r.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("über Vorgabe: %d, erwartet 422", r.StatusCode)
	}
}

func TestF3144_ParseUploadGrenze(t *testing.T) {
	for in, want := range map[string]int{"": 7, "0": 0, " 12 ": 12, "1000000": 1000000} {
		got, err := api.ParseUploadGrenze("X", in, 7)
		if err != nil || got != want {
			t.Errorf("%q → %d, %v; erwartet %d", in, got, err, want)
		}
	}
	for _, in := range []string{"-1", "abc", "1.5", "1000001"} {
		if _, err := api.ParseUploadGrenze("X", in, 7); err == nil {
			t.Errorf("%q sollte abgelehnt werden", in)
		}
	}
}
