# Getting started in 5 minutes

**English** · [Deutsch](../handbuch/einstieg.md)

This page takes you from nothing to your first working board. You need no prior knowledge, no installation and no account. Only a current web browser.

## 1. Get aBoard

You have two options:

- **Try it first:** open the live demo at <https://andiministrator.github.io/aBoard/>. Nothing to download. Your changes stay in your browser.
- **Use it for real:** go to the **Releases** page of this repository and download the file `aboard.template.html`. Put it in a folder you will find again, for example `Documents/Planning`. You may rename it, for example to `my-planning.html`.

Then open the file with a double-click. It opens in your browser. That is all: aBoard is one single file, with no server and no network access (see [Variants](variants.md)).

> **Which file?** For almost everyone, `aboard.template.html` is the right one. More in [Variants](variants.md).

> **Language:** aBoard starts in English. German is available under **Logo → User Settings → Language**.

## 2. Your first board

On first opening, aBoard creates an empty board with four columns:

**Backlog → Ready → In Arbeit → Erledigt**

The column names are German in every interface language: *In Arbeit* means "in progress", *Erledigt* means "done". The columns show the status of your tasks, from left to right. Click a column title to rename it. Use **＋** in the header to add a column.

![A board with one sprint: cards in the columns Backlog, Ready, In progress and Done.](../images/board-light.png)

## 3. Create your first card

1. At the bottom of the column, click **+ Add card** (or press `n`).
2. Type a title and click **Add**.
3. Click the new card. The card window opens. Here you add a description (it understands Markdown), comments, links to other cards and attachments.

![The card window with description, comments and links to other cards.](../images/card-light.png)

Every card gets a running number that identifies it clearly.

## 4. Move cards

Drag a card with the mouse into another column, for example from Backlog to Ready. That is how you show progress. Dragging also works on a phone or tablet.

To work on several cards at once, select them with Ctrl-click (Mac: Cmd-click). A bar appears with actions such as Move or Delete.

## 5. Sprints and swimlanes

A **swimlane** is a horizontal row across all columns. You can use it to group cards, for example by project or by work period.

1. Click **⊞** in the header.
2. Choose the type: **Add sprint** or **Add lane**.
3. Type a name and confirm.

- A **sprint** is a work period. It shows its progress, for example "3/8 cards".
- A **lane** is a plain topic or person row, without sprint features.

Each card belongs to exactly one swimlane. Swimlanes can be collapsed, expanded and moved.

![Several swimlanes under each other, two of them collapsed.](../images/swimlanes-light.png)

## 6. Flags, priority and dates

Open a card to set these fields:

| Field | What it is for |
|---|---|
| **Priority** | Low, Medium or High |
| **⚡ Critical** | the card is urgent |
| **⊘ Blocked** | the card is waiting for something else |
| **QA done** | the card has been checked and is ready for acceptance |
| **Due date** | a deadline. Overdue cards get a red badge |
| **Labels** | free keywords, separated by commas |

For estimates there are also **Complexity** and **Effort (h)** (estimated hours). The card shows both as small badges.

## 7. Where is my data? Saving and backup

This is the most important part. Read it once.

- While you work, aBoard keeps your latest state in the **browser's storage** as a buffer. That is **not** a safe place: if you clear your browser data, it is gone.
- **Save** (button in the header) writes the board **into the HTML file itself**. Afterwards the file contains the app and your data together.
  - In **Chrome, Edge** and other Chromium browsers, aBoard asks for the save location the first time and then writes straight into that file.
  - In **Firefox and Safari**, the browser downloads a new file. Put it in place of the old one.
- **Backup:** open the menu with a click on the **logo** at the top left, then **File → Export**. This saves your board as a **JSON file**. Do this from time to time and keep the file somewhere safe. **File → Open** loads a board from such a file again.

If aBoard finds unsaved changes from your last session when opening, it asks whether to load or discard them.

**Rule of thumb:** click **Save** when you stop working, and **Export** now and then as a backup.

## 8. Find things

- Press `/` to search. The search covers title, description, comments, labels and owner.
- The filters in the header dim all cards that do not match, for example only critical or blocked cards.

![The board filtered by owner: cards that do not match are dimmed.](../images/filter-light.png)

## Next steps

- [Usage](usage.md): everything about columns, cards, links, templates, the calendar and keyboard shortcuts
- [Installation](installation.md): setting up a board in a folder, and updating to a new version
- [Variants](variants.md): single file, folder connection, server
- [FAQ](faq.md): short answers to common questions
- Working in a team? Read [Server: Container](server/container.md)

You can also store the board in a shared folder instead of the HTML file (**Logo → Board Settings → "Choose folder…"**). See [Variants](variants.md#folder-connection).
