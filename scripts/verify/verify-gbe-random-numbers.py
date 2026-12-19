#!/usr/bin/env python3
"""Replay unchanged Random Numbers and a deterministic PCG ownership control."""
import hashlib
import json
import math
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
SHA = "77ab19c6defebea5fce189c6762d9b5cf90661023d51879810122bfb408f363d"
BLOB = "d63d656ccd81be5f053d244a28e2b427d7a65dee"
ROWS = 128
REPEATS = 6

def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=75)
    if check and p.returncode:
        raise RuntimeError((args,p.returncode,p.stdout,p.stderr))
    return p

def fixed_case():
    # Bound 2^62+1 exercises the rejection route with many successive
    # draws. Two Rand wrappers plus an alias all share a single source;
    # similarly seeded but separately constructed sources must not share.
    head = br"""package main
import(f "fmt"; r "math/rand/v2")
func main(){
    s:=r.NewPCG(42,1024)
    a:=r.New(s)
    b:=r.New(s)
    c:=a
    d:=r.New(r.NewPCG(42,1024))
    bound:=4611686018427387905
    f.Print("raw\xff\x00:", a.IntN(1),",",b.Uint64(),";",c.Float64())
    f.Println()
    f.Println(d.IntN(1),d.Uint64(),d.Float64())
"""
    rows = b"    f.Println(a.IntN(bound), b.IntN(64), c.Uint64(), a.Float64(), d.IntN(100))\n" * ROWS
    return head+rows+b"}\n"

ZERO = br"""package main
import(f "fmt"; r "math/rand/v2")
func main(){
    f.Println(r.IntN((1)))
    f.Println((-1e-400))
    f.Println((float64(-1e-400)))
    a:=(-1e-300)
    f.Println(a * (1e-300))
}
"""
WANT_ZERO = b"0\n0\n0\n-0\n"

DENY = {
    "function-value": b"p:=r.IntN; f.Println(p(33))",
    "method-value": b"s:=r.NewPCG(42,1024); a:=r.New(s); v:=a.IntN; f.Println(v(100))",
    "source-mutation": b"s:=r.NewPCG(42,1024); a:=r.New(s); s.Seed(7,8); f.Println(a.IntN(100))",
    "nonpositive-bound": b"f.Println(r.IntN(0))",
    "unproved-bound": b"f.Println(r.IntN(r.IntN(10)))",
    "control-flow": b"if r.IntN(2)==0 { f.Println(r.Float64()) }",
}
NUM = rb"(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:e[+-][0-9]{2,3})?"
INT = rb"(?:[0-9]|[1-9][0-9])"

def observe_original(p):
    assert p.returncode==0 and not p.stderr and p.stdout.endswith(b"\n"),p
    lines=p.stdout[:-1].split(b"\n")
    assert len(lines)==5 and all(re.fullmatch(INT+rb","+INT,lines[i]) for i in (0,3,4)),lines
    assert re.fullmatch(NUM,lines[1]) and re.fullmatch(NUM+rb","+NUM,lines[2]),lines
    unit=float(lines[1])
    assert math.isfinite(unit) and 0<=unit<1 and math.ldexp(unit,53).is_integer(),lines
    # The rounded binary64 multiplication followed by the addition
    # can produce 10 even though the underlying draw is strictly <1.
    assert all(5.0<=float(x)<=10.0 for x in lines[2].split(b",")),lines
    assert lines[3]==lines[4],lines
    return b"\n".join(lines[:3]), b"\n".join(lines[3:])+b"\n"

