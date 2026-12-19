#!/usr/bin/env python3
"""Separate preflight, native allocator counting and explicitly granted timing."""
import argparse
import csv
import hashlib
import itertools
import json
import os
from pathlib import Path
import platform
import resource
import shutil
import statistics
import subprocess

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("phase", choices=("preflight","time"))
p.add_argument("source",type=Path)
p.add_argument("output",type=Path)
p.add_argument("--cpu",type=int,default=7)
a=p.parse_args()
S=a.source.resolve(strict=True); W=a.output.resolve(strict=True)
config=json.loads((S/"plan.json").read_text())
names=list(config["shapes"])
assert len(names)==13 and config["rounds"]==18
assert sorted(map(tuple,config["orders"]))==list(itertools.permutations(sorted(["go","before","after"])))
apps={"go":"native-go","before":"before-time","after":"after-time","before-alloc":"before-alloc","after-alloc":"after-alloc"}
lanes={"go":"go","before-alloc":"before","after-alloc":"after"}
sha=lambda x: hashlib.sha256(x.read_bytes()).hexdigest()
def pin(p):
    assert p.is_file() and not p.is_symlink(),p
    return sha(p)
hashes={f:pin(W/f) for f in apps.values()}
hashes.update({f:pin(S/f) for f in ("bench.go","bench.rs","plan.json","run.py")})
hashes.update({name:pin(S/"frozen"/(name+".hex")) for name in names})
for name,digest in config["tapes"].items(): assert hashes[name]==digest
cpu=a.cpu
assert cpu in os.sched_getaffinity(0)
os.sched_setaffinity(0,{cpu})
env={"GOMAXPROCS":"1","LANG":"C.UTF-8","TZ":"UTC"}
def machine_file(p):
    try:return Path(p).read_text().strip()
    except OSError:return None
info={"cpu":cpu,"kernel":platform.release(),"architecture":platform.machine(),
      "model":next((x.partition(":")[2].strip() for x in Path("/proc/cpuinfo").read_text().splitlines() if x.startswith("model name")),None),
      "governor":machine_file(f"/sys/devices/system/cpu/cpu{cpu}/cpufreq/scaling_governor"),
      "sibling_threads":machine_file(f"/sys/devices/system/cpu/cpu{cpu}/topology/thread_siblings_list"),
      "affinity":sorted(os.sched_getaffinity(0))}
def run(lane,name,turns,mode):
    before=resource.getrusage(resource.RUSAGE_CHILDREN)
    command=[str(W/apps[lane]),str(S/"frozen"/(name+".hex")),str(turns),mode]
    p=subprocess.run(command,env=env,cwd=W,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=30)
    assert p.returncode==0 and not p.stderr,(command,p.returncode,p.stderr)
    after=resource.getrusage(resource.RUSAGE_CHILDREN)
    nanos=round((after.ru_utime+after.ru_stime-before.ru_utime-before.ru_stime)*1e9)
    return p.stdout,nanos
def distance(x,y):
    # Independently compute new ASCII boundary tapes, using an ordinary
    # row recurrence rather than either native implementation.
    row=list(range(len(y)+1))
    for j,u in enumerate(x,1):
        out=[j]
        for i,v in enumerate(y,1):
            out.append(min(row[i]+1,out[-1]+1,row[i-1]+(u!=v)))
        row=out
    return row[-1]
def pin_answer(name):
    f=S/"expected"/(name+".txt")
    if name not in config["exact_widths"]:
        return f.read_bytes()
    width=config["exact_widths"][name]
    answer=[]
    for line in (S/"frozen"/(name+".hex")).read_text().splitlines():
        x,y=[bytes.fromhex(s) for s in line.split()]
        assert len(x)==len(y)==width and x!=y and x.isascii() and y.isascii()
        d=distance(x,y)
        answer.append(f"{d} {d}\n")
    return "".join(answer).encode()
def expected_sum(rows,calls):
    values=[int(line.split()[0]) for line in rows.splitlines()]
    turns,res=divmod(calls,len(values))
    return turns*sum(values)+sum(values[:res])
