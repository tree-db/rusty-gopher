#!/usr/bin/env python3
"""Matched in-process timings on one CPU; allocator profiling is separate."""
import argparse
import csv
import os
from pathlib import Path
import statistics
import subprocess

W = Path(__file__).resolve().parent
COUNTS = {"extent": 16, "page": 100_000, "bulk": 16_384, "records": 512_000}
LIB = {"extent": "saferio", "page": "saferio", "bulk": "slicereader", "records": "slicereader"}


def run(mode, workload, n, cpu, suffix=""):
    if mode == "go":
        cmd = ["bin/go-stock", "-workload", workload, "-count", str(n)]
    else:
        cmd = [f"bin/rust-{LIB[workload]}{suffix}", workload, str(n)]
    env = dict(os.environ, GOMAXPROCS="1", GOGC="100", GOMEMLIMIT="off", GODEBUG="")
    r = subprocess.run(["taskset", "-c", str(cpu), *cmd], cwd=W, env=env,
                       check=True, text=True, stdout=subprocess.PIPE)
    op, count, elapsed, nbytes, witness, digest, src, alloc, allocated, gcs = r.stdout.strip().split(",")
    assert op == workload and int(count) == n, r.stdout
    return dict(workload=op, count=int(count), elapsed=int(elapsed), nbytes=int(nbytes),
                witness=witness, digest=digest, src=src, alloc=int(alloc), allocated=int(allocated),
                gcs=int(gcs))


def key(x):
    return tuple(x[k] for k in ("count", "nbytes", "witness", "digest", "src"))


def measure(args):
    if args.variant:
        modes = ("stock", "variant")
        rows = {name: {m: [] for m in modes} for name in COUNTS}
    else:
        modes = ("go", "rust")
        rows = {name: {m: [] for m in modes} for name in COUNTS}
    profiles = {}
    for mode in modes:
        for work, n in COUNTS.items():
            rows[work][mode].append(run("go" if mode == "go" else "rust", work, n, args.cpu,
                                          args.variant if mode == "variant" else ""))
    for work, n in COUNTS.items():
        for i in range(args.samples):
            order = modes[::(1 if i % 2 == 0 else -1)]
            for mode in order:
                rows[work][mode].append(run("go" if mode == "go" else "rust", work, n, args.cpu,
                                            args.variant if mode == "variant" else ""))
        if args.variant:
            profiles[work] = dict(stock=run("rust", work, n, args.cpu, "-alloc"),
                                  variant=run("rust", work, n, args.cpu, args.variant+"-alloc"))
        else:
            profiles[work] = dict(go=rows[work]["go"][-1], rust=run("rust", work, n, args.cpu, "-alloc"))
        assert len({key(x) for m in modes for x in rows[work][m]+[profiles[work][m]]}) == 1
        print(f"{work}: exact witnesses match", flush=True)
    with open(W/f"{args.out}.csv", "w") as f:
        first = next(iter(next(iter(rows.values())).values()))[0]
        out = csv.DictWriter(f, lineterminator="\n", fieldnames=["mode", "sample"]+list(first))
        out.writeheader()
        for work in COUNTS:
            for mode in modes:
                for i, row in enumerate(rows[work][mode]):
                    out.writerow(dict(mode=mode, sample=i, **row))
                out.writerow(dict(mode=mode, sample="alloc", **profiles[work][mode]))
    report = []
    for work, count in COUNTS.items():
        m0, m1 = modes
        elapsed = [tuple(rows[work][m][i]["elapsed"] for i in range(1, 1+args.samples)) for m in modes]
        both = [statistics.median(s)/count for s in elapsed]
        ranges = [(min(s)/count, max(s)/count) for s in elapsed]
        profile = [profiles[work][m] for m in modes]
        size = profile[0]["nbytes"]/count
        allocations = [r["alloc"]/count for r in profile]
        alloc_bytes = [r["allocated"]/count for r in profile]
        speed = [size*1e9/t/(1024**3) for t in both]
        report.append(f"{work:7s} {count:8d} ops, {size:.2f} B/op\n"
                      + f"  {m0:7s}: {both[0]:10.1f} ns/op (range {ranges[0][0]:.1f}–{ranges[0][1]:.1f}); {speed[0]:.2f} GiB/s; {allocations[0]:.4f} alloc/op; {alloc_bytes[0]:.2f} alloc-B/op\n"
                      + f"  {m1:7s}: {both[1]:10.1f} ns/op (range {ranges[1][0]:.1f}–{ranges[1][1]:.1f}); {speed[1]:.2f} GiB/s; {allocations[1]:.4f} alloc/op; {alloc_bytes[1]:.2f} alloc-B/op\n"
                      + f"  {m1}/{m0} elapsed: {both[1]/both[0]:.3f}x")
    report = "\n".join(report)
    (W/f"{args.out}-summary.txt").write_text(report+"\n")
    print(report)


if __name__ == "__main__":
    p = argparse.ArgumentParser()
    p.add_argument("--samples", type=int, default=7)
    p.add_argument("--cpu", type=int, default=0)
    p.add_argument("--out", default="baseline")
    p.add_argument("--variant", default="")
    args = p.parse_args()
    assert args.samples > 0
    measure(args)
