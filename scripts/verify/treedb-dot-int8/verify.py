#!/usr/bin/env python3
"""Reproduce the pinned signed-int8 portable scorer; see README for scope."""
import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
from pathlib import Path

from corpus import corpus

HERE = Path(__file__).resolve().parent
PKG = "internal/vectorops"
PIN = "22da88099fea4148bbf2580222b52508132bce8b"
BLOBS = {"LICENSE": "07cffb13c363a57d469614df63f9550342380416",
         "go.mod": "b9dc9bdbbae8a23f4120e0cd8cb89d3fbbd1f9c1",
         f"{PKG}/dot_int8.go": "6b8f4354e9f95ba27ab002306ef26646514e5d63",
         f"{PKG}/dot_int8_fallback.go": "de797a4f2f1a9b704174b641b9ba66ddc4d6192a",
         f"{PKG}/dot_int8_test.go": "ec4227bb732bfca96c46d531c87a352fe97a7034"}
ROOTS = ["TestDotInt8Parity", "TestDotInt8ZeroAllocs"]


def check(condition, why):
    if not condition:
        raise SystemExit(why)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    for key in ("binary", "treedb", "out"):
        ap.add_argument("--" + key, type=Path, required=True)
    a = ap.parse_args()
    work, compiler = a.out.resolve(), a.binary.resolve(strict=True)
    work.mkdir(mode=0o700, exist_ok=False)
    goenv = {"PATH": os.environ["PATH"], "HOME": str(work/"go-home"), "GOFLAGS": "-tags=purego",
             "CGO_ENABLED": "0", "GOAMD64": "v1", "GOWORK": "off", "GOENV": "off",
             "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOMAXPROCS": "2"}
    # Use an explicit real toolchain directory when Go is installed as a local module.
    if "GOROOT" in os.environ:
        goenv["GOROOT"] = os.environ["GOROOT"]

    def run(tag, cmd, *, cwd=work, input=None, env=goenv, rc=0):
        p = subprocess.run(cmd, cwd=cwd, env=env, input=input, capture_output=True, timeout=300)
        (work / (tag+".out")).write_bytes(p.stdout)
        (work / (tag+".err")).write_bytes(p.stderr)
        check(p.returncode == rc, f"{tag}: exit {p.returncode}, expected {rc}; see {work}")
        return p

    check(run("go-version", ["go","version"]).stdout.strip() == b"go version go1.26.3 linux/amd64", "wrong Go")
    nativebin, home, empty = (work / n for n in ("native-bin", "native-home", "empty-path"))
    for d in (nativebin, home, empty):
        d.mkdir()
    rustroot = Path(run("sysroot", ["rustc","--print","sysroot"], env=os.environ).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (nativebin/name).symlink_to((rustroot/"bin"/name).resolve(strict=True))
    for name in ("cc", "gcc", "ld", "as", "ar"):
        (nativebin/name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
    nativeenv = {"PATH": str(nativebin), "HOME": str(home), "CARGO_HOME": str(home/"cargo"),
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
    check(shutil.which("go", path=nativeenv["PATH"]) is None, "native PATH contains Go")
    rust = run("rust-version", ["rustc","-vV"], env=nativeenv).stdout.decode()
    check("release: 1.93.1\n" in rust and "host: x86_64-unknown-linux-gnu\n" in rust, "wrong rustc")
    src, crate, refused = (work / n for n in ("source", "crate", "refused"))
    for rel, blob in BLOBS.items():
        data = (a.treedb/rel).read_bytes()
        check(hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest() == blob, f"{rel}: wrong tree")
        (src/rel).parent.mkdir(parents=True, exist_ok=True)
        (src/rel).write_bytes(data)
    go_tests = run("original-go", ["go","test","-p","1","-count=1","-v","./"+PKG], cwd=src).stdout.decode()
    check(sorted(re.findall(r"^--- PASS: (\w+) ", go_tests, re.M)) == ROOTS, "original unit roots differ")
    args = [compiler,"translate","--package","./"+PKG,"--source",src,"--append-profile",
            "go1.26.3-linux-amd64-v1-heap-purego","--rust-layout","legacy","--postprocess","none"]
    refusal = json.loads(run("original-rust-units", [*args,"--tests","unit-examples","--out",refused],rc=2).stderr)
    check(refusal == {"code":"unsupported","path": PKG+"/dot_int8_test.go","line":11,"column":2,
                     "detail":"unsupported operation on forwarded testing.T"} and
          not os.path.lexists(refused), "original Rust unit cutoff changed; inspect rather than count it")
    run("translate", [*args,"--tests","omit","--out",crate])
    files = json.loads((crate/"go2rust-manifest.json").read_bytes())["files"]
    check(len(files) == 2 and {f["go"] for f in files} == {f for f in BLOBS if f.endswith(".go") and
          not f.endswith("_test.go")} and all(f["sha256"] == sha((src/f["go"]).read_bytes()) and
          f["role"] == "production" and f["package"] == "treedb.dev/"+PKG for f in files)
          and not list(crate.rglob("*.go")), "unexpected production counterparts")
    tape, expected, crossed = corpus()
    n = tape.count(b"\n")
    check((n,sha(tape),sha(expected),crossed) == (65596,
          "9c425f0ff6490899751a8e22ca344d0f57028853cf0b1ddd20fa9480d3ff6607",
          "d99c9598e3ce89c52a0868dd568e82fb38ee405247cc461a7772072a0aeb3ab0",9), "corpus changed")
    go = src/"cmd"/"probe"
    go.mkdir(parents=True)
    shutil.copyfile(HERE/"probe.go.in", go/"main.go")
    run("stock-build", ["go","build","-p","1","-o",work/"stock","./cmd/probe"], cwd=src)
    def tape_run(tag, executable):
        p = run(tag,[executable],input=tape,env={"PATH":str(empty)})
        check(not p.stderr, f"{tag}: unexpected stderr")
        return p.stdout
    check(tape_run("stock",work/"stock") == expected, "Go disagrees with integer oracle")
    (crate/"examples").mkdir()
    shutil.copyfile(HERE/"probe.rs.in", crate/"examples"/"probe.rs")
    mutant = work/"narrow-mutant"
    shutil.copytree(crate, mutant)
    body = mutant/"src"/"ported"/PKG/"dot_int8.rs"
    s = body.read_text()
    check(s.count("return g_sum;") == 1, "recheck mutation site")
    body.write_text(s.replace("return g_sum;", "return (g_sum as i32) as i64;"))
    def probe(tag,d,release):
        run(tag+"-build",["cargo","build","--offline","--locked","--example","probe",
                         *(["--release"] if release else [])],cwd=d,env=nativeenv)
        return tape_run(tag,d/"target"/("release" if release else "debug")/"examples"/"probe")
    for release in (False,True):
        tag = "release" if release else "debug"
        check(probe(tag,crate,release) == expected, tag+" differs")
    wrong = probe("narrow-i32",mutant,True)
    # Check exact wrong values, not just mismatch count or failure status.
    wrapped = b"".join((str((int(v)+2**31)%2**32-2**31)+"\n").encode() for v in expected.splitlines())
    check(wrong == wrapped and wrong != expected, "narrowed-return mutation not discriminated")
    result = {"upstream":PIN, "toolchains":{"go":"1.26.3 linux/amd64","rust":"1.93.1 x86_64-unknown-linux-gnu"},
              "production_files":sorted(f["go"] for f in files), "go_roots":ROOTS, "rust_unit_cutoff":refusal,
              "cases":n, "inputs_sha256":sha(tape), "outputs_sha256":sha(expected),"native":["debug","release"],
              "i32_mutation_mismatches":crossed,"mutated_sha256":sha(wrong)}
    (work/"result.json").write_text(json.dumps(result,indent=2)+"\n")
    print(json.dumps(result))

if __name__ == "__main__":
    main()
