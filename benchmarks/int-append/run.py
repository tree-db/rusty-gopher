#!/usr/bin/env python3
"""Measure one pinned Go program and its outputs from two compiler revisions, with allocation counts separate from ordinary timings."""
import argparse,csv,hashlib,itertools,json,math,os,pathlib,re,shutil,statistics,subprocess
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
hp=ROOT/'upstream/xeoncross-go-heap-8c0dc85';tp=ROOT/'upstream/treedb-colsimd-22da8809'
manifests={'heap':'d8ef42412932a54279d2f99282ac21834482089117c1ca5884b24a8f9babeb12','bitmap':'138dd5254c72be1ac2832727da5bc737fc41ab49cb5ddea65dbe94a2e76851ac'}
snapshot(hp,hp/'SHA256SUMS',manifests['heap'],w/'heap-src')
snapshot(tp,ROOT/'oracle/treedb-colsimd/sources.sha256',manifests['bitmap'],w/'bitmap-src')
(w/'bitmap-src/go.mod').write_text('module treedb.dev\n\ngo 1.26.0\n')
bins={};cids={}
for app in ('minheap','maxheap','bitmap'):
    isbm=app=='bitmap';template='bitmap' if isbm else 'heap';src=w/(template+'-src');pkg='./internal/colsimd' if isbm else './'+app
    flag='go1.26.3-linux-amd64-v1-heap'+('-purego' if isbm else '')
    extra={'GOFLAGS':'-tags=purego'} if isbm else {}
    cmd=src/'cmd'/app;cmd.mkdir(parents=True)
    (cmd/'main.go').write_text((P/(template+'.go.in')).read_text().replace('PACKAGE',app))
    native=w/(app+'-go');run(['go','build','-p','1','-trimpath','-buildvcs=false','-gcflags=all=-d=variablemakethreshold=0','-o',native,'./cmd/'+app],src,extra)
    for mode in ('time','alloc'):bins[app,'go',mode]=native
    for k in ('before','after'):
        c=getattr(a,k).resolve();cids[k]=sha(c);out=w/(app+'-'+k);run([c,'translate','--source',src,'--package',pkg,'--tests','omit','--postprocess','none','--append-profile',flag,'--out',out],local=extra)
        mod,=re.findall(r'pub mod (p_[0-9a-f]+)',(out/'src/lib.rs').read_text())
        (out/'src/bin').mkdir();(out/'src/bin/paired.rs').write_text((P/'allocator.rs.in').read_text()+(P/(template+'.rs.in')).read_text().replace('MODULE',mod))
        with (out/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc=[]\n')
        for mode in ('time','alloc'):
            run(['cargo','build','--quiet','--offline','--locked','--release','--bin','paired',*(['--features','count-alloc'] if mode=='alloc' else [])],out)
            dest=w/(app+'-'+k+'-'+mode);shutil.copy2(out/'target/release/paired',dest);bins[app,k,mode]=dest
        shutil.rmtree(out/'target')
os.sched_setaffinity(0,{a.cpu})
names=('go','before','after');orders=list(itertools.permutations(names))
with (w/'raw.csv').open('w',newline='') as raw,(w/'summary.csv').open('w',newline='') as sm:
    logs=csv.writer(raw,lineterminator='\n');stat=csv.writer(sm,lineterminator='\n');logs.writerow(['app','case','mode','round','position','lane','calls','total','checksum']);stat.writerow(['app','case','mode',*names])
    for app in ('minheap','maxheap','bitmap'):
        for case in (('sparse','mixed','dense','mixed-grow') if app=='bitmap' else (1000,32768)):
            for mode in ('time','alloc'):
                nominal=({'sparse':16000,'mixed':1800,'dense':600,'mixed-grow':1500}[case]) if app=='bitmap' else 200000
                n=max(100,int(a.scale*nominal)) if mode=='time' else (200 if app=='bitmap' else 8192)
                rounds=a.rounds if mode=='time' else 3
                result={k:[] for k in names};expected=None
                for i in range(-1,rounds):
                    for pos,k in enumerate(orders[i%6]):
                        total,cs=map(int,run([bins[app,k,mode],case,n,mode]).split())
                        if expected is None:expected=cs
                        if cs!=expected:raise SystemExit(('checksum mismatch',app,case,mode,cs,expected))
                        if i>=0:result[k].append(total/n);logs.writerow([app,case,mode,i,pos,k,n,total,cs])
                med=[round(statistics.median(result[k]),3) for k in names]
                if mode=='alloc' and case!='mixed-grow' and any(result['after']):raise SystemExit(('candidate allocated with spare space',app,case,result['after']))
                stat.writerow([app,case,mode,*med]);raw.flush();sm.flush();print(app,case,mode,*med,flush=True)
(w/'environment.json').write_text(json.dumps(dict(cpu=a.cpu,model=next(l.split(':',1)[1].strip() for l in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),go=go,rust=rust,rounds=a.rounds,scale=a.scale,manifests=manifests,compiler_sha256=cids),indent=2)+'\n')
