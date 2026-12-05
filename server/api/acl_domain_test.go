package api_test

// acl_domain_test.go — Board-Freigabe für eine E-Mail-Domain über die REST-Kette
// ForwardAuth → ACLGuard → Handler (ADR-0132, Karte #653).

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Andiministrator/aBoard/server/storage"
)

func postACL(t *testing.T, env *aclTestEnv, board, caller, email, role string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "role": role})
	resp := env.do(t, http.MethodPost, "/boards/"+board+"/acl", caller, body)
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestACLDomain_POST_NurMitBetreiberListe(t *testing.T) {
	env := newACLTestEnv(t, true)
	defer env.close()
	env.seedBoard(t, "TEAM")
	_ = env.acl.Set(context.Background(), "TEAM", "owner@firma.example.org", storage.RoleOwner)

	// Gegenprobe: ohne ABOARD_ACL_DOMAINS bleibt alles beim Alten.
	t.Setenv(storage.ACLDomainsEnv, "")
	if got := postACL(t, env, "TEAM", "owner@firma.example.org", "@firma.example.org", "viewer"); got != http.StatusBadRequest {
		t.Fatalf("POST @firma.example.org ohne Liste = %d, erwartet 400", got)
	}

	t.Setenv(storage.ACLDomainsEnv, "firma.example.org")
	if got := postACL(t, env, "TEAM", "owner@firma.example.org", "@firma.example.org", "owner"); got != http.StatusBadRequest {
		t.Fatalf("POST @firma.example.org als owner = %d, erwartet 400", got)
	}
	if got := postACL(t, env, "TEAM", "owner@firma.example.org", "@andere.example.org", "viewer"); got != http.StatusBadRequest {
		t.Fatalf("POST nicht erlaubte Domain = %d, erwartet 400", got)
	}
	if got := postACL(t, env, "TEAM", "owner@firma.example.org", "@firma.example.org", "editor"); got != http.StatusOK {
		t.Fatalf("POST @firma.example.org editor = %d, erwartet 200", got)
	}
	// Nur der Owner darf — auch Domain-Mitglieder mit editor nicht.
	if got := postACL(t, env, "TEAM", "kollege@firma.example.org", "@firma.example.org", "viewer"); got != http.StatusForbidden {
		t.Fatalf("POST durch Domain-editor = %d, erwartet 403", got)
	}
}

func TestACLDomain_NeueSiehtFreigegebenesBoard(t *testing.T) {
	env := newACLTestEnv(t, true)
	defer env.close()
	env.seedBoard(t, "TEAM")
	ctx := context.Background()
	t.Setenv(storage.ACLDomainsEnv, "firma.example.org")
	_ = env.acl.Set(ctx, "TEAM", "owner@firma.example.org", storage.RoleOwner)
	if err := env.acl.Set(ctx, "TEAM", "@firma.example.org", storage.RoleViewer); err != nil {
		t.Fatalf("Set @firma.example.org: %v", err)
	}

	// Erstkontakt: eigenes Board entsteht (ADR-0066), TEAM ist zusätzlich sichtbar.
	resp := env.do(t, http.MethodGet, "/boards", "neu@firma.example.org", nil)
	var list []map[string]any
	if err := json.Unmarshal(mustReadAll(t, resp.Body), &list); err != nil {
		t.Fatalf("json: %v", err)
	}
	resp.Body.Close()
	ids := map[string]bool{}
	for _, e := range list {
		ids[e["id"].(string)] = true
	}
	if !ids["TEAM"] || len(list) != 2 {
		t.Fatalf("Liste für neu@firma.example.org = %v, erwartet TEAM + eigenes Board", list)
	}

	if r := env.do(t, http.MethodGet, "/boards/TEAM", "neu@firma.example.org", nil); r.StatusCode != http.StatusOK {
		t.Fatalf("GET /boards/TEAM als Domain-viewer = %d, erwartet 200", r.StatusCode)
	} else {
		r.Body.Close()
	}
	// viewer darf nicht schreiben.
	if r := env.do(t, http.MethodPut, "/boards/TEAM", "neu@firma.example.org", []byte(`{}`)); r.StatusCode != http.StatusForbidden {
		t.Fatalf("PUT /boards/TEAM als Domain-viewer = %d, erwartet 403", r.StatusCode)
	} else {
		r.Body.Close()
	}
	// Fremde Domain: kein Zugriff.
	if r := env.do(t, http.MethodGet, "/boards/TEAM", "x@andere.example.org", nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /boards/TEAM als fremde Domain = %d, erwartet 403", r.StatusCode)
	} else {
		r.Body.Close()
	}

	// Betreiber schaltet ab → sofort 403, ohne Zeilen zu löschen.
	t.Setenv(storage.ACLDomainsEnv, "")
	if r := env.do(t, http.MethodGet, "/boards/TEAM", "neu@firma.example.org", nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("GET /boards/TEAM nach Abschalten = %d, erwartet 403", r.StatusCode)
	} else {
		r.Body.Close()
	}
}

