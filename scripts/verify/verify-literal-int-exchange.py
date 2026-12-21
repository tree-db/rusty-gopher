"""Positive Go/Rust parity for a proved unbuffered literal call."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

DOC_BLOB = "4449155ed48db0c5193ae24b616a10464bf9353a"
ORIGINAL_SHA = "e1a70acfb528c02002b108a2aedeae5bffccc268d8dba8a249f6a2565204efc2"
CALLABLE = b"""package main

import "fmt"

func main() {
    channel := make(chan int)
    x := 10
    y := 7
    publish := func(v int, out chan<- int, tail int) {
        out <- v*100 + tail
    }
    go publish(x+1, channel, y-5)
    fmt.Println(<-channel)
}
"""


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def record_raw(stem, stdout, stderr, status):
    stem.with_suffix(".stdout").write_bytes(stdout)
    stem.with_suffix(".stderr").write_bytes(stderr)
    stem.with_suffix(".status").write_text(f"{status}\n")


def run(cmd, root, env, timeout=75, logs=None):
    cmd = list(map(str, cmd))
    try:
        result = subprocess.run(cmd, cwd=root, env=env, timeout=timeout,
                                stdin=subprocess.DEVNULL, capture_output=True)
    except subprocess.TimeoutExpired as error:
        if logs is not None:
            record_raw(logs, error.stdout or b"", error.stderr or b"", "timeout")
        raise
    if logs is not None:
        record_raw(logs, result.stdout, result.stderr, result.returncode)
    if result.returncode:
        raise RuntimeError(f"{cmd!r} exit {result.returncode}: {result.stderr!r}")
    return result


def observe(executable, root, env, expect, logs):
    result = run([executable], root, env, timeout=5, logs=logs)
    if (result.stdout, result.stderr) != (expect, b""):
        raise AssertionError((result.stdout, result.stderr, expect))
    return {"status": result.returncode, "stdout": result.stdout.decode(), "stderr": ""}


def replay(root, compiler, env, rust, evidence, label, data, expect, count):
    proof = evidence / label
    proof.mkdir()
    (proof / "source.go.in").write_bytes(data)
    work = root / label
    src = work / "go"
    src.mkdir(parents=True)
    source = src / "main.go"
    source.write_bytes(data)
    (src / "go.mod").write_text("module example.invalid/literal-exchange\n\ngo 1.26.3\n")
    go_app = work / "reference"
    run(["go", "build", "-p=1", "-buildvcs=false", "-o", go_app, "."], src, env, logs=proof / "go-build")
    result = {"source_sha256": sha256(data), "go": observe(go_app, work, env, expect, proof / "go")}
    output = work / "rust"
    run([compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
         "--postprocess", "none", "--out", output], work, env, logs=proof / "translate")
    shutil.copytree(output, proof / "generated")
    files = json.loads((output / "go2rust-manifest.json").read_bytes())["files"]
    if len(files) != 1 or (files[0]["go"], files[0]["sha256"], files[0]["rust"]) != (
            "main.go", sha256(data), "src/ported/main.rs"):
        raise AssertionError(files)
    body = (output / files[0]["rust"]).read_bytes()
    if (body.count(b"scope.spawn("), body.count(b".send("), body.count(b".recv()"),
            body.count(b"sync_channel::<i64>(0)")) != (1, count, count, 1):
        raise AssertionError("expected exact real send/receive count and unbuffered capacity")
    if label == "immutable-callable":
        sender = body.index(b"let _g_lit_arg_1 = _g_lit_sender;")
        launch = body.index(b"scope.spawn(")
        if not sender < launch or b"_g_lit_arg_1.send(" not in body[launch:]:
            raise AssertionError("expected caller-captured middle sender argument")
    if source.read_bytes() != data:
        raise AssertionError("translation modified the original source")
    shutil.rmtree(src)
    go_app.unlink()
    result["emitted_sha256"] = sha256(body)
    result["worker_count"] = 1
    result["send_receive_pairs"] = count
    for profile, flags in (("debug", ()), ("release", ("--release",))):
        build = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                    output, rust, logs=proof / (profile + "-build"))
        apps = [exe for line in build.stdout.splitlines() if (exe := json.loads(line).get("executable"))]
        if len(apps) != 1:
            raise AssertionError(apps)
        result[profile] = observe(apps[0], output, rust, expect, proof / profile)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("pinned_original", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    original = args.pinned_original.read_bytes()
    if sha256(original) != ORIGINAL_SHA:
        raise AssertionError("expected exact positive documentation block")
    evidence = args.evidence.resolve(strict=True)
    keep = ("PATH", "HOME", "RUSTUP_HOME", "RUSTUP_TOOLCHAIN", "GOCACHE", "GOMODCACHE", "TMPDIR", "GOTMPDIR")
    env = {name: os.environ[name] for name in keep if name in os.environ}
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
               GOCOMPILEDEBUG="", GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    cwd = Path.cwd()
    if run(["go", "version"], cwd, env).stdout != b"go version go1.26.3 linux/amd64\n":
        raise AssertionError("expected pinned Go")
    tools = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], cwd, env).stdout.strip())) / "bin"
    if run([tools / "rustc", "--version"], cwd, env).stdout.split()[1] != b"1.93.1":
        raise AssertionError("expected pinned Rust")
    with tempfile.TemporaryDirectory(prefix="closed-literal-exchange-") as temp:
        root = Path(temp)
        path = root / "tools"
        path.mkdir()
        for prog in ("cargo", "rustc", "rustdoc"):
            (path / prog).symlink_to(tools / prog)
        for prog in ("cc", "gcc", "as", "ld", "ar", "ranlib"):
            if system := shutil.which(prog):
                (path / prog).symlink_to(system)
        rust = {"PATH": str(path), "HOME": temp, "TMPDIR": temp, "CARGO_HOME": temp + "/cargo",
                "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                "RUSTFLAGS": "-Awarnings"}
        if shutil.which("go", path=rust["PATH"]):
            raise AssertionError("Go on Cargo PATH")
        cases = {
            "original": replay(root, compiler, env, rust, evidence, "original", original, b"2\n", 2),
            "immutable_callable": replay(root, compiler, env, rust, evidence, "immutable-callable",
                                         CALLABLE, b"1102\n", 1),
        }
    record = {"compiler_sha256": sha256(compiler.read_bytes()), "document_git_blob": DOC_BLOB,
              "rust_go_free": True, "channel_capacity": 0, "cases": cases}
    (evidence / "receipt.json").write_text(json.dumps(record, indent=2) + "\n")


if __name__ == "__main__":
    main()
