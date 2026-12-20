#!/usr/bin/env python3
"""Exercise the unchanged Context command in a verified private loopback."""
import argparse
import errno
import fcntl
import io
import json
import os
from pathlib import Path
import re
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
KEEPALIVE_REQUEST = REQUEST.replace(b"Connection: close\r\n", b"", 1)
KEEPALIVE_COUNT = 6
END_LOG_QUIET_SECONDS = 0.10
PIPE_WRITE_WAITS = frozenset(("pipe_write", "anon_pipe_write"))
HELLO_REPLY = (200, {"content-type": "text/plain; charset=utf-8", "content-length": "6"}, b"hello\n")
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

    def observed_blocked_stdout(self):
        # Observe only this test's child. Linux amd64 write=1 and writev=20.
        # The wait symbol and syscall FD jointly distinguish actual blocked
        # stdout from a full pipe that the application has not touched yet.
        proc = Path(f"/proc/{self.p.pid}")
        require(self.p.poll() is None, "Context exited before stdout blockage was observed")
        require(os.path.samestat((proc/"fd/1").stat(), os.fstat(self.p.stdout.fileno())),
                "Context stdout no longer identifies the pressure pipe")
        for task in (proc/"task").iterdir():
            try:
                if (task/"wchan").read_text().strip() not in PIPE_WRITE_WAITS:
                    continue
                with (task/"syscall").open() as state:
                    fields = state.read(24).split()
                if (len(fields) >= 2 and fields[0] in ("1", "20")
                        and int(fields[1], 0) == 1):
                    return True
            except (FileNotFoundError, ProcessLookupError):
                continue
            except PermissionError as err:
                raise ValueError("cannot observe this isolated child's blocked stdout") from err
        return False

    def wait_for_blocked_stdout(self, capacity, *, deadline=None):
        if deadline is None:
            deadline = time.monotonic() + 3
        while time.monotonic() < deadline:
            require(self.stdout_queued() == capacity, "stdout pressure lost before observing blockage")
            if self.observed_blocked_stdout():
                return
            time.sleep(0.01)
        raise ValueError("never observed Context blocked in a write to its full stdout pipe")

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


def ready(program):
    deadline = time.monotonic() + 5
    while time.monotonic() < deadline:
        require(program.poll() is None, "Context exited before loopback readiness")
        try:
            with socket.create_connection(ADDR, timeout=0.15):
                return
        except ConnectionRefusedError:
            time.sleep(0.02)
    raise ValueError("Context did not listen on private loopback :8090")


def fixed_response_head(stream):
    status_line = stream.readline(4097)
    require(status_line.endswith(b"\r\n") and len(status_line) <= 4096,
            "invalid Context HTTP status line")
    status = status_line[:-2].split(b" ", 2)
    require(len(status) == 3 and status[0] == b"HTTP/1.1" and re.fullmatch(rb"[1-5][0-9]{2}", status[1])
            and all(c == 9 or 32 <= c <= 126 or c >= 128 for c in status[2]),
            "invalid Context HTTP status line")
    fields = {}
    for _ in range(32):
        line = stream.readline(4097)
        if line == b"\r\n":
            break
        require(line.endswith(b"\r\n") and len(line) <= 4096 and b":" in line,
                "truncated or oversized Context response header")
        key, value = line[:-2].split(b":", 1)
        require(re.fullmatch(rb"[!#$%&'*+.^_|~0-9A-Za-z\x60-]+", key)
                and all(c == 9 or 32 <= c <= 126 or c >= 128 for c in value),
                "invalid Context response header")
        key = key.lower()
        require(key not in fields, "duplicate Context response header")
        fields[key] = value.strip(b" \t")
    else:
        raise ValueError("too many Context response headers")
    require(b"transfer-encoding" not in fields, "unexpected Context Transfer-Encoding")
    raw_length = fields.get(b"content-length", b"")
    require(re.fullmatch(rb"[0-9]{1,5}", raw_length) and int(raw_length) <= 65536,
            "invalid Context Content-Length")
    return int(status[1]), fields, int(raw_length)


def selected_headers(fields):
    keys = (b"content-length", b"content-type", b"x-content-type-options")
    return {k.decode(): fields[k].decode() for k in keys if k in fields}


def complete_fixed_response(raw):
    stream = io.BytesIO(raw)
    status, fields, length = fixed_response_head(stream)
    body = stream.read()
    require(len(body) == length, "Context Content-Length does not match the complete body")
    return status, selected_headers(fields), body


def response(sock):
    raw = bytearray()
    while part := sock.recv(8192):
        raw.extend(part)
        require(len(raw) <= 65536, "unbounded Context response")
    return complete_fixed_response(raw)

