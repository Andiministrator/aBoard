# Frequently asked questions

**English** · [Deutsch](../handbuch/faq.md)

Short answers, with a link to the chapter that explains more. New here? Start with [Getting started](getting-started.md).

## Basics

### Is aBoard free?

Yes. aBoard is free software under the [Apache License 2.0](../../LICENSE). You may use, copy and change it, also at work.

### Do I need to install something or create an account?

No. The board is one HTML file. Download `aboard.template.html` from the Releases page, double-click it, and it opens in your browser. No installation, no account, no server. See [Getting started](getting-started.md).

You only need a server if several people should work on the same board at the same time (see [below](#what-is-the-server-and-when-do-i-need-it)).

### Which file do I need: `aboard.template.html` or `aboard.html`?

For almost everyone: `aboard.template.html`. The second file, `aboard.html`, adds a layer for tools outside the browser that write to the board. Without such tools it brings no advantage. See [Variants](variants.md).

## Your data

### Where is my data?

It depends on how you use aBoard:

- **Single file:** in the HTML file itself, once you click **Save**. Until then, only in the browser's storage as a buffer.
- **Folder connection:** in the folder you chose, as the file `aboard-sync.json`.
- **Server:** on the server, in its database and file storage.

Details: [Variants](variants.md) and [Usage: Saving, opening, exporting](usage.md#saving-opening-exporting).

### Does aBoard send my data to the internet? Is there tracking?

**Single file** (`aboard.template.html`) and project file (`aboard.html`): no. They make no network requests of their own. The ready-made single file contains no code for network requests at all. All libraries are inside the file, so it also works offline. Your data stays on your computer. Images that a card description links from a foreign web address are loaded only after you click on them.

**Server:** the browser talks to the server you set up. What the server does beyond that depends on the operator: outgoing mail or access to AI services only exist if the operator configures them, and operators can switch outbound connections off. See [Server administration](server/administration.md#disabling-outbound-connections).

### How do I back up my data?

Two ways, and best both:

1. Click **Save** regularly. The board then lives in your HTML file. Copy that file to a safe place.
2. Use **Menu → File → Export** to save a JSON file. **File → Open** loads it again.

The browser's storage alone is **not** a backup: clearing the browser data deletes it. For the server, the administration chapter describes backups: [Board backups and restore](server/administration.md#board-backups-and-restore).

### How big can a board get? What about attachments?

In the single file, attachments are stored inside the HTML file. By default one file may be up to 2 MB, and the whole board gets a warning at 8 MB and a limit at 10 MB. You can adjust the limits in the Board Settings. Large attachments make the file slow. With a folder connection, attachments go into the `attachments/` subfolder of the folder. On the server, one file may be up to 50 MB by default; the operator can change this. See [Usage: Attachments](usage.md#attachments).

## Working together

### Can I use aBoard on several devices or together with others?

- **Several devices, one person:** put the board in a folder that all your devices can reach (folder connection) or export and import the board. Keep **only one browser tab** open per board at a time.
- **A team at the same time:** use the **server**. Other people's changes appear automatically, and there are accounts and permissions. See [Server: Container](server/container.md).

### What is the server and when do I need it?

The server is an optional program (a container image) that keeps boards in one place for a team. It adds accounts, sign-in with a second factor, permissions per board, a calendar across boards and more. You need it only for **real teamwork**. For personal use or small projects, the single file is enough. Start here: [Server: Container](server/container.md).

## Browsers and devices

### Which browsers work?

aBoard needs a current browser. Two things depend on it:

- **Saving straight into the file** and the **folder connection** use the File System Access API. This exists in **Chrome, Edge and other Chromium browsers**.
- In **Firefox and Safari**, **Save** downloads a new file instead, which you put in place of the old one. The folder connection is not offered there.

See [Installation](installation.md).

### Does it work on a phone or tablet?

The board adapts to narrow screens: some header buttons move into a **⋯** menu, and cards can be dragged by touch. Saving works as described above for your browser. For regular work on a phone, a [server](server/container.md) is the more comfortable choice, because the data then lives in one place.

![The board on a phone.](../images/mobile-light.png)

## Moving, updating, getting help

### Can I switch over from Nullboard?

There is no import for Nullboard files. aBoard opens only its own files (JSON export and aBoard HTML files). You would have to create the cards again. aBoard takes the idea from Nullboard, but it is a different program with its own file format.

### How do I update to a new version?

Your data lives in your saved file, and a new version of aBoard starts with an empty board. So: **Save** and **Export** in the old file, open the new `aboard.template.html`, use **Menu → File → Open** to load your export, and **Save** again. The steps are in [Installation](installation.md#updating). With a folder connection, you simply replace the file; the data stays in the folder.

For the server, pick a new image tag and restart the container. Back up first: see the section "Updates" in [Server: Container](server/container.md).

### How do I report a bug or suggest a feature?

Open an issue on GitHub: <https://github.com/Andiministrator/aBoard/issues>. Describe what you did, what you expected and what happened. Name the version (click the logo at the top left; it is at the bottom of the menu) and your browser. Screenshots help.

Please note: this repository is an extract of an internal one, so **pull requests cannot be accepted**. Ideas and bug reports as issues are very welcome.

### I found a security problem. What now?

Please do **not** open a public issue. Report it privately: open the **Security** tab of the repository and choose **Report a vulnerability**. The details are in [SECURITY.md](../../SECURITY.md).

## More

- [Usage](usage.md): the full guide to the board
- [Variants](variants.md): the versions compared
- [Handbook index](README.md)
