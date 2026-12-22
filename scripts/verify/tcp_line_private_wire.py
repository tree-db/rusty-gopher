#!/usr/bin/env python3
"""Run ordinary original TCP lesson exchanges inside verified private loopback."""

from contextlib import ExitStack
import json
import os
from pathlib import Path
import runpy
import signal
import socket
import subprocess
import sys
import time

HERE = Path(__file__).resolve().parent
ISO = runpy.run_path(str(HERE / "loopback_netns.py"))
ADDR = ("127.0.0.1", 8090)
CASES = (
    ("ascii", b"  hello world\t\r\n", b"ACK: HELLO WORLD\n"),
    ("unicode", "\u3000groß σ é\u2005\n".encode("utf-8"), "ACK: GROß Σ É\n".encode("utf-8")),
    ("separate-client", b" next line \n", b"ACK: NEXT LINE\n"),
)


def demand(ok, detail):
    if not ok:
        raise ValueError(detail)


def ready(process, deadline):
    # Do not generate a probe EOF: the first successful connection carries
    # an actual request. Refused connects are allowed only during startup.
    while time.monotonic() < deadline:
        demand(process.poll() is None, "original listener exited before readiness")
        try:
            stream = socket.create_connection(ADDR, timeout=0.25)
            stream.settimeout(2)
            return stream
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise TimeoutError("native listener did not become ready on private loopback")


def read_reply(stream, name, expected, out):
    actual = bytearray()
    while True:
        block = stream.recv(256)
        if not block:
            break
        actual.extend(block)
        demand(len(actual) <= 256, f"{name}: reply exceeded bound")
    (out / (name + ".reply")).write_bytes(actual)
    demand(actual == expected, f"{name}: wrong reply from untouched command")
    return {"case": name, "reply_hex": actual.hex(), "server_closed": True}


def child(program, outer, out):
    inner = ISO["activate_private_loopback"](outer, ADDR)
    home = out / "home"
    home.mkdir(mode=0o700)
    child_env = {"PATH": "", "HOME": str(home), "TZ": "UTC", "LC_ALL": "C.UTF-8"}
    # This direct wildcard command is reached only after the inherited
    # private namespace has proved it contains just its own loopback.
    # Inherit the executor process group so local timeout cleanup includes this child.
    p = subprocess.Popen([program], stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                         stderr=subprocess.PIPE, cwd=home, env=child_env)
    rows = []
    used_term = False
    escalated = False
    try:
        demand(os.readlink(f"/proc/{p.pid}/ns/net") == inner, "wrong program network namespace")
        name, request, expected = CASES[0]
        with ready(p, time.monotonic() + 4) as sock:
            sock.sendall(request)
            rows.append(read_reply(sock, name, expected, out))
        # Two more ordinary complete requests on separate client sockets.
        # No partial EOF, oversized input, stalled peer or bind conflict.
        with ExitStack() as stack:
            clients = []
            for name, request, expected in CASES[1:]:
                sock = stack.enter_context(socket.create_connection(ADDR, timeout=2))
                sock.settimeout(2)
                sock.sendall(request)
                clients.append((sock, name, expected))
            for sock, name, expected in clients:
                rows.append(read_reply(sock, name, expected, out))
        demand(p.poll() is None and ISO["loopback_only"](), "listener did not remain live or isolated")
    finally:
        if p.poll() is None:
            p.terminate()
            used_term = True
        try:
            stdout, stderr = p.communicate(timeout=2)
        except subprocess.TimeoutExpired:
            escalated = True
            p.kill()
            stdout, stderr = p.communicate(timeout=2)
        (out / "server.stdout").write_bytes(stdout)
        (out / "server.stderr").write_bytes(stderr)
        (out / "server.status").write_text(f"{p.returncode}\n", encoding="ascii")
    demand(used_term and not escalated and p.returncode == -signal.SIGTERM, "expected runner SIGTERM shutdown")
    demand(stdout == b"" and stderr == b"", "unexpected stdout or stderr from the server")
    return {"same_private_namespace": True, "loopback_only": True, "port": ADDR[1], "argv": [],
            "go_on_path": False, "termination": "runner-SIGTERM", "server_status": p.returncode, "cases": rows}


if __name__ == "__main__":
    demand(len(sys.argv) == 4, "use the existing loopback_netns executor, not a host listener")
    binary, outer_ns, output = sys.argv[1:]
    print(json.dumps(child(Path(binary), outer_ns, Path(output)), sort_keys=True))
