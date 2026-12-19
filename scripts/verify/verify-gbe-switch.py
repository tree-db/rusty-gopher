#!/usr/bin/env python3
"""Qualify the complete unchanged Switch lesson against real UTC brackets."""
import datetime as dt
from hashlib import sha1, sha256
import io
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import zipfile
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

if not __debug__:
    raise SystemExit("verify-gbe-switch.py requires assertions enabled")

UPSTREAM="0383d41ee84bd75e07cd5603944af1613477f421"
BLOB="42f8eed284f7cb35d70e617428b855914eb4828a"
SHA="b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41"
STOCK_ZONES_SHA="8f55634d05f8bca1f7bc7c69c5933428c69357e0bdf565e5ba224e3f88ff12e8"
SYSTEM_ZONE_TREE=Path("/usr/share/zoneinfo")
SYSTEM_LOCALTIME=Path("/etc/localtime")
EXPLICIT_NAMES=("Etc/UTC","Pacific/Honolulu","Asia/Kathmandu","America/New_York","Europe/Berlin")
FILENAME="switch.go"
SECOND=1_000_000_000
MAX_BRACKET=3*SECOND
CLOCK_SKEW=100_000_000
ZONE_LIMIT=1<<20
UTC=dt.timezone.utc
HEAD=b"Write 2 as two\n"
TAIL=b"I'm a bool\nI'm an int\nDon't know type string\n"
WEEKEND="It's the weekend"
WEEKDAY="It's a weekday"
AM="It's before noon"
PM="It's after noon"


def digest(raw):
    return sha256(raw).hexdigest()


def run(args, env, cwd):
    return subprocess.run(args, env=env, cwd=cwd, capture_output=True, check=True, timeout=75)


def bounded_zone(path):
    # Read only the identified, regular, small source. Bytes are independently
    # interpreted by the Python standard ZoneInfo implementation, not Rust.
    before=path.lstat()
    if not stat.S_ISREG(before.st_mode) or before.st_size>ZONE_LIMIT:
        raise ValueError("not a bounded regular TZif file")
    fd=os.open(path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK|os.O_CLOEXEC)
    with os.fdopen(fd,"rb") as f:
        seen=os.fstat(f.fileno())
        if (seen.st_dev,seen.st_ino,seen.st_size)!=(before.st_dev,before.st_ino,before.st_size):
            raise ValueError("zone fixture changed during open")
        raw=f.read(ZONE_LIMIT+1)
    if len(raw)!=seen.st_size or len(raw)>ZONE_LIMIT or not raw.startswith(b"TZif"):
        raise ValueError("zone fixture changed or has no TZif magic")
    return raw


def select_zone(setting, goroot):
    if setting in ("","UTC"):
        return UTC,{"kind":"literal-utc"}
    route=SYSTEM_LOCALTIME if setting is None else SYSTEM_ZONE_TREE/setting
    if setting is None:
        try:
            route.lstat()
        except FileNotFoundError:
            # The child env deliberately has no GOROOT/ZONEINFO/TZDIR.
            # Stock Go may consult its toolchain archive for localtime.
            raw=(goroot/"lib/time/zoneinfo.zip").read_bytes()
            if digest(raw)!=STOCK_ZONES_SHA:
                raise ValueError("cannot prove stock UTC fallback for absent /etc/localtime")
            with zipfile.ZipFile(io.BytesIO(raw)) as zones:
                if "localtime" in zones.namelist():
                    raise ValueError("stock archive unexpectedly contains localtime")
            return UTC,{"kind":"verified-absent-localtime","stock_zone_archive_sha256":digest(raw)}
    elif setting not in EXPLICIT_NAMES:
        raise ValueError("not an approved system zone")
    real=route.resolve(strict=True)
    if real==SYSTEM_LOCALTIME and setting is None:
        name="/etc/localtime"
    else:
        name=real.relative_to(SYSTEM_ZONE_TREE).as_posix()
        if name not in EXPLICIT_NAMES:
            raise ValueError("canonical zone target is outside the profile")
    raw=bounded_zone(real)
    return ZoneInfo.from_file(io.BytesIO(raw),key=name),{"kind":"tzif","file":name,"len":len(raw),"sha256":digest(raw)}


