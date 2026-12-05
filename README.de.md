<div align="center">
  <img src="assets/aBoard-250px.png" alt="aBoard Logo" width="180" />
  <h1>aBoard</h1>
  <p><strong>Ein Kanban-Board in einer einzigen HTML-Datei: offline, kostenlos, ohne Installation.<br/>Und wenn das Team es braucht, als eigener Server.</strong></p>
  <p>
    <a href="https://andiministrator.github.io/aBoard/"><strong>▶ Im Browser ausprobieren</strong></a>
    ·
    <a href="https://github.com/Andiministrator/aBoard/releases/latest">Herunterladen</a>
    ·
    <a href="docs/handbuch/einstieg.md">Einstieg</a>
    ·
    <a href="docs/handbuch/README.md">Handbuch</a>
    ·
    <a href="docs/handbuch/faq.md">FAQ</a>
  </p>
</div>

[English](README.md) · **Deutsch**

---

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/board-dark.png" />
  <img src="docs/images/board-light.png" alt="Ein aBoard-Board mit einem Sprint: Karten in den Spalten Backlog, Ready, In progress und Done, mit Labels, Owner, Schätzungen und den Flags „Critical“ und „Blocked“." width="100%" />
</picture>

## Auf einen Blick

- 🆓 **Kostenlos und quelloffen.** Apache-Lizenz 2.0. Kein Konto, kein Abo, keine Werbung, kein Tracking.
- 📄 **Eine Datei, läuft offline.** `aboard.template.html` herunterladen, doppelklicken, loslegen. Keine Installation, keine Internetverbindung, kein Backend. Die Daten stecken in der Datei selbst; du kannst sie kopieren, sichern oder verschicken wie jedes andere Dokument.
- 🖥️ **Eigener Server fürs Team, wenn du willst.** Dasselbe Board als Mehrbenutzer-Server im Container (`amd64` und `arm64`): Konten mit Zwei-Faktor-Anmeldung oder Single Sign-on, geteilte Boards mit Rollen, Sicherungen und eine REST-API.
- 🗂️ **Mehr als Spalten.** Sprints und Themen als Swimlanes, strukturierte Karten mit Markdown, Schätzungen, Flags und Verweisen zwischen Karten, ein Kalender, Vorlagen und wiederkehrende Karten.

## Zwei Wege

