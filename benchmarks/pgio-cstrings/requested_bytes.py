"""Measure bytes requested by the generated Rust allocators (not Go, RSS or live size).
Pass --run the output of run.py. Reuse its emitted Cargo sources without changing them.
"""
import argparse,csv, hashlib,json,os,shutil,statistics,subprocess,tempfile
from pathlib import Path
def main():
    q=argparse.ArgumentParser(description=__doc__);q.add_argument('--run',type=Path,required=True);q.add_argument('--out',type=Path,required=True)
    a=q.parse_args();repo=Path(__file__).resolve().parent;src=a.run.resolve()
    plan=json.loads((repo/'verification-plan.json').read_bytes());n=plan['count_calls']
    info=json.loads((src/'environment.json').read_bytes())
    if info['manifests']!={plan['app']:plan['source_manifest']}:raise SystemExit('wrong source snapshot')
    a.out.mkdir(exist_ok=False);env=dict(os.environ,CARGO_INCREMENTAL='0',CARGO_BUILD_JOBS='1')
    for k in ['RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR']:env.pop(k,None)
    rust=subprocess.check_output(['rustc','--version'],text=True,env=env).strip()
    if rust!=info['rust']:raise SystemExit('not the timed Rust toolchain')
    code=(repo.parent/'tools/count_alloc.rs.in').read_text()
    change=code
    for old,new in [
        ('N.fetch_add(1,Relaxed);unsafe{System.alloc(l)}','N.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc(l)}'),
        ('N.fetch_add(1,Relaxed);unsafe{System.alloc_zeroed(l)}','N.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc_zeroed(l)}'),
        ('N.fetch_add(1,Relaxed);unsafe{System.realloc(p,l,n)}','N.fetch_add(n as u64,Relaxed);unsafe{System.realloc(p,l,n)}')]:
        if change.count(old)!=1: raise SystemExit('unexpected allocation counter')
        change=change.replace(old,new)
    with tempfile.TemporaryDirectory() as tmp:
        tmp=Path(tmp);bins={};ids={}
        for lane in ['before','after']:
            t=tmp/lane;shutil.copytree(src/lane,t,ignore=shutil.ignore_patterns('target'))
            driver=t/'src/bin/paired.rs';text=driver.read_text()
            if not text.startswith(code):raise SystemExit('missing original allocator counter')
            ids[lane]=hashlib.sha256(text.encode()).hexdigest();driver.write_text(change+text[len(code):])
            subprocess.run(['cargo','build','--offline','--locked','--quiet','--release','--bin','paired','--features','count-alloc'],cwd=t,env=env,check=True);bins[lane]=t/'target/release/paired'
        if len(set(ids.values()))!=1:raise SystemExit('driver differs between lanes')
        cpu=info['cpu'];os.sched_setaffinity(0,{cpu});raw=[];summary=[]
        for case in plan['time_calls']:
            values={k:[] for k in bins};expected=None
            for i in range(6):
                for ix,lane in enumerate(tuple(bins) if i%2==0 else tuple(reversed(bins))):
                    result,check=map(int,subprocess.check_output([bins[lane],case,str(n),'alloc'],env=env,text=True).split())
                    if result<0 or expected not in (None,check):raise SystemExit('negative count or comparison failed')
                    expected=check;values[lane].append(result/n);raw.append([case,i,ix,lane,n,result,check])
            summary.append([case,*[statistics.median(v) for v in values.values()]])
        for name,data in [('raw',[['case','round','position','lane','calls','requested_bytes','checksum'],*raw]),('summary',[['case','before','after'],*summary])]:
            with (a.out/(name+'.csv')).open('w',newline='') as f:csv.writer(f,lineterminator='\n').writerows(data)
        (a.out/'environment.json').write_text(json.dumps(dict(cpu=cpu,rust=rust,rounds=6,workload_sha256=ids['before'],scope='Rust allocator requested bytes, not resident or retained bytes'),indent=2)+'\n')
if __name__=='__main__':main()
