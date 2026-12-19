#!/usr/bin/env python3
"""Qualify the unchanged Writing Files command only in disposable private roots."""
import hashlib
import json
import os
from pathlib import Path
import resource
import runpy
import shutil
import signal
import stat
import subprocess
import sys
import tempfile

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, PIN = (EPOCH[k] for k in ("run", "PIN"))
SHA = "5ccb7cad94d0b467934b96ffc4a6abb0a6a3fea35da39b4bbbfd8a28aab06cce"
BLOB = "ba7070530c4f5dbd3788839c3eab12fb4ec371a2"
OUT = b"wrote 5 bytes\nwrote 7 bytes\nwrote 9 bytes\n"
ROWS = {
    "normal": (None,0,OUT,{"dat1":b"hello\ngo\n","dat2":b"some\nwrites\nbuffered\n"},None),
    "checked-writefile-error": (4,2,b"",{"dat1":b"hell"},"dat1"),
    "checked-owner-write-error": (10,2,b"wrote 5 bytes\n",{"dat1":b"hello\ngo\n","dat2":b"some\nwrite"},"dat2"),
    "ignored-partial-flush": (15,0,OUT,{"dat1":b"hello\ngo\n","dat2":b"some\nwrites\nbuf"},None),
}

def negatives(original):
    changes = {
        "duplicate-leaf": (b'"dat2"',b'"dat1"'),
        "missing-defer": (b'defer f.Close()',b'// omitted for test'),
        "escaped-owner": (b'defer f.Close()',b'alias := f\n\tdefer alias.Close()'),
        "missing-flush": (b'w.Flush()',b'// omitted for test'),
        "exact-buffer-capacity": (b'w.WriteString("buffered\\n")',b'w.WriteString("'+b'A'*4096+b'")'),
        "non-leaf-output": (b'"dat1"',b'"sub/dat1"'),
    }
    result={}
    for name,(old,new) in changes.items():
        assert original.count(old)==1,(name,old)
        result[name]=original.replace(old,new)
    return result

def process(exe, private, limit=None):
    def setup():
        # This changes only the isolated command's file-size ceiling and
        # turns a real over-limit write into an errno, not a process signal.
        if limit is not None:
            resource.setrlimit(resource.RLIMIT_FSIZE,(limit,limit))
            signal.signal(signal.SIGXFSZ,signal.SIG_IGN)
    return subprocess.run((exe,),cwd=private,env={"TMPDIR":str(private)},
                          capture_output=True,timeout=30,umask=0o022,
                          preexec_fn=setup if limit is not None else None,restore_signals=False)

def output_files(private):
    got={}
    for f in sorted(private.iterdir()):
        m=f.lstat()
        assert f.name in ("dat1","dat2") and stat.S_ISREG(m.st_mode) and m.st_nlink==1
        assert m.st_mode&0o777==0o644,(f,m)
        got[f.name]=f.read_bytes()
    return got

def expected(p, row, private):
    _,status,stdout,files,error=ROWS[row]
    assert p.returncode==status and p.stdout==stdout,(p,row)
    if error is None:
        assert p.stderr==b"",(p,row)
    else:
        payload=b"panic: write "+os.fsencode(private/error)+b": file too large"
        assert p.stderr.split(b"\n",1)[0]==payload,(p,payload)
    actual=output_files(private)
    assert actual==files,(actual,files)
    return actual

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-writing-files.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    filename="writing-files.go"
    original=(repo/"examples"/"writing-files"/filename).read_bytes()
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
    with tempfile.TemporaryDirectory(prefix="closed-writing-files-") as tmp:
        root=Path(tmp); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,code):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/regularwrite\n\ngo 1.26.3\n")
            (src/filename).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        d,src,gen,ref,cmd=stage("original",original)
        run(cmd,env,d)
        f,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
        assert f["sha256"]==hashlib.sha256(original).hexdigest()
        rust_src=(gen/f["rust"]).read_bytes()
        operations=(b".write_file(",b".create_deferred(",b".write_checked(",b".sync_ignored(",
                    b".buffer(",b"::buffer_bytes(",b"::flush_once(",b".close_deferred(")
        positions=[rust_src.index(x) for x in operations]
        assert positions==sorted(positions) and rust_src.count(b".write_checked(")==2
        assert positions[2]<rust_src.rindex(b".write_checked(")<positions[3]
        runtime=(gen/"src"/"go_regular_read.rs").read_bytes()
        assert b".create_new(true)" in runtime and b".truncate(" not in runtime[runtime.index(b"struct PrivateOutput"):]
        assert b"into_parts()" in runtime and (gen/"go2rust-regular-write-profile.json").exists()
        (out/"source.go.in").write_bytes(original)
        def replay(mode,exe):
            mode_result={}
            for row,(limit,*_) in ROWS.items():
                with tempfile.TemporaryDirectory(prefix="fresh-outputs-",dir=d) as inp:
                    private=Path(inp)
                    assert private.stat().st_mode&0o777==0o700 and not list(private.iterdir())
                    p=process(exe,private,limit)
                    files=expected(p,row,private)
                    normalized=(p.stderr.split(b"\n",1)[0]+b"\n").replace(os.fsencode(private),b"<private-TMPDIR>") if p.stderr else b""
                dest=out/mode/row; dest.mkdir(parents=True)
                for file,data in files.items():
                    (dest/file).write_bytes(data)
                (dest/"stdout").write_bytes(p.stdout)
                (dest/"stderr-first").write_bytes(normalized)
                mode_result[row]=p.returncode
            if mode!="go":
                for link in ("hardlink","symlink"):
                    # Both names are synthetic and belong to this test.
                    # The target is outside the command's output folder,
                    # not outside the verifier's TempDirectory.
                    with tempfile.TemporaryDirectory(prefix="link-control-",dir=d) as inp:
                        base=Path(inp); private=base/"output"; private.mkdir(mode=0o700)
                        target=base/"sentinel"; content=b"private test sentinel\0\xff"; target.write_bytes(content)
                        leaf=private/"dat2"
                        if link=="hardlink": os.link(target,leaf)
                        else: leaf.symlink_to(target)
                        before=leaf.lstat()
                        p=process(exe,private)
                        assert (p.returncode,p.stdout,p.stderr)==(
                            2,b"",b"panic: regular-file write profile: TMPDIR must be empty\n"),p
                        assert [x.name for x in private.iterdir()]==["dat2"]
                        after=leaf.lstat()
                        assert (before.st_ino,before.st_mode,before.st_nlink)==(after.st_ino,after.st_mode,after.st_nlink)
                        assert target.read_bytes()==content
                        mode_result[link]=p.returncode
            ledger["results"][mode]=mode_result
        replay("go",ref)
        shutil.rmtree(src);ref.unlink()
        for mode in ("debug","release"):
            extra=("--release",) if mode=="release" else ()
            run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
            replay(mode,gen/"target"/mode/"go2rust-output")
            shutil.rmtree(gen/"target")
        shutil.copytree(gen,out/"rust")
        for label,code in negatives(original).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert (diag["code"],diag["path"],diag["detail"])==(
                "unsupported",filename,"unsupported import bufio"),diag
            ledger["refusals"][label]=diag
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Writing Files, genuine scoped file outputs and error ordering, no-clobber fixtures and six atomic refusals.")

if __name__=="__main__":
    main()
