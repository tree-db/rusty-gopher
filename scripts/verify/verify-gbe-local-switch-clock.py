#!/usr/bin/env python3
"""Qualify only the Switch clock seam, not the whole lesson."""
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

EPOCH=runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run,PIN=(EPOCH[k] for k in ("run","PIN"))
BLOB="42f8eed284f7cb35d70e617428b855914eb4828a"
SHA="b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41"
CASES=(None,"","UTC","Etc/UTC","Pacific/Honolulu","Asia/Kathmandu","America/New_York","Europe/Berlin")
SOURCE=br'''package main

import ("fmt"; clock "time")

func main() {
    t := clock.Now()
    fmt.Println(int(t.Weekday()))
    fmt.Println(t.Hour())
    switch t.Weekday() {
    case clock.Saturday, clock.Sunday:
        fmt.Println("weekend")
    default:
        fmt.Println("weekday")
    }
    switch {
    case t.Hour() < 12:
        fmt.Println("morning")
    default:
        fmt.Println("afternoon")
    }
    switch clock.Now().Weekday() {
    case clock.Saturday, clock.Sunday:
        fmt.Println("weekend")
    default:
        fmt.Println("weekday")
    }
}
'''
REFERENCE=br'''package main
import ("fmt"; "time")
func main(){
    now:=time.Now()
    fmt.Printf("%d %d\n",int(now.Weekday()),now.Hour())
}
'''


def once(code,old,new):
    assert code.count(old)==1,old
    return code.replace(old,new)


def negative_sources():
    return {name:once(SOURCE,a,b) for name,(a,b) in {
        "escaped-time": (b"fmt.Println(t.Hour())",b"alias := t\n    fmt.Println(alias.Hour())"),
        "escaped-method": (b"fmt.Println(t.Hour())",b"hour := t.Hour\n    fmt.Println(hour())"),
        "rebound-time": (b"fmt.Println(t.Hour())",b"t = clock.Now()\n    fmt.Println(t.Hour())"),
        "visible-nominal-weekday": (b"fmt.Println(int(t.Weekday()))",b"fmt.Println(t.Weekday())"),
        "unsupported-projection": (b"fmt.Println(t.Hour())",b"fmt.Println(t.Location())"),
        "weekday-outside-tag": (b"fmt.Println(int(t.Weekday()))",b"fmt.Println(t.Weekday() == clock.Monday)"),
        "effectful-hour-sibling": (b"fmt.Println(t.Hour())",b"fmt.Println(t.Hour(), 1)"),
        "nonconstant-threshold": (b"t.Hour() < 12",b"t.Hour() < func() int { return 12 }()"),
    }.items()}


def pair(s,sep):
    a,b=s.split(sep)
    assert re.fullmatch(rb"[0-6]",a),a
    assert re.fullmatch(rb"(0|[1-9][0-9]?)",b),b
    i,j=int(a),int(b)
    assert 0<=j<24,j
    return i,j


def wday(w):
    return b"weekend" if w in (0,6) else b"weekday"


def validate(p,limits):
    assert p.returncode==0 and not p.stderr,p
    lines=p.stdout.rstrip(b"\n").split(b"\n")
    assert len(lines)==5 and p.stdout==b"\n".join(lines)+b"\n",p
    weekday,hour=pair(b" ".join(lines[:2]),b" ")
    assert (weekday,hour) in limits,(p,limits)
    assert lines[2]==wday(weekday) and lines[3]==(b"morning" if hour<12 else b"afternoon"),p
    # Final direct Now is a fresh sample, not the earlier retained stamp.
    assert lines[4] in {wday(x[0]) for x in limits},(p,limits)
    return [weekday,hour]


def cmd(exe,env,cwd):
    return subprocess.run((exe,),env=env,cwd=cwd,capture_output=True,timeout=10)


def bracket(exe,reference,env,cwd):
    start=time.monotonic_ns()
    a=cmd(reference,env,cwd)
    p=cmd(exe,env,cwd)
    b=cmd(reference,env,cwd)
    elapsed=time.monotonic_ns()-start
    # The permitted system zones cannot transition twice in this interval;
    # don't call a delayed or externally stepped clock an equivalence proof.
    assert elapsed<3_000_000_000,elapsed
    def get(r):
        assert r.returncode==0 and not r.stderr and r.stdout.count(b"\n")==1,r
        return pair(r.stdout[:-1],b" ")
    limits=[get(a),get(b)]
    return p,validate(p,limits),limits,elapsed