def backpressured_stdout(process):
    marker = process.fill_stdout()
    with socket.create_connection(ADDR, timeout=3) as blocked:
        try:
            require(not process.observed_blocked_stdout(), "stdout writer unexpectedly blocked before /hello")
            blocked.sendall(REQUEST)
            process.wait_for_blocked_stdout(len(marker))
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
                blocked_before_independent_request="linux-own-child-fd1-pipe-write",
                independent_status=status, independent_headers=headers, independent_body=body.decode(),
                resumed_cancellation_status=canceled[0], resumed_causal_logs=["start", "canceled", "ended"])


def persistent_hello(stream):
    status, fields, length = fixed_response_head(stream)
    require(length == 6 and b"close" not in
            [tok.strip().lower() for tok in fields.get(b"connection", b"").split(b",")],
            "Context response did not preserve fixed-body keep-alive")
    body = stream.read(length)
    require(len(body) == length, "Context Content-Length does not match the complete body")
    return status, selected_headers(fields), body


def check_response_parser():
    # Offline controls only. These byte strings are never put on a socket.
    raw = (b"HTTP/1.1 500 Internal Server Error\r\nContent-Length: 17\r\n"
           b"Content-Type: text/plain; charset=utf-8\r\nX-Content-Type-Options: nosniff\r\n"
           b"\r\ncontext canceled\n")
    hello = (b"HTTP/1.1 200 OK\r\nContent-Length: 6\r\n"
             b"Content-Type: text/plain; charset=utf-8\r\n\r\nhello\n")
    require(complete_fixed_response(raw) == CANCEL_REPLY, "positive Context closed-response parser control")
    stream = io.BytesIO(hello + hello)
    require(persistent_hello(stream) == persistent_hello(stream) == HELLO_REPLY
            and not stream.read(1), "positive Context persistent-response parser control")
    for candidate, reason in (
        (raw.replace(b"HTTP/1.1", b"INVALID"), "invalid Context HTTP status line"),
        (raw.replace(b"500 Internal", b"050 Internal"), "invalid Context HTTP status line"),
        (raw.replace(b"Content-Length: 17", b"Content-Length: 0\r\ncontent-length: 17"),
         "duplicate Context response header"),
        (raw.replace(b"Content-Length: 17", b"Content-Length: 17\r\ncontent-length: 17"),
         "duplicate Context response header"),
        (raw.replace(b"Content-Length: 17", b"Content-Length: 17\r\nTransfer-Encoding: chunked"),
         "unexpected Context Transfer-Encoding"),
        (raw.replace(b"Content-Length: 17", b"Content-Length: +17"), "invalid Context Content-Length"),
        (raw.replace(b"Content-Length: 17\r\n", b""), "invalid Context Content-Length"),
        (raw[:-1], "Context Content-Length does not match the complete body"),
        (raw + b"trailing", "Context Content-Length does not match the complete body"),
    ):
        try:
            complete_fixed_response(candidate)
        except ValueError as err:
            require(str(err) == reason, f"wrong Context framing refusal: {err}")
        else:
            raise ValueError(f"Context framing control was accepted: {reason}")
    try:
        persistent_hello(io.BytesIO(hello[:-1]))
    except ValueError as err:
        require(str(err) == "Context Content-Length does not match the complete body",
                f"wrong Context persistent framing refusal: {err}")
    else:
        raise ValueError("truncated persistent Context body was accepted")

def sequential_keepalive(process):
    replies = []
    with socket.create_connection(ADDR, timeout=15) as client, client.makefile("rb") as stream:
        begin = time.monotonic()
        for sequence in range(1, KEEPALIVE_COUNT+1):
            request_begin = time.monotonic()
            client.sendall(KEEPALIVE_REQUEST)
            process.line(START)
            status, headers, body = persistent_hello(stream)
            elapsed = time.monotonic() - request_begin
            process.line(END)
            require(9.8 <= elapsed < 15 and (status, headers, body) == HELLO_REPLY,
                    f"bad keep-alive Context result {sequence}: {(elapsed, status, headers, body)!r}")
            replies.append(dict(sequence=sequence, status=status, headers=headers, body=body.decode(),
                                causal_logs=["start", "ended"], elapsed_seconds=elapsed))
        elapsed = time.monotonic() - begin
    require(60 < elapsed < 85, f"keep-alive did not cross the former 60s lifetime: {elapsed}")
    return dict(connections=1, replies=replies, elapsed_seconds=elapsed)


