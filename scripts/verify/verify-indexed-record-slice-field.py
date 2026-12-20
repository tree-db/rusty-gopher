#!/usr/bin/env python3
"""Replay the narrow live slice-record update with a prebuilt translator."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

GOOD = b'''package main
import "fmt"
type Row struct{ Mark int; Left, Right []string }
func chosen() int { return 0 }
func main() {
    rows := []Row{{Mark:1, Right:[]string{"outside"}}, {Mark:9, Left:[]string{"keep"}, Right:[]string{"before"}}}
    alias := rows[1:]
    target := alias
    before := rows[1]
    source := []string{"prefix","middle","tail"}
    i, low, high := 0, 1, 2
    target[i].Right = source[low:high]
    source[1] = "changed"
    fmt.Println(rows[0].Right[0], alias[0].Mark, alias[0].Left[0], alias[0].Right[0], before.Right[0])
}
'''
ASSIGN = b"target[i].Right = source[low:high]"
WANT = b"outside 9 keep changed before\n"
FAULT = b'''package main
type Row struct{ Right []string }
func fault(index, high int) {
    rows := make([]Row, 0)
    src := make([]string, 0)
    rows[index].Right = src[:high]
}
func main(){ fault(ARGUMENTS) }
'''
DENY = {
    "rhs-call": b"target[i].Right = source[low:chosen()]",
    "lhs-call": b"target[chosen()+i].Right = source[low:high]",
    "three-index": b"target[i].Right = source[low:high:high]",
}
SCALAR_GOOD = b'''package main
import "fmt"
type Row struct{ Mark, Value int }
func main() {
    rows := []Row{{Mark:1, Value:3}, {Mark:9, Value:5}}
    alias := rows[1:]
    before := rows[1]
    i, replacement := 0, 17
    alias[i].Value = replacement
    fmt.Println(rows[0].Value, rows[1].Value, alias[0].Value, alias[0].Mark, before.Value)
}
'''
RUN = {
    "live-offset": (GOOD, WANT, None),
    "two-invalid-bounds": (FAULT.replace(b"ARGUMENTS", b"0, 2"), b"", b"slice bounds out of range"),
    "negative-index-rhs-first": (FAULT.replace(b"ARGUMENTS", b"-1, 2"), b"", b"slice bounds out of range"),
    "late-index-when-rhs-valid": (FAULT.replace(b"ARGUMENTS", b"0, 0"), b"", b"index out of range"),
}

def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=75)
    if check and p.returncode:
        raise RuntimeError((p.args, p.returncode, p.stdout, p.stderr))
    return p


def main():
    if not __debug__ or (len(sys.argv) != 3 and (len(sys.argv) != 4 or sys.argv[3] != "--scalar-only")):
        raise SystemExit("run without -O: verify-indexed-record-slice-field.py COMPILER NEW_EVIDENCE [--scalar-only]")
    scalar_only = len(sys.argv) == 4
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).absolute()
    assert not os.path.lexists(out)
    env = {k: os.environ[k] for k in ("PATH", "HOME", "GOCACHE", "GOMODCACHE", "GOCACHEPROG", "LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(("go", "version"), env, Path.cwd()).stdout.strip() == b"go version go1.26.3 linux/amd64"
    # Resolve the pinned rustup selection before using the isolated runtime environment.
    rust = Path(os.fsdecode(run(("rustc", "--print", "sysroot"), os.environ.copy(), Path.cwd()).stdout.strip())) / "bin"
    assert run((rust / "rustc", "--version"), env, Path.cwd()).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = {"compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(), "refusals": {}}
    with tempfile.TemporaryDirectory(prefix="indexed-record-slice-field-") as td:
        root = Path(td)
        tools = root / "tools"
        tools.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((rust / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        nat = dict(PATH=str(tools), HOME=td, CARGO_HOME=td+"/cargo", CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                   RUSTFLAGS="-Awarnings")
        assert GOOD.count(ASSIGN) == 1
        if scalar_only:
            cases = {"scalar-live-offset": (SCALAR_GOOD, b"3 17 17 9 5\n", None)}
        else:
            cases = dict(RUN)
            for name, replacement in DENY.items():
                # All unused local constraints remain satisfied in this Go-valid near miss.
                code = GOOD.replace(ASSIGN, b"_ = i; _ = high; " + replacement)
                cases[name] = (code, None, None)
        for name, (source, stdout, trap) in cases.items():
            d = root / name
            src, gen, reference = d / "go", d / "rust", d / "reference"
            src.mkdir(parents=True)
            (src / "main.go").write_bytes(source)
            (src / "go.mod").write_text("module example.invalid/indexedrecord\n\ngo 1.26.3\n")
            run(("go", "build", "-p", "1", "-buildvcs=false", "-o", reference, "."), env, src)
            result = run((compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                          "--postprocess", "none", "--out", gen), env, src, check=False)
            if name in DENY:
                assert result.returncode == 2 and not os.path.lexists(gen), (name, result)
                diagnostic = json.loads(result.stderr)
                assert (diagnostic["code"], diagnostic["path"], diagnostic["detail"]) == (
                    "unsupported", "main.go", "only named scalar assignment"), (name, diagnostic)
                ledger["refusals"][name] = diagnostic
                continue
            assert result.returncode == 0, result
            dest = out / name
            dest.mkdir()
            def observe(case, exec_path, is_go):
                p = run((exec_path,), {}, d, check=False)
                assert p.stdout == stdout, (name, p)
                if trap is None:
                    assert p.returncode == 0 and p.stderr == b"", (name, p)
                else:
                    assert p.returncode != 0 and trap in p.stderr, (name, p)
                    # Go and Rust messages/status differ; only the failing
                    # operation and write-before-fault transcript are common.
                    assert (b"panic: runtime error:" if is_go else b"panicked at") in p.stderr
                (dest / f"{case}.stdout").write_bytes(p.stdout)
                (dest / f"{case}.stderr").write_bytes(p.stderr)
                (dest / f"{case}.status").write_text(f"{p.returncode}\n")
            observe("go", reference, True)
            manifest = json.loads((gen / "go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest) == 1 and manifest[0]["sha256"] == hashlib.sha256(source).hexdigest()
            leaf = (gen / manifest[0]["rust"]).read_bytes()
            assert leaf.count(b"update_direct_field(") == 1
            assert b"let _g_row_value" in leaf and leaf.index(b"let _g_row_value") < leaf.index(b"update_direct_field(")
            shutil.rmtree(src)
            reference.unlink()
            for profile in ("debug", "release"):
                extra = ("--release",) if profile == "release" else ()
                run(("cargo", "build", "--offline", "--locked", "--quiet", *extra), nat, gen)
                observe(profile, gen / "target" / profile / "go2rust-output", False)
                shutil.rmtree(gen / "target")
            shutil.copytree(gen, dest / "rust")
            (dest / "original.go.in").write_bytes(source)
    (out / "receipt.json").write_text(json.dumps(ledger, indent=2, sort_keys=True) + "\n")
    if scalar_only:
        print("PASS: scalar field write aliases existing offset backing and preserves copied row and neighbors")
    else:
        print("PASS: live offset backing, independent record header, distinct fault order, three atomic refusals")

if __name__ == "__main__":
    main()
