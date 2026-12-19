from pathlib import Path
import csv,hashlib,json,os,resource,statistics,subprocess,sys
p=Path(sys.argv[1])
P=(("canonical",180000),("original-input",130000),("long-clean",4500),("raw-mixed",65000),("zero-width",180000),("dot-canonical",180000))
L=("go","before","after")
def sha(f):return hashlib.sha256(f.read_bytes()).hexdigest()
names={"go-alloc":"go",**{l:l for l in L},**{l+"-alloc":l+"-alloc" for l in L if l!="go"}}
apps={l:sha(p/"apps"/v) for l,v in names.items()}
tapes={shape:sha(p/"tapes"/(shape+".hex")) for shape,_ in P}
orders=[]
for i in range(18):
    anchor=i%3
    direction=-1 if (i//3)%2 else 1
    orders.append(tuple(L[(anchor+direction*k)%3] for k in range(3)))
counts={(l,k):sum(o[k]==l for o in orders) for l in L for k in range(3)}
assert set(counts.values())=={6}
out=p/"timing"
out.mkdir()
def seal():
    assert apps=={l:sha(p/"apps"/v) for l,v in names.items()}
    assert tapes=={s:sha(p/"tapes"/(s+".hex")) for s,_ in P}
assert 7 in os.sched_getaffinity(0)
os.sched_setaffinity(0,{7})
env={**os.environ,"GOMAXPROCS":"1"}
env.pop("GODEBUG",None)
def run(l,s,mode,n=0):
    app=p/"apps"/names[l]
    row=p/"tapes"/(s+".hex")
    before=resource.getrusage(resource.RUSAGE_CHILDREN)
    val=subprocess.check_output([app,row,mode,str(n)],env=env)
    after=resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu=round((after.ru_utime+after.ru_stime-before.ru_utime-before.ru_stime)*1e9)
    return val,cpu
def weight(x):
    if x==b"-":return 0
    b=bytes.fromhex(x.decode());return len(b)+b[0]+b[-1]
answer={}
for shape,n in P:
    a,_=run("go",shape,"check")
    assert a==(p/"expected"/(shape+".txt")).read_bytes()
    for l in L[1:]:assert run(l,shape,"check")[0]==a,(l,shape)
    answer[shape]=[weight(x) for x in a.splitlines()]
    for l in L:run(l,shape,"time",max(1,n//40))
def checksum(s,n):
    a=answer[s];q,r=divmod(n,len(a));return q*sum(a)+sum(a[:r])
rows=[]
for i,order in enumerate(orders):
    k=i%len(P)
    for shape,n in P[k:]+P[:k]:
        for pos,l in enumerate(order):
            val,cpu=run(l,shape,"time",n)
            wall,h=map(int,val.split());assert h==checksum(shape,n) and wall>0 and cpu>0,(shape,l)
            rows.append((shape,i,pos,l,n,wall,cpu,h))
alloc=[]
for shape,_ in P:
    n=3600
    for i,order in enumerate((L,L[::-1])):
        for pos,l in enumerate(order):
            val,_=run(l+"-alloc",shape,"alloc",n)
            count,nbytes,h=map(int,val.split());assert h==checksum(shape,n) and count>=0 and nbytes>=0,(shape,l)
            alloc.append((shape,i,pos,l,n,count,nbytes,h))
assert len(rows)==18*len(P)*len(L) and len(alloc)==2*len(P)*len(L)
seal()
def csvout(file,head,rows):
    with (out/file).open("x") as f:
        w=csv.writer(f); w.writerow(head.split()); w.writerows(rows)
csvout("timing.csv","shape round position lane calls wall_ns child_cpu_ns checksum",rows)
csvout("alloc.csv","shape round position lane calls events bytes checksum",alloc)
summary={}
for shape,n in P:
    v={}
    for index,key in ((5,"wall"),(6,"cpu")):
        arm={l:[r[index]/r[4] for r in rows if r[0]==shape and r[3]==l] for l in L}
        v[key]={"medians":{l:statistics.median(vals) for l,vals in arm.items()},
                "paired_vs_before":{l:statistics.median(y/x for x,y in zip(arm["before"],arm[l])) for l in L},
                "paired_ratio_iqr":{l:[statistics.quantiles([y/x for x,y in zip(arm["before"],arm[l])])[k] for k in (0,2)] for l in L},
                "iqr_ns_per_call":{l:[statistics.quantiles(vals)[k] for k in (0,2)] for l,vals in arm.items()},
                "wins_vs_before":{l:sum(y<x for x,y in zip(arm["before"],arm[l])) for l in L}}
    v["allocation"]={l:statistics.median(r[5]/r[4] for r in alloc if r[0]==shape and r[3]==l) for l in L}
    v["bytes"]={l:statistics.median(r[6]/r[4] for r in alloc if r[0]==shape and r[3]==l) for l in L}
    summary[shape]=v
    print(shape,', '.join(f"{k}: {v['wall']['medians'][k]:.2f}ns, {v['allocation'][k]:.3f}allocs" for k in L),
          ' | paired after/before, wall',f"{v['wall']['paired_vs_before']['after']:.3f}",
          f"({v['wall']['wins_vs_before']['after']}/18)",'CPU',f"{v['cpu']['paired_vs_before']['after']:.3f}",flush=True)
(out/"plan.json").write_text(json.dumps({"apps":apps,"tapes":tapes,"calls":dict(P),"orders":orders,"cpu":7,"note":"exact old/new emitted Path own-dot endpoints, native Go pinned heap profile, 5 inherited pinned tapes + 1 dedicated canonical-dot tape, CPU7 and 18 balanced blocks; Rust bytes requested, Go bytes TotalAlloc (allocator-rounded)"},indent=2)+"\n")
(out/"summary.json").write_text(json.dumps(summary,indent=2)+"\n")
print(len(rows),"timing rows",len(alloc),"separate allocation rows")
