# Releases

`make-release.sh <version>` turns a clean checkout into a release: it builds
every package and the ISO in the build VM, runs the QEMU test matrix,
writes checksums, signs the ISO and the checksums with the release key and
collects release notes. With `--publish` it also creates the signed tag and
a draft GitHub release with the assets.

| File | Purpose |
|------|---------|
| `make-release.sh` | The release script (`--help` lists the options) |
| `release.conf` | Repository, release signing key, package mirror URL |
| `out/<version>/` | Assembled release: ISO, signatures, `SHA256SUMS`, notes, package list, test report (git-ignored) |
| `build-packages.log`, `build-iso.log` | Logs of the last build (git-ignored) |

The process and its reasoning are in [docs/release.md](../../docs/release.md).
