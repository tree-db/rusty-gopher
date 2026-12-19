#!/usr/bin/env python3
"""Run the original stateful goroutine command with live scheduling and causal controls."""
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import sys
import tempfile
import time

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, PIN = (EPOCH[k] for k in ("run", "PIN"))
SHA = "104f19e04dc0e2e6a0edc4d5be5158217005d13eb074459d63d221412503d857"
BLOB = "06aa9c92102a1c8b948a2f14fe502f630b066b1c"
FILENAME = "stateful-goroutines.go"
CAUSAL_TESTS = (
    "completion_is_after_own_reply",
    "map_state_and_reply_identity",
    "dequeues_fifo_in_each_ready_lane",
    "owner_cannot_step_past_withheld_reply",
    "formats_current_distinct_counter_values",
)
LIVE_ATTEMPTS = 3
GO_CAUSAL = br'''package main
import (
    "fmt"
    "sync/atomic"
)

type get struct { key int; reply chan int }
type set struct { key, value int; reply chan bool }

func main() {
    reads, writes := make(chan get), make(chan set)
    stop, parked := make(chan struct{}), make(chan struct{})
    var completed atomic.Uint64
    go func(){
        state := make(map[int]int)
        for {
            select {
            case r := <-reads: r.reply <- state[r.key]
            case w := <-writes: state[w.key]=w.value; w.reply <-true
            case <-stop: close(parked); return
            }
        }
    }()
    read := func(key int) int {
        back:=make(chan int)
        reads<-get{key,back}
        return <-back
    }
    write := func(key,value int) {
        back:=make(chan bool)
        writes<-set{key,value,back}
        if !<-back {panic("write acknowledgement")}
    }
    first:=read(7)
    write(7,41)
    second:=read(2)
    write(2,22)
    third:=read(7)
    write(7,63)
    a,b:=make(chan int),make(chan int)
    reads<-get{7,a}
    gotA:=<-a
    reads<-get{2,b}
    gotB:=<-b
    close(stop)
    <-parked

    block, before, after:=make(chan chan bool),make(chan uint64),make(chan uint64)
    go func(){
        back:=make(chan bool)
        block<-back
        <-back
        completed.Add(1)
        after<-completed.Load()
    }()
    reply:=<-block
    go func(){before<-completed.Load()}()
    pre:=<-before
    reply<-true
    fmt.Println(first,second,third,gotA,gotB,pre,<-after)
}
'''
GO_EXPECTED = b"0 0 41 63 22 0 1\n"


def once(code, old, new):
    assert code.count(old) == 1, old
    return code.replace(old, new)


def heldout(original):
    code = original
    for old, new in (
        (b'"math/rand"', b'r "math/rand"'),
        (b'"sync/atomic"', b'a "sync/atomic"'),
        (b'rand.Intn(100)', b'r.Intn(7)'),
        (b'rand.Intn(5)', b'r.Intn(2)'),
        (b'var readOps atomic.Uint64', b'var readOps a.Uint64'),
        (b'var writeOps atomic.Uint64', b'var writeOps a.Uint64'),
        (b'for range 100 {', b'for range 3 {'),
        (b'for range 10 {', b'for range 2 {'),
        (b'time.Sleep(time.Second)', b'time.Sleep(90 * time.Millisecond)'),
        (b'fmt.Println("readOps:", readOps.Load())\n\tfmt.Println("writeOps:", writeOps.Load())',
         br'fmt.Println("put\xff:", writeOps.Load())'+b'\n\tfmt.Println("", readOps.Load())'),
    ):
        assert code.count(old) == (2 if old == b'rand.Intn(5)' else 1), old
        code = code.replace(old,new)
    # Reverse keyed operands, use explicit 0 for one lane, and rename both
    # private request types. No output fixture or source-path classifier.
    code = once(code, b"key:  r.Intn(2),\n\t\t\t\t\tval:  r.Intn(7),",
                b"val:  r.Intn(7),\n\t\t\t\t\tkey:  r.Intn(2),")
    code = once(code,b"make(chan writeOp)",b"make(chan writeOp, 0)")
    return code.replace(b"type readOp",b"type lookupPacket").replace(
        b"chan readOp",b"chan lookupPacket").replace(b"readOp{",b"lookupPacket{").replace(
        b"type writeOp",b"type updatePacket").replace(b"chan writeOp",b"chan updatePacket").replace(
        b"writeOp{",b"updatePacket{")


def negatives(original):
    changes = {
        "buffered-inbound": (b"make(chan readOp)", b"make(chan readOp, 1)"),
        "buffered-reply": (b"resp: make(chan int)", b"resp: make(chan int, 1)"),
        "exposed-read-reply": (b"\t\t\t\t<-read.resp", b"\t\t\t\tfmt.Println(<-read.resp)"),
        "count-before-reply": (b"<-read.resp\n\t\t\t\treadOps.Add(1)", b"readOps.Add(1)\n\t\t\t\t<-read.resp"),
        "changed-owner-index": (b"state[read.key]", b"state[read.key+1]"),
        "aliased-counter": (b'fmt.Println("writeOps:", writeOps.Load())', b'fmt.Println("writeOps:", readOps.Load())'),
        "dynamic-extra-main-effect": (b"\n\ttime.Sleep(time.Second)", b"\n\tclose(reads)\n\ttime.Sleep(time.Second)"),
        "nonpositive-random-bound": (b"rand.Intn(100)", b"rand.Intn(-1)"),
    }
    return {k:once(original,*pair) for k,pair in changes.items()}


