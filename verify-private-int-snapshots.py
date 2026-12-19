#!/usr/bin/env python3
"""Verify the exact private integer snapshot closure with a prebuilt translator."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

GO = b'''package main
import "fmt"
func rows(n int) {
    endpoint := make([]int, n)
    saved := make([][]int, 0, 1)
    save := func() {
        dup := make([]int, len(endpoint))
        copy(dup, endpoint)
        saved = append(saved, dup)
    }
    for i := 1; i <= 4; i++ {
        if n > 0 {
            endpoint[0] = i
        }
        save()
    }
    first := saved[0]
    second := saved[1]
    fourth := saved[3]
    if n > 0 {
        first[0] = 9
        fmt.Println(first[0], second[0], fourth[0], endpoint[0])
        {
            endpoint := saved[2]
            fmt.Println(endpoint[0])
        }
    } else {
        fmt.Println(first == nil, second == nil, fourth == nil, len(first))
    }
}
func main() {
    rows(1)
    rows(0)
}
'''
WANT = b"9 2 4 4\n3\nfalse false false 0\n"
DENIALS = {
    "outer-cap": (b"first := saved[0]", b"fmt.Println(cap(saved)); first := saved[0]", "inline Search cannot rebind a captured variable"),
    "outer-view": (b"first := saved[0]", b"alias := saved[:]; first := alias[0]", "inline Search cannot rebind a captured variable"),
    "source-shadow": (b"save()\n", b"{ endpoint := []int{40}; fmt.Println(endpoint[0]); save() }\n", "inline Search cannot rebind a captured variable"),
    "outer-slot": (b"first := saved[0]", b"saved[0] = []int{90}; first := saved[0]", "inline Search cannot rebind a captured variable"),
    "callable-escape": (b"save()\n", b"call := save; call()\n", "local inline closure can only be called directly"),
    "different-operation": (b"copy(dup, endpoint)", b"copy(endpoint, dup)", "inline Search cannot rebind a captured variable"),
}

def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=75)
    if check and p.returncode:
        raise RuntimeError((p.args, p.returncode, p.stdout, p.stderr))
    return p


def sha(d):
    return hashlib.sha256(d).hexdigest()


def main():
    if not __debug__ or len(sys.argv) != 3:
        raise SystemExit("run without -O: verify-private-int-snapshots.py COMPILER NEW_EVIDENCE")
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
    ledger = {"compiler_sha256": sha(compiler.read_bytes()), "refusals": {}}
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="private-int-snapshots-") as td:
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
        cases = [("positive", GO, None)]
        for name, (original, replacement, reason) in DENIALS.items():
            assert GO.count(original) == 1
            cases.append((name, GO.replace(original, replacement, 1), reason))
        for name, source, reason in cases:
            d = root / name
            src, gen, reference = d / "go", d / "rust", d / "reference"
            src.mkdir(parents=True)
            (src / "main.go").write_bytes(source)
            (src / "go.mod").write_text("module example.invalid/snapshotrows\n\ngo 1.26.3\n")
            run(("go", "build", "-p", "1", "-buildvcs=false", "-o", reference, "."), env, src)
            result = run((compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                          "--postprocess", "none", "--out", gen), env, src, check=False)
            if reason is not None:
                assert result.returncode == 2 and not os.path.lexists(gen), (name, result)
                diagnostic = json.loads(result.stderr)
                assert (diagnostic["code"], diagnostic["path"], diagnostic["detail"]) == ("unsupported", "main.go", reason), (name, diagnostic)
                ledger["refusals"][name] = {"diagnostic": diagnostic, "source_sha256": sha(source)}
                continue
            assert result.returncode == 0, result
            go = run((reference,), {}, d)
            assert (go.stdout, go.stderr) == (WANT, b""), go
            manifest = json.loads((gen / "go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest) == 1 and manifest[0]["sha256"] == sha(source)
            assert b"push_private_int_snapshot(&mut " in (gen / manifest[0]["rust"]).read_bytes()
            assert b"const GO_CLASSES" not in (gen / "src/go_slice.rs").read_bytes()
            (out / "go.stdout").write_bytes(go.stdout)
            shutil.rmtree(src)
            reference.unlink()
            for profile in ("debug", "release"):
                extra = ("--release",) if profile == "release" else ()
                run(("cargo", "build", "--offline", "--locked", "--quiet", *extra), nat, gen)
                observed = run((gen / "target" / profile / "go2rust-output",), {}, gen)
                assert (observed.stdout, observed.stderr) == (go.stdout, go.stderr), observed
                (out / f"{profile}.stdout").write_bytes(observed.stdout)
                shutil.rmtree(gen / "target")
            shutil.copytree(gen, out / "rust")
            (out / "positive.go.in").write_bytes(source)
            ledger["positive_source_sha256"] = sha(source)
    (out / "receipt.json").write_text(json.dumps(ledger, indent=2, sort_keys=True) + "\n")
    print("PASS: live source snapshots, outer growth, disjoint empty rows and exact refusal boundaries")

if __name__ == "__main__":
    main()
