"""Private deadline and child-custody contract for pinned Linux replays."""

import hashlib
import json
import os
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

    def command(self, label, argv, cwd, env, work, evidence, *, limit, timeout):
        assert not self.active, "owned replay commands must be sequential"
        started = time.monotonic_ns()
        deadline = min(self.deadline, time.monotonic() + timeout)
        if self.interrupted or deadline <= time.monotonic():
            raise TimeoutError("owned replay session deadline before " + label)
        stdout_path, stderr_path = work / (label + ".out"), work / (label + ".err")
        with stdout_path.open("xb") as stdout, stderr_path.open("xb") as stderr:
            self.active = True
            child = subprocess.Popen([os.fspath(a) for a in argv], cwd=cwd, env=env,
                                     stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr,
                                     start_new_session=True)
            finished = False
            try:
                while not self.interrupted:
                    left = deadline - time.monotonic()
                    if left <= 0:
                        break
                    if os.waitid(os.P_PID, child.pid, os.WEXITED | os.WNOHANG | os.WNOWAIT) is not None:
                        finished = True
                        break
                    time.sleep(min(0.025, left))
            finally:
                self.stop_group(child)
                self.active = False
        elapsed = time.monotonic_ns() - started
        status = child.returncode if finished and not self.interrupted else 124
        captured = []
        sizes = []
        for extension, path in (("stdout", stdout_path), ("stderr", stderr_path)):
            sizes.append(path.stat().st_size)
            with path.open("rb") as fd:
                data = fd.read(limit)
            put(evidence, label + "." + extension, data)
            captured.append(data)
        record(evidence, label + ".receipt.json", {
            "exit_status": status, "stdout_bytes": sizes[0], "stderr_bytes": sizes[1],
            "elapsed_nanoseconds": elapsed, "peak_rss_kib": None,
            "captured_stdout_sha256": sha(captured[0]), "captured_stderr_sha256": sha(captured[1]),
            "truncated": max(sizes) > limit,
        })
        assert max(sizes) <= limit, label + ": exceeds raw stream limit"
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
