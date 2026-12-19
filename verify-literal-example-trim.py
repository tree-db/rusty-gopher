#!/usr/bin/env python3
"""Verify true literal TrimSpace, original dynamic behavior, and typed identity."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import shutil
import tempfile

if not __debug__:
    raise SystemExit("verifier requires enabled assertions")

LITERAL = r'''package replay

import (
    "fmt"
    trim "strings"
)

func Example() {
    const edge = "\u00a0\u2003"
    const center = "inside    stays"
    x := trim.TrimSpace(edge + center + "\u2028\u3000")
    fmt.Println(x)
    all := trim.TrimSpace("\t \r\n\u0085\u1680\u202f\u205f\u3000")
    fmt.Println(len(all))
    bad := trim.TrimSpace("\u2003\xff  \xc0\u00a0")
    fmt.Println(len(bad), bad[0], bad[1], bad[2], bad[3])
    notSpace := trim.TrimSpace("\u200bx\u200b")
    fmt.Println(len(notSpace))
    // Output:
    // inside    stays
    // 0
    // 4 255 32 32 192
    // 7
}
'''
DYNAMIC = r'''package replay

import ("fmt"; clean "strings")

func Example() {
    input := "\t\u2002 dynamic  input\u3000"
    fmt.Println(clean.TrimSpace(input))
    // Output:
    // dynamic  input
}
'''
LOCAL = r'''package replay
import "fmt"

func TrimSpace(s string) string { return " local " + s }
func Example() {
    fmt.Println("x" + TrimSpace(" raw ") + "x")
    // Output:
    // x local  raw x
}
'''
CAPTURE = r'''package replay
import ("fmt"; clean "strings")

func Example() {
    alias := clean.TrimSpace
    fmt.Println(alias(" x "))
    // Output:
    // x
}
'''


def run(command, cwd, env):
    return subprocess.run([str(x) for x in command], cwd=cwd, env=env, capture_output=True, timeout=95)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def regular_files(root):
    return {str(p.relative_to(root)): p.read_bytes() for p in root.rglob("*") if p.is_file()}


def expect_ok(p):
    assert p.returncode == 0, (p.returncode, p.stdout, p.stderr)
    return p


def main(a, root):
    go, rustc = [Path(shutil.which(x)).resolve() for x in ("go", "rustc")]
    old, new = a.old.resolve(strict=True), a.new.resolve(strict=True)
    for binary, digest in ((old, a.old_sha), (new, a.new_sha)):
        assert sha(binary.read_bytes()) == digest
    go_env = os.environ.copy()
    for k in ("GOEXPERIMENT", "GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG"):
        go_env.pop(k, None)
    if bridge := go_env.pop("RG_LITERAL_TRIM_GOCACHEPROG", ""):
        go_env["GOCACHEPROG"] = bridge
    go_env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local",
                  GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert expect_ok(run([go, "version"], root, go_env)).stdout.strip() == b"go version go1.26.3 linux/amd64"
    sys = Path(expect_ok(run([rustc, "--print", "sysroot"], root, go_env)).stdout.decode().strip())
    rustc = sys / "bin/rustc"
    links = root / "linkers"
    links.mkdir()
    for b in ("cc", "gcc", "ar", "as", "ld"):
        (links / b).symlink_to(Path(shutil.which(b)).resolve())
    rust_env = dict(PATH=str(links), HOME=str(root), LANG="C.UTF-8")
    assert shutil.which("go", path=rust_env["PATH"]) is None
    rust_profile = expect_ok(run([rustc, "-vV"], root, rust_env)).stdout
    assert b"release: 1.93.1\n" in rust_profile and b"host: x86_64-unknown-linux-gnu\n" in rust_profile
    record = {"old_sha256": a.old_sha, "new_sha256": a.new_sha, "cases": {}, "rust": rust_profile.decode()}
    for name, source in dict(literal=LITERAL, dynamic=DYNAMIC, local=LOCAL, captured=CAPTURE).items():
        d = root / name
        d.mkdir()
        src = d / "go"
        src.mkdir()
        (src / "go.mod").write_text("module replay.invalid/trim\ngo 1.26\n")
        (src / "source.go").write_text("package replay\n")
        (src / "example_test.go").write_text(source)
        go_test = expect_ok(run([go, "test", "-p=1", "-buildvcs=false", "-count=1", "-v", "-run", "^Example$", "."],
                                src, go_env))
        assert b"--- PASS: Example " in go_test.stdout
        x = a.evidence / name
        x.mkdir()
        (x / "go.stdout").write_bytes(go_test.stdout)
        nodes = {}
        for kind, binary in (("before", old), ("after", new)):
            out = d / kind
            result = run([binary, "translate", "--source", src, "--package", ".", "--tests", "examples",
                          "--postprocess", "none", "--out", out], src, go_env)
            if name == "captured":
                assert result.returncode == 2 and not out.exists() and not result.stdout
                why = json.loads(result.stderr)
                assert why["code"] == "unsupported" and why["path"] == "example_test.go", why
                nodes[kind] = why
                continue
            expect_ok(result)
            nodes[kind] = regular_files(out)
        if name == "captured":
            assert nodes["before"] == nodes["after"]
            record["cases"][name] = nodes["after"]
            continue
        after = nodes["after"]
        if name == "literal":
            assert not any(b"strings_trim_space" in b for b in after.values())
            assert b"[255,32,32,192,]" in after["src/ported/example_test.rs"]
        else:
            assert nodes["before"] == after
            assert any(b"strings_trim_space" in b for b in after.values()) == (name == "dynamic")
        shorthand = {}
        for label, profile in (("debug", ()), ("release", ("-C", "opt-level=2"))):
            out = d / "after"
            executable = d / label
            expect_ok(run([rustc, "--test", "--edition=2021", "-Awarnings", *profile,
                           out / "src/lib.rs", "-o", executable], out, rust_env))
            q = expect_ok(run([executable], out, rust_env))
            assert b"::g_Example ... ok" in q.stdout, q.stdout
            (x / (label + ".stdout")).write_bytes(q.stdout)
            shorthand[label] = sha(q.stdout)
            executable.unlink()
        record["cases"][name] = {"native": shorthand, "go_sha256": sha(go_test.stdout)}
    (a.evidence / "summary.json").write_text(json.dumps(record, sort_keys=True, indent=2) + "\n")


p = argparse.ArgumentParser(description=__doc__)
p.add_argument("old", type=Path)
p.add_argument("old_sha")
p.add_argument("new", type=Path)
p.add_argument("new_sha")
p.add_argument("evidence", type=Path)
a = p.parse_args()
a.evidence = a.evidence.resolve()
a.evidence.mkdir()
with tempfile.TemporaryDirectory(prefix="literal-example-trim-") as d:
    main(a, Path(d))
