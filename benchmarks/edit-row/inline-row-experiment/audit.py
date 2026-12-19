#!/usr/bin/env python3
import csv,hashlib,json,statistics,sys
from pathlib import Path
D=Path(sys.argv[1]);plan=json.loads((D/"harness/plan.json").read_text())
P=D/"proof/preflight";T=D/"proof/timed"
q=json.loads((P/"receipt.json").read_text());r=json.loads((T/"receipt.json").read_text())
summary=json.loads((T/"summary.json").read_text())
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
assert r["machine"]==q["machine"] and r["preflight_sha256"]==sha(P/"receipt.json")
assert r["timing_sha256"]==sha(T/"timing.csv") and q["alloc_sha256"]==sha(P/"alloc.csv")
names=list(plan["shapes"])
for name in names:
    assert sha(D/"harness/frozen"/(name+".hex"))==plan["tapes"][name]==q["pins"][name]
    assert sha(P/(name+".txt"))==q["answers"][name]
for f in ["bench.go","bench.rs","plan.json","run.py"]:
    assert sha(D/"harness"/f)==q["pins"][f]
for lane,(z,a) in q["calibrations"].items():
    assert z==[0,0,130816]
    assert a==[512,327680,130816]
ans={n:[int(x.split()[0]) for x in (P/(n+".txt")).read_bytes().splitlines()] for n in names}
def check(n,calls):
    v=ans[n]
    assert len(v)==96
    t,r=divmod(calls,len(v))
    return t*sum(v)+sum(v[:r])
times=list(csv.DictReader((T/"timing.csv").open()))
assert len(times)==r["rows"]==702
want=[]
for i in range(plan["rounds"]):
    shift=i%len(names)
    for n in names[shift:]+names[:shift]:
        for j,lane in enumerate(plan["orders"][i%6]):
            want.append((n,i,j,lane,plan["shapes"][n]))
for row,(n,i,j,lane,calls) in zip(times,want,strict=True):
    assert (row["shape"],int(row["round"]),int(row["position"]),row["lane"],int(row["calls"]))==(n,i,j,lane,calls)
    assert int(row["checksum"])==check(n,calls) and int(row["wall_ns"])>0 and int(row["child_cpu_ns"])>0
alloc=list(csv.DictReader((P/"alloc.csv").open()))
assert len(alloc)==q["rows"]==78
for i,order in enumerate((["go","before","after"],["after","before","go"])):
    for ni,n in enumerate(names):
        for j,lane in enumerate(order):
            row=alloc[(i*len(names)+ni)*3+j]
            assert (row["shape"],int(row["round"]),int(row["position"]),row["lane"],int(row["calls"]))==(n,i,j,lane,512)
            assert int(row["checksum"])==check(n,512)
            assert min(int(row["allocation_events"]),int(row["cumulative_allocated_or_requested_bytes"]))>=0
for n in names:
    for k,col in [("wall","wall_ns"),("whole_child_cpu","child_cpu_ns")]:
        d={l:[int(s[col])/int(s["calls"]) for s in times if s["shape"]==n and s["lane"]==l] for l in ("go","before","after")}
        vals=list(zip(d["before"],d["after"],strict=True))
        assert summary[n][k]=={"median":{l:statistics.median(v) for l,v in d.items()},
            "after_over_before":statistics.median(a/b for b,a in vals),"after_wins":sum(a<b for b,a in vals)}
a,b=({str(f.relative_to(p)):f.read_bytes() for f in p.rglob("*") if f.is_file()} for p in (D/"endpoints/before",D/"endpoints/after"))
leaf="src/ported/levenshtein.rs"
assert a.keys()==b.keys() and [f for f in a if a[f]!=b[f]]==[leaf]
before,after=a[leaf],b[leaf]
old=[l for l in before.splitlines(keepends=True) if l.startswith(b"let mut g_x: Vec<i64>")]
assert len(old)==1
i=after.index(b"let _g_inline_row_len = ");j=after.index(b"\n};\n",i)+4
assert after[:i]+old[0]+after[j:]==before
print("PASS: endpoint delta, 702 order/checksum timing rows, 78 allocator rows and summaries")
