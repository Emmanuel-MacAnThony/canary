#!/usr/bin/env python3
"""
Canary test server — controllable via a mode file.

Write a mode string to /tmp/canary-test-mode to change behaviour:
  normal   → 200 OK immediately
  slow     → sleeps 4s then 200 (triggers DEGRADED if threshold < 4000ms)
  veryslow → sleeps 8s then 200
  timeout  → hangs forever (triggers ping timeout)
  error    → 500 Internal Server Error
  down     → refuse / no response (stop the process instead)

Usage:
  python3 testserver/main.py          # starts on :9090
  echo normal  > /tmp/canary-test-mode
  echo slow    > /tmp/canary-test-mode
  echo timeout > /tmp/canary-test-mode
  echo error   > /tmp/canary-test-mode
"""

import http.server
import time
import os
import json

MODE_FILE = "/tmp/canary-test-mode"
PORT = 9090


def get_mode() -> str:
    try:
        return open(MODE_FILE).read().strip()
    except FileNotFoundError:
        return "normal"


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        mode = get_mode()

        if mode == "slow":
            time.sleep(4)
            self._respond(200, "OK (slow 4s)")
        elif mode == "veryslow":
            time.sleep(8)
            self._respond(200, "OK (very slow 8s)")
        elif mode == "timeout":
            time.sleep(60)  # hang longer than any reasonable ping timeout
        elif mode == "error":
            self._respond(500, "Internal Server Error")
        else:
            self._respond(200, "OK")

    def _respond(self, code: int, body: str):
        payload = json.dumps({"status": body, "mode": get_mode()}).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, fmt, *args):
        mode = get_mode()
        print(f"[testserver] {self.address_string()} {fmt % args}  (mode={mode})")


if __name__ == "__main__":
    # reset to normal on startup
    open(MODE_FILE, "w").write("normal")
    httpd = http.server.HTTPServer(("", PORT), Handler)
    print(f"[testserver] Listening on http://localhost:{PORT}  (mode file: {MODE_FILE})")
    httpd.serve_forever()
