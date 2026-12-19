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
from fractions import Fraction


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


def load_app_plan(path):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, f"repeated plan key: {key}")
            result[key] = value
        return result
    with Path(path).open(encoding="utf-8") as f:
        plan = json.load(f, object_pairs_hook=unique)
    require(isinstance(plan, dict), "explicit app plan must be a JSON object")
    return plan


def app_grid(plan, m):
    require(isinstance(plan, dict) and set(plan) == {"app", "source_manifest", "time_calls", "count_calls", "scaled_time"}, "invalid single-app plan fields")
    app = plan["app"]
    digest = plan["source_manifest"]
    require(isinstance(app,str) and bool(app) and isinstance(digest,str) and re.fullmatch("[0-9a-f]{64}",digest), "invalid plan identity")
    require(m.get("manifests") == {app:digest}, "source manifest does not match the independent plan")
    require(type(plan["scaled_time"]) is bool,"scaled_time must be a boolean")
    scale = m.get("scale")
    require(type(scale) in (int,float) and math.isfinite(scale) and scale>0, "invalid time scale")
    values = plan["time_calls"]
    require(isinstance(values,dict) and values,"empty per-case plan")
    count = integer("plan allocation calls",plan["count_calls"],1)
    grid = {}
    for name, value in values.items():
        require(isinstance(name,str) and name,"invalid case name")
        timed = integer("plan time calls",value,1)
        if plan["scaled_time"]:
            timed = max(100,int(scale*timed))
        grid[(app,name,"time")] = ("time",timed)
        grid[(app,name,"alloc")] = ("alloc",count)
    return grid


def schema(header, m, initial, plan=None):
    """Describe each harness's *planned* grid, independent of which rows survived."""
    marker = header.index("round")
    dims = tuple(header[:marker])
    iters, total = header[-3:-1]
    require(header[marker:] == ["round", "position", "lane", iters, total, "checksum"], "raw columns")
    if plan is not None:
        require(not initial, "choose one plan mode")
        require(dims == ("app", "case", "mode") and (iters,total)==("calls","total"), "single-app receipt dimensions/units")
        grid = app_grid(plan,m)
    elif dims == ("mode", "width", "batch", "capacity"):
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


def pair_effects(mode, count, pairs):
    """Descriptive within-round changes, never pass/fail based on performance."""
    delta = [after-before for before,after in pairs]
    result = dict(rounds=len(pairs), lower_after=sum(v<0 for v in delta),
                  tied=sum(v==0 for v in delta), higher_after=sum(v>0 for v in delta))
    # Counts can be zero; an arithmetic delta has a meaning even at 0 -> 0.
    # Keep integer totals until division so adjacent large values do not tie.
    result["median_delta_per_iteration"] = round(float(Fraction(median_fraction(delta), count)), 6)
    if mode == "time":
        result["median_after_over_before"] = round(float(median_fraction(
            [Fraction(after,before) for before,after in pairs])), 6)
    return result


def median_fraction(values):
    values=sorted(values)
    a,b=values[(len(values)-1)//2],values[len(values)//2]
    return (Fraction(a)+b)/2


def audit(directory, initial=False, plan=None, *, effects=None):
    directory = Path(directory)
    meta = json.loads((directory/"environment.json").read_text())
    rounds = integer("rounds",meta["rounds"],3)
    integer("cpu",meta["cpu"])
    compilers = meta["compiler_sha256"]
    baseline=set(compilers)=={"rust"}
    require(set(compilers) in ({"before","after"},{"before","offsets_only","after"}) or (baseline and plan is not None), "compiler lanes")
    require(not baseline or effects is None, "one baseline compiler has no before/after effects")
    require(all(isinstance(h,str) and re.fullmatch("[0-9a-f]{64}",h) for h in compilers.values()), "compiler hashes")
    require(len(set(compilers.values())) == len(compilers), "identical before/after compiler hashes")
    cols, raw = table(directory/"raw.csv")
    dims, iters, total, grid = schema(cols, meta, initial, plan)
    lanes = (["go","rust"] if baseline else
             ["go","before"] + (["offsets_only"] if "offsets_only" in compilers else []) + ["after"])
    require(len(lanes)<=3 or dims[0]=="kind","unexpected intermediate lane")
    sums, summary = table(directory/"summary.csv")
    require(sums==list(dims)+lanes,"summary header mismatch")
    if len(lanes)<=3:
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
        cell[(rnd,lane)] = (value/count,checksum,value)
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
    if effects is not None:
        for key in sorted(cells):
            mode,count=grid[key]
            reps=rounds if mode=="time" else 3
            pairs=[(cells[key][(i,"before")][2],cells[key][(i,"after")][2]) for i in range(reps)]
            effects.append(dict(condition=dict(zip(dims,key)),
                                source_iteration_column=iters,
                                delta_unit="ns/iteration" if mode=="time" else "allocator events/iteration",
                                **pair_effects(mode,count,pairs)))
    return len(cells),len(raw)


if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directories",nargs="+",type=Path)
    parser.add_argument("--initial-int-grid",action="store_true",help="old explicit sparse+dense-only int-append workload, not current expanded grid")
    parser.add_argument("--app-plan",type=Path,help="trusted per-application grid outside the receipt; for app/case/time+alloc harnesses")
    parser.add_argument("--paired-effects",action="store_true",
                        help="emit verified before/after round effects as JSON; no performance threshold")
    args=parser.parse_args()
    if args.app_plan and args.initial_int_grid:
        parser.error("choose --app-plan or --initial-int-grid, not both")
    plan=None
    if args.app_plan:
        try:
            plan=load_app_plan(args.app_plan)
        except (OSError,ValueError) as e:
            parser.error(str(e))
    reports=[]
    for d in args.directories:
        effects=[] if args.paired_effects else None
        try:
            cases, samples=audit(d,args.initial_int_grid,plan,effects=effects)
        except (OSError,KeyError,TypeError,ValueError,csv.Error) as e:
            parser.exit(1,f"{d}: {e}\n")
        if effects is None:
            print(f"{d}: {cases} complete conditions, {samples} paired process samples and all medians verified")
        else:
            reports.append(dict(directory=str(d),conditions=cases,samples=samples,effects=effects))
    if args.paired_effects:
        print(json.dumps(dict(schema="paired-effects/v1",baseline="before",candidate="after",receipts=reports),
                         indent=2,allow_nan=False))
