"""Positive differential proof for the official Go typed channel-handle send."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

UPSTREAM = "golang/go"
REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
UPSTREAM_PATH = "test/chan/sendstmt.go"
ORIGINAL_SHA = "095b96535f6cdd6f82cef9031764d0634e2b446863df37fc38d95773613f1a35"
NESTED_PATH = "test/fixedbugs/issue8011.go"
NESTED_SHA = "1815dd513197d28d60aa6e369c15ee467b0f914330e53457985f603d7133e8c0"
DISCARD_PATH = "test/fixedbugs/bug225.go"
DISCARD_SHA = "93562cb08a728ee05cc1a0d37c95254ebd4e3afa55d5ba0de0b483c48ff530ea"
STATUS_PATH = "test/fixedbugs/bug234.go"
STATUS_SHA = "b9dc52ac7c405d8916e55394c0e99c56ff1075a16a363fc744c22c921a33d655"
HEBI_REPO = "tamnd/hebi"
HEBI_REVISION = "30455d79d47677578b444310f2ce3426d1e26353"
HEBI_PATH = "pkg/conformance/testdata/fixtures/1080-select-recv-ok.go"
HEBI_SHA = "0184d2c0b740740ea0462d1cf17e05de9f4dd050edfe387b354f4e91bc0685e5"

FIFO_ALIAS = b"""package main

import "fmt"

func main() {
    left := make(chan int, 1)
    right := make(chan int, 1)
    carrier := make(chan chan int, 2)
    alias := left
    carrier <- right
    carrier <- alias
    select {
    case <-carrier <- 70:
    default:
    }
    select {
    case <-carrier <- 90:
    default:
    }
    fmt.Println(<-right, <-left)
}
"""

NESTED_SNAPSHOT = b"""package main

import "fmt"

func main() {
    first := make(chan int, 2)
    second := make(chan int, 1)
    carrier := make(chan chan int, 2)
    alias := first
    first <- 11
    alias <- 21
    second <- 13
    carrier <- second
    carrier <- alias
    x := <-<-carrier
    y := <-<-carrier
    fmt.Println(x, y, <-first, y)
}
"""

BLANK_DISCARD_FIFO = b"""package main

import "fmt"

func main() {
    c := make(chan int, 2)
    alias := c
    select {
    case _ = <-alias:
        fmt.Println("unexpected")
    default:
        fmt.Println("empty")
    }
    c <- 17
    alias <- 29
    select {
    case _ = <-alias:
        fmt.Println("discarded")
    default:
        fmt.Println("unexpected")
    }
    fmt.Println(<-c)
}
"""

CLOSED_STATUS_FIFO = b"""package main

import "fmt"

func main() {
    c := make(chan int, 2)
    alias := c
    c <- 0
    alias <- 7
    close(alias)
    x, ok := <-c
    fmt.Println(x, ok)
    x, ok = <-alias
    fmt.Println(x, ok)
    x, ok = <-c
    fmt.Println(x, ok)
    x, ok = <-alias
    fmt.Println(x, ok)
}
"""

SELECT_STATUS_DEFAULT = b"""package main

import "fmt"

func main() {
    ch := make(chan int, 1)
    select {
    case v, ok := <-ch:
        fmt.Println(v, ok)
    default:
        fmt.Println(41, false)
    }
    close(ch)
    select {
    case v, ok := <-ch:
        fmt.Println(v, ok)
    default:
        fmt.Println(42, true)
    }
}
"""

SELECT_STATUS_FIFO = b"""package main

import "fmt"

