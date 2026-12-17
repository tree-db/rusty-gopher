#!/usr/bin/env python3
import argparse
import csv
import os
import statistics
import subprocess
from measure import COUNTS, W

parser = argparse.ArgumentParser()
parser.add_argument("--cpu", type=int, default=0)
parser.add_argument("--samples", type=int, default=7)
args = parser.parse_args()
assert args.samples > 0
env = dict(os.environ, GOMAXPROCS="1", GOGC="100", GOMEMLIMIT="off", GODEBUG="")
raw = []
for work, count in COUNTS.items():
    modes = ("stock", "default")
    timings = {m:[] for m in modes}
    witness = set()
    for i in range(args.samples + 1):
        for m in (modes if i%2==0 else modes[::-1]):
            p = subprocess.check_output(["taskset", "-c", str(args.cpu), f"bin/go-{m}", "-workload", work,
                                         "-count", str(count)], cwd=W, env=env, text=True)
            row = p.strip().split(",")
            assert row[0]==work and row[1]==str(count)
            raw.append((m,i,*row))
            witness.add(tuple(row[3:7]))
            if i:
                timings[m].append(int(row[2])/count)
    assert len(witness)==1
    s,d=[(statistics.median(timings[m]), min(timings[m]), max(timings[m])) for m in modes]
    print(f"{work:8} pinned {s[0]:10.1f} ns/op ({s[1]:.1f}–{s[2]:.1f}); default "
          f"{d[0]:10.1f} ({d[1]:.1f}–{d[2]:.1f}); default/pinned {d[0]/s[0]:.3f}", flush=True)
with open(W/"go-default.csv","w") as f:
    writer=csv.writer(f, lineterminator="\n")
    writer.writerow(("mode", "sample", "workload", "count", "elapsed_ns", "nbytes",
                     "witness", "digest", "src", "alloc", "allocated", "gcs"))
    writer.writerows(raw)
