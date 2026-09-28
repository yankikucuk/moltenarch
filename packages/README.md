# Packages

One directory per MoltenArch package, each with a `PKGBUILD` and a `files/`
tree that the PKGBUILD copies into place. Names carry the `moltenarch-`
prefix. Packages are built with `makepkg` inside the build VM and published
to the `moltenarch` pacman repository by `build/repo/build-packages.sh`
(see `docs/adr/0009-local-package-repository.md`).

| Package | Contents |
|---------|----------|
| `moltenarch-keyring` | The package signing public key for pacman (`/usr/share/pacman/keyrings/`) |
| `moltenarch-common` | Theme definitions (generated from `artwork/palette`), the `moltenarch-theme` switcher, application templates, rofi menus, shared commands (menu helper that picks rofi or fuzzel, launcher, power menu, Wi-Fi, volume, brightness, lock) and default user configs for kitty, alacritty, rofi, dunst and GTK |
| `moltenarch-wallpapers` | One wallpaper per theme, rendered from `artwork/wallpapers/*.svg` at build time |
| `moltenarch-installer` | The text-mode installer built from `installer/` (Go), a desktop entry and a terminal launcher |
| `moltenarch-sddm-theme` | The SDDM login screen (Qt6 QML) in the MoltenArch identity, plus the drop-in that selects it |
| `moltenarch-sway` | The Sway (Wayland) edition: the i3 layout and bindings on sway, waybar, swaylock, grim and slurp screenshots, fuzzel menus, a session wrapper with the Wayland environment |
| `moltenarch-welcome` | GTK4/libadwaita welcome window: installer on the live system, theme picker, key bindings, everyday tools, show-at-login switch |
| `moltenarch-plymouth-theme` | Boot splash (Plymouth script plugin): wordmark, accent progress bar, passphrase prompt |
| `moltenarch-bspwm` | The bspwm edition: bspwm with sxhkd bindings mirroring i3, sharing polybar, picom and the X11 helpers of the i3 edition |
| `moltenarch-devtools` | Meta package with the developer toolset of the base edition (git, gh, lazygit, delta, base-devel, python, node, go, neovim, tmux, ripgrep, fd, fzf, bat, eza, zoxide, jq, btop and friends); heavier tools are optional |
| `moltenarch-i3wm` | The i3 edition: split i3 configuration, polybar, picom, theme hook and X11 helper commands (screenshot, lock, key list, autostart) |

## Conventions

- `files/skel/` is installed to `/etc/skel` and becomes the default home
  layout; user-editable files live there.
- `files/templates/<app>/` holds `@KEY@` templates that `moltenarch-theme`
  renders; generated files are never user-edited (their header says so).
- `files/hooks/` scripts run after a theme is applied.
- `files/bin/` commands are installed to `/usr/bin` with the `moltenarch-`
  prefix so they are easy to discover with tab completion.
