#!/usr/bin/env python3
"""Qualify the unchanged Time lesson within the closed UTC clock profile."""
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import struct
import sys
import tempfile
import time

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, fmt_ns, MONO, PIN = (EPOCH[k] for k in ("run", "fmt_ns", "MONO", "PIN"))
SHA = "2b7d1abe239fcf0c27e1a6ed890b45f02f4d28fad3756d68d377954216a408d8"
BLOB = "db96527f4f40959cdd2025c28e4807712ba37e49"
B = 1_000_000_000
MIN, MAX = -(1 << 63), (1 << 63) - 1
ZERO = dt.datetime(1970, 1, 1)
THEN = dt.datetime(2009, 11, 17, 20, 34, 58)
THEN_NS = ((THEN - ZERO).days * 86_400 + (THEN - ZERO).seconds) * B + 651387237
DATE_RAW = re.compile(rb"^(\d{4})-(\d\d)-(\d\d) (\d\d):(\d\d):(\d\d)(?:\.(\d{1,9}))? \+0000 UTC$")
STATIC_LINES = [b"2009",b"November",b"17",b"20",b"34",b"58",b"651387237",b"UTC",b"Tuesday"]
FIXED = br"""package main
import( t "time"; f "fmt" )
func main(){
    p:=f.Println
    lo:=t.Date(1700,t.March,1,0,0,0,0,t.UTC)
    hi:=t.Date(2300,3,1,0,0,0,0,t.UTC)
    max:=hi.Sub(lo)
    min:=lo.Sub(hi)
    wrap:=-min
    p(max)
    p(min)
    p(wrap)
    p(max.Nanoseconds())
    p(min.Nanoseconds())
    p(wrap.Nanoseconds())
    p(min.Hours())
    p(min.Minutes())
    p(min.Seconds())
    p(max.Hours())
    p(max.Minutes())
    p(max.Seconds())
    p(lo.Add(max))
    p(hi.Add(min))
    d:=t.Duration(-1001)
    p(d)
    p(d.Seconds())
    leap:=t.Date(2000,t.February,29,23,59,59,900000000,t.UTC)
    step:=t.Duration(200000000)
    next:=leap.Add(step)
    p(leap)
    p(next)
    p(next.Weekday())
    p(next.Month())
    p(next.Location())
    p(next.After(leap))
    p(leap.Before(next))
    p(next.Equal(leap))
}
"""
# Test-only extension of a fresh generated runtime; never part of a production crate.
MONO_TEST = (Path(__file__).resolve().parents[2]/"oracle")/"utc-time"/"monotonic_stamp.rs"
MONO_TEST_NAME = "go_utc_epoch::utc_time_control::comparison_sub_use_both_monotonic_stamps_only"
DENY = {
    "mutable-alias": br"""package main
import("fmt";"time")
func main(){
    p := fmt.Println
    p = func(s ...any)(int,error){ return 0,nil }
    p(time.Now())
}
""",
    "non-utc-date": br"""package main
import("fmt";"time")
func main(){ fmt.Println(time.Date(2009,11,17,20,34,58,0,time.Local)) }
""",
    "invalid-gregorian-date": br"""package main
import("fmt";"time")
func main(){ fmt.Println(time.Date(2000,time.February,30,0,0,0,0,time.UTC)) }
""",
    "calendar-crossing-add": br"""package main
import("fmt";"time")
func main(){ t:=time.Date(1,1,1,0,0,0,0,time.UTC); fmt.Println(t.Add(-1)) }
""",
    "monotonic-add-outside-proof": br"""package main
import("fmt";"time")
func main(){ t:=time.Now(); fmt.Println(t.Add(0)) }
""",
}

def date_ns(line):
    m = DATE_RAW.fullmatch(line)
    assert m, line
    y, mo, d, h, minute, sec = (int(x) for x in m.groups()[:6])
    frac = int((m[7] or b"").ljust(9,b"0"))
    delta = dt.datetime(y,mo,d,h,minute,sec)-ZERO
    n = (delta.days*86_400+delta.seconds)*B+frac
    assert fmt_ns(n) == line, (n,line)
    return n


