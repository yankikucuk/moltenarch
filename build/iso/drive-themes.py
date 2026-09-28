#!/usr/bin/env python3
"""Apply each theme in the live session and screenshot it (screenshot-themes.sh).

Usage: drive-themes.py <serial socket> <monitor socket> <output dir> <session> [theme...]

<session> is i3, sway or bspwm; anything but i3 makes the live system
re-login into that session first. Then, for every theme: apply it as the
live user, open a kitty window, screenshot, open the launcher, screenshot,
close both.
"""

from __future__ import annotations

import socket
import sys
import time

from serial_console import SerialConsole

ENTER = "\r"
ALL_THEMES = ["rose", "mint", "lavender", "peach", "sky", "lemon", "coral", "lilac", "sage", "sand"]

# Runs a command in the live user's session with the variables the window
# manager has (DISPLAY and XAUTHORITY on X11, WAYLAND_DISPLAY and SWAYSOCK
# on sway).
def as_user(session: str) -> str:
    # sway does not carry WAYLAND_DISPLAY and SWAYSOCK in its own environment
    # (it sets them for the programs it starts), so the bar's environment is
    # read instead.
    process = {"i3": "i3", "sway": "waybar", "bspwm": "bspwm"}[session]
    return (
        f"E=/proc/$(pgrep -x {process} | head -1)/environ; "
        "export $(tr '\\0' '\\n' < $E | grep -E '^(DISPLAY|XAUTHORITY|WAYLAND_DISPLAY|SWAYSOCK|DBUS_SESSION_BUS_ADDRESS)=' | xargs); "
        "export XDG_RUNTIME_DIR=/run/user/$(id -u liveuser); "
        "sudo -E -H -u liveuser "
    )


def monitor(monitor_socket: str, command: str) -> None:
    connection = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    connection.connect(monitor_socket)
    connection.settimeout(2)
    try:
        connection.recv(4096)
    except socket.timeout:
        pass
    connection.sendall((command + "\n").encode())
    time.sleep(1.5)
    connection.close()


def main() -> int:
    serial_socket, monitor_socket, output_dir, session = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
    themes = sys.argv[5:] or ALL_THEMES
    AS_USER = as_user(session)
    bar = {"i3": "polybar", "sway": "waybar", "bspwm": "polybar"}[session]
    console = SerialConsole(serial_socket, f"{output_dir}/tour-transcript.log")

    def run(command: str, settle: float = 2.0) -> None:
        console.send(command + "; echo DONE_MARK" + ENTER)
        console.expect(r"DONE_MARK\r?\n", 120)
        time.sleep(settle)

    console.expect(r"moltenarch[^\r\n]*# ", 300)
    print("PASS: live root shell")
    if session != "i3":
        entry = {"sway": "moltenarch-sway", "bspwm": "moltenarch-bspwm"}[session]
        run(f"sed -i 's/^Session=.*/Session={entry}/' /etc/sddm.conf.d/10-moltenarch-live.conf; systemctl restart sddm", 20)
        print(f"PASS: switched to the {session} session")
    # Give SDDM and i3 time to come up before touching the session.
    for _ in range(60):
        try:
            console.send(f"pgrep -x {bar} >/dev/null && echo BAR_UP || echo BAR_DOWN" + ENTER)
            if console.expect(r"BAR_(UP|DOWN)", 10) == "UP":
                break
        except TimeoutError:
            pass
        time.sleep(2)
    time.sleep(5)
    print("PASS: desktop session up")
    # The welcome window opens a few seconds after login; wait for it, then
    # close it so the screenshots show the desktop, the terminal and the
    # launcher only.
    for _ in range(20):
        console.send("pgrep -f moltenarch-welcome >/dev/null && echo WELCOME_UP || echo WELCOME_DOWN" + ENTER)
        if console.expect(r"WELCOME_(UP|DOWN)", 10) == "UP":
            break
        time.sleep(2)
    time.sleep(4)
    run("pkill -f moltenarch-welcome || true", 2)

    for theme in themes:
        run(AS_USER + f"moltenarch-theme apply {theme} >/dev/null 2>&1", 4)
        if session == "sway":
            run(AS_USER + "swaymsg -q 'exec kitty'", 5)
            run(AS_USER + "swaymsg -q '[app_id=kitty] floating enable, resize set 1100 640, move position center'", 3)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}.png -f png")
            run(AS_USER + "swaymsg -q 'exec moltenarch-launcher'", 10)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}-launcher.png -f png")
            run(AS_USER + "pkill -x fuzzel; swaymsg -q '[app_id=kitty] kill'", 1)
        elif session == "bspwm":
            # SHELL is reset so kitty runs the live user's bash, not root's shell.
            run(AS_USER + "env SHELL=/bin/bash setsid kitty >/dev/null 2>&1 &", 4)
            run(AS_USER + "bspc node focused -t floating; xdotool getactivewindow windowsize 1100 640 windowmove 410 240", 2)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}.png -f png")
            run(AS_USER + "setsid moltenarch-launcher >/dev/null 2>&1 &", 4)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}-launcher.png -f png")
            run(AS_USER + "xdotool key Escape; bspc node -c", 1)
        else:
            run(AS_USER + "i3-msg -q 'exec kitty'", 5)
            # A floating, centred window keeps the wallpaper visible around it.
            run(AS_USER + "i3-msg -q '[class=\"kitty\"] floating enable, resize set 1100 640, move position center'", 3)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}.png -f png")
            run(AS_USER + "i3-msg -q 'exec moltenarch-launcher'", 4)
            monitor(monitor_socket, f"screendump {output_dir}/{theme}-launcher.png -f png")
            run(AS_USER + "xdotool key Escape", 1)
            run(AS_USER + "i3-msg -q '[class=\"kitty\"] kill'", 1)
        print(f"PASS: {theme}")
    console.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
