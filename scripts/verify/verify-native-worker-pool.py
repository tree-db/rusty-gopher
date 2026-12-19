"""Causal, not scheduler-order, parity for actual Go and native Rust worker pools."""
import argparse,hashlib,json,os,re,shutil,subprocess,tempfile,time
from pathlib import Path
PIN="0383d41ee84bd75e07cd5603944af1613477f421"
SRC="071e498c4d99d57a6963c095c1d40a94e0672e2a2b34b4875e7400c57aa1274e"
ALT=br'''package main
import ( out "fmt"; delay "time" )
func serve(identity int, incoming <-chan int, outgoing chan<- int) {
    for task := range incoming {
        out.Println("lane",identity,"started packet",task)
        delay.Sleep(20*delay.Millisecond)
        out.Println("lane",identity,"finished packet",task)
        outgoing <- task * 3
    }
}
func main() {
    const n = 4
    incoming := make(chan int, 7)
    outgoing := make(chan int, n)
    for id := 1; id <= 2; id++ { go serve(id, incoming, outgoing) }
    for task := 1; task <= n; task++ { incoming <- task }
    close(incoming)
    for c := 1; c <= n; c++ {
        answer := <-outgoing
        out.Println("result",answer)
    }
}
'''
def sha(b):return hashlib.sha256(b).hexdigest()
def run(argv,cwd,env,expected=0,timeout=30):
    q=subprocess.run(list(map(str,argv)),cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout)
    if expected is not None and q.returncode!=expected:raise ValueError((argv,q.returncode,q.stdout,q.stderr))
    return q
def singleton(b,x,y):
    assert b.count(x)==1,x
    return b.replace(x,y,1)
def trace(data,alternate,elapsed):
    assert data.endswith(b"\n")
    jobs,workers,delay=(4,2,20_000_000) if alternate else (5,3,1_000_000_000)
    tag,begin,end=(b"lane",b"started packet",b"finished packet") if alternate else (b"worker",b"started  job",b"finished job")
    expr=re.compile(rb"^"+tag+rb" ([0-9]+) ("+begin+rb"|"+end+rb") ([0-9]+)$")
    started={};finished={};active={};counts={};answers={};last_job={};last_answer={}
    for k,line in enumerate(data.splitlines()):
        r=re.fullmatch(rb"result ([0-9]+)",line)
        if alternate and r:
            value=int(r[1]);j,rem=divmod(value,3)
            assert rem==0 and j in finished and j not in answers,(k,line,finished,answers)
            worker=started[j]
            assert j>last_answer.get(worker,0),(k,j,worker,last_answer)
            last_answer[worker]=j
            answers[j]=k
            continue
        m=expr.fullmatch(line);assert m,(data,line)
        worker,action,j=int(m[1]),m[2],int(m[3])
        assert 1<=j<=jobs and 1<=worker<=workers,(j,worker)
        if action==begin:
            assert j not in started and worker not in active,(k,active,line)
            assert j>last_job.get(worker,0),(k,j,worker,last_job)
            last_job[worker]=j
            started[j]=worker;active[worker]=j
        else:
            assert j not in finished and active.get(worker)==j and started.get(j)==worker,(k,active,line)
            finished[j]=k;del active[worker];counts[worker]=counts.get(worker,0)+1
    expected=set(range(1,jobs+1))
    assert set(started)==set(finished)==expected and not active
    assert not alternate or set(answers)==expected
    assert elapsed+1_000_000>=max(counts.values())*delay,(elapsed,counts,delay)
    return dict(rows=len(data.splitlines()),elapsed_ns=elapsed,sha256=sha(data),jobs=jobs,results=len(answers))
