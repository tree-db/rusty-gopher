#!/usr/bin/env python3
"""Run the ordinary static HTTP lesson on :8090 inside a fresh loopback-only namespace."""
import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import signal
import socket
import subprocess
import time

SCRIPT = Path(__file__).resolve()
HERE = SCRIPT.parent
ADDR = ("127.0.0.1", 8090)
VALID_CASES = {"query-route", "methodless-post", "head", "not-found"}


ISO = runpy.run_path(str(HERE.parent/"loopback_netns.py"))
require = ISO["require"]
network_identity = ISO["network_identity"]
loopback_only = ISO["loopback_only"]


def ready(p):
    stop = time.monotonic() + 6
    while time.monotonic() < stop:
        require(p.poll() is None, f"ordinary HTTP command exited before readiness: {p.returncode}")
        try:
            with socket.create_connection(ADDR, timeout=0.15):
                return
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise ValueError("ordinary HTTP command did not listen on private loopback :8090")


def child(program, outer_namespace, out):
    inner = ISO["activate_private_loopback"](outer_namespace, ADDR)
    wire = runpy.run_path(str(HERE/"wire.py"))
    selected = [c for c in wire["CASES"] if c[0] in VALID_CASES]
    require({c[0] for c in selected} == VALID_CASES, "missing reviewed original HTTP cases")
    home = out/"home"
    home.mkdir(mode=0o700)
    env = {"PATH": "", "HOME": str(home), "TMPDIR": str(home), "LANG": "C"}
    require(shutil.which("go", path=env["PATH"]) is None, "Go present on runtime PATH")
    with (out/"original.stdout").open("wb") as stdout, (out/"original.stderr").open("wb") as stderr:
        p = subprocess.Popen([program], stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr,
                             cwd=home, env=env)
        try:
            require(os.readlink(f"/proc/{p.pid}/ns/net") == inner, "wrong command network namespace")
            ready(p)
            rows = wire["comparable"]([wire["capture"](ADDR, c) for c in selected])
            concurrent = wire["capture_production_smoke"](ADDR)
            rejections = wire["capture_original_rejections"](ADDR, out/"persistent-rejections")
            require(p.poll() is None and loopback_only(), "ordinary listener or private isolation was lost")
        finally:
            if p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=3)
    require(p.returncode == -signal.SIGTERM, f"ordinary HTTP command ended unexpectedly: {p.returncode}")
    require(not (out/"original.stdout").stat().st_size and not (out/"original.stderr").stat().st_size,
            "ordinary HTTP command wrote unexpected diagnostics")
    return {"loopback_only": True, "port": ADDR[1], "argv": [],
            "shutdown_signal": "SIGTERM", "rows": rows, "concurrent_responses": concurrent,
            "persistent_rejection_responses": rejections}


def execute(program, out, env):
    return ISO["execute"](program, SCRIPT, out, env, inputs=(HERE/"wire.py",))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("outer_namespace")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    print(json.dumps(child(args.program, args.outer_namespace, args.out), sort_keys=True))


if __name__ == "__main__":
    main()
