#!/usr/bin/env python3
"""Audit recorded timings/counts without rerunning a benchmark or imposing a speed floor."""
import argparse
import csv
import itertools
import json
import math
from pathlib import Path
import re
from statistics import median


def require(ok, message):
    if not ok:
        raise ValueError(message)


def table(path):
    with path.open(newline="", encoding="utf-8") as f:
        reader = csv.DictReader(f, strict=True)
        cols = reader.fieldnames or []
        require(cols and len(set(cols)) == len(cols), f"{path}: missing or repeated CSV header")
        rows = list(reader)
        require(rows and all(None not in r and None not in r.values() for r in rows),
                f"{path}: empty or malformed CSV row")
        return cols, rows


def integer(name, value, minimum=0):
    require(isinstance(value, (str, int)) and re.fullmatch(r"0|[1-9][0-9]*", str(value)),
            f"{name}: expected unsigned decimal integer, got {value!r}")
    n = int(value)
    require(n >= minimum, f"{name}: expected >= {minimum}")
    return n


def schema(header, m, initial):
    """Describe each harness's *planned* grid, independent of which rows survived."""
    marker = header.index("round")
    dims = tuple(header[:marker])
    iters, total = header[-3:-1]
    require(header[marker:] == ["round", "position", "lane", iters, total, "checksum"], "raw columns")
    if dims == ("mode", "width", "batch", "capacity"):
        require((iters, total) == ("ops", "total"), "pgx units")
        grid = {(mode,str(w),str(b),str(c)): (mode, max(1000,m["calls"]//b) if mode=="time" else 10000)
                for mode,w,b in itertools.product(("time","alloc"),(2,4,8),(1,16)) for c in (0,w*b)}
    elif dims == ("kind", "bytes", "reversed"):
        require((iters, total) == ("calls", "elapsed_ns"), "string-range units")
        grid = {k: ("time",m["calls"]) for k in itertools.product(("ascii","utf8","invalid"),("16","128"),("False","True"))}
    elif dims == ("app", "case", "mode"):
        require((iters, total) == ("calls", "total"), "int-append units")
        bitmap = {"sparse":16000,"dense":600}
        if not initial:
            bitmap.update({"mixed":1800,"mixed-grow":1500})
        grid = {}
        for app in ("minheap","maxheap","bitmap"):
            for case, n in (bitmap if app=="bitmap" else {"1000":200000,"32768":200000}).items():
                for mode in ("time","alloc"):
                    calls = max(100,int(n*m["scale"])) if mode=="time" else (200 if app=="bitmap" else 8192)
                    grid[(app,case,mode)] = (mode,calls)
    else:
        raise ValueError(f"unsupported benchmark dimensions: {dims}")
    require(not initial or dims[0]=="app","--initial-int-grid requires int-append")
    return dims, iters, total, grid


def audit(directory, initial=False):
    directory = Path(directory)
    meta = json.loads((directory/"environment.json").read_text())
    rounds = integer("rounds",meta["rounds"],3)
    integer("cpu",meta["cpu"])
    compilers = meta["compiler_sha256"]
    require(set(compilers) in ({"before","after"},{"before","offsets_only","after"}), "compiler lanes")
    require(all(isinstance(h,str) and re.fullmatch("[0-9a-f]{64}",h) for h in compilers.values()), "compiler hashes")
    require(len(set(compilers.values())) == len(compilers), "identical before/after compiler hashes")
    cols, raw = table(directory/"raw.csv")
    dims, iters, total, grid = schema(cols, meta, initial)
    lanes = ["go","before"] + (["offsets_only"] if "offsets_only" in compilers else []) + ["after"]
    require(len(lanes)==3 or dims[0]=="kind","unexpected intermediate lane")
    sums, summary = table(directory/"summary.csv")
    require(sums==list(dims)+lanes,"summary header mismatch")
    if len(lanes)==3:
        orders = list(itertools.permutations(lanes))
    else:
        orders = [tuple(seed[i:]+seed[:i]) for seed in (lanes,lanes[::-1]) for i in range(len(lanes))]
    cells = {}
    for r in raw:
        key = tuple(r[d] for d in dims)
        require(key in grid, f"unexpected condition {key}")
        mode, count = grid[key]
        rnd = integer("round",r["round"])
        pos = integer("position",r["position"])
        lane = r["lane"]
        reps = rounds if mode=="time" else 3
        require(rnd<reps and pos<len(lanes) and orders[rnd%len(orders)][pos]==lane, f"invalid lane order: {key} {rnd} {lane}")
        require(integer(iters,r[iters],1)==count, f"{key} {rnd}: iterations disagree with plan")
        value = integer(total,r[total],int(mode=="time"))
        checksum = integer("checksum",r["checksum"])
        cell = cells.setdefault(key, {})
        require((rnd,lane) not in cell, f"duplicate {key} round {rnd} lane {lane}")
        cell[(rnd,lane)] = (value/count,checksum)
    require(set(cells)==set(grid), "missing entire raw condition")
    reported = {}
    for r in summary:
        key = tuple(r[d] for d in dims)
        require(key in grid and key not in reported, f"extra or duplicate summary condition {key}")
        reported[key] = r
    require(set(reported)==set(grid), "missing entire summary condition")
    for key, cell in cells.items():
        reps = rounds if grid[key][0]=="time" else 3
        require(len(cell)==reps*len(lanes), f"missing raw samples: {key}")
        require(len({v[1] for v in cell.values()})==1, f"checksum disagreement: {key}")
        for lane in lanes:
            computed = round(median(cell[(i,lane)][0] for i in range(reps)),3)
            advertised = float(reported[key][lane])
            require(math.isfinite(advertised) and advertised==computed,
                    f"{key} {lane}: report says {advertised}, raw samples say {computed}")
    return len(cells),len(raw)


if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directories",nargs="+",type=Path)
    parser.add_argument("--initial-int-grid",action="store_true",help="old explicit sparse+dense-only int-append workload, not current expanded grid")
    args=parser.parse_args()
    for d in args.directories:
        try:
            cases, samples=audit(d,args.initial_int_grid)
        except (OSError,KeyError,TypeError,ValueError,csv.Error) as e:
            parser.exit(1,f"{d}: {e}\n")
        print(f"{d}: {cases} complete conditions, {samples} paired process samples and all medians verified")
