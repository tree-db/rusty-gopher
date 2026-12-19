#!/usr/bin/env python3
"""Generate pinned synthetic corpora, or compare already built endpoints."""
import argparse
import csv
import hashlib
import itertools
import json
import os
from pathlib import Path
import re
import shutil
import statistics
import struct
import subprocess

if not __debug__:
    raise SystemExit("run.py requires Python assertions enabled")

WORK = {
    "near": (1200, 3200),
    "unrelated": (180, 320),
    "multiline": (140, 270),
    "identical": (2400, 4000),
}
CONTROL = "binary"
APIS = ("diff", "chunks")


def digest(x):
    return hashlib.sha256(x).hexdigest()


def fixtures():
    def src(t, i):
        return f"    package p{t}: line {i:03d} {{ x = payload_{i*137+23}; }}".encode()

    out = {w: [] for w in (*WORK, CONTROL)}
    for j in range(4):
        near = [src(j,i) for i in range(56 + 4*j)]
        changed = near.copy()
        changed[9:10] = [b"    state++",b"    if state > 1024 { flush() }"]
        changed[22:23] = []
        changed[34] += b" // measured"
        out["near"].append((near,changed))
        n = 36 + 4*j
        out["unrelated"].append(([f"left:{j}:{i}".encode() for i in range(n)],
                                 [f"right:{j}:{i}".encode() for i in range(n+3)]))
        a,b = [],[]
        for i in range(76+10*j):
            if i%7 == 6:
                a.append(b"// same closing brace"); b.append(b"// same closing brace")
            elif i%3 == 1:
                a.append(src(j,i)); b.append(src(j,i))
            else:
                a.append(f"- old paragraph {i}: source node".encode())
                if i%11:
                    b.append(f"+ new paragraph {i}: replacement node".encode())
                if i%5==0:
                    b.append(b"")
        out["multiline"].append((a,b))
        identical = [src(j,i) for i in range(120+13*j)]
        out["identical"].append((identical,identical))
    out[CONTROL] = [
        (None,None), ([],[]), (None,[b""]), ([b""],None), ([b""],[b""]),
        ([b"\x00\xff",b"caf\xc3\xa9",b"\xff\r",b""],
         [b"\x00\xfe",b"caf\xc3\xa9",b"\xfe",b"",b""]),
        ([b"keep",b"repeat",b"repeat",b"\xff",b"tail"],
         [b"keep",b"repeat",b"\xfe",b"repeat",b"tail"]),
        ([b"same",b"\xf0\x9f\x92",b"",b"same"], [b"same",b"\x80",b"",b"same",b""]),
    ]
    return out


def encode(pairs):
    def u32(n):
        return struct.pack("<I",n)
    b = bytearray(u32(len(pairs)))
    for pair in pairs:
        for side in pair:
            if side is None:
                b += u32(0xffffffff)
            else:
                b += u32(len(side))
                for s in side:
                    assert b"\n" not in s
                    b += u32(len(s)) + s
    return bytes(b)


def corpus(out):
    out.mkdir()
    entries = {}
    for w, rows in fixtures().items():
        data = encode(rows)
        (out / (w+".bin")).write_bytes(data)
        entries[w] = {"sha256":digest(data), "rows":len(rows),
                      "line_counts":[[None if s is None else len(s) for s in p] for p in rows]}
    return entries


