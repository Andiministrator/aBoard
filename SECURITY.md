# Security policy

## Reporting a vulnerability

Please **do not open a public issue** for a security problem.

Report it privately through GitHub's *private vulnerability reporting* instead: open the **Security** tab of this repository and choose **Report a vulnerability**. Only the maintainer can see the report. You need a GitHub account for this. You can describe the problem in English or German.

Helpful details:

- which part is affected: the board file (`aboard.template.html` / `aboard.html`) or the server (container image)
- the version or release tag
- steps to reproduce, and what an attacker could achieve

We usually confirm receipt within 7 days; this is a target, not a guarantee. A fix is published as a new release; the release notes mention the problem once it is fixed.

## Supported versions

Only the **latest release** receives fixes. Please update before reporting, if you can.

## Scope

- **Board file:** runs entirely in your browser and makes no network requests. Problems such as script injection through board data are in scope.
- **Live demo** (GitHub Pages): the board file with a sample board. It runs entirely in your browser and contains only its own sample content, no server data and no personal data.
- **Server:** login, two-factor authentication, sessions, permissions between boards and users, the REST API, and the container image are in scope.
- Out of scope: problems that need an already compromised computer or browser, and the configuration of your own reverse proxy or host.
