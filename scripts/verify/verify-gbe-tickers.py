#!/usr/bin/env python3
"""Replay the unchanged modern Tickers lesson with real clocks and Stop."""
import calendar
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
SOURCE="tickers.go"
BLOB="d9615d3170ee88f83b2910d443e138c9247bd2eb"
SHA="9dfd404595ed484a3f4e19ec9ab712d2d3451d2555f75197c94296af234d532f"
ROW=re.compile(rb"(\d{4})-(\d\d)-(\d\d) (\d\d):(\d\d):(\d\d)(?:\.(\d{1,9}))? ([+-])(\d\d)(\d\d) ([A-Za-z0-9+-]+) m=\+(\d+)\.(\d{9})")
REFERENCE=br'''package main
import ("fmt"; "os"; "strconv"; "time")
func main(){
    for _, x:=range os.Args[1:]{
        n,e:=strconv.ParseInt(x,10,64)
        if e!=nil {panic(e)}
        fmt.Println(time.Unix(0,n).In(time.Local).Format("2006-01-02 15:04:05.999999999 -0700 MST"))
    }
}
'''
UNIT_TESTS=("deadlines_coalesce_and_stop_revokes_unaccepted_tick","done_send_waits_for_real_receiver",
            "clock_text_uses_full_local_zone_and_monotonic_fraction",
            "wide_sample_is_retried_and_midpoint_recovers_the_deadline",
            "clock_correlation_refuses_bounded_starvation")


def once(source,a,b):
    assert source.count(a)==1,a
    return source.replace(a,b)


def heldout(source):
    code=source
    for a,b in (
        (b'"time"',b'tm "time"'),
        (b'time.NewTicker(500 * time.Millisecond)',b'tm.NewTicker(30 * tm.Millisecond)'),
        (b'time.Sleep(1600 * time.Millisecond)',b'tm.Sleep(230 * tm.Millisecond)'),
        (b'fmt.Println("Tick at", t)',br'fmt.Println("raw\xff tick", t)'+b'\n\t\t\t\ttm.Sleep(67 * tm.Millisecond)'),
        (b'done <- true',b'done <- false'),
        (b'fmt.Println("Ticker stopped")',b'fmt.Println("renamed stopped")'),
    ):
        code=once(code,a,b)
    return code


def stop_early(source):
    return once(once(source,b'time.Sleep(1600 * time.Millisecond)',b'time.Sleep(10 * time.Millisecond)'),
                b'ticker.Stop()',b'ticker.Stop()\n\ttime.Sleep(600 * time.Millisecond)')


def negatives(source):
    return {key:once(source,a,b) for key,(a,b) in {
        "buffered-done":(b"make(chan bool)",b"make(chan bool, 1)"),
        "discard-stamp":(b'fmt.Println("Tick at", t)',b'fmt.Println("Tick at", t.UTC())'),
        "reset-not-stop":(b"ticker.Stop()",b"ticker.Reset(time.Second)"),
        "nonpositive":(b"time.NewTicker(500 * time.Millisecond)",b"time.NewTicker(0)"),
        "close-not-handshake":(b"done <- true",b"close(done)"),
        "alternate-select":(b"case <-done:\n\t\t\t\treturn",b"default:\n\t\t\t\treturn"),
        "ticker-alias":(b"ticker.Stop()",b"alias := ticker\n\talias.Stop()"),
        "observer-effect":(b'fmt.Println("Tick at", t)',b'fmt.Println("Tick at", t)\n\t\t\t\tfmt.Println("extra")'),
    }.items()}


def env_for(tools,zone,legacy=None):
    e={"PATH":str(tools)}
    if zone is not None:e["TZ"]=zone
    if legacy is not None:e["GODEBUG"]=legacy
    return e


def timed(exe,e,cwd):
    wall_start=time.time_ns()
    start=time.monotonic_ns()
    p=subprocess.run((exe,),env=e,cwd=cwd,capture_output=True,timeout=12)
    elapsed=time.monotonic_ns()-start
    return p,wall_start,time.time_ns(),elapsed