def zone_name(setting):
    return "unset" if setting is None else ("empty" if setting=="" else setting.replace("/","-"))


def civil_rows(lo,hi,zone):
    assert 0<=hi-lo<=MAX_BRACKET,(lo,hi)
    rows=[]
    # TZif offsets/transitions, midnight, and noon are on integral seconds.
    # Since Now values stay within the inclusive real wall interval, scanning
    # every intersecting UTC second includes all possible clock branch values.
    for second in range(lo//SECOND,hi//SECOND+1):
        local=dt.datetime.fromtimestamp(second,UTC).astimezone(zone)
        offset=local.utcoffset()
        assert offset is not None and offset.microseconds==0
        rows.append(dict(utc_second=second, offset_seconds=int(offset.total_seconds()),
                         local_weekday=local.weekday(), local_hour=local.hour,
                         fold=local.fold))
    return rows


def choices(rows):
    # The weekday clock is evaluated first, the Hour clock second.
    # Include i==j because two different samples can share one UTC second.
    return {(WEEKEND if first["local_weekday"]>=5 else WEEKDAY,
             AM if second["local_hour"]<12 else PM)
            for i,first in enumerate(rows) for second in rows[i:]}


def validate(p,rows):
    assert p.returncode==0 and p.stderr==b"",p
    assert p.stdout.startswith(HEAD) and p.stdout.endswith(TAIL),p
    middle=p.stdout[len(HEAD):-len(TAIL)]
    lines=middle.split(b"\n")
    assert len(lines)==3 and lines[-1]==b"",p
    observed=tuple(x.decode("ascii") for x in lines[:2])
    allowed=choices(rows)
    assert observed in allowed,(observed,sorted(allowed),rows)
    return observed,sorted(allowed)


def observe(exe,setting,zone,record,tool_path,cwd,goroot):
    env={"PATH":str(tool_path),"LANG":"C","LC_ALL":"C"}
    if setting is not None:
        env["TZ"]=setting
    # In the absent case we really omit TZ, and all configurations omit
    # zone search overrides; the clock itself is never patched or set.
    m0=time.monotonic_ns(); lo=time.time_ns()
    p=subprocess.run((exe,),env=env,cwd=cwd,capture_output=True,check=False,timeout=10)
    hi=time.time_ns(); m1=time.monotonic_ns()
    assert 0<=hi-lo<=MAX_BRACKET and 0<=m1-m0<=MAX_BRACKET,(lo,hi,m0,m1)
    assert abs((hi-lo)-(m1-m0))<=CLOCK_SKEW,("wall clock stepped",lo,hi,m0,m1)
    _,after=select_zone(setting,goroot)
    assert record==after,("zone data changed during run",record,after)
    rows=civil_rows(lo,hi,zone)
    observed,allowed=validate(p,rows)
    return p,dict(tz_present=setting is not None,tz=setting,
                  utc_low_ns=lo,utc_high_ns=hi,process_elapsed_ns=m1-m0,
                  inspected_local_civil_seconds=rows,observed=observed,allowed=allowed,status=p.returncode)


def oracle_self_test():
    def start(y,m,d,h,mi,s):
        return int(dt.datetime(y,m,d,h,mi,s,tzinfo=UTC).timestamp())*SECOND
    lower=start(2024,1,5,23,59,59) # Friday -> Saturday
    rows=civil_rows(lower+SECOND-1,lower+SECOND,UTC)
    assert choices(rows)=={(WEEKDAY,PM),(WEEKDAY,AM),(WEEKEND,AM)},rows
    lower=start(2024,1,6,11,59,59)
    rows=civil_rows(lower+1,lower+SECOND,UTC)
    assert choices(rows)=={(WEEKEND,AM),(WEEKEND,PM)},rows
    lower=start(2024,1,7,12,0,0)
    rows=civil_rows(lower,lower+2,UTC)
    assert choices(rows)=={(WEEKEND,PM)},rows
    fake=subprocess.CompletedProcess(("self-test",),0,HEAD+b"It's the weekend\nIt's after noon\n"+TAIL,b"")
    assert validate(fake,rows)[0]==(WEEKEND,PM)
    wrong=subprocess.CompletedProcess(fake.args,0,HEAD+b"It's a weekday\nIt's after noon\n"+TAIL,b"")
    try:
        validate(wrong,rows)
    except AssertionError:
        pass
    else:
        raise AssertionError("oracle accepted a wrong weekend branch")


def main():
    if len(sys.argv)!=4:
        raise SystemExit("verify-gbe-switch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples/switch"/FILENAME).read_bytes()
    assert digest(original)==SHA
    assert sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    assert run(("go","version","-m",compiler),env,repo).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    goroot=Path(os.fsdecode(run(("go","env","GOROOT"),env,repo).stdout.strip())).resolve(strict=True)
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==UPSTREAM
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    rust_version=run((rust/"rustc","-vV"),env,repo).stdout.decode().splitlines()
    assert rust_version[0].split()[1]=="1.93.1" and "host: x86_64-unknown-linux-gnu" in rust_version
    oracle_self_test()
    zones={}; excluded={}
    for setting in (None,"","UTC",*EXPLICIT_NAMES):
        name=zone_name(setting)
        try:
            zones[name]=(setting,*select_zone(setting,goroot))
        except (OSError,ValueError,ZoneInfoNotFoundError) as error:
            if setting is not None:
                raise RuntimeError(("explicit timezone unavailable in qualification runner",name)) from error
            # Real absent TZ is not a successful case if this system's
            # /etc/localtime falls outside the documented scoped runtime.
            excluded[name]={"qualified":False,"reason":type(error).__name__}
    report=dict(upstream=UPSTREAM,upstream_blob=BLOB,upstream_sha256=SHA,
                go="go1.26.3 linux/amd64 v1",rustc=rust_version,
                compiler_sha256=digest(compiler.read_bytes()),whole_original_pass=False,
                oracle="Python ZoneInfo on exact local TZif bytes and ordered real UTC samples",
                zones={name:value[2] for name,value in zones.items()},excluded=excluded,observations={})
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="qualify-full-switch-") as scratch:
        d=Path(scratch); src=d/"go"; src.mkdir()
        gen=d/"rust"; ref=d/"switch-reference"
        (src/"go.mod").write_text("module example.invalid/unchangedswitch\n\ngo 1.26.3\n")
        (src/FILENAME).write_bytes(original)
        tools=d/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=scratch,CARGO_HOME=scratch+"/cargo",
                 CARGO_NET_OFFLINE="true",CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",
                 CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
        run((compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen),env,d)
        entry,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
        assert entry["sha256"]==SHA,entry
        program=(gen/entry["rust"]).read_bytes()
        assert program.count(b"::Stamp::now()")==2 and b".weekday()" in program and b".hour()" in program
        assert b"match _g_scalar_kind {" in program and b"let _g_parts: [&[u8]; 3]" in program
        assert (gen/"go2rust-local-clock-profile.json").is_file()
        def collect(exe,mode):
            for name,(setting,zone,origin) in zones.items():
                key=f"{mode}-{name}"
                p,observation=observe(exe,setting,zone,origin,tools,d,goroot)
                (out/f"{key}.stdout").write_bytes(p.stdout)
                (out/f"{key}.stderr").write_bytes(p.stderr)
                report["observations"][key]=observation
        collect(ref,"go")
        shutil.rmtree(src); ref.unlink()
        for mode in ("debug","release"):
            extra=("--release",) if mode=="release" else ()
            run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
            collect(gen/"target"/mode/"go2rust-output",mode)
            shutil.rmtree(gen/"target")
        (out/"source.go.in").write_bytes(original)
        shutil.copytree(gen,out/"generated")
    assert len(report["observations"])==3*len(zones)
    report["whole_original_pass"]=True
    (out/"receipt.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
    print(f"PASS: complete unchanged Switch in Go/Rust debug/Rust release across {len(zones)} real TZ configurations")


if __name__=="__main__":
    main()
