package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F-3135: Neue Verzeichnisse 0750, neue Dateien 0640 (unter umask 022 gemessen
// — die Rechte dürfen nie weiter als 0750/0640 sein). Bestand bleibt unberührt.
func TestF3135_NeueDBUndAnhangRechte(t *testing.T) {
	alt := umaskSetzen(0o002) // großzügige umask: nur die explizite Vorgabe schützt
	defer umaskSetzen(alt)

	wurzel := t.TempDir()
	dbPfad := filepath.Join(wurzel, "daten", "aboard.db")
	db, err := Open(context.Background(), Config{DBPath: dbPfad})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	pruefeModus(t, filepath.Dir(dbPfad), 0o750)
	pruefeModus(t, dbPfad, 0o640)

	s := NewAttachmentStore(filepath.Join(wurzel, "anhaenge"))
	if err := s.Save("b1", "c1", "a1", "x.txt", strings.NewReader("x")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	pruefeModus(t, filepath.Join(wurzel, "anhaenge", "b1", "c1"), 0o750)
	treffer, _ := filepath.Glob(filepath.Join(wurzel, "anhaenge", "b1", "c1", "a1__*"))
	if len(treffer) != 1 {
		t.Fatalf("Anhang-Datei nicht gefunden: %v", treffer)
	}
	pruefeModus(t, treffer[0], 0o640)
}

func TestF3135_BestandsDBWirdNichtUmgestellt(t *testing.T) {
	dbPfad := filepath.Join(t.TempDir(), "alt.db")
	if err := os.WriteFile(dbPfad, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dbPfad, 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := Open(context.Background(), Config{DBPath: dbPfad})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	pruefeModus(t, dbPfad, 0o644)
}

func pruefeModus(t *testing.T, pfad string, erwartet os.FileMode) {
	t.Helper()
	fi, err := os.Stat(pfad)
	if err != nil {
		t.Fatalf("Stat %s: %v", pfad, err)
	}
	if got := fi.Mode().Perm(); got != erwartet {
		t.Errorf("%s: Rechte %o, erwartet %o", pfad, got, erwartet)
	}
}
