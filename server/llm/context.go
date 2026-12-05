package llm

// context.go — Karten-zu-Prompt-Serialisierung (#299, ADR-0095 §2).
//
// Konvertiert eine aBoard-Karte (raw map[string]any aus state_json) in
// deterministisches Markdown. Reihenfolge fest: description → comments →
// links → agentContext → activity. Auswahl per includeFields-Allowlist.
//
// Determinismus ist Pflicht: gleiche Eingabe → gleicher Output (kein
// Time-Now, kein Map-Iteration-Random-Order). Erleichtert Bit-stabile Tests
// und reproduzierbare LLM-Calls.
//
// Ausnahme (F-3143): Enthält die Karte Mail-Inhalt, steht er im
// Fremddaten-Rahmen, dessen Kennung ohne PromptOptions.FremddatenKennung pro
// Aufruf frisch gezogen wird. Karten ohne Mail-Inhalt sind davon unberührt.

import (
	"fmt"
	"sort"
	"strings"
)

// AllowedFields ist die Allowlist erlaubter includeFields-Werte (ADR-0095 §2).
// Andere Werte werden im BuildPrompt ignoriert.
var AllowedFields = map[string]bool{
	"description":  true,
	"comments":     true,
	"links":        true,
	"agentContext": true,
	"activity":     true,
}

// RefSummary bündelt die Minimal-Information über eine verlinkte Karte
// (ADR-0095 §2: Titel + 200-Zeichen-Snippet, nicht volle Karte).
type RefSummary struct {
	DisplayID int // optional; 0 → weglassen, nur Titel
	Title     string
	Snippet   string // ggf. gekürzt; siehe TruncateSnippet
	// AusMail: Die Zielkarte stammt aus dem Mail-Ingest (IstMailKarte).
	// Titel (Betreff) und Auszug sind dann Fremdtext und stehen im Prompt nur
	// im Fremddaten-Rahmen (F-3165, wie F-3143/F-3147).
	AusMail bool
}

// MaxRefSnippetLen — siehe ADR-0095 §2. 200 Zeichen reicht für „Worum geht's"
// ohne den Token-Budget zu sprengen.
const MaxRefSnippetLen = 200

// TruncateSnippet kürzt einen Beschreibungs-Text auf MaxRefSnippetLen
// Codepoints (rune-safe). Vor allem für Refs-Listen genutzt.
func TruncateSnippet(s string) string {
	runes := []rune(s)
	if len(runes) <= MaxRefSnippetLen {
		return s
	}
	return string(runes[:MaxRefSnippetLen-1]) + "…"
}

// PromptOptions steuert Zusätze, die nicht jeder Send braucht (#428).
type PromptOptions struct {
	// MitKartenIDs hängt an jede Zeile der Verweis-Sektion die interne id der
	// Zielkarte. Nur nötig, wenn das Lese-Werkzeug fetch-related-card aktiv
	// ist (ADR-0120): Dessen Argument IST diese id, und ohne sie im Prompt
	// kann das Modell das Werkzeug gar nicht bedienen — es kennt die id
	// nicht und kann sie auch nicht raten.
	//
	// Standardmäßig aus, damit der Prompt jedes gewöhnlichen Sends
	// unverändert bleibt: Die ids kosten Tokens und helfen dort niemandem.
	MitKartenIDs bool

	// FremddatenKennung ist die Kennung für den Fremddaten-Rahmen um
	// Mail-Inhalte (F-3143). Leer = beim Bau frisch ziehen
	// (NeueFremddatenKennung); Tests geben eine feste vor, damit der Prompt
	// vergleichbar bleibt.
	FremddatenKennung string

	// ohneMailRahmen schaltet den Rahmen um Mail-Inhalte ab. Nur für
	// BuildFetchedCard: Dort wird die ganze Karte gerahmt, ein innerer Rahmen
	// würde vom äußeren als Manipulationsversuch gemeldet.
	ohneMailRahmen bool
}

