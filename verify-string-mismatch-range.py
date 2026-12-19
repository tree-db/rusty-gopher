#!/usr/bin/env python3
"""Byte-exact original sMetrics Hamming qualification for the ASCII branch, untimed."""
import hashlib
import json
import os
import re
import shutil
import struct
import subprocess
import sys
import tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("assertion checking required")
root = Path(__file__).resolve().parent
src = root/"upstream/smetrics-39c47d93"
bench = root/"benchmarks/string-range"
leaf = "src/ported/hamming.rs"
mark = b"_g_mismatch_left.is_ascii()"
profile = "go1.26.3-linux-amd64-v1-heap"

def sha(b):
    return hashlib.sha256(b).hexdigest()

def run(argv, env, cwd=None):
    p = subprocess.run(argv, env=env, cwd=cwd, capture_output=True, timeout=90)
    assert p.returncode==0,(argv,p.returncode,p.stdout,p.stderr)
    return p.stdout

def hashes(path):
    return {p.relative_to(path).as_posix():sha(p.read_bytes()) for p in path.rglob("*") if p.is_file()}

def pairs():
    data = [(b"",b""),(b"",b"a"),(b"a",b""),(b"\xc3\xa9",b"\xc3\xaa"),
            (b"\xc3\xa9",b"\xc3A"),(b"\xc3A",b"\xc3\xa9"),(b"AB",b"\x80\xff"),
            (b"ab",b"\xc3\xa9"),(b"\xc3\xa9",b"ab"),(b"\x00a",b"\xffa"),
            (b"\xe0\x80\x80",b"\xe0\x80A"),(b"\xf4\x90\x80\x80",b"\xf4\x8f\x80\x80")]
    for n in (1,2,3,4,7,16,64,129,1024):
        for j in range(8):
            a=bytes((i*13+11*j)&127 for i in range(n))
            b=bytes(x^(128 if (i+j)%3==0 else 0) for i,x in enumerate(a))
            c=bytes((x^7 if (i+j)%5==0 else x) for i,x in enumerate(a))
            data.extend(((a,b),(b,a),(a,c),(c,a),(a,a)))
    return data

def main():
    assert len(sys.argv)==4,"usage: verify-string-mismatch-range.py OLD NEW FRESH_RECEIPT"
    old,new=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off",
               GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_STRING_MISMATCH_GOCACHEPROG"):
        env["GOCACHEPROG"]=x
    assert run(("go","version"),env).strip()==b"go version go1.26.3 linux/amd64"
    for c in (old,new):
        assert run(("go","version","-m",c),env).splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run(("rustc","--print","sysroot"),env).decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).split()[1]==b"1.93.1"
    pin=(src/"SHA256SUMS").read_bytes()
    assert sha(pin)=="61d32886fe08dff7c556f7b0b8bf3227a3c0db6ab980791c99e860467c1f69ac"
    with tempfile.TemporaryDirectory(prefix="rg-hamming-ascii-verify-") as td:
        w=Path(td)
        inp=w/"source";inp.mkdir()
        for line in pin.decode().splitlines():
            digest,rel=line.split("  ",1)
            data=(src/rel).read_bytes()
            assert sha(data)==digest,rel
            p=inp/rel;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(data)
        crates={}
        for key,c in (("before",old),("after",new),("repeat",new)):
            dst=w/key
            run((c,"translate","--source",inp,"--package",".","--tests","omit","--postprocess","none",
                 "--append-profile",profile,"--out",dst),env,cwd=inp)
            crates[key]=dst
        x,y,z=(hashes(crates[k]) for k in ("before","after","repeat"))
        assert y==z and x.keys()==y.keys()
        assert {f for f in x if x[f]!=y[f]}=={leaf}
        old_rs=(crates["before"]/leaf).read_bytes()
        new_rs=(crates["after"]/leaf).read_bytes()
        loop,=re.findall(rb"(?s)(\{\nlet _grange = .*?\n\}\n\}\n)(?=return)",old_rs)
        assert b"rune_offsets(" in loop and new_rs.count(b"} else "+loop)==1
        assert mark not in old_rs and new_rs.count(mark)==1
        man=json.loads((crates["after"]/"go2rust-manifest.json").read_bytes())["files"]
        item,=(e for e in man if e["go"]=="hamming.go")
        assert item["rust"]==leaf and item["sha256"]==sha((inp/"hamming.go").read_bytes())
        assert not (set(x)|set(y)) & {"src/bin/paired.rs"} and not list(crates["after"].rglob("*.go"))

        # The exact same existing public-API driver supports untimed cases (n=0).
        cmd=inp/"cmd/paired";cmd.mkdir(parents=True)
        shutil.copyfile(bench/"main.go.in",cmd/"main.go")
        go=w/"go-vector"
        run(("go","build","-p","1","-buildvcs=false","-gcflags=all=-d=variablemakethreshold=0",
             "-o",go,"./cmd/paired"),env,cwd=inp)
        vals=pairs(); assert len(vals)==372
        tape=w/"pairs.bin"
        tape.write_bytes(b"".join(struct.pack("<HH",len(a),len(b))+a+b for a,b in vals))
        oracle=run((go,tape,"0"),{},cwd=w)
        rows=oracle.splitlines()
        assert len(rows)==372 and rows[:9]==[
            b"0 false",b"-1 true",b"-1 true",b"0 false",b"0 false",b"1 false",b"2 false",b"2 false",b"1 false"
        ],rows[:9]
        shutil.rmtree(inp);go.unlink();shutil.rmtree(crates["repeat"])

        tools=w/"tools";tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert shutil.which("go",path=str(tools)) is None
        native={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        out.mkdir()
        for key in ("before","after"):
            dest=crates[key]
            shutil.copytree(dest,out/key)
            mod,=re.findall(r"pub mod (p_[a-f0-9]+)",(dest/"src/lib.rs").read_text())
            (dest/"src/bin").mkdir()
            (dest/"src/bin/paired.rs").write_text((bench/"main.rs.in").read_text().replace("MODULE",mod))
            for mode in ("debug","release"):
                flags=("--release",) if mode=="release" else ()
                run(("cargo","build","--quiet","--offline","--locked",*flags,"--bin","paired"),native,cwd=dest)
                binary=dest/"target"/mode/"paired"
                actual=run((binary,tape,"0"),{},cwd=w)
                assert actual==oracle,(key,mode,sha(actual),sha(oracle))
                shutil.rmtree(dest/"target")

        # The actual Hamming port must fail parity without the first-string ASCII guard.
        dest=crates["after"]; path=dest/leaf
        guard=b" && "+mark
        assert new_rs.count(guard)==1
        path.write_bytes(new_rs.replace(guard,b"",1))
        run(("cargo","build","--quiet","--offline","--locked","--bin","paired"),native,cwd=dest)
        mutant=run((dest/"target/debug/paired",tape,"0"),{},cwd=w).splitlines()
        assert len(mutant)==len(rows) and mutant[3]==b"1 false" and rows[3]==b"0 false"
        (out/"receipt.json").write_text(json.dumps(dict(actual_sha256=sha(oracle),rows=len(rows),
            source_manifest=sha(pin),before_compiler=sha(old.read_bytes()),after_compiler=sha(new.read_bytes()),
            emitted_before=x,emitted_after=y,ascii_guard_mutant_caught=True),indent=2,sort_keys=True)+"\n")
    print("PASS 372 original Hamming outputs/profile, byte-identical fallback, first-ASCII guard mutant caught")

if __name__=="__main__":
    main()
