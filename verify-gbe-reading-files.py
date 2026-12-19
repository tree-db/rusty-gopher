#!/usr/bin/env python3
"""Replay unchanged Reading Files using only private synthetic input files."""
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import stat
import sys
import tempfile

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, PIN = (EPOCH[k] for k in ("run","PIN"))
SHA = "a865bbb658e91cb9b6ea9349a7bc5dfadf3d0d791144a3cb5bf8eaca50d21ae6"
BLOB = "a6c8b46da1af0ac9f2719df64d73ac1512780eb7"

BASE = br"""package main
import("fmt";"os";"path/filepath";"io";"bufio")
func check(e error){if e!=nil {panic(e)}}
func main(){
    p:=filepath.Join(os.TempDir(),"fixture.dat")
    f,e:=os.Open(p)
    check(e)
    fmt.Print("start:")
"""
CONTROL = BASE + br"""
    o,e:=f.Seek(0,io.SeekStart)
    check(e)
    b:=make([]byte,4)
    n,e:=io.ReadAtLeast(f,b,2)
    check(e)
    fmt.Printf("%d @ %d: %s\n",n,o,string(b[:n]))
    _,e=f.Seek(0,io.SeekStart)
    check(e)
    rd:=bufio.NewReader(f)
    peek,e:=rd.Peek(3)
    check(e)
    fmt.Printf("peek=%s\n",string(peek))
    f.Close()
}
"""
DENIED = {
    "unchecked": CONTROL.replace(b"    check(e)\n    fmt.Printf(\"%d",b"    fmt.Printf(\"%d",1),
    "handle-alias": CONTROL.replace(b"    f.Close()",b"    alias:=f\n    alias.Close()"),
    "peek-cap": CONTROL.replace(b'fmt.Printf("peek=%s\\n",string(peek))',
                                b'fmt.Printf("peek=%s; cap=%d\\n",string(peek),cap(peek))'),
    "cursor-after-reader": CONTROL.replace(b"    peek,e:=rd.Peek",b"    _,e=f.Seek(1,io.SeekStart)\n    check(e)\n    peek,e:=rd.Peek"),
    "untrusted-component": CONTROL.replace(b'"fixture.dat"',b'"a/fixture.dat"'),
    "noncanonical-check": CONTROL.replace(b"panic(e)",b'panic("different")'),
}
LARGER = bytes(range(256))*17
ORIGINAL_INPUTS = {
    "normal": b"hello\ngo\n",
    "raw": b"a\xffb\x00c!?\xfeH\nZ",
    "long": LARGER,
    "missing": None,
    "empty": b"",
    "short": b"xy\xff!",
    "read-at-least-eof": b"abcdef\xff",
}
CONTROL_INPUTS = {
    "min-less-than-buffer": b"abc\xffdef",
    "terminal-peek-eof": b"AB",
}

def original_output(data):
    if data is None:
        return b"", b"missing"
    if not data:
        return b"", b"EOF"
    part1=data[:5]
    out=data+str(len(part1)).encode()+b" bytes: "+part1+b"\n"
    part2=data[6:8]
    if not part2:
        return out,b"EOF"
    out+=str(len(part2)).encode()+b" bytes @ 6: "+part2+b"\n"
    if len(part2)<2:
        return out,b"unexpected EOF"
    return out+b"2 bytes @ 6: "+part2+b"\n5 bytes: "+part1+b"\n",None

def boundary_output(data):
    read=data[:4]
    out=b"start:"+str(len(read)).encode()+b" @ 0: "+read+b"\n"
    return (out+b"peek="+data[:3]+b"\n",None) if len(data)>=3 else (out,b"EOF")

