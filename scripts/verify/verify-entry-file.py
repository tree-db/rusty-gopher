#!/usr/bin/env python3
"""Verify exact named-file semantics, source identity, and bounded refusals."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

TOUR = "a36f346ef75814cc23bb1282171b3543dee0a02dd375e8f2a7da4994d3b02e35"
PIPELINE = "f7265dafcddc7484b66998c1257820fd69f270a0e34bd4dfcd1a754fd60dd41a"
DECOY = b'''package main
import "fmt"
func main() { fmt.Println("unselected ordinary sibling") }
'''
TAGGED_DATA = b'''//go:build user_selected_gopher_tag

package main
import "fmt"
func main() {
    n := 12
    fmt.Println("selected", n*n)
}
'''

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, where, env, limit, checked=True):
    proc = subprocess.run(args,cwd=where,env=env,capture_output=True,timeout=limit)
    if checked and proc.returncode:
        raise RuntimeError((args,proc.returncode,proc.stdout[-2000:],proc.stderr[-2000:]))
    return proc

def translate(compiler, source, dst, flags, env, checked=True):
    return run([compiler,"translate","--source",source,"--postprocess","none","--out",dst,*flags],
               source,env,90,checked)

def refusal(compiler, source, dst, flags, env, expected):
    p = translate(compiler,source,dst,flags,env,False)
    assert p.returncode == 2 and not os.path.lexists(dst), (flags,p.returncode,p.stderr)
    diag = json.loads(p.stderr)
    assert diag["code"] == expected, (flags,diag)
    return diag

def main():
    assert __debug__
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler",type=Path)
    parser.add_argument("tour",type=Path)
    parser.add_argument("pipeline",type=Path)
    parser.add_argument("evidence",type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    tour, pipe = args.tour.read_bytes(), args.pipeline.read_bytes()
    out = args.evidence.absolute()
    assert sha(tour) == TOUR and sha(pipe) == PIPELINE and not os.path.lexists(out)
    out.mkdir(parents=True)
    env = {k: os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE","GOCACHEPROG",
           "RUSTUP_TOOLCHAIN","RUSTUP_HOME","TMPDIR","GOTMPDIR") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="2",GOTELEMETRY="off")
    cwd = Path.cwd()
    assert run(["go","version"],cwd,env,8).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc","--print","sysroot"],cwd,env,8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"],cwd,env,8).stdout.split()[1] == b"1.93.1"
    receipts = {"refusals":{},"positive":{},"pipeline_go_orders":[]}
    with tempfile.TemporaryDirectory(prefix="explicit-entry-file-") as raw:
        t = Path(raw); tools = t/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to(rust/n)
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go",path=str(tools)) is None
        nat = dict(PATH=str(tools),HOME=raw,TMPDIR=raw,CARGO_HOME=raw+"/cargo",CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        s = t/"source"
        (s/"lesson").mkdir(parents=True)
        (s/"pipeline").mkdir()
        (s/"local").mkdir()
        (s/"go.mod").write_text("module example.invalid/namedfiles\n\ngo 1.26.3\n")
        sources = {"lesson/hello.go":tour, "lesson/decoy.go":DECOY, "lesson/data.go":TAGGED_DATA, "pipeline/sqfan.go":pipe,
                   "lib.go":b"package lib\nfunc F() {}\n",
                   "local/value.go":b"package local\nfunc Value() int { return 3 }\n",
                   "useslocal.go":b'''package main
import (
    "fmt"
    "example.invalid/namedfiles/local"
)
func main() { fmt.Println(local.Value()) }
''',
                   "inert_test.go":b"package main\n",
                   "notgo.txt":b"package main\nfunc main(){}\n"}
        for path,data in sources.items():
            (s/path).write_bytes(data)
        (t/"outside.go").write_bytes(b"package main\nfunc main(){}\n")
        (s/"outside-link.go").symlink_to(t/"outside.go")
        positive = {
            "tagged-tour": ("lesson/hello.go",["--entry-file","./lesson/hello.go"],"./lesson/hello.go","Hello, 世界\n".encode()),
            "other-tagged-file": ("lesson/data.go",["--entry-file","lesson/data.go","--tests","omit","--rust-layout","readable"],"./lesson/data.go",b"selected 144\n"),
            "ordinary-package": ("lesson/decoy.go",["--package","./lesson","--tests","omit"],"./lesson",b"unselected ordinary sibling\n"),
        }
        for k,(original,flags,go_arg,expected) in positive.items():
            dst = t/k
            ref = t/(k+".exe")
            run(["go","build","-p","1","-buildvcs=false","-o",ref,go_arg],s,env,90)
            p = run([ref],s,env,6)
            assert p.stdout == expected and not p.stderr
            translate(compiler,s,dst,flags,env)
            manifest = json.loads((dst/"go2rust-manifest.json").read_bytes())
            rows = manifest["files"]
            assert len(rows) == 1
            row = rows[0]
            assert row["go"] == original and row["sha256"] == sha(sources[original]), row
            assert (dst/row["rust"]).is_file()
            text = (dst/row["rust"]).read_bytes()
            if k != "ordinary-package":
                assert b"unselected ordinary sibling" not in text
            receipts["positive"][k] = {"source":original,"source_sha256":row["sha256"],"stdout_sha256":sha(expected)}
        denies = {
            "missing":(["--entry-file","./lesson/missing.go"],"entry-file"),
            "outside":(["--entry-file","../outside.go"],"entry-file"),
            "absolute":(["--entry-file",t/"outside.go"],"entry-file"),
            "symlink-outside":(["--entry-file","outside-link.go"],"entry-file"),
            "test-suffix":(["--entry-file","inert_test.go"],"entry-file"),
            "non-go":(["--entry-file","notgo.txt"],"entry-file"),
            "lib-root":(["--entry-file","lib.go"],"entry-file"),
            "explicit-empty":(["--entry-file",""],"entry-file"),
            "two-named-files":(["--entry-file","lesson/hello.go","--entry-file","lesson/data.go"],"entry-file"),
            "package-plus-file":(["--entry-file","lesson/hello.go","--package","./lesson"],"entry-file"),
            "include-tests":(["--entry-file","lesson/hello.go","--tests","include"],"entry-file"),
            "unselected-local-import":(["--entry-file","useslocal.go"],"entry-file"),
            "first-sqfan-semantic-refusal":(["--entry-file","./pipeline/sqfan.go"],"unsupported"),
        }
        for key,(flags,expected) in denies.items():
            receipts["refusals"][key] = refusal(compiler,s,t/("deny-"+key),flags,env,expected)
        edge = receipts["refusals"]["first-sqfan-semantic-refusal"]
        assert edge["path"] == "pipeline/sqfan.go" and edge["line"] == 7 and edge["column"] == 2, edge
        assert edge["detail"] == "bounded channel proof: only stock fmt is admitted", edge
        ref = t/"sqfan-reference"
        run(["go","build","-p","1","-buildvcs=false","-o",ref,"./pipeline/sqfan.go"],s,env,90)
        observed = set()
        for _ in range(12):
            p = run([ref],s,env,6)
            assert p.stdout in (b"4\n9\n",b"9\n4\n") and not p.stderr
            observed.add(p.stdout.decode())
        receipts["pipeline_go_orders"] = sorted(observed)
        for path,data in sources.items():
            assert (s/path).read_bytes() == data
        shutil.rmtree(s)
        for k,(original,_,_,expected) in positive.items():
            dst = t/k
            for profile in ("debug","release"):
                run(["cargo","build","--offline","--locked","--quiet",*(["--release"] if profile == "release" else [])],dst,nat,120)
                p = run([dst/"target"/profile/"go2rust-output"],dst,nat,6)
                assert p.stdout == expected and not p.stderr
            shutil.rmtree(dst/"target")
            shutil.copytree(dst,out/k/"generated")
            (out/k/"original.go.in").write_bytes(sources[original])
            (out/k/"stdout").write_bytes(expected)
    (out/"pipeline-sqfan.go.in").write_bytes(pipe)
    (out/"receipt.json").write_text(json.dumps(receipts,indent=2)+"\n")

if __name__ == "__main__":
    main()