def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-local-switch-clock.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples"/"switch"/"switch.go").read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    # The upstream lesson is provenance only; other Switch work is separate.
    for segment in (b"switch time.Now().Weekday()",b"time.Saturday, time.Sunday",b"t := time.Now()",b"t.Hour() < 12"):
        assert segment in original,segment
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    ledger=dict(upstream=PIN,upstream_blob=BLOB,upstream_sha256=SHA,whole_upstream_pass=False,
                fixture_sha256=hashlib.sha256(SOURCE).hexdigest(),
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(),
                observed={},runtime_refusals={},source_refusals={},units={})
    with tempfile.TemporaryDirectory(prefix="closed-switch-local-clock-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                    CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,code):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            (src/"go.mod").write_text("module example.invalid/switchclock\n\ngo 1.26.3\n")
            (src/"clock.go").write_bytes(code)
            gen=d/"rust";ref=d/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            args=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,args
        d,src,gen,go,args=stage("clock",SOURCE)
        _,oracle_src,_,oracle,_=stage("oracle",REFERENCE)
        run(args,env,d)
        entry,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
        assert entry["sha256"]==hashlib.sha256(SOURCE).hexdigest(),entry
        assert (gen/"go2rust-local-clock-profile.json").is_file()
        g=(gen/entry["rust"]).read_bytes()
        assert b"::Stamp::now()" in g and b".weekday()" in g and b".hour()" in g,g

        def zone_env(zone):
            e={"PATH":str(tools)}
            if zone is not None:e["TZ"]=zone
            return e

        def audit(exe,mode):
            for zone in CASES:
                label="unset" if zone is None else (zone.replace("/","-") or "empty")
                p,observed,limits,elapsed=bracket(exe,oracle,zone_env(zone),d)
                key=f"{mode}-{label}"
                (out/f"{key}.stdout").write_bytes(p.stdout)
                ledger["observed"][key]=dict(pair=observed,go_bracket=limits,elapsed_ns=elapsed)

        audit(go,"go")
        shutil.rmtree(src);go.unlink();shutil.rmtree(oracle_src)
        for mode in ("debug","release"):
            extra=("--release",) if mode=="release" else ()
            run(("cargo","build","--offline","--locked","--quiet",*extra),native,gen)
            exe=gen/"target"/mode/"go2rust-output"
            audit(exe,mode)
            for name,synthetic,want in (
                ("posix",{"TZ":"JST-9"},"TZ is not UTC or an approved named system zone"),
                ("unknown",{"TZ":"America/Chicago"},"TZ is not UTC or an approved named system zone"),
                ("traversal",{"TZ":"../localtime"},"TZ is not UTC or an approved named system zone"),
                ("absolute",{"TZ":"/etc/localtime"},"TZ is not UTC or an approved named system zone"),
                ("tzdir",{"TZ":"UTC","TZDIR":str(d)},"TZDIR and ZONEINFO overrides are outside this profile"),
                ("zoneinfo",{"TZ":"UTC","ZONEINFO":str(d)},"TZDIR and ZONEINFO overrides are outside this profile"),
            ):
                p=cmd(exe,{"PATH":str(tools),**synthetic},d)
                assert (p.returncode,p.stdout,p.stderr)==(
                    2,b"",f"unsupported local clock profile: {want}\n".encode()),p
                key=f"{mode}-{name}"
                (out/f"{key}.stderr").write_bytes(p.stderr)
                ledger["runtime_refusals"][key]=p.stderr.decode().rstrip()
            units=run(("cargo","test","--offline","--locked",*extra,"go_local_switch_clock::tests::"),native,gen)
            assert b"3 passed; 0 failed" in units.stdout,units
            (out/f"{mode}-tzif-units.stdout").write_bytes(units.stdout)
            ledger["units"][mode]=3
            shutil.rmtree(gen/"target")

        shutil.copytree(gen,out/"rust")
        (out/"source.go.in").write_bytes(SOURCE)
        (out/"go-oracle.go.in").write_bytes(REFERENCE)
        for label,code in negative_sources().items():
            d,_,gen,_,args=stage(label,code)
            p=run(args,env,d,check=False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diagnostic=json.loads(p.stderr)
            assert (diagnostic["code"],diagnostic["path"],diagnostic["detail"])==(
                "unsupported","clock.go","unsupported import time"),diagnostic
            ledger["source_refusals"][label]=diagnostic
            shutil.rmtree(d)
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: stock local hour/weekday clock seam only, real Go-bracketed TZif scopes.")
if __name__=="__main__":
    main()