// IstMailKarte erkennt eine Karte aus dem Mail-Ingest (F-3178). Merkmal ist,
// dass der Schlüssel senderEmail oder messageId vorhanden ist — gleich mit
// welchem Wert. CreateCardInServiceBoard (server/mail/cardops.go) legt beide
// immer an, auch leer: Ein ungültiger From wird seit F-3130 zu "", eine
// ungültige Message-ID ebenso, und der Browser leert ungewöhnliche Adressen
// (src/storage.js migrateMailFields) und schickt den Stand zurück. Am Wert von
// senderEmail lässt sich die Herkunft deshalb nicht festmachen; an einem
// Schlüssel, den nur der Ingest schreibt, schon. Bestehende Mail-Karten
// tragen ihn bereits, eine Migration ist nicht nötig.
func IstMailKarte(card map[string]any) bool {
	if card == nil {
		return false
	}
	_, mitAbsender := card["senderEmail"]
	_, mitMessageID := card["messageId"]
	return mitAbsender || mitMessageID
}

// istMailAutor erkennt Kommentare aus dem Mail-Ingest: AddCommentToCard
// (server/mail/cardops.go) setzt den Autor auf „📬 <Adresse>“.
func istMailAutor(author string) bool {
	return strings.HasPrefix(author, "📬")
}

// mailRahmen liefert die Rahmen-Funktion für Mail-Inhalte dieses Prompts
// (F-3143) oder nil, wenn nicht gerahmt wird. Die Kennung wird höchstens
// einmal pro Prompt gezogen und nur, wenn tatsächlich Mail-Inhalt vorkommt —
// Karten ohne Mail-Bezug bleiben bitgleich (Determinismus, s. Dateikopf).
func mailRahmen(opts PromptOptions) func(string) string {
	if opts.ohneMailRahmen {
		return nil
	}
	kennung := opts.FremddatenKennung
	return func(inhalt string) string {
		if kennung == "" {
			kennung = NeueFremddatenKennung()
		}
		return RahmeFremddaten(inhalt, kennung)
	}
}

// BuildPrompt baut den User-Prompt für den LLM-Send (#299, ADR-0095 §2).
// Ohne Optionen — der Bestandspfad.
//
// card ist die Karten-Map aus state_json (siehe AddCommentToCard für das
// Schema — id/title/displayId/description/comments/links/agentContext/activity).
// includeFields ist die User-Auswahl (Frontend-Checkboxen); unbekannte Werte
// werden ignoriert. refsByID enthält Summaries der Zielkarten (für 'links'-
// Kontext) — der Aufrufer (Endpoint) hat sie vorab aus dem Board geladen.
//
// Reihenfolge der Sektionen ist fest (ADR-0095 §2):
//
//	description → comments → links → agentContext → activity.
//
// Felder ohne Inhalt werden komplett weggelassen (kein leerer Header).
func BuildPrompt(card map[string]any, includeFields []string, refsByID map[string]RefSummary) string {
	return BuildPromptOpts(card, includeFields, refsByID, PromptOptions{})
}

