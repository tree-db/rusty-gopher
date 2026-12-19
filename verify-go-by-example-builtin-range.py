#!/usr/bin/env python3
"""Semantic replay: GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

UPSTREAM = "https://github.com/mmcgrana/gobyexample"
UPSTREAM_COMMIT = "0383d41ee84bd75e07cd5603944af1613477f421"
GO_PATH = "examples/range-over-built-in-types/range-over-built-in-types.go"
GO_BLOB = "6a55eb1488e53e8151c193f1cc57e02766ac91ff"
GO_SHA = "cf72a169a87925cedd2637e7025edcd691740271ef3b3510758a08360b604a41"
MERGED_COMPILER = "61189742402604ef38a46247d730180380bbbbb1"
MERGED_TREE = "d0fd827d3efbc10f2d2b018db4d44f31ba378e5b"
BUILT_COMPILER = "99d40d8b7a6588d42838821cc40bc873500782de"
BUILT_TREE = "37ece8fbedfecd8f8a10d8f405b415f203af3df7"
COMPILER_SHA = "b9c5482f158ffb30b37d1df03fdde534f18c143a75ec76fe5856aeac33506a14"
JOIN_COMPILER_SHA = "210ced8aa3c5575d61d1eee347a8f3ed5dae181420351f4c25f147f788e5095a"
QUALIFIED_COMPILERS = {
    COMPILER_SHA: {"merged": MERGED_COMPILER, "merged_tree": MERGED_TREE,
                   "built": BUILT_COMPILER, "built_tree": BUILT_TREE, "sha256": COMPILER_SHA},
    JOIN_COMPILER_SHA: {"merged": "32e8cd1d2c3da2c7352bf095c3d21fb818607770",
                        "merged_tree": "447974bf354db9142ee9302b0ec18087f454a961",
                        "built": "bc07d030ab70a2907b5ceb2dccf6c421ad15ae7d",
                        "built_tree": "4d97fcdceba9b109c5bcc8cef3c127ae517c9718",
                        "sha256": JOIN_COMPILER_SHA},
}

CONTROL = br'''
package main

import "fmt"

func main() {
    values := map[string]string{"a": "A", "b": "B", "c": "C"}
    first := true
    for k, v := range values {
        if first {
            fmt.Printf("first:%s=%s\n", k, v)
            first = false
            if k == "a" {
                delete(values, "b")
                values["c"] = "C*"
            } else if k == "b" {
                delete(values, "c")
                values["a"] = "A*"
            } else {
                delete(values, "a")
                values["b"] = "B*"
            }
        } else {
            fmt.Printf("next:%s=%s\n", k, v)
        }
    }
    a, haveA := values["a"]
    b, haveB := values["b"]
    c, haveC := values["c"]
    size := len(values)
    fmt.Printf("remain:%d a=%t:%q b=%t:%q c=%t:%q\n", size, haveA, a, haveB, b, haveC, c)
}
'''.lstrip()


def lesson(stdout):
    lines = stdout.splitlines(keepends=True)
    assert len(lines) == 8, lines
    assert lines[:2] == [b"sum: 9\n", b"index: 1\n"], lines
    assert set(lines[2:4]) == {b"a -> apple\n", b"b -> banana\n"}, lines
    assert set(lines[4:6]) == {b"key: a\n", b"key: b\n"}, lines
    assert lines[6:] == [b"0 103\n", b"1 111\n"], lines
    return chr(lines[2][0]) + "/" + chr(lines[4][5])


def live_map(stdout):
    lines = stdout.splitlines(keepends=True)
    assert len(lines) == 3, lines
    admissible = {
        b"first:a=A\n": (b"next:c=C*\n", b'remain:2 a=true:"A" b=false:"" c=true:"C*"\n'),
        b"first:b=B\n": (b"next:a=A*\n", b'remain:2 a=true:"A*" b=true:"B" c=false:""\n'),
        b"first:c=C\n": (b"next:b=B*\n", b'remain:2 a=false:"" b=true:"B*" c=true:"C"\n'),
    }
    assert tuple(lines[1:]) == admissible.get(lines[0]), lines
    return chr(lines[0][6])


def exercise_oracles():
    good = b"sum: 9\nindex: 1\na -> apple\nb -> banana\nkey: b\nkey: a\n0 103\n1 111\n"
    assert lesson(good) == "a/b"
    # Every pair of legal block orders is admitted independently, even
    # when the native runtime never happens to observe all four.
    examples = {
        "a/a": (b"a -> apple\nb -> banana\n", b"key: a\nkey: b\n"),
        "a/b": (b"a -> apple\nb -> banana\n", b"key: b\nkey: a\n"),
        "b/a": (b"b -> banana\na -> apple\n", b"key: a\nkey: b\n"),
        "b/b": (b"b -> banana\na -> apple\n", b"key: b\nkey: a\n"),
    }
    for branch, (values, keys) in examples.items():
        assert lesson(b"sum: 9\nindex: 1\n" + values + keys + b"0 103\n1 111\n") == branch
    control = b"first:a=A\nnext:c=C*\n" + b'remain:2 a=true:"A" b=false:"" c=true:"C*"\n'
    assert live_map(control) == "a"
    invalid = [
        (lesson, good.replace(b"a -> apple", b"a -> banana")),
        (lesson, good.replace(b"key: b", b"key: a")),
        (lesson, good.replace(b"b -> banana\nkey: b", b"key: b\nb -> banana")),
        (lesson, good.replace(b"0 103\n1 111", b"1 111\n0 103")),
        (lesson, good[:-1]),
        (live_map, control.replace(b"next:c=C*", b"next:c=C")),
        (live_map, control.replace(b"next:c=C*", b"next:b=B")),
        (live_map, control.replace(b"b=false", b"b=true")),
    ]
    for check, mutant in invalid:
        try:
            check(mutant)
        except AssertionError:
            continue
        raise AssertionError(("oracle admitted a corrupt output", mutant))


def run(args, cwd, env):
    r = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120)
    assert r.returncode == 0 and r.stderr == b"", (args, r.returncode, r.stdout, r.stderr)
    return r.stdout


def main():
    if not __debug__:
        raise SystemExit("range semantic verifier requires Python assertions; do not optimize")
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    compiler, upstream = (Path(x).resolve() for x in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    pinned = (upstream / GO_PATH).read_bytes()
    assert hashlib.sha256(pinned).hexdigest() == GO_SHA
    assert hashlib.sha1(b"blob " + str(len(pinned)).encode() + b"\0" + pinned).hexdigest() == GO_BLOB
    digest = hashlib.sha256(compiler.read_bytes()).hexdigest()
    assert digest in QUALIFIED_COMPILERS, digest
    compiler_proof = QUALIFIED_COMPILERS[digest]
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOPROXY="off",
               GOTOOLCHAIN="local", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="1")
    for key in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    bridge = env.pop("RG_BUILTIN_RANGE_GOCACHEPROG", None)
    if bridge:
        env["GOCACHEPROG"] = bridge
    exercise_oracles()
    with tempfile.TemporaryDirectory(prefix="builtin-range-") as temp:
        top = Path(temp)
        assert run(["go", "env", "GOVERSION"], top, env) == b"go1.26.3\n"
        compiler_go = run(["go", "version", "-m", str(compiler)], top, env).splitlines()[0].split()[-1]
        assert compiler_go == b"go1.26.3"
        rust_meta = run(["rustc", "-vV"], top, env).decode().splitlines()
        rust_host = [line.removeprefix("host: ") for line in rust_meta if line.startswith("host: ")]
        assert rust_meta[0].split()[1] == "1.93.1" and rust_host == ["x86_64-unknown-linux-gnu"], rust_meta
        checkout = (upstream / ".git").exists()
        if checkout:
            assert run(["git", "rev-parse", "HEAD"], upstream, env).strip().decode() == UPSTREAM_COMMIT
            assert run(["git", "rev-parse", "HEAD:" + GO_PATH], upstream, env).strip().decode() == GO_BLOB
        tools, home = top / "tools", top / "home"
        tools.mkdir()
        home.mkdir()
        sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], top, env).strip())) / "bin"
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysroot / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ld", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
        all_profiles = {}
        for name, filename, raw, validate in (
                ("upstream", Path(GO_PATH).name, pinned, lesson), ("live_delete_overwrite", "live.go", CONTROL, live_map)):
            case = top / name
            src, out = case / "go", case / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/builtinrange/{name}\n\ngo 1.26.3\n")
            (src / filename).write_bytes(raw)
            proof = None if evidence is None else evidence / name
            if proof is not None:
                proof.mkdir()
                (proof / (filename + ".in")).write_bytes(raw)
            counters = {}

            def sample(profile, executable, cwd, process_env):
                observed = {}
                for index in range(16):
                    stdout = run([str(executable)], cwd, process_env)
                    branch = validate(stdout)
                    observed[branch] = observed.get(branch, 0) + 1
                    if proof is not None:
                        (proof / f"{profile}-{index:02d}.stdout").write_bytes(stdout)
                counters[profile] = observed

            go_exe = case / "go-oracle"
            run(["go", "build", "-p", "1", "-buildvcs=false", "-o", str(go_exe), "."], src, env)
            sample("go", go_exe, src, env)
            run([str(compiler), "translate", "--source", str(src), "--package", ".",
                 "--tests", "omit", "--postprocess", "none", "--out", str(out)], case, env)
            manifests = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(manifests) == 1 and manifests[0]["go"] == filename
            assert manifests[0]["sha256"] == hashlib.sha256(raw).hexdigest()
            assert b"keys_at_range_start()" in (out / manifests[0]["rust"]).read_bytes()
            shutil.rmtree(src)
            go_exe.unlink()
            assert not os.path.lexists(src) and not list(out.rglob("*.go"))
            for profile in ("debug", "release"):
                flags = ["--release"] if profile == "release" else []
                run(["cargo", "build", "--offline", "--locked", "--quiet", *flags], out, rust_env)
                sample(profile, out / "target" / profile / "go2rust-output", out, rust_env)
                shutil.rmtree(out / "target")
            if proof is not None:
                shutil.copytree(out, proof / "generated")
            all_profiles[name] = counters
            shutil.rmtree(case)
        receipt = {"upstream": {"repository": UPSTREAM, "commit": UPSTREAM_COMMIT, "path": GO_PATH,
                                "git_blob": GO_BLOB, "sha256": GO_SHA,
                                "verification": "git-and-bytes" if checkout else "pinned-snapshot-bytes"},
                   "compiler": compiler_proof,
                   "toolchains": {"go": "go1.26.3 linux/amd64 v1", "rustc_verbose": rust_meta,
                                  "native_rust_host": rust_host[0]},
                   "observed_order_counts": all_profiles, "repetitions_per_profile": 16,
                   "oracle_corruption_controls": 8, "oracle_legal_map_block_combinations": 4}
        payload = json.dumps(receipt, indent=2, sort_keys=True) + "\n"
        if evidence is not None:
            (evidence / "receipt.json").write_text(payload)
    sys.stdout.write(payload)
    print("PASS: unchanged built-in range and live delete/overwrite control, independently validated allowed traces")


if __name__ == "__main__":
    main()