def observed(p, expected_stdout, expected_error, private_file):
    if expected_error==b"missing":
        expected_error=b"open "+os.fsencode(private_file)+b": no such file or directory"
    expected_status=0 if expected_error is None else 2
    assert p.returncode==expected_status and p.stdout==expected_stdout,(p,expected_stdout,expected_status)
    if expected_error is None:
        assert not p.stderr,p
    else:
        # The pinned Go binary emits stack frames. Created paths and
        # machine-specific frames are deliberately not public receipts.
        assert p.stderr.split(b"\n",1)[0]==b"panic: "+expected_error,(p,expected_error)
    return expected_status

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-reading-files.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    name="reading-files.go"
    original=(repo/"examples"/"reading-files"/name).read_bytes()
    assert hashlib.sha256(original).hexdigest()==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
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
    with tempfile.TemporaryDirectory(prefix="closed-reading-files-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,filename,code):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/regularread\n\ngo 1.26.3\n")
            (src/filename).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            command=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,command
        positive=[
            ("original",name,original,"dat",ORIGINAL_INPUTS,original_output),
            ("closed-cursor","main.go",CONTROL,"fixture.dat",CONTROL_INPUTS,boundary_output),
        ]
        for case,filename,code,leaf,fixtures,expected in positive:
            d,src,gen,ref,cmd=stage(case,filename,code)
            run(cmd,env,d)
            f,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert f["sha256"]==hashlib.sha256(code).hexdigest()
            source=(gen/f["rust"]).read_bytes()
            assert all(spelling in source for spelling in (b".checked_seek(",b".checked_read_at_least(",b".terminal_peek(",b"drop("))
            assert (b".checked_read(" in source)==(case=="original")
            assert (gen/"go2rust-regular-read-profile.json").exists()
            dest=out/case;dest.mkdir()
            (dest/"source.go.in").write_bytes(code)
            ledger["results"][case]={}
            for k,data in fixtures.items():
                if data is not None:
                    (dest/f"{k}.input").write_bytes(data)
            def replay(mode,exe):
                for row,data in fixtures.items():
                    with tempfile.TemporaryDirectory(prefix="regular-input-",dir=d) as inp:
                        dirpath=Path(inp); file=dirpath/leaf
                        assert dirpath.stat().st_mode&0o777==0o700
                        if data is not None:
                            file.write_bytes(data)
                            file.chmod(0o600)
                        p=run((exe,),{"TMPDIR":inp},d,False)
                        prefix,error=expected(data)
                        status=observed(p,prefix,error,file)
                        assert (not file.exists()) if data is None else file.read_bytes()==data
                    (dest/f"{mode}-{row}.stdout").write_bytes(p.stdout)
                    normalized=(p.stderr.split(b"\n",1)[0]+b"\n").replace(os.fsencode(inp),b"<private-TMPDIR>") if p.stderr else b""
                    (dest/f"{mode}-{row}.stderr-first").write_bytes(normalized)
                    ledger["results"][case].setdefault(mode,{})[row]=status
            replay("go",ref)
            shutil.rmtree(src);ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                binary=gen/"target"/mode/"go2rust-output"
                replay(mode,binary)
                if case=="original":
                    # This is deliberately not run by Go: FIFO is outside
                    # the scope and the stock command can wait for a peer.
                    with tempfile.TemporaryDirectory(prefix="regular-fifo-",dir=d) as inp:
                        fifo=Path(inp)/leaf
                        os.mkfifo(fifo,0o600)
                        assert stat.S_ISFIFO(fifo.lstat().st_mode)
                        p=run((binary,),{"TMPDIR":inp},d,False)
                        assert (p.returncode,p.stdout,p.stderr)==(
                            2,b"",b"panic: regular-file profile: not a regular file\n"),p
                        assert stat.S_ISFIFO(fifo.lstat().st_mode)
                    (dest/f"{mode}-scope-fifo.stderr-first").write_bytes(p.stderr)
                    ledger["results"][case][mode]["scope-fifo"]=p.returncode
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
        for label,code in DENIED.items():
            d,_,gen,_,cmd=stage(label,"main.go",code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert (diag["code"],diag["path"],diag["detail"])==("unsupported","main.go","unsupported import os"),diag
            ledger["refusals"][label]=diag
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Reading Files, real private-file cursor/output, exact scoped failure payloads, and six atomic refusals.")

if __name__=="__main__":
    main()
