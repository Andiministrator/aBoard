# Einstieg in 5 Minuten

[English](../handbook/getting-started.md) · **Deutsch**

Diese Seite bringt dich von null zu deinem ersten funktionierenden Board. Du brauchst kein Vorwissen, keine Installation und kein Konto. Nur einen aktuellen Webbrowser.

## 1. aBoard besorgen

Du hast zwei Möglichkeiten:

- **Erst ausprobieren:** Öffne die Live-Demo unter <https://andiministrator.github.io/aBoard/>. Es gibt nichts herunterzuladen. Deine Änderungen bleiben in deinem Browser.
- **Richtig nutzen:** Geh auf die Seite **Releases** dieses Repositorys und lade die Datei `aboard.template.html` herunter. Leg sie in einen Ordner, den du wiederfindest, etwa `Dokumente/Planung`. Du darfst sie umbenennen, zum Beispiel in `meine-planung.html`.

Öffne die Datei dann per Doppelklick. Sie öffnet sich im Browser. Das ist alles: aBoard ist eine einzige Datei, ohne Server und ohne Netzwerkzugriff (siehe [Varianten](varianten.md)).

> **Welche Datei?** Für fast alle ist `aboard.template.html` die richtige. Mehr dazu in [Varianten](varianten.md).

> **Sprache:** aBoard startet auf Englisch. So stellst du auf Deutsch um: Klick auf das **Logo** oben links, dann **User Settings → Language → Deutsch**. Diese Anleitung nennt die deutschen Beschriftungen; die Bilder zeigen die englische Oberfläche mit einem Beispiel-Board.

## 2. Dein erstes Board

Beim ersten Öffnen legt aBoard ein leeres Board mit vier Spalten an:

**Backlog → Ready → In Arbeit → Erledigt**

Die Spalten zeigen den Stand deiner Aufgaben, von links nach rechts. Ein Klick auf einen Spaltentitel benennt die Spalte um. Mit **＋** in der Kopfzeile fügst du eine Spalte hinzu.

![Ein Board mit einem Sprint: Karten in den Spalten Backlog, Ready, In progress und Done (Beispiel-Board mit umbenannten Spalten).](../images/board-light.png)

## 3. Deine erste Karte

1. Klicke unten in einer Spalte auf **+ Karte hinzufügen** (oder drücke `n`).
2. Tippe einen Titel und klicke auf **Hinzufügen**.
3. Klicke die neue Karte an. Das Karten-Fenster öffnet sich. Hier trägst du eine Beschreibung ein (sie versteht Markdown), schreibst Kommentare, verknüpfst andere Karten und hängst Dateien an.

![Das Karten-Fenster mit Beschreibung, Kommentaren und Verweisen auf andere Karten.](../images/card-light.png)

Jede Karte bekommt eine laufende Nummer, mit der sie eindeutig benannt ist.

## 4. Karten verschieben

Zieh eine Karte mit der Maus in eine andere Spalte, etwa von Backlog nach Ready. So zeigst du den Fortschritt. Das Ziehen klappt auch auf Handy und Tablet.

Mehrere Karten auf einmal wählst du mit Strg-Klick (Mac: Cmd-Klick) aus. Dann erscheint eine Leiste mit Aktionen wie Verschieben oder Löschen.

## 5. Sprints und Swimlanes

Eine **Swimlane** ist eine waagerechte Zeile quer durch alle Spalten. Damit gruppierst du Karten, etwa nach Projekt oder Arbeitsabschnitt.

1. Klicke in der Kopfzeile auf **⊞**.
2. Wähle die Art: **Sprint hinzufügen** oder **Lane hinzufügen**.
3. Tippe einen Namen und bestätige.

- Ein **Sprint** ist ein Arbeitsabschnitt. Er zeigt seinen Fortschritt, etwa „3/8 Karten“.
- Eine **Lane** ist eine einfache Themen- oder Personenzeile, ohne Sprint-Funktionen.

Jede Karte gehört zu genau einer Swimlane. Swimlanes lassen sich zu- und aufklappen und verschieben.

![Mehrere Swimlanes untereinander, zwei davon eingeklappt.](../images/swimlanes-light.png)

## 6. Flags, Priorität und Termine

Öffne eine Karte, um diese Felder zu setzen:

| Feld | Wofür |
|---|---|
| **Priorität** | Niedrig, Mittel oder Hoch |
| **⚡ Kritisch** | die Karte ist dringend |
| **⊘ Blockiert** | die Karte wartet auf etwas anderes |
| **QA abgeschlossen** | die Karte ist geprüft und bereit zur Abnahme |
| **Fällig am** | eine Frist. Überfällige Karten bekommen eine rote Marke |
| **Labels** | freie Stichworte, durch Komma getrennt |

Für Schätzungen gibt es außerdem **Komplexität** und **Aufwand (h)** (geschätzte Stunden). Die Karte zeigt beide als kleine Plaketten.

## 7. Wo liegen meine Daten? Speichern und Sicherung

Das ist der wichtigste Teil. Lies ihn einmal.

- Während du arbeitest, hält aBoard deinen letzten Stand als Zwischenspeicher im **Speicher des Browsers**. Das ist **kein** sicherer Ort: Löschst du die Browser-Daten, ist er weg.
- **Speichern** (Knopf in der Kopfzeile) schreibt das Board **in die HTML-Datei selbst**. Danach enthält die Datei App und Daten zusammen.
  - In **Chrome, Edge** und anderen Chromium-Browsern fragt aBoard beim ersten Mal nach dem Speicherort und schreibt danach direkt in diese Datei.
  - In **Firefox und Safari** lädt der Browser eine neue Datei herunter. Lege sie an die Stelle der alten.
- **Sicherung:** Öffne das Menü mit einem Klick auf das **Logo** oben links, dann **Datei → Exportieren**. Das speichert dein Board als **JSON-Datei**. Mach das ab und zu und bewahre die Datei an einem sicheren Ort auf. **Datei → Öffnen** lädt ein Board aus so einer Datei wieder.

Findet aBoard beim Öffnen ungespeicherte Änderungen aus deiner letzten Sitzung, fragt es, ob es sie laden oder verwerfen soll.

**Faustregel:** **Speichern** klicken, wenn du aufhörst. **Exportieren** ab und zu als Sicherung.

## 8. Dinge finden

- Mit `/` startest du die Suche. Sie durchsucht Titel, Beschreibung, Kommentare, Labels und Owner.
- Die Filter in der Kopfzeile blenden alle Karten ab, die nicht passen, etwa nur kritische oder blockierte Karten.

![Das Board nach Owner gefiltert: Karten, die nicht passen, sind abgeblendet.](../images/filter-light.png)

## Nächste Schritte

- [Bedienung](bedienung.md): alles zu Spalten, Karten, Verweisen, Vorlagen, Kalender und Tastaturkürzeln
- [Installation](installation.md): ein Board in einem Ordner einrichten und auf eine neue Version aktualisieren
- [Varianten](varianten.md): Einzeldatei, Ordner-Verbindung, Server
- [FAQ](faq.md): kurze Antworten auf häufige Fragen
- Im Team arbeiten? Lies [Server: Container](server/container.md)

Du kannst das Board auch in einem gemeinsamen Ordner statt in der HTML-Datei ablegen (**Logo → Board-Einstellungen → „Ordner wählen…“**). Siehe [Varianten](varianten.md#ordner-verbindung).
