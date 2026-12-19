import csv,os,pathlib,random,statistics,subprocess,sys
root,work=[pathlib.Path(x) for x in sys.argv[1:]]
paths={k:work/k/'target/release/paired' for k in ('base','after')};paths['go']=work/'go-lane'
def cmd(args):return subprocess.check_output(list(map(str,args)),text=True).strip()
cpu=min(os.sched_getaffinity(0));os.sched_setaffinity(0,{cpu});os.environ['GOMAXPROCS']='1'
print('CPU',cpu,cmd(['rustc','--version']),cmd(['go','version']),flush=True)
rows=[]; cases=[('single-short',350000),('first-byte',350000),('edge15',350000),('edge16',350000),('early-tail',350000),('early-shift63',350000),('single-long',16000),('shifted-late',16000),('huge-late',2500),('missing',12000),('shifted-missing',12000),('sticky',12000),('packed-64',14000),('packed-512',2000)]
variants_order=['base','after','go']; shuffled=random.Random(122)
for group,(case,n) in enumerate(cases):
    checks=set(); tim={k:[] for k in variants_order}
    order=variants_order[:];shuffled.shuffle(order)
    for i in range(-1,18):
        sample=order[i%3:] + order[:i%3]
        if i//3%2: sample=sample[::-1]
        for j,lane in enumerate(sample):
            ns,check=map(int,cmd([paths[lane],case,n,'time']).split());checks.add(check)
            if i>=0:tim[lane].append(ns/n);rows.append([case,n,i,j,lane,ns,check])
    assert len(checks)==1,(case,checks)
    fmt=[]
    for k,v in tim.items():
        if k=='base': fmt.append(f'{k}={statistics.median(v):.1f}')
        else:
            fmt.append(f'{k}={statistics.median(v):.1f}/{statistics.median(a/b for a,b in zip(v,tim["base"])):.3f}/{sum(a<b for a,b in zip(v,tim["base"]))}/18')
    print(case,' '.join(fmt),flush=True)
with (root/'raw.csv').open('w')as f:
    w=csv.writer(f,lineterminator="\n");w.writerow(['case','calls','round','position','lane','elapsed_ns','checksum']);w.writerows(rows)
