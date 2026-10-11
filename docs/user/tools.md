# Everyday tools

- **First login** on an installed system opens a short wizard: theme (and
  whether the login and boot screens follow it), bar modules, network,
  updates and developer packages. Everything it does can be changed later;
  `moltenarch-welcome --first-run` opens it again.
- **Welcome window** (application menu, or automatically at login until you
  turn it off): installer on the live system, theme picker, key list, Wi-Fi,
  Bluetooth, sound devices, bar modules, look and feel, terminal, developer
  packages, and a count of pending updates with an *Update* button that
  runs `sudo pacman -Syu` in a terminal.
- **Network**: the bar shows the connection (Wi-Fi name or wired address)
  with live upload and download rates; clicking it opens the Wi-Fi picker,
  also on Super+N.
- **Sound**: the bar shows the volume; click (or Super+Shift+A) for the
  device menu: pick the default output or input, mute, open the mixer.
  Right-click mutes. Media keys work out of the box.
- **Bluetooth**: the bar shows the adapter and the connected device; click
  (or Super+Shift+B) to connect, disconnect, pair a new device or switch the
  adapter off. Nothing is shown on machines without an adapter.
- **Bar modules**: Super+M (or the welcome window) toggles what the right
  side of the bar shows: keyboard layout, Bluetooth, network, volume,
  battery, power profile, CPU, memory, media player, pending updates, tray,
  power menu. The choice is kept in `~/.config/moltenarch/bar.conf` and
  applies to polybar and waybar.
- **Power**: Super+Shift+X picks the performance profile (through
  power-profiles-daemon, or the CPU governor where no daemon runs) and how
  long the session may sit idle before it locks and the screen turns off
  (`~/.config/moltenarch/power.conf`). The bar can show the profile.
- **Snapshots** (btrfs installs with snapshots on): a read-only snapshot
  of the root is taken before every package operation, the newest five are
  kept. `moltenarch-snapshot list`, `sudo moltenarch-snapshot take [name]`,
  `sudo moltenarch-snapshot delete <name>`; `moltenarch-snapshot
  rollback-help` explains how to boot an earlier state from the live ISO.
- **Updates**: Super+U runs `moltenarch-update` in a terminal: it lists what
  is pending, runs `pacman -Syu`, renders the theme again and tells you when
  a new kernel needs a restart. The bar's updates module shows the pending
  count (refreshed every half hour) and the restart hint.
- **Drop-down terminal**: Super+` shows or hides one floating terminal that
  keeps running between uses.
- **Layout presets**: Super+Shift+D opens editor, terminal and browser on
  their workspaces in one go (`dev`, `web`, `notes`, `monitor`); programs
  are assigned to workspaces in `~/.config/i3/config.d/30-assignments.conf`
  (Sway: `~/.config/sway/config.d/30-assignments.conf`, bspwm: `bspwmrc`).
- **Brightness**: the brightness keys show an on-screen indicator.
- **Battery**: the bar shows the charge; notifications warn at 20 % and
  10 % and once when charged.
- **Keyboard layouts**: configure several with `localectl set-x11-keymap
  us,tr` (or `xkb_layout us,tr` in the Sway config); Super+Ctrl+Space
  cycles and the bar shows the active one.
- **Lock screen**: Super+L, also after 10 minutes idle in Sway; the current
  theme's blurred wallpaper is shown.
- **Notifications**: Super+Shift+N brings the last one back, Super+Ctrl+N
  clears them.
- **Default applications**: Super+W opens the browser, Super+G the editor
  (in the terminal when it is a terminal editor); Super+Shift+W or the
  welcome window picks which ones from what is installed (Firefox or
  Chromium; neovim or Helix; kitty, alacritty or foot). The choice lives
  in `~/.config/moltenarch/apps.conf`; layout presets and the drop-down
  terminal follow it, and links open in the chosen browser.
- **Developer tools**: git with delta, gh, lazygit, base-devel, python,
  node, go, neovim (Super+G), tmux, ripgrep, fd, fzf, bat, eza, zoxide,
  jq, btop. Docker, clang, cmake, rustup and more are one `pacman -S` away.
- **Screen recording**: Super+Ctrl+Print starts, the same keys stop;
  recordings land in `~/Videos/Recordings`.
- **Colour picker**: Super+Shift+P copies the colour under the pointer.
- **Clipboard history**: Super+Shift+V lists what you copied and pastes
  the chosen entry back.
- **Annotated screenshots**: Ctrl+Print selects an area and opens it in
  swappy for arrows, text and blur.
- **Themes from a picture**: `moltenarch-theme-from-image photo.jpg` makes
  a theme whose accent comes from the picture and applies it.
- **Screens**: `moltenarch-display list|scale 2|extend|mirror|single`;
  Sway users can also write kanshi profiles in `~/.config/kanshi/config`.
- **Editor and multiplexer**: neovim and tmux come with MoltenArch
  defaults that follow the theme through the terminal palette; put your
  own additions in `~/.config/nvim/lua/user.lua` and `~/.tmux.conf`.
- **Firefox** follows the theme: dark chrome in Roboto Mono, the accent on
  the address bar focus, the active tab line and text selection. The
  colours reach each existing profile at the next theme change.
- **Screenshots** land in `~/Pictures/Screenshots` and on the clipboard.
