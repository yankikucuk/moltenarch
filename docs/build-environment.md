# Build environment

MoltenArch is built inside an aarch64 Arch Linux ARM virtual machine. Both
`mkarchiso` and `makepkg` need a Linux host of the target architecture, and a
Mac with Apple silicon runs such a VM at native speed through QEMU and the
Hypervisor framework (HVF).

## Requirements on the Mac

- macOS on Apple silicon
- `qemu` from Homebrew (`brew install qemu`); it ships the UEFI firmware used
  by the scripts
- `rsync` (`brew install rsync`)
- about 2 GB of disk for downloads and up to 64 GB for the VM disk (sparse,
  grows on use)

## Scripts

All scripts live in `build/vm/` and read their settings from `vm.conf.sh`.
Every setting can be overridden from the environment, for example
`VM_MEMORY=16G ./run-build-vm.sh`.

| Script | Purpose |
|--------|---------|
| `create-build-vm.sh` | Downloads and verifies the Alpine virt ISO and the Arch Linux ARM tarball, creates the disk and boots Alpine once to install Arch Linux ARM |
| `bootstrap-alarm.sh` | Runs inside Alpine: partitions the disk, unpacks the tarball, installs systemd-boot, configures SSH and a first-boot service |
| `drive-bootstrap.expect` | Drives the Alpine session over the serial console |
| `run-build-vm.sh` | Boots the VM in the foreground or as a background daemon; `--stop` powers it off |
| `ssh-build-vm.sh` | Root shell or one-off command in the VM |
| `provision-build-vm.sh` | System update, build dependencies, repository sync |

Downloads go to `build/vm/cache/`, VM state to `build/vm/state/` and the SSH
key pair to `build/vm/keys/`. All three are git-ignored.

## Package signing key

Packages and the repository database are signed (ADR 9). Provisioning
expects the secret key at `build/vm/keys/moltenarch-packages.secret.asc`
and imports it for the `builder` user; the matching public key is the one
in `packages/moltenarch-keyring/files/`. To create a fresh development key
pair and keyring package:

```sh
cd build/vm
gpg --homedir keys/packaging-gnupg --batch --gen-key keys/packaging-key.params
FPR=$(gpg --homedir keys/packaging-gnupg --list-keys --with-colons | awk -F: '/^fpr/ {print $10; exit}')
gpg --homedir keys/packaging-gnupg --export "$FPR" > ../../packages/moltenarch-keyring/files/moltenarch.gpg
gpg --homedir keys/packaging-gnupg --export-secret-keys --armor "$FPR" > keys/moltenarch-packages.secret.asc
printf '%s:4:\n' "$FPR" > ../../packages/moltenarch-keyring/files/moltenarch-trusted
./provision-build-vm.sh
```

A release key must be one Yankı controls, kept offline and passphrase
protected; the development key has no passphrase.

## How the VM is made

There is no ready-made bootable Arch Linux ARM image for generic UEFI
machines; the project publishes a root filesystem tarball and leaves the boot
setup to the user. Turning that tarball into a bootable disk needs Linux
tools, so `create-build-vm.sh` boots the 90 MB Alpine "virt" ISO once and
runs `bootstrap-alarm.sh` inside it. The VM ends up with:

- GPT disk, a 512 MB EFI system partition mounted at `/boot`, ext4 root
- systemd-boot with one entry that boots the Arch Linux ARM kernel
- serial console enabled, so the VM works without a display
- SSH on the forwarded port, root login by key only, no password users
- a first-boot service that initialises the pacman keyring and the locale

## Troubleshooting

- **The bootstrap hangs at "waiting for the Alpine login prompt".** Look at
  `build/vm/state/bootstrap.log`; it contains everything the guest printed.
- **SSH is refused right after boot.** The first boot runs the keyring setup,
  which takes a minute; `provision-build-vm.sh` waits for it.
- **Starting over.** `./create-build-vm.sh --recreate` deletes the disk and
  rebuilds it; cached downloads are reused.
