# Installer

`moltenarch-install` is the MoltenArch text-mode installer (Go, bubbletea).
It copies the live system to disk and configures it; the design is in
[docs/installer.md](../docs/installer.md).

```sh
go test ./...                      # plan, layout and a full dry run, no root needed
go run ./cmd/moltenarch-install --dry-run   # walk the wizard, commands are only logged
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./cmd/moltenarch-install
```

The `moltenarch-installer` package builds it inside the build VM.