def run(a):
    if a.cpu not in os.sched_getaffinity(0):
        raise SystemExit(f"CPU {a.cpu} isn't allowed")
    if bool(a.new_time) != bool(a.new_alloc) or bool(a.new_time) != bool(a.new_debug):
        raise SystemExit("pass all three new endpoints or none")
    base = {"go":(a.go,a.go), "rust_old":(a.old_time,a.old_alloc)}
    debug = {"rust_old":a.old_debug}
    if a.new_time:
        base["rust_new"] = (a.new_time,a.new_alloc)
        debug["rust_new"] = a.new_debug
    paths = [p.resolve(strict=True) for pp in base.values() for p in pp]+[p.resolve(strict=True) for p in debug.values()]
    data = a.output
    data.mkdir()
    entries = corpus(data/"inputs")
    proof = data/"proof"; proof.mkdir()
    no_go = data/"no-go-bin"; no_go.mkdir()
    taskset = shutil.which("taskset")
    assert taskset and os.path.isabs(taskset)
    env = {"PATH":str(no_go.resolve()),"LANG":"C","LC_ALL":"C","TZ":"UTC","GOMAXPROCS":"1"}

    def endpoint(exe, w, api, n, mode):
        p = subprocess.run([taskset,"-c",str(a.cpu),str(exe.resolve()),str((data/"inputs"/(w+".bin")).resolve()),
                            api,str(n),mode],capture_output=True,env=env,timeout=120,check=False)
        if p.returncode or p.stderr:
            raise SystemExit(f"{exe.name} {w} {api} {mode} returned {p.returncode}: {p.stderr[:512]!r}")
        return p.stdout

    raw_index = {}
    for w in entries:
        transcripts = {}
        for label, (time_exe, _) in base.items():
            transcripts[label+"_release"] = endpoint(time_exe,w,"diff",1,"check")
        for label, exe in debug.items():
            transcripts[label+"_debug"] = endpoint(exe,w,"diff",1,"check")
        expected = transcripts["go_release"]
        if any(b != expected for b in transcripts.values()):
            for label,b in transcripts.items():
                (proof/f"{w}.{label}.output").write_bytes(b)
            raise SystemExit(f"raw Diff/DiffChunks output mismatch: {w}")
        raw_index[w] = {label:digest(b) for label,b in transcripts.items()}
        (proof/f"{w}.output").write_bytes(expected)

    labels = list(base)
    permutations = list(itertools.permutations(labels))
    assert 12 % len(permutations)==0 and 6 % len(permutations)==0
    rows = []
    seen = {}
    workloads = list(WORK)
    for mode, repeats in (("time",12),("alloc",6)):
        for r in range(repeats):
            for wj in range(len(workloads)):
                w = workloads[(wj+r)%len(workloads)]
                for ai in range(2):
                    api = APIS[(ai+r)%2]
                    phase = 2*workloads.index(w)+APIS.index(api)
                    order = permutations[(r+phase)%len(permutations)]
                    n = WORK[w][0 if api=="diff" else 1]
                    if mode == "alloc":
                        n = max(12,n//4)
                    for pos,label in enumerate(order):
                        exe = base[label][mode=="alloc"]
                        raw = endpoint(exe,w,api,n,mode)
                        if not re.fullmatch(rb"[0-9]+,[0-9]+,[0-9]+,[0-9]+\n",raw):
                            raise SystemExit(f"invalid metric record from {label}: {raw!r}")
                        t,ev,bs,fp = (int(x) for x in raw.strip().split(b","))
                        if (mode=="time" and (t<=0 or ev or bs)) or (mode=="alloc" and t):
                            raise SystemExit(f"invalid metrics for {mode}: {raw!r}")
                        key = w,api,n
                        if seen.setdefault(key,fp) != fp:
                            raise SystemExit(f"timed result length checksum mismatch for {w} {api}")
                        rows.append(dict(workload=w,api=api,mode=mode,round=r+1,position=pos+1,engine=label,
                                         n=n,ns=t,allocation_events=ev,allocation_bytes=bs,checksum=fp))
    with (data/"samples.csv").open("w",newline="") as f:
        w=csv.DictWriter(f,fieldnames=list(rows[0])); w.writeheader(); w.writerows(rows)

    def spread(a):
        q=statistics.quantiles(a,n=4,method="inclusive")
        return {"median":statistics.median(a),"p25":q[0],"p75":q[2]}
    results = {}
    for w in WORK:
        for api in APIS:
            xs=[r for r in rows if (r["workload"],r["api"])==(w,api)]
            cell = {label:{} for label in labels}
            for label in labels:
                for mode,metrics,repeats in (("time",("ns",),12),("alloc",("allocation_events","allocation_bytes"),6)):
                    s=[r for r in xs if r["engine"]==label and r["mode"]==mode]
                    assert len(s)==repeats
                    for m in metrics:
                        cell[label][m+"_per_call"] = spread([r[m]/r["n"] for r in s])
            if "rust_new" in labels:
                old=[r["ns"] for r in xs if r["engine"]=="rust_old" and r["mode"]=="time"]
                new=[r["ns"] for r in xs if r["engine"]=="rust_new" and r["mode"]=="time"]
                assert len(old)==len(new)==12
                cell["paired_new_div_old"] = spread([n/o for o,n in zip(old,new)])
                cell["paired_new_wins"] = sum(n<o for o,n in zip(old,new))
            results[w+"/"+api]=cell
    record={"cpu":a.cpu,"go_profile":a.go_profile,"rust_profile":a.rust_profile,"corpus":entries,
            "raw_output_sha256":raw_index,
            "endpoints_sha256":{"go":digest(paths[0].read_bytes()),
              **{k+"/"+suffix:digest(p.read_bytes()) for k,pair in base.items() if k!="go"
                 for suffix,p in zip(("release-time","release-alloc"),pair)},
              **{k+"/debug":digest(p.read_bytes()) for k,p in debug.items()}},
            "timing_rounds":12,"alloc_rounds":6,"samples":len(rows),"results":results}
    (data/"summary.json").write_text(json.dumps(record,indent=2,sort_keys=True)+"\n")
    print(f"{len(rows)} samples; {sum(x['rows'] for x in entries.values())} complete paired raw cases/profile")


def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    c=sub.add_parser("corpus"); c.add_argument("output",type=Path)
    r=sub.add_parser("run"); r.add_argument("output",type=Path)
    r.add_argument("--cpu",type=int,required=True)
    r.add_argument("--go-profile",required=True)
    r.add_argument("--rust-profile",required=True)
    for name in ("go","old-debug","old-time","old-alloc","new-debug","new-time","new-alloc"):
        r.add_argument("--"+name,type=Path,required=not name.startswith("new"))
    a=p.parse_args()
    if a.action=="corpus": print(json.dumps(corpus(a.output),indent=2,sort_keys=True))
    else: run(a)


if __name__=="__main__":
    main()
