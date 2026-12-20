#!/usr/bin/env python3
"""Drive the unchanged TCP Server lesson inside a verified private namespace."""
import argparse
import base64
import json
import os
from pathlib import Path
import re
import runpy
import signal
import socket
import subprocess
import threading
import time

ISO = runpy.run_path(str(Path(__file__).with_name("loopback_netns.py")))
require = ISO["require"]
ADDR = ("127.0.0.1", 8090)
STOP = 5


def b64(data):
    return base64.b64encode(data).decode("ascii")


def open_connection(p):
    deadline = time.monotonic() + STOP
    while time.monotonic() < deadline:
        require(p.poll() is None, f"TCP listener exited early: {p.returncode}")
        try:
            return socket.create_connection(ADDR, timeout=0.2)
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise ValueError("unchanged lesson did not accept on isolated :8090")


def read_reply(c,timeout=2):
    c.settimeout(timeout)
    data = bytearray()
    while True:
        batch = c.recv(8192)
        if not batch:
            return bytes(data)
        data.extend(batch)
        require(len(data) <= 32768, "unbounded TCP reply")


def exchange(c,request,*,half_close=False,timeout=2):
    c.settimeout(timeout)
    c.sendall(request)
    if half_close:
        c.shutdown(socket.SHUT_WR)
    return read_reply(c,timeout)


def trial(p, rows, name, request, expected, *, half_close=False):
    require(request.endswith(b"\n") != half_close, f"{name}: wrong client close policy")
    with open_connection(p) as c:
        got = exchange(c,request,half_close=half_close)
    require(got == expected, f"{name}: response differs at isolated port")
    rows[name] = {"sent": [b64(request)], "recv": b64(got), "server_eof": True,
                  "client_half_closed": half_close}


def test_delimiter_oracle():
    # A socketpair mutates the peer to wait for client EOF, not newline.
    # No listener, external endpoint, or actual program is involved.
    rows=[]
    for name, request in (("single-line",b"first\n"),("two-lines",b"first\nsecond\n")):
        client, peer = socket.socketpair()
        received = threading.Event()
        replied = threading.Event()
        errors=[]
        def waits_for_eof():
            try:
                with peer:
                    peer.settimeout(3)
                    data=bytearray()
                    while True:
                        chunk=peer.recv(64)
                        if not chunk:
                            break
                        data.extend(chunk)
                        require(len(data)<=len(request),"synthetic peer received unexpected bytes")
                        if data==request:
                            received.set()
                    require(data==request,"synthetic peer did not receive the complete request")
                    peer.sendall(b"ACK: "+data.split(b"\n",1)[0].upper()+b"\n")
                    replied.set()
            except (OSError,ValueError) as err:
                errors.append(err)
        worker=threading.Thread(target=waits_for_eof,daemon=True)
        worker.start()
        try:
            with client:
                try:
                    exchange(client,request,timeout=0.15)
                except TimeoutError:
                    require(received.wait(1) and not replied.is_set(),
                            "timeout did not isolate the deliberate wait-for-EOF behavior")
                else:
                    raise ValueError("delimiter check accepted an EOF-dependent peer")
                # The *old* probe's half-close would make the same wrong
                # implementation send the expected ACK and server EOF.
                client.shutdown(socket.SHUT_WR)
                require(read_reply(client)==b"ACK: FIRST\n" and replied.wait(1),
                        "synthetic half-close control did not exhibit the old false pass")
        finally:
            worker.join(timeout=3)
        require(not worker.is_alive() and not errors,f"EOF oracle control failed: {errors!r}")
        rows.append({"request":name,"write_open_timeout":True,"old_half_close_ack_and_eof":True})
    return rows


def stderr_snapshot(path):
    # Only one short timestamped line is expected in all nine cases.
    with path.open("rb") as file:
        data = file.read(257)
    require(len(data) <= 256, "unbounded TCP stderr")
    return data


def parse_eof_diagnostic(raw):
    stamp = re.fullmatch(rb"[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} (.*)\n", raw)
    require(stamp is not None and stamp[1] == b"Read error: EOF",
            "expected exactly the one actual incomplete request EOF diagnostic")
    return stamp[1].decode("ascii")


def capture_eof_diagnostic(read_stderr, close_incomplete_request):
    require(read_stderr() == b"", "TCP stderr is not empty immediately before partial EOF")
    close_incomplete_request()
    # The original logs synchronously before closing this connection. The
    # client has already observed server EOF, so no eventual polling is valid.
    raw = read_stderr()
    parse_eof_diagnostic(raw)
    return raw


def require_same_diagnostic(read_stderr, captured, stage):
    require(read_stderr() == captured, f"TCP stderr changed after partial EOF: {stage}")


