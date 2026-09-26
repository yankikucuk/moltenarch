# 3. i3wm first, Sway second

Date: 2026-09-26. Status: accepted.

## Context

The product is a window-manager distribution with a desktop-environment-like
experience. The quality bar is the premium tier of Archcraft: rich themes,
consistent visuals, everything wired up out of the box.

## Decision

i3wm is the mandatory first edition. Sway is the second: it uses an
i3-compatible configuration language and the same keybindings, and it
covers Wayland. Theme and script infrastructure (bars, launchers,
notifications, colour schemes) is shared between the two.

## Consequences

- Shared components live in a common package; per-WM packages contain only
  what differs.
- X11 and Wayland both stay supported in the base image.
- Further window managers are a post-MVP decision.
