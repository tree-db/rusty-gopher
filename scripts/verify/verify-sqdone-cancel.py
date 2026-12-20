#!/usr/bin/env python3
"""Verify named Go blog cancellation through native emitted Rust."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

PIN = "8dc4238a6ad8eeac985efec7463f9eb679aa2dcf5b49334a44912aa81ad6dcca"

def run(args, cwd, env, limit, ok=True):
    p = subprocess.run(args,cwd=cwd,env=env,capture_output=True,timeout=limit)
    if ok and p.returncode:
        raise RuntimeError((args,p.returncode,p.stdout[-2000:],p.stderr[-2000:]))
    return p

def sha(data):
    return hashlib.sha256(data).hexdigest()

def replace_once(src, old, new):
    assert src.count(old) == 1, old
    return src.replace(old,new,1)

def translate(compiler, source, dst, env, ok=True):
    return run([compiler,"translate","--source",source.parent,"--entry-file",source.name,
                "--postprocess","none","--out",dst],source.parent,env,90,ok)

def refuse(p, path):
    assert p.returncode == 2 and not os.path.lexists(path), (p.returncode,p.stderr)
    d = json.loads(p.stderr)
    assert d["code"] == "unsupported", d
    return d

def choices(exe, where, env, allowed, trials):
    observed = set()
    for _ in range(trials):
        p = run([exe],where,env,8)
        assert not p.stderr and p.stdout in allowed, (p.stdout,p.stderr,allowed)
        observed.add(p.stdout.decode())
    return {"runs":trials,"outcomes":sorted(observed)}

PROBE = r'''
fn main() {
    use std::sync::mpsc::sync_channel;
    use crate::go_int_pipeline::Input;
    let (a_tx,a) = sync_channel(0);
    let (b_tx,b) = sync_channel(0);
    let output = MERGE(vec![Input::Owned(a), Input::Owned(b)]);
    a_tx.send(10).unwrap();
    b_tx.send(20).unwrap();
    assert!(matches!(output.recv().unwrap(), 10|20));
    drop(output);
    if std::env::args().any(|x| x == "--leave-workers-blocked") {
        // Keep both upstream channels open forever: if main joins either
        // forwarder, there can be no completion or process exit.
        std::mem::forget(a_tx);
        std::mem::forget(b_tx);
        println!("retired without joining");
        return;
    }
    for n in 0..16 {
        assert!(a_tx.send(n).is_ok(), "forwarders stopped draining");
        assert!(b_tx.send(n).is_ok(), "forwarders stopped draining");
    }
    println!("both forwarders drained after broadcast");
}
'''

def cargo(root, nat, mode="debug"):
    run(["cargo","build","--offline","--locked","--quiet",
         *(["--release"] if mode=="release" else [])],root,nat,120)
    return root/"target"/mode/"go2rust-output"

def verify_runtime(dst, leaf, work, nat):
    shutil.copytree(dst,work,ignore=shutil.ignore_patterns("target"))
    root = work/"src/main.rs"
    source = root.read_text()
    entry = re.search(r"fn main\(\) \{ (crate::[A-Za-z0-9_]+)::g_main\(\); \}",source)
    assert entry, source
    root.write_text(source[:entry.start()] + PROBE.replace("MERGE",entry[1]+"::g_merge") + source[entry.end():])
    clean = cargo(work,nat)
    normal = run([clean],work,nat,8)
    detached = run([clean,"--leave-workers-blocked"],work,nat,8)
    assert not normal.stderr and normal.stdout == b"both forwarders drained after broadcast\n"
    assert not detached.stderr and detached.stdout == b"retired without joining\n"
    actual = work/leaf
    original = actual.read_bytes()
    actual.write_bytes(replace_once(original,b"let _ = forwarding.send(value);",
                                    b"if forwarding.send(value).is_err() { break; }"))
    mutant = run([cargo(work,nat)],work,nat,8,False)
    assert mutant.returncode != 0 and b"forwarders stopped draining" in mutant.stderr, mutant
    old = b"""drop(std::thread::spawn(move || {
while let Ok(value) = input.receive() { let _ = forwarding.send(value); }
drop(forwarding);
}));"""
    new = b"""std::thread::spawn(move || {
while let Ok(value) = input.receive() { let _ = forwarding.send(value); }
drop(forwarding);
}).join().expect("intentional hidden join");"""
    actual.write_bytes(replace_once(original,old,new))
    joined = cargo(work,nat)
    try:
        run([joined,"--leave-workers-blocked"],work,nat,2)
    except subprocess.TimeoutExpired:
        pass
    else:
        raise AssertionError("hidden-join mutant did not block")
    return {"actual_disconnection_drains_both":"passed",
            "actual_process_exits_with_parked_workers":"passed",
            "exit_forwarder_on_disconnect_mutant":"caught lost drain",
            "hidden_join_mutant":"timed out"}

def main():
    assert __debug__
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler",type=Path)
    parser.add_argument("upstream",type=Path)
    parser.add_argument("evidence",type=Path)
    parser.add_argument("--baseline",type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    baseline = args.baseline.resolve(strict=True) if args.baseline else None
    src = args.upstream.read_bytes()
    out = args.evidence.absolute()
    assert sha(src) == PIN and not os.path.lexists(out)
    out.mkdir(parents=True)
    env = {k:os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE",
           "GOCACHEPROG","RUSTUP_TOOLCHAIN","RUSTUP_HOME","TMPDIR","GOTMPDIR") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="2",GOTELEMETRY="off")
    cwd = Path.cwd()
    assert run(["go","version"],cwd,env,8).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc","--print","sysroot"],cwd,env,8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"],cwd,env,8).stdout.split()[1] == b"1.93.1"

    empty = replace_once(src,b"gen(2, 3)",b"gen()")
    one = replace_once(src,b"gen(2, 3)",b"gen(5, 7, 11)")
    one = replace_once(one,b"\tc2 := sq(in)\n",b"")
    one = replace_once(one,b"merge(done, c1, c2)",b"merge(done, c1)")
    three = replace_once(src,b"gen(2, 3)",b"gen(2, 3, 5)")
    three = replace_once(three,b"\tc2 := sq(in)\n",b"\tc2 := sq(in)\n\tc3 := sq(in)\n")
    three = replace_once(three,b"merge(done, c1, c2)",b"merge(done, c3, c1, c2)")
    for a,b in ((b"gen(",b"source("),(b"sq(",b"mapSquares("),(b"merge(",b"gather(")):
        three = three.replace(a,b)
    mapper_out = b"out := make(chan int)\n\tgo func()"
    three = replace_once(three,mapper_out,b"out := make(chan int, 1)\n\tgo func()")
    pos = {
        "original":(src,{b"4\n",b"9\n"},16),
        "empty":(empty,{b"0\n"},4),
        "single-fifo":(one,{b"25\n"},6),
        "three-buffered-mappers":(three,{b"4\n",b"9\n",b"25\n"},10),
    }
    neg = {
        "buffered-merge":replace_once(src,b"var wg sync.WaitGroup\n\tout := make(chan int)",
                                     b"var wg sync.WaitGroup\n\tout := make(chan int, 1)"),
        "buffered-done":replace_once(src,b"make(chan struct{})",b"make(chan struct{}, 1)"),
        "not-closed":replace_once(src,b"\tclose(done) // HL\n",b""),
        "second-read-after-close":replace_once(src,b"\tclose(done) // HL\n",b"\tclose(done) // HL\n\tfmt.Println(<-out)\n"),
        "cancel-before-read":replace_once(replace_once(src,b"\tclose(done) // HL\n",b""),
                                           b"\tfmt.Println(<-out)",b"\tclose(done)\n\tfmt.Println(<-out)"),
        "cancel-exits-forwarder":replace_once(src,b"case <-done: // HL\n",b"case <-done: // HL\n\t\t\t\treturn\n"),
        "another-done-observer":replace_once(src,b"\tout := merge(done, c1, c2)",b"\tgo func(){ <-done }()\n\tout := merge(done, c1, c2)"),
        "source-can-block":replace_once(src,b"make(chan int, len(nums))",b"make(chan int)"),
        "wrong-waitgroup-count":replace_once(src,b"wg.Add(len(cs))",b"wg.Add(len(cs)+1)"),
    }
    result = {"sha256":PIN,"compiler_sha256":sha(compiler.read_bytes()),"cases":{},"refusals":{}}
    with tempfile.TemporaryDirectory(prefix="sqdone-cancel-") as raw:
        t=Path(raw); tools=t/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to(rust/n)
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go",path=str(tools)) is None
        nat=dict(PATH=str(tools),HOME=raw,TMPDIR=raw,CARGO_HOME=raw+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        cases={**{k:v[0] for k,v in pos.items()},**neg}
        assert len(set(cases.values()))==len(cases)
        for k,body in cases.items():
            where=t/k; where.mkdir()
            (where/"go.mod").write_text("module example.invalid/cancelpipeline\n\ngo 1.26.3\n")
            file, dst, native = where/"sqdone2.go", where/"generated", where/"go-reference"
            file.write_bytes(body)
            run(["go","build","-p","1","-buildvcs=false","-o",native,file.name],where,env,90)
            if baseline and k=="original":
                old=where/"baseline"
                result["first_baseline_refusal"]=refuse(translate(baseline,file,old,env,False),old)
            p=translate(compiler,file,dst,env,k in pos)
            if k in neg:
                result["refusals"][k]=refuse(p,dst)
                continue
            rows=json.loads((dst/"go2rust-manifest.json").read_bytes())["files"]
            assert len(rows)==1 and rows[0]["go"]==file.name and rows[0]["sha256"]==sha(body)
            leaf=(dst/rows[0]["rust"]).read_bytes()
            assert leaf.count(b"drop(std::thread::spawn(")==2
            assert b"drop(output);" in leaf and b"output.recv().unwrap_or_default()" in leaf
            assert b"let _ = forwarding.send(value);" in leaf and b"sync_channel(values.len())" in leaf
            assert b".join()" not in leaf and b"std::thread::scope" not in leaf
            assert file.read_bytes()==body
            file.unlink()
            _,allowed,trials=pos[k]
            result["cases"][k]={"go":choices(native,where,env,allowed,trials)}
            for mode in ("debug","release"):
                result["cases"][k][mode]=choices(cargo(dst,nat,mode),dst,nat,allowed,trials)
            if k=="original":
                result["actual_generated_runtime_probe"]=verify_runtime(dst,rows[0]["rust"],where/"probe",nat)
            shutil.rmtree(dst/"target")
            shutil.copytree(dst,out/k/"generated")
            (out/k/"original.go.in").write_bytes(body)
    (out/"receipt.json").write_text(json.dumps(result,indent=2)+"\n")

if __name__=="__main__":
    main()