def duration_text(n):
    sign, n = ("-", -n) if n < 0 else ("",n)
    if n == 0:
        return b"0s"
    if n < 1000:
        return f"{sign}{n}ns".encode()
    if n < 1_000_000:
        den, unit, places = 1000, "µs", 3
    elif n < B:
        den, unit, places = 1_000_000, "ms", 6
    else:
        den, unit, places = B, "s", 9
    whole, sub = divmod(n,den)
    if den == B and whole >= 3600:
        hr, whole = divmod(whole,3600)
        sign += f"{hr}h"
        minute, whole = divmod(whole,60)
        sign += f"{minute}m"
    elif den == B and whole >= 60:
        minute, whole = divmod(whole,60)
        sign += f"{minute}m"
    fraction = f".{sub:0{places}d}".rstrip("0") if sub else ""
    return (sign + str(whole) + fraction + unit).encode()


def duration_float(d, unit):
    # Go duration methods divide the signed integer first, towards zero.
    q = abs(d)//unit
    if d < 0:
        q = -q
    return float(q) + float(d-q*unit)/float(unit)


def observe_time(p, low, high, elapsed):
    assert p.returncode == 0 and not p.stderr, p
    r = p.stdout.splitlines()
    assert len(r) == 21, r
    m = MONO.fullmatch(r[0])
    assert m, r[0]
    ns = date_ns(m[1])
    mono = int(m[2])*B + int(m[3])
    assert low <= ns <= high and 0 <= mono <= elapsed, (low,ns,high,mono,elapsed)
    assert r[1] == fmt_ns(THEN_NS) and r[2:11] == STATIC_LINES, r
    assert r[11:14] == [str(v).lower().encode() for v in (THEN_NS<ns,THEN_NS>ns,THEN_NS==ns)]
    d = min(MAX,max(MIN,ns-THEN_NS))
    assert r[14] == duration_text(d) and r[18] == str(d).encode(), (d,r)
    for raw, unit in zip(r[15:18], (3600*B,60*B,B)):
        assert struct.pack(">d",float(raw)) == struct.pack(">d",duration_float(d,unit)), (d,raw,unit)
    neg = MIN if d == MIN else -d
    assert r[19] == fmt_ns(THEN_NS+d) and r[20] == fmt_ns(THEN_NS+neg), r[19:]
    return dict(low_ns=low,high_ns=high,observed_ns=ns,duration_ns=d,monotonic_ns=mono,process_elapsed_ns=elapsed)