// BuildPromptOpts ist BuildPrompt mit Zusätzen. Siehe PromptOptions.
func BuildPromptOpts(card map[string]any, includeFields []string, refsByID map[string]RefSummary, opts PromptOptions) string {
	selected := normalizeFields(includeFields)
	// F-3143: Mail-Inhalte (Beschreibung einer per Mail entstandenen Karte,
	// Kommentare mit Autor „📬 …“) bestimmt ein Fremder, der nur die
	// Postfach-Adresse kennt. Sie gehen im selben Fremddaten-Rahmen in den
	// Prompt wie nachgeladene Karten (F-856).
	rahme := mailRahmen(opts)
	// F-3178: Herkunft am Schlüssel, nicht am Wert von senderEmail.
	ausMail := IstMailKarte(card)

	var sb strings.Builder

	// Header: # Karte #<displayId>: <title>
	// F-3147: Bei Mail-Karten ist auch der Titel Fremdtext (Betreff) und steht
	// nur im Rahmen; die Kopfzeile bleibt neutral. Ohne Rahmen (rahme == nil)
	// und bei Karten ohne Mail bleibt alles bitgleich.
	titelGerahmt := ausMail && rahme != nil
	header := buildHeader(card, titelGerahmt)
	if header != "" {
		sb.WriteString(header)
		sb.WriteString("\n\n")
	}
	if titelGerahmt {
		sb.WriteString("## Titel\n\n")
		sb.WriteString(rahme(kartenTitel(card)))
		sb.WriteString("\n")
	}

	if selected["description"] {
		if desc := asString(card["description"]); strings.TrimSpace(desc) != "" {
			sb.WriteString("## Beschreibung\n\n")
			if ausMail && rahme != nil {
				sb.WriteString(rahme(desc))
				sb.WriteString("\n")
			} else {
				sb.WriteString(strings.TrimRight(desc, "\n"))
				sb.WriteString("\n\n")
			}
		}
	}

	if selected["comments"] {
		if section := buildCommentsSection(card, rahme); section != "" {
			sb.WriteString(section)
		}
	}

	if selected["links"] {
		if section := buildLinksSection(card, refsByID, opts.MitKartenIDs, rahme); section != "" {
			sb.WriteString(section)
		}
	}

	if selected["agentContext"] {
		if ag := asString(card["agentContext"]); strings.TrimSpace(ag) != "" {
			sb.WriteString("## Agent-Kontext\n\n")
			sb.WriteString(strings.TrimRight(ag, "\n"))
			sb.WriteString("\n\n")
		}
	}

	if selected["activity"] {
		if section := buildActivitySection(card); section != "" {
			sb.WriteString(section)
		}
	}

	return strings.TrimRight(sb.String(), "\n") + "\n"
}

// normalizeFields filtert auf AllowedFields-Werte. Stabile Output-Ordnung
// kommt aus dem festen Reihenfolge-Code in BuildPrompt; hier reicht ein Set.
func normalizeFields(in []string) map[string]bool {
	out := map[string]bool{}
	for _, f := range in {
		if AllowedFields[f] {
			out[f] = true
		}
	}
	return out
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// asFloat liest sowohl float64 (json.Unmarshal default) als auch int (aus
// programmatischen Tests) ab.
func asFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	}
	return 0, false
}

func kartenTitel(card map[string]any) string {
	title := strings.TrimSpace(asString(card["title"]))
	if title == "" {
		title = "(ohne Titel)"
	}
	return title
}

// buildHeader: mail == true (F-3147) lässt den Titel weg; er steht dann im
// Fremddaten-Rahmen.
func buildHeader(card map[string]any, mail bool) string {
	if mail {
		if id, ok := asFloat(card["displayId"]); ok && id > 0 {
			return fmt.Sprintf("# Karte #%d (Mail)", int(id))
		}
		return "# Karte (Mail)"
	}
	title := kartenTitel(card)
	if id, ok := asFloat(card["displayId"]); ok && id > 0 {
		return fmt.Sprintf("# Karte #%d: %s", int(id), title)
	}
	return "# Karte: " + title
}

