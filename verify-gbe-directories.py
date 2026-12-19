#!/usr/bin/env python3
"""Run unchanged Directories and private tracked-tree controls."""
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
SOURCE = "directories.go"
BLOB = "23ed14898556f48c9a5396e2808d05844bea0172"
SHA = "3d749420f9cacda2ab10eda7d96ec6afda60be05cdec596c2ee7000fe255c7be"
ORIGINAL = (
    b"Listing subdir/parent\n"
    b"  child true\n  file2 false\n  file3 false\n"
    b"Listing subdir/parent/child\n  file4 false\n"
    b"Visiting subdir\n  subdir true\n  subdir/file1 false\n"
    b"  subdir/parent true\n  subdir/parent/child true\n"
    b"  subdir/parent/child/file4 false\n"
    b"  subdir/parent/file2 false\n  subdir/parent/file3 false\n"
)
RAW = ORIGINAL.replace(b"file2 false",b"\x80 false").replace(b"file3 false",b"\xff false")
BEFORE_FIRST_LIST = b"Listing subdir/parent\n"
BEFORE_DESCENDED_FAILURE = ORIGINAL.split(b"Listing subdir/parent/child",1)[0]
PREEXISTING = {b"subdir":("dir",None),b"subdir/preexisting":("file",b"fixture sentinel\0")}
UNKNOWN = {
    b"subdir": ("dir",None), b"subdir/parent": ("dir",None),
    b"subdir/parent/untracked": ("file",b"private non-authorized sentinel\xff"),
}
DESCENDED = {
    b"subdir": ("dir",None), b"subdir/parent": ("dir",None), b"subdir/parent/child": ("dir",None),
    b"subdir/file1": ("file",b""), b"subdir/parent/file2": ("file",b""),
    b"subdir/parent/file3": ("file",b""), b"subdir/parent/child/file4": ("file",b""),
    b"subdir/parent/child/late": ("file",b"AB"),
}


def once(code, old, new):
    assert code.count(old)==1,old
    return code.replace(old,new)


def raw_names(source):
    # Insert the larger malformed byte first, after the structurally
    # different child directory was already created by the original.
    source=once(source,b'createEmptyFile("subdir/parent/file2")',br'createEmptyFile("subdir/parent/\xff")')
    source=once(source,b'createEmptyFile("subdir/parent/file3")',br'createEmptyFile("subdir/parent/\x80")')
    return once(source,b'"io/fs"',b'filesystem "io/fs"').replace(b"d fs.DirEntry",b"d filesystem.DirEntry")


def descended(source):
    return once(source,b'c, err = os.ReadDir(".")',
                       b'check(os.WriteFile("late", []byte("ABCDE"), 0644))\n\tc, err = os.ReadDir(".")')


def negatives(source):
    cases={
        "external-root": (b'os.Mkdir("subdir", 0755)',b'os.Mkdir("/subdir", 0755)'),
        "escaping-chdir": (b'os.Chdir("../../..")',b'os.Chdir("../../../..")'),
        "root-listing": (b'os.ReadDir("subdir/parent")',b'os.ReadDir(".")'),
        "unowned-listing": (b'os.ReadDir("subdir/parent")',b'os.ReadDir("subdir/other")'),
        "noncanonical-write": (b'createEmptyFile("subdir/parent/file3")',b'createEmptyFile("subdir/parent/../file3")'),
        "duplicate-write": (b'createEmptyFile("subdir/parent/file3")',b'createEmptyFile("subdir/parent/file2")'),
        "repeated-relative-cleanup-name": (b'createEmptyFile("subdir/parent/file3")',b'createEmptyFile("subdir/parent/subdir")'),
        "escaped-visitor": (b'err = filepath.WalkDir("subdir", visit)',b'callback := visit\n\terr = filepath.WalkDir("subdir", callback)'),
        "side-effectful-visitor": (b"\t\treturn err\n",b"\t\tfmt.Println(err)\n\t\treturn err\n"),
        "no-cleanup-registration": (b'defer os.RemoveAll("subdir")',b'// omitted cleanup'),
    }
    return {label:once(source,*sub) for label,sub in cases.items()}


def tree(root):
    observed={}
    for directory, dirs, files in os.walk(root,followlinks=False):
        here=Path(directory)
        for name in dirs+files:
            path=here/name
            key=os.fsencode(path.relative_to(root))
            m=path.lstat()
            if stat.S_ISDIR(m.st_mode):
                observed[key]=("dir",None)
            elif stat.S_ISREG(m.st_mode):
                assert m.st_nlink==1,(path,m)
                observed[key]=("file",path.read_bytes())
            else:
                raise AssertionError(("untracked file kind",key,m))
    return observed


def process(exe, home, tools, limit=None, tmpdir=None):
    def setup():
        resource.setrlimit(resource.RLIMIT_FSIZE,(limit,limit))
        signal.signal(signal.SIGXFSZ,signal.SIG_IGN)
    return subprocess.run((exe,),cwd=home,env={"PATH":str(tools),"TMPDIR":str(home if tmpdir is None else tmpdir),
                                             "GOTRACEBACK":"none"},
                          capture_output=True,timeout=15,umask=0o022,
                          preexec_fn=setup if limit is not None else None,restore_signals=False)


