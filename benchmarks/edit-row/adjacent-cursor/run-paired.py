#!/usr/bin/env python3
"""Consume one frozen bench plan and native app set; do not build or choose cases."""
import csv
import hashlib
import json
import os
from pathlib import Path
import resource
import shutil
import statistics
import subprocess
import sys

root=Path(sys.argv[1]); plan=json.loads((root/"plan.json").read_text())
leaves={"go":"native-go","before":"before-time","after":"after-time","before_alloc":"before-alloc","after_alloc":"after-alloc"}
order=plan["orders"]; names=list(plan["shapes"])
scenarios={"before_alloc":"before","after_alloc":"after","go":"go"}
out=root/"results"; out.mkdir()
temp=root/"frozen-run"; temp.mkdir()
def sha(f):return hashlib.sha256(f.read_bytes()).hexdigest()
assert plan["rounds"]==18 and len(names)==8
for label,path in leaves.items():
    f=root/path
    assert not f.is_symlink() and sha(f)==plan["apps"][label]
    dst=temp/path; shutil.copyfile(f,dst)
    assert sha(dst)==plan["apps"][label]
    dst.chmod(0o500)
for s in names:
    f=root/"frozen"/(s+".hex"); assert not f.is_symlink() and sha(f)==plan["tapes"][s]
    dst=temp/(s+".hex"); shutil.copyfile(f,dst)
    assert sha(dst)==plan["tapes"][s] and len(dst.read_bytes().splitlines())==96
    dst.chmod(0o400)
os.sched_setaffinity(0,{plan["cpu"]})
env={**os.environ,"GOMAXPROCS":"1"};env.pop("GODEBUG",None)
auth={}
def run(label,case,turns,mode):
    u=resource.getrusage(resource.RUSAGE_CHILDREN)
    a=subprocess.check_output([str(temp/leaves[label]),str(temp/(case+".hex")),str(turns),mode],env=env)
    v=resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu=max(0,round((v.ru_utime+v.ru_stime-u.ru_utime-u.ru_stime)*1e9))
    return a,cpu
for s in names:
    want,_=run("go",s,0,"check")
    assert len(want.splitlines())==96
    for label in ("before","after","before_alloc","after_alloc"):
        got,_=run(label,s,0,"check")
        assert want==got,(s,label)
    auth[s]=hashlib.sha256(want).hexdigest()
    for label in ("go","before","after"):
        run(label,s,max(1,plan["shapes"][s]//40),"time")
timings=[]; allocations=[]
for i in range(plan["rounds"]):
    shuffle=i%len(names)
    for s in names[shuffle:]+names[:shuffle]:
        n=plan["shapes"][s]; checks=set()
        for k,label in enumerate(order[i%len(order)]):
            raw,cpu=run(label,s,n,"time")
            ns,checksum=map(int,raw.split());assert ns>0 and cpu>0 and checksum>=0
            timings.append((s,i,k,label,n,ns,cpu,checksum))
            checks.add(checksum)
        assert len(checks)==1,(s,i,"timed answer mismatch")
for s in names:
    checks=set()
    for i,lane in enumerate((("go","before_alloc","after_alloc"),("after_alloc","before_alloc","go"))):
        for k,label in enumerate(lane):
            val,_=run(label,s,512,"alloc")
            alloc,checksum=map(int,val.split());assert min(alloc,checksum)>=0
            allocations.append((s,i,k,scenarios[label],512,alloc,checksum));checks.add(checksum)
    assert len(checks)==1,(s,"alloc answer mismatch")
def table(name,fields,ent):
    with (out/name).open("x") as f:
        w=csv.writer(f);w.writerow(fields.split());w.writerows(ent)
table("timing.csv","shape round position lane calls wall_ns child_cpu_ns checksum",timings)
table("alloc.csv","shape round position lane calls events checksum",allocations)
summary={}
for s in names:
    rounded={}
    for p,key in ((5,"wall"),(6,"cpu")):
        d={k:[r[p]/r[4] for r in timings if r[0]==s and r[3]==k] for k in ("go","before","after")}
        rounded[key]=dict(medians={k:statistics.median(v) for k,v in d.items()},
            paired_after_over_before=statistics.median(y/x for x,y in zip(d["before"],d["after"])),
            new_wins=sum(y<x for x,y in zip(d["before"],d["after"])))
    d={k:[r[5]/r[4] for r in allocations if r[0]==s and r[3]==k] for k in ("go","before","after")}
    assert d["before"]==d["after"],(s,"Rust allocations changed unexpectedly")
    rounded["allocs"]={k:statistics.median(v) for k,v in d.items()}
    summary[s]=rounded
    t=rounded["wall"]; m=t["medians"]; n=rounded["allocs"]
    print(f"{s:<8} old {m['before']:.2f} ns, new Rust {m['after']:.2f} ns, Go {m['go']:.2f} ns; "
          f"paired wall {t['paired_after_over_before']:.3f} ({t['new_wins']}/18), CPU {rounded['cpu']['paired_after_over_before']:.3f}; "
          f"alloc {n['before']:.2f}->{n['after']:.2f} (Go {n['go']:.2f})")
(out/"summary.json").write_text(json.dumps(summary,indent=2)+"\n")
(out/"answer-authority.json").write_text(json.dumps(auth,indent=2)+"\n")
assert len(timings)==432 and len(allocations)==48
print(len(timings),"timing rows and",len(allocations),"separate allocation rows")
