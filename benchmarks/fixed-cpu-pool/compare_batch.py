#!/usr/bin/env python3
"""Compare native Go, old generated Rust, and range-enqueue generated Rust.

On a quiet Linux/amd64 runner with the existing pinned benchmark toolchains:

    python3 -IB benchmarks/fixed-cpu-pool/compare_batch.py \
      --before /path/to/29eccb3/go2rust --after /path/to/candidate/go2rust \
      --before-sha256 "$(sha256sum /path/to/29eccb3/go2rust | cut -d' ' -f1)" \
      --after-sha256 "$(sha256sum /path/to/candidate/go2rust | cut -d' ' -f1)" \
      --cpu 4 --out /new/comparison

This does not change the normal hosted benchmark or historical evidence. It
requires exact identical source/drivers/outputs on both Rust builds. Idle
emission must remain entirely identical, while fine may change only the
private checked queue module and emitted worker leaf. Runs are Go/old/new
paired and counterbalanced. It is a one-core comparison, not a scheduler claim.
"""
import argparse
import csv
import os
from pathlib import Path
import runpy
import shutil
from statistics import median
import tempfile

HERE = Path(__file__).resolve().parent
ARMS = ("go", "rust-old", "rust-new")
CASES = ("idle", "fine")
MODES = ("fresh", "reused")


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def compare_builds(case, mode, old, new):
    for field in ("worker_go", "go_driver", "rust_driver", "indexed_values_sha256",
                  "worker_pool_starts_per_sample", "returned_words_per_call", "logical_jobs_per_sample"):
        require(old[field] == new[field], ("benchmark input or semantics drift", case, mode, field))
    before, after = old["emitted"], new["emitted"]
    require(set(before) == set(after), "generated tree inventory changed")
    changed = {p for p in before if before[p] != after[p]}
    want = set() if case == "idle" else {"src/go_worker_queue.rs", f"src/ported/{mode}/worker.rs"}
    require(changed == want, ("unexpected generated output changes", case, mode, changed))


def order(round_no):
    k = round_no % len(ARMS)
    arms = ARMS if round_no//len(ARMS)%2 == 0 else tuple(reversed(ARMS))
    return arms[k:] + arms[:k]


def paired(samples):
    require(all(set(x) == set(ARMS) for x in samples), "incomplete Go/old/new pairing")
    return {**{arm+"_ns": median(x[arm] for x in samples) for arm in ARMS},
            "paired_new_over_old": median(x["rust-new"]/x["rust-old"] for x in samples)}


def self_test():
    for position in range(len(ARMS)):
        require({order(r)[position] for r in range(6)} == set(ARMS), "arm ordering drift")
    keys = ("worker_go","go_driver","rust_driver","indexed_values_sha256",
            "worker_pool_starts_per_sample","returned_words_per_call","logical_jobs_per_sample")
    old = dict.fromkeys(keys, 1)
    old["emitted"] = {"src/go_worker_queue.rs":"old", "src/ported/reused/worker.rs":"old"}
    new = dict(old, emitted={p:"new" for p in old["emitted"]})
    compare_builds("idle","reused",old,old)
    compare_builds("fine","reused",old,new)
    try:
        compare_builds("idle","reused",old,new)
    except RuntimeError:
        pass
    else:
        raise RuntimeError("idle output drift was accepted")
    require(paired([{"go":1,"rust-old":4,"rust-new":2}])["paired_new_over_old"] == 0.5,
            "incorrect paired ratio")
    print("Source identity, expected activation, round ordering, and paired arithmetic checks passed.")