def table(path,columns,rows):
    with path.open("x") as f:
        w=csv.writer(f);w.writerow(columns.split());w.writerows(rows)
def write(path,obj):
    with path.open("x") as f: json.dump(obj,f,indent=2,sort_keys=True); f.write("\n")

if a.phase=="preflight":
    out=W/"qualified";out.mkdir()
    answers={}
    for name in names:
        expected=pin_answer(name)
        assert len(expected.splitlines())==96
        for lane in apps:
            got,_=run(lane,name,0,"check")
            assert got==expected,(name,lane)
        (out/(name+".txt")).write_bytes(expected)
        answers[name]=sha(out/(name+".txt"))
    calibrations={}
    for lane in lanes:
        def op(mode): return list(map(int,run(lane,names[0],512,mode)[0].split()))
        zero,one=op("cal-zero"),op("cal-one")
        assert zero==[0,0,130816],(lane,zero)
        assert len(one)==3 and one[2]==130816,(lane,one)
        if lane=="go":
            assert one[0]>=512 and one[1]>=512*640,(lane,one)
        else:
            assert one==[512,512*640,130816],(lane,one)
        calibrations[lane]=[zero,one]
    allocations=[]
    for i,order in enumerate((list(lanes),list(reversed(lanes)))):
        for name in names:
            wanted=expected_sum((out/(name+".txt")).read_bytes(),512)
            for order_pos,lane in enumerate(order):
                ns,_=run(lane,name,512,"alloc")
                count,nbytes,d=map(int,ns.split())
                assert min(count,nbytes)>=0 and d==wanted,(name,lane)
                allocations.append((name,i,order_pos,lanes[lane],512,count,nbytes,d))
    table(out/"alloc.csv","shape round position lane calls allocation_events cumulative_allocated_or_requested_bytes checksum",allocations)
    write(out/"receipt.json",{"pins":hashes,"answers":answers,"machine":info,"calibrations":calibrations,
          "alloc_sha256":sha(out/"alloc.csv"),"rows":len(allocations)})
else:
    ready=W/"qualified"; receipt=json.loads((ready/"receipt.json").read_text())
    assert receipt["pins"]==hashes and receipt["machine"]==info and receipt["alloc_sha256"]==sha(ready/"alloc.csv")
    assert receipt["rows"]==78
    want={name:(ready/(name+".txt")).read_bytes() for name in names}
    for name in names: assert hashlib.sha256(want[name]).hexdigest()==receipt["answers"][name]
    out=W/"timed";out.mkdir()
    for name in names:
        for lane in ("go","before","after"):
            n=max(1,config["shapes"][name]//40)
            wall,d=map(int,run(lane,name,n,"time")[0].split())
            assert wall>0 and d==expected_sum(want[name],n),(lane,name)
    rows=[]
    for i in range(config["rounds"]):
        offset=i%len(names)
        for name in names[offset:]+names[:offset]:
            n=config["shapes"][name]; checksum=expected_sum(want[name],n)
            for j,lane in enumerate(config["orders"][i%6]):
                obs,cpu_ns=run(lane,name,n,"time")
                elapsed,d=map(int,obs.split())
                assert elapsed>0 and cpu_ns>0 and d==checksum,(name,lane,i)
                rows.append((name,i,j,lane,n,elapsed,cpu_ns,d))
    assert len(rows)==702
    table(out/"timing.csv","shape round position lane calls wall_ns child_cpu_ns checksum",rows)
    summary={}
    for s in names:
        summary[s]={}
        for idx,k in [(5,"wall"),(6,"whole_child_cpu")]:
            x={lane:[r[idx]/r[4] for r in rows if r[0]==s and r[3]==lane] for lane in ("go","before","after")}
            summary[s][k]={"median":{l:statistics.median(v) for l,v in x.items()},
                "after_over_before":statistics.median(new/old for old,new in zip(x["before"],x["after"])),
                "after_wins":sum(new<old for old,new in zip(x["before"],x["after"]))}
    write(out/"summary.json",summary)
    write(out/"receipt.json",{"machine":info,"preflight_sha256":sha(ready/"receipt.json"),"timing_sha256":sha(out/"timing.csv"),"rows":len(rows)})
