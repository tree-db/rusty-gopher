#!/usr/bin/env python3
"""Verify unchanged Temporary Files and Directories in disposable roots only."""
import hashlib
import json
import os
from pathlib import Path
import re
import resource
import runpy
import shutil
import signal
import stat
import subprocess
import sys
import tempfile

EPOCH = runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run, PIN = (EPOCH[k] for k in ("run","PIN"))
SHA = "8ee32aa460721a176fd0a5be8a9f3e80e75a9361f015dfa02ee978920af66378"
BLOB = "8907f7181b97e5f5957cd9ec1e6b65d9691f3173"
TARGET_CFG = 'all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")'
ORIGINAL = ((b"Temp file name:",b"sample",b""),(b"Temp dir name:",b"sampledir",b""))
HELD = ((b"Held\xff:",b"o*ld",b"-tail"),(b"Temp dir name:",b"tree",b"--x"))

def replace(code, old, new):
    assert code.count(old)==1,old
    return code.replace(old,new)

def holdout(original):
    v=original
    for old,new in [(b'"sample"',b'"o*ld*-tail"'),(b'"sampledir"',b'"tree*--x"'),
                    (b'"Temp file name:"',br'"Held\xff:"'),
                    (b'[]byte{1, 2}, 0666',b'[]byte{9, 8, 7, 6, 5}, 0600')]:
        v=replace(v,old,new)
    return v

def negatives(original):
    changes={
        "explicit-dir": (b'os.CreateTemp("", "sample")',b'os.CreateTemp(".", "sample")'),
        "pattern-separator": (b'"sample"',b'"a/sample"'),
        "nested-child": (b'"file1"',b'"sub/file1"'),
        "different-cleanup-target": (b'defer os.RemoveAll(dname)',b'defer os.RemoveAll(filepath.Dir(dname))'),
        "no-file-defer": (b'defer os.Remove(f.Name())',b'// omitted for test'),
        "child-alias": (b'err = os.WriteFile(fname,',b'other:=fname\n\terr = os.WriteFile(other,'),
    }
    return {case:replace(original,old,new) for case,(old,new) in changes.items()}

def process(exe, private, limit=None, umask=0o022):
    def setup():
        if limit is not None:
            resource.setrlimit(resource.RLIMIT_FSIZE,(limit,limit))
            signal.signal(signal.SIGXFSZ,signal.SIG_IGN)
    return subprocess.run((exe,),cwd=private,env={"TMPDIR":str(private),"GOTRACEBACK":"none"},
                          capture_output=True,timeout=30,umask=umask,
                          preexec_fn=setup if limit is not None else None,restore_signals=False)

