#!/usr/bin/env python3
"""Exercise the unchanged Context command in a verified private loopback."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import runpy
import selectors
import shutil
import signal
import socket
import struct
import subprocess
import termios
import time

SCRIPT = Path(__file__).resolve()
ISO = runpy.run_path(str(SCRIPT.parents[1]/"loopback_netns.py"))
require = ISO["require"]
ADDR = ("127.0.0.1", 8090)
REQUEST = b"GET /hello HTTP/1.1\r\nHost: local\r\nConnection: close\r\n\r\n"
START = b"server: hello handler started\n"
CANCEL = b"server: context canceled\n"
END = b"server: hello handler ended\n"
CASE_NAMES = ("full-close", "half-close", "concurrent-uncanceled")
LOG_CAP = 8192
MISSING = REQUEST.replace(b"/hello", b"/not-registered", 1)
MISSING_REPLY = (404, {"content-length": "19", "content-type": "text/plain; charset=utf-8",
                       "x-content-type-options": "nosniff"}, b"404 page not found\n")
CANCEL_REPLY = (500, {"content-length": "17", "content-type": "text/plain; charset=utf-8",
                      "x-content-type-options": "nosniff"}, b"context canceled\n")


class Process:
    def __init__(self, program, home, out):
        env = {"PATH": "", "HOME": str(home), "TMPDIR": str(home), "LANG": "C"}
        require(shutil.which("go", path=env["PATH"]) is None, "Go present on runtime PATH")
        self.out = out
        self.p = subprocess.Popen([program], cwd=home, env=env, stdin=subprocess.DEVNULL,
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        self.selector = selectors.DefaultSelector()
        self.selector.register(self.p.stdout, selectors.EVENT_READ, "stdout")
        self.selector.register(self.p.stderr, selectors.EVENT_READ, "stderr")
        self.raw = {"stdout": bytearray(), "stderr": bytearray()}
        self.pending = bytearray()

    def line(self, expected, timeout=3):
        deadline = time.monotonic() + timeout
        while b"\n" not in self.pending:
            remaining = deadline - time.monotonic()
            require(remaining > 0, f"missing original Context line {expected!r}")
            for key, _ in self.selector.select(remaining):
                part = os.read(key.fd, 4096)
                if not part:
                    self.selector.unregister(key.fileobj)
                    require(key.data != "stdout", "Context stdout closed before expected event")
                    continue
                self.raw[key.data].extend(part)
                require(len(self.raw[key.data]) <= LOG_CAP, "unbounded Context log")
                if key.data == "stdout":
                    self.pending.extend(part)
        line, _, tail = self.pending.partition(b"\n")
        self.pending[:] = tail
        require(line + b"\n" == expected, f"unexpected Context log {line!r}, expected {expected!r}")

    def stdout_queued(self):
        return struct.unpack("=i", fcntl.ioctl(self.p.stdout.fileno(), termios.FIONREAD,
                                               struct.pack("=i", 0)))[0]

    def fill_stdout(self):
        reader = self.p.stdout.fileno()
        capacity = fcntl.fcntl(reader, fcntl.F_GETPIPE_SZ)
        require(not self.pending and self.stdout_queued() == 0 and 0 < capacity <= 1024*1024,
                "stdout is not an empty, bounded pipe")
        marker = b"#" * capacity
        # Open a distinct nonblocking writer for the test. Never change the
        # original command's stdout descriptor or its blocking mode.
        writer = os.open(f"/proc/self/fd/{reader}", os.O_WRONLY | os.O_NONBLOCK | os.O_CLOEXEC)
        try:
            sent = 0
            while sent < capacity:
                sent += os.write(writer, marker[sent:])
        finally:
            os.close(writer)
        require(self.stdout_queued() == capacity, "failed to saturate stdout")
        return marker

    def drain_marker(self, marker):
        remaining = len(marker)
        while remaining:
            part = os.read(self.p.stdout.fileno(), min(remaining, 4096))
            require(part and part == marker[:len(part)], "unexpected stdout pressure-marker bytes")
            remaining -= len(part)

    def close(self):
        try:
            if self.p.poll() is None:
                self.p.terminate()
            try:
                stdout, stderr = self.p.communicate(timeout=3)
            except subprocess.TimeoutExpired:
                self.p.kill()
                stdout, stderr = self.p.communicate(timeout=3)
            self.raw["stdout"].extend(stdout)
            self.raw["stderr"].extend(stderr)
            for name, data in self.raw.items():
                (self.out/f"original.{name}").write_bytes(data[:LOG_CAP])
            require(all(len(v) <= LOG_CAP for v in self.raw.values()), "unbounded Context log")
        finally:
            self.selector.close()


def ready(child):
    deadline = time.monotonic() + 5
    while time.monotonic() < deadline:
        require(child.p.poll() is None, "Context exited before loopback readiness")
        try:
            with socket.create_connection(ADDR, timeout=0.15):
                return
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise ValueError("Context did not listen on private loopback :8090")


def response(sock):
    raw = bytearray()
    while part := sock.recv(8192):
        raw.extend(part)
        require(len(raw) <= 65536, "unbounded Context response")
    head, end, body = bytes(raw).partition(b"\r\n\r\n")
    require(end, "missing Context response header boundary")
    status, *lines = head.split(b"\r\n")
    fields = dict((k.lower(), v.strip()) for k, v in (line.split(b":", 1) for line in lines))
    keys = (b"content-length", b"content-type", b"x-content-type-options")
    return int(status.split()[1]), {k.decode(): fields[k].decode() for k in keys if k in fields}, body


def backpressured_stdout(process):
    marker = process.fill_stdout()
    with socket.create_connection(ADDR, timeout=3) as blocked:
        try:
            blocked.sendall(REQUEST)
            # Give an already-ready server a chance to dispatch this request
            # before the independent one. No stdout is drained in this window.
            time.sleep(0.25)
            require(process.p.poll() is None and process.stdout_queued() == len(marker),
                    "stdout pressure was lost before the independent request")
            with socket.create_connection(ADDR, timeout=3) as independent:
                independent.sendall(MISSING)
                try:
                    status, headers, body = response(independent)
                except TimeoutError as err:
                    raise ValueError("independent no-log request blocked behind full stdout") from err
            require((status, headers, body) == MISSING_REPLY, "wrong independent no-log 404")
            require(process.stdout_queued() == len(marker), "drained stdout before independent response")
        finally:
            process.drain_marker(marker)
        process.line(START)
        blocked.shutdown(socket.SHUT_WR)
        canceled = response(blocked)
        process.line(CANCEL)
        process.line(END)
        require(canceled == CANCEL_REPLY, f"wrong cancellation after draining stdout: {canceled!r}")
    return dict(pipe_capacity_bytes=len(marker), stayed_full_until_independent_response=True,
                independent_status=status, independent_headers=headers, independent_body=body.decode(),
                resumed_cancellation_status=canceled[0], resumed_causal_logs=["start", "canceled", "ended"])


def child(program, outer_namespace, out):
    inner = ISO["activate_private_loopback"](outer_namespace, ADDR)
    home = out/"home"
    home.mkdir(mode=0o700)
    process = Process(program, home, out)
    rows = []
    try:
        require(os.readlink(f"/proc/{process.p.pid}/ns/net") == inner,
                "wrong Context command network namespace")
        ready(process)
        # Keep a separate request pending across both cancellations. This
        # checks request ownership without sending traffic outside loopback.
        with socket.create_connection(ADDR, timeout=15) as normal:
            begin = time.monotonic()
            normal.sendall(REQUEST)
            process.line(START)
            with socket.create_connection(ADDR, timeout=3) as canceled:
                canceled.sendall(REQUEST)
                process.line(START)
            process.line(CANCEL)
            process.line(END)
            rows.append(dict(case="full-close", causal_logs=["start", "canceled", "ended"]))

            with socket.create_connection(ADDR, timeout=3) as half:
                half.sendall(REQUEST)
                process.line(START)
                half.shutdown(socket.SHUT_WR)
                status, headers, body = response(half)
            process.line(CANCEL)
            process.line(END)
            require((status, headers, body) == CANCEL_REPLY,
                    f"wrong Context half-close result: {(status, headers, body)!r}")
            rows.append(dict(case="half-close", status=status, headers=headers, body=body.decode(),
                             causal_logs=["start", "canceled", "ended"]))

            status, headers, body = response(normal)
            elapsed = time.monotonic() - begin
            process.line(END)
            require(9.8 <= elapsed < 15 and (status, headers, body) ==
                    (200, {"content-type": "text/plain; charset=utf-8", "content-length": "6"}, b"hello\n"),
                    f"wrong concurrent Context timer result: {(elapsed, status, headers, body)!r}")
            rows.append(dict(case="concurrent-uncanceled", status=status, headers=headers,
                             body=body.decode(), elapsed_seconds=elapsed, causal_logs=["start", "ended"]))
        pressured = backpressured_stdout(process)
        require(process.p.poll() is None and ISO["loopback_only"](), "Context lost guarded private isolation")
    finally:
        process.close()
    require(process.p.returncode == -signal.SIGTERM, "Context did not stop on the expected signal")
    require(not process.raw["stderr"] and process.raw["stdout"] ==
            START + START + CANCEL + END + START + CANCEL + END + END + START + CANCEL + END,
            "unexpected full Context transcript")
    return dict(loopback_only=True, port=ADDR[1], argv=[], shutdown_signal="SIGTERM",
                go_on_path=False, rows=rows, stdout_backpressure=pressured)


def execute(program, out, env):
    return ISO["execute"](program, SCRIPT, out, env)


def comparable(receipt):
    require(receipt.get("loopback_only") is True and receipt.get("go_on_path") is False
            and receipt.get("port") == 8090 and receipt.get("argv") == []
            and receipt.get("shutdown_signal") == "SIGTERM", "invalid Context execution provenance")
    require(tuple(r.get("case") for r in receipt["rows"]) == CASE_NAMES, "incomplete Context case inventory")
    pressure = receipt["stdout_backpressure"]
    require(0 < pressure["pipe_capacity_bytes"] <= 1024*1024
            and pressure["stayed_full_until_independent_response"] is True,
            "missing full stdout observation")
    return dict(rows=[{k: v for k, v in r.items() if k != "elapsed_seconds"} for r in receipt["rows"]],
                stdout_backpressure={k: v for k, v in pressure.items() if k != "pipe_capacity_bytes"})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("outer_namespace")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    print(json.dumps(child(args.program, args.outer_namespace, args.out), sort_keys=True))


if __name__ == "__main__":
    main()