def main():
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("--before", type=Path)
    p.add_argument("--after", type=Path)
    p.add_argument("--before-sha256")
    p.add_argument("--after-sha256")
    p.add_argument("--cpu", type=int)
    p.add_argument("--out", type=Path)
    p.add_argument("--rounds", type=int, default=12)
    p.add_argument("--self-test", action="store_true")
    a = p.parse_args()
    if a.self_test:
        self_test()
        return
    require(all((a.before,a.after,a.before_sha256,a.after_sha256,a.out)) and a.cpu is not None,
            "both compiler fingerprints, a pinned CPU and a new output are required")
    require(a.cpu in os.sched_getaffinity(0) and 6<=a.rounds<=48 and a.rounds%3==0, "invalid CPU or round count")
    require(not os.environ.get("GOCACHEPROG"), "unset GOCACHEPROG")
    b = runpy.run_path(str(HERE/"bench.py"))
    a.before, a.after = a.before.resolve(strict=True), a.after.resolve(strict=True)
    for exe, sha in ((a.before,a.before_sha256),(a.after,a.after_sha256)):
        require(b["sha"](exe)==sha,"compiler binary hash differs")
    require(a.before_sha256 != a.after_sha256, "comparison needs two distinct compiler builds")
    taskset = shutil.which("taskset")
    require(taskset, "taskset unavailable")
    go = {k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","TMPDIR","GOTMPDIR") if k in os.environ}
    go.update(b["GO_ENV"],GOMAXPROCS="1")
    gv = b["run"](["go","version"],go).stdout.decode().strip()
    require(gv=="go version go1.26.3 linux/amd64","wrong Go version")
    a.out.mkdir(exist_ok=False)
    out = a.out.resolve(strict=True)
    runtime_sha = b["sha"](HERE.parents[1]/"internal/compiler/runtime/native_worker_queue.rs")
    metadata = {"go_version":gv,"before_compiler_sha256":a.before_sha256,
                "after_compiler_sha256":a.after_sha256,"affinity_cpu":a.cpu,"cpu_quota":b["cpu_quota"](),
                "rounds":a.rounds,"ordinary_samples_per_arm":5,"builds":{}}
    summary = {}
    with tempfile.TemporaryDirectory(prefix="fixed-pool-batch-pair-") as temp:
        work = Path(temp)
        rust, versions = b["rust_tools"](work,go)
        metadata.update(versions)
        with (out/"raw.tsv").open("x",newline="") as f:
            w = csv.writer(f,delimiter="\t",lineterminator="\n")
            w.writerow(("case","lifetime","round","order","arm","sample","ns","indexed_digest"))
            for case in CASES:
                jobs,steps = b["CASES"][case]
                expected = b["expected"](jobs,steps)
                for mode in MODES:
                    pair = {}
                    for key in ("before","after"):
                        exe = getattr(a,key)
                        pair[key] = b["materialize"](case,mode,jobs,steps,work/key,out/key,
                                                     argparse.Namespace(compiler=exe),go,rust,expected,runtime_sha)
                    (old,om),(new,nm) = pair["before"],pair["after"]
                    compare_builds(case,mode,om,nm)
                    metadata["builds"][case+"/"+mode] = {"old":om,"new":nm}
                    binaries = {"go":(old["go"],go),"rust-old":(old["rust"],rust),"rust-new":(new["rust"],rust)}
                    rounds = []
                    for turn in range(a.rounds):
                        one = {}
                        for slot,arm in enumerate(order(turn)):
                            exe,env = binaries[arm]
                            result = b["run"]([taskset,"-c",str(a.cpu),exe,"3","5"],env,limit=15)
                            require(not result.stderr, ("native driver diagnostic", arm))
                            values,digest = b["parse"](result.stdout,expected,5)
                            require(digest==om["indexed_values_sha256"], "indexed output mismatch")
                            for idx,ns in enumerate(values):
                                w.writerow((case,mode,turn,slot,arm,idx,ns,digest))
                            one[arm]=median(values)
                        rounds.append(one)
                    summary[case+"/"+mode] = paired(rounds)
    b["json_file"](out/"inputs.json",metadata)
    b["json_file"](out/"summary.json",summary)
    for name,row in summary.items():
        print(name,"Go/old-generated/new-generated ns",row["go_ns"],row["rust-old_ns"],row["rust-new_ns"])


if __name__ == "__main__":
    main()
