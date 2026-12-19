#!/usr/bin/env python3
"""Replay the typed fresh bytes.Buffer Fprintf seam with an existing compiler."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

GOOD = br'''package main
import ( b "bytes"; f "fmt" )
func render(lines []string) string {
    dst := new(b.Buffer)
    f.Fprintf(dst, "\x00%s\xff", "start")
    before := dst.String()
    for _, line := range lines {
        f.Fprintf((dst), "[%s]", line)
    }
    f.Fprintf(dst, "%s", "")
    return before + "|" + dst.String()
}
func main() {
    f.Println(render([]string{"one", "ABC\x00\xff", ""}))
}
'''
WANT = b"\x00start\xff|\x00start\xff[one][ABC\x00\xff][]\n"
WRITE = b'f.Fprintf(dst, "\\x00%s\\xff", "start")'
DENY = {
    "width": b'f.Fprintf(dst, "%4s", "start")',
    "defined-stringer": b'f.Fprintf(dst, "%s", tagged("start"))',
    "effect": b'f.Fprintf(dst, "%s", effect())',
    "unmodeled-format": b'f.Fprintf(dst, "%%%s", "start")',
    "used-result": b'_, err := f.Fprintf(dst, "%s", "start"); if err != nil { panic("write failed") }',
    "escape": b'alias := dst; f.Fprintf(alias, "%s", "start")',
    "rebind": b'f.Fprintf(dst, "%s", "start"); dst = new(b.Buffer)',
}


def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=70)
    if check and p.returncode:
        raise RuntimeError((args, p.returncode, p.stdout, p.stderr))
    return p


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    if not __debug__ or len(sys.argv) != 3:
        raise SystemExit("run without -O: verify-fresh-buffer-fprintf.py COMPILER NEW_EVIDENCE")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).absolute()
    assert not os.path.lexists(out)
    goenv = {k: os.environ[k] for k in ("PATH", "HOME", "GOCACHE", "GOMODCACHE", "GOCACHEPROG", "LD_LIBRARY_PATH") if k in os.environ}
    goenv.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
                 GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                 CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(("go", "version"), goenv, Path.cwd()).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust_dir = Path(os.fsdecode(run(("rustc", "--print", "sysroot"), goenv, Path.cwd()).stdout.strip())) / "bin"
    assert run((rust_dir / "rustc", "--version"), goenv, Path.cwd()).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = {"compiler_sha256": sha(compiler.read_bytes()), "refusals": {}}
    with tempfile.TemporaryDirectory(prefix="fresh-buffer-fprintf-") as td:
        root = Path(td)
        tools = root / "tools"
        tools.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((rust_dir / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        nat = dict(PATH=str(tools), HOME=td, CARGO_HOME=td+"/cargo", CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                   RUSTFLAGS="-Awarnings")
        fixtures = {"raw-and-shared-state": GOOD}
        assert GOOD.count(WRITE) == 1
        for name, statement in DENY.items():
            code = GOOD.replace(WRITE, statement, 1)
            if name == "defined-stringer":
                code += b'type tagged string\nfunc (tagged) String() string { return "custom" }\n'
            if name == "effect":
                code += b'func effect() string { f.Println("side effect"); return "arg" }\n'
            fixtures[name] = code
        for name, code in fixtures.items():
            src, gen = root / name / "go", root / name / "rust"
            src.mkdir(parents=True)
            (src / "main.go").write_bytes(code)
            (src / "go.mod").write_text("module example.invalid/freshbuffer\n\ngo 1.26.3\n")
            reference = src.parent / "reference"
            run(("go", "build", "-p", "1", "-buildvcs=false", "-o", reference, "."), goenv, src)
            op = run((compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                      "--postprocess", "none", "--out", gen), goenv, src, check=False)
            if name in DENY:
                assert op.returncode == 2 and not os.path.lexists(gen), (name, op)
                diag = json.loads(op.stderr)
                assert diag["code"] == "unsupported" and diag["path"] == "main.go", (name, diag)
                ledger["refusals"][name] = {"diagnostic": diag, "input_sha256": sha(code)}
                continue
            assert op.returncode == 0, op
            observed = run((reference,), {}, src.parent)
            assert observed.stdout == WANT and observed.stderr == b"", observed
            (out / "go.stdout").write_bytes(observed.stdout)
            manifest = json.loads((gen / "go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest) == 1 and manifest[0]["sha256"] == sha(code)
            leaf = (gen / manifest[0]["rust"]).read_bytes()
            assert leaf.count(b"_g_fmt_buf.write") == 3 and b"_g_fmt_text.bytes()" in leaf
            assert (gen / "go2rust-fresh-buffer-fprintf.json").is_file()
            shutil.rmtree(src)
            reference.unlink()
            for profile in ("debug", "release"):
                extra = ("--release",) if profile == "release" else ()
                run(("cargo", "build", "--offline", "--locked", "--quiet", *extra), nat, gen)
                rust = run((gen / "target" / profile / "go2rust-output",), {}, gen)
                assert rust.stdout == observed.stdout and rust.stderr == observed.stderr, (profile, rust)
                (out / f"{profile}.stdout").write_bytes(rust.stdout)
                shutil.rmtree(gen / "target")
            shutil.copytree(gen, out / "rust")
            ledger["positive_source_sha256"] = sha(code)
            (out / "positive.go.in").write_bytes(code)
    (out / "receipt.json").write_text(json.dumps(ledger, indent=2, sort_keys=True) + "\n")
    print("PASS: raw Fprintf writes and original Buffer.String snapshots, both Go-free Rust profiles; seven Go-valid atomic refusals")


if __name__ == "__main__":
    main()
