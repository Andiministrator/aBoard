<div align="center">
  <img src="assets/aBoard-250px.png" alt="aBoard Logo" width="180" />
  <h1>aBoard</h1>
  <p><strong>A Kanban board in a single HTML file: offline, free, no installation.<br/>And when your team needs it, as a self-hosted server.</strong></p>
  <p>
    <a href="https://andiministrator.github.io/aBoard/"><strong>▶ Try it in your browser</strong></a>
    ·
    <a href="https://github.com/Andiministrator/aBoard/releases/latest">Download</a>
    ·
    <a href="docs/handbook/getting-started.md">Getting started</a>
    ·
    <a href="docs/handbook/README.md">Handbook</a>
    ·
    <a href="docs/handbook/faq.md">FAQ</a>
  </p>
</div>

**English** · [Deutsch](README.de.md)

---

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/board-dark.png" />
  <img src="docs/images/board-light.png" alt="An aBoard board with one sprint: cards in the columns Backlog, Ready, In progress and Done, with labels, owners, estimates and the flags “Critical” and “Blocked”." width="100%" />
</picture>

## At a glance

- 🆓 **Free and open source.** Apache License 2.0. No account, no subscription, no ads, no tracking.
- 📄 **One file, works offline.** Download `aboard.template.html`, double-click, start working. No installation, no internet connection, no backend. Your data lives inside the file, and you can copy it, back it up or send it like any other document.
- 🖥️ **Self-hosted server for teams, if you want.** The same board as a multi-user server in a container (`amd64` and `arm64`): accounts with two-factor authentication or single sign-on, shared boards with roles, backups and a REST API.
- 🗂️ **More than columns.** Sprints and topics as swimlanes, structured cards with Markdown, estimates, flags and links between cards, a calendar, templates and recurring cards.

## Two ways to use it