def stdout_error_control(program, home, out, inner, *, broken_pipe):
    env = {"PATH": "", "HOME": str(home), "TMPDIR": str(home), "LANG": "C"}
    require(shutil.which("go", path=env["PATH"]) is None, "Go present on runtime PATH")
    if broken_pipe:
        reader, writer = os.pipe()
        os.close(reader)
    else:
        writer = os.open("/dev/full", os.O_WRONLY | os.O_CLOEXEC)
    try:
        if not broken_pipe:
            # Confirm the control descriptor really produces a non-EPIPE error.
            try:
                os.write(writer, b"x")
            except OSError as err:
                require(err.errno == errno.ENOSPC, "expected /dev/full ENOSPC")
            else:
                raise ValueError("/dev/full accepted the ENOSPC probe")
        proc = subprocess.Popen([program], cwd=home, env=env, stdin=subprocess.DEVNULL,
                                stdout=writer, stderr=subprocess.PIPE)
    finally:
        os.close(writer)
    try:
        require(os.readlink(f"/proc/{proc.pid}/ns/net") == inner, "wrong stdout-control network namespace")
        ready(proc)
        with socket.create_connection(ADDR, timeout=3) as stream:
            stream.sendall(REQUEST)
            if broken_pipe:
                require(proc.wait(timeout=3) == -signal.SIGPIPE, "Context stdout did not exit with SIGPIPE")
                try:
                    first = stream.recv(1)
                except ConnectionResetError:
                    first = b""
                require(not first, "Context answered after its first stdout write hit EPIPE")
            else:
                stream.shutdown(socket.SHUT_WR)
                require(response(stream) == CANCEL_REPLY, "non-EPIPE stdout error changed cancellation response")
        if not broken_pipe:
            with socket.create_connection(ADDR, timeout=3) as stream:
                stream.sendall(MISSING)
                require(response(stream) == MISSING_REPLY, "non-EPIPE stdout error stopped independent service")
            require(proc.poll() is None, "Context exited on a non-EPIPE stdout error")
    finally:
        if proc.poll() is None:
            proc.terminate()
        try:
            _, stderr = proc.communicate(timeout=3)
        except subprocess.TimeoutExpired:
            proc.kill()
            _, stderr = proc.communicate(timeout=3)
        label = "broken-pipe" if broken_pipe else "enospc"
        (out/f"stdout-{label}.stderr").write_bytes(stderr[:LOG_CAP])
        require(not stderr, "unexpected stdout-control stderr")
    if broken_pipe:
        return dict(errno="EPIPE", exit_status=proc.returncode, reply_before_exit=False)
    require(proc.returncode == -signal.SIGTERM, "non-EPIPE control did not stop on test cleanup")
    return dict(errno="ENOSPC", canceled_status=500, subsequent_status=404, alive_after_follow_up=True)


def require_quiet_before_end_log(sock):
    prior = sock.gettimeout()
    sock.settimeout(END_LOG_QUIET_SECONDS)
    try:
        try:
            sock.recv(1, socket.MSG_PEEK)
        except TimeoutError:
            return
        # A real byte or EOF is externally observable before releasing END.
        raise ValueError("Context response bytes or EOF while deferred END was blocked")
    finally:
        sock.settimeout(prior)


def check_end_log_observer():
    # Local socket pair only: negative controls never reach either server.
    reader, writer = socket.socketpair()
    with reader, writer:
        reader.settimeout(3)
        require_quiet_before_end_log(reader)
        require(reader.gettimeout() == 3, "END guard changed the request timeout")
        writer.sendall(b"H")
        for marker in (b"H", b""):
            if not marker:
                writer.shutdown(socket.SHUT_WR)
            try:
                require_quiet_before_end_log(reader)
            except ValueError as err:
                require(str(err) == "Context response bytes or EOF while deferred END was blocked",
                        f"wrong early Context response refusal: {err}")
            else:
                raise ValueError("END guard accepted premature response or EOF")
            require(reader.recv(1) == marker, "END guard consumed response bytes")


def blocked_deferred_end(process, normal, begin):
    # START was observed and both other handlers have printed END. Only
    # the successful, still-open normal request can write its END now.
    marker = process.fill_stdout()
    try:
        process.wait_for_blocked_stdout(len(marker), deadline=begin + 14)
        require(time.monotonic() - begin >= 9.8, "normal Context END blocked before its timer")
        require_quiet_before_end_log(normal)
        require(process.stdout_queued() == len(marker) and process.observed_blocked_stdout(),
                "deferred END was not still blocked at the full-pipe observation")
    finally:
        process.drain_marker(marker)
    process.line(END)
    return dict(case="concurrent-uncanceled", pipe_capacity_bytes=len(marker),
                blocked_end_log="linux-own-child-fd1-pipe-write",
                no_response_or_eof_while_blocked=True)


