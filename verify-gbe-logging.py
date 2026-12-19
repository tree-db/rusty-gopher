#!/usr/bin/env python3
"""Replay original Logging with real, independently bracketed clock samples."""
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
SHA = "a7c2043beb550a5a070019455a28de8bbaf92ab90455643a620837fe93aea446"
BLOB = "18bbaf76db5cbd228a3882c5d20e12b8fe7e278c"
B = 1_000_000_000
ZERO = dt.datetime(1970,1,1)
DATE = rb"(\d{4})/(\d\d)/(\d\d) (\d\d):(\d\d):(\d\d)"
CLOCK = rb"(\d\d):(\d\d):(\d\d)\.(\d{6})"
ISO = rb"(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.([0-9]{1,9}))?(Z|[-+]\d\d:\d\d)"
ZONES = {"UTC":0,"Pacific/Honolulu":-10*60,"Asia/Kathmandu":5*60+45}
TARGET_CFG = 'all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")'
REQUIRED_CFG = {'target_os="linux"','target_arch="x86_64"','target_pointer_width="64"','target_env="gnu"'}
GLIBC_LAYOUT = r"""#define _GNU_SOURCE
#include <stddef.h>
#include <time.h>
#ifndef __GLIBC__
#error expected the glibc time ABI
#endif
_Static_assert(sizeof(time_t) == 8, "LP64 time_t");
_Static_assert(_Generic((time_t)0, long:1, default:0), "time_t is long");
_Static_assert(sizeof(struct tm) == 56 && _Alignof(struct tm) == 8, "LP64 tm");
_Static_assert(offsetof(struct tm, tm_sec) == 0 && offsetof(struct tm, tm_isdst) == 32, "tm calendar fields");
_Static_assert(offsetof(struct tm, tm_gmtoff) == 40 && offsetof(struct tm, tm_zone) == 48, "tm GNU fields");
_Static_assert(_Generic(((struct tm*)0)->tm_gmtoff, long:1, default:0), "tm_gmtoff is long");
"""
FOCUSED = br"""package main
import("bytes";"fmt"; l "log"; s "log/slog";"os")
func main(){
    l.SetFlags(0)
    l.SetPrefix("raw:\xff")
    l.Print("message", 1, 2)
    l.SetFlags(l.Lmicroseconds | l.LUTC | l.Lmsgprefix)
    l.SetPrefix("utc:")
    l.Println("clock",false)
    var buf bytes.Buffer
    custom:=l.New(&buf, "B:", 0)
    custom.Println("one")
    custom.SetPrefix("C:")
    custom.Print("two\n")
    fmt.Print("buffer=",buf.String(),9,10)
    h:=s.NewJSONHandler(os.Stdout,nil)
    logger:=s.New(h)
    logger.Info("A\xff\xe2\x82\u2028\u2029<&\b","key","v\x00\t\r\n\\\"","key",-7,"",true)
}
"""
TERM = {
    "fatal": (br'''package main
import("fmt";"log")
func main(){fmt.Print("prior"); log.SetFlags(0); log.SetPrefix("end:"); log.Fatalln("fatal",7)}
''',1,b"prior",b"end:fatal 7\n"),
    "panic": (br'''package main
import("fmt";"log")
func main(){fmt.Print("prior"); log.SetFlags(0); log.SetPrefix("end:"); log.Panic("panic",7)}
''',2,b"prior",b"end:panic7\npanic: panic7\n"),
}

def splits(original):
    changes={
        "custom-opts": (b"slog.NewJSONHandler(os.Stderr, nil)",b"slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{AddSource: true})"),
        "mutable-logger": (b'mylog.SetPrefix("ohmy:")',b'mylog = log.New(os.Stdout, "ohmy:", log.LstdFlags)'),
        "long-file": (b"log.LstdFlags | log.Lshortfile",b"log.LstdFlags | log.Llongfile"),
        "odd-attrs": (b'"key", "val", "age", 25',b'"key", "val", "age"'),
        "alternate-source": (b'\tlog.Println("with file/line")',b'//line alternate.go:73\n\tlog.Println("with file/line")'),
    }
    result={}
    for name,(old,new) in changes.items():
        assert original.count(old)==1,(name,old)
        result[name]=original.replace(old,new)
    return result