| | **Single file** | **Server** |
|---|---|---|
| For | yourself, on one or several devices | a team working on the same boards at the same time |
| Setup | none, open the file in your browser | one container, e.g. with `docker compose` |
| Data | inside the HTML file, or in a folder you connect | on your server, in a volume you control |
| Internet | not needed, the file makes no network requests | not needed; outgoing connections only for features you switch on (e.g. mail) |
| Sign-in | none | password + two-factor code, or OpenID Connect (e.g. Google) |
| Start here | [Download the file](https://github.com/Andiministrator/aBoard/releases/latest) · [Getting started](docs/handbook/getting-started.md) | [Running the server in a container](docs/handbook/server/container.md) |

Not sure which one? The chapter [Variants](docs/handbook/variants.md) compares them in detail.

## Features

| | |
|---|---|
| 🧭 **Board** | Four columns from Backlog to Done to start with (rename them freely, each with its own color), drag & drop, multiple boards, background images |
| 🏊 **Swimlanes** | Sprints and thematic rows across all columns: collapsible, archivable, with a sprint start and finish |
| 🃏 **Cards** | Markdown description, owner and assignees, labels, comments, attachments and cover images, due date with time |
| 🚩 **Flags and estimates** | ⚡ Critical · ⊘ Blocked · ✓ QA done; complexity and effort in hours |
| 🔗 **Links** | blocks / depends on / related, with an automatic back-link on the target card |
| 🔁 **Templates** | Card templates and recurring cards |
| 📅 **Calendar** | Month, week and agenda view; drag a card to another day to change its date |
| 🔎 **Search and filter** | Full text (`/`), filter by owner, label and flags |
| ⌨️ **Keyboard** | `n` new card · `j`/`k` navigate · `?` all shortcuts |
| 🌗 **Interface** | Light and dark, English and German, usable on mobile |
| 💾 **Your data** | Export as JSON and open it again anywhere; everything stays on your device or your server |
| 👥 **Server extras** | Accounts and invitations, roles (owner, editor, viewer), shared boards, a calendar across all boards with events that need no card, calendar feeds, nightly board backups (optionally encrypted), notifications, REST API |

## Gallery

<table>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/card-dark.png" />
        <img src="docs/images/card-light.png" alt="A card opened in detail: Markdown description with a checklist, flags, owner and assignee, priority, complexity, effort, due date and labels; tabs for comments, attachments, links and history." />
      </picture>
      <p align="center"><strong>Cards</strong> with Markdown, checklists and estimates</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/swimlanes-dark.png" />
        <img src="docs/images/swimlanes-light.png" alt="A board with several swimlanes, two of them collapsed." />
      </picture>
      <p align="center"><strong>Swimlanes</strong> for sprints and topics</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/calendar-dark.png" />
        <img src="docs/images/calendar-light.png" alt="The calendar in month view with due dates of several cards." />
      </picture>
      <p align="center"><strong>Calendar</strong> with month, week and agenda view</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/filter-dark.png" />
        <img src="docs/images/filter-light.png" alt="The board filtered by owner: matching cards stay visible, all others are dimmed." />
      </picture>
      <p align="center"><strong>Search and filter</strong> by owner, label and flags</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/templates-dark.png" />
        <img src="docs/images/templates-light.png" alt="The “+ Add card” menu: an empty card, a finding, or one of three card templates (bug report, release checklist, meeting notes)." />
      </picture>
      <p align="center"><strong>Templates</strong> for new cards</p>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png" />
        <img src="docs/images/mobile-light.png" alt="aBoard on a phone screen." width="55%" />
      </picture>
      <p align="center"><strong>Mobile</strong>: the same board on your phone</p>
    </td>
  </tr>
</table>

## Quick start

**Try it:** the [live demo](https://andiministrator.github.io/aBoard/) opens a sample board directly in your browser. Nothing you enter leaves your browser; the demo resets when you reload the page.

**Use it:** download `aboard.template.html` from the [latest release](https://github.com/Andiministrator/aBoard/releases/latest), open it in your browser, done. The [getting started guide](docs/handbook/getting-started.md) takes five minutes.

**Run the server:** every release also publishes a container image for `amd64` and `arm64`. Use the tag of a release (`latest` only for trying out):

```bash
docker pull ghcr.io/andiministrator/aboard:<release-tag>
```

How to run it safely (sign-in, volumes, updates) is described in [Running the server in a container](docs/handbook/server/container.md).

**Build it yourself** (with a current version of [Bun](https://bun.sh)):

```bash
bun install
bun run build:template      # creates aboard.template.html
```

`bun run build` additionally creates `aboard.html` with the op-inbox layer for shared writing with tools outside the browser; see [Variants](docs/handbook/variants.md).

## Documentation

The **[Handbook](docs/handbook/README.md)** in English and German:
[Getting started](docs/handbook/getting-started.md) · [FAQ](docs/handbook/faq.md) · [Variants](docs/handbook/variants.md) · [Installation](docs/handbook/installation.md) · [Usage](docs/handbook/usage.md) · [Server](docs/handbook/server/container.md) · [Development](docs/handbook/development.md)

## Feedback and contributing

Bug reports and ideas are very welcome as [issues](https://github.com/Andiministrator/aBoard/issues/new/choose). Pull requests cannot be merged here (see below); please describe your suggestion in an issue instead. Details: [CONTRIBUTING.md](CONTRIBUTING.md). Security problems: please report them privately, see [SECURITY.md](SECURITY.md). What changed in each version: [CHANGELOG.md](CHANGELOG.md) and the [release notes](https://github.com/Andiministrator/aBoard/releases).

## Credits

The idea comes from [Nullboard](https://github.com/apankrat/nullboard) by Alex Pankratov: a Kanban board in a single file. aBoard builds on that idea and adds sprints, structured cards, a calendar and an optional server.

## What is in this repository

This repository is a **public extract** of the project. It contains the board app (source code, build, tests), the optional multi-user server (Go, under `server/`) and the handbook. Development itself takes place in an internal repository; comments in the code therefore occasionally refer to decisions (`ADR-…`), findings (`F-…`), cards (`#…`) or internal documents and tools that are not included here.

## Development

```bash
bun install
bun run dev                              # development server
bun run build && bun run build:template  # both versions
bun run test                             # tests in all three build contexts (not: bun test)
(cd server && go test ./...)             # server tests
```

`bun test` (Bun's own test runner) does not work because it does not set up the browser environment (happy-dom); always use `bun run test`. More in [Development](docs/handbook/development.md).

## License

Apache License 2.0, see [LICENSE](LICENSE).
