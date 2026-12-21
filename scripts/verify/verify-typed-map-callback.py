#!/usr/bin/env python3
"""Cross-package typed map control, not a claim for the entire official mapimp test."""
from pathlib import Path
import argparse
import hashlib
import os
import shutil
import subprocess
import tempfile

LIB_SHA = "d9dfe22b24f37f9c13deba535fbf9d8678d90c19a8f3badb6ffdf599eedfa38c"
MAIN_SHA = "5374640d71e85320865712051c73795a107d26b07d580f74b9d2541b8088c95a"
CALLER = "package main\n\nimport (\n\t\"fmt\"\n\t\"strconv\"\n\t\"example.org/mapped/a\"\n)\n\nfunc triple(x int) int { return x*3 }\nfunc negative(x float64) bool { return x < 0 }\nfunc observed(x int) int { fmt.Println(x); return x+1 }\n\nfunc main() {\n\ttext:=a.Mapper([]int{1,2,3},strconv.Itoa)\n\tfmt.Println(text[0])\n\tfmt.Println(text[1])\n\tfmt.Println(text[2])\n\txs:=[]int{-2,11,4}\n\tgot:=a.Mapper(xs,triple)\n\tfmt.Println(got[0])\n\tfmt.Println(got[1])\n\tfmt.Println(got[2])\n\tfmt.Println(len(got))\n\tfmt.Println(cap(got))\n\tflags:=a.Mapper([]float64{2.5,-3.25},negative)\n\tfmt.Println(flags[0])\n\tfmt.Println(flags[1])\n\tvar empty []int\n\tout:=a.Mapper(empty,observed)\n\tfmt.Println(len(out))\n\tfmt.Println(cap(out))\n\tfmt.Println(out==nil)\n\tgot[1]=99\n\tfmt.Println(xs[1])\n\tfmt.Println(got[1])\n\tchanged:=a.Mapper(xs,func(n int) int { return n+1 })\n\tfmt.Println(changed[2])\n\ttraced:=a.Mapper(xs,observed)\n\tfmt.Println(traced[0])\n}\n"
EXPECTED = b"1\n2\n3\n-6\n33\n12\n3\n3\nfalse\ntrue\n0\n0\nfalse\n11\n99\n5\n-2\n11\n4\n-1\n"

def run(argv, cwd, env):
    p = subprocess.run(argv, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if p.returncode:
        raise SystemExit("%s exited %d\n%s" % (argv[0], p.returncode, p.stderr.decode(errors="replace")))
    return p.stdout, p.stderr

def pinned(path, sha):
    content = path.read_bytes()
    assert hashlib.sha256(content).hexdigest() == sha, path
    return content

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    evidence = args.evidence.resolve()
    evidence.mkdir()
    binary = str(args.binary.resolve(strict=True))
    env = os.environ | {"GOENV":"off", "GOWORK":"off", "GOTOOLCHAIN":"local",
                        "CGO_ENABLED":"0", "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1",
                        "GOPROXY":"off", "GOSUMDB":"off", "GOFLAGS":"", "GOEXPERIMENT":""}
    assert run(["go","version"], ".", env)[0] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go","env","GOROOT"], ".", env)[0].decode().strip())
    inp = goroot / "test" / "typeparam" / "mapimp.dir"
    lib, main = pinned(inp/"a.go", LIB_SHA), pinned(inp/"main.go", MAIN_SHA)
    with tempfile.TemporaryDirectory(prefix="go2rust-typed-map-") as directory:
        d = Path(directory)
        # Go's official testdir runner puts library 'a' in its own package.
        official = d/"official"
        (official/"a").mkdir(parents=True)
        (official/"a"/"a.go").write_bytes(lib)
        (official/"main.go").write_bytes(main)
        assert run(["go","run","-p=1","."], official, env | {"GO111MODULE":"off"}) == (b"",b"")
        fixture = d/"fixture"
        (fixture/"a").mkdir(parents=True)
        (fixture/"a"/"a.go").write_bytes(lib)
        (fixture/"go.mod").write_text("module example.org/mapped\n\ngo 1.26\n")
        (fixture/"main.go").write_text(CALLER)
        assert run(["go","run","-p=1","."], fixture, env) == (EXPECTED,b"")
        out = d/"generated"
        run([binary, "translate", "--source", str(fixture), "--package", ".", "--postprocess", "none", "--out", str(out)], d, env)
        # Disallow Go and the input source in Rust builds and runs. Resolve rustup
        # proxies before constructing PATH so a fresh proof environment works too.
        rustenv = os.environ.copy()
        sysroot = Path(run(["rustc","--print","sysroot"], ".", rustenv)[0].decode().strip())
        toolbin = d/"rust-tools"
        toolbin.mkdir()
        for name in ("rustc","rustdoc","cargo","cc","gcc","ld","as","ar"):
            actual = sysroot/"bin"/name if name in ("rustc","rustdoc","cargo") else Path(shutil.which(name) or "/not-installed")
            if actual.is_file():
                (toolbin/name).symlink_to(actual)
        rustenv.update(PATH=str(toolbin), GOROOT="", CARGO_HOME=str(d/"cargo-home"),
            CARGO_TARGET_DIR=str(d/"target"), CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
            CARGO_NET_OFFLINE="true", RUSTC=str(toolbin/"rustc"))
        shutil.rmtree(fixture)
        shutil.rmtree(official)
        assert not shutil.which("go",path=rustenv["PATH"])
        for profile in ([], ["--release"]):
            run(["cargo","build","--offline","--locked","--quiet",*profile], out, rustenv)
            # Run the built executable directly so Cargo diagnostics cannot hide a stream mismatch.
            meta = __import__("json").loads(run(["cargo","metadata","--no-deps","--offline","--format-version","1"],out,rustenv)[0])
            executables = [t["name"] for p in meta["packages"] for t in p["targets"] if "bin" in t["kind"]]
            assert len(executables)==1, executables
            executable = d/"target"/("release" if profile else "debug")/executables[0]
            assert run([str(executable)],out,rustenv)==(EXPECTED,b"")
        (evidence / "compiler.sha256").write_text(hashlib.sha256(Path(binary).read_bytes()).hexdigest() + "\n")
        (evidence / "a.go").write_bytes(lib)
        (evidence / "caller.go.example").write_text(CALLER)
        (evidence / "matched.stdout").write_bytes(EXPECTED)
        shutil.copytree(out, evidence / "generated")
        print("Official mapimp passed in native Go only. Unchanged mapimp a.go + independent caller matched Go, Rust debug and release (20 stdout lines, empty stderr).")

if __name__ == "__main__":
    main()
