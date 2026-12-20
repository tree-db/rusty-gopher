#!/usr/bin/env python3
"""Verify the closed sqdone3 cancellation cascade through native emitted Rust."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

PIN = "f79731981836428f98de4a398605254ef99fbb7c89188bb36ef3bb1f0ec0906e"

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
    let (a_tx, a) = sync_channel(0);
    let (b_tx, b) = sync_channel(0);
    let output = MERGE(vec![Input::Owned(MAPPER(Input::Owned(a))),
                            Input::Owned(MAPPER(Input::Owned(b)))]);
    // Both forwarders have taken their first mapper output before their
    // mapper can receive the second input. No final receive is ready yet.
    a_tx.send(11).unwrap();
    b_tx.send(13).unwrap();
    a_tx.send(17).unwrap();
    b_tx.send(19).unwrap();
    let winner = output.recv().unwrap();
    assert!(matches!(winner, 121|169));
    drop(output);
    // The losing forwarder's first output was still pending. Its input
    // must be dropped after retirement, waking the loser mapper's second
    // send. No third input can be accepted on that losing lane.
    let loser = if winner == 121 { b_tx } else { a_tx };
    assert!(loser.send(23).is_err(), "loser accepted work after cancellation");
    println!("both-level disconnect cascade");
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
    body = PROBE.replace("MERGE",entry[1]+"::g_merge").replace("MAPPER",entry[1]+"::g_sq")
    root.write_text(source[:entry.start()] + body + source[entry.end():])
    normal = run([cargo(work,nat)],work,nat,8)
    assert not normal.stderr and normal.stdout == b"both-level disconnect cascade\n"
    actual = work/leaf
    original = actual.read_bytes()
    targets = {
        "forwarder_drains_instead_of_returning": (b"if forwarding.send(value).is_err() { break; }",
                                                 b"let _ = forwarding.send(value);"),
        "mapper_drains_instead_of_returning": (b"if tx.send((value).wrapping_mul(value)).is_err() { break; }",
                                             b"let _ = tx.send((value).wrapping_mul(value));"),
    }
    kills = {}
    for k,(old,new) in targets.items():
        actual.write_bytes(replace_once(original,old,new))
        mutant = run([cargo(work,nat)],work,nat,8,False)
        assert mutant.returncode != 0 and b"loser accepted work after cancellation" in mutant.stderr, (k,mutant)
        kills[k] = "lost cancellation caught"
    return {"actual_two_levels":"passed pending-send cascade", "mutants":kills}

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

    empty = replace_once(src,b"gen(done, 2, 3)",b"gen(done)")
    one = replace_once(src,b"gen(done, 2, 3)",b"gen(done, 5, 7, 11)")
    one = replace_once(one,b"\tc2 := sq(done, in)\n",b"")
    one = replace_once(one,b"merge(done, c1, c2)",b"merge(done, c1)")
    three = replace_once(src,b"gen(done, 2, 3)",b"gen(done, 2, 3, 5)")
    three = replace_once(three,b"\tc2 := sq(done, in)\n",b"\tc2 := sq(done, in)\n\tc3 := sq(done, in)\n")
    three = replace_once(three,b"merge(done, c1, c2)",b"merge(done, c3, c1, c2)")
    for a,b in ((b"gen(",b"source("),(b"sq(",b"mapSquares("),(b"merge(",b"gather(")):
        three = three.replace(a,b)
    pos = {
        "original":(src,{b"4\n",b"9\n"},16),
        "empty":(empty,{b"0\n"},4),
        "single-fifo":(one,{b"25\n"},6),
        "three-mappers":(three,{b"4\n",b"9\n",b"25\n"},12),
    }
    stop = b"\t\t\t\treturn // HL\n"
    assert src.count(stop) == 2
    m,mid,fwd = src.split(stop)
    neg = {
        "buffered-merge":replace_once(src,b"var wg sync.WaitGroup\n\tout := make(chan int)",
                                     b"var wg sync.WaitGroup\n\tout := make(chan int, 1)"),
        "buffered-mapper":replace_once(src,b"out := make(chan int)\n\tgo func() {\n\t\tdefer close(out)",
                                       b"out := make(chan int, 1)\n\tgo func() {\n\t\tdefer close(out)"),
        "mapper-drains":m + mid + stop + fwd,
        "forwarder-drains":m + stop + mid + fwd,
        "no-deferred-mapper-close":replace_once(src,b"defer close(out) // HL",b"close(out) // HL"),
        "nondeferred-wg-done":replace_once(src,b"defer wg.Done() // HL",b"wg.Done() // HL"),
        "early-done":replace_once(src,b"defer close(done)",b"close(done)"),
        "extra-cancel-effect":m + b"\t\t\t\tfmt.Println(n)\n" + stop + mid + stop + fwd,
        "another-observer-after-sink":replace_once(src,b"\tfmt.Println(<-out)",b"\tfmt.Println(<-out)\n\t<-done"),
    }
    result = {"sha256":PIN,"compiler_sha256":sha(compiler.read_bytes()),"cases":{},"refusals":{}}
    with tempfile.TemporaryDirectory(prefix="sqdone-cascade-") as raw:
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
            file, dst, native = where/"sqdone3.go", where/"generated", where/"go-reference"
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
            assert b"if forwarding.send(value).is_err() { break; }" in leaf and b"sync_channel(values.len())" in leaf
            assert b"if tx.send(" in leaf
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
