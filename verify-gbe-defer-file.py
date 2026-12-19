#!/usr/bin/env python3
"""Replay only the pinned Defer lesson and bounded owner-shaped controls."""
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import stat
import sys
import tempfile

if not __debug__:
    raise SystemExit("verify-gbe-defer-file.py requires assertions enabled")
SHARED = runpy.run_path(str(Path(__file__).with_name("verify-gbe-writing-files.py")))
run, process, PIN = (SHARED[x] for x in ("run", "process", "PIN"))
SHA = "ab32212541effa44f926787c6fabd6ce979926e8179ef873a4f0cb02a1fd5e42"
BLOB = "12fdae90a5cf92e1baf789000094bbbcdfef1a67"


def mutate(src, old, new):
    assert src.count(old) == 1, old
    return src.replace(old, new)


def variant(src):
    for old, new in (
        (b'"fmt"', b'printer "fmt"'),
        (b'"os"', b'files "os"'),
        (b'"path/filepath"', b'paths "path/filepath"'),
        (b'fmt.', b'printer.'),
        (b'os.', b'files.'),
        (b'filepath.', b'paths.'),
        (b'createFile(', b'openOne('),
        (b'writeFile(', b'writeOne('),
        (b'closeFile(', b'closeOne('),
        (b'"defer.txt"', b'"raw-leaf"'),
        (b'"creating"', br'"opening\xFF"'),
        (b'"writing"', b'"attempt"'),
        (b'"closing"', b'"release"'),
        (b'"data"', br'"raw\xFF\x00\r"'),
    ):
        assert old in src, old
        src = src.replace(old, new)
    return src


def negatives(src):
    changes = (
        ("missing-defer", b"defer closeFile(f)", b"closeFile(f)"),
        ("owner-alias", b"defer closeFile(f)", b"alias := f\n\tdefer closeFile(alias)"),
        ("foreign-owner", b'fmt.Fprintln(f, "data")', b'_ = f; fmt.Fprintln(os.Stdout, "data")'),
        ("checked-write", b'fmt.Fprintln(f, "data")',
            b'if _, err := fmt.Fprintln(f, "data"); err != nil { panic(err) }'),
        ("not-close", b"err := f.Close()", b"err := f.Sync()"),
        ("nonleaf", b'"defer.txt"', b'"dir/defer.txt"'),
        ("tail-effect", b'\n\twriteFile(f)\n}', b'\n\twriteFile(f)\n\tfmt.Println("after")\n}'),
    )
    return {label: mutate(src,a,b) for label,a,b in changes}


def verify_case(exe, work, dest, leaf, stdout, content):
    result = {}
    dest.mkdir(parents=True)
    for row, lim in (("normal",None), ("ignored-partial-write",2), ("ignored-zero-write",0)):
        with tempfile.TemporaryDirectory(prefix="private-defer-output-",dir=work) as path:
            fresh = Path(path)
            assert fresh.stat().st_mode & 0o777 == 0o700 and not list(fresh.iterdir())
            p = process(exe,fresh,lim)
            assert (p.returncode,p.stdout,p.stderr) == (0,stdout,b""), (row,p)
            assert [x.name for x in fresh.iterdir()] == [leaf]
            f = fresh/leaf
            m = f.lstat()
            assert stat.S_ISREG(m.st_mode) and m.st_nlink == 1 and m.st_mode & 0o777 == 0o644
            expected = content if lim is None else content[:lim]
            actual = f.read_bytes()
            assert actual == expected, (row, actual, expected)
        out = dest/row; out.mkdir()
        (out/"stdout").write_bytes(p.stdout)
        (out/"stderr").write_bytes(p.stderr)
        (out/"leaf.data").write_bytes(actual)
        result[row] = {"status":p.returncode,"mode":"0644","bytes":len(actual),"stdout_sha256":hashlib.sha256(p.stdout).hexdigest()}
    return result


def no_clobber(exe, work):
    result = {}
    for kind in ("regular","symlink","hardlink"):
        with tempfile.TemporaryDirectory(prefix="immutable-defer-sentinel-",dir=work) as dir_:
            base = Path(dir_)
            private = base/"output"; private.mkdir(mode=0o700)
            protected = base/"protected"
            content = b"synthetic do not overwrite\0\xff"
            protected.write_bytes(content)
            leaf = private/"defer.txt"
            if kind == "symlink":
                leaf.symlink_to(protected)
            elif kind == "hardlink":
                os.link(protected,leaf)
            else:
                leaf.write_bytes(content)
            before = leaf.lstat()
            p = process(exe,private)
            after = leaf.lstat()
            assert (p.returncode,p.stdout,p.stderr) == (
                2,b"",b"panic: regular-file write profile: TMPDIR must be empty\n"), (kind,p)
            assert [x.name for x in private.iterdir()] == ["defer.txt"]
            assert (before.st_ino,before.st_mode,before.st_nlink)==(after.st_ino,after.st_mode,after.st_nlink)
            assert leaf.read_bytes() == protected.read_bytes() == content
            result[kind] = {"status":2,"sentinel_unchanged":True}
    return result


