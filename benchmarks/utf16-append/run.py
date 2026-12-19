#!/usr/bin/env python3
"""Matched native-Go and emitted-Rust worker for stock Unicode AppendRune."""
import argparse
import csv
import hashlib
import itertools
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess

if not __debug__:
    raise SystemExit("runner requires enabled assertions")

# Individual calls except in the two explicitly named growth batch shapes.
CASES = {"spare-bmp":260000, "spare-pair":260000, "spare-invalid":260000, "nil-pair":120000,
         "shared-growth":120000, "offset-growth":120000, "growth-8":28000, "growth-256":2000}
NAMES = ["go", "before", "after"]
FIELDS = ["case", "phase", "round", "position", "lane", "iterations", "ns", "checksum", "events", "requested_bytes"]


def main(a):
    a.out = a.out.resolve()
    a.out.mkdir()
    assert a.cpu in os.sched_getaffinity(0)
    taskset = shutil.which("taskset")
    assert taskset
    names = NAMES + ["before_alloc", "after_alloc"]
    bins = {k: getattr(a,k).resolve(strict=True) for k in names}
    digests = {n: hashlib.sha256(b.read_bytes()).hexdigest() for n,b in bins.items()}
    assert digests["before"] != digests["before_alloc"] and digests["after"] != digests["after_alloc"]
    assert digests["before"] != digests["after"]
    env = dict(PATH=os.environ["PATH"], LANG="C", GOMAXPROCS="1")
    if "LD_LIBRARY_PATH" in os.environ:
        env["LD_LIBRARY_PATH"] = os.environ["LD_LIBRARY_PATH"]
    expected_tail = (b"unique 5 8 1111 2222 3333 d83d de00 0000 0000 0000\n"
                     b"shared 5 8 1111 2222 3333 d83d de00 0000 0000 0000\n"
                     b"old 4 4 1111 2222 3333 feed\n")
    for lane in NAMES:
        p = subprocess.run([taskset,"-c",str(a.cpu),str(bins[lane]),"hidden-tail","1","check"],
                           env=env,cwd=a.out,capture_output=True,timeout=30)
        assert p.returncode==0 and not p.stderr and p.stdout==expected_tail, (lane,p.stdout,p.stderr)
        (a.out/f"hidden-tail.{lane}.stdout").write_bytes(p.stdout)
    orders = list(itertools.permutations(NAMES))
    rows, checks = [], {}
    def attempt(case,lane,phase,order,index,n):
        key = lane+"_alloc" if phase=="alloc" and lane!="go" else lane
        p = subprocess.run([taskset,"-c",str(a.cpu),str(bins[key]),case,str(n),phase],
                           env=env,cwd=a.out,capture_output=True,timeout=45)
        assert p.returncode == 0 and not p.stderr, (case,lane,phase,p.returncode,p.stderr)
        dt,out_n,h,events,allocated = map(int,p.stdout.decode("ascii").strip().split(","))
        assert out_n==n and dt>0 and 0<=h<2**64 and events>=0 and allocated>=0
        assert phase=="alloc" or (events,allocated)==(0,0)
        assert h==checks.setdefault((case,n),h), (case,n,h,checks.get((case,n)))
        rows.append(dict(zip(FIELDS,(case,phase,order,index,lane,n,dt,h,events,allocated))))
    for k,(case,n) in enumerate(CASES.items()):
        for j in range(12):
            for i,lane in enumerate(orders[(j+k)%6]):
                attempt(case,lane,"time",j,i,n)
        for j in range(3):
            for i,lane in enumerate(NAMES[j:]+NAMES[:j]):
                attempt(case,lane,"alloc",j,i,max(128,n//16))
    outrows=a.out/"raw.csv"
    with outrows.open("w",newline="") as f:
        table=csv.DictWriter(f,fieldnames=FIELDS,lineterminator="\n")
        table.writeheader()
        table.writerows(rows)
    summary={}
    median=statistics.median
    for case in CASES:
        times={lane:[] for lane in NAMES}
        counts={lane:[] for lane in NAMES}
        traffic={lane:[] for lane in NAMES}
        for r in rows:
            if r["case"]!=case:
                continue
            lane,n=r["lane"],r["iterations"]
            if r["phase"]=="time":
                times[lane].append(r["ns"]/n)
            else:
                counts[lane].append(r["events"]/n)
                traffic[lane].append(r["requested_bytes"]/n)
        assert all(len(times[lane])==12 and len(counts[lane])==3 for lane in NAMES)
        ratios=[after/before for before,after in zip(times["before"],times["after"])]
        q=statistics.quantiles(ratios,n=4,method="inclusive")
        summary[case]=dict(
            unit="batch" if case.startswith("growth-") else "call",
            ns={lane:median(t) for lane,t in times.items()},
            events={lane:median(t) for lane,t in counts.items()},
            requested_bytes={lane:median(t) for lane,t in traffic.items()},
            paired_ratio=median(ratios),ratio_iqr=[q[0],q[2]],faster_rounds=sum(q<1 for q in ratios),
            range_ns={lane:[min(t),max(t)] for lane,t in times.items()},
        )
    (a.out/"summary.json").write_text(json.dumps(dict(
        cpu=a.cpu, execution="12 counterbalanced timed and 3 separate allocation rounds/case",
        binaries=digests,hidden_tail_sha256=hashlib.sha256(expected_tail).hexdigest(),raw_sha256=hashlib.sha256(outrows.read_bytes()).hexdigest(),summary=summary),
        sort_keys=True,indent=2)+"\n")


p=argparse.ArgumentParser(description=__doc__)
for n in NAMES+["before_alloc","after_alloc","out"]:
    p.add_argument(n,type=Path)
p.add_argument("--cpu",type=int,required=True)
main(p.parse_args())
