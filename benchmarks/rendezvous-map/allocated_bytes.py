"""Measure allocator byte traffic separately on artifacts emitted by run.py.
This is bytes requested from alloc/alloc_zeroed/realloc, not RSS or live size.
"""
import argparse,csv,itertools,os,shutil,statistics,subprocess
from pathlib import Path

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--run',type=Path,required=True);p.add_argument('--out',type=Path,required=True)
a=p.parse_args();run=a.run.resolve();out=a.out.resolve();out.mkdir(exist_ok=False)
env=dict(os.environ,GOMAXPROCS='1',GOENV='off',GOWORK='off',GOFLAGS='',GOEXPERIMENT='',GOAMD64='v1',CGO_ENABLED='0',GOTOOLCHAIN='local',GOPROXY='off',CARGO_INCREMENTAL='0',CARGO_BUILD_JOBS='1')
for k in ('RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR','GODEBUG'):env.pop(k,None)
def execute(args,cwd):return subprocess.check_output([str(x) for x in args],cwd=cwd,env=env,text=True).strip()
def replace(path,old,new,count=1):
 s=path.read_text()
 if s.count(old)!=count:raise SystemExit('unexpected counter or driver layout in '+str(path))
 path.write_text(s.replace(old,new))
if 'go1.26.3 linux/amd64' not in execute(['go','version'],out) or execute(['rustc','--version'],out).split()[1]!='1.93.1':raise SystemExit('unexpected toolchain')
src=out/'source';shutil.copytree(run/'source',src);replace(src/'cmd/bench/main.go','m2.Mallocs-m1.Mallocs','m2.TotalAlloc-m1.TotalAlloc')
bins={'go':out/'go'};execute(['go','build','-p','1','-trimpath','-buildvcs=false','-gcflags=all=-d=variablemakethreshold=0','-o',bins['go'],'./cmd/bench'],src)
for lane in ('before','after'):
 r=out/lane;shutil.copytree(run/lane,r,ignore=shutil.ignore_patterns('target'))
 f=r/'src/bin/paired.rs'
 replace(f,'N.fetch_add(1,Relaxed);unsafe{System.alloc(l)}','N.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc(l)}')
 replace(f,'N.fetch_add(1,Relaxed);unsafe{System.alloc_zeroed(l)}','N.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc_zeroed(l)}')
 replace(f,'N.fetch_add(1,Relaxed);unsafe{System.realloc(p,l,n)}','N.fetch_add(n as u64,Relaxed);unsafe{System.realloc(p,l,n)}')
 execute(['cargo','build','--offline','--locked','--quiet','--release','--bin','paired','--features','count-alloc'],r)
 bins[lane]=out/(lane+'-bytes');shutil.copy2(r/'target/release/paired',bins[lane]);shutil.rmtree(r/'target')
os.sched_setaffinity(0,{min(os.sched_getaffinity(0))})
with (out/'raw.csv').open('w',newline='') as rf,(out/'summary.csv').open('w',newline='') as sf:
 raw=csv.writer(rf,lineterminator='\n');sm=csv.writer(sf,lineterminator='\n')
 raw.writerow(['case','round','position','lane','calls','bytes','checksum']);sm.writerow(['case','go','before','after'])
 for case in ('hot-8','hot-128','build-8','build-128','build-1024','dup-128'):
  counts={k:[] for k in bins};expected=None
  for trial,order in enumerate(itertools.permutations(bins)):
   for pos,lane in enumerate(order):
    n=512;total,checksum=map(int,execute([bins[lane],case,n,'alloc'],out).split())
    if expected is None:expected=checksum
    if expected!=checksum:raise SystemExit('checksum mismatch')
    counts[lane].append(total/n);raw.writerow([case,trial,pos,lane,n,total,checksum])
  sm.writerow([case,*[statistics.median(counts[k]) for k in bins]])