def validate(p,wall_start,wall_end,elapsed,period,total,linger,label,ending,zone,oracle,tools,cwd,native,
             require_skip=False, early=False):
    assert p.returncode==0 and not p.stderr,p
    assert elapsed>=total+linger and wall_end>=wall_start,(elapsed,total,linger,wall_start,wall_end)
    lines=p.stdout[:-1].split(b"\n")
    assert p.stdout.endswith(b"\n") and lines[-1]==ending,p
    times=[]; phases=[]; texts=[]
    for line in lines[:-1]:
        lead=label+b" "
        assert line.startswith(lead),line
        s=line[len(lead):]
        m=ROW.fullmatch(s)
        assert m is not None,s
        y,mo,d,h,mi,sec=[int(x) for x in m.groups()[:6]]
        fraction=m[7] or b"0"
        offset=(int(m[9])*60+int(m[10]))*60
        if m[8]==b"-":offset=-offset
        unix=(calendar.timegm((y,mo,d,h,mi,sec,0,0,0))-offset)*1_000_000_000+int(fraction.ljust(9,b"0"))
        mono=int(m[12])*1_000_000_000+int(m[13])
        # Absolute wall time is taken live. Allow small two-clock sample
        # error without accepting a fabricated phase or wrong date.
        assert wall_start+period-2_000_000<=unix<=wall_end+2_000_000,(line,wall_start,wall_end)
        assert period-2_000_000<=mono<=elapsed-linger+2_000_000,(line,elapsed,linger)
        texts.append(s.rsplit(b" m=+",1)[0]); times.append(unix); phases.append(mono)
    if early:
        # The external interval covers the whole child. If total < period +
        # the mandatory post-Stop linger, Stop necessarily preceded the first
        # deadline even under scheduler variance.
        assert elapsed<period+linger,(elapsed,period,linger)
        assert not times,p
    gaps=[b-a for a,b in zip(phases,phases[1:])]
    assert all(x>0 for x in gaps) and len(times)<=1+elapsed//period,(phases,gaps,elapsed,period)
    if native:
        assert all(x%period==0 for x in gaps),gaps
    if times:
        reference=subprocess.run((oracle,*(str(n) for n in times)),env=env_for(tools,zone),cwd=cwd,
                                 capture_output=True,timeout=10)
        assert reference.returncode==0 and not reference.stderr,reference
        assert reference.stdout==b"\n".join(texts)+b"\n",(reference,texts)
    enough=bool(times) and (not require_skip or any(x>=3*period//2 for x in gaps))
    return dict(wall_bracket=[wall_start,wall_end],elapsed_ns=elapsed,ticks=len(times),phases=phases),early or enough


def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-tickers.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples"/"tickers"/SOURCE).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    stock={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    stock.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
                 GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),stock,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():assert run(("git","rev-parse","HEAD"),stock,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),stock,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),stock,repo).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    receipt=dict(upstream=PIN,blob=BLOB,sha256=SHA,compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(),
                 results={},negatives={},units={},mutants={},legacy={})
    with tempfile.TemporaryDirectory(prefix="closed-native-tickers-") as tmp:
        root=Path(tmp);tools=root/"tools";tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                    CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings",
                    RUST_TEST_THREADS="1")

        def stage(label,code,language="1.26.3"):
            d=root/label; src=d/"go";src.mkdir(parents=True)
            (src/"go.mod").write_text(f"module example.invalid/periodictickers\n\ngo {language}\n")
            (src/SOURCE).write_bytes(code)
            gen=d/"rust";ref=d/"go-reference"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),stock,src)
            args=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,args

        _,oraclesrc,_,oracle,_=stage("clock-oracle",REFERENCE)
        shutil.rmtree(oraclesrc)
        def replay(exe,mode,label,settings,zones,cwd):
            for zone in zones:
                name=zone.replace("/","-") if zone is not None else "unset"
                key=f"{label}-{mode}-{name}"
                trials=[]
                for i in range(2):
                    p,a,b,elapsed=timed(exe,env_for(tools,zone),cwd)
                    row,ok=validate(p,a,b,elapsed,*settings,zone,oracle,tools,cwd,mode!="go",label=="slow",label=="early")
                    trials.append(row)
                    (out/f"{key}-{i+1}.stdout").write_bytes(p.stdout)
                    (out/f"{key}-{i+1}.stderr").write_bytes(p.stderr)
                    if ok:break
                assert ok,("insufficient scheduling progress/observable coalescing in this qualification runner",key,trials)
                receipt["results"][key]=trials

        for label,code,settings,zones in (
            ("original",original,(500_000_000,1_600_000_000,0,b"Tick at",b"Ticker stopped"),(None,)),
            ("slow",heldout(original),(30_000_000,230_000_000,0,b"raw\xff tick",b"renamed stopped"),
             ("UTC","Asia/Kathmandu","America/New_York")),
            ("early",stop_early(original),(500_000_000,10_000_000,600_000_000,b"Tick at",b"Ticker stopped"),("Pacific/Honolulu",)),
        ):
            d,src,gen,go,args=stage(label,code)
            run(args,stock,d)
            entry,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert entry["sha256"]==hashlib.sha256(code).hexdigest(),entry
            assert (gen/"go2rust-native-ticker-profile.json").is_file()
            assert (gen/"go2rust-local-clock-profile.json").is_file()
            module=(gen/entry["rust"]).read_bytes()
            assert module.index(b".stop()")<module.index(b".send_done("),module
            replay(go,"go",label,settings,zones,d)
            shutil.rmtree(src);go.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),native,gen)
                exe=gen/"target"/mode/"go2rust-output"
                replay(exe,mode,label,settings,zones,d)
                if label=="original":
                    for legacy in ("asynctimerchan=1","asynctimerchan=2"):
                        p=subprocess.run((exe,),env=env_for(tools,"UTC",legacy),cwd=d,capture_output=True,timeout=10)
                        assert (p.returncode,p.stdout,p.stderr)==(2,b"",
                            b"unsupported legacy Go timer mode; this executable implements synchronous Go 1.26.3 timers only\n"),p
                        key=f"{mode}-{legacy}"
                        (out/f"legacy-{key}.stderr").write_bytes(p.stderr)
                        receipt["legacy"][key]=2
                    units=run(("cargo","test","--offline","--locked",*extra,"go_native_ticker::tests::"),native,gen)
                    assert b"5 passed; 0 failed" in units.stdout,units
                    for unit in UNIT_TESTS:
                        assert ("test go_native_ticker::tests::"+unit+" ... ok").encode() in units.stdout,units
                    (out/f"{mode}-ticker-units.stdout").write_bytes(units.stdout)
                    receipt["units"][mode]=list(UNIT_TESTS)
                shutil.rmtree(gen/"target")
            (out/f"{label}-source.go.in").write_bytes(code)
            shutil.copytree(gen,out/f"{label}-rust")
            if label=="original":
                # Only mutate disposable emitted Rust after archiving the real crate.
                changed=gen/"src/go_native_ticker.rs"
                pristine=changed.read_bytes()
                cases=(
                    ("ignored-stop",b"fn stop(&mut self) { self.next=None; }",
                     b"fn stop(&mut self) { }",UNIT_TESTS[0]),
                    ("queue-missed-deadlines",
                     b'self.next=now.checked_add(Duration::from_nanos(u64::try_from(until).expect("proved ticker period")));',
                     b"self.next=scheduled.checked_add(period);",UNIT_TESTS[0]),
                    ("buffered-done",b'''while !state.acknowledged{
            state=self.changed.wait(state).expect("done handoff");
        }''',
                     b"drop(state);",UNIT_TESTS[1]),
                    ("unbracketed-endpoint",b"let at=self.before.checked_add(width/2)?;",
                     b"let at=self.after;",UNIT_TESTS[3]),
                    ("accept-preempted-sample",b"if width>MAX_BRACKET || self.before<deadline{return None;}",
                     b"if self.before<deadline{return None;}",UNIT_TESTS[3]),
                )
                try:
                    for name,old,new,unit in cases:
                        changed.write_bytes(once(pristine,old,new))
                        test="go_native_ticker::tests::"+unit
                        p=run(("cargo","test","--offline","--locked",test),native,gen,check=False)
                        assert p.returncode==101 and ("test "+test+" ... FAILED").encode() in p.stdout,p
                        assert b"0 passed; 1 failed" in p.stdout,p
                        (out/f"mutant-{name}.stdout").write_bytes(p.stdout)
                        (out/f"mutant-{name}.stderr").write_bytes(p.stderr)
                        receipt["mutants"][name]=test
                finally:
                    changed.write_bytes(pristine)
            shutil.rmtree(d)

        d,_,gen,_,args=stage("old-module",original,"1.22")
        p=run(args,stock,d,check=False)
        assert p.returncode==2 and not os.path.lexists(gen),p
        diag=json.loads(p.stderr)
        assert (diag["code"],diag["path"],diag["detail"])==(
            "unsupported",SOURCE,
            "modern timer demos require stock Go 1.26.3, module Go >=1.23, no legacy timer default, and empty effective GOFLAGS and GOEXPERIMENT"),diag
        receipt["negatives"]["old-module"]=diag
        shutil.rmtree(d)

        for label,code in negatives(original).items():
            d,_,gen,_,args=stage(label,code)
            p=run(args,stock,d,check=False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diagnostic=json.loads(p.stderr)
            assert (diagnostic["code"],diagnostic["path"],diagnostic["detail"])==(
                "unsupported",SOURCE,"bounded channel proof: only stock fmt is admitted"),diagnostic
            receipt["negatives"][label]=diagnostic
            shutil.rmtree(d)
    (out/"clock-oracle.go.in").write_bytes(REFERENCE)
    (out/"receipt.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged modern Tickers; scoped real cadence, Stop and done handoff.")
if __name__=="__main__":
    main()
