"""Process-inclusive contention starts benchmark. No scheduler is assumed."""
import argparse
import csv
import os
from pathlib import Path
import statistics
import tempfile
import time


def cpu_list(s):
    cpus = set()
    for item in s.split(","):
        k = item.split("-")
        if len(k) == 1:
            cpus.add(int(k[0]))
        else:
            lo, hi = map(int, k)
            cpus.update(range(lo, hi + 1))
    if not cpus or min(cpus) < 0:
        raise ValueError(s)
    return cpus


def compare(go, rust, expected, one, many, n, csv_path, temp):
    prev = os.sched_getaffinity(0)
    if len(one) != 1 or len(many) < 2 or not one <= many <= prev:
        raise SystemExit("pin the chosen one-core mask and a superset of at least two available CPUs")
    paths = {"go": str(go.resolve(strict=True)), "rust": str(rust.resolve(strict=True))}
    environment = dict(os.environ)
    keys = ("GODEBUG", "LD_PRELOAD", "RUSTFLAGS")
    for k in keys:
        environment.pop(k,None)
    e = expected.read_bytes()
    out = {}
    with tempfile.TemporaryFile(dir=temp) as stdout, tempfile.TemporaryFile(dir=temp) as stderr, csv_path.open("x",newline="") as private_csv:
        write = csv.writer(private_csv, lineterminator="\n")
        write.writerow(["mask","round","slot","language","wall_ns","user_us","system_us","voluntary_switches","involuntary_switches","maxrss_kib"])
        actions = [(os.POSIX_SPAWN_DUP2, stdout.fileno(),1),(os.POSIX_SPAWN_DUP2, stderr.fileno(),2)]
        def run(language):
            stdout.seek(0)
            stdout.truncate(0)
            stderr.seek(0)
            stderr.truncate(0)
            path = paths[language]
            begin = time.monotonic_ns()
            pid = os.posix_spawn(path,[path],environment,file_actions=actions)
            child, status, usage = os.wait4(pid,0)
            wall = time.monotonic_ns() - begin
            stdout.seek(0)
            stderr.seek(0)
            if child != pid or status != 0 or stdout.read() != e or stderr.read():
                raise RuntimeError(f"{language} has an unexpected output or failure")
            return [
                wall, round(usage.ru_utime*1e6),round(usage.ru_stime*1e6),
                usage.ru_nvcsw,usage.ru_nivcsw,usage.ru_maxrss,
            ]
        try:
            for cpus in (one,many):
                mask = ",".join(str(x) for x in sorted(cpus))
                os.sched_setaffinity(0, cpus)
                environment["GOMAXPROCS"] = str(len(cpus))
                run("go")
                run("rust")
                observations={"go":[], "rust":[]}
                for r in range(n):
                    order = ("go","rust") if r%2 == 0 else ("rust","go")
                    for slot, language in enumerate(order):
                        row = run(language)
                        observations[language].append(row)
                        write.writerow([mask,r,slot,language,*row])
                out[mask]=observations
        finally:
            os.sched_setaffinity(0,prev)
    for mask, observations in out.items():
        for lang, rows in observations.items():
            print(mask,lang,*(statistics.median(q) for q in zip(*rows)))


if __name__=="__main__":
    a=argparse.ArgumentParser(description=__doc__)
    for k in ("go","rust","expected","out","tmp"):
        a.add_argument("--"+k,type=Path,required=True)
    a.add_argument("--single",type=cpu_list,required=True)
    a.add_argument("--multi",type=cpu_list,required=True)
    a.add_argument("--rounds",type=int,default=30)
    p=a.parse_args()
    if p.rounds < 2:
        a.error("need at least two rounds")
    compare(p.go,p.rust,p.expected,p.single,p.multi,p.rounds,p.out,p.tmp)
