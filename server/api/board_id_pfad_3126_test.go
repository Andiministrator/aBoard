package api_test

// F-3126 (Karte #1220, Sicherheitsprüfung #1215): Die Board-ID wurde ohne
// Prüfung übernommen und an mehreren Stellen zum Dateipfad. Ein beliebiges
// Konto legte per POST /boards ein Board „..“ an und spielte eine eigene
// Sicherung mit mode=overwrite darauf zurück — os.RemoveAll traf das
// Verzeichnis über dem Anhang-Ordner (in der Standardbelegung /data samt
// Datenbank). Diese Tests halten beide Schranken fest: die Anlage lehnt
// unzulässige IDs ab, und die Rückspielung lehnt sie auch dann ab, wenn ein
// solches Board aus einem Altbestand schon in der Datenbank steht.

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/aBoard/server/storage"
)

func TestF3126_Anlage_LehntUnzulaessigeBoardIDAb(t *testing.T) {
	env := newBoardsTestEnv(t)
	defer env.close()
	for _, id := range []string{"..", ".", "a/b", "x/../y", `a\b`, "a b", "a\nb", storage.ServiceBoardID} {
		resp := mustDo(t, mustReq(t, "POST", env.srv.URL+"/boards", sampleBody(id, "x"), nil))
		body := mustReadAll(t, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 400 {
			t.Errorf("POST /boards id=%q: Status %d, erwartet 400 (%s)", id, resp.StatusCode, body)
		}
	}
	// Gegenprobe: die Formen, die Client, Seed und Rückspielung erzeugen.
	for _, id := range []string{"6f347d6c-4c94-4215-af38-5cd8c96d2473", "default", "restored-1733220000", "b_1"} {
		resp := mustDo(t, mustReq(t, "POST", env.srv.URL+"/boards", sampleBody(id, "x"), nil))
		resp.Body.Close()
		if resp.StatusCode != 201 {
			t.Errorf("POST /boards id=%q: Status %d, erwartet 201", id, resp.StatusCode)
		}
	}
}

func TestF3126_Repo_InsertLehntUnzulaessigeBoardIDAb(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, storage.Config{DBPath: filepath.Join(t.TempDir(), "aboard.db")})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()
	repo := storage.NewBoardRepo(db)
	if _, err := repo.Insert(ctx, "..", "x", "2", buildTestBoardStateAPI("..", "x")); err == nil {
		t.Fatal("Insert mit id \"..\" muss scheitern")
	}
}

func TestF3126_Restore_LehntUnzulaessigeZielIDAb_UndLoeschtNichts(t *testing.T) {
	env := newBBTestEnv(t)
	defer env.close()
	ctx := context.Background()
	env.seedBoard(t, "b1", "Eigenes", "owner@x.example.org")

	// Ein Anhang eines fremden Boards und eine Datei neben dem Anhang-Ordner
	// (steht in der Standardbelegung für die Datenbank unter /data).
	fremd := filepath.Join(env.attDir, "opfer", "karte1", "att1__geheim.txt")
	if err := os.MkdirAll(filepath.Dir(fremd), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fremd, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	wichtig := filepath.Join(filepath.Dir(env.attDir), "WICHTIG.txt")
	if err := os.WriteFile(wichtig, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Altbestand: Boards mit unzulässiger ID, die vor dem Fix angelegt
	// wurden — direkt in die Tabelle, weil Insert sie jetzt ablehnt.
	for _, id := range []string{"..", ".", "x/../opfer"} {
		if _, err := env.db.ExecContext(ctx,
			`INSERT INTO boards (id, title, version, state_json, updated_at, created_at) VALUES (?, ?, ?, ?, 1, 1)`,
			id, "alt", "2", buildTestBoardStateAPI(id, "alt")); err != nil {
			t.Fatalf("Altbestand %q: %v", id, err)
		}
		if err := env.acl.Set(ctx, id, "owner@x.example.org", storage.RoleOwner); err != nil {
			t.Fatalf("ACL %q: %v", id, err)
		}
	}

	resp := env.do(t, "POST", "/boards/b1/backup/now", "owner@x.example.org", nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("backup/now: %d", resp.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	resp.Body.Close()
	fn, _ := body["filename"].(string)
	archiv := filepath.Join(env.bkpDir, "b1", fn)

	for _, id := range []string{"..", ".", "x/../opfer"} {
		resp := env.uploadRestore(t, "owner@x.example.org", archiv, "overwrite", id)
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 400 {
			t.Errorf("Restore auf %q: Status %d, erwartet 400 (%s)", id, resp.StatusCode, b)
		}
	}
	for _, p := range []string{fremd, wichtig} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s nach den abgelehnten Rückspielungen weg: %v", p, err)
		}
	}
}