func main() {
    ch := make(chan int, 2)
    alias := ch
    ch <- 0
    alias <- 17
    close(alias)
    select {
    case v, ok := <-alias:
        fmt.Println(v, ok)
    }
    select {
    case v, ok := <-ch:
        fmt.Println(v, ok)
    }
    select {
    case v, ok := <-alias:
        fmt.Println(v, ok)
    }
}
"""


def digest(data):
    return hashlib.sha256(data).hexdigest()


def save(stem, stdout, stderr, status):
    if stem is not None:
        stem.with_suffix(".stdout").write_bytes(stdout)
        stem.with_suffix(".stderr").write_bytes(stderr)
        stem.with_suffix(".status").write_text(f"{status}\n")


def run(argv, cwd, env, *, timeout=75, logs=None):
    cmd = list(map(str, argv))
    try:
        child = subprocess.run(cmd, cwd=cwd, env=env, timeout=timeout,
                               stdin=subprocess.DEVNULL, capture_output=True)
    except subprocess.TimeoutExpired as error:
        save(logs, error.stdout or b"", error.stderr or b"", "timeout")
        raise
    save(logs, child.stdout, child.stderr, child.returncode)
    if child.returncode:
        raise RuntimeError(f"{cmd!r} exit {child.returncode}: {child.stderr!r}")
    return child.stdout


def observe(executable, cwd, env, expected, logs):
    stdout = run([executable], cwd, env, timeout=5, logs=logs)
    stderr = logs.with_suffix(".stderr").read_bytes()
    if (stdout, stderr) != (expected, b""):
        raise AssertionError((stdout, stderr, expected))
    return {"status": 0, "stdout": stdout.decode(), "stderr": ""}


def verify(root, proof, compiler, go_env, rust_env, name, data, expected, handoffs, receives, *,
           nested_receives=0, blank_discards=0, receive_pairs=False, selected_status=False):
    proof.mkdir()
    (proof / "source.go.in").write_bytes(data)
    src = root / "go"
    src.mkdir(parents=True)
    source = src / name
    source.write_bytes(data)
    (src / "go.mod").write_text("module example.invalid/channel-handles\n\ngo 1.26.3\n")
    native = root / "go-reference"
    run(["go", "build", "-p=1", "-buildvcs=false", "-o", native, "."], src, go_env, logs=proof / "go-build")
    result = {"source_sha256": digest(data), "go": observe(native, root, go_env, expected, proof / "go")}
    emitted = root / "rust"
    run([compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
         "--postprocess", "none", "--out", emitted], root, go_env, logs=proof / "translate")
    shutil.copytree(emitted, proof / "generated")
    manifest = json.loads((emitted / "go2rust-manifest.json").read_bytes())["files"]
    leaf = "src/ported/" + Path(name).with_suffix(".rs").name
    if len(manifest) != 1 or tuple(manifest[0][k] for k in ("go", "sha256", "rust")) != (name, digest(data), leaf):
        raise AssertionError(manifest)
    rust = (emitted / leaf).read_bytes()
    if selected_status:
        guarded = re.findall(rb"if _g_status_sel\.can_recv\(\) \{\s*"
                             rb"let \([^()]*\) = _g_status_sel\.recv_status\(\);", rust)
        events = (len(guarded), rust.count(b".recv_status()"), rust.count(b".close()"))
        if events != (receives, receives, 1):
            raise AssertionError(("expected real two-result receives inside readiness guards", events))
        result.update(emitted_sha256=digest(rust), emitted_receive_status_arms=receives)
    elif receive_pairs:
        events = (rust.count(b".recv_status()"), rust.count(b".close()"), rust.count(b"let (mut "))
        if events != (receives, 1, 1):
            raise AssertionError(("expected actual paired receives, close and mutable results", events))
        if name == Path(STATUS_PATH).name and (
                rust.count(b'::std::eprintln!(') != 2 or rust.count(b'panic!("{}", "fail");') != 2):
            raise AssertionError("the two original scalar checks were not retained")
        result.update(emitted_sha256=digest(rust), receive_status_calls=receives,
                      total_receives=receives)
    elif blank_discards:
        events = (rust.count(b"if _g_ch_sel_0.can_recv()"),
                  rust.count(b"let _ = _g_ch_sel_0.recv();"), rust.count(b".recv()"))
        if events != (blank_discards, blank_discards, receives):
            raise AssertionError(("expected conditional real discard receives", events))
        if name == Path(DISCARD_PATH).name:
            for check in (b'::std::panic!("{}", "BUG: recv should not");',
                          b'::std::panic!("{}", "BUG: recv should");'):
                if rust.count(check) != 1:
                    raise AssertionError("original inactive diagnostic not retained")
        result.update(emitted_sha256=digest(rust), select_blank_discards=blank_discards,
                      total_receives=receives)
    else:
        events = (rust.count(b".send(Some("), rust.count(b'.recv().expect("proved queued channel")'),
                  rust.count(b"if target.can_send()"), rust.count(b"target.send(value)"),
                  rust.count(b".recv()"), rust.count(b"Option<crate::go_channel::Channel<i64>>"))
        selected_sends = handoffs - nested_receives
        if events != (handoffs, handoffs, selected_sends, selected_sends, receives, 1):
            raise AssertionError(("expected real typed handle transfers and receives", events))
        if rust.count(b'.recv().expect("proved queued channel").recv()') != nested_receives:
            raise AssertionError("expected exactly one chained receive per consumed nested handle")
        if name == Path(NESTED_PATH).name and b'::std::eprintln!("{} {} {}", "BUG:", ' not in rust:
            raise AssertionError("original nested read check was not emitted")
        result.update(emitted_sha256=digest(rust), channel_handle_handoffs=handoffs,
                      total_receives=receives)
        if nested_receives:
            result["nested_receives"] = nested_receives
    if source.read_bytes() != data:
        raise AssertionError("translation modified its source copy")
    shutil.rmtree(src)
    native.unlink()
    for profile, flags in (("debug", ()), ("release", ("--release",))):
        stdout = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                     emitted, rust_env, logs=proof / (profile + "-build"))
        executables = [candidate for line in stdout.splitlines() if (candidate := json.loads(line).get("executable"))]
        if len(executables) != 1:
            raise AssertionError(executables)
        result[profile] = observe(executables[0], emitted, rust_env, expected, proof / profile)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("official", type=Path)
    parser.add_argument("evidence", type=Path)
    parser.add_argument("--nested-receive", type=Path)
    parser.add_argument("--blank-discard", type=Path)
    parser.add_argument("--receive-status", type=Path)
    parser.add_argument("--hebi-select-status", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    evidence = args.evidence.resolve(strict=True)
    original = args.official.read_bytes()
    if args.official.name != "sendstmt.go" or digest(original) != ORIGINAL_SHA:
        raise AssertionError("expected exact Go 1.26.3 sendstmt.go")
    nested = None
    if args.nested_receive is not None:
        nested = args.nested_receive.read_bytes()
        if args.nested_receive.name != Path(NESTED_PATH).name or digest(nested) != NESTED_SHA:
            raise AssertionError("expected exact Go 1.26.3 issue8011.go")
    discard = None
    if args.blank_discard is not None:
        discard = args.blank_discard.read_bytes()
        if args.blank_discard.name != Path(DISCARD_PATH).name or digest(discard) != DISCARD_SHA:
            raise AssertionError("expected exact Go 1.26.3 bug225.go")
    status = None
    if args.receive_status is not None:
        status = args.receive_status.read_bytes()
        if args.receive_status.name != Path(STATUS_PATH).name or digest(status) != STATUS_SHA:
            raise AssertionError("expected exact Go 1.26.3 bug234.go")
    hebi = None
    if args.hebi_select_status is not None:
        hebi = args.hebi_select_status.read_bytes()
        if args.hebi_select_status.name != Path(HEBI_PATH).name + ".in" or digest(hebi) != HEBI_SHA:
            raise AssertionError("expected exact pinned Hebi 1080-select-recv-ok.go")
    keep = ("PATH", "HOME", "RUSTUP_HOME", "RUSTUP_TOOLCHAIN", "GOCACHE", "GOMODCACHE", "TMPDIR", "GOTMPDIR")
    go_env = {key: os.environ[key] for key in keep if key in os.environ}
    go_env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                  GOCOMPILEDEBUG="", GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64",
                  GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    cwd = Path.cwd()
    if run(["go", "version"], cwd, go_env) != b"go version go1.26.3 linux/amd64\n":
        raise AssertionError("expected pinned Go")
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], cwd, go_env).strip())) / "bin"
    if run([sysroot / "rustc", "--version"], cwd, go_env).split()[1] != b"1.93.1":
        raise AssertionError("expected pinned Rust")
    with tempfile.TemporaryDirectory(prefix="sealed-channel-handle-") as temp:
        root = Path(temp)
        tools = root / "tools"
        tools.mkdir()
        for prog in ("cargo", "rustc", "rustdoc"):
            (tools / prog).symlink_to(sysroot / prog)
        for prog in ("cc", "gcc", "as", "ld", "ar", "ranlib"):
            if system := shutil.which(prog):
                (tools / prog).symlink_to(system)
        rust_env = {"PATH": str(tools), "HOME": temp, "TMPDIR": temp, "CARGO_HOME": temp + "/cargo",
                    "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                    "RUSTFLAGS": "-Awarnings"}
        if shutil.which("go", path=rust_env["PATH"]):
            raise AssertionError("Go on Cargo PATH")
        rows = {
            "official": verify(root / "official", evidence / "official", compiler, go_env, rust_env,
                               "sendstmt.go", original, b"", 1, 3),
            "fifo_alias_control": verify(root / "control", evidence / "fifo-alias-control", compiler, go_env,
                                         rust_env, "handle_fifo.go", FIFO_ALIAS, b"70 90\n", 2, 4),
        }
        if nested is not None:
            rows["official_nested_receive"] = verify(
                root / "nested", evidence / "official-nested-receive", compiler, go_env, rust_env,
                Path(NESTED_PATH).name, nested, b"", 1, 2, nested_receives=1)
            rows["nested_snapshot_control"] = verify(
                root / "snapshot", evidence / "nested-snapshot-control", compiler, go_env, rust_env,
                "nested_snapshot.go", NESTED_SNAPSHOT, b"13 11 21 11\n", 2, 5, nested_receives=2)
        if discard is not None:
            rows["official_blank_discard"] = verify(
                root / "discard", evidence / "official-blank-discard", compiler, go_env, rust_env,
                Path(DISCARD_PATH).name, discard, b"", 0, 2, blank_discards=2)
            rows["blank_discard_fifo_control"] = verify(
                root / "discard-fifo", evidence / "blank-discard-fifo-control", compiler, go_env, rust_env,
                "discard_fifo.go", BLANK_DISCARD_FIFO, b"empty\ndiscarded\n29\n", 0, 3, blank_discards=2)
        if status is not None:
            rows["official_receive_status"] = verify(
                root / "status", evidence / "official-receive-status", compiler, go_env, rust_env,
                Path(STATUS_PATH).name, status, b"", 0, 2, receive_pairs=True)
            rows["closed_status_fifo_control"] = verify(
                root / "status-fifo", evidence / "closed-status-fifo-control", compiler, go_env, rust_env,
                "closed_status_fifo.go", CLOSED_STATUS_FIFO, b"0 true\n7 true\n0 false\n0 false\n",
                0, 4, receive_pairs=True)
        if hebi is not None:
            rows["hebi_selected_receive_status"] = verify(
                root / "hebi", evidence / "hebi-selected-receive-status", compiler, go_env, rust_env,
                Path(HEBI_PATH).name, hebi, b"0 false\n", 0, 1, selected_status=True)
            rows["select_status_default_control"] = verify(
                root / "select-default", evidence / "select-status-default-control", compiler, go_env, rust_env,
                "select_status_default.go", SELECT_STATUS_DEFAULT, b"41 false\n0 false\n",
                0, 2, selected_status=True)
            rows["select_status_fifo_alias_control"] = verify(
                root / "select-fifo", evidence / "select-status-fifo-alias-control", compiler, go_env, rust_env,
                "select_status_fifo.go", SELECT_STATUS_FIFO, b"0 true\n17 true\n0 false\n",
                0, 3, selected_status=True)
    receipt = {"compiler_sha256": digest(compiler.read_bytes()), "rust_go_free": True,
               "upstream_repo": UPSTREAM, "upstream_commit": REVISION, "upstream_path": UPSTREAM_PATH,
               "observations": rows}
    if nested is not None:
        receipt["upstream_nested_receive_path"] = NESTED_PATH
    if discard is not None:
        receipt["upstream_blank_discard_path"] = DISCARD_PATH
    if status is not None:
        receipt["upstream_receive_status_path"] = STATUS_PATH
    if hebi is not None:
        receipt["external_conformance_source"] = {
            "repository": HEBI_REPO, "commit": HEBI_REVISION, "path": HEBI_PATH, "sha256": HEBI_SHA,
        }
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")


if __name__ == "__main__":
    main()
