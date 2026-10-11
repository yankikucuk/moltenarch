#!/usr/bin/env python3
"""Drive a QEMU serial console served on a unix socket.

A small replacement for expect for the tests that need to type into a
text-mode program running in the guest: it connects to the socket QEMU opens
with `-serial unix:PATH,server,nowait`, waits for patterns and sends keys.
Working on the socket directly avoids a pseudo-terminal in between, which
proved fragile under heavy output.

Used as a library by drive-install.py; `python3 serial_console.py SOCKET
PATTERN` waits for one pattern and prints the transcript.
"""

from __future__ import annotations

import re
import socket
import sys
import time

ANSI_ESCAPES = re.compile(rb"\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[()][A-Za-z0-9]")


class SerialConsole:
    """One connection to a guest's serial console."""

    def __init__(self, socket_path: str, transcript_path: str | None = None) -> None:
        self.connection = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.connection.connect(socket_path)
        self.connection.settimeout(0.5)
        self.buffer = b""
        self._consumed = 0  # cleaned-text offset of the last match
        self.transcript = open(transcript_path, "ab") if transcript_path else None

    def close(self) -> None:
        self.connection.close()
        if self.transcript:
            self.transcript.close()

    def _read_available(self) -> bool:
        """Pull whatever the guest sent; returns False when the socket closed."""
        try:
            data = self.connection.recv(65536)
        except socket.timeout:
            return True
        if not data:
            return False
        if self.transcript:
            self.transcript.write(data)
            self.transcript.flush()
        self.buffer += data
        # Keep the match window bounded; patterns are short.
        if len(self.buffer) > 1 << 20:
            self.buffer = self.buffer[-(1 << 19):]
        return True

    def expect(self, pattern: str, timeout: float) -> str:
        """Wait until the cleaned output matches the regular expression.

        Terminal escape sequences are stripped before matching so that a
        text-mode program's styling does not split the words being looked
        for. Returns the first capture group when the pattern has one, else
        the whole match. Raises TimeoutError or ConnectionError.
        """
        compiled = re.compile(pattern.encode())
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            if not self._read_available():
                raise ConnectionError(f"serial connection closed while waiting for {pattern!r}")
            cleaned = ANSI_ESCAPES.sub(b"", self.buffer)
            match = compiled.search(cleaned, self._consumed)
            if match:
                # Later waits start after this match, but the text that
                # arrived with it (the rest of a screen) stays searchable:
                # dropping the whole buffer lost lines rendered in the same
                # frame as the one matched.
                self._consumed = match.end()
                if len(self.buffer) > 1 << 20:
                    self.buffer = b""
                    self._consumed = 0
                found = match.group(1) if match.groups() else match.group(0)
                return found.decode("utf-8", "replace")
        raise TimeoutError(f"timed out after {timeout:.0f}s waiting for {pattern!r}")

    def send(self, text: str, delay: float = 0.05) -> None:
        """Type text; a short pause per chunk keeps text-mode programs in step."""
        self.connection.sendall(text.encode())
        time.sleep(delay)

    def drain(self, seconds: float) -> None:
        """Read and discard output for a while (lets a screen settle)."""
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            if not self._read_available():
                raise ConnectionError("serial connection closed")
        self.buffer = b""
        self._consumed = 0


def main() -> None:
    if len(sys.argv) != 3:
        sys.exit("usage: serial_console.py <socket> <pattern>")
    console = SerialConsole(sys.argv[1])
    print(console.expect(sys.argv[2], 300))


if __name__ == "__main__":
    main()
