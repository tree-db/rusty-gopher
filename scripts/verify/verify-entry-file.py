#!/usr/bin/env python3
"""Verify named-file source identity and the pinned bounded Go pipeline."""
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


def i64(value):
    return (value + 2**63) % 2**64 - 2**63

def pipeline_observe(exe, root, env, values, ordered, runs):
    seen = set()
    for _ in range(runs):
        proc = run([exe],root,env,8)
        rows = [int(line) for line in proc.stdout.splitlines()]
        assert not proc.stderr and len(rows) == len(values), (proc.stderr, len(rows), len(values))
        assert (rows == values if ordered else sorted(rows) == sorted(values)), (rows[:32], values[:32])
        assert proc.stdout == b"".join(f"{v}\n".encode() for v in rows)
        seen.add(sha(proc.stdout))
    return {"runs":runs,"rows":len(values),"transcript_sha256":sorted(seen)}

def replace_once(body, old, new):
    assert body.count(old) == 1, old
    return body.replace(old,new,1)

def source_values(body, nums):
    packed = b", ".join(str(n).encode() for n in nums)
    return replace_once(body,b"gen(2, 3)",b"gen("+packed+b")")

PROBE = r'''#[path = "go_int_pipeline.rs"]
mod go_int_pipeline;
use go_int_pipeline::Input;
use std::{io::Write as _, sync::{Arc,Mutex,mpsc::sync_channel},thread};
fn main() {
    let mutant = std::env::args().any(|a| a == "--hold-lock");
    thread::scope(|scope| {
        let (src, rx) = sync_channel(0);
        let shared = Arc::new(Mutex::new(rx));
        let a = Arc::clone(&shared);
        let (first_tx, first_rx) = sync_channel(0);
        let (entered, announced) = sync_channel(0);
        scope.spawn(move || {
            if mutant {
                let guard = a.lock().unwrap();
                let value = guard.recv().unwrap();
                entered.send(()).unwrap();
                first_tx.send(value).unwrap();
                drop(guard);
            } else {
                let value = Input::Shared(a).receive().unwrap();
                entered.send(()).unwrap();
                first_tx.send(value).unwrap();
            }
        });
        src.send(1).unwrap();
        announced.recv().unwrap();
        println!("A read; its downstream is waiting for B");
        std::io::stdout().flush().unwrap();
        let (second_tx, second_rx) = sync_channel(0);
        scope.spawn(move || second_tx.send(Input::Shared(shared).receive().unwrap()).unwrap());
        src.send(2).unwrap();
        assert_eq!(second_rx.recv().unwrap(), 2);
        assert_eq!(first_rx.recv().unwrap(), 1);
    });
}
'''
PROBE_READY = b"A read; its downstream is waiting for B\n"

def probe_emitted_receiver(output, probe, nat):
    probe.mkdir()
    (probe/"probe.rs").write_text(PROBE)
    shutil.copyfile(output/"src/go_int_pipeline.rs",probe/"go_int_pipeline.rs")
    exe = probe/"probe"
    run(["rustc","--edition","2021","-Awarnings","-O","probe.rs","-o",exe],probe,nat,40)
    p = run([exe],probe,nat,8)
    assert p.stdout == PROBE_READY and not p.stderr
    try:
        run([exe,"--hold-lock"],probe,nat,2)
    except subprocess.TimeoutExpired as ex:
        assert ex.stdout == PROBE_READY, ex.stdout
    else:
        raise AssertionError("receive-lock guard mutant did not deadlock at the barrier")
    return {"actual_emitted_receiver":"passed independent upstream progress",
            "retain_lock_through_send_mutant":"timed out at expected barrier"}

