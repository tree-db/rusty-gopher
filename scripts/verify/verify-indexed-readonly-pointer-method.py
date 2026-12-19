#!/usr/bin/env python3
"""Replay the narrow read-only indexed receiver with a prebuilt translator."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

METHOD = b"return len(r.Left) == 0 && len(r.Text) == 0 && !r.Flag && r.Mark < 2"
GOOD = br"""package main
import "fmt"
type Row struct{ Left []string; Text string; Flag bool; Mark int }
func (r *Row) empty() bool {
    return len(r.Left) == 0 && len(r.Text) == 0 && !r.Flag && r.Mark < 2
}
func chosen() int { return 0 }
func helper(r *Row) bool { return len(r.Left) == 0 }
func main() {
    rows := []Row{{Flag:true}, {Left:[]string{"data"}, Mark:1}, {}}
    alias := rows[1:]
    was := alias[0].empty()
    rows[1] = Row{Mark:1}
    now := alias[0].empty()
    tail := alias[1].empty()
    skip := false
    if skip && alias[100].empty() { fmt.Println("not reached") }
    fmt.Println(was,now,tail)
}
"""
WANT = b"false true true\n"
FAULT = br"""package main
type Row struct{ Left []string }
func (r *Row) empty() bool { return len(r.Left) == 0 }
func observe(i int) {
    var rows []Row
    _ = rows[i].empty()
}
func main() { observe(ARGUMENT) }
"""
RUN = {
    "live-offset-and-short-circuit": (GOOD, WANT, None, 4),
    "nil-backing": (FAULT.replace(b"ARGUMENT", b"0"), b"",
                    (b"index out of range", b"slice index out of range"), 1),
    "negative-index": (FAULT.replace(b"ARGUMENT", b"-1"), b"",
                       (b"index out of range", b"slice bound out of range"), 1),
}
CAUSE = "implicit pointer receiver requires a named local record or slice slot"
DENY = {
    "mutation": (METHOD, b"r.Mark = 1; " + METHOD, CAUSE),
    "other-call": (METHOD, b"return helper(r)", CAUSE),
    "receiver-identity": (METHOD, b"return r != nil && len(r.Left) == 0", CAUSE),
    "captured-receiver": (METHOD, b"peek := func() bool { return len(r.Left)==0 }; return peek()", CAUSE),
    "source-slice": (METHOD, b"return len(r.Left[:0]) == 0", CAUSE),
    "dynamic-index": (b"was := alias[0].empty()", b"was := alias[chosen()].empty()", CAUSE),
}

def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=75)
    if check and p.returncode:
        raise RuntimeError((p.args, p.returncode, p.stdout, p.stderr))
    return p


def main():
    if not __debug__ or len(sys.argv) != 3:
        raise SystemExit("run without -O: verify-indexed-readonly-pointer-method.py COMPILER NEW_EVIDENCE")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).absolute()
    assert not os.path.lexists(out)
    env = {k: os.environ[k] for k in ("PATH", "HOME", "GOCACHE", "GOMODCACHE", "GOCACHEPROG", "LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(("go", "version"), env, Path.cwd()).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(("rustc", "--print", "sysroot"), env, Path.cwd()).stdout.strip())) / "bin"
    assert run((rust / "rustc", "--version"), env, Path.cwd()).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = {"compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(), "refusals": {}}
    with tempfile.TemporaryDirectory(prefix="indexed-readonly-pointer-method-") as td:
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
        cases = dict(RUN)
        for name, (original, replacement, _) in DENY.items():
            assert GOOD.count(original) == 1
            cases[name] = (GOOD.replace(original, replacement), None, None, 0)
        for name, (source, stdout, trap, site_count) in cases.items():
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
                    "unsupported", "main.go", DENY[name][2]), (name, diagnostic)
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
                    marker = trap[0 if is_go else 1]
                    assert p.returncode != 0 and marker in p.stderr, (name, marker, p)
                    # Negative Rust indices fail conversion before Slice.get;
                    # nil with index zero reaches Slice.get's bounds check.
                    # Go and Rust need not emit identical messages/status.
                    assert (b"panic: runtime error:" if is_go else b"panicked at") in p.stderr
                (dest / f"{case}.stdout").write_bytes(p.stdout)
                (dest / f"{case}.stderr").write_bytes(p.stderr)
                (dest / f"{case}.status").write_text(f"{p.returncode}\n")
            observe("go", reference, True)
            manifest = json.loads((gen / "go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest) == 1 and manifest[0]["sha256"] == hashlib.sha256(source).hexdigest()
            leaf = (gen / manifest[0]["rust"]).read_bytes()
            assert leaf.count(b"_g_receiver = crate::go_ptr::Ptr::new(") == site_count
            assert b"::g_empty(_g_receiver)" in leaf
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
    print("PASS: exact read-only indexed calls, live offsets, nil/negative bounds, lazy short circuit and six atomic refusals")

if __name__ == "__main__":
    main()