def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("verify-gbe-directories.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE (without -O)")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples"/"directories"/SOURCE).read_bytes()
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
    receipt=dict(source=SHA,blob=BLOB,upstream=PIN,results={},refusals={},
                 compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest())

    def record(label,p,expected_status,stdout,stderr,fs,want):
        assert (p.returncode,p.stdout,p.stderr)==(expected_status,stdout,stderr),(label,p)
        assert fs==want,(label,fs,want)
        (out/f"{label}.stdout").write_bytes(p.stdout)
        (out/f"{label}.stderr").write_bytes(p.stderr)
        receipt["results"][label]=dict(status=p.returncode,
            entries={name.hex():[k,None if data is None else data.hex()] for name,(k,data) in fs.items()})

    with tempfile.TemporaryDirectory(prefix="closed-owned-dirs-") as tmp:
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
            (src/"go.mod").write_text("module example.invalid/trackedowned\n\ngo 1.26.3\n")
            (src/SOURCE).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd

        def replay(exe, root_parent, label, stdout, failure=False, already=False):
            with tempfile.TemporaryDirectory(prefix="private-cwd-",dir=root_parent) as obs:
                cwd=Path(obs)
                assert cwd.stat().st_mode&0o777==0o700 and not list(cwd.iterdir())
                if already:
                    (cwd/"subdir").mkdir()
                    (cwd/"subdir"/"preexisting").write_bytes(PREEXISTING[b"subdir/preexisting"][1])
                p=process(exe,cwd,tools,2 if failure else None)
                if failure:
                    record(label,p,2,stdout,b"panic: write late: file too large\n",tree(cwd),DESCENDED)
                elif already:
                    record(label,p,2,b"",b"panic: mkdir subdir: file exists\n",tree(cwd),PREEXISTING)
                else:
                    record(label,p,0,stdout,b"",tree(cwd),{})

        for label,code,stdout,failure in (
            ("original",original,ORIGINAL,False),
            ("raw",raw_names(original),RAW,False),
            ("descended-error",descended(original),BEFORE_DESCENDED_FAILURE,True),
        ):
            d,src,gen,ref,cmd=stage(label,code)
            run(cmd,env,d)
            leaf,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert leaf["sha256"]==hashlib.sha256(code).hexdigest(),leaf
            profile=json.loads((gen/"go2rust-owned-directories-profile.json").read_bytes())
            assert profile["profile"]=="closed native owned directories",profile
            generated=(gen/leaf["rust"]).read_bytes()
            runtime=(gen/"src/go_regular_read.rs").read_bytes()
            assert b"DirectoryScope::fresh()" in generated and b"remove_dir_all" not in runtime
            assert b"std::env::set_current_dir" not in runtime
            replay(ref,d,f"{label}-go",stdout,failure)
            if label=="original":
                replay(ref,d,"preexisting-go",stdout,already=True)
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                exe=gen/"target"/mode/"go2rust-output"
                replay(exe,d,f"{label}-{mode}",stdout,failure)
                if label=="original":
                    replay(exe,d,f"preexisting-{mode}",stdout,already=True)
                    with tempfile.TemporaryDirectory(prefix="wrong-root-",dir=d) as a, \
                         tempfile.TemporaryDirectory(prefix="different-cwd-",dir=d) as b:
                        no,pwd=Path(a),Path(b)
                        (no/"untracked").write_bytes(b"outside cwd")
                        p=process(exe,pwd,tools,tmpdir=no)
                        record("non-cwd-"+mode,p,2,b"",
                               b"panic: owned directory profile: current directory must be the explicit canonical caller-owned mode-0700 TMPDIR\n",
                               tree(no),{b"untracked":("file",b"outside cwd")})
                        assert not list(pwd.iterdir())
                shutil.rmtree(gen/"target")
            (out/f"{label}-source.go.in").write_bytes(code)
            shutil.copytree(gen,out/f"{label}-rust")
            if label=="original":
                # An external insertion is outside admitted source semantics.
                # Exercise the guard in a controlled copy of actual emitted
                # Rust; the only injected operation creates a fixture sentinel.
                anchor=b"let _g_list = _g_dirs.read_dir("
                assert generated.count(anchor)==2
                at=generated.index(anchor)
                injection=br'std::fs::write("subdir/parent/untracked", b"private non-authorized sentinel\xff").unwrap();'+b'\n'
                (gen/leaf["rust"]).write_bytes(generated[:at]+injection+generated[at:])
                run(("cargo","build","--offline","--locked","--quiet"),nat,gen)
                with tempfile.TemporaryDirectory(prefix="unknown-child-",dir=d) as u:
                    cwd=Path(u)
                    p=process(gen/"target/debug/go2rust-output",cwd,tools)
                    record("unknown-child-mutant",p,2,b"",
                           b"panic: owned directory profile: untracked or replaced directory entry\n",
                           tree(cwd),UNKNOWN)
            shutil.rmtree(d)

        for label,code in negatives(original).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,check=False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diagnostic=json.loads(p.stderr)
            assert (diagnostic["code"],diagnostic["path"],diagnostic["detail"])==(
                "unsupported",SOURCE,"unsupported import io/fs"),diagnostic
            receipt["refusals"][label]=diagnostic
            shutil.rmtree(d)
    (out/"receipt.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Directories; real sorted walk, descended panic, and private cleanup controls.")


if __name__=="__main__":
    main()
