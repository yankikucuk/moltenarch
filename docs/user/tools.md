# Everyday tools

- **Welcome window** (application menu, or automatically at login until you
  turn it off): installer on the live system, theme picker, key list, Wi-Fi,
  sound, look and feel, terminal, and a count of pending updates with an
  *Update* button that runs `sudo pacman -Syu` in a terminal.
- **Network**: the bar shows the connection (Wi-Fi name or wired address)
  with live upload and download rates; clicking it opens the Wi-Fi picker,
  also on Super+N.
- **Sound**: the bar shows the volume; click for the mixer (pavucontrol),
  right-click to mute. Media keys work out of the box.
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