func TestKnownUsers_LiefertErlaubteDomains(t *testing.T) {
	env := newKnownUsersTestEnv(t, true)
	defer env.close()
	env.seedBoard(t, "B")
	t.Setenv(storage.ACLDomainsEnv, "firma.example.org, x.example.net")
	_ = env.acl.Set(context.Background(), "B", "@firma.example.org", storage.RoleViewer)

	resp := env.doKU(t, "a@firma.example.org")
	defer resp.Body.Close()
	var body struct {
		Users   []map[string]any `json:"users"`
		Domains []string         `json:"domains"`
	}
	if err := json.Unmarshal(mustReadAll(t, resp.Body), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(body.Domains) != 2 || body.Domains[0] != "firma.example.org" || body.Domains[1] != "x.example.net" {
		t.Fatalf("domains = %v, erwartet [firma.example.org x.example.net]", body.Domains)
	}
	for _, u := range body.Users {
		if u["email"] == "@firma.example.org" {
			t.Fatalf("Domain-Eintrag als Person im Verzeichnis: %v", body.Users)
		}
	}

	t.Setenv(storage.ACLDomainsEnv, "")
	resp2 := env.doKU(t, "a@firma.example.org")
	defer resp2.Body.Close()
	body.Domains = nil
	_ = json.Unmarshal(mustReadAll(t, resp2.Body), &body)
	if body.Domains == nil || len(body.Domains) != 0 {
		t.Fatalf("ohne Liste: domains = %#v, erwartet leeres Array (nicht null)", body.Domains)
	}
}

// F-1511 (Kritiker Sprint 82, K-1): Eine Identität "@<domain>" ist ein
// Domain-Schlüssel, keine Person — der Server weist sie ab, bevor der
// Erstkontakt ("@firma.example.org", owner) anlegen kann.
func TestACLDomain_IdentitaetMitAtAmAnfang(t *testing.T) {
	env := newACLTestEnv(t, true)
	defer env.close()
	t.Setenv(storage.ACLDomainsEnv, "firma.example.org")
	for _, ident := range []string{"@firma.example.org", " @Firma.Example.ORG "} {
		resp := env.do(t, http.MethodGet, "/boards", ident, nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("GET /boards als %q = %d, erwartet 403", ident, resp.StatusCode)
		}
	}
	if _, err := env.users.GetByEmail(context.Background(), "@firma.example.org"); err == nil {
		t.Fatal("users-Zeile für @firma.example.org angelegt")
	}
	// F-3185: Nicht nur die normalisierte Form prüfen — auch eine Zeile in
	// un-normalisierter Schreibweise (Großbuchstaben, Leerraum) wäre ein Leck.
	// Die Suche ist deshalb unabhängig von Groß-/Kleinschreibung und Leerraum.
	for _, tabelle := range []struct{ name, spalte string }{{"users", "email"}, {"acl", "user_email"}} {
		var n int
		anfrage := `SELECT COUNT(*) FROM ` + tabelle.name + ` WHERE LOWER(TRIM(` + tabelle.spalte + `)) LIKE '%firma.example.org%'`
		if err := env.db.QueryRow(anfrage).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s-Zeilen mit firma.example.org (in beliebiger Schreibweise): %d %v", tabelle.name, n, err)
		}
	}
}

// F-1514 (Kritiker Sprint 82, K-4): Am Service-Board keine Domain-Freigabe.
func TestACLDomain_ServiceBoardAusgenommen(t *testing.T) {
	env := newACLTestEnv(t, true)
	defer env.close()
	t.Setenv(storage.ACLDomainsEnv, "firma.example.org")
	ctx := context.Background()
	if _, err := env.boards.Get(ctx, storage.ServiceBoardID); err != nil {
		env.seedBoard(t, storage.ServiceBoardID)
	}
	if err := env.acl.Set(ctx, storage.ServiceBoardID, "admin@firma.example.org", storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"email": "@firma.example.org", "role": "viewer"})
	resp := env.do(t, http.MethodPost, "/boards/"+storage.ServiceBoardID+"/acl", "admin@firma.example.org", body)
	defer resp.Body.Close()
	text := string(mustReadAll(t, resp.Body))
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(text, "Service-Board") {
		t.Fatalf("POST @firma.example.org am Service-Board = %d %q, erwartet 400 mit Service-Board-Meldung", resp.StatusCode, text)
	}
}

// F-1530 (Session-QA Sprint 82): Kartenmail und LLM-Senden sind POSTs auf
// Unterressourcen — der ACLGuard verlangt editor+. Ein Domain-Betrachter
// kommt nicht durch, ein Domain-Editor schon (bis zum Handler).
func TestACLDomain_KartenmailUndLLMNurAbEditor(t *testing.T) {
	env := newACLTestEnv(t, true)
	defer env.close()
	env.seedBoard(t, "TEAM")
	env.seedBoard(t, "TE")
	ctx := context.Background()
	t.Setenv(storage.ACLDomainsEnv, "firma.example.org")
	_ = env.acl.Set(ctx, "TEAM", "owner@firma.example.org", storage.RoleOwner)
	_ = env.acl.Set(ctx, "TE", "owner@firma.example.org", storage.RoleOwner)
	if err := env.acl.Set(ctx, "TEAM", "@firma.example.org", storage.RoleViewer); err != nil {
		t.Fatal(err)
	}
	if err := env.acl.Set(ctx, "TE", "@firma.example.org", storage.RoleEditor); err != nil {
		t.Fatal(err)
	}
	for _, pfad := range []string{"/cards/c1/email", "/cards/c1/llm-send"} {
		r := env.do(t, http.MethodPost, "/boards/TEAM"+pfad, "neu@firma.example.org", []byte(`{}`))
		r.Body.Close()
		if r.StatusCode != http.StatusForbidden {
			t.Fatalf("POST %s als Domain-Betrachter = %d, erwartet 403", pfad, r.StatusCode)
		}
		r = env.do(t, http.MethodPost, "/boards/TE"+pfad, "neu@firma.example.org", []byte(`{}`))
		r.Body.Close()
		if r.StatusCode == http.StatusForbidden {
			t.Fatalf("POST %s als Domain-Editor = 403, erwartet Durchlass am Guard", pfad)
		}
	}
}
