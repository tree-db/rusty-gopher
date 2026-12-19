#!/usr/bin/env python3
"""Qualify the unchanged Time Formatting/Parsing lesson in the UTC profile."""
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile
import time

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, PIN = (EPOCH[k] for k in ("run","PIN"))
SHA = "d9b94429f2969fe69e5b13a4139a84e966c1ac541ef096cd7d2708a6a301b4e4"
BLOB = "e1fb95edf378165f547f95185d8b8fd9bfcd4f50"
B = 1_000_000_000
ZERO = dt.datetime(1970,1,1)
WEEK = "Mon Tue Wed Thu Fri Sat Sun".split()
MONTH = "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split()
PARSE_ERROR = b'parsing time "8:41PM" as "Mon Jan _2 15:04:05 2006": cannot parse "8:41PM" as "Mon"'
FRAC = re.compile(rb"^(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.([0-9]{1,6}))?\+00:00$")
FIXED = br"""package main
import(t "time"; f "fmt")
func main(){
    p:=f.Println
    iso:=(t.RFC3339)
    year0, ok:=t.Parse(iso, ("0000-02-29T23:59:58Z"))
    p(year0)
    p(year0.Year())
    p(year0.Format(iso))
    p(ok)
    a:=t.Date(2000,2,9,0,4,5,123450999,t.UTC)
    b:=t.Date(2000,2,9,12,4,5,999,t.UTC)
    p(a.Format("3:04PM"))
    p(b.Format("3:04PM"))
    p(a.Format("Mon Jan _2 15:04:05 2006"))
    decimal:="2006-01-02T15:04:05.999999-07:00"
    raw:=a.Format(decimal)
    same:=raw
    p(raw)
    p(same)
    p(b.Format(decimal))
    f.Printf("%d-%02d-%02dT%02d:%02d:%02d-00:00\n",a.Year(),a.Month(),a.Day(),a.Hour(),a.Minute(),a.Second())
    p("literal:\xff\x00")
    zero, failed:=t.Parse(iso,"bad\x00\xff")
    p(zero)
    p(failed)
}
"""
FIXED_PREFIX = [
    b"0000-02-29 23:59:58 +0000 UTC", b"0", b"0000-02-29T23:59:58Z", b"<nil>",
    b"12:04AM",b"12:04PM",b"Wed Feb  9 00:04:05 2000",
    b"2000-02-09T00:04:05.12345+00:00",b"2000-02-09T00:04:05.12345+00:00",
    b"2000-02-09T12:04:05+00:00",b"2000-02-09T00:04:05-00:00",
    b"literal:\xff\0",b"0001-01-01 00:00:00 +0000 UTC",
]
DENY = {
    "non-utc-parse":br"""a, _:=time.Parse(time.RFC3339,"2012-11-01T22:08:41+05:30"); fmt.Println(a)""",
    "runtime-parse":br"""n:=time.Now(); text:=n.Format(time.RFC3339); a, _:=time.Parse(time.RFC3339,text); fmt.Println(a)""",
    "runtime-format":br"""n:=time.Now(); text:=n.Format(time.RFC3339); fmt.Println(n.Format(text))""",
    "non-scoped-layout":br"""n:=time.Now(); fmt.Println(n.Format(time.RFC822))""",
    "error-escape":br"""_, err:=time.Parse("3 04 PM","bad"); fmt.Println(err.Error())""",
    "year-zero-add":br"""a, _:=time.Parse("3 04 PM","8 41 PM"); fmt.Println(a.Add(0))""",
    "other-printf-format":br"""n:=time.Now(); fmt.Printf("%v\n",n.Year())""",
}

