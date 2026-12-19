"""Test an already-built go2rust against pinned Go by Example and modern Timers controls."""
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


ORIGINAL = {"timers":"9a4f53271ce75bafb04decf8494af57b15923c17e28182beba4a7b23740a2989"}
PROFILE_REASON = ("modern timer demos require stock Go 1.26.3, module Go >=1.23, no "
                  "legacy timer default, and empty effective GOFLAGS and GOEXPERIMENT")
LEGACY_RUNTIME = b"unsupported legacy Go timer mode; this executable implements synchronous Go 1.26.3 timers only\n"
REFUSAL_REASONS = {"old-module":PROFILE_REASON, "legacy-default":PROFILE_REASON,
                   "mismatched-receive":"unsupported import time"}

def observe(slug,result,elapsed):
    status,data,err=result
    if status or err or elapsed<3.95:
        raise ValueError(f'{slug}: wrong exit or missing real bounded delay {elapsed} {result!r}')
    prefix=b"Timer 1 fired\n"
    if data not in (prefix, prefix+b"Timer 2 stopped\n", prefix+b"Timer 2 fired\n"):
        raise ValueError(f'{slug}: incorrect causal timer output {data!r}')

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
    fixture={}
    for slug,sha in ORIGINAL.items():
        original=repo / "examples" / slug / (slug+".go")
        if original.resolve(strict=True)!=original or digest(original.read_bytes())!=sha:
            raise ValueError(f'{slug}: raw SHA/path mismatch')
        fixture[slug]=original.read_bytes()
    original=fixture["timers"]
    fixture["old-module"]=original
    fixture["legacy-default"]=original
    anchor=b'\t\t<-timer2.C'
    if original.count(anchor)!=1:raise ValueError("pinned control mutation site absent")
    fixture["mismatched-receive"]=original.replace(anchor,b'\t\t<-timer1.C',1)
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
        (gp/'go.mod').write_text('module example.invalid/timedworkerproof\n\ngo '+('1.22' if slug=='old-module' else '1.26.3')+'\n'+('godebug asynctimerchan=1\n' if slug=='legacy-default' else ''))
        source_name=f'{slug}.go' if slug in ORIGINAL else 'main.go'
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
            crate = next((gen/'src'/n for n in ("lib.rs","main.rs") if (gen/'src'/n).is_file()))
            leaf=(gen/m['files'][0]['rust']).read_bytes()
            runtime=gen/'src/go_modern_timer.rs'
            if not all(x in leaf for x in (b'require_modern_runtime()',b'.stop(',b'.take_timer(',b'std::thread::sleep')) or not runtime.is_file() or b'mod go_modern_timer;' not in crate.read_bytes():
                raise ValueError(f'{slug}: missing real emitted timer operations')
            test_runner=tmp/'timer-unit-tests'
            run((rust,'--edition=2021','-Awarnings','--test',runtime,'-o',test_runner),tmp,rustenv)
            _,unit_out,_=run((test_runner,),tmp,native,sec=5)
            expected_timer_units = (
                b'owner_drop_does_not_wait_for_a_running_effect',
                b'pending_after_deadline_is_stoppable_until_consumed',
                b'each_tied_alternative_is_possible_without_consuming_the_loser',
            )
            if b'3 passed; 0 failed' not in unit_out or not all(
                b'test tests::' + name + b' ... ok' in unit_out for name in expected_timer_units
            ):
                raise ValueError(f'{slug}: runtime unit controls absent {unit_out!r}')
            (case/'timer-unit-tests.stdout').write_bytes(unit_out)
            def check(tag, binary):
                before=time.monotonic()
                status, stdout, stderr=run((binary,),tmp,native,sec=8)
                elapsed=time.monotonic()-before
                (case/f'{tag}.exit').write_text(f'{status}\n')
                (case/f'{tag}.stdout').write_bytes(stdout)
                (case/f'{tag}.stderr').write_bytes(stderr)
                observe(slug,(status,stdout,stderr),elapsed)
            for i in range(3):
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
                check(name,rbin)
                for legacy in ("1","2"):
                    result=run((rbin,),tmp,dict(native,GODEBUG="asynctimerchan="+legacy),sec=3,expect=False)
                    if result!=(2,b"",LEGACY_RUNTIME):
                        raise ValueError(f'{name}: explicit legacy runtime did not refuse {result!r}')
                    (case/f'{name}.legacy-{legacy}.stderr').write_bytes(result[2])
            records.append(dict(case=slug,status='three stock Go and both Rust profiles passed causal, timer-state and legacy runtime controls',source_sha256=digest(source)))
    (out/'summary.json').write_text(json.dumps(dict(source_mode="fixed path hash-verified snapshot", original_source_sha256=ORIGINAL, compiler=a.compiler_sha, rustc_sha256=RUSTC_SHA, rustc_vv=rust_vv.decode(), results=records),indent=2)+'\n')


if __name__=='__main__':
    main()
