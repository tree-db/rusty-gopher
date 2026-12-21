# Tests below exercise only successful, terminating programs; no generated code opens a network or file.
import argparse, hashlib, json, os, pathlib, runpy, shutil, subprocess, tempfile
P = pathlib.Path
PIN = "690f0d35dac9b6643165724c29f0b2176a4dae8977f30ce73c2457588d265a51"

def save_streams(prefix, status, stdout, stderr):
    if prefix is None:
        return
    prefix.with_suffix(".exit-status").write_text(f"{status}\n", encoding="ascii")
    oversize = {}
    for suffix, data in (("stdout", stdout), ("stderr", stderr)):
        if len(data) <= 128 * 1024:
            prefix.with_suffix("." + suffix).write_bytes(data)
        else:
            oversize[suffix] = {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}
    if oversize:
        prefix.with_suffix(".omitted.json").write_text(json.dumps(oversize) + "\n", encoding="ascii")
        raise RuntimeError("stock stream exceeds its evidence budget")


def run(cmd, cwd, env, *, check=True, timeout=90, proof=None):
    try:
        r = subprocess.run(list(map(str,cmd)), cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        save_streams(proof, "timeout", exc.stdout or b"", exc.stderr or b"")
        raise
    except OSError:
        save_streams(proof, "not-started", b"", b"")
        raise
    save_streams(proof, r.returncode, r.stdout, r.stderr)
    if check and r.returncode:
        raise RuntimeError(f"{cmd[0]} failed ({r.returncode}): {r.stderr.decode(errors='replace')[:1600]}")
    return (r.returncode,r.stdout,r.stderr)


def stock_snapshot(base, generated, proof):
    # Existing first-party receipt copier: bounded, non-following regular
    # files only. Nothing from the output tree is directly uploaded.
    helpers = runpy.run_path(str(P(__file__).with_name("verify-serial-int-pipeline.py")))
    archive_type = helpers["ProjectEvidence"]
    directory = proof / "project"
    archive = archive_type(directory)
    try:
        archive.snapshot(base, generated.name)
    finally:
        rows = [{"path": name, "sha256": hashlib.sha256((directory / name).read_bytes()).hexdigest()}
                for name in sorted(archive.files)]
        (proof / "project-files.json").write_text(json.dumps(rows, indent=2) + "\n", encoding="ascii")
    return archive_type, rows


def stock_crate(base, proof, archive_type, rows):
    directory = proof / "project"
    manifest = json.loads((directory / "go2rust-manifest.json").read_bytes())
    assert manifest["schema"] == "go2rust-manifest/v1", manifest
    row, = manifest["files"]
    assert (row["go"], row["rust"], row["sha256"], row["role"]) == (
        "main.go", "src/ported/main.rs", PIN, "production"), row
    assert {"Cargo.toml", "Cargo.lock", row["rust"]} <= {item["path"] for item in rows}
    target = base / "go-free-stock"
    copy = archive_type(target)
    copy.snapshot(proof, directory.name)
    assert sorted(copy.files) == [item["path"] for item in rows]
    for item in rows:
        assert hashlib.sha256((target / item["path"]).read_bytes()).hexdigest() == item["sha256"]
    return target

def source(kind,cap,op):
    # Two causally ordered observations: one from the worker before the signal,
    # another after the sole receive on the main goroutine.
    transfer = "close(ready)" if op=="close" else "ready <- "+kind+"{}"
    return ('package main\nimport "fmt"\nfunc main(){\nready:=make(chan '+kind+','+str(cap)+')\ngo func(){ fmt.Println("published"); '+transfer+' }()\n<-ready\nfmt.Println("observed")\n}\n').encode()
def main():
    ap=argparse.ArgumentParser()
    ap.add_argument('--go', type=P, required=True); ap.add_argument('--rust-bin',type=P,required=True); ap.add_argument('--compiler',type=P); ap.add_argument('--tmp',type=P,required=True)
    ap.add_argument('--mode', choices=['native','baseline','candidate'], required=True)
    ap.add_argument('--stock-evidence', type=P)
    a=ap.parse_args(); go=a.go.resolve(); rust=a.rust_bin.resolve(); a.tmp.mkdir(parents=True,exist_ok=True)
    if a.stock_evidence is not None:
        if a.mode == 'baseline':
            ap.error('--stock-evidence requires native or candidate mode')
        a.stock_evidence.mkdir(mode=0o700)
    env=dict(os.environ, PATH=str(go.parent)+':'+str(rust)+':/usr/bin:/bin', GOTOOLCHAIN='local', GOMAXPROCS='1', GOFLAGS='-p=1',GOPROXY='off',GOENV='off',GOWORK='off',GOSUMDB='off', GOEXPERIMENT='', CGO_ENABLED='0', GOOS='linux', GOARCH='amd64')
    assert 'go1.26.3 linux/amd64' in run([go,'version'],a.tmp,env)[1].decode()
    official=go.parent.parent/'test/chan/zerosize.go'
    bb=official.read_bytes(); assert hashlib.sha256(bb).hexdigest()==PIN
    cases=[('go-testdir-chan-zerosize',bb,b'')]
    for kind,tag in [('struct{}','struct'),('[0]byte','array')]:
        for cap in (0,1):
            for op in ('send','close'):
                cases.append((f'{tag}-{cap}-{op}',source(kind,cap,op),b'published\nobserved\n'))
    results=[]
    with tempfile.TemporaryDirectory(prefix='unit-signals-',dir=a.tmp) as name:
        root=P(name)
        # Build emitted Rust with a PATH containing cargo/rustc and the native
        # linker only. No go binary, source checkout, or network is needed.
        nopath=root/'nogopath';nopath.mkdir()
        for prog in ('cc','gcc','as','ld','ar','ranlib'):
            v=shutil.which(prog,path='/usr/bin:/bin')
            if v: (nopath/prog).symlink_to(v)
        rustenv=dict(os.environ,PATH=str(rust)+':'+str(nopath),CARGO_HOME=str(root/'cargo-home'),CARGO_NET_OFFLINE='true',CARGO_BUILD_JOBS='1',RUSTC=str(rust/'rustc'),RUSTFLAGS='-Awarnings')
        assert shutil.which('go',path=rustenv['PATH']) is None
        if a.mode=='candidate':
            assert 'rustc 1.93.1 ' in run([rust/'rustc','--version'],root,rustenv)[1].decode()
        for tag,src,expected in cases:
            base=root/tag; gp=base/'go';gp.mkdir(parents=True)
            (gp/'go.mod').write_text('module example.invalid/signals\n\ngo 1.26\n')
            (gp/'main.go').write_bytes(src)
            stock = a.stock_evidence if tag == 'go-testdir-chan-zerosize' else None
            def receipt(name):
                return stock / name if stock is not None else None
            if a.mode=='native':
                run([go,'build','-o',base/'gonative','.'],gp,env)
                out=run([base/'gonative'],base,env,timeout=5,proof=receipt("go-run"))
                assert out==(0,expected,b''),(tag,out)
                results.append([tag,'native Go',len(out[1])]);continue
            gen=base/'generated'
            try:
                out=run([a.compiler.resolve(),'translate','--source',gp,'--package','.','--tests','omit','--postprocess','none','--out',gen],gp,env,check=False)
            finally:
                if stock is not None:
                    archive_type, rows = stock_snapshot(base, gen, stock)
            if a.mode=='baseline':
                if out[0]==0 or gen.exists(): raise AssertionError((tag,out))
                why=json.loads(out[2].decode().strip().splitlines()[-1])
                actual = "bounded channel proof: "+("only fresh single local bindings are admitted" if tag=="go-testdir-chan-zerosize" else "only builtin string, bool and int values are admitted")
                assert why.get("code")=="unsupported" and why.get("detail")==actual and why.get("path")=="main.go", (tag,why)
                results.append([tag,'baseline refused',why['detail']]);continue
            if out[0]!=0: raise AssertionError((tag,out))
            mapped = stock / "project" if stock is not None else gen
            emitted='\n'.join(p.read_text() for p in (mapped/'src'/'ported').rglob('*.rs'))
            if expected:
                assert 'std::thread::scope' in emitted and 'sync_channel' in emitted
                assert ('drop(_g_tx)' in emitted)==tag.endswith('close')
            else: assert emitted.count('std::sync::mpsc::sync_channel')==4
            # Remove only the private, just-created Go fixture directory.
            shutil.rmtree(gp)
            locked = []
            if stock is not None:
                gen = stock_crate(base, stock, archive_type, rows)
                locked = ["--locked"]
            for profile,flag in [('debug',[]),('release',['--release'])]:
                c=run([rust/'cargo','build','--offline',*locked,'--message-format=json',*flag],gen,rustenv)
                exe=[json.loads(x)['executable'] for x in c[1].splitlines() if json.loads(x).get('executable')]
                assert len(exe)==1,exe
                o=run([exe[0]],base,rustenv,timeout=5,proof=receipt(profile+"-run"))
                assert o==(0,expected,b''),(tag,profile,o)
                results.append([tag,profile,len(o[1])])
    print(json.dumps(results))
if __name__=='__main__':main()
