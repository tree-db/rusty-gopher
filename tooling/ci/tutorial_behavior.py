"""Replay bounded original Go by Example programs with schedule-aware oracles."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import selectors
import shutil
import signal
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[2]
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
# These use the existing per-lesson oracles, not relaxed byte equality.
CASES = {
    "channel-synchronization": "staged-stdout-and-delay",
    "waitgroups": "per-worker-start-finish-and-delay",
    "worker-pools": "per-job-causality-worker-fifo-and-delay",
}
PROFILES = ("go", "debug", "release")
TRIALS = 2
OBSERVED_MIN_NS = 980_000_000
QUIET_MIN_NS = 950_000_000
POLL_NS = 5_000_000
PROCESS_DEADLINE_NS = 12_000_000_000
STREAM_CAP = 4096
CHANNEL_PREFIX = b"working..."
CHANNEL_DEADLINE_NS = 5_000_000_000


def digest(data):
    return hashlib.sha256(data).hexdigest()


def checked_run(cmd, cwd, env):
    args = list(map(str, cmd))
    result = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            stdin=subprocess.DEVNULL, timeout=120)
    if result.returncode != 0:
        raise ValueError(f"{args!r}: exit {result.returncode}: {result.stdout!r} {result.stderr!r}")
    return result.stdout


def pinned_rustc(wrapper, cwd, env, expected_version, expected_sha):
    # The hosted runner installs this rustup toolchain as a nondefault. Keep the
    # shim basename and use its sysroot only after explicitly selecting the pin.
    probe = dict(env, RUSTUP_TOOLCHAIN="1.93.1", RUSTUP_AUTO_INSTALL="0")
    # Honor a custom toolchain installation only when invoking the proxy.
    if "RUSTUP_HOME" in os.environ:
        probe["RUSTUP_HOME"] = os.environ["RUSTUP_HOME"]
    rust = Path(checked_run((wrapper, "--print", "sysroot"), cwd, probe).decode().strip())/"bin/rustc"
    version = checked_run((rust, "-Vv"), cwd, env)
    binary_sha = digest(rust.read_bytes())
    if version != expected_version or binary_sha != expected_sha:
        raise ValueError(f"Rust toolchain mismatch at {rust}: version={version!r}, sha256={binary_sha}")
    return rust


def capture_timed_output(command, cwd, env, slug):
    """Read small pipes live and time the expected stdout boundaries."""
    if slug not in CASES:
        raise ValueError(f"{slug}: not a timed tutorial")
    begin = time.monotonic_ns()
    prefix = CHANNEL_PREFIX if slug == "channel-synchronization" else b""
    deadline = begin + (CHANNEL_DEADLINE_NS if prefix else PROCESS_DEADLINE_NS)
    observations = []
    timing = {"stdout_line_observations_ns": observations}
    first_bytes = []
    if not prefix:
        timing["stdout_line_first_byte_observations_ns"] = first_bytes
    last_quiet = 0
    with subprocess.Popen(list(map(str, command)), cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True) as child:
        assert child.stdout is not None and child.stderr is not None
        outputs = {child.stdout: bytearray(), child.stderr: bytearray()}
        try:
            with selectors.DefaultSelector() as watch:
                for pipe in outputs:
                    watch.register(pipe, selectors.EVENT_READ)
                while watch.get_map():
                    probe = time.monotonic_ns()
                    remaining = deadline - probe
                    if remaining <= 0:
                        raise ValueError(f"{slug}: stream deadline exceeded")
                    poll = watch.select(min(remaining, POLL_NS)/1e9)
                    if not poll and child.stdout.fileno() in watch.get_map():
                        # A silent select interval is a lower bound only at
                        # its entry, not after the parent may have been descheduled.
                        last_quiet = probe - begin
                    for key, _ in poll:
                        pipe = key.fileobj
                        buffer = outputs[pipe]
                        part = os.read(key.fd, STREAM_CAP + 1 - len(buffer))
                        observed = time.monotonic_ns() - begin
                        if not part:
                            watch.unregister(pipe)
                            continue
                        before = len(buffer)
                        buffer.extend(part)
                        if len(buffer) > STREAM_CAP:
                            raise ValueError(f"{slug}: bounded transcript exceeded")
                        if pipe is child.stdout:
                            if prefix and buffer.startswith(prefix):
                                boundary = len(prefix)
                                if before < boundary <= len(buffer):
                                    timing["stdout_prefix_observation_ns"] = [observed, last_quiet]
                                if before <= boundary < len(buffer):
                                    # Completion starts at the first suffix byte, not LF.
                                    timing["stdout_first_suffix_observation_ns"] = [observed, last_quiet]
                            if not prefix:
                                # Count the beginning of a line when its first
                                # byte arrives, even before its final LF.
                                beginnings = int(before == 0 or buffer[before-1] == 10) + part[:-1].count(b"\n")
                                first_bytes.extend([[observed, last_quiet] for _ in range(beginnings)])
                            observations.extend([[observed, last_quiet] for _ in range(part.count(b"\n"))])
            remaining = deadline - time.monotonic_ns()
            if remaining <= 0:
                raise ValueError(f"{slug}: process deadline exceeded")
            status = child.wait(timeout=remaining/1e9)
        except BaseException:
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            raise
        elapsed = time.monotonic_ns() - begin
        return status, bytes(outputs[child.stdout]), bytes(outputs[child.stderr]), elapsed, timing


def validate_observations(slug, samples, elapsed):
    observed_before = quiet_before = 0
    for pair in samples:
        if not isinstance(pair, list) or len(pair) != 2 or any(type(x) is not int for x in pair):
            raise ValueError(f"{slug}: invalid per-output timing evidence")
        observed, quiet = pair
        if not (0 <= quiet_before <= quiet <= observed <= elapsed and observed_before <= observed):
            raise ValueError(f"{slug}: invalid monotonic observation bounds")
        observed_before, quiet_before = observed, quiet


def require_delay(slug, label, start, finish):
    observed_delay, quiet_delay = finish[0] - start, finish[1] - start
    if observed_delay < OBSERVED_MIN_NS or quiet_delay < QUIET_MIN_NS:
        raise ValueError(f"{slug}: {label} completed too soon or without a timely quiet observation "
                         f"(observed {observed_delay} ns, quiet {quiet_delay} ns)")


def validate_causal_timing(slug, stdout, timing, elapsed):
    """Revalidate monotonic receipt boundaries against the raw original transcript."""
    lines = stdout.splitlines(keepends=True)
    samples = timing.get("stdout_line_observations_ns")
    expected_lines = 1 if slug == "channel-synchronization" else 10
    if not isinstance(samples, list) or len(samples) != len(lines) or len(lines) != expected_lines:
        raise ValueError(f"{slug}: missing or incomplete per-line timing evidence")
    if slug == "channel-synchronization":
        prefix = timing.get("stdout_prefix_observation_ns")
        suffix = timing.get("stdout_first_suffix_observation_ns")
        if prefix is None or stdout != CHANNEL_PREFIX + b"done\n":
            raise ValueError(f"{slug}: missing opening prefix timing evidence")
        if suffix is None:
            raise ValueError(f"{slug}: missing first suffix byte timing evidence")
        validate_observations(slug, [prefix, suffix, samples[0]], elapsed)
        require_delay(slug, "opening prefix", prefix[0], suffix)
        return
    first_bytes = timing.get("stdout_line_first_byte_observations_ns")
    if not isinstance(first_bytes, list) or len(first_bytes) != len(lines):
        raise ValueError(f"{slug}: missing or incomplete first-byte line timing evidence")
    validate_observations(slug, [pair for line in zip(first_bytes, samples) for pair in line], elapsed)
    starts, completed = {}, set()
    active, finish_boundary, receive_windows = {}, {}, {}
    for boundary, (line, first, complete) in enumerate(zip(lines, first_bytes, samples)):
        if slug == "waitgroups":
            match = re.fullmatch(rb"Worker ([1-5]) (starting|done)\n", line)
            if not match:
                raise ValueError(f"{slug}: unexpected timing line {line!r}")
            worker = job = int(match[1])
            starting, label = (match[2] == b"starting"), f"worker {worker}"
        elif slug == "worker-pools":
            match = re.fullmatch(rb"worker ([1-3]) (started  job|finished job) ([1-5])\n", line)
            if not match:
                raise ValueError(f"{slug}: unexpected timing line {line!r}")
            worker, job = int(match[1]), int(match[3])
            starting, label = (match[2] == b"started  job"), f"job {job} on worker {worker}"
        else:
            raise ValueError(f"{slug}: not a timed tutorial")
        if starting:
            if job in starts:
                raise ValueError(f"{slug}: duplicate start for {label}")
            # The original producer enqueues 1..5 on one FIFO. To receive
            # job j, j-1 older jobs were received; all but up to two can
            # only have finished before this worker received j. This is a
            # necessary capacity bound, not a global print-order rule.
            if slug == "worker-pools" and job > len(completed) + 3:
                raise ValueError(f"{slug}: {label} exceeds shared FIFO capacity after {len(completed)} completions")
            if slug == "worker-pools":
                if worker in active:
                    raise ValueError(f"{slug}: {label} starts before that worker completes its previous job")
                active[worker] = job
                # Receive after the preceding done print (if any) and before
                # this start print. A boundary is a gap in the observed
                # byte stream, not a clock timestamp.
                receive_windows[job] = (finish_boundary.get(worker, 0), boundary, worker)
            starts[job] = (worker, complete[0])
        else:
            if job not in starts or job in completed or starts[job][0] != worker:
                raise ValueError(f"{slug}: completion not causal for {label}")
            require_delay(slug, label, starts[job][1], first)
            completed.add(job)
            if slug == "worker-pools":
                if active.pop(worker, None) != job:
                    raise ValueError(f"{slug}: {label} is not that worker's active job")
                finish_boundary[worker] = boundary + 1
    if completed != set(range(1, 6)):
        raise ValueError(f"{slug}: incomplete worker/job timing evidence")
    if slug == "worker-pools":
        # The sole sender enqueues 1..5. Assign each FIFO receive the first
        # gap after its worker's prior done and at or after all older
        # receives. Several receives may share a gap, in FIFO order, before
        # any of the workers prints. If this earliest placement is too late,
        # no later one can fix it. This is feasibility, not scheduler parity.
        earliest = 0
        for job in range(1, 6):
            lower, upper, worker = receive_windows[job]
            earliest = max(earliest, lower)
            if earliest > upper:
                raise ValueError(f"{slug}: no shared FIFO receive schedule for job {job} on worker {worker}: "
                                 f"earliest output boundary {earliest}, start boundary {upper}")


def replay(upstream, compiler, expected, output):
    timed = runpy.run_path(str(ROOT/"scripts/verify/verify-timed-workers.py"))
    pools = runpy.run_path(str(ROOT/"scripts/verify/verify-native-worker-pool.py"))
    sources = json.loads((ROOT/"audits/go-by-example/source-index.json").read_text())
    index = {Path(source["path"]).stem: source for source in sources}
    go = shutil.which("go")
    rust_wrapper = shutil.which("rustc")
    if not go or not rust_wrapper or digest(compiler.read_bytes()) != expected:
        raise ValueError("pinned Go, rustc, and exact existing compiler required")
    ge = {k: v for k, v in os.environ.items() if k in
          ("PATH", "HOME", "LD_LIBRARY_PATH", "GOCACHE", "GOCACHEPROG",
           "GOMODCACHE", "GOGC", "GOMEMLIMIT", "TMPDIR")}
    ge.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
              GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOOS="linux",
              GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
              GOTELEMETRY="off", GIT_NO_LAZY_FETCH="1")
    if checked_run((go, "version"), upstream, ge).strip() != b"go version go1.26.3 linux/amd64":
        raise ValueError("Go toolchain mismatch")
    git = ("git", "--no-replace-objects", "-C", upstream)
    if checked_run((*git, "rev-parse", "HEAD"), upstream, ge).decode().strip() != PIN:
        raise ValueError("Go by Example checkout is not at the frozen pin")
    rust = pinned_rustc(rust_wrapper, upstream, ge, timed["RUSTC_VV"], timed["RUSTC_SHA"])
    output.mkdir(exist_ok=False)
    tools = output/"native-tools"
    tools.mkdir()
    for name in ("cc", "gcc", "ar", "as", "ld"):
        if found := shutil.which(name):
            (tools/name).symlink_to(Path(found).resolve())
    native = {"PATH": str(tools), "HOME": str(output), "LANG": "C.UTF-8", "TZ": "UTC"}
    assert not shutil.which("go", path=native["PATH"])
    rust_env = dict(native)
    if "LD_LIBRARY_PATH" in ge:
        rust_env["LD_LIBRARY_PATH"] = ge["LD_LIBRARY_PATH"]
    with (output/"behavior.jsonl").open("x") as log:
        for slug, oracle in CASES.items():
            source = index[slug]
            blob = checked_run((*git, "rev-parse", f'{PIN}:{source["path"]}'), upstream, ge).decode().strip()
            actual = checked_run((*git, "cat-file", "blob", blob), upstream, ge)
            source_sha = digest(actual)
            prior_sha = timed["ORIGINAL"].get(slug) or pools["SRC"]
            if blob != source["sha"] or len(actual) != source["size"] or source_sha != prior_sha:
                raise ValueError(f"{slug}: original source identity mismatch")
            transcript = output/"transcripts"/slug
            transcript.mkdir(parents=True)
            with tempfile.TemporaryDirectory(prefix="case-", dir=output) as d:
                scratch = Path(d)
                inp, gen = scratch/"go", scratch/"generated"
                inp.mkdir()
                name = Path(source["path"]).name
                (inp/name).write_bytes(actual)
                (inp/"go.mod").write_text(f"module example.invalid/gobyexample/{slug}\n\ngo 1.26.3\n")
                gold = scratch/"go-reference"
                checked_run((go, "build", "-p", "1", "-trimpath", "-buildvcs=false",
                             "-ldflags=-s -w", "-o", gold, "."), inp, ge)
                checked_run((compiler, "translate", "--source", inp, "--package", ".",
                             "--tests", "omit", "--postprocess", "none", "--out", gen), inp, ge)
                records = json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
                if (len(records) != 1 or records[0]["go"] != name
                        or records[0]["sha256"] != source_sha
                        or not (gen/records[0]["rust"]).is_file()):
                    raise ValueError(f"{slug}: generated manifest mismatch")
                shutil.rmtree(inp)
                for profile in PROFILES:
                    exe = gold
                    if profile != "go":
                        exe = scratch/f"rust-{profile}"
                        opt, checks = ("0", "yes") if profile == "debug" else ("3", "no")
                        args = (rust, "--edition=2021", "-Awarnings", "-C",
                                f"opt-level={opt}", "-C", f"debug-assertions={checks}",
                                "-C", f"overflow-checks={checks}", "--crate-name", "go2rust_output")
                        link = ()
                        if (gen/"src/lib.rs").is_file():
                            lib = scratch/"libgo2rust_output.rlib"
                            checked_run((*args, "--crate-type", "rlib", gen/"src/lib.rs",
                                         "-o", lib), scratch, rust_env)
                            link = ("--extern", f"go2rust_output={lib}")
                        checked_run((*args, *link, gen/"src/main.rs", "-o", exe), scratch, rust_env)
                    for trial in range(TRIALS):
                        status, stdout, stderr, elapsed, timing = capture_timed_output((exe,), scratch, native, slug)
                        stem = f"{profile}.{trial}"
                        (transcript/f"{stem}.stdout").write_bytes(stdout)
                        (transcript/f"{stem}.stderr").write_bytes(stderr)
                        if slug == "worker-pools":
                            if status or stderr:
                                raise ValueError(f"{slug}: bad exit {status}, stderr {stderr!r}")
                            pools["trace"](stdout, False, elapsed)
                        else:
                            timed["observe"](slug, (status, stdout, stderr), elapsed/1e9)
                        validate_causal_timing(slug, stdout, timing, elapsed)
                        row = dict(id=slug, oracle=oracle, profile=profile, trial=trial,
                                   source_sha256=source_sha, git_blob=blob, upstream=PIN,
                                   compiler_sha256=expected, exit=status, elapsed_ns=elapsed,
                                   stdout_sha256=digest(stdout), stderr_sha256=digest(stderr),
                                   outcome="verified", **timing)
                        log.write(json.dumps(row, sort_keys=True)+"\n")
                        log.flush()
            print(f"{slug}: {TRIALS} causal passes per Go / Rust debug / Rust release", flush=True)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("assertions required for the worker pool oracle")
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("upstream", type=Path)
    p.add_argument("compiler", type=Path)
    p.add_argument("digest")
    p.add_argument("output", type=Path)
    a = p.parse_args()
    replay(a.upstream.resolve(strict=True), a.compiler.resolve(strict=True),
           a.digest, a.output.absolute())
