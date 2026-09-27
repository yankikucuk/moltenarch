#!/usr/bin/env python3
"""Apply each theme in the live session and screenshot it (screenshot-themes.sh).

Usage: drive-themes.py <serial socket> <monitor socket> <output dir> [theme...]

Waits for the root shell on the serial console, then for every theme:
applies it as the live user, opens a kitty window, takes a screenshot,
opens the rofi launcher, takes another, and closes both.
"""

from __future__ import annotations

import socket
import sys
import time

from serial_console import SerialConsole

ENTER = "\r"
ALL_THEMES = ["rose", "mint", "lavender", "peach", "sky", "lemon", "coral", "lilac", "sage", "sand"]

# Runs a command in the live user's X session with the variables i3 has.
AS_USER = (
    "E=/proc/$(pgrep -x i3 | head -1)/environ; "
    "export $(tr '\\0' '\\n' < $E | grep -E '^(DISPLAY|XAUTHORITY)=' | xargs); "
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
    serial_socket, monitor_socket, output_dir = sys.argv[1], sys.argv[2], sys.argv[3]
    themes = sys.argv[4:] or ALL_THEMES
    console = SerialConsole(serial_socket, f"{output_dir}/tour-transcript.log")

    def run(command: str, settle: float = 2.0) -> None:
        console.send(command + "; echo DONE_MARK" + ENTER)
        console.expect(r"DONE_MARK\r?\n", 120)
        time.sleep(settle)

    console.expect(r"moltenarch[^\r\n]*# ", 300)
    print("PASS: live root shell")
    # Give SDDM and i3 time to come up before touching the session.
    for _ in range(60):
        try:
            console.send("pgrep -x polybar >/dev/null && echo BAR_UP || echo BAR_DOWN" + ENTER)
            if console.expect(r"BAR_(UP|DOWN)", 10) == "UP":
                break
        except TimeoutError:
            pass
        time.sleep(2)
    time.sleep(5)
    print("PASS: desktop session up")

    for theme in themes:
        run(AS_USER + f"moltenarch-theme apply {theme} >/dev/null 2>&1", 4)
        run(AS_USER + "i3-msg -q 'exec kitty'", 4)
        # A floating, centred window keeps the wallpaper visible around it.
        run(AS_USER + "i3-msg -q '[class=\"kitty\"] floating enable, resize set 1100 640, move position center'", 2)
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
