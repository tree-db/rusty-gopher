"""Test an already-built go2rust against pinned Go by Example and atomic group controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile

RUSTC_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
RUSTC_VV = b"""rustc 1.93.1 (01f6ddf75 2026-02-11)
binary: rustc
commit-hash: 01f6ddf7588f42ae2d7eb0a2f21d44e8e96674cf
commit-date: 2026-02-11
host: x86_64-unknown-linux-gnu
release: 1.93.1
LLVM version: 21.1.8
"""


ORIGINAL_SHA = "77f8807f9aef698f9f459ba4d9da3db32ebc66be80ad264055ec28237310b600"
ORIGINAL_PATH = "examples/atomic-counters/atomic-counters.go"
WORKSHEET = b"""package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
 var ops atomic.Uint64
 var wg sync.WaitGroup
 for range WORKERS {wg.Go(func(){for range STEPS {ops.Add(DELTA)}})}
 wg.Wait()
 fmt.Println("ops:", ops.Load())
}
"""
EXPECTED = {"original": b"ops: 50000\n", "wrap": b"ops: 18446744073709551614\n", "zero": b"ops: 0\n"}
REFUSAL_REASONS = dict.fromkeys(("too-many-workers","extra-worker-effect","early-load","named-stringer-label"), "unsupported import sync")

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
    ap.add_argument("reviewed_snapshot", type=Path)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("compiler_sha")
    ap.add_argument("new_output", type=Path)
    a = ap.parse_args()
    repo = a.reviewed_snapshot.resolve(strict=True)
    compiler = a.compiler.resolve(strict=True)
    out = a.new_output.absolute()
    if os.path.lexists(out) or digest(compiler.read_bytes()) != a.compiler_sha:
        ap.error("output must not exist and compiler SHA must match")
    go, rust_wrapper = (shutil.which(x) for x in ('go','rustc'))
    if not go or not rust_wrapper:
        ap.error("Go and rustc must already be installed")
    original = repo / ORIGINAL_PATH
    if original.resolve(strict=True) != original or digest(original.read_bytes()) != ORIGINAL_SHA:
        raise ValueError("fixed upstream relative path/source SHA mismatch")
    def sample(workers, steps, delta):
        return WORKSHEET.replace(b'WORKERS',workers).replace(b'STEPS',steps).replace(b'DELTA',delta)
    trivial = sample(b'2',b'1',b'1')
    fixture = {"original":original.read_bytes(), "wrap":sample(b'2',b'1',b'18446744073709551615'),
               "zero":sample(b'0',b'2',b'1'), "too-many-workers":sample(b'65',b'1',b'1'),
               "extra-worker-effect":trivial.replace(b'ops.Add(1)', b'ops.Add(1);fmt.Println("side effect")'),
               "early-load":trivial.replace(b' wg.Wait()', b' fmt.Println(ops.Load())\n wg.Wait()'),
               "named-stringer-label":trivial.replace(b'func main()', b'type label string\nfunc (label) String() string {return "changed:"}\nfunc main()').replace(b'"ops:"',b'label("ops:")')}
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
    for slug,source in fixture.items():
        case=out/slug
        case.mkdir()
        gp=case/'go'
        gp.mkdir()
        (gp/'go.mod').write_text('module example.invalid/atomicproof\n\ngo 1.26.3\n')
        source_name=Path(ORIGINAL_PATH).name if slug=='original' else 'main.go'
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
            if slug in REFUSAL_REASONS:
                if rc!=2 or os.path.lexists(gen):
                    raise ValueError(f'{slug}: expected diagnosed atomic refusal; received {rc} {stdout!r} {stderr!r}')
                why=json.loads(stderr)
                reason=REFUSAL_REASONS[slug]
                if stdout or why.get('code')!='unsupported' or (reason is not None and why.get('detail')!=reason):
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
            if b'std::thread::scope' not in (gen/m['files'][0]['rust']).read_bytes() or b'Ordering::SeqCst' not in (gen/m['files'][0]['rust']).read_bytes():
                raise ValueError(f'{slug}: missing generated source')
            def check(tag, result):
                status, stdout, stderr=result
                (case/f'{tag}.exit').write_text(f'{status}\n')
                (case/f'{tag}.stdout').write_bytes(stdout)
                (case/f'{tag}.stderr').write_bytes(stderr)
                if status or stderr or stdout != EXPECTED[slug]:
                    raise ValueError(f'{slug} {tag}: unexpected raw result {result!r}')
            check('go',run((gbin,),tmp,native,sec=8))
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
            records.append(dict(case=slug,status='Go and both Rust profiles match exact expected bytes',source_sha256=digest(source)))
    (out/'summary.json').write_text(json.dumps(dict(source_mode="fixed path hash-verified snapshot", source_path=ORIGINAL_PATH, source_sha256=ORIGINAL_SHA, compiler=a.compiler_sha, rustc_sha256=RUSTC_SHA, rustc_vv=rust_vv.decode(), results=records),indent=2)+'\n')


if __name__=='__main__':
    main()
