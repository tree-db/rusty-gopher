from pathlib import Path
import csv, hashlib,itertools,json,statistics,sys
p=Path(sys.argv[1])
def j(name):return json.loads((p/"timing"/name).read_text())
plan=j("plan.json"); submitted=j("summary.json")
P=list(plan["calls"]); A=("go","before","after")
orders=plan["orders"]
assert plan["cpu"]==7 and len(orders)==18 and len(P)==5
assert all(sum(o[k]==l for o in orders)==6 for k,l in itertools.product(range(3),A))
v={}
for s in P:
    assert hashlib.sha256((p/"tapes"/(s+".hex")).read_bytes()).hexdigest()==plan["tapes"][s]
    x=(p/"expected"/(s+".txt")).read_text().splitlines()
    v[s]=[len(z)+z[0]+z[-1] if z else 0 for z in (bytes.fromhex(x) if x!="-" else b"" for x in x)]
def checksum(s,n):
    size=len(v[s]);q,r=divmod(n,size);return sum(v[s])*q+sum(v[s][:r])
def c(name):
    with (p/"timing"/name).open() as f:return list(csv.DictReader(f))
rows,alloc=c("timing.csv"),c("alloc.csv")
assert len(rows)==270 and len(alloc)==30
def check(file,sequence,kind):
    for r,(s,i,pos,l,n) in zip(file,sequence,strict=True):
        assert (r["shape"],int(r["round"]),int(r["position"]),r["lane"],int(r["calls"]))==(s,i,pos,l,n)
        assert int(r["checksum"])==checksum(s,n)
        if kind=="time":assert int(r["wall_ns"])>0 and int(r["child_cpu_ns"])>0
        else:assert int(r["events"])>=0
check(rows,((s,i,k,l,plan["calls"][s]) for i,order in enumerate(orders) for s in P[i%5:]+P[:i%5] for k,l in enumerate(order)),"time")
check(alloc,((s,i,k,l,3600) for s in P for i,order in enumerate((A,A[::-1])) for k,l in enumerate(order)),"alloc")
for shape in P:
    for key,field in (("wall","wall_ns"),("cpu","child_cpu_ns")):
        data={l:[int(x[field])/int(x["calls"]) for x in rows if x["shape"]==shape and x["lane"]==l] for l in A}
        rec=submitted[shape][key]
        assert rec["medians"]=={l:statistics.median(x) for l,x in data.items()}
        assert rec["paired_vs_before"]=={l:statistics.median(y/x for x,y in zip(data["before"],data[l],strict=True)) for l in A}
        assert rec["wins_vs_before"]=={l:sum(y<x for x,y in zip(data["before"],data[l],strict=True)) for l in A}
    assert submitted[shape]["allocation"]=={l:statistics.median(int(r["events"])/int(r["calls"]) for r in alloc if r["shape"]==shape and r["lane"]==l) for l in A}
for l,total,zero in (("go",0,36),("before",8000,0),("after",4400,0)):
    samples=[int(r.rsplit(" ",1)[1]) for r in (p/"alloc"/("canonical-"+l)).read_text().splitlines()]
    assert len(samples)==36 and sum(samples)==total and samples.count(0)==zero
print("All 270 wall/CPU rows, 30 separate allocator rows, 36 canonical per-lane rows, exact checksums and summaries verified.")
