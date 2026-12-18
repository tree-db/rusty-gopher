#!/usr/bin/env python3
"""Measure one pinned Go program and its outputs from two compiler revisions, with allocation counts separate from ordinary timings."""
import argparse,hashlib,json,math,os,pathlib,re,shutil,subprocess
P=pathlib.Path(__file__).resolve().parent;ROOT=P.parent.parent
parser=argparse.ArgumentParser(description=__doc__)
for k in ('before','after','out'):parser.add_argument('--'+k,type=pathlib.Path,required=True)
parser.add_argument('--cpu',type=int,default=min(os.sched_getaffinity(0)))
parser.add_argument('--rounds',type=int,default=7)
parser.add_argument('--scale',type=float,default=1.0,help='scale timed calls, not logical work per call')
a=parser.parse_args()
if a.cpu not in os.sched_getaffinity(0) or a.rounds<3 or not math.isfinite(a.scale) or a.scale<=0:parser.error('allowed CPU, >=3 rounds and positive scale required')
w=a.out.resolve();w.mkdir(exist_ok=False)
env=dict(os.environ, GOENV='off',GOWORK='off',GOFLAGS='',GOEXPERIMENT='',GOAMD64='v1',CGO_ENABLED='0',GOMAXPROCS='1',GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',CARGO_INCREMENTAL='0',CARGO_BUILD_JOBS='1')
for k in ('RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR','GODEBUG','GOCOMPILEDEBUG'):env.pop(k,None)
def run(cmd,cwd=w,local=None):
    return subprocess.check_output([str(c) for c in cmd],cwd=cwd,env=env if local is None else dict(env,**local),text=True).strip()
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
go=run(['go','version']);rust=run(['rustc','--version'])
if 'go1.26.3 linux/amd64' not in go or rust.split()[1]!='1.93.1':raise SystemExit('requires Go1.26.3 linux/amd64 and Rust1.93.1')
def snapshot(origin,manifest,expected,dest):
    raw=manifest.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=expected: raise SystemExit('unexpected source manifest: '+str(manifest))
    dest.mkdir()
    for line in raw.decode().splitlines():
        d,rel=line.split(None,1); data=(origin/rel).read_bytes()
        if hashlib.sha256(data).hexdigest()!=d:raise SystemExit('checksum mismatch: '+rel)
        f=dest/rel;f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(data);f.chmod(0o444)
src=w/'source'
manifest=ROOT/'oracle/go-glob/sources.sha256'
snapshot(ROOT/'upstream/go-glob-51a8f68',manifest,'481d5f02e5dc6a58565e3f32478b03e8ab079eccd6f2d64d3a9157f25342e83b',src)
manifests={'glob':'481d5f02e5dc6a58565e3f32478b03e8ab079eccd6f2d64d3a9157f25342e83b'}
work=src/'cmd/bench';work.mkdir(parents=True);shutil.copyfile(P/'main.go.in',work/'main.go')
bins={};cids={}
native=w/'go';run(['go','build','-p','1','-trimpath','-buildvcs=false','-o',native,'./cmd/bench'],src)
for mode in ('time','alloc'):bins['go',mode]=native
for k in ('before','after'):
    c=getattr(a,k).resolve();cids[k]=sha(c);out=w/k
    run([c,'translate','--source',src,'--package','.','--tests','omit','--postprocess','none','--out',out])
    mod,=re.findall(r'pub mod (p_[0-9a-f]+)',(out/'src/lib.rs').read_text())
    (out/'src/bin').mkdir();(out/'src/bin/paired.rs').write_text((P/'allocator.rs.in').read_text()+(P/'main.rs.in').read_text().replace('MODULE',mod))
    with (out/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc=[]\n')
    for mode in ('time','alloc'):
        run(['cargo','build','--quiet','--offline','--locked','--release','--bin','paired',*(['--features','count-alloc'] if mode=='alloc' else [])],out)
        dest=w/(k+'-'+mode);shutil.copy2(out/'target/release/paired',dest);bins[k,mode]=dest
    shutil.rmtree(out/'target')
if len({sha(bins[k,'time']) for k in ('before','after')})!=2:raise SystemExit('timed executables are identical')
import importlib.util
spec=importlib.util.spec_from_file_location('paired_processes',ROOT/'benchmarks/tools/paired_processes.py')
runner=importlib.util.module_from_spec(spec);spec.loader.exec_module(runner)
plan={case:(max(100,int(a.scale*(20000 if case=='long' else 180000))),8192)
      for case in ('mixed','positive','long','literal','star','raw')}
runner.measure(w,a.cpu,'glob',plan,a.rounds,bins,run)
(w/'environment.json').write_text(json.dumps(dict(cpu=a.cpu,model=next(l.split(':',1)[1].strip() for l in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),go=go,rust=rust,rounds=a.rounds,scale=a.scale,manifests=manifests,compiler_sha256=cids),indent=2)+'\n')