| | **Einzelne Datei** | **Server** |
|---|---|---|
| Für | dich selbst, auf einem oder mehreren Geräten | ein Team, das gleichzeitig an denselben Boards arbeitet |
| Einrichtung | keine, Datei im Browser öffnen | ein Container, z. B. mit `docker compose` |
| Daten | in der HTML-Datei oder in einem verbundenen Ordner | auf deinem Server, in einem Volume unter deiner Kontrolle |
| Internet | nicht nötig, die Datei baut keine Netzwerkverbindung auf | nicht nötig; ausgehende Verbindungen nur für Funktionen, die du einschaltest (z. B. Mail) |
| Anmeldung | keine | Passwort + Zwei-Faktor-Code oder OpenID Connect (z. B. Google) |
| Hier anfangen | [Datei herunterladen](https://github.com/Andiministrator/aBoard/releases/latest) · [Einstieg](docs/handbuch/einstieg.md) | [Server im Container betreiben](docs/handbuch/server/container.md) |

Unsicher, was passt? Das Kapitel [Varianten](docs/handbuch/varianten.md) vergleicht beide ausführlich.

## Funktionen

| | |
|---|---|
| 🧭 **Board** | Zum Start vier Spalten von Backlog bis Erledigt (frei umbenennbar, je mit eigener Farbe), Drag & Drop, mehrere Boards, Hintergrundbilder |
| 🏊 **Swimlanes** | Sprints und thematische Zeilen quer durch alle Spalten: ein- und ausklappbar, archivierbar, mit Sprint-Start und -Abschluss |
| 🃏 **Karten** | Markdown-Beschreibung, Owner und Beteiligte, Labels, Kommentare, Anhänge und Titelbilder, Fälligkeit mit Uhrzeit |
| 🚩 **Flags und Schätzung** | ⚡ Kritisch · ⊘ Blockiert · ✓ QA; Komplexität und Aufwand in Stunden |
| 🔗 **Verweise** | blockiert / hängt ab von / verwandt, mit automatischem Rückverweis auf der Zielkarte |
| 🔁 **Vorlagen** | Karten-Vorlagen und wiederkehrende Karten |
| 📅 **Kalender** | Monats-, Wochen- und Agenda-Ansicht; Karte auf einen anderen Tag ziehen ändert den Termin |
| 🔎 **Suche und Filter** | Volltext (`/`), Filter nach Owner, Label und Flags |
| ⌨️ **Tastatur** | `n` neue Karte · `j`/`k` navigieren · `?` alle Kürzel |
| 🌗 **Oberfläche** | Hell und Dunkel, Deutsch und Englisch, mobil bedienbar |
| 💾 **Deine Daten** | Export als JSON und überall wieder öffnen; alles bleibt auf deinem Gerät oder deinem Server |
| 👥 **Mit Server zusätzlich** | Konten und Einladungen, Rollen (Owner, Editor, Betrachter), geteilte Boards, ein Kalender über alle Boards mit Terminen ohne Karte, Kalender-Feeds, nächtliche Board-Sicherungen (auf Wunsch verschlüsselt), Benachrichtigungen, REST-API |

## Bildergalerie

<table>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/card-dark.png" />
        <img src="docs/images/card-light.png" alt="Eine geöffnete Karte: Markdown-Beschreibung mit Checkliste, Flags, Owner und Beteiligte, Priorität, Komplexität, Aufwand, Fälligkeit und Labels; Reiter für Kommentare, Anhänge, Verweise und Verlauf." />
      </picture>
      <p align="center"><strong>Karten</strong> mit Markdown, Checklisten und Schätzung</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/swimlanes-dark.png" />
        <img src="docs/images/swimlanes-light.png" alt="Ein Board mit mehreren Swimlanes, zwei davon eingeklappt." />
      </picture>
      <p align="center"><strong>Swimlanes</strong> für Sprints und Themen</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/calendar-dark.png" />
        <img src="docs/images/calendar-light.png" alt="Der Kalender in der Monatsansicht mit den Fälligkeiten mehrerer Karten." />
      </picture>
      <p align="center"><strong>Kalender</strong> mit Monats-, Wochen- und Agenda-Ansicht</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/filter-dark.png" />
        <img src="docs/images/filter-light.png" alt="Das Board nach Owner gefiltert: passende Karten bleiben sichtbar, alle anderen sind abgeblendet." />
      </picture>
      <p align="center"><strong>Suche und Filter</strong> nach Owner, Label und Flags</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/templates-dark.png" />
        <img src="docs/images/templates-light.png" alt="Das Menü „+ Add card“: leere Karte, Finding oder eine von drei Karten-Vorlagen (Fehlerbericht, Release-Checkliste, Besprechungsnotizen)." />
      </picture>
      <p align="center"><strong>Vorlagen</strong> für neue Karten</p>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png" />
        <img src="docs/images/mobile-light.png" alt="aBoard auf einem Handybildschirm." width="55%" />
      </picture>
      <p align="center"><strong>Mobil</strong>: dasselbe Board am Handy</p>
    </td>
  </tr>
</table>

Die Bilder zeigen die englische Oberfläche; aBoard lässt sich in den Einstellungen auf Deutsch umstellen.

## Schnellstart

**Ausprobieren:** Die [Live-Demo](https://andiministrator.github.io/aBoard/) öffnet ein Beispiel-Board direkt im Browser. Nichts, was du eingibst, verlässt deinen Browser; die Demo setzt sich beim Neuladen zurück.

**Benutzen:** `aboard.template.html` aus dem [neuesten Release](https://github.com/Andiministrator/aBoard/releases/latest) herunterladen, im Browser öffnen, fertig. Der [Einstieg](docs/handbuch/einstieg.md) dauert fünf Minuten.

**Server betreiben:** Zu jedem Release erscheint auch ein Container-Image für `amd64` und `arm64`. Nimm den Tag eines Releases (`latest` nur zum Ausprobieren):

```bash
docker pull ghcr.io/andiministrator/aboard:<release-tag>
```

Wie man es sicher betreibt (Anmeldung, Volumes, Updates), steht im Kapitel [Server im Container betreiben](docs/handbuch/server/container.md).

**Selbst bauen** (mit [Bun](https://bun.sh) in einer aktuellen Version):

```bash
bun install
bun run build:template      # erzeugt aboard.template.html
```

`bun run build` erzeugt zusätzlich `aboard.html` mit der Op-Inbox-Schicht für gemeinsames Schreiben mit Werkzeugen außerhalb des Browsers; siehe [Varianten](docs/handbuch/varianten.md).

## Dokumentation

Das **[Handbuch](docs/handbuch/README.md)** auf Deutsch und Englisch:
[Einstieg](docs/handbuch/einstieg.md) · [FAQ](docs/handbuch/faq.md) · [Varianten](docs/handbuch/varianten.md) · [Installation](docs/handbuch/installation.md) · [Bedienung](docs/handbuch/bedienung.md) · [Server](docs/handbuch/server/container.md) · [Entwicklung](docs/handbuch/entwicklung.md)

## Rückmeldungen und Mitarbeit

Fehlermeldungen und Ideen sind als [Issue](https://github.com/Andiministrator/aBoard/issues/new/choose) sehr willkommen, gern auf Deutsch. Pull Requests lassen sich hier nicht übernehmen (siehe unten); beschreib deinen Vorschlag bitte in einem Issue. Einzelheiten: [CONTRIBUTING.md](CONTRIBUTING.md). Sicherheitslücken bitte vertraulich melden, siehe [SECURITY.md](SECURITY.md). Was sich je Version geändert hat: [CHANGELOG.md](CHANGELOG.md) und die [Release-Notizen](https://github.com/Andiministrator/aBoard/releases).

## Dank

Die Idee stammt von [Nullboard](https://github.com/apankrat/nullboard) von Alex Pankratov: ein Kanban-Board in einer einzigen Datei. aBoard baut darauf auf und ergänzt Sprints, strukturierte Karten, einen Kalender und einen optionalen Server.

## Was in diesem Repository liegt

Dieses Repository ist ein **öffentlicher Abzug** des Projekts. Es enthält die Board-App (Quellcode, Build, Tests), den optionalen Mehrbenutzer-Server (Go, unter `server/`) und das Handbuch. Die Entwicklung selbst läuft in einem internen Repository; Kommentare im Code verweisen deshalb gelegentlich auf Entscheidungen (`ADR-…`), Befunde (`F-…`), Karten (`#…`) oder interne Dokumente und Werkzeuge, die hier nicht beiliegen.

## Entwicklung

```bash
bun install
bun run dev                              # Entwicklungsserver
bun run build && bun run build:template  # beide Varianten
bun run test                             # Tests in allen drei Build-Kontexten (nicht: bun test)
(cd server && go test ./...)             # Server-Tests
```

`bun test` (Buns eigener Testrunner) funktioniert nicht, weil er die Browser-Umgebung (happy-dom) nicht einrichtet; immer `bun run test` nehmen. Mehr unter [Entwicklung](docs/handbuch/entwicklung.md).

## Lizenz

Apache-Lizenz 2.0, siehe [LICENSE](LICENSE).
