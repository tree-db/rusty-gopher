"""Private deadline and child-custody contract for pinned Linux replays."""

import hashlib
import json
import os
import selectors
import signal
import stat
import subprocess
import time

CHILD_SESSIONS_REAPED = b"private-replay-child-sessions-reaped-v1\n"


def put(root, name, raw):
    with (root / name).open("xb") as dst:
        assert dst.write(raw) == len(raw)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def record(root, name, data):
    put(root, name, (json.dumps(data, sort_keys=True, indent=2) + "\n").encode())


class ProcessSessions:
    """Bound the trusted, sequential subprocesses of this Linux verifier."""

    def __init__(self):
        # Leave room for cleanup and custody before the workflow's outer cap.
        self.deadline = time.monotonic() + 800
        self.interrupted = False
        self.active = False

    def request_stop(self, signum, frame):
        self.interrupted = True

    def stop_group(self, child):
        # Keep the session leader waitable until after signaling the group,
        # so its numeric ID cannot be recycled while we are targeting it.
        try:
            os.killpg(child.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        cleanup_deadline = time.monotonic() + 4
        child.wait(timeout=max(0, cleanup_deadline - time.monotonic()))
        while True:
            try:
                os.killpg(child.pid, 0)
            except ProcessLookupError:
                return
            left = cleanup_deadline - time.monotonic()
            if left <= 0:
                raise TimeoutError("owned replay child session did not disappear after cleanup")
            time.sleep(min(0.025, left))

    def command(self, label, argv, cwd, env, evidence, *, limit, timeout):
        assert not self.active, "owned replay commands must be sequential"
        assert isinstance(limit, int) and limit >= 0
        started = time.monotonic_ns()
        deadline = min(self.deadline, time.monotonic() + timeout)
        if self.interrupted or deadline <= time.monotonic():
            raise TimeoutError("owned replay session deadline before " + label)
        names = ("stdout", "stderr")
        buffers = {name: bytearray() for name in names}
        eof = set()
        overflow = None
        finished = False
        command = [os.fspath(a) for a in argv]
        cwd = os.fspath(cwd)
        self.active = True
        try:
            child = subprocess.Popen(command, cwd=cwd, env=env, bufsize=0,
                                     stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                     start_new_session=True)
        except OSError as error:
            # On CPython's Linux start_new_session path, the exec/chdir
            # error names the requested path only after the failed child
            # has been waited on. Keep uncertainty fail-closed otherwise.
            if error.filename in (command[0], cwd) and error.errno is not None:
                self.active = False
                record(evidence, label + ".receipt.json", {
                    "launched": False, "launch_errno": error.errno, "exit_status": None,
                    "elapsed_nanoseconds": time.monotonic_ns() - started,
                })
            raise
        try:
            with selectors.DefaultSelector() as read:
                for stream_name, pipe in zip(names, (child.stdout, child.stderr)):
                    os.set_blocking(pipe.fileno(), False)
                    read.register(pipe, selectors.EVENT_READ, stream_name)
                while not self.interrupted and overflow is None:
                    left = deadline - time.monotonic()
                    if left <= 0:
                        break
                    tick = min(0.025, left)
                    if not read.get_map():
                        # Drain both pipes before accepting the leader's
                        # status. Leave it waitable until group cleanup.
                        if os.waitid(os.P_PID, child.pid, os.WEXITED | os.WNOHANG | os.WNOWAIT) is not None:
                            finished = True
                            break
                        time.sleep(tick)
                        continue
                    for key, _ in read.select(tick):
                        if self.interrupted or time.monotonic() >= deadline:
                            break
                        stream_name = key.data
                        buf = buffers[stream_name]
                        room = limit - len(buf)
                        try:
                            # One extra byte distinguishes exact cap + EOF
                            # from overrun, without capturing the tail.
                            raw = os.read(key.fd, min(65536, room + 1))
                        except BlockingIOError:
                            continue
                        if not raw:
                            eof.add(stream_name)
                            read.unregister(key.fileobj)
                            continue
                        buf.extend(raw[:room])
                        if len(raw) > room:
                            overflow = stream_name
                            break
        finally:
            try:
                self.stop_group(child)
                self.active = False
            finally:
                child.stdout.close()
                child.stderr.close()
        elapsed = time.monotonic_ns() - started
        status = child.returncode if finished and not self.interrupted else (125 if overflow is not None else 124)
        captured = [bytes(buffers[name]) for name in names]
        sizes = [len(raw) + (name == overflow) for name, raw in zip(names, captured)]
        receipt = {
            "exit_status": status, "stdout_bytes": sizes[0], "stderr_bytes": sizes[1],
            "elapsed_nanoseconds": elapsed, "peak_rss_kib": None,
            "captured_stdout_sha256": sha(captured[0]), "captured_stderr_sha256": sha(captured[1]),
            "truncated": overflow is not None,
        }
        if overflow is not None or len(eof) != len(names):
            # Report observed lower bounds, not unknowable full stream
            # lengths, when the verifier stopped before EOF.
            receipt.update(stdout_bytes_exact="stdout" in eof, stderr_bytes_exact="stderr" in eof)
        if overflow is not None:
            receipt.update(overflowed_stream=overflow, output_limit_bytes=limit, child_exit_status=child.returncode)
        for name, raw in zip(names, captured):
            put(evidence, label + "." + name, raw)
        record(evidence, label + ".receipt.json", receipt)
        if overflow is not None:
            raise RuntimeError(label + ": " + overflow + " exceeds raw stream limit")
        return status, *captured


def replay_with_custody(opt, qualify):
    """Only leave an independent marker after every known child is stopped."""
    sessions = ProcessSessions()
    previous = signal.signal(signal.SIGTERM, sessions.request_stop)
    try:
        qualify(opt, sessions)
    finally:
        status = opt.evidence / "status.json"
        try:
            st = status.lstat()
        except FileNotFoundError:
            st = None
        if opt.cleanup_marker is not None and not sessions.active and not sessions.interrupted and st is not None:
            assert stat.S_ISREG(st.st_mode) and st.st_nlink == 1
            assert opt.cleanup_marker.parent.resolve(strict=True) != opt.evidence.resolve(strict=True)
            assert opt.evidence.resolve(strict=True) not in opt.cleanup_marker.resolve().parents
            put(opt.cleanup_marker.parent, opt.cleanup_marker.name, CHILD_SESSIONS_REAPED)
        signal.signal(signal.SIGTERM, previous)