def epoch(t):
    d=t-ZERO
    return (d.days*86400+d.seconds)*B

def classic(line,prefix,suffix,low,high,offset,micro=False):
    match=re.fullmatch(re.escape(prefix)+DATE+(rb"\.(\d{6})" if micro else b"")+b" "+re.escape(suffix),line)
    assert match,line
    p=list(map(int,match.groups()))
    ns=epoch(dt.datetime(*p[:6])-dt.timedelta(minutes=offset))+(p[-1]*1000 if micro else 0)
    assert low<=ns+(999 if micro else B-1) and ns<=high,(prefix,line,ns,low,high)
    return ns

def structured(line,suffix,low,high,offset):
    m=re.fullmatch(rb'\{"time":"'+ISO+rb'",'+re.escape(suffix)+rb'\}',line)
    assert m,line
    date=list(map(int,m.groups()[:6]))
    frac=m[7] or b""
    assert not frac or frac[-1:]!=b"0",line
    sign=b"-" if offset<0 else b"+"
    want=b"Z" if offset==0 else sign+f"{abs(offset)//60:02}:{abs(offset)%60:02}".encode()
    assert m[8]==want,(line,offset,want)
    ns=epoch(dt.datetime(*date)-dt.timedelta(minutes=offset))+int(frac.ljust(9,b"0"))
    assert low<=ns<=high,(line,ns,low,high)
    return ns

def observe_original(p,low,high,offset,call_line):
    assert p.returncode==0 and p.stdout.endswith(b"\n") and p.stderr.endswith(b"\n"),p
    out=p.stdout[:-1].split(b"\n"); err=p.stderr[:-1].split(b"\n")
    assert len(out)==3 and len(err)==5,(out,err)
    return [
        classic(err[0],b"",b"standard logger",low,high,offset),
        classic(err[1],b"",b"with micro",low,high,offset,True),
        classic(err[2],b"",b"logging.go:"+str(call_line).encode()+b": with file/line",low,high,offset),
        classic(out[0],b"my:",b"from mylog",low,high,offset),
        classic(out[1],b"ohmy:",b"from mylog",low,high,offset),
        classic(out[2],b"from buflog:buf:",b"hello",low,high,offset),
        structured(err[3],b'"level":"INFO","msg":"hi there"',low,high,offset),
        structured(err[4],b'"level":"INFO","msg":"hello again","key":"val","age":25',low,high,offset),
    ]

FOCUSED_JSON = (
    b'"level":"INFO","msg":"A\\ufffd\\ufffd\\ufffd\\u2028\\u2029<&\\u0008",'
    b'"key":"v\\u0000\\t\\r\\n\\\\\\\"","key":-7,"":true'
)