def observe_original(p, low, high):
    assert p.returncode==0 and not p.stderr and p.stdout.endswith(b"\n"),p
    row=p.stdout[:-1].split(b"\n")
    assert len(row)==8,row
    m=FRAC.fullmatch(row[4])
    assert m,row[4]
    y,mo,d,h,minute,sec=(int(x) for x in m.groups()[:6])
    w=dt.datetime(y,mo,d,h,minute,sec)
    delta=w-ZERO
    micros=int((m[7] or b"").ljust(6,b"0"))
    shown=(delta.days*86400+delta.seconds)*B+micros*1000
    assert low<=shown+999 and shown<=high,(low,shown,high,row)
    iso=f"{y:04}-{mo:02}-{d:02}T{h:02}:{minute:02}:{sec:02}"
    frac=iso+(f".{micros:06}".rstrip("0") if micros else "")+"+00:00"
    assert row == [
        (iso+"Z").encode(),
        b"2012-11-01 22:08:41 +0000 UTC",
        f"{h%12 or 12}:{minute:02}{'AM' if h<12 else 'PM'}".encode(),
        f"{WEEK[w.weekday()]} {MONTH[mo-1]} {d:2} {h:02}:{minute:02}:{sec:02} {y:04}".encode(),
        frac.encode(),
        b"0000-01-01 20:41:00 +0000 UTC",
        f"{y}-{mo:02}-{d:02}T{h:02}:{minute:02}:{sec:02}-00:00".encode(),
        PARSE_ERROR,
    ],row
    return dict(low_ns=low,high_ns=high,observed_microsecond_floor_ns=shown)

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-utc-time-layouts.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    filename="time-formatting-parsing.go"
    original=(repo/"examples"/"time-formatting-parsing"/filename).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    env={k: os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    ledger=dict(source=SHA,blob=BLOB,upstream=PIN,reference_tz="UTC",live={},refusals={},
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())
    with tempfile.TemporaryDirectory(prefix="closed-utc-time-layouts-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        cases={"original":original,"layout-boundaries":FIXED}
        cases.update({name: b'package main\nimport("fmt";"time")\nfunc main(){'+body+b"}\n" for name,body in DENY.items()})
        for case,code in cases.items():
            d=root/case; src=d/"go"; gen=d/"rust"; ref=d/"reference"; src.mkdir(parents=True)
            (src/"go.mod").write_text("module example.invalid/utclayouts\n\ngo 1.26.3\n")
            name=filename if case=="original" else "main.go"
            (src/name).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none")
            def refuse(dest,flags,reason):
                q=run((*cmd,*flags,"--out",dest),env,d,False)
                assert q.returncode==2 and not os.path.lexists(dest),q
                diag=json.loads(q.stderr)
                assert (diag["code"],diag["path"],diag["detail"])==("unsupported",name,reason),diag
                return diag
            if case in DENY:
                ledger["refusals"][case]=refuse(gen,("--utc-clock",),"unsupported import time")
                continue
            if case=="original":
                default = d/"default"
                run((*cmd,"--out",default),env,d)
                assert (default/"go2rust-ambient-epoch-profile.json").is_file()
            run((*cmd,"--utc-clock","--out",gen),env,d)
            file,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"]==hashlib.sha256(code).hexdigest()
            rust_src=(gen/file["rust"]).read_bytes()
            assert rust_src.count(b"Stamp::now(")==int(case=="original")
            assert rust_src.count(b"Stamp::from_parse_utc(")==2 and b".layout_frac_utc(" in rust_src
            meta=json.loads((gen/"go2rust-utc-clock-profile.json").read_bytes())
            assert {"time/format_rfc3339.go","time/zoneinfo.go"} <= meta["go_source_sha256"].keys()
            dest=out/case; dest.mkdir(); (dest/"source.go.in").write_bytes(code)
            fixed=None
            def observe(label,exe,child_env):
                nonlocal fixed
                low=time.time_ns()
                p=run((exe,),child_env,d,False)
                high=time.time_ns()
                assert p.returncode==0 and not p.stderr,p
                if case=="original":
                    ledger["live"][label]=observe_original(p,low,high)
                elif label=="go":
                    lines=p.stdout.split(b"\n")
                    assert lines[:-2]==FIXED_PREFIX and lines[-2].startswith(b'parsing time "bad') and lines[-1]==b"",lines
                    fixed=p.stdout
                else:
                    assert p.stdout==fixed,p
                (dest/f"{label}.stdout").write_bytes(p.stdout)
                (dest/f"{label}.stderr").write_bytes(p.stderr)
            observe("go",ref,{"TZ":"UTC"})
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                # Deliberately different TZ selection confirms that the
                # generated program does not use the machine's local zone.
                observe(mode,gen/"target"/mode/"go2rust-output",{"TZ":"Pacific/Honolulu"})
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: all eight original UTC layout rows, exact boundary transcript and seven atomic refusals.")

if __name__=="__main__":
    main()