// buildCommentsSection serialisiert die Kommentare. rahme != nil: Kommentare
// mit Mail-Autor stehen als eigener, gerahmter Block unter ihrer Kopfzeile
// (F-3143) — ohne Einrückung, weil der Endmarker als ganze Zeile gilt.
func buildCommentsSection(card map[string]any, rahme func(string) string) string {
	arr, ok := card["comments"].([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("## Kommentare\n\n")
	for _, c := range arr {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		date := asString(cm["created"])
		author := asString(cm["author"])
		text := strings.TrimSpace(asString(cm["text"]))
		if text == "" {
			continue
		}
		// Format: - [<date> <author>]: <text>
		sb.WriteString("- [")
		if date != "" {
			sb.WriteString(date)
		}
		if author != "" {
			if date != "" {
				sb.WriteString(" ")
			}
			sb.WriteString(author)
		}
		sb.WriteString("]: ")
		if rahme != nil && istMailAutor(author) {
			sb.WriteString("(Inhalt einer eingegangenen Mail)\n\n")
			sb.WriteString(rahme(text))
			sb.WriteString("\n")
			continue
		}
		// Mehrzeilen-Kommentare einrücken, damit der Listen-Bullet korrekt parst.
		text = strings.ReplaceAll(text, "\n", "\n  ")
		sb.WriteString(text)
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

func buildLinksSection(card map[string]any, refsByID map[string]RefSummary, mitIDs bool, rahme func(string) string) string {
	arr, ok := card["links"].([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	// Stabile Output-Reihenfolge: nach (type, targetId) sortieren.
	type linkRow struct {
		Type     string
		TargetID string
	}
	var rows []linkRow
	for _, l := range arr {
		lm, ok := l.(map[string]any)
		if !ok {
			continue
		}
		t := asString(lm["type"])
		id := asString(lm["targetId"])
		if t == "" || id == "" {
			continue
		}
		rows = append(rows, linkRow{Type: t, TargetID: id})
	}
	if len(rows) == 0 {
		return ""
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Type != rows[j].Type {
			return rows[i].Type < rows[j].Type
		}
		return rows[i].TargetID < rows[j].TargetID
	})

	var sb strings.Builder
	sb.WriteString("## Verweise\n\n")
	for _, row := range rows {
		ref := refsByID[row.TargetID]
		title := strings.TrimSpace(ref.Title)
		if title == "" {
			title = "(unbekannte Karte)"
		}
		sb.WriteString("- ")
		sb.WriteString(row.Type)
		sb.WriteString(": ")
		if ref.AusMail && rahme != nil {
			// F-3165: Zeile neutral, Betreff und Auszug im Rahmen (eine Rahmen-
			// Einheit je Mail-Karte, dieselbe Funktion wie F-3143/F-3147).
			if ref.DisplayID > 0 {
				sb.WriteString(fmt.Sprintf("#%d ", ref.DisplayID))
			}
			sb.WriteString("(Mail)")
			if mitIDs {
				sb.WriteString(" (id: ")
				sb.WriteString(row.TargetID)
				sb.WriteString(")")
			}
			sb.WriteString("\n")
			inhalt := strings.TrimSpace(ref.Title)
			if inhalt == "" {
				inhalt = "(ohne Titel)"
			}
			if snippet := strings.TrimSpace(ref.Snippet); snippet != "" {
				inhalt += "\n\n" + TruncateSnippet(snippet)
			}
			sb.WriteString(rahme(inhalt))
			sb.WriteString("\n")
			continue
		}
		if ref.DisplayID > 0 {
			sb.WriteString(fmt.Sprintf("#%d ", ref.DisplayID))
		}
		sb.WriteString("\"")
		sb.WriteString(title)
		sb.WriteString("\"")
		if snippet := strings.TrimSpace(ref.Snippet); snippet != "" {
			sb.WriteString(" — ")
			sb.WriteString(TruncateSnippet(snippet))
		}
		// Die interne id nur bei aktivem Lese-Werkzeug (ADR-0120). Sie steht
		// am Zeilenende in Klammern, damit die Zeile für einen Menschen
		// weiterhin vorne lesbar ist.
		if mitIDs {
			sb.WriteString(" (id: ")
			sb.WriteString(row.TargetID)
			sb.WriteString(")")
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

func buildActivitySection(card map[string]any) string {
	arr, ok := card["activity"].([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("## Aktivität\n\n")
	for _, a := range arr {
		am, ok := a.(map[string]any)
		if !ok {
			continue
		}
		ts := asString(am["ts"])
		author := asString(am["actor"])
		action := asString(am["action"])
		from := asString(am["from"])
		to := asString(am["to"])
		if action == "" {
			continue
		}
		sb.WriteString("- [")
		if ts != "" {
			sb.WriteString(ts)
		}
		if author != "" {
			if ts != "" {
				sb.WriteString(" ")
			}
			sb.WriteString(author)
		}
		sb.WriteString("] ")
		sb.WriteString(action)
		if from != "" || to != "" {
			sb.WriteString(": ")
			sb.WriteString(from)
			sb.WriteString(" → ")
			sb.WriteString(to)
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	return sb.String()
}