def main():
    if len(sys.argv) not in (4,5):
        raise SystemExit("verify-gbe-defer-file.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE [BASELINE_COMPILER]")
    compiler, repo = (Path(s).resolve(strict=True) for s in sys.argv[1:3])
    old = Path(sys.argv[4]).resolve(strict=True) if len(sys.argv) == 5 else None
    out = Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original = (repo/"examples/defer/defer.go").read_bytes()
    assert hashlib.sha256(original).hexdigest() == SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest() == BLOB
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),os.environ,repo).stdout.strip().decode() == PIN
    env = {k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    rust_version=run((rust/"rustc","--version"),env,repo).stdout.strip()
    assert rust_version.split()[1] == b"1.93.1"
    compiler_version=run(("go","version","-m",compiler),env,repo).stdout.splitlines()[0].split()[-1]
    assert compiler_version == b"go1.26.3"
    out.mkdir()
    record={"upstream":PIN,"blob":BLOB,"sha256":SHA,"go":"go1.26.3 linux/amd64 v1",
            "rustc":rust_version.decode(),"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),
            "cases":{},"refusals":{}}
    with tempfile.TemporaryDirectory(prefix="verify-closed-defer-") as work:
        root=Path(work); tools=root/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native=dict(PATH=str(tools),HOME=work,CARGO_HOME=work+"/cargo",CARGO_NET_OFFLINE="true",
                    CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label, data):
            d=root/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/closeddefer\n\ngo 1.26.3\n")
            (src/"defer.go").write_bytes(data)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        cases={
            "original":(original,"defer.txt",b"creating\nwriting\nclosing\n",b"data\n"),
            "renamed-raw":(variant(original),"raw-leaf",b"opening\xff\nattempt\nrelease\n",b"raw\xff\0\r\n"),
        }
        for name,(data,leaf,stdout,content) in cases.items():
            d,src,gen,ref,cmd=stage(name,data)
            if old and name=="original":
                old_out=d/"old-rust"
                p=run((old,*cmd[1:-1],old_out),env,d,False)
                assert p.returncode == 2 and not os.path.lexists(old_out), p
                record["baseline"]={"compiler_sha256":hashlib.sha256(old.read_bytes()).hexdigest(),
                                    "refusal":json.loads(p.stderr)}
            run(cmd,env,d)
            f,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert f["sha256"] == hashlib.sha256(data).hexdigest()
            code=(gen/f["rust"]).read_bytes()
            markers=(b"::PrivateOutput::fresh()",b"::write_stdout(",b".create_deferred(",
                     b".write_ignored(",b".close_checked()")
            where=[code.index(x) for x in markers]
            assert where==sorted(where) and code.count(b"::write_stdout(")==3 and b".write_checked(" not in code
            io=(gen/"src/go_regular_read.rs").read_bytes()
            assert b".create_new(true)" in io and b".truncate(" not in io[io.index(b"struct PrivateOutput"):]
            assert (gen/"go2rust-deferred-regular-file-profile.json").is_file()
            dst=out/name; dst.mkdir(); (dst/"source.go.in").write_bytes(data)
            row={"go":verify_case(ref,d,dst/"go",leaf,stdout,content)}
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),native,gen)
                exe=gen/"target"/mode/"go2rust-output"
                row[mode]=verify_case(exe,d,dst/mode,leaf,stdout,content)
                assert row[mode]==row["go"]
                if name=="original":
                    row[mode+"-reject-existing"]=no_clobber(exe,d)
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dst/"rust")
            record["cases"][name]=row

        for label,code in negatives(original).items():
            d,_,gen,ref,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert diag["code"]=="unsupported" and diag["path"]=="defer.go",diag
            record["refusals"][label]=diag
            ref.unlink()
    (out/"receipt.json").write_text(json.dumps(record,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Defer and renamed raw control, real full/partial/zero writes, checked close ordering, no clobber, seven refusals")


if __name__=="__main__":
    main()
