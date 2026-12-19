"""Test an already-built go2rust against pinned Go by Example and queue controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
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
ORIGINAL = {
    "closing-channels": "b2ddb4aa5bce6a532fc9bc29e67800e1a31f8da7fb7131f4ee8bde7eecfbe15c",
    "channels": "e9e529e8e51aab0ffe37ca6a9a87c17d5c691d5d807a085f1ad70c0c5e4fd106",
    "channel-buffering": "6f79aec915ed516c6b44809d22c1a93259c4c29f6520522cf95f32c354cd9fa2",
    "channel-directions": "57f24a91827b584354f9cb0547f0d0847246ae821f7ab70c420c0829fd63c92f",
    "range-over-channels": "28b0c821c5abab03d502954325bec2ba75af27474973be9dcf5bcb9210c2fd24",
    "non-blocking-channel-operations": "6a00893632b9026bc6c2540f89fd6f09f723e2350912cebf6a7837c15feb40f4",
}
PREFIX = 'package main\nimport "fmt"\n'
CONTROL = {
    "thread-owned-string": PREFIX + r'''
func main() {
 c := make(chan string, 2)
 go func() { c <- "x\x00\xff" }()
 value := <-c
 fmt.Println(value)
}''',
    "alias-and-closed": PREFIX + r'''
func push(c chan<- string, x string) { c <- x }
func main() {
    c := make(chan string, 2)
    alias := c
    push(c, "x\x00\xff")
    push(alias, "y")
    close(alias)
    fmt.Println(<-c, <-alias, <-c)
}''',
    "selected-ready": PREFIX + r'''
func main() {
    r := make(chan int, 1)
    off := make(chan bool)
    select {
    case r <- 42: fmt.Println("sent")
    case <-off: fmt.Println("unreachable")
    default: fmt.Println("unreachable")
    }
    select {
    case n := <-r: fmt.Println(n)
    default: fmt.Println("unreachable")
    }
    close(r)
    select {
    case n := <-r: fmt.Println(n)
    default: fmt.Println("unreachable")
    }
}''',
    "same-queue-send-expression": PREFIX + r'''
func main() {
    c := make(chan string, 1)
    c <- "rotation"
    c <- <-c
    close(c)
    for item := range c { fmt.Println(item) }
}''',
}
REFUSE = {
    "worker-two-sends": 'c:=make(chan int); go func(){c<-1;c<-2}(); x:=<-c; _=x',
    "worker-unmatched": 'c:=make(chan int); other:=make(chan int); go func(){c<-1}(); x:=<-other; _=x',
    "rendezvous-send": 'c:=make(chan int); c<-1',
    "rendezvous-recv": 'c:=make(chan int); x:=<-c; _=x',
    "full-send": 'c:=make(chan int,1); c<-1; c<-2',
    "range-open": 'c:=make(chan int,1); c<-1; for item:=range c { _=item }',
    "close-alias-twice": 'c:=make(chan int,1); q:=c; close(q); close(c)',
    "closed-send": 'c:=make(chan int,1); close(c); c<-1',
    "two-ready": 'c:=make(chan int,2); c<-1; select{case <-c: case c<-2: default:}',
    "closed-select-send": 'c:=make(chan int,1); close(c); select{case c<-1: default:}',
    "side-effect-operand": 'c:=make(chan int); r:=make(chan int,1); r<-1; select{case c<- <-r: default:}',
    "goroutine": 'c:=make(chan int); go func(){c<-1}(); <-c',
    "escaped-channel": 'c:=make(chan int,1); _=[]chan int{c}',
}
REFUSAL_REASONS = {
    "close-worker-too-many": "unsupported control flow or potential channel escape",
    "close-worker-waits-before-close": "unsupported control flow or potential channel escape",
    "worker-two-sends": "unsupported control flow or potential channel escape",
    "worker-unmatched": "unsupported control flow or potential channel escape",
    "rendezvous-send": "send would panic or block",
    "rendezvous-recv": "receive would block",
    "full-send": "send would panic or block",
    "range-open": "range must drain a closed channel into one fresh local",
    "close-alias-twice": "double close would panic",
    "closed-send": "send would panic or block",
    "two-ready": "multiple select cases are ready",
    "closed-select-send": "select send on a closed channel would panic",
    "side-effect-operand": "scalar operand must be a constant, an immutable local, or a proved receive",
    "goroutine": "unsupported control flow or potential channel escape",
    "escaped-channel": "only fresh single local bindings are admitted",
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


def replace_once(source, before, after):
    if source.count(before) != 1:
        raise ValueError(f'expected exactly one pinned source edit site for {before!r}')
    return source.replace(before, after, 1)


def closing_data_capacity(source):
    capacities = re.findall(rb"(?m)^[ \t]*jobs := make\(chan int, ([0-9]+)\)[ \t]*$", source)
    if capacities not in ([b"0"], [b"5"]):
        raise ValueError("expected one pinned Closing jobs capacity (0 or 5)")
    return int(capacities[0])


def closing_variants(original):
    return {"closing-channels": original,
            "closing-rendezvous-data-buffered-ack": replace_once(
                replace_once(original, b'make(chan int, 5)', b'make(chan int, 0)'),
                b'make(chan bool)', b'make(chan bool, 1)')}


def closing_trace(result, *, data_capacity):
    if data_capacity not in (0, 5):
        raise ValueError("unknown pinned Closing data capacity")
    status, stdout, stderr = result
    rows = stdout.splitlines(keepends=True)
    sends = [f"sent job {i}\n".encode() for i in range(1, 4)]
    reads = [f"received job {i}\n".encode() for i in range(1, 4)]
    sent, drained, end = b'sent all jobs\n', b'received all jobs\n', b'received more jobs: false\n'
    if status or stderr or sorted(rows) != sorted(sends + reads + [sent, drained, end]):
        raise ValueError(f'closing trace event/exit mismatch: {result!r}')
    edges = (list(zip(sends, sends[1:]))+list(zip(reads, reads[1:]))+
             list(zip(sends, reads[1:]))+[(sends[-1], sent), (sends[-1], drained),
             (reads[-1], drained), (drained, end), (sent, end)])
    if any(rows.index(a) >= rows.index(b) for a,b in edges):
        raise ValueError(f'closing causal order changed: {result!r}')

    # The writer can finish send i+1 only after the worker accepts it.
    # With a zero-capacity jobs channel the worker cannot accept i+1 until
    # after it prints receipt i. No analogous edge exists with room for all
    # three jobs, and prints for the same rendezvous can be in either order.
    if data_capacity == 0 and any(rows.index(a) >= rows.index(b) for a,b in zip(reads, sends[1:])):
        raise ValueError(f'closing rendezvous worker print must precede next send print: {result!r}')


def closing_order_mutation_controls():
    s1, s2, s3 = (f"sent job {i}\n".encode() for i in range(1, 4))
    r1, r2, r3 = (f"received job {i}\n".encode() for i in range(1, 4))
    tail = (b'sent all jobs\n', b'received all jobs\n', b'received more jobs: false\n')
    base_first = (s1, s2, r1, r2, s3, r3)
    base_second = (s1, r1, s2, s3, r2, r3)
    all_sends_first = (s1, s2, s3, r1, r2, r3)
    checked = []
    for name, rows in (("all-sends-first", all_sends_first),
                       ("missing-R1-before-S2", base_first), ("missing-R2-before-S3", base_second)):
        trace = (0, b''.join((*rows, *tail)), b'')
        closing_trace(trace, data_capacity=5)
        try:
            closing_trace(trace, data_capacity=0)
        except ValueError as exc:
            if "rendezvous worker print" not in str(exc):
                raise
        else:
            raise ValueError(f"{name} improperly accepted at capacity zero")
        checked.append({"case": name, "buffered": "accepted", "rendezvous": "rejected"})
    for name, rows in (("sender-prints-first", (s1, r1, s2, r2, s3, r3)),
                       ("receiver-prints-first", (r1, s1, r2, s2, r3, s3))):
        trace = (0, b''.join((*rows, *tail)), b'')
        for capacity in (0, 5):
            closing_trace(trace, data_capacity=capacity)
        checked.append({"case": name, "buffered": "accepted", "rendezvous": "accepted"})
    return checked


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
    closing = fixture['closing-channels']
    fixture.update({n: v.encode() for n,v in CONTROL.items()})
    variants = closing_variants(closing)
    fixture.update(variants)
    closing_capacities = {name: closing_data_capacity(data) for name, data in variants.items()}
    if closing_capacities != {"closing-channels": 5, "closing-rendezvous-data-buffered-ack": 0}:
        raise ValueError("pinned Closing variant capacities changed")
    order_controls = closing_order_mutation_controls()
    refusals = {n:('package main\nfunc main(){'+code+'}\n').encode() for n,code in REFUSE.items()}
    refusals['close-worker-too-many'] = replace_once(closing,b'j <= 3',b'j <= 65')
    # Move the same typed ACK receive before close; do not run this program.
    refusals['close-worker-waits-before-close'] = replace_once(
        replace_once(closing,b'\t<-done\n',b''),b'\tclose(jobs)\n',b'\t<-done\n\tclose(jobs)\n')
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
    for slug,source in list(fixture.items())+list(refusals.items()):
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
            if slug in refusals:
                if rc!=2 or os.path.lexists(gen):
                    raise ValueError(f'{slug}: expected diagnosed atomic refusal; received {rc} {stdout!r} {stderr!r}')
                why=json.loads(stderr)
                reason=REFUSAL_REASONS[slug]
                if stdout or why.get('code')!='unsupported' or why.get('detail')!='bounded channel proof: '+reason:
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
            if not (gen/m['files'][0]['rust']).is_file() or not (gen/'src/go_channel.rs').is_file():
                raise ValueError(f'{slug}: missing generated source')
            expected=run((gbin,),tmp,native,sec=8)
            if slug in closing_capacities:
                closing_trace(expected, data_capacity=closing_capacities[slug])
                for i in range(1,12):
                    obs = run((gbin,),tmp,native,sec=8)
                    closing_trace(obs, data_capacity=closing_capacities[slug])
                    (case/f'go-{i}.stdout').write_bytes(obs[1])
            (case/'go.stdout').write_bytes(expected[1])
            (case/'go.stderr').write_bytes(expected[2])
            for name,level in [('debug','0'),('release','3')]:
                rlib=tmp/'libgo2rust_output.rlib'
                rbin=tmp/'generated-rust'
                args=(rust,'--edition=2021','-Awarnings','-C','debuginfo=0','-C','strip=symbols','-C',f'opt-level={level}','--crate-name','go2rust_output')
                extra=()
                if (gen/'src/lib.rs').is_file():
                    run((*args,'--crate-type','rlib',gen/'src/lib.rs','-o',rlib),tmp,rustenv)
                    extra=('--extern',f'go2rust_output={rlib}')
                run((*args,*extra,gen/'src/main.rs','-o',rbin),tmp,rustenv)
                seen=run((rbin,),tmp,native,sec=8)
                (case/f'{name}.stdout').write_bytes(seen[1])
                (case/f'{name}.stderr').write_bytes(seen[2])
                if slug in closing_capacities:
                    closing_trace(seen, data_capacity=closing_capacities[slug])
                elif seen!=expected:
                    raise ValueError(f'{slug} {name}: Go {expected!r} != Rust {seen!r}')
                if rlib.is_file():
                    rlib.unlink()
                rbin.unlink()
            records.append(dict(case=slug,status=('both native profiles satisfy causal partial order; 12 stock Go observations' if slug in closing_capacities else 'both native profiles match'),source_sha256=digest(source),stdout_sha256=digest(expected[1])))
    (out/'summary.json').write_text(json.dumps(dict(source=source_audit, original_paths=source_paths, compiler=a.compiler_sha, rustc_sha256=RUSTC_SHA, rustc_vv=rust_vv.decode(), closing_data_capacities=closing_capacities,
                                                    closing_order_controls=order_controls, results=records),indent=2)+'\n')


if __name__=='__main__':
    main()