def is_stock_refusal(p,out,filename):
    assert p.returncode==2 and not os.path.lexists(out),p
    row=json.loads(p.stderr)
    assert (row["code"],row["path"],row["detail"])==(
        "unsupported",filename,"unsupported import math/rand/v2"),row
    return row

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-random-numbers.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    filename="random-numbers.go"
    original=(repo/"examples"/"random-numbers"/filename).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    ledger=dict(source=SHA,blob=BLOB,upstream=PIN,global_draw_repeats=REPEATS,
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(),results={},refusals={})
    with tempfile.TemporaryDirectory(prefix="closed-random-") as tmp:
        root=Path(tmp)
        tools=root/"tools"
        tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(case,name,code):
            dest=root/case
            src=dest/"go"
            src.mkdir(parents=True)
            (src/"go.mod").write_text("module example.invalid/randomnumbers\n\ngo 1.26.3\n")
            (src/name).write_bytes(code)
            ref=dest/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            gen=dest/"rust"
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return dest,src,ref,gen,cmd

        seeded=None
        for case,name,code in (("original",filename,original),("shared-pcg","main.go",fixed_case()),
                               ("constant-zero","main.go",ZERO)):
            dest,src,ref,gen,cmd=stage(case,name,code)
            run(cmd,env,dest)
            file,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"]==hashlib.sha256(code).hexdigest()
            meta=json.loads((gen/"go2rust-random-profile.json").read_bytes())
            seeded_pcg=case!="constant-zero"
            global_draws=case!="shared-pcg"
            assert meta["seeded_pcg"]==seeded_pcg and ("global" in meta)==global_draws,meta
            runtime=(gen/"src"/"go_random.rs").read_bytes()
            assert (b'File::open("/dev/urandom")' in runtime)==global_draws
            source=(gen/file["rust"]).read_bytes()
            assert source.count(b"Pcg::new(")==(2 if seeded_pcg else 0) and b"append_go_shortest_f64(" in source
            if case=="constant-zero":
                assert source.count(b"f64::from_bits(0x0000000000000000u64)")==2
                assert b"f64::from_bits(0x8000000000000000u64)" not in source
            result_dir=out/case
            result_dir.mkdir()
            (result_dir/"source.go.in").write_bytes(code)
            fixed=None
            counts={}
            def observe(label,exe):
                nonlocal fixed,seeded
                seen=set()
                for k in range(REPEATS if case=="original" else 1):
                    p=run((exe,),{},dest)
                    assert p.returncode==0 and not p.stderr,p
                    if case=="original":
                        live,stable=observe_original(p)
                        if seeded is None:
                            seeded=stable
                        assert stable==seeded,(label,stable,seeded)
                        seen.add(live)
                    elif case=="constant-zero":
                        assert p.stdout==WANT_ZERO,p
                    elif label=="go":
                        fixed=p.stdout
                        parts=fixed.splitlines()
                        assert len(parts)==2+ROWS and parts[0].startswith(b"raw\xff\0:0,")
                        first=parts[0][len(b"raw\xff\0:"):].replace(b",",b" ").replace(b";",b" ")
                        assert first==parts[1],parts[:2]
                    else:
                        assert p.stdout==fixed,p
                    (result_dir/f"{label}-{k}.stdout").write_bytes(p.stdout)
                if case=="original":
                    assert len(seen)>1,(label,seen)
                    counts[label]=len(seen)
                else:
                    counts[label]=len(WANT_ZERO.splitlines()) if case=="constant-zero" else 2+ROWS
            observe("go",ref)
            shutil.rmtree(src)
            ref.unlink()
            for abi in ("debug","release"):
                extra=("--release",) if abi=="release" else ()
                run(("cargo","build","--locked","--offline","--quiet",*extra),nat,gen)
                observe(abi,gen/"target"/abi/"go2rust-output")
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,result_dir/"rust")
            ledger["results"][case]=counts
        for case,body in DENY.items():
            code=b'package main\nimport(f "fmt"; r "math/rand/v2")\nfunc main(){'+body+b"}\n"
            dest,src,_,gen,cmd=stage(case,"main.go",code)
            ledger["refusals"][case]=is_stock_refusal(run(cmd,env,dest,False),gen,"main.go")
    (out/"receipt.json").write_text(json.dumps(ledger,sort_keys=True,indent=2)+"\n")
    print("PASS: unchanged default Random Numbers, global range/variation, exact seeded outputs/shared PCG and signed-zero control, six atomic refusals.")

if __name__=="__main__":
    main()
