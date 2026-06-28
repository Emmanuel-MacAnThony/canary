#!/usr/bin/env python3
"""
Cycles the test server through states so you can watch Canary's UI react.

Each state runs long enough for the monitor to fire 2-3 times (interval=20s).
"""

import time
import sys

MODE_FILE = "/tmp/canary-test-mode"

CYCLE = [
    ("normal",   45, "UP      — fast 200"),
    ("slow",     60, "DEGRADED — 4s response (above 3s threshold)"),
    ("normal",   45, "UP      — recovered"),
    ("error",    60, "DOWN    — 500 errors"),
    ("normal",   45, "UP      — recovered"),
    ("timeout",  70, "DOWN    — hanging (ping timeout)"),
    ("normal",   45, "UP      — recovered"),
    ("veryslow", 60, "DEGRADED — 8s response"),
    ("normal",   45, "UP      — stable again"),
]

def set_mode(mode: str):
    with open(MODE_FILE, "w") as f:
        f.write(mode)

def run():
    print("=== Canary state cycler ===")
    print("Watch http://localhost:3000  (auto-refreshes every 30s, or hit refresh)")
    print("Ctrl-C to stop and reset to normal\n")

    try:
        for mode, duration, label in CYCLE:
            set_mode(mode)
            print(f"→  [{mode:<10}]  {label}  ({duration}s)")
            for remaining in range(duration, 0, -5):
                sys.stdout.write(f"\r   {remaining:3d}s remaining   ")
                sys.stdout.flush()
                time.sleep(min(5, remaining))
            print()

        print("\n✓ Cycle complete — resetting to normal")
        set_mode("normal")

    except KeyboardInterrupt:
        print("\n\nInterrupted — resetting to normal")
        set_mode("normal")

if __name__ == "__main__":
    run()
