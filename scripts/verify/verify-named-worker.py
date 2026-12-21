"""Replay a positive snapshot control and one pinned, unchanged named-worker lesson."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

UPSTREAM = "HuXn-WebDev/Golang-Complete-Course"
REVISION = "9b50fe03ea8507d105a5a6ac46d46173da6b188c"
UPSTREAM_PATH = "3. Advance/4. Channels/1. simple-example.go"
ORIGINAL_SHA = "84f665cd4dfb4dfe36eb6f525f3e0f137c6c68b1ab711054da7b09c89ec0d6ed"

SNAPSHOT = b"""package main

import "fmt"

func relay(before int, dst chan<- int, after int) {
    dst <- 100*before + after
}

func main() {
    first := make(chan int)
    other := make(chan int, 1)
    target := first
    left := 2
    right := 7
    go relay(left+1, target, right*2)
    target = other
    left = 9
    right = 5
    a := <-first
    go relay(left, target, right)
    target = first
    left = 4
    right = 1
    b := <-other
    fmt.Println(a, b, left, right)
}
"""


def run(args, cwd, env, timeout=90):
    argv = list(map(str, args))
    completed = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                               capture_output=True, timeout=timeout)
    if completed.returncode:
        raise RuntimeError(f"{argv!r} returned {completed.returncode}: {completed.stderr!r}")
    return completed


def digest(data):
    return hashlib.sha256(data).hexdigest()


def observe(executable, cwd, env, expected):
    completed = run([executable], cwd, env, timeout=5)
    if (completed.stdout, completed.stderr) != (expected, b""):
        raise AssertionError(f"{executable}: {completed.stdout!r}, {completed.stderr!r}")
    return {"status": completed.returncode, "stdout": completed.stdout.decode("ascii"), "stderr": ""}


def verify_serial_route(emitted, expected):
    """Check queue identity and one receive per spawn in the emitted positive controls."""
    sender_params = re.findall(rb"(_g_ch_var_\d+): std::sync::mpsc::SyncSender<i64>", emitted)
    sends = re.findall(rb'(?m)^(_g_ch_var_\d+)\.send\(.*\)\.expect\("proved receiver"\);$', emitted)
    if len(sender_params) != 1 or sends != sender_params or emitted.count(b".send(") != 1:
        raise AssertionError("expected one pure send to the helper's sender parameter")
    snapshots = {}
    route = []
    pending = None
    for line in emitted.splitlines():
        line = line.strip()
        clone = re.fullmatch(rb"let (_g_spawn_(\d+)_(\d+)) = _g_tx_(\d+)\.clone\(\);", line)
        if clone:
            if clone[1] in snapshots or pending is not None:
                raise AssertionError("unexpected sender snapshot")
            snapshots[clone[1]] = tuple(map(int, clone.groups()[1:]))
            continue
        spawn = re.fullmatch(rb"scope\.spawn\(move \|\| crate::[^(]+\(([^()]*)\)\);", line)
        if spawn:
            args = spawn[1].split(b", ")
            bound = [(i, snapshots.pop(arg)) for i, arg in enumerate(args) if arg in snapshots]
            if pending is not None or len(bound) != 1:
                raise AssertionError("expected exactly one new pending send")
            position, pending = bound[0]
            launch, channel_arg, _ = pending
            if launch != len(route) or channel_arg != position:
                raise AssertionError((launch, channel_arg, position))
            continue
        receive = re.fullmatch(rb'let _g_ch_var_\d+ = _g_rx_(\d+)\.recv\(\)\.expect\("proved sender"\);', line)
        if receive:
            if pending is None or int(receive[1]) != pending[2]:
                raise AssertionError("expected the receive to drain the allocation used by its spawn")
            route.append((pending[1], pending[2]))
            pending = None
    if pending is not None or snapshots or emitted.count(b".recv()") != len(expected) or route != expected:
        raise AssertionError((route, expected))
    return [{"channel_arg": arg, "allocation": allocation} for arg, allocation in route]


def verify_case(root, compiler, tools, goenv, name, data, *, expected, route, capacities, entry_file=False):
    root.mkdir()
    source = root / "source"
    source.mkdir()
    original = source / name
    original.write_bytes(data)
    (source / "go.mod").write_text("module example.invalid/named-worker\n\ngo 1.26.3\n")
    native = root / "native"
    go_selection = "./" + name if entry_file else "."
    run(["go", "build", "-p=1", "-buildvcs=false", "-o", native, go_selection], source, goenv)
    result = {"go": observe(native, root, goenv, expected)}
    native.unlink()
    target = root / "generated"
    translate_selection = ("--entry-file", name) if entry_file else ("--package", ".")
    run([compiler, "translate", "--source", source, *translate_selection,
         "--tests", "omit", "--postprocess", "none", "--out", target], source, goenv)
    manifest = json.loads((target / "go2rust-manifest.json").read_bytes())
    entries = manifest["files"]
    wanted = (name, digest(data), "src/ported/" + Path(name).with_suffix(".rs").name)
    if len(entries) != 1 or tuple(entries[0][k] for k in ("go", "sha256", "rust")) != wanted:
        raise AssertionError(entries)
    emitted = (target / wanted[2]).read_bytes()
    launch_count = emitted.count(b"scope.spawn(")
    actual_capacities = [int(n) for n in re.findall(rb"sync_channel::<i64>\((\d+)\)", emitted)]
    if launch_count != len(route) or actual_capacities != capacities:
        raise AssertionError((launch_count, actual_capacities))
    verified_route = verify_serial_route(emitted, route)
    if original.read_bytes() != data:
        raise AssertionError("translation modified its temporary original source")
    shutil.rmtree(source)

    (root / "home").mkdir()
    rustenv = {"PATH": str(tools), "HOME": str(root / "home"), "TMPDIR": str(root),
               "CARGO_HOME": str(root / "cargo-home"), "CARGO_NET_OFFLINE": "true",
               "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "RUSTFLAGS": "-Awarnings"}
    if shutil.which("go", path=rustenv["PATH"]):
        raise AssertionError("Go present during generated Rust build or execution")
    for profile, flags in (("debug", []), ("release", ["--release"])):
        build = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                    target, rustenv)
        executables = [item for row in build.stdout.splitlines()
                       if (item := json.loads(row).get("executable"))]
        if len(executables) != 1:
            raise AssertionError(executables)
        result[profile] = observe(executables[0], target, rustenv, expected)
    return {"source_sha256": wanted[1], "emitted_path": wanted[2],
            "emitted_sha256": digest(emitted), "worker_count": launch_count,
            "channel_capacities": actual_capacities, "proven_channel_route": verified_route, **result}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("original", type=Path)
    ap.add_argument("receipt", type=Path)
    args = ap.parse_args()
    compiler = args.compiler.resolve(strict=True)
    data = args.original.read_bytes()
    basename = Path(UPSTREAM_PATH).name
    if args.original.is_symlink() or args.original.name != basename or digest(data) != ORIGINAL_SHA:
        raise AssertionError("expected exact original named file")
    env_keys = ("PATH", "HOME", "LD_LIBRARY_PATH", "GOCACHE", "GOMODCACHE", "RUSTUP_HOME",
                "RUSTUP_TOOLCHAIN", "TMPDIR", "GOTMPDIR")
    goenv = {key: os.environ[key] for key in env_keys if key in os.environ}
    goenv.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                 GOCOMPILEDEBUG="", GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64",
                 GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2", GOTELEMETRY="off")
    cwd = Path.cwd()
    if run(["go", "version"], cwd, goenv, 8).stdout != b"go version go1.26.3 linux/amd64\n":
        raise AssertionError("expected Go 1.26.3 linux/amd64")
    rust = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], cwd, goenv, 8).stdout.strip())) / "bin"
    if run([rust / "rustc", "--version"], cwd, goenv, 8).stdout.split()[1] != b"1.93.1":
        raise AssertionError("expected Rust 1.93.1")
    with tempfile.TemporaryDirectory(prefix="named-worker-") as temp:
        root = Path(temp)
        tools = root / "tools"
        tools.mkdir()
        for cmd in ("cargo", "rustc", "rustdoc"):
            (tools / cmd).symlink_to(rust / cmd)
        for cmd in ("cc", "gcc", "as", "ar", "ld", "ranlib"):
            if path := shutil.which(cmd):
                (tools / cmd).symlink_to(path)

        snapshot = verify_case(root / "snapshot", compiler, tools, goenv, "main.go", SNAPSHOT,
                               expected=b"314 905 4 1\n", route=[(1, 0), (1, 1)], capacities=[0, 1])
        original = verify_case(root / "original", compiler, tools, goenv, basename, data,
                               expected=b"Received: 42\n", route=[(0, 0)], capacities=[0], entry_file=True)
    receipt = {"compiler_sha256": digest(compiler.read_bytes()), "rust_go_free": True,
               "snapshot_control": snapshot, "unchanged_original": {
                   "repository": UPSTREAM, "commit": REVISION, "path": UPSTREAM_PATH, **original,
               }}
    args.receipt.write_text(json.dumps(receipt, indent=2) + "\n")
    print("Named workers: snapshot control and unchanged HuXn passed Go, Rust debug, and Rust release")


if __name__ == "__main__":
    main()