def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("upstream",type=Path);p.add_argument("old",type=Path);p.add_argument("new",type=Path);p.add_argument("new_sha");p.add_argument("out",type=Path)
    a=p.parse_args();up=a.upstream.resolve(strict=True);old=a.old.resolve(strict=True);new=a.new.resolve(strict=True);out=a.out.absolute()
    assert not os.path.lexists(out) and sha(new.read_bytes())==a.new_sha
    original=up/"examples/worker-pools/worker-pools.go";data=original.read_bytes();assert sha(data)==SRC
    ge={k:v for k,v in os.environ.items() if k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOMEMLIMIT","GOGC")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
              CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"]);rw=shutil.which("rustc",path=ge["PATH"])
    assert go and rw and run((go,"version"),up,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run((rw,"--print","sysroot"),up,ge).stdout.decode().strip())/"bin/rustc"
    assert b"rustc 1.93.1 " in run((rust,"--version"),up,ge).stdout
    if (up/".git").exists():assert run(("git","rev-parse","HEAD"),up,ge).stdout.decode().strip()==PIN
    out.mkdir(); tools=out/"tools"; tools.mkdir()
    for name in ("cc","gcc","ar","as","ld"):
        if found:=shutil.which(name,path=ge["PATH"]):(tools/name).symlink_to(found)
    native=dict(PATH=str(tools),HOME=str(out),LANG="C.UTF-8",TZ="UTC")
    assert not shutil.which("go",path=native["PATH"])
    re_env=dict(native,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
    rows=[]
    negatives=[
      ("duplicate-output",b"outgoing <- task * 3",b"outgoing <- task * 3; outgoing <- task * 3"),
      ("small-cap",b"outgoing := make(chan int, n)",b"outgoing := make(chan int, n-1)"),
      ("retained-effect",b"outgoing <- task * 3",b"outgoing <- task * 3; out.Println(\"extra\")"),
      ("no-close",b"close(incoming)",b"_ = incoming"),
      ("wrong-target",b"incoming <- task }",b"outgoing <- task }"),
      ("wrong-count",b"for c := 1; c <= n; c++ {",b"for c := 1; c <= n-1; c++ {"),
    ]
    cases=[("original",original.name,data,True),("renamed","main.go",ALT,True)]
    cases += [(n,"main.go",singleton(ALT,src,replacement),False) for n,src,replacement in negatives]
    for case,name,source,positive in cases:
        d=out/case; src=d/"go";src.mkdir(parents=True)
        (src/name).write_bytes(source);(src/"go.mod").write_text("module example.invalid/workerproof\n\ngo 1.26.3\n")
        with tempfile.TemporaryDirectory(dir=d) as t:
            tmp=Path(t); goenv=dict(ge,TMPDIR=t); rustenv=dict(re_env,TMPDIR=t)
            gold=tmp/"go-app"; outgen=d/"generated"
            run((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",gold,"."),src,goenv)
            def translate(binary,dest):
                return run((binary,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",dest),src,goenv,expected=None)
            def refusal(q,dest):
                assert q.returncode==2 and not q.stdout and not os.path.lexists(dest),(case,q.returncode,q.stderr)
                z=json.loads(q.stderr)
                loc=(8,2) if case=="original" else (2,21)
                assert z==dict(code="unsupported",path=name,line=loc[0],column=loc[1],detail="bounded channel proof: only stock fmt is admitted"),z
                return z
            q=translate(new,outgen)
            if not positive:
                rows.append(dict(case=case,refusal=refusal(q,outgen)))
                (d/"refusal.json").write_bytes(q.stderr)
                continue
            assert q.returncode==0 and not q.stderr,(q.returncode,q.stderr)
            if case=="original":
                prev=d/"before";rows.append(dict(case="old",refusal=refusal(translate(old,prev),prev)))
            rec=json.loads((outgen/"go2rust-manifest.json").read_bytes())["files"]
            assert len(rec)==1 and rec[0]["go"]==name and rec[0]["sha256"]==sha(source)
            outleaf=(outgen/rec[0]["rust"]).read_bytes()
            assert b"std::thread::scope" in outleaf and b".recv(" in outleaf and b".close(" in outleaf
            for mode,flags in (("go",()),("debug",()),("release",("-C","opt-level=2"))):
                exe=gold
                if case=="original" and mode!="go":
                    unit=tmp/f"queue-{mode}"
                    run((rust,"--edition=2021","-Awarnings","--test",*flags,outgen/"src/go_worker_queue.rs","-o",unit),outgen,rustenv)
                    proof=run((unit,"--test-threads=1"),d,native)
                    assert b"2 passed; 0 failed" in proof.stdout and not proof.stderr
                    (d/f"queue.{mode}.stdout").write_bytes(proof.stdout)
                if mode!="go":
                    exe=tmp/mode
                    run((rust,"--edition=2021","-Awarnings",*flags,outgen/"src/main.rs","-o",exe),outgen,rustenv)
                for sample in range(2 if case=="original" else 6):
                    now=time.monotonic_ns();v=run((exe,),d,native,timeout=12);delta=time.monotonic_ns()-now
                    assert not v.stderr
                    proof=trace(v.stdout,case!="original",delta)
                    (d/f"{mode}.{sample}.stdout").write_bytes(v.stdout)
                    rows.append(dict(case=case,mode=mode,sample=sample,**proof))
    (out/"summary.json").write_text(json.dumps(dict(pin=PIN,compiler=a.new_sha,source=SRC,rows=rows),indent=2)+"\n")
if __name__=="__main__":
    if not __debug__:raise SystemExit("assertions required")
    main()