def snapshot(exe, env, cwd, labels, counts, duration_ns):
    before = time.monotonic_ns()
    p = subprocess.run((exe,), env=env, cwd=cwd, capture_output=True, timeout=12)
    elapsed = time.monotonic_ns() - before
    assert p.returncode == 0 and not p.stderr and elapsed >= duration_ns, (p, elapsed)
    lines = p.stdout.split(b"\n")
    assert len(lines) == 3 and lines[-1] == b"",p
    values=[]
    for line, label, workers in zip(lines[:-1], labels, counts, strict=True):
        match=re.fullmatch(re.escape(label)+rb" (0|[1-9][0-9]*)",line)
        assert match is not None,(line,label)
        value=int(match[1])
        # Every worker waits a full millisecond after its own completion.
        # The parent monotonic interval contains worker creation through exit,
        # so it is a conservative bound independent of producer scheduling.
        assert 0 <= value <= workers*(1+elapsed//1_000_000),(line,workers,elapsed)
        values.append(value)
    return p.stdout, p.stderr, dict(counts=values, elapsed_ns=elapsed, status=p.returncode)


def saw_both_lanes(snapshots):
    return all(any(row["counts"][lane] > 0 for row in snapshots) for lane in (0,1))


def main():
    if not __debug__ or len(sys.argv) != 4:
        raise SystemExit("verify-gbe-stateful-goroutines.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples"/"stateful-goroutines"/FILENAME).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1]==b"1.93.1"
    ledger=dict(source=SHA,blob=BLOB,upstream=PIN,results={},refusals={},causal={},
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="closed-stateful-owner-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings",
                 RUST_TEST_THREADS="1")

        def stage(label,code):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/statefulowner\n\ngo 1.26.3\n")
            (src/FILENAME).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,gen,ref,cmd

        d,_,ref,_=stage("go-causal",GO_CAUSAL)
        go=run((ref,),{},d)
        assert go.stdout==GO_EXPECTED and not go.stderr,go
        (out/"go-causal.stdout").write_bytes(go.stdout)
        ledger["causal"]["go"]="map misses, updates, separated replies, gated completion"
        for label,code,labels,counts,duration in (
            ("original",original,(b"readOps:",b"writeOps:"),(100,10),1_000_000_000),
            ("renamed",heldout(original),(b"put\xff:",b""),(2,3),90_000_000),
        ):
            d,gen,ref,cmd=stage(label,code)
            run(cmd,env,d)
            f,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert f["sha256"]==hashlib.sha256(code).hexdigest(),f
            module=(gen/f["rust"]).read_bytes()
            assert b"Command::start()" in module and b"::from_nanos(" in module
            if label=="renamed":
                assert b"start_writers(2, 2, 7, 1000000, true)" in module,module
            audit=json.loads((gen/"go2rust-stateful-owner-profile.json").read_bytes())
            assert audit["termination"]=="main returns after two loads/prints without joining or draining"
            runtime=gen/"src"/"go_stateful_owner.rs"
            assert runtime.is_file()
            assert runtime.read_bytes().count(b"let (tx, rx) = private_reply();")==4
            assert b"sync_channel(0)" in runtime.read_bytes()
            assert b"drop(worker);" in runtime.read_bytes()
            ledger["results"][label]={}
            for mode in ("go","debug","release"):
                if mode=="go":
                    exe=ref
                else:
                    args=("cargo","build","--offline","--locked")+ (("--release",) if mode=="release" else ())
                    run(args,nat,gen)
                    crate=re.search(r'(?m)^name = "([^"]+)"$',(gen/"Cargo.toml").read_text())[1]
                    exe=gen/"target"/mode/crate
                observations=[]
                for attempt in range(LIVE_ATTEMPTS if label=="original" else 1):
                    stdout,stderr,obs=snapshot(exe,{"PATH":str(tools)},d,labels,counts,duration)
                    name=f"{label}-{mode}-{attempt+1}"
                    (out/f"{name}.stdout").write_bytes(stdout)
                    (out/f"{name}.stderr").write_bytes(stderr)
                    observations.append(obs)
                    if saw_both_lanes(observations):
                        break
                if label=="original":
                    assert saw_both_lanes(observations),(
                        "no observed completion in each lane across bounded runs; "
                        "insufficient progress on this qualification runner",mode,observations)
                if mode=="go":
                    # Remove both the Go input and the executable before
                    # compiling/running the independent Rust artifact.
                    shutil.rmtree(d/"go")
                    ref.unlink()
                ledger["results"][label][mode]=dict(observations=observations,
                                                    saw_both_lanes=saw_both_lanes(observations))
            if label=="original":
                for mode in ("debug","release"):
                    args=("cargo","test","--offline","--locked")+ (("--release",) if mode=="release" else ())
                    replay=run(args+("go_stateful_owner::tests::",),nat,gen)
                    for name in CAUSAL_TESTS:
                        assert ("test go_stateful_owner::tests::"+name+" ... ok").encode() in replay.stdout,replay
                    assert b"5 passed; 0 failed" in replay.stdout,replay
                    (out/f"rust-causal-{mode}.stdout").write_bytes(replay.stdout)
                    (out/f"rust-causal-{mode}.stderr").write_bytes(replay.stderr.replace(os.fsencode(root),b"<private-workdir>"))
                    ledger["causal"][mode]=list(CAUSAL_TESTS)
            snap=out/f"{label}-generated"
            shutil.copytree(gen,snap,ignore=shutil.ignore_patterns("target"))
            (out/f"{label}-{FILENAME}").write_bytes(code)
            if label=="original":
                # Mutate only a copy of actual emitted Rust, never the candidate
                # evidence. No data-dependent timing or fake proof messages.
                untouched=runtime.read_bytes()
                probes=(
                    ("early-count",
                     b'self.enqueue_read(Read { key, reply: tx });\n        let _ = rx.recv().expect("private read reply");\n        completed.fetch_add(1, Ordering::SeqCst);',
                     b'completed.fetch_add(1, Ordering::SeqCst);\n        self.enqueue_read(Read { key, reply: tx });\n        let _ = rx.recv().expect("private read reply");',
                     "completion_is_after_own_reply"),
                    ("discard-update",b"self.0.insert(w.key, w.value);",b"let _ = (w.key, w.value);",
                     "map_state_and_reply_identity"),
                    ("lifo-reader",b"waiting.readers.pop_front()",b"waiting.readers.pop_back()",
                     "dequeues_fifo_in_each_ready_lane"),
                    ("lifo-writer",b"waiting.writers.pop_front()",b"waiting.writers.pop_back()",
                     "dequeues_fifo_in_each_ready_lane"),
                    ("buffered-reply",
                     b"fn private_reply<T>() -> (SyncSender<T>, Receiver<T>) {\n    sync_channel(0)\n}",
                     b"fn private_reply<T>() -> (SyncSender<T>, Receiver<T>) {\n    sync_channel(1)\n}",
                     "owner_cannot_step_past_withheld_reply"),
                    ("fake-positive-count",b"let count = counter.load(Ordering::SeqCst);",b"let count = 1u64;",
                     "formats_current_distinct_counter_values"),
                )
                try:
                    for name,old,new,test in probes:
                        runtime.write_bytes(once(untouched,old,new))
                        p=run(("cargo","test","--offline","--locked","go_stateful_owner::tests::"+test),nat,gen,check=False)
                        assert p.returncode==101 and ("test go_stateful_owner::tests::"+test+" ... FAILED").encode() in p.stdout,p
                        assert b"0 passed; 1 failed" in p.stdout,p
                        (out/f"mutant-{name}.stdout").write_bytes(p.stdout)
                        (out/f"mutant-{name}.stderr").write_bytes(p.stderr.replace(os.fsencode(root),b"<private-workdir>"))
                        ledger["causal"][name]="killed by "+test
                    # A fake constant zero print would still have valid IDs,
                    # ranges, status and labels. Check the actual executable
                    # mutant and run the identical completion gate.
                    runtime.write_bytes(once(untouched,b"let count = counter.load(Ordering::SeqCst);",
                                             b"let count = 0u64;"))
                    run(("cargo","build","--offline","--locked"),nat,gen)
                    z=gen/"target"/"debug"/crate
                    zero_observations=[]
                    for attempt in range(LIVE_ATTEMPTS):
                        stdout,stderr,obs=snapshot(z,{"PATH":str(tools)},d,labels,counts,duration)
                        assert obs["counts"]==[0,0],obs
                        zero_observations.append(obs)
                        (out/f"mutant-zero-count-{attempt+1}.stdout").write_bytes(stdout)
                        (out/f"mutant-zero-count-{attempt+1}.stderr").write_bytes(stderr)
                    assert not saw_both_lanes(zero_observations),zero_observations
                    ledger["causal"]["zero-count"]=dict(observations=zero_observations,rejected=True)
                finally:
                    runtime.write_bytes(untouched)
            shutil.rmtree(gen/"target")
        for label,code in negatives(original).items():
            d,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,check=False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diagnostic=json.loads(p.stderr)
            assert (diagnostic["code"],diagnostic["path"],diagnostic["line"],
                    diagnostic["column"],diagnostic["detail"]) == (
                        "unsupported", FILENAME, 14, 2,
                        "bounded channel proof: only stock fmt is admitted"), diagnostic
            (out/f"deny-{label}.stdout").write_bytes(p.stdout)
            (out/f"deny-{label}.stderr").write_bytes(p.stderr.replace(os.fsencode(root),b"<private-workdir>"))
            ledger["refusals"][label]=diagnostic
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: closed live stateful owner, unchanged original, heldout, causal controls and atomic refusals.")


if __name__=="__main__":
    main()
