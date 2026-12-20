"""Replay bounded original Go by Example programs with schedule-aware oracles."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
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
    rust = Path(checked_run((wrapper, "--print", "sysroot"), cwd, probe).decode().strip())/"bin/rustc"
    version = checked_run((rust, "-Vv"), cwd, env)
    binary_sha = digest(rust.read_bytes())
    if version != expected_version or binary_sha != expected_sha:
        raise ValueError(f"Rust toolchain mismatch at {rust}: version={version!r}, sha256={binary_sha}")
    return rust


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
                        begin = time.monotonic_ns()
                        status, stdout, stderr = (
                            timed["observe_open_prefix"](exe, scratch, native)
                            if slug == "channel-synchronization" else
                            timed["run"]((exe,), scratch, native, sec=12, expect=False))
                        elapsed = time.monotonic_ns() - begin
                        stem = f"{profile}.{trial}"
                        (transcript/f"{stem}.stdout").write_bytes(stdout)
                        (transcript/f"{stem}.stderr").write_bytes(stderr)
                        if slug == "worker-pools":
                            if status or stderr:
                                raise ValueError(f"{slug}: bad exit {status}, stderr {stderr!r}")
                            pools["trace"](stdout, False, elapsed)
                        else:
                            timed["observe"](slug, (status, stdout, stderr), elapsed/1e9)
                        row = dict(id=slug, oracle=oracle, profile=profile, trial=trial,
                                   source_sha256=source_sha, git_blob=blob, upstream=PIN,
                                   compiler_sha256=expected, exit=status, elapsed_ns=elapsed,
                                   stdout_sha256=digest(stdout), stderr_sha256=digest(stderr),
                                   outcome="verified")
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