def observe_focused(p,low,high,offset):
    assert p.returncode==0,p
    err=p.stderr.split(b"\n")
    assert len(err)==3 and err[2]==b"" and err[0]==b"raw:\xffmessage1 2",err
    m=re.fullmatch(CLOCK+rb" utc:clock false",err[1])
    assert m,err[1]
    hour,minute,sec,us=map(int,m.groups())
    ns=(hour*3600+minute*60+sec)*B+us*1000
    assert any(low<=k*86400*B+ns+999 and k*86400*B+ns<=high for k in {low//(86400*B),high//(86400*B)})
    prefix=b"buffer=B:one\nC:two\n9 10"
    assert p.stdout.startswith(prefix) and p.stdout.endswith(b"\n"),p
    return structured(p.stdout[len(prefix):-1],FOCUSED_JSON,low,high,offset)

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-logging.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    filename="logging.go"
    original=(repo/"examples"/"logging"/filename).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    call_line,=[n for n,x in enumerate(original.split(b"\n"),1) if x.strip()==b'log.Println("with file/line")']
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==PIN
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    ledger=dict(source=SHA,blob=BLOB,upstream=PIN,results={},refusals={},
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())
    with tempfile.TemporaryDirectory(prefix="closed-logging-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        # The C header is an independent ABI witness, not part of the
        # emitted crate. rustc describes its built-in excluded targets
        # without installing target standard libraries or cross-building.
        abi=root/"glibc-layout.c"
        abi.write_text(GLIBC_LAYOUT)
        run((tools/"cc","-std=c11","-fsyntax-only",abi),env,root)
        host=set(run((tools/"rustc","--print","cfg"),env,root).stdout.decode().splitlines())
        assert REQUIRED_CFG <= host,host
        for target,excluded in (("x86_64-unknown-linux-gnux32",'target_pointer_width="32"'),
                                ("x86_64-unknown-linux-musl",'target_env="musl"')):
            cfg=set(run((tools/"rustc","--print","cfg","--target",target),env,root).stdout.decode().splitlines())
            assert excluded in cfg and not REQUIRED_CFG <= cfg,(target,cfg)
        ledger["clock_abi"]=dict(native="glibc C header and Rust cfg agree", excluded=["x86_64-unknown-linux-gnux32","x86_64-unknown-linux-musl"])
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,code):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/logging\n\ngo 1.26.3\n")
            (src/filename).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        for case,code in (("original",original),("flags-bytes",FOCUSED),*((k,v[0]) for k,v in TERM.items())):
            d,src,gen,ref,cmd=stage(case,code)
            run(cmd,env,d)
            file,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"]==hashlib.sha256(code).hexdigest()
            meta=json.loads((gen/"go2rust-logging-profile.json").read_bytes())
            assert meta["native_clock_target_cfg"]==TARGET_CFG,meta
            lib=(gen/"src"/"main.rs").read_text()
            assert f"#[cfg({TARGET_CFG})]\nmod go_logging;" in lib
            assert f'#[cfg(not({TARGET_CFG}))]\ncompile_error!("native logging requires Linux x86_64 GNU LP64 (glibc)");' in lib
            leaf=(gen/file["rust"]).read_bytes()
            assert f"#[cfg({TARGET_CFG})]\npub fn g_main()".encode() in leaf
            if case=="original":
                assert leaf.count(b"::classic(")==6 and leaf.count(b"::info(")==2
            dest=out/case;dest.mkdir()
            (dest/"source.go.in").write_bytes(code)
            branch={}
            def observe(mode,exe):
                zones=ZONES if case not in TERM else ("UTC",)
                for zone in zones:
                    low=time.time_ns()
                    p=run((exe,),{"TZ":zone},d,False)
                    high=time.time_ns()
                    if case=="original":
                        facts=observe_original(p,low,high,ZONES[zone],call_line)
                    elif case=="flags-bytes":
                        facts=observe_focused(p,low,high,ZONES[zone])
                    else:
                        status,stdout,stderr=TERM[case][1:]
                        assert p.returncode==status and p.stdout==stdout,p
                        assert p.stderr==stderr or case=="panic" and mode=="go" and p.stderr.startswith(stderr+b"\n"),p
                        facts=status
                    tag=mode+"-"+zone.replace("/","-")
                    (dest/f"{tag}.stdout").write_bytes(p.stdout)
                    # The Go panic additionally carries machine-specific stack frames.
                    (dest/f"{tag}.stderr").write_bytes(TERM[case][3] if case=="panic" else p.stderr)
                    branch[tag]=dict(low_ns=low,high_ns=high,observed=facts)
            observe("go",ref)
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                observe(mode,gen/"target"/mode/"go2rust-output")
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
            ledger["results"][case]=branch
        for label,code in splits(original).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert (diag["code"],diag["path"],diag["detail"])==(
                "unsupported",filename,"unsupported import log"),diag
            ledger["refusals"][label]=diag
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Logging, actual clock samples in three zones, byte/JSON controls, terminal status and five atomic refusals.")

if __name__=="__main__":
    main()