def main():
    if not __debug__ or len(sys.argv) != 4:
        raise SystemExit("verify-gbe-utc-time.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler, repo = (Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out = Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original = (repo/"examples"/"time"/"time.go").read_bytes()
    assert hashlib.sha256(original).hexdigest() == SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest() == BLOB
    env = {k: os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip() == b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode() == PIN
    rust = Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = dict(source=SHA,blob=BLOB,upstream=PIN,reference_tz="UTC",live={},refusals={},
                  compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())
    monotonic_test = MONO_TEST.read_bytes()
    ledger["mechanism_controls"] = dict(monotonic_test_sha256=hashlib.sha256(monotonic_test).hexdigest())
    with tempfile.TemporaryDirectory(prefix="closed-utc-time-") as tmp:
        root = Path(tmp); tools = root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        for case,code in {"original":original,"signed-extrema":FIXED,**DENY}.items():
            d=root/case; src=d/"go"; gen=d/"rust"; ref=d/"reference"; src.mkdir(parents=True)
            (src/"go.mod").write_text("module example.invalid/utctime\n\ngo 1.26.3\n")
            filename="time.go" if case == "original" else "main.go"
            (src/filename).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none")
            def refuse(dest,flags,reason):
                q=run((*cmd,*flags,"--out",dest),env,d,False)
                assert q.returncode == 2 and not os.path.lexists(dest),q
                diag=json.loads(q.stderr)
                assert (diag["code"],diag["path"],diag["detail"]) == ("unsupported",filename,reason),diag
                return diag
            if case == "invalid-gregorian-date":
                # This restriction is ours: exact pinned Go accepts and normalizes it.
                go = run((ref,),{"TZ":"UTC"},d)
                assert not go.stderr and go.stdout == b"2000-03-01 00:00:00 +0000 UTC\n", go
                (out/"invalid-date.go.stdout").write_bytes(go.stdout)
                (out/"invalid-date.source.go.in").write_bytes(code)
            if case in DENY:
                ledger["refusals"][case]=refuse(gen,("--utc-clock",),"unsupported import time")
                continue
            if case == "original":
                default = d/"default"
                run((*cmd,"--out",default),env,d)
                assert (default/"go2rust-ambient-epoch-profile.json").is_file()
            run((*cmd,"--utc-clock","--out",gen),env,d)
            file,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"] == hashlib.sha256(code).hexdigest()
            source=(gen/file["rust"]).read_bytes()
            assert source.count(b"Stamp::now(") == int(case == "original") and b".add_wall(" in source
            assert b"duration_text(" in source and b"append_go_shortest_f64(" in source
            dest=out/case; dest.mkdir(); (dest/"source.go.in").write_bytes(code)
            fixed=None
            def observe(label,exe,child_env):
                nonlocal fixed
                start=time.monotonic_ns(); low=time.time_ns()
                p=run((exe,),child_env,d,False)
                high=time.time_ns(); elapsed=time.monotonic_ns()-start
                if case == "original":
                    ledger["live"][label]=observe_time(p,low,high,elapsed)
                elif label == "go":
                    assert p.returncode == 0 and not p.stderr, p
                    fixed=p.stdout
                    rows=fixed.splitlines()
                    assert rows[:6] == [
                        duration_text(MAX),duration_text(MIN),duration_text(MIN),
                        str(MAX).encode(), str(MIN).encode(), str(MIN).encode()]
                    assert rows[-6:] == [b"Wednesday",b"March",b"UTC",b"true",b"true",b"false"]
                else:
                    assert p.returncode == 0 and not p.stderr and p.stdout == fixed, p
                (dest/f"{label}.stdout").write_bytes(p.stdout)
                (dest/f"{label}.stderr").write_bytes(p.stderr)
            observe("go",ref,{"TZ":"UTC"})
            shutil.rmtree(src);ref.unlink()
            runtime=gen/"src"/"go_utc_epoch.rs"
            runtime_bytes=runtime.read_bytes()
            if case == "original":
                original_runtime=runtime_bytes
            else:
                assert runtime_bytes == original_runtime
                ledger["mechanism_controls"]["runtime_sha256"]=hashlib.sha256(runtime_bytes).hexdigest()
            for profile in ("debug","release"):
                extra=("--release",) if profile == "release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                observe(profile,gen/"target"/profile/"go2rust-output",{})
                if case == "signed-extrema":
                    runtime.write_bytes(runtime_bytes+b"\n"+monotonic_test)
                    try:
                        test=run(("cargo","test","--offline","--locked","--quiet",*extra,
                                  "--bin","go2rust-output",MONO_TEST_NAME,"--","--exact"),nat,gen)
                        assert re.search(rb"(?m)^test result: ok\. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out;",test.stdout),test
                        assert not test.stderr, test
                        (dest/f"monotonic-{profile}.stdout").write_bytes(test.stdout)
                        ledger["mechanism_controls"][profile]="pass"
                    finally:
                        runtime.write_bytes(runtime_bytes)
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: all 21 Time lines under each live UTC bracket; exact signed/extreme durations, isolated monotonic branch and five atomic refusals.")

if __name__=="__main__":
    main()