def child(program, outer_namespace, out):
    inner = ISO["activate_private_loopback"](outer_namespace, ADDR)
    home = out/"home"
    home.mkdir(mode=0o700)
    process = Process(program, home, out)
    rows = []
    try:
        require(os.readlink(f"/proc/{process.p.pid}/ns/net") == inner,
                "wrong Context command network namespace")
        ready(process.p)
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

            end_ordering = blocked_deferred_end(process, normal, begin)
            status, headers, body = response(normal)
            elapsed = time.monotonic() - begin
            require(9.8 <= elapsed < 15 and (status, headers, body) == HELLO_REPLY,
                    f"wrong concurrent Context timer result: {(elapsed, status, headers, body)!r}")
            rows.append(dict(case="concurrent-uncanceled", status=status, headers=headers,
                             body=body.decode(), elapsed_seconds=elapsed, causal_logs=["start", "ended"]))
        pressured = backpressured_stdout(process)
        persistent = sequential_keepalive(process)
        require(process.p.poll() is None and ISO["loopback_only"](), "Context lost guarded private isolation")
    finally:
        process.close()
    require(process.p.returncode == -signal.SIGTERM, "Context did not stop on the expected signal")
    require(not process.raw["stderr"] and process.raw["stdout"] ==
            START + START + CANCEL + END + START + CANCEL + END + END + START + CANCEL + END
            + (START + END) * KEEPALIVE_COUNT,
            "unexpected full Context transcript")
    stdout_errors = {
        label: stdout_error_control(program, home, out, inner, broken_pipe=(label == "epipe"))
        for label in ("epipe", "enospc")
    }
    require(ISO["loopback_only"](), "stdout controls lost guarded private isolation")
    return dict(loopback_only=True, port=ADDR[1], argv=[], shutdown_signal="SIGTERM",
                go_on_path=False, rows=rows, stdout_backpressure=pressured, keepalive=persistent,
                deferred_end_ordering=end_ordering, stdout_errors=stdout_errors)


def execute(program, out, env):
    return ISO["execute"](program, SCRIPT, out, env, timeout=100)


def comparable(receipt):
    require(receipt.get("loopback_only") is True and receipt.get("go_on_path") is False
            and receipt.get("port") == 8090 and receipt.get("argv") == []
            and receipt.get("shutdown_signal") == "SIGTERM", "invalid Context execution provenance")
    require(tuple(r.get("case") for r in receipt["rows"]) == CASE_NAMES, "incomplete Context case inventory")
    end = receipt["deferred_end_ordering"]
    require(end["case"] == "concurrent-uncanceled" and 0 < end["pipe_capacity_bytes"] <= 1024*1024
            and end["blocked_end_log"] == "linux-own-child-fd1-pipe-write"
            and end["no_response_or_eof_while_blocked"] is True,
            "missing observed deferred END ordering")
    pressure = receipt["stdout_backpressure"]
    require(0 < pressure["pipe_capacity_bytes"] <= 1024*1024
            and pressure["stayed_full_until_independent_response"] is True
            and pressure["blocked_before_independent_request"] == "linux-own-child-fd1-pipe-write",
            "missing full stdout observation")
    keepalive = receipt["keepalive"]
    require(keepalive["connections"] == 1 and 60 < keepalive["elapsed_seconds"] < 85
            and tuple(row["sequence"] for row in keepalive["replies"]) == tuple(range(1, KEEPALIVE_COUNT+1))
            and all(9.8 <= row["elapsed_seconds"] < 15 for row in keepalive["replies"]),
            "missing six bounded sequential replies on a single connection")
    expected_errors = {
        "epipe": dict(errno="EPIPE", exit_status=-signal.SIGPIPE, reply_before_exit=False),
        "enospc": dict(errno="ENOSPC", canceled_status=500, subsequent_status=404, alive_after_follow_up=True),
    }
    require(receipt["stdout_errors"] == expected_errors, "missing or invalid stdout error controls")
    return dict(rows=[{k: v for k, v in r.items() if k != "elapsed_seconds"} for r in receipt["rows"]],
                stdout_errors=receipt["stdout_errors"],
                deferred_end_ordering={k: v for k, v in end.items() if k != "pipe_capacity_bytes"},
                stdout_backpressure={k: v for k, v in pressure.items() if k != "pipe_capacity_bytes"},
                keepalive=[{k: v for k, v in row.items() if k != "elapsed_seconds"} for row in keepalive["replies"]])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("outer_namespace")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    print(json.dumps(child(args.program, args.outer_namespace, args.out), sort_keys=True))


if __name__ == "__main__":
    main()
