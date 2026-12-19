"""Test an already-built go2rust against pinned Go by Example and timed worker controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import select
import signal
import subprocess
import tempfile
import time

RUSTC_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
RUSTC_VV = b"""rustc 1.93.1 (01f6ddf75 2026-02-11)
binary: rustc
commit-hash: 01f6ddf7588f42ae2d7eb0a2f21d44e8e96674cf
commit-date: 2026-02-11
host: x86_64-unknown-linux-gnu
release: 1.93.1
LLVM version: 21.1.8
"""


ORIGINAL = {
    "waitgroups":"40ab445a59161f7e44990577def34722d376e00c939551a5a14552ac5e0e8ef4",
    "channel-synchronization":"2b2722c1b4005ae9ccbdff20b28dcb236c61895eefddd87f5f5b257916984f83",
}
CAPTURE_REASON = "timed WaitGroup capture requires stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG"
CAPTURE_OVERRIDES = {
    "waitgroups-lang-override": {"GOFLAGS":"-gcflags=-lang=go1.21"},
    "waitgroups-loopvar-debug": {"GOCOMPILEDEBUG":"loopvarhash=0"},
}
REFUSAL_REASONS = {
    **dict.fromkeys(CAPTURE_OVERRIDES,CAPTURE_REASON),
    "waitgroups-old-capture":"unsupported import sync",
    "waitgroups-overlong":"unsupported import sync",
    "channel-synchronization-overlong":"bounded channel proof: only stock fmt is admitted",
}
def observe(slug,result,elapsed):
    status, data, err=result
    if status or err or elapsed < 0.98:
        raise ValueError(f'{slug}: invalid native result/timing {result!r} {elapsed}')
    if slug=="channel-synchronization":
        if data != b"working...done\n":raise ValueError(f'{slug}: altered output {data!r}')
        return
    rows=data.splitlines(keepends=True)
    start=[f'Worker {i} starting\n'.encode() for i in range(1,6)]
    done=[f'Worker {i} done\n'.encode() for i in range(1,6)]
    if sorted(rows)!=sorted(start+done) or any(rows.index(l)>=rows.index(r) for l,r in zip(start,done)):
        raise ValueError(f'{slug}: worker completion not causal {data!r}')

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


def observe_open_prefix(binary, cwd, env):
    prefix=b"working..."
    p=subprocess.Popen([str(binary)],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
                       stdout=subprocess.PIPE,stderr=subprocess.PIPE,start_new_session=True)
    deadline=time.monotonic()+5
    seen=bytearray()
    try:
        while len(seen)<len(prefix):
            remaining=deadline-time.monotonic()
            if remaining<=0 or not select.select([p.stdout],[],[],remaining)[0]:
                raise ValueError("worker did not produce opening text by general process deadline")
            chunk=os.read(p.stdout.fileno(),len(prefix)-len(seen))
            if not chunk:
                raise ValueError("worker closed stdout before opening text")
            seen.extend(chunk)
        # A pending child with no suffix available proves a real intermediate
        # announcement. A single postponed write of the complete line fails
        # even if its process has not quite exited yet.
        if bytes(seen)!=prefix or p.poll() is not None or select.select([p.stdout],[],[],0)[0]:
            raise ValueError("opening text was not independently observable before completion")
        rest,err=p.communicate(timeout=max(0.01,deadline-time.monotonic()))
        return p.returncode,bytes(seen)+rest,err
    finally:
        if p.poll() is None:
            try:
                os.killpg(p.pid,signal.SIGKILL)
            except ProcessLookupError:
                pass
            p.communicate()


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("reviewed_snapshot", type=Path)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("compiler_sha")
    ap.add_argument("new_output", type=Path)
    ap.add_argument("--omit-cold-loopvar-debug", action="store_true",
                    help="record only the GOCOMPILEDEBUG control as not run for a stock-only warm cache")
    a = ap.parse_args()
    repo = a.reviewed_snapshot.resolve(strict=True)
    compiler = a.compiler.resolve(strict=True)
    out = a.new_output.absolute()
    if os.path.lexists(out) or digest(compiler.read_bytes()) != a.compiler_sha:
        ap.error("output must not exist and compiler SHA must match")
    go, rust_wrapper = (shutil.which(x) for x in ('go','rustc'))
    if not go or not rust_wrapper:
        ap.error("Go and rustc must already be installed")
    fixture={}
    for slug,sha in ORIGINAL.items():
        original=repo / "examples" / slug / (slug+".go")
        if original.resolve(strict=True)!=original or digest(original.read_bytes())!=sha:
            raise ValueError(f'{slug}: raw SHA/path mismatch')
        fixture[slug]=original.read_bytes()
    fixture["waitgroups-old-capture"]=fixture["waitgroups"]
    fixture.update(dict.fromkeys(CAPTURE_OVERRIDES,fixture["waitgroups"]))
    for slug in ORIGINAL:
        old=fixture[slug]
        if old.count(b"time.Sleep(time.Second)")!=1:
            raise ValueError("pinned single-edit site missing")
        fixture[slug+"-overlong"]=old.replace(b"time.Sleep(time.Second)",b"time.Sleep(3*time.Second)")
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
        if a.omit_cold_loopvar_debug and slug=="waitgroups-loopvar-debug":
            records.append(dict(case=slug, status="not run", source_sha256=digest(source),
                                reason="GOCOMPILEDEBUG changes standard library cache keys; stock-only warm run"))
            continue
        case=out/slug
        case.mkdir()
        gp=case/'go'
        gp.mkdir()
        (gp/'go.mod').write_text('module example.invalid/timedworkerproof\n\ngo '+('1.21' if slug=='waitgroups-old-capture' else '1.26.3')+'\n')
        source_name=f'{slug}.go' if slug in ORIGINAL else 'main.go'
        (gp/source_name).write_bytes(source)
        gen=case/'generated'
        with tempfile.TemporaryDirectory(prefix='temp.',dir=case) as temp:
            tmp=Path(temp)
            env=dict(go_env,TMPDIR=temp)
            env.update(CAPTURE_OVERRIDES.get(slug,{}))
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
            if b'std::thread::scope' not in (gen/m['files'][0]['rust']).read_bytes() or b'std::thread::sleep' not in (gen/m['files'][0]['rust']).read_bytes():
                raise ValueError(f'{slug}: missing generated source')
            def check(tag, binary):
                before=time.monotonic()
                status, stdout, stderr=(observe_open_prefix(binary,tmp,native) if slug=="channel-synchronization"
                                          else run((binary,),tmp,native,sec=5))
                elapsed=time.monotonic()-before
                (case/f'{tag}.exit').write_text(f'{status}\n')
                (case/f'{tag}.stdout').write_bytes(stdout)
                (case/f'{tag}.stderr').write_bytes(stderr)
                observe(slug,(status,stdout,stderr),elapsed)
            for i in range(4):
                check(f'go.{i}',gbin)
            for name,level in [('debug','0'),('release','3')]:
                rlib=tmp/'libgo2rust_output.rlib'
                rbin=tmp/'generated-rust'
                args=(rust,'--edition=2021','-Awarnings','-C','debuginfo=0','-C','strip=symbols','-C',f'opt-level={level}','--crate-name','go2rust_output')
                link=()
                if (gen/'src/lib.rs').is_file():
                    run((*args,'--crate-type','rlib',gen/'src/lib.rs','-o',rlib),tmp,rustenv)
                    link=('--extern',f'go2rust_output={rlib}')
                run((*args,*link,gen/'src/main.rs','-o',rbin),tmp,rustenv)
                check(name+'.0',rbin)
                check(name+'.1',rbin)
            records.append(dict(case=slug,status='all four Go and both runs/profile passed raw or causal oracle with real delay checks',source_sha256=digest(source)))
    (out/'summary.json').write_text(json.dumps(dict(source_mode="fixed path hash-verified snapshot", original_source_sha256=ORIGINAL, compiler=a.compiler_sha, rustc_sha256=RUSTC_SHA, rustc_vv=rust_vv.decode(), results=records),indent=2)+'\n')


if __name__=='__main__':
    main()