def verify_pipeline(compiler, pipe, source, scratch, evidence, env, nat):
    data = [5, -5, -2**63, 4, 4294967297, 0, -7, 22]
    buffered = source_values(pipe,data)
    values = buffered.split(b"out := make(chan int)")
    assert len(values) == 4
    buffered = values[0]+b"out := make(chan int, 2)"+values[1]+b"out := make(chan int, 1)"+values[2]+b"out := make(chan int, 3)"+values[3]
    buffered = replace_once(buffered,b'\t"sync"',b'\tst "sync"')
    buffered = replace_once(buffered,b"var wg sync.WaitGroup",b"var wg st.WaitGroup")
    buffered = replace_once(buffered,b"\t\twg.Done() // HL\n",b"")
    buffered = replace_once(buffered,b"output := func(c <-chan int) {\n",b"output := func(c <-chan int) {\n\t\tdefer wg.Done()\n")
    buffered = replace_once(buffered,b"\tfor n := range merge(c1, c2) {",b"\tjoined := merge(c2, c1)\n\tfor n := range joined {")
    buffered = replace_once(buffered,b"out <- n * n",b"out <- n*n + 3*n - 4")
    for old,new in ((b"gen(",b"produce("),(b"sq(",b"mapValue("),(b"merge(",b"collectAll(")):
        buffered = buffered.replace(old,new)
    one = source_values(pipe,data)
    one = replace_once(one,b"\tc2 := sq(in)\n",b"")
    one = replace_once(one,b"merge(c1, c2)",b"merge(c1)")
    stress = [((i*1229)%617)-308 for i in range(521)]
    configs = {
        "original": ("pipeline/sqfan.go",pipe,[4,9],False,16),
        "empty": ("pipeline/empty.go",source_values(pipe,[]),[],False,4),
        "renamed-buffered": ("pipeline/buffered.go",buffered,[i64(n*n+3*n-4) for n in data],False,8),
        "one-lane-fifo": ("pipeline/one.go",one,[i64(n*n) for n in data],True,6),
        "count-and-duplicates": ("pipeline/many.go",source_values(pipe,stress),[i64(n*n) for n in stress],False,2),
    }
    # These are syntactically valid source variants, but not a proved
    # channel graph. Some block or panic; compile Go, never run them.
    killed = {
        "add-wrong-count": replace_once(pipe,b"wg.Add(len(cs))",b"wg.Add(len(cs)+1)"),
        "done-before-last-send": replace_once(pipe,
            b"\t\tfor n := range c {\n\t\t\tout <- n\n\t\t}\n\t\twg.Done() // HL",
            b"\t\twg.Done() // HL\n\t\tfor n := range c {\n\t\t\tout <- n\n\t\t}"),
        "close-before-wait": replace_once(pipe,b"\t\twg.Wait() // HL\n\t\tclose(out)",b"\t\tclose(out)\n\t\twg.Wait() // HL"),
        "extra-close": replace_once(pipe,b"\t\twg.Wait() // HL\n\t\tclose(out)",b"\t\twg.Wait() // HL\n\t\tclose(out)\n\t\tclose(out)"),
        "wrong-forwarder-expression": replace_once(pipe,
            b"\t\tfor n := range c {\n\t\t\tout <- n\n\t\t}", b"\t\tfor n := range c {\n\t\t\tout <- n+1\n\t\t}"),
        "early-sink-return": replace_once(pipe,b"fmt.Println(n) // 4 then 9, or 9 then 4",b"fmt.Println(n)\n\t\treturn"),
        "extra-merge-alias": replace_once(pipe,b"merge(c1, c2)",b"merge(c1, c2, c1)"),
        "mapper-has-extra-effects": replace_once(pipe,b"out <- n * n",b"out <- n * n\n\t\t\tfmt.Println(n)"),
        "orphaned-worker": replace_once(pipe,b"for n := range merge(c1, c2) {",b"_ = c2\n\tfor n := range merge(c1) {"),
        "unproved-shared-input": replace_once(pipe,b"c1 := sq(in)",b"c1 := sq(gen(2, 3))"),
    }
    result = {"cases":{},"kill_controls":{}}
    for name, body in killed.items():
        path = source/"pipeline"/("kill-"+name+".go")
        path.write_bytes(body)
        run(["go","build","-p","1","-buildvcs=false","-o",scratch/("go-kill-"+name),"./"+str(path.relative_to(source))],source,env,90)
        result["kill_controls"][name] = refusal(compiler,source,scratch/("rust-kill-"+name),
             ["--entry-file",str(path.relative_to(source))],env,"unsupported")
        assert path.read_bytes() == body
        path.unlink()
    for name,(rel,body,values,ordered,runs) in configs.items():
        original, dst, stock = source/rel,scratch/("pipeline-"+name),scratch/("go-"+name)
        original.write_bytes(body)
        run(["go","build","-p","1","-buildvcs=false","-o",stock,"./"+rel],source,env,90)
        translate(compiler,source,dst,["--entry-file",rel],env)
        rows = json.loads((dst/"go2rust-manifest.json").read_bytes())["files"]
        assert len(rows) == 1 and rows[0]["go"] == rel and rows[0]["sha256"] == sha(body)
        leaf = (dst/rows[0]["rust"]).read_bytes()
        assert leaf.count(b"scope.spawn(") == 3 and leaf.count(b"std::sync::mpsc::sync_channel(") == 3
        assert b"while let Ok(value) = input.receive()" in leaf and b"drop(forwarding)" in leaf and b"for value in output" in leaf
        if name == "one-lane-fifo":
            assert b"Input::Owned(source)" in leaf and b"Input::Shared(source.clone())" not in leaf
        else:
            assert b"Input::Shared(source.clone())" in leaf
        if name == "renamed-buffered":
            for capacity in (1,2,3):
                assert f"sync_channel({capacity})".encode() in leaf
        assert original.read_bytes() == body
        result["cases"][name] = {"go":pipeline_observe(stock,source,env,values,ordered,runs)}
        original.unlink()
        for profile in ("debug","release"):
            run(["cargo","build","--offline","--locked","--quiet",*(["--release"] if profile=="release" else [])],dst,nat,120)
            result["cases"][name][profile] = pipeline_observe(dst/"target"/profile/"go2rust-output",dst,nat,values,ordered,runs)
        if name == "original":
            result["emitted_receiver_barrier"] = probe_emitted_receiver(dst,scratch/"receiver-probe",nat)
        shutil.rmtree(dst/"target")
        archive = evidence/"pipeline"/name
        shutil.copytree(dst,archive/"generated")
        (archive/"original.go.in").write_bytes(body)
    (evidence/"pipeline"/"emitted-receiver-probe.rs").write_text(PROBE)
    (source/"pipeline"/"sqfan.go").write_bytes(pipe)  # standard entry-file source identity check still runs
    return result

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
    receipts = {"refusals":{},"positive":{},"pipeline":{}}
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
        }
        for key,(flags,expected) in denies.items():
            receipts["refusals"][key] = refusal(compiler,s,t/("deny-"+key),flags,env,expected)
        receipts["pipeline"] = verify_pipeline(compiler,pipe,s,t,out,env,nat)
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
