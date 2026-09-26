# Vendored archiso

This directory carries the `mkarchiso` script from upstream archiso so that
ISO builds do not depend on a packaged archiso, which Arch Linux ARM does not
ship. See ADR 5 in `docs/adr/`.

| Item | Value |
|------|-------|
| Upstream | https://gitlab.archlinux.org/archlinux/archiso |
| Version | v90 |
| Source | `archiso/mkarchiso` from the `archiso-v90.tar.gz` archive |
| Upstream sha256 | `ac9172e10c2a606cfa34da08f26476f5647925221af198c4261898036e6961b7` |
| Local changes | `0001-filter-grub-modules-by-target.patch` (skip GRUB modules missing for the target platform, needed on arm64-efi) |

`mkarchiso` is GPL-3.0; the upstream LICENSE file sits next to it.

## Updating

1. Download the new release archive and copy `archiso/mkarchiso` here.
2. Update the version and upstream checksum in the table above.
3. Re-apply every `.patch` file in this directory in order
   (`patch -p1 < 0001-....patch`); if one no longer applies, fix it or drop
   it and update the "Local changes" row.
4. Rebuild and boot-test the ISO before committing.
