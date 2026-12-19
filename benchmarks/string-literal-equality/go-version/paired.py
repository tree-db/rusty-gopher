import csv,os,pathlib,re,random,shutil,statistics,subprocess,sys
p,w=map(pathlib.Path,sys.argv[1:])
def call(a,cwd=None):return subprocess.check_output(list(map(str,a)),cwd=cwd,text=True).strip()
driver=(p/'alloc.rs.in').read_text()+(p/'driver.rs.in').read_text()
bins={}
for lane in ('base','after'):
    t=w/lane
    (t/'src/bin').mkdir()
    (t/'src/bin/paired.rs').write_text(driver)
    with (t/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc = []\n')
    for mode in ('time','alloc'):
        call(['cargo','build','--offline','--locked','--quiet','--release','--bin','paired',*(['--features','count-alloc'] if mode=='alloc' else [])],t)
        f=w/(lane+'-'+mode);shutil.copyfile(t/'target/release/paired',f);f.chmod(0o755);bins[lane,mode]=f
os.sched_setaffinity(0,{min(os.sched_getaffinity(0))})
rows=[]
for case,n in [('valid',90000),('invalid',120000),('lang',80000),('lang-invalid',100000),('compare',65000),('compare-mixed',70000)]:
    t={k:[] for k in ('base','after')};a={k:[] for k in t}
    for mode,rounds,calls in [('time',8,n),('alloc',2,512)]:
        seen=set()
        for i in range(-1,rounds):
            order=list(t) if i%2 else list(reversed(t))
            for j,lane in enumerate(order):
                value,check=map(int,call([bins[lane,mode],case,calls]).split());seen.add(check)
                if i>=0:
                    (t if mode=='time' else a)[lane].append(value/calls)
                    rows.append([case,mode,calls,i,j,lane,value,check])
        assert len(seen)==1,(case,mode,seen)
    x=t['base'];y=t['after']
    print(case,round(statistics.median(x),2),round(statistics.median(y),2),round(statistics.median(m/n for m,n in zip(y,x)),3),
          sum(m<n for m,n in zip(y,x)),f"{statistics.median(a['base']):.2f}->{statistics.median(a['after']):.2f}",flush=True)
with (p/'raw.csv').open('w')as f:
    c=csv.writer(f,lineterminator='\n');c.writerow(['case','measure','calls','round','position','lane','value','checksum']);c.writerows(rows)
