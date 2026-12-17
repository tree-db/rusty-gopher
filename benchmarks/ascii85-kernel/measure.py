#!/usr/bin/env python3
import argparse
import csv
import itertools
import os
from pathlib import Path
import statistics
import subprocess

root=Path(__file__).resolve().parent
modes=("go","base-full","pure-store")
env=dict(os.environ, GOMAXPROCS="1", GOGC="100", GOMEMLIMIT="off", GODEBUG="")
parser=argparse.ArgumentParser()
parser.add_argument("--cpu",type=int,default=0)
parser.add_argument("--samples",type=int,default=7)
parser.add_argument("--size",type=int,default=(1<<20)+3)
parser.add_argument("--operations",type=int,default=16)
args=parser.parse_args()
reps,n,samples=args.operations,args.size,args.samples
assert n>0 and samples>0 and reps>0
f=open("paired-generated.csv", "w")
w=csv.writer(f,lineterminator="\n")
w.writerow(("sample","applied","op","data","size","count","ns","out_bytes","output_hash","input_hash","alloc_calls","alloc_bytes"))

for case,(op,data) in enumerate(itertools.product(("encode","decode"),("mixed","zero"))):
    times={m:[] for m in modes}
    seen=set()
    for i in range(samples+1):
        order=list(modes[i%len(modes):]+modes[:i%len(modes)])
        if i%2==0:
            order.reverse()
        for m in order:
            cmd=["taskset","-c",str(args.cpu),str(root/"bin"/m),op,data,str(n),str(reps)]
            fields=subprocess.check_output(cmd,env=env,text=True).strip().split(",")
            assert fields[:4]==[op,data,str(n),str(reps)]
            seen.add(tuple(fields[5:8]))
            w.writerow((i,m,*fields))
            if i:
                times[m].append(int(fields[4]) / reps / 1e6)
    assert len(seen)==1,seen
    base=statistics.median(times["base-full"])
    print(f"{op} {data}: {n:,} binary bytes; {reps} operations/sample; exact size and checksums match",flush=True)
    for m in modes:
        a=times[m]
        med=statistics.median(a)
        print(f" {m:10s} {med:7.3f} ms/op [{min(a):.3f}–{max(a):.3f}], "
              f"{n / 1048576 / (med / 1000):6.1f} MiB/s, {med/base:.3f}x original Rust",
              flush=True)
f.close()
