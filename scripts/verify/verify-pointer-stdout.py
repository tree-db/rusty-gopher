"""Test an already-built go2rust against pinned Go by Example and pointer identity controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import runpy
import signal
import subprocess
import tempfile

UPSTREAM = "0383d41ee84bd75e07cd5603944af1613477f421"
TREE = "b2e29374077e9a7dd44729af89f35cfa415b945f"
RUSTC_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
RUSTC_VV = b"""rustc 1.93.1 (01f6ddf75 2026-02-11)
binary: rustc
commit-hash: 01f6ddf7588f42ae2d7eb0a2f21d44e8e96674cf
commit-date: 2026-02-11
host: x86_64-unknown-linux-gnu
release: 1.93.1
LLVM version: 21.1.8
"""

ORIGINAL = {"pointers":"6eb2e7177ce71a30a22246e4b63389a9d146414b7ea6d3f64ec8d61328417cfa"}
V = runpy.run_path(str(Path(__file__).with_name("verify-pointer-stdout-traces.py")))
CONTROL = {"identity-control":V["CONTROL_GO"].decode()}
REFUSE = {
    "grouped-len": 'package main\nimport "fmt"\nfunc main(){ i:=1; s:="x"; n:=(len)(s); fmt.Println(n); fmt.Println(&i) }\n',
    "effect": 'package main\nimport "fmt"\nfunc effect() int {fmt.Println("effect"); return 1}; func main(){ i:=1; fmt.Println(&i,effect()) }\n',
    "trap": 'package main\nimport "fmt"\nfunc main(){ i:=1; var nilp *int; fmt.Println(&i,*nilp) }\n',
}
REFUSAL_REASONS = {
    "grouped-len":"parenthesized builtin is not lowered with native local int pointer stdout: len",
    "effect":"scalar pointer stdout requires immutable operand evaluation over ordinary local slots or constants",
    "trap":"scalar pointer stdout requires immutable operand evaluation over ordinary local slots or constants",
}
def run(args, cwd, env, sec=45, expect=True):
    cmd = [str(x) for x in args]
    p = subprocess.Popen(cmd, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        out, err = p.communicate(timeout=sec)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(p.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        p.communicate()
        raise RuntimeError(f'timeout: {cmd[0]}')
    if expect and p.returncode != 0:
        raise RuntimeError(f'{cmd[0]} failed {p.returncode}: {err!r} {out!r}')
    return p.returncode, out, err


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("pinned_source", type=Path)
    ap.add_argument("--snapshot", action="store_true", help="verify four fixed paths and blob hashes without claiming a Git-object checkout")
    ap.add_argument("compiler", type=Path)
    ap.add_argument("compiler_sha")
    ap.add_argument("new_output", type=Path)
    a = ap.parse_args()
    repo = a.pinned_source.resolve(strict=True)
    compiler = a.compiler.resolve(strict=True)
    out = a.new_output.absolute()
    if os.path.lexists(out) or digest(compiler.read_bytes()) != a.compiler_sha:
        ap.error("output must not exist and compiler SHA must match")
    go, rust_wrapper, git = (shutil.which(x) for x in ('go','rustc','git'))
    if not go or not rust_wrapper or (not a.snapshot and not git):
        ap.error("Go and rustc must be installed; Git is required for Git-object validation")
    source_paths = {n: f'examples/{n}/{n}.go' for n in ORIGINAL}
    if a.snapshot:
        fixture = {}
        for n, rel in source_paths.items():
            path = repo / rel
            if not path.is_file() or path.resolve(strict=True) != path:
                raise ValueError(f'{n}: missing path or symlink in source snapshot')
            fixture[n] = path.read_bytes()
        source_audit = dict(mode='fixed-path source snapshot with SHA-256 verified bytes',
                            pinned_reference_commit=UPSTREAM, verified_git_tree=None)
    else:
        gitenv = dict(os.environ, GIT_NO_LAZY_FETCH='1')
        def show(*args):
            return run((git,"--no-replace-objects",*args),repo,gitenv)[1]
        if show('rev-parse',UPSTREAM+'^{tree}').strip().decode()!=TREE:
            raise ValueError('pinned tree mismatch')
        fixture = {n: show('show',f'{UPSTREAM}:{rel}') for n,rel in source_paths.items()}
        source_audit = dict(mode='Git object checkout', pinned_reference_commit=UPSTREAM,
                            verified_git_tree=TREE)
    if any(digest(fixture[n])!=h for n,h in ORIGINAL.items()):
        raise ValueError('original source SHA mismatch')
    fixture.update({n: v.encode() for n,v in CONTROL.items()})
    go_env = {k:v for k,v in os.environ.items() if k in ('HOME','PATH','GOCACHE','GOCACHEPROG','GOMODCACHE','GOGC','GOMEMLIMIT','LD_LIBRARY_PATH')}
    go_env.update(GOENV='off', GOWORK='off', GOFLAGS='', GOEXPERIMENT='', GOTOOLCHAIN='local',
                  GOPROXY='off', GOSUMDB='off', GOOS='linux', GOARCH='amd64', GOAMD64='v1',
                  GOMAXPROCS='1', CGO_ENABLED='0', GOTELEMETRY='off')
    if run((go,'version'),repo,go_env)[1].strip()!=b'go version go1.26.3 linux/amd64':
        raise ValueError('Go toolchain mismatch')
    rust=Path(run((rust_wrapper,'--print','sysroot'),repo,dict(os.environ,RUSTUP_AUTO_INSTALL='0'))[1].decode().strip())/'bin/rustc'
    rust_vv=run((rust,'-Vv'),repo,dict(os.environ,RUSTUP_AUTO_INSTALL='0'))[1]
    if rust_vv != RUSTC_VV or digest(rust.read_bytes()) != RUSTC_SHA:
        raise ValueError('actual native rustc version or binary SHA mismatch')
    out.mkdir()
    tools=out/'native-tools'
    tools.mkdir()
    for name in ('cc','gcc','as','ld','ar'):
        if tool:=shutil.which(name):
            (tools/name).symlink_to(Path(tool).resolve())
    nat={'PATH':str(tools),'HOME':str(out),'LANG':'C.UTF-8','TZ':'UTC'}
    records=[]
    for slug,source in list(fixture.items())+[(n,code.encode()) for n,code in REFUSE.items()]:
        case=out/slug
        case.mkdir()
        gp=case/'go'
        gp.mkdir()
        (gp/'go.mod').write_text('module example.invalid/channelproof\n\ngo 1.26.3\n')
        source_name=slug+'.go' if slug in ORIGINAL else 'main.go'
        (gp/source_name).write_bytes(source)
        gen=case/'generated'
        with tempfile.TemporaryDirectory(prefix='temp.',dir=case) as temp:
            tmp=Path(temp)
            env=dict(go_env,TMPDIR=temp)
            native=dict(nat,TMPDIR=temp)
            rustenv=dict(native)
            if 'LD_LIBRARY_PATH' in os.environ:
                rustenv['LD_LIBRARY_PATH']=os.environ['LD_LIBRARY_PATH']
            gbin=tmp/'go-reference'
            run((go,'build','-p','1','-buildvcs=false','-ldflags=-s -w','-o',gbin,'.'),gp,env)
            rc, stdout, stderr=run((compiler,'translate','--source',gp,'--package','.','--tests','omit','--postprocess','none','--out',gen),gp,env,expect=False)
            if slug in REFUSE:
                if rc!=2 or os.path.lexists(gen):
                    raise ValueError(f'{slug}: expected diagnosed atomic refusal; received {rc} {stdout!r} {stderr!r}')
                why=json.loads(stderr)
                reason=REFUSAL_REASONS[slug]
                if stdout or why.get('code')!='unsupported' or why.get('detail')!=reason:
                    raise ValueError(f'{slug}: expected refusal {reason!r}, got {why!r}')
                if why.get('path')!=source_name or not why.get('line') or not why.get('column'):
                    raise ValueError(f'{slug}: localized source diagnostic missing')
                (case/'refusal.txt').write_bytes(stderr)
                records.append(dict(case=slug,status='Go build only; refused atomically',reason=reason,source_sha256=digest(source)))
                continue
            if rc!=0:
                raise ValueError(f'{slug}: translation failed {rc} {stdout!r} {stderr!r}')
            m=json.loads((gen/'go2rust-manifest.json').read_bytes())
            if len(m['files'])!=1 or m['files'][0]['go']!=source_name or m['files'][0]['sha256']!=digest(source):
                raise ValueError(f'{slug}: generated manifest mismatch')
            if not (gen/m['files'][0]['rust']).is_file() or not (gen/'src/go_ptr.rs').is_file():
                raise ValueError(f'{slug}: missing generated source')
            def check(tag, result):
                status, stdout, stderr=result
                (case/f'{tag}.exit').write_text(f'{status}\n')
                (case/f'{tag}.stdout').write_bytes(stdout)
                (case/f'{tag}.stderr').write_bytes(stderr)
                if stderr:
                    raise ValueError(f'{slug} {tag}: unexpected stderr')
                V['shape'](stdout,slug=="identity-control")
            for i in range(8):
                check(f'go.{i}',run((gbin,),tmp,native,sec=8))
            for name,level in [('debug','0'),('release','3')]:
                rlib=tmp/'libgo2rust_output.rlib'
                rbin=tmp/'generated-rust'
                args=(rust,'--edition=2021','-Awarnings','-C','debuginfo=0','-C','strip=symbols','-C',f'opt-level={level}','--crate-name','go2rust_output')
                link=()
                if (gen/'src/lib.rs').is_file():
                    run((*args,'--crate-type','rlib',gen/'src/lib.rs','-o',rlib),tmp,rustenv)
                    link=('--extern',f'go2rust_output={rlib}')
                run((*args,*link,gen/'src/main.rs','-o',rbin),tmp,rustenv)
                check(name,run((rbin,),tmp,native,sec=8))
            records.append(dict(case=slug,status='8 Go runs and both native Rust profiles satisfy deterministic text and address relations',source_sha256=digest(source)))
    (out/'summary.json').write_text(json.dumps(dict(source=source_audit, original_paths=source_paths, compiler=a.compiler_sha, rustc_sha256=RUSTC_SHA, rustc_vv=rust_vv.decode(), results=records),indent=2)+'\n')


if __name__=='__main__':
    main()
