#!/usr/bin/env python3
"""Separate positive and trapping controls; no hand-written fixture is an official Go pass."""
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
AUDIT = runpy.run_path(str(HERE.parents[2] / "audits/go-testdir-run/run.py"))
HEADER = (HERE / "receiver.go.txt").read_bytes()


def require(ok, msg):
    if not ok:
        raise SystemExit(msg)


def source(body, header=HEADER):
    return header + b"\nfunc main() { " + body.encode() + b" }\n"


def module(w, label, src):
    d = w / label
    d.mkdir()
    (d / "main.go").write_bytes(src)
    (d / "go.mod").write_text("module example.invalid/projectedmethod\n\ngo 1.26.3\n")
    return d


def translate(binary, src, dst, go):
    return subprocess.run([binary, "translate", "--source", src, "--package", ".", "--tests", "omit",
                           "--postprocess", "none", "--out", dst], env=go, capture_output=True)


def main():
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).resolve()
    out.mkdir()
    go = dict(os.environ, GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
              GOPROXY="off", GOSUMDB="off", CGO_ENABLED="0", GOMAXPROCS="2", GOOS="linux",
              GOARCH="amd64", GOAMD64="v1")
    require(subprocess.check_output(["go", "version"], env=go).strip() == b"go version go1.26.3 linux/amd64",
            "expected pinned Linux amd64 Go")
    require(subprocess.check_output(["rustc", "--version"]).startswith(b"rustc 1.93.1 "), "wrong Rust")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "CARGO_ENCODED_RUSTFLAGS", "RUSTFLAGS", "CARGO_TARGET_DIR"):
        go.pop(key, None)
    report = {"compiler_sha256": AUDIT["sha"](compiler.read_bytes()), "controls": {}}
    with tempfile.TemporaryDirectory() as s:
        w = Path(s)
        bins, home = w / "tools", w / "home"
        bins.mkdir()
        home.mkdir()
        sysbin = Path(subprocess.check_output(["rustc", "--print", "sysroot"], text=True).strip()) / "bin"
        for name in ("cargo", "rustc", "rustdoc", "gcc", "as", "ld", "ar", "cc"):
            (bins / name).symlink_to(sysbin / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name))
        rust = dict(PATH=str(bins), HOME=str(home), CARGO_HOME=str(home / "cargo"), CARGO_INCREMENTAL="0",
                    CARGO_BUILD_JOBS="1", CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings")
        require(shutil.which("go", path=rust["PATH"]) is None, "Go in Rust runtime PATH")

        positive = {
            "identity": ('a:=&Item{40}; b:=&Item{40}; x:=Holder{a}; same:=x; other:=Holder{b}; '
                         'var empty,empty2 Holder; if x!=same || x==other || empty!=empty2 || x==empty {panic("identity")}; '
                         'f:=(*Holder).Add; println(f(recv(&x),arg()))', b"recv\narg\nbody\n42\n"),
            "mutation": ('x:=Holder{&Item{10}}; f:=(*Holder).Add; println(f(recv(&x),swap(&x)))',
                         b"recv\nswap\nbody\n42\n"),
        }
        for label, (body, want) in positive.items():
            src = source(body)
            row = AUDIT["replay_case"]({"name": label+".go", "role":"control", "sha256": AUDIT["sha"](src)},
                                       src, want, w, compiler, go, rust, out)
            require(row["status"] == "pass" and row["source_mapping"] == "pass" and
                    set(row["profiles"]) == {"debug","release"}, repr(row))
            for key in ("go","debug","release"):
                ed = out / label
                require((ed/(key+"-split.stdout")).read_bytes() == b"" and
                        (ed/(key+"-split.stderr")).read_bytes() == want, "incorrect control stream: "+label)
            report["controls"][label] = {"result":"full parity", "profiles":row["profiles"]}

        for label, body in (("nilouter", 'f:=(*Holder).Add; println(f(recv(nil),arg()))'),
                            ("nilinner", 'var o Holder; f:=(*Holder).Add; println(f(recv(&o),arg()))')):
            d = module(w, label, source(body))
            gen = w/(label+"-rs")
            goexe = w/(label+"-go")
            subprocess.run(["go","build","-p","2","-o",goexe,"."],cwd=d,env=go,check=True)
            native = subprocess.run([goexe],cwd=d,env=go,capture_output=True)
            require(native.returncode != 0 and native.stdout == b"" and
                    native.stderr.startswith(b"recv\narg\npanic: runtime error: invalid memory address or nil pointer dereference"),
                    f"wrong Go nil order: {label}: {native.stderr!r}")
            q = translate(compiler,d,gen,go)
            require(q.returncode == 0, repr(q.stderr))
            goexe.unlink()
            shutil.rmtree(d)
            evidence = out/label
            evidence.mkdir()
            AUDIT["write_proc"](evidence,"go",native)
            receipt = {"go_status": native.returncode, "result": "ordered nil trap only"}
            for profile in ("debug","release"):
                target = w/(label+"-"+profile)
                subprocess.run(["cargo","build","--offline","--locked","--target-dir",target] +
                               (["--release"] if profile == "release" else []),cwd=gen,env=rust,check=True)
                exe, = (p for p in (target/profile).iterdir() if p.is_file() and os.access(p, os.X_OK))
                actual = subprocess.run([exe],cwd=gen,env=rust,capture_output=True)
                require(actual.returncode != 0 and actual.stdout == b"" and
                        actual.stderr.startswith(b"recv\narg\n") and b"nil Go pointer" in actual.stderr and
                        b"body" not in actual.stderr.splitlines(), "wrong Rust nil order: "+label)
                AUDIT["write_proc"](evidence,profile,actual)
                receipt[profile+"_status"] = actual.returncode
            report["controls"][label] = receipt

        defined = 'x:=Holder{&Item{40}}; f:=(*Holder).Add; '
        negatives = {
            "escaped": (source(defined+'use:=[]func(*Holder,int)int{f}; println(use[0](&x,2))'),
                        "embedded or tagged field"),
            "reassigned": (source(defined+'f=(*Holder).Add; println(f(&x,2))'),"embedded or tagged field"),
            "zero_size": (source('f:=(*Holder).Add; println(f(&Holder{&Item{}},2))',
                                 HEADER.replace(b'number int',b'').replace(b'i.number+n',b'n')
                                 .replace(b'&Item{40}',b'&Item{}')),"embedded or tagged field"),
            "extra_field": (source('f:=(*Holder).Add; println(f(&Holder{&Item{40},0},2))',
                                   HEADER.replace(b'*Item }',b'*Item; extra int }').replace(b'Holder{&Item{40}}',b'Holder{&Item{40},0}')),
                            "embedded or tagged field"),
            "unstable_snapshot": (source(defined+'p:=&x; println(f(p,arg()))'),"unproved method expression operand snapshot beside an effect"),
        }
        for label,(data,expected) in negatives.items():
            d=module(w,label,data); gen=w/(label+"-rs")
            subprocess.run(["go","build","-p","2","-o",w/(label+"-go"),"."],cwd=d,env=go,check=True)
            diag=AUDIT["clean_refusal"](translate(compiler,d,gen,go),gen,"main.go")
            require(diag is not None and diag["detail"]==expected, f"{label}: {diag!r}")
            report["controls"][label] = {"result":"pre-output refusal","diagnostic":diag}
    (out/"summary.json").write_text(json.dumps(report, indent=2)+"\n")
    print("2 whole-command parity controls, 2 ordered nil traps, 5 valid-Go refusals; official method7 guarded separately")


if __name__ == "__main__":
    main()
