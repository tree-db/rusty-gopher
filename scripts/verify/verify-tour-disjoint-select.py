#!/usr/bin/env python3
"""Verify disjoint-phase cancellation; competing-ready selects must refuse."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "81bfd2af3e87cb6e301da147c2e6c70d3ef5e451ccc1085b345117df4eb05add"
PEER = b'''package main
import f "fmt"
func produce(feed chan<- int, stop <-chan int) {
    left, right := 4, -3
    for {
        select {
        case <-stop:
            f.Println("halt", left, right)
            return
        case feed <- left+right:
            left, right = right, left*3-right
        }
    }
}
'''
MAIN = b'''func main() {
    stop := make(chan int, 0)
    feed := make(chan int)
    go func() {
        for step := -3; step < 3; step++ {
            f.Println(<-feed)
        }
        stop <- 7
    }()
    produce(feed, stop)
    f.Println("after")
}
'''
HELD = PEER + MAIN
# Buffered case: at the first select entry, the send has an empty slot
# and the cancellation has a queued value. Both operations are ready.
BUFFERED_COMPETE = PEER + b'''func main() {
    feed := make(chan int, 1)
    stop := make(chan int, 1)
    stop <- 7
    produce(feed, stop)
}
'''
# Unbuffered case: unlike the subject, an independent receiver and
# canceller can both wait at this select. Their readiness is schedule-dependent.
UNBUFFERED_COMPETE = PEER + b'''func main() {
    feed := make(chan int)
    stop := make(chan int)
    go func(){ <-feed }()
    go func(){ stop <- 7 }()
    produce(feed, stop)
}
'''
DENY = {
    "buffered-both-ready": BUFFERED_COMPETE,
    "unbuffered-independent-readiness": UNBUFFERED_COMPETE,
    "buffered-data": HELD.replace(b"feed := make(chan int)", b"feed := make(chan int, 1)"),
    "buffered-cancel": HELD.replace(b"stop := make(chan int, 0)", b"stop := make(chan int, 1)"),
    "opposite-arm-extra-effect": HELD.replace(b"case feed <- left+right:", b"case feed <- left+right:\n            f.Println(left)"),
    "alternate-worker-side-effect": HELD.replace(b"            f.Println(<-feed)", b"            f.Println(<-feed)\n            stop <- 6"),
    "effect-after-cancel": HELD.replace(b"        stop <- 7", b"        stop <- 7\n        f.Println(\"after cancel\")"),
    "select-default": HELD.replace(b"case feed <- left+right:", b"default:\n        case feed <- left+right:"),
}
CHOICES = {b"halt 4 -3\n", b"halt -3 15\n"}

def wrap(value):
    return ((value + 2**63) % 2**64) - 2**63

def expected(distinct):
    left, right = 4, -3
    rows = []
    for _ in range(distinct):
        rows.append(str(wrap(left+right)))
        left, right = right, wrap(left*3-right)
    rows.extend((f"halt {left} {right}", "after"))
    return ("\n".join(rows) + "\n").encode()

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, cwd, env, limit, ok=True):
    p = subprocess.run(args,cwd=cwd,env=env,capture_output=True,timeout=limit)
    if ok and p.returncode:
        raise RuntimeError((args,p.returncode,p.stdout[-2000:],p.stderr[-2000:]))
    return p

def translate(compiler, s, g, env, ok=True):
    return run([compiler,"translate","--source",s,"--package",".","--tests","omit","--postprocess","none","--out",g],s,env,90,ok)

def refuse(p, target):
    assert p.returncode == 2 and not os.path.lexists(target), (p.returncode,p.stderr,target)
    diag = json.loads(p.stderr)
    assert diag["code"] == "unsupported", diag
    return diag

def main():
    assert __debug__, "do not disable verification assertions"
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler",type=Path)
    parser.add_argument("upstream",type=Path)
    parser.add_argument("evidence",type=Path)
    parser.add_argument("--baseline",type=Path)
    cli = parser.parse_args()
    compiler = cli.compiler.resolve(strict=True)
    baseline = cli.baseline.resolve(strict=True) if cli.baseline else None
    src = cli.upstream.read_bytes()
    out = cli.evidence.absolute()
    assert sha(src) == PIN and not os.path.lexists(out)
    out.mkdir(parents=True)
    env = {k: os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE",
           "GOCACHEPROG","RUSTUP_TOOLCHAIN","RUSTUP_HOME","TMPDIR","GOTMPDIR") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
               CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    cwd = Path.cwd()
    assert run(["go","version"],cwd,env,8).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc","--print","sysroot"],cwd,env,8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"],cwd,env,8).stdout.split()[1] == b"1.93.1"
    positive = {
        "tour": (src,b"0\n1\n1\n2\n3\n5\n8\n13\n21\n34\nquit\n"),
        "held": (HELD,expected(6)),
        "cancel-first": (HELD.replace(b"step < 3",b"step < -3"),expected(0)),
        "one-item": (HELD.replace(b"step < 3",b"step < -2"),expected(1)),
        "wrap": (HELD.replace(b"step < 3",b"step < 64"),expected(67)),
    }
    observations, refusals, choices = {}, {}, {}
    with tempfile.TemporaryDirectory(prefix="tour-disjoint-select-") as raw:
        t = Path(raw); tools = t/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to(rust/n)
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go",path=str(tools)) is None
        nat = dict(PATH=str(tools),HOME=raw,TMPDIR=raw,CARGO_HOME=raw+"/cargo",CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        sources = {**{k:v[0] for k,v in positive.items()},**DENY}
        assert len(set(sources.values())) == len(sources)
        for k, body in sources.items():
            root = t/k; s = root/"input"; g = root/"rust"; s.mkdir(parents=True)
            (s/"go.mod").write_text("module example.invalid/tourdisjointselect\n\ngo 1.26.3\n")
            (s/"select.go").write_bytes(body); ref = root/"reference"
            run(["go","build","-p","1","-buildvcs=false","-o",ref,"."],s,env,90)
            if baseline and k == "tour":
                old = root/"baseline"
                refusals["baseline-tour"] = refuse(translate(baseline,s,old,env,False),old)
            p = translate(compiler,s,g,env,k in positive)
            if k in DENY:
                refusals[k] = refuse(p,g)
                if k in ("buffered-both-ready","unbuffered-independent-readiness"):
                    observed = set()
                    for _ in range(16):
                        trial = run([ref],root,env,6)
                        assert trial.stdout in CHOICES and not trial.stderr
                        observed.add(trial.stdout.decode())
                    choices[k] = sorted(observed)  # non-gating empirical schedule sample
                continue
            _, output = positive[k]
            files = json.loads((g/"go2rust-manifest.json").read_bytes())["files"]
            assert len(files) == 1 and files[0]["sha256"] == sha(body)
            leaf = (g/files[0]["rust"]).read_bytes()
            assert leaf.count(b"scope.spawn(") == 1
            assert b"sync_channel::<i64>(0)" in leaf and b"sync_channel::<Option<i64>>(0)" in leaf
            assert b"intent_tx.send(None)" in leaf and b"intent_tx.send(Some(" in leaf
            assert b"match intent_rx.recv()" in leaf and b"data_tx.send(" in leaf and b"data_rx.recv()" in leaf
            assert b"try_recv" not in leaf and b"try_send" not in leaf and b".join()" not in leaf
            shutil.rmtree(s)
            d = out/k; d.mkdir()
            (d/"original.go.in").write_bytes(body)
            observations[k] = {}
            for mode in ("go","debug","release"):
                if mode == "go":
                    exe, use = ref, env
                else:
                    run(["cargo","build","--offline","--locked","--quiet",*(["--release"] if mode=="release" else [])],g,nat,120)
                    exe, use = g/"target"/mode/"go2rust-output", nat
                for _ in range(6):
                    p = run([exe],root,use,6)
                    assert p.stdout == output and not p.stderr, (k,mode,p.stdout,output,p.stderr)
                (d/(mode+".stdout")).write_bytes(output)
                observations[k][mode] = {"runs":6,"stdout_sha256":sha(output)}
            shutil.rmtree(g/"target")
            shutil.copytree(g,d/"generated")
    (out/"receipt.json").write_text(json.dumps(
        {"source_sha256":PIN,"compiler_sha256":sha(compiler.read_bytes()),"baseline_sha256":sha(baseline.read_bytes()) if baseline else None,
         "observations":observations,"refusals":refusals,"competing_go_observations":choices},indent=2)+"\n")

if __name__ == "__main__":
    main()
