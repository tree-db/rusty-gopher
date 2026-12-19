import csv,json,os,statistics,subprocess,sys
from pathlib import Path
d=Path(sys.argv[1]);m=("go","before","after");shapes=dict(zero=180000,short=100000,micro=50000,negative=70000,components=35000,repeat4=25000,repeat32=3500,repeat256=450,malformed=35000)
cpu=int(sys.argv[2]);assert cpu in os.sched_getaffinity(0);os.sched_setaffinity(0,{cpu})
env={"GOMAXPROCS":"1","LANG":"C.UTF-8","TZ":"UTC"}
def call(mode,arm,key,n):
 name=arm+("-alloc" if mode=="alloc" and arm!="go" else "")
 return tuple(map(int,subprocess.check_output([d/"apps"/name,mode,key,str(n)],env=env).split()))
formula={k:call("check","go",k,1) for k in shapes}
for k in shapes:
 for arm in m:
  assert call("check",arm,k,1)==formula[k]
  call("time",arm,k,max(1,shapes[k]//30))
def checksum(k,n):
 a,b=formula[k]; res=0
 for _ in range(n):res=(res*31+a+(b<<61))&((1<<64)-1)
 return res
expected={k:checksum(k,n) for k,n in shapes.items()}
rows=[]
for r in range(12):
 order=tuple(m[(r+i*(1 if (r//3)%2==0 else -1))%3] for i in range(3))
 ks=list(shapes);shift=r%len(ks)
 for k in ks[shift:]+ks[:shift]:
  n=shapes[k]
  for pos,arm in enumerate(order):
   ns,s=call("time",arm,k,n)
   assert ns>0 and s==expected[k],(k,arm)
   rows.append((k,r,pos,arm,n,ns,s))
alloc=[]
for k in shapes:
 n=1000;proof=checksum(k,n)
 for r,order in enumerate((m,m[::-1])):
  for arm in order:
   a,b,s=call("alloc",arm,k,n);assert s==proof
   alloc.append((k,r,arm,n,a,b,s))
for file,head,data in [("timing.csv","case round position endpoint calls ns checksum",rows),("allocation.csv","case round endpoint calls events bytes checksum",alloc)]:
 with (d/file).open("x") as f:
  writer=csv.writer(f);writer.writerow(head.split());writer.writerows(data)
summary={}
for k in shapes:
 v={a:[r[5]/r[4] for r in rows if r[0]==k and r[3]==a] for a in m}
 delta=[a/b for a,b in zip(v["after"],v["before"])]
 summary[k]=dict(median_ns={a:statistics.median(v[a]) for a in m},
    paired_rust_median=statistics.median(delta),paired_rust_iqr=[statistics.quantiles(delta)[u] for u in (0,2)],
    allocation_events={a:statistics.median(r[4]/r[3] for r in alloc if r[0]==k and r[2]==a) for a in m})
 print(k,summary[k],flush=True)
(d/"summary.json").write_text(json.dumps(dict(cpu=cpu,rounds=12,cases=summary),indent=2)+"\n")
