# MoltenArch

MoltenArch is an aesthetics-first Linux distribution for arm64 machines, built
on [Arch Linux ARM](https://archlinuxarm.org). It ships pre-configured,
lightweight window managers that feel like a full desktop environment: many
themes, consistent flat and pastel visuals, its own artwork, a welcome app and
its own text-mode installer.

Status: early development. Nothing is released yet.

## Screenshots

| | |
|---|---|
| ![i3 edition, Rose theme](docs/screenshots/i3-rose.jpg) | ![Launcher, Rose theme](docs/screenshots/i3-rose-launcher.jpg) |
| ![Sway edition, Sky theme](docs/screenshots/sway-sky.jpg) | ![bspwm edition, Peach theme](docs/screenshots/bspwm-peach.jpg) |
| ![Boot menu](docs/screenshots/grub-menu.jpg) | ![Boot splash](docs/screenshots/boot-splash.jpg) |
| ![Login screen](docs/screenshots/login.jpg) | ![Lock screen](docs/screenshots/lock.jpg) |
| ![Welcome window](docs/screenshots/welcome.jpg) | ![Firefox, themed](docs/screenshots/firefox.jpg) |
| ![i3 edition, Honey theme](docs/screenshots/i3-honey.jpg) | ![Installed system, Teal carried over from the live session](docs/screenshots/installed-login.jpg) |
| ![First-run wizard, bar modules page](docs/screenshots/first-run-wizard.jpg) | ![Audio device menu](docs/screenshots/audio-menu.jpg) |
| ![Layout preset "dev": editor and terminal, browser on workspace 2](docs/screenshots/preset-dev.jpg) | ![Bar with the power profile module](docs/screenshots/bar-profile.jpg) |

Every image comes from the automated QEMU tests in `build/iso/`.

## Goals

- **arm64 first.** The initial target is any generic UEFI arm64 machine:
  virtual machines (QEMU, UTM), Ampere servers, and Raspberry Pi 4/5 with EDK2
  firmware. Other architectures may follow; nothing in the layout assumes one.
- **Window managers, not desktop environments.** i3wm, Sway and bspwm
  editions share one theme and script infrastructure; the login screen,
  boot splash and welcome window follow the same identity.
- **A base for developers.** The ISO ships one browser, one file manager
  and the developer toolset (git, python, node, go, neovim, tmux and the
  usual shell tools); everything else is installed on request. Roboto Mono
  is the typeface everywhere.
- **Daily tools built in.** Screen recording, colour picker, clipboard
  history, annotated screenshots, display profiles and themes generated from
  a picture are one key press or one command away; neovim, tmux and Firefox
  follow the active theme. See [docs/user/tools.md](docs/user/tools.md).
- **Everything reproducible.** The build machine, the packages and the ISO are
  all produced by scripts in this repository. Nothing is set up by hand.

## Repository layout

| Path | Contents |
|------|----------|
| `build/vm/` | Scripts that create, boot and provision the aarch64 build VM on a Mac |
| `build/iso/` | archiso profile that produces the live ISO, plus build and QEMU test scripts |
| `build/repo/` | Scripts that build packages and publish the `moltenarch` pacman repository |
| `build/release/` | The release script: build, test matrix, checksums, signatures, draft GitHub release |
| `packages/` | One directory per package (`PKGBUILD` and files), prefixed `moltenarch-` |
| `installer/` | The text-mode installer (Go); see [docs/installer.md](docs/installer.md) |
| `artwork/` | Wallpapers, icons, cursors and logo sources |
| `docs/` | Guides and architecture decision records (`docs/adr/`) |

## Getting started

Building MoltenArch needs an aarch64 Linux host. On a Mac with Apple silicon
the repository provides one as a QEMU virtual machine:

```sh
cd build/vm
./create-build-vm.sh       # one time: downloads inputs, installs Arch Linux ARM
./run-build-vm.sh --daemon # boots the VM in the background
./provision-build-vm.sh    # installs build tooling and syncs this repository
./ssh-build-vm.sh          # opens a root shell in the VM
cd ../repo && ./build-packages-in-vm.sh   # builds the MoltenArch packages
cd ../iso && ./build-iso-in-vm.sh         # builds the live ISO
./run-all-tests.sh                         # boots, tours and installs it in QEMU
../lint.sh                                 # shellcheck, python compile, gofmt and go vet
cd ../release && ./make-release.sh 2026.10.10   # tested, signed release (docs/release.md)
```

See [docs/build-environment.md](docs/build-environment.md) for details and
troubleshooting. Building and testing the ISO is described in
[docs/iso-build.md](docs/iso-build.md).

## Using MoltenArch

The user guide lives in [docs/user/](docs/user/): installing, themes, key
bindings and everyday tools.

## Decisions

Non-obvious choices are recorded as architecture decision records in
[docs/adr/](docs/adr/). Read them before changing the layout, the base
distribution or the tooling.

## Licence

GPL-3.0. See [LICENSE](LICENSE).