def test_eof_diagnostic_oracle():
    diagnostic = b"2026/01/01 00:00:00 Read error: EOF\n"
    stderr = bytearray()

    def read_stderr():
        return bytes(stderr)

    def write_diagnostic():
        stderr.extend(diagnostic)

    def rejects(check, expected):
        try:
            check()
        except ValueError as err:
            require(str(err) == expected, f"wrong synthetic TCP diagnostic refusal: {err}")
        else:
            raise ValueError("TCP diagnostic oracle accepted the synthetic wrong stage")

    captured = capture_eof_diagnostic(read_stderr, write_diagnostic)
    require_same_diagnostic(read_stderr, captured, "ordinary response")
    # If the ordinary request logged the same line and the incomplete
    # request did nothing, the retired final-only regex would accept it.
    require(parse_eof_diagnostic(read_stderr()) == "Read error: EOF", "old final check control")
    rejects(lambda: capture_eof_diagnostic(read_stderr, lambda: None),
            "TCP stderr is not empty immediately before partial EOF")
    stderr.clear()
    rejects(lambda: capture_eof_diagnostic(read_stderr, lambda: None),
            "expected exactly the one actual incomplete request EOF diagnostic")
    write_diagnostic()
    require(parse_eof_diagnostic(read_stderr()) == "Read error: EOF", "late final check control")
    write_diagnostic()
    rejects(lambda: require_same_diagnostic(read_stderr, captured, "ordinary response"),
            "TCP stderr changed after partial EOF: ordinary response")
    return {"at_partial_eof_accepted": True, "ordinary_early_refused": True,
            "ordinary_late_refused": True, "later_duplicate_refused": True}


def trial_partial_eof(p, rows, read_stderr):
    name = "partial-eof"
    request = b"partial EOF"
    require(read_stderr() == b"", "TCP stderr is not empty before the partial request")
    with open_connection(p) as c:
        c.sendall(request)
        c.settimeout(0.08)
        try:
            raise ValueError(f"TCP sent or closed before partial EOF: {c.recv(1)!r}")
        except TimeoutError:
            pass

        def close_incomplete_request():
            c.shutdown(socket.SHUT_WR)
            require(read_reply(c) == b"", f"{name}: unexpectedly sent a reply")

        captured = capture_eof_diagnostic(read_stderr, close_incomplete_request)
    rows[name] = {"sent": [b64(request)], "recv": b64(b""), "server_eof": True,
                  "client_half_closed": True}
    return captured


def child(program, outer_namespace, out):
    inner = ISO["activate_private_loopback"](outer_namespace, ADDR)
    env = {"PATH": "", "HOME": str(out), "TMPDIR": str(out), "LANG": "C", "TZ": "UTC"}
    rows = {}
    op, ep = out/"original.stdout", out/"original.stderr"

    def read_stderr():
        return stderr_snapshot(ep)

    with op.open("wb") as stdout, ep.open("wb") as stderr:
        p = subprocess.Popen([program], cwd=out, env=env, stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr)
        try:
            require(os.readlink(f"/proc/{p.pid}/ns/net") == inner, "TCP command escaped its namespace")
            # Use a real request as readiness. An empty connection would alter the EOF log.
            trial(p, rows, "ascii", b" hello world \t\r\n", b"ACK: HELLO WORLD\n")
            trial(p, rows, "unicode", "\u3000groß σ é\u2005\n".encode(), "ACK: GROß Σ É\n".encode())
            trial(p, rows, "malformed-utf8", b" a\xff\xc2b\x00 \n", b"ACK: A\xef\xbf\xbd\xef\xbf\xbdB\x00\n")
            trial(p, rows, "large-line", b"a"*16000+b"\n", b"ACK: "+b"A"*16000+b"\n")
            trial(p, rows, "first-line-only", b"first\nsecond\n", b"ACK: FIRST\n")
            trial(p, rows, "empty-line", b" \t\r\n", b"ACK: \n")
            captured = trial_partial_eof(p, rows, read_stderr)
            with open_connection(p) as first:
                first.settimeout(2)
                first.sendall(b"split")
                # This independent client must succeed while first has no delimiter.
                # A serial implementation would block on the outstanding first connection.
                trial(p, rows, "independent-while-split-held", b"second client\n", b"ACK: SECOND CLIENT\n")
                require_same_diagnostic(read_stderr, captured, "independent-while-split-held")
                first.settimeout(0.08)
                try:
                    raise ValueError(f"TCP sent or closed before delimiter: {first.recv(1)!r}")
                except TimeoutError:
                    pass
                got = exchange(first,b" packets\n")
                require(got == b"ACK: SPLIT PACKETS\n", "continuation of parked TCP request differs")
                rows["split"] = {"sent": [b64(b"split"), b64(b" packets\n")], "recv": b64(got),
                                 "server_eof": True, "client_half_closed": False,
                                 "before_second_chunk": "independent-while-split-held"}
            require_same_diagnostic(read_stderr, captured, "split")
            require(ISO["loopback_only"]() and p.poll() is None, "TCP listener/isolation lost before controlled shutdown")
        finally:
            if p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=2)
    require(p.returncode == -signal.SIGTERM, f"wrong TCP exit status: {p.returncode}")
    require(op.read_bytes() == b"", "TCP listener unexpectedly wrote stdout")
    require_same_diagnostic(read_stderr, captured, "controlled shutdown")
    return {"loopback_only": True, "address": list(ADDR), "completed_rows": rows,
            "shutdown_signal": "SIGTERM", "log_without_timestamp": parse_eof_diagnostic(captured),
            "eof_diagnostic_checkpoint": {
                "case": "partial-eof", "empty_before_half_close": True,
                "present_when_server_eof_observed": True,
                "unchanged_after": ["independent-while-split-held", "split", "SIGTERM"],
            }}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("outer_namespace")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    print(json.dumps(child(args.program, args.outer_namespace, args.out), sort_keys=True))
