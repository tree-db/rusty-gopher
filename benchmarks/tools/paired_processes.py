"""Run pinned executable lanes against a declared workload grid; no timing gate.
The runner receives (case, iterations, mode) and returns total units and checksum.
Time is nanoseconds; counts are allocator events from separate binaries.
"""
import csv
import itertools
import os
import statistics


def measure(w, cpu, app, planned, rounds, binaries, execute, *, lanes=("go","before","after")):
    if lanes not in (("go","before","after"),("go","rust")):
        raise ValueError("unsupported paired lane set")
    os.sched_setaffinity(0,{cpu})
    names=lanes
    orders=list(itertools.permutations(names))
    with (w/"raw.csv").open("w",newline="") as raw, (w/"summary.csv").open("w",newline="") as sm:
        log=csv.writer(raw,lineterminator="\n")
        stat=csv.writer(sm,lineterminator="\n")
        log.writerow(["app","case","mode","round","position","lane","calls","total","checksum"])
        stat.writerow(["app","case","mode",*names])
        for case,(timed,counted) in planned.items():
            for mode,n in (("time",timed),("alloc",counted)):
                values={k:[] for k in names}
                expected=None
                reps=rounds if mode=="time" else 3
                for i in range(-1,reps):
                    for position,lane in enumerate(orders[i%len(orders)]):
                        total,checksum=map(int,execute([binaries[lane,mode],case,n,mode]).split())
                        if total<0 or (mode=="time" and not total):
                            raise ValueError(f"invalid result for {app}/{case}/{mode}: {total}")
                        if expected is None:
                            expected=checksum
                        elif checksum!=expected:
                            raise ValueError(f"different workload results for {app}/{case}/{mode}")
                        if i>=0:
                            values[lane].append(total/n)
                            log.writerow([app,case,mode,i,position,lane,n,total,checksum])
                med=[round(statistics.median(values[k]),3) for k in names]
                stat.writerow([app,case,mode,*med])
                raw.flush()
                sm.flush()
                print(app,case,mode,*med,flush=True)
