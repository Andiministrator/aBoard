# Changelog

The changes of each version are listed in the **[release notes](https://github.com/Andiministrator/aBoard/releases)**. Every release contains the board file `aboard.template.html` as a download; from v1.66.0-145 on, a server image is also published for each release (`ghcr.io/andiministrator/aboard:<release-tag>`).

## Versions

aBoard uses [semantic versioning](https://semver.org/): `vMAJOR.MINOR.PATCH`, optionally followed by a build number (for example `v1.66.0-145`).

- **MAJOR** changes when existing boards or server installations need a manual step to keep working.
- **MINOR** adds features; existing boards keep working.
- **PATCH** fixes bugs.

## Before updating

- **Board file:** your data lives inside the file (or in the connected folder). Export a JSON backup before replacing the file; how to update is described in the [installation chapter](docs/handbook/installation.md).
- **Server:** read the release notes first and make a backup of the data volume; see [Running the server in a container](docs/handbook/server/container.md).
