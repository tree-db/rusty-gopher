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
import threading
import time

HERE = Path(__file__).resolve().parent
ISO = runpy.run_path(str(HERE / "loopback_netns.py"))
ADDR = ("127.0.0.1", 8090)
SERVER_LOG_LIMIT = 64 * 1024
REPLY_LIMIT = 256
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
    try:
        while True:
            remaining = REPLY_LIMIT - len(actual)
            block = stream.recv(remaining + 1)
            if not block:
                break
            actual.extend(block[:remaining])
            demand(len(block) <= remaining, f"{name}: reply exceeded bound")
    finally:
        (out / (name + ".reply")).write_bytes(actual)
    demand(actual == expected, f"{name}: wrong reply from untouched command")
    return {"case": name, "reply_hex": actual.hex(), "server_closed": True}


def capture_server_stream(process, name, results):
    try:
        with getattr(process, name) as pipe:
            raw = pipe.read(SERVER_LOG_LIMIT + 1)
    except OSError:
        results[name] = b"", "read-error"
    else:
        results[name] = raw[:SERVER_LOG_LIMIT], "overflow" if len(raw) > SERVER_LOG_LIMIT else ""
    if results[name][1]:
        process.kill()


def retain_server_streams(out, process, readers, results):
    status = "unreaped" if process.returncode is None else str(process.returncode)
    (out / "server.status").write_text(status + "\n", encoding="ascii")
    streams, errors = {}, {}
    for name in ("stdout", "stderr"):
        reader = readers.get(name)
        if reader is None:
            getattr(process, name).close()
            data, error = b"", "reader-not-started"
        else:
            reader.join(timeout=1)
            if reader.is_alive():
                data, error = b"", "reader-timeout"
            else:
                data, error = results.get(name, (b"", "reader-no-result"))
        (out / ("server." + name)).write_bytes(data)
        streams[name] = data
        if error:
            errors[name] = error
    overflow = [name for name, error in errors.items() if error == "overflow"]
    demand(not overflow, f"server {', '.join(overflow)} exceeded {SERVER_LOG_LIMIT} bytes "
                         "(saved bounded server streams and exit status)")
    demand(not errors, f"incomplete server output capture: {errors}")
    return streams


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
    readers, captured = {}, {}
    try:
        # Read both pipes during the exchanges; each asks for one byte past its cap.
        for stream in ("stdout", "stderr"):
            worker = threading.Thread(target=capture_server_stream, args=(p, stream, captured), daemon=True)
            worker.start()
            readers[stream] = worker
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
        try:
            if p.poll() is None:
                p.terminate()
                used_term = True
            try:
                p.wait(timeout=2)
            except subprocess.TimeoutExpired:
                escalated = True
                p.kill()
                p.wait(timeout=2)
        finally:
            streams = retain_server_streams(out, p, readers, captured)
    demand(used_term and not escalated and p.returncode == -signal.SIGTERM, "expected runner SIGTERM shutdown")
    demand(not any(streams.values()), "unexpected stdout or stderr from the server")
    return {"same_private_namespace": True, "loopback_only": True, "port": ADDR[1], "argv": [],
            "go_on_path": False, "termination": "runner-SIGTERM", "server_status": p.returncode, "cases": rows}


if __name__ == "__main__":
    demand(len(sys.argv) == 4, "use the existing loopback_netns executor, not a host listener")
    binary, outer_ns, output = sys.argv[1:]
    print(json.dumps(child(Path(binary), outer_ns, Path(output)), sort_keys=True))