def observe(p, private, shapes, error, retained=False):
    count=1 if error=="file" else 2
    assert p.returncode==(0 if error is None else 2),p
    assert p.stdout.endswith(b"\n"),p
    lines=p.stdout[:-1].split(b"\n")
    assert len(lines)==count,lines
    paths=[]
    normalized=[]
    for line,(label,pre,suffix) in zip(lines,shapes):
        begin=os.fsencode(private)+b"/"+pre
        m=re.fullmatch(re.escape(label+b" "+begin)+rb"(0|[1-9][0-9]{0,9})"+re.escape(suffix),line)
        assert m and int(m[1])<=0xffffffff,line
        paths.append(begin+m[1]+suffix)
        normalized.append(label+b" <private-TMPDIR>/"+pre+b"<u32>"+suffix)
    stderr=b""
    if error is None:
        assert not p.stderr,p
    else:
        expected=paths[0] if error=="file" else paths[1]+b"/file1"
        cause=b": permission denied" if error=="child-permission" else b": file too large"
        op=b"open " if error=="child-permission" else b"write "
        assert p.stderr.split(b"\n",1)[0]==b"panic: "+op+expected+cause,p
        if error=="file":
            target=shapes[0][1]+b"<u32>"+shapes[0][2]
        else:
            target=shapes[1][1]+b"<u32>"+shapes[1][2]+b"/file1"
        stderr=b"panic: "+op+b"<private-TMPDIR>/"+target+cause+b"\n"
    if retained:
        # Stock RemoveAll cannot enumerate a mode-0300 directory. It
        # leaves its child intact while the earlier file defer succeeds.
        d=Path(os.fsdecode(paths[1]))
        assert list(private.iterdir())==[d],private
        m=d.lstat()
        assert stat.S_ISDIR(m.st_mode) and stat.S_IMODE(m.st_mode)==0o300
        f=d/"file1"
        m=f.lstat()
        assert stat.S_ISREG(m.st_mode) and m.st_nlink==1 and stat.S_IMODE(m.st_mode)==0o266
        # Only the verifier's known synthetic objects are made readable
        # after observing the command result, for inspection and teardown.
        d.chmod(0o700)
        f.chmod(0o600)
        assert list(d.iterdir())==[f] and f.read_bytes()==b"\x01\x02"
    else:
        assert not list(private.iterdir()),private
    return b"\n".join(normalized)+b"\n",stderr

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-temporary-files.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    name="temporary-files-and-directories"
    filename=name+".go"
    original=(repo/"examples"/name/filename).read_bytes()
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
    assert os.geteuid()!=0,"restrictive-umask controls require a non-root process"
    out.mkdir()
    ledger=dict(source=SHA,blob=BLOB,upstream=PIN,results={},refusals={},
                compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())
    with tempfile.TemporaryDirectory(prefix="closed-temporary-files-") as tmp:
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
            (src/"go.mod").write_text("module example.invalid/privatetemp\n\ngo 1.26.3\n")
            (src/filename).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        for case,code,shapes,limit,error in (("original",original,ORIGINAL,2,"file"),("wildcards",holdout(original),HELD,4,"child")):
            d,src,gen,ref,cmd=stage(case,code)
            run(cmd,env,d)
            file,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"]==hashlib.sha256(code).hexdigest()
            assert (gen/"go2rust-regular-temp-profile.json").exists()
            module=(gen/"src"/"main.rs").read_text()
            assert f"#[cfg({TARGET_CFG})]\nmod go_regular_read;" in module
            assert f'#[cfg(not({TARGET_CFG}))]\ncompile_error!("native temporary files require Linux x86_64 GNU LP64");' in module
            runtime=(gen/"src"/"go_regular_read.rs").read_bytes()
            assert b"remove_dir_all" not in runtime and b"unlink_created" in runtime and b".create_new(true)" in runtime
            leaf=(gen/file["rust"]).read_bytes()
            calls=(b".create_file(",b".defer_file(",b".write_file(",b".create_dir(",b".defer_dir(",b".write_child(",b".finish(")
            assert all(leaf.count(x)==1 for x in calls) and list(map(leaf.index,calls))==sorted(map(leaf.index,calls))
            dest=out/case;dest.mkdir()
            (dest/"source.go.in").write_bytes(code)
            facts={}
            def replay(mode,exe):
                statuses={}
                rows=[("success",None,None,0o022,False),(error+"-write-error",limit,error,0o022,False)]
                if case=="original":
                    rows.extend([("umask-no-owner-write",None,"child-permission",0o200,False),
                                 ("umask-no-owner-read",None,None,0o400,True)])
                for row,cap,expected_error,mask,retained in rows:
                    with tempfile.TemporaryDirectory(prefix="temp-leaves-",dir=d) as inp:
                        private=Path(inp).resolve(strict=True)
                        assert private.stat().st_mode&0o777==0o700 and not list(private.iterdir())
                        p=process(exe,private,cap,mask)
                        stdout,stderr=observe(p,private,shapes,expected_error,retained)
                    (dest/f"{mode}-{row}.stdout").write_bytes(stdout)
                    (dest/f"{mode}-{row}.stderr-first").write_bytes(stderr)
                    statuses[row]=p.returncode
                if mode!="go" and case=="original":
                    with tempfile.TemporaryDirectory(prefix="scope-control-",dir=d) as inp:
                        private=Path(inp).resolve(strict=True)
                        sentinel=private/"sentinel"
                        content=b"verifier-owned sentinel\0\xff"
                        sentinel.write_bytes(content)
                        inode=sentinel.stat().st_ino
                        p=process(exe,private)
                        assert (p.returncode,p.stdout,p.stderr)==(
                            2,b"",b"panic: temporary-file profile: explicit stable canonical empty mode-0700 TMPDIR is required\n"),p
                        assert list(private.iterdir())==[sentinel] and sentinel.stat().st_ino==inode and sentinel.read_bytes()==content
                    (dest/f"{mode}-scope.stderr-first").write_bytes(p.stderr)
                    statuses["nonempty-refusal"]=p.returncode
                facts[mode]=statuses
            replay("go",ref)
            shutil.rmtree(src);ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                replay(mode,gen/"target"/mode/"go2rust-output")
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
            ledger["results"][case]=facts
        for label,code in negatives(original).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            row=json.loads(p.stderr)
            assert (row["code"],row["path"],row["detail"])==("unsupported",filename,"unsupported import os"),row
            ledger["refusals"][label]=row
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Temporary Files, wildcard/cleanup controls, real partial-write exits, and six atomic refusals.")

if __name__=="__main__":
    main()
