# Häufige Fragen

[English](../handbook/faq.md) · **Deutsch**

Kurze Antworten, mit Link zum Kapitel, das mehr erklärt. Neu hier? Fang mit dem [Einstieg](einstieg.md) an.

## Grundlagen

### Ist aBoard kostenlos?

Ja. aBoard ist freie Software unter der [Apache-Lizenz 2.0](../../LICENSE). Du darfst es nutzen, kopieren und ändern, auch bei der Arbeit.

### Muss ich etwas installieren oder ein Konto anlegen?

Nein. Das Board ist eine einzige HTML-Datei. Lade `aboard.template.html` von der Seite „Releases“ herunter, klicke doppelt darauf, und sie öffnet sich im Browser. Keine Installation, kein Konto, kein Server. Siehe [Einstieg](einstieg.md). aBoard startet auf Englisch; Deutsch stellst du unter **Logo → User Settings → Language** ein.

Einen Server brauchst du nur, wenn mehrere Personen gleichzeitig am selben Board arbeiten sollen (siehe [unten](#was-ist-der-server-und-wann-brauche-ich-ihn)).

### Welche Datei brauche ich: `aboard.template.html` oder `aboard.html`?

Für fast alle: `aboard.template.html`. Die zweite Datei, `aboard.html`, bringt zusätzlich eine Schicht für Werkzeuge außerhalb des Browsers mit, die am Board mitschreiben. Ohne solche Werkzeuge hat sie keinen Vorteil. Siehe [Varianten](varianten.md).

## Deine Daten

### Wo liegen meine Daten?

Das hängt davon ab, wie du aBoard nutzt:

- **Einzeldatei:** in der HTML-Datei selbst, sobald du **Speichern** klickst. Bis dahin nur als Zwischenspeicher im Speicher des Browsers.
- **Ordner-Verbindung:** in dem Ordner, den du gewählt hast, als Datei `aboard-sync.json`.
- **Server:** auf dem Server, in seiner Datenbank und seinem Dateispeicher.

Einzelheiten: [Varianten](varianten.md) und [Bedienung: Speichern, Öffnen, Exportieren](bedienung.md#speichern-öffnen-exportieren).

### Schickt aBoard meine Daten ins Internet? Gibt es Tracking?

**Einzeldatei** (`aboard.template.html`) und Projekt-Datei (`aboard.html`): nein. Sie schicken von sich aus keine Netzwerkanfragen. Die fertige Einzeldatei enthält gar keinen Code zum Senden von Anfragen. Alle Bibliotheken stecken in der Datei, deshalb läuft sie auch ohne Internet. Deine Daten bleiben auf deinem Rechner. Bilder, die eine Karten-Beschreibung von einer fremden Webadresse einbindet, lädt aBoard erst, nachdem du darauf geklickt hast.

**Server:** Der Browser spricht mit dem Server, den du aufgesetzt hast. Was der Server darüber hinaus tut, entscheidet der Betreiber: Mailversand oder der Zugriff auf KI-Dienste gibt es nur, wenn der Betreiber sie einrichtet, und Betreiber können ausgehende Verbindungen abschalten. Siehe [Server verwalten](server/administration.md#ausgänge-abschalten).

### Wie sichere ich meine Daten?

Zwei Wege, am besten beide:

1. Klicke regelmäßig auf **Speichern**. Das Board liegt dann in deiner HTML-Datei. Kopiere diese Datei an einen sicheren Ort.
2. Speichere mit **Menü → Datei → Exportieren** eine JSON-Datei. **Datei → Öffnen** lädt sie wieder.

Der Speicher des Browsers allein ist **keine** Sicherung: Löschst du die Browser-Daten, ist er leer. Für den Server beschreibt das Verwaltungskapitel die Sicherung: [Board-Backups und Wiederherstellung](server/administration.md#board-backups-und-wiederherstellung).

### Wie groß darf ein Board werden? Und die Anhänge?

In der Einzeldatei liegen Anhänge in der HTML-Datei selbst. Von Haus aus darf eine Datei bis 2 MB groß sein, und für das ganze Board gibt es eine Warnung bei 8 MB und eine Grenze bei 10 MB. In den Board-Einstellungen kannst du die Grenzen anpassen. Große Anhänge machen die Datei träge. Bei einer Ordner-Verbindung landen Anhänge im Unterordner `attachments/` des Ordners. Auf dem Server darf eine Datei von Haus aus bis 50 MB groß sein; der Betreiber kann das ändern. Siehe [Bedienung: Anhänge](bedienung.md#anhänge).

## Zusammenarbeit

### Kann ich aBoard auf mehreren Geräten oder mit anderen zusammen nutzen?

- **Mehrere Geräte, eine Person:** Leg das Board in einen Ordner, den alle deine Geräte erreichen (Ordner-Verbindung), oder exportiere und importiere das Board. Halte je Board **nur einen Browser-Tab** offen.
- **Ein Team gleichzeitig:** Nimm den **Server**. Änderungen anderer erscheinen von selbst, und es gibt Konten und Rechte. Siehe [Server: Container](server/container.md).

### Was ist der Server und wann brauche ich ihn?

Der Server ist ein optionales Programm (ein Container-Image), das die Boards eines Teams an einem Ort hält. Er bringt Konten, Anmeldung mit zweitem Faktor, Rechte je Board, einen Kalender über mehrere Boards und mehr. Du brauchst ihn nur für **echte Teamarbeit**. Für den persönlichen Gebrauch oder kleine Projekte reicht die Einzeldatei. Hier geht es los: [Server: Container](server/container.md).

## Browser und Geräte

### Welche Browser funktionieren?

aBoard braucht einen aktuellen Browser. Zwei Dinge hängen davon ab:

- **Direkt in die Datei speichern** und die **Ordner-Verbindung** nutzen die File System Access API. Die gibt es in **Chrome, Edge und anderen Chromium-Browsern**.
- In **Firefox und Safari** lädt **Speichern** stattdessen eine neue Datei herunter, die du an die Stelle der alten legst. Die Ordner-Verbindung wird dort nicht angeboten.

Siehe [Installation](installation.md).

### Geht es auf dem Handy oder Tablet?

Das Board passt sich schmalen Bildschirmen an: Einige Knöpfe der Kopfzeile wandern in ein **⋯**-Menü, und Karten lassen sich per Touch ziehen. Das Speichern funktioniert so, wie oben für deinen Browser beschrieben. Für regelmäßige Arbeit am Handy ist ein [Server](server/container.md) die bequemere Wahl, weil die Daten dann an einem Ort liegen.

![Das Board auf dem Handy.](../images/mobile-light.png)

## Umstieg, Aktualisieren, Hilfe

### Kann ich von Nullboard umsteigen?

Für Nullboard-Dateien gibt es keinen Import. aBoard öffnet nur seine eigenen Dateien (JSON-Export und aBoard-HTML-Dateien). Die Karten müsstest du neu anlegen. aBoard übernimmt die Idee von Nullboard, ist aber ein eigenes Programm mit eigenem Dateiformat.

### Wie aktualisiere ich auf eine neue Version?

Deine Daten liegen in deiner gespeicherten Datei, und eine neue Version von aBoard startet mit einem leeren Board. Also: In der alten Datei **Speichern** und **Exportieren**, die neue `aboard.template.html` öffnen, mit **Menü → Datei → Öffnen** den Export laden und wieder **Speichern**. Die Schritte stehen in der [Installation](installation.md#aktualisieren). Bei einer Ordner-Verbindung ersetzt du einfach die Datei; die Daten bleiben im Ordner.

Beim Server wählst du ein neues Image-Tag und startest den Container neu. Sichere vorher: siehe den Abschnitt „Updates“ in [Server: Container](server/container.md).

### Wie melde ich einen Fehler oder wünsche mir etwas?

Eröffne ein Issue auf GitHub: <https://github.com/Andiministrator/aBoard/issues>. Beschreibe, was du getan hast, was du erwartet hast und was passiert ist. Nenne die Version (Klick auf das Logo oben links; sie steht unten im Menü) und deinen Browser. Screenshots helfen.

Bitte beachte: Dieses Repository ist ein Auszug aus einem internen, deshalb können **keine Pull Requests angenommen werden**. Ideen und Fehlermeldungen als Issue sind sehr willkommen.

### Ich habe eine Sicherheitslücke gefunden. Was nun?

Bitte eröffne **kein** öffentliches Issue. Melde sie privat: Öffne den Reiter **Security** des Repositorys und wähle **Report a vulnerability**. Die Einzelheiten stehen in [SECURITY.md](../../SECURITY.md).

## Mehr

- [Bedienung](bedienung.md): die ganze Anleitung zum Board
- [Varianten](varianten.md): die Fassungen im Vergleich
- [Handbuch-Übersicht](README.md)
