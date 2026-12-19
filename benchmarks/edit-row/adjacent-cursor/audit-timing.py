import csv, hashlib, itertools, json, math, statistics, sys
from pathlib import Path
root=Path(sys.argv[1])
load=lambda f:json.loads((root/f).read_text())
digest=lambda f:hashlib.sha256((root/f).read_bytes()).hexdigest()
plan=load("plan.json"); authority=load("results/answer-authority.json"); summary=load("results/summary.json")
assert plan["rounds"]==18 and plan["cpu"]==7 and len(plan["shapes"])==8
lanes=("go","before","after"); names=list(plan["shapes"])
orders=list(itertools.permutations(lanes)); assert plan["orders"]==[list(x) for x in orders]
A=("go","before","after"); B=("after","before","go")
answers={}
for shape in names:
    assert digest(f"frozen/{shape}.hex")==plan["tapes"][shape]
    assert digest(f"expected/{shape}.txt")==authority[shape]
    values=[list(map(int,line.split())) for line in (root/f"expected/{shape}.txt").read_text().splitlines()]
    assert len(values)==96 and all(len(row)==2 and min(row)>=0 for row in values)
    answers[shape]=[x[0] for x in values]
def checksum(shape,n):
    q,r=divmod(n,96); seq=answers[shape]
    return q*sum(seq)+sum(seq[:r])
def readcsv(name):
    with (root/"results"/name).open() as f:return list(csv.DictReader(f))
timings=readcsv("timing.csv"); allocations=readcsv("alloc.csv")
assert len(timings)==432 and len(allocations)==48
expected=((s,i,k,l,plan["shapes"][s]) for i in range(18) for s in names[i%8:]+names[:i%8] for k,l in enumerate(orders[i%6]))
for row,(shape,i,k,lane,n) in zip(timings,expected,strict=True):
    assert (row["shape"],int(row["round"]),int(row["position"]),row["lane"],int(row["calls"]))==(shape,i,k,lane,n)
    assert min(int(row["wall_ns"]),int(row["child_cpu_ns"]))>0
    assert int(row["checksum"])==checksum(shape,n)
expected=((s,i,k,l,512) for s in names for i,order in enumerate((A,B)) for k,l in enumerate(order))
for row,(shape,i,k,lane,n) in zip(allocations,expected,strict=True):
    assert (row["shape"],int(row["round"]),int(row["position"]),row["lane"],int(row["calls"]))==(shape,i,k,lane,n)
    assert int(row["events"])>=0 and int(row["checksum"])==checksum(shape,n)
for s in names:
    for label,metric in (("wall","wall_ns"),("cpu","child_cpu_ns")):
        values={l:[int(r[metric])/int(r["calls"]) for r in timings if r["shape"]==s and r["lane"]==l] for l in lanes}
        row=summary[s][label]
        assert row["medians"]=={l:statistics.median(v) for l,v in values.items()}
        assert row["paired_after_over_before"]==statistics.median(y/x for x,y in zip(values["before"],values["after"],strict=True))
        assert row["new_wins"]==sum(y<x for x,y in zip(values["before"],values["after"],strict=True))
    alloc={l:[int(r["events"])/int(r["calls"]) for r in allocations if r["shape"]==s and r["lane"]==l] for l in lanes}
    assert alloc["before"]==alloc["after"]
    assert summary[s]["allocs"]=={l:statistics.median(v) for l,v in alloc.items()}
print("Verified all 8 frozen 96-input tapes, 432 individual paired timings, 48 isolated allocation rows, exact checksums, summaries, and unchanged Rust alloc counts.")
