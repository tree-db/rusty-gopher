#!/usr/bin/env python3
"""Profile the checked #352 OS-thread pool without replacing or instrumenting its code.

On a quiet Linux/amd64 runner with the existing benchmark's pinned tools:

    python3 -IB benchmarks/fixed-cpu-pool/profile.py \
        --compiler /path/to/go2rust --compiler-sha256 "$(sha256sum /path/to/go2rust | cut -d' ' -f1)" \
        --compiler-commit "$(git rev-parse HEAD)" --cpu 4 --out /new/evidence --perf

Optional --go-pprof records separate 3-second native Go fine-work profiles.
--self-test checks parsers, counters and launcher isolation without running a native workload.

The published matched timing reference is independent of these observations.
Idle executes zero jobs and exposes queue creation/worker launch/close/join.
Fine runs 512 indexed jobs and exercises the queue handoffs plus the short
kernel. Each is measured by the original drivers as fresh and reused, in both
Go and generated Rust. Here their internal stopwatch values are discarded:
process CPU/counters include warmup, OS process startup and result checks.
The idle case is a control, not a value to subtract or an internal timestamp.
Optional perf counters are a separate replay; no syscall traces are taken.
"""
import argparse
import json
import math
import os
from pathlib import Path
import re
import resource
import runpy
import shutil
import subprocess
import tempfile
from types import SimpleNamespace

HERE = Path(__file__).resolve().parent
ARCHIVE = HERE/"recorded/hosted-50555367240"
CASES = ("idle", "fine")
MODES = ("fresh", "reused")
EVENTS = ("task-clock", "context-switches", "cpu-migrations")
CPU_SECONDS = ("ru_utime", "ru_stime")
COUNTS = ("ru_nvcsw", "ru_nivcsw", "ru_minflt", "ru_majflt")


def need(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def process_usage(before, after):
    out = {k+"_us": round(1e6*(getattr(after,k)-getattr(before,k))) for k in CPU_SECONDS}
    out.update({k: getattr(after,k)-getattr(before,k) for k in COUNTS})
    need(all(v >= 0 for v in out.values()), "cumulative child rusage moved backwards")
    return out


def perf_values(report):
    values = {}
    for line in report.splitlines():
        fields = line.split("\t")
        if len(fields) < 3 or fields[2].strip() not in EVENTS:
            continue
        value, unit, event = (s.strip() for s in fields[:3])
        try:
            number = float(value)
        except ValueError:  # perf's <not supported>/<not counted>, never a zero.
            continue
        if math.isfinite(number) and number >= 0:
            values[event] = {"value": number, "unit": unit}
    return values


def perf_launcher_env():
    # perf can be a vendor shell wrapper that locates its own system helpers.
    # Do not give it the target's intentionally lean runtime PATH.
    return {"PATH": "/usr/bin:/bin", "LC_ALL": "C"}


def perf_command(cpu, taskset, perf, events, env_tool, target, target_env):
    return [taskset, "-c", str(cpu), perf, "stat", "--no-big-num", "-x", "\t",
            "-e", ",".join(events), "--", env_tool, "-i", "--",
            *(f"{k}={v}" for k,v in target_env.items()), *target]


def perf_replay(command, launcher_env, invoke=subprocess.run, timeout=15):
    try:
        result = invoke(command,env=launcher_env,stdin=subprocess.DEVNULL,
                        capture_output=True,timeout=timeout)
    except (OSError, subprocess.TimeoutExpired):
        return None
    return result if result.returncode == 0 else None


def perf_preflight(cpu, taskset, launcher_env):
    binary = shutil.which("perf", path=launcher_env["PATH"])
    true = shutil.which("true", path=launcher_env["PATH"])
    env_tool = shutil.which("env", path=launcher_env["PATH"])
    if not (binary and true and env_tool):
        return None, None, {e: "perf, true, or target environment wrapper unavailable" for e in EVENTS}
    state = {}
    for event in EVENTS:
        command = perf_command(cpu, taskset, binary, [event], env_tool, [true], {})
        p = perf_replay(command, launcher_env, timeout=5)
        state[event] = ("available" if p is not None and event in
                        perf_values(p.stderr.decode(errors="replace")) else
                        "permission, event, or counter format unavailable")
    return binary, env_tool, state


def matched_output(b, proc, case, mode, samples, golden):
    expected = golden["expected_indexed_values"][case]
    # Parse the entire indexed vector as usual, but do not retain any
    # stopwatch observations collected during profiling.
    _, digest = b["parse"](proc.stdout, expected, samples)
    need(digest == golden["builds"][f"{case}-{mode}"]["indexed_values_sha256"],
         "native profiling result differs from the archived shape")
    return digest


def matches_build(actual, archived):
    for field in ("worker_go", "go_driver", "rust_driver", "emitted", "indexed_values_sha256",
                  "worker_pool_starts_per_sample", "returned_words_per_call", "logical_jobs_per_sample"):
        need(actual[field] == archived[field], ("profiling source/build drift", field))


def self_test():
    samples = "10.5\tmsec\ttask-clock\t99\t100\n<not supported>\t\tcpu-migrations\n8\t\tcontext-switches\n"
    need(perf_values(samples) == {"task-clock":{"value":10.5,"unit":"msec"},
                                "context-switches":{"value":8.0,"unit":""}}, "bad perf preflight parser")
    old = SimpleNamespace(**dict.fromkeys(CPU_SECONDS+COUNTS,0))
    new = SimpleNamespace(ru_utime=.003, ru_stime=.002, ru_nvcsw=8, ru_nivcsw=2,ru_minflt=5,ru_majflt=0)
    need(process_usage(old,new) == dict(ru_utime_us=3000,ru_stime_us=2000,ru_nvcsw=8,ru_nivcsw=2,
                                       ru_minflt=5,ru_majflt=0), "bad per-process usage delta")
    reference = dict.fromkeys(("worker_go", "go_driver", "rust_driver", "emitted", "indexed_values_sha256",
                               "worker_pool_starts_per_sample","returned_words_per_call","logical_jobs_per_sample"),0)
    matches_build(reference, reference)
    try:
        matches_build(dict(reference,emitted={"wrong.rs":"not golden"}),reference)
    except RuntimeError:
        pass
    else:
        raise RuntimeError("accepted changed generated output")
    def unavailable(*args,**kw):
        raise subprocess.TimeoutExpired("mock perf",kw["timeout"])
    need(perf_replay(["unavailable"],{},unavailable) is None,
         "failed optional replay must leave the unwrapped counters usable")
    # A shell launcher like /usr/bin/perf on Ubuntu. Its helper commands must
    # succeed, but the monitored child must see only its own environment.
    launcher_env = perf_launcher_env()
    env_tool = shutil.which("env", path=launcher_env["PATH"])
    need(env_tool, "self-test requires the Linux system env utility")
    with tempfile.TemporaryDirectory(prefix="fixed-pool-perf-env-test-") as temp:
        root = Path(temp)
        taskset = root/"taskset"
        taskset.write_text('#!/bin/sh\n[ "$1" = -c ] || exit 1\nshift 2\nexec "$@"\n')
        wrapper = root/"perf"
        wrapper.write_text(
            '#!/bin/sh\nset -eu\n'
            'uname -s >/dev/null\n[ "$(basename /usr/lib/linux-tools/perf)" = perf ]\n'
            'while [ "$1" != -- ]; do shift; done\nshift\nexec "$@"\n')
        for command in (taskset, wrapper):
            command.chmod(0o700)
        target_env = {"PATH": str(root/"missing-tools"), "ONLY_TARGET": "space = value", "LC_ALL": "C.UTF-8"}
        command = perf_command(0, taskset, wrapper, EVENTS[:1], env_tool, [env_tool, "-0"], target_env)
        need(perf_replay(command, target_env) is None, "wrapper unexpectedly runs in the lean target environment")
        proc = perf_replay(command, launcher_env)
        expected = {f"{k}={v}".encode() for k,v in target_env.items()}
        need(proc is not None and not proc.stderr and set(proc.stdout.rstrip(b"\0").split(b"\0")) == expected,
             "optional perf launcher or exact target environment broken")
        _, _, missing = perf_preflight(0, taskset, {"PATH": str(root)})
        need(all(status == "perf, true, or target environment wrapper unavailable" for status in missing.values()),
             "missing target-environment wrapper did not disable optional perf")
    print("Profile parser, counters, exact build identity, optional fallback and shell launcher isolation passed; no native workload.")


def main():
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("--compiler", type=Path)
    p.add_argument("--compiler-sha256")
    p.add_argument("--compiler-commit")
    p.add_argument("--cpu", type=int)
    p.add_argument("--out", type=Path)
    p.add_argument("--perf", action="store_true", help="optional, preflighted perf stat replay")
    p.add_argument("--go-pprof", action="store_true", help="separate native Go fine-work CPU samples")
    p.add_argument("--self-test", action="store_true")
    args = p.parse_args()
    if args.self_test:
        self_test()
        return
    need(args.compiler and args.compiler_sha256 and args.compiler_commit and args.cpu is not None and args.out,
         "compiler, compiler SHA/commit, pinned CPU and new output are required")
    need(re.fullmatch(r"[0-9a-f]{40}",args.compiler_commit), "need full compiler source commit")
    need(args.cpu in os.sched_getaffinity(0), "selected CPU is not in the runner's affinity")
    need(not os.environ.get("GOCACHEPROG"), "unset GOCACHEPROG")
    b = runpy.run_path(str(HERE/"bench.py"))
    golden = json.loads((ARCHIVE/"inputs.json").read_text())
    old = json.loads((ARCHIVE/"summary.json").read_text())
    args.compiler = args.compiler.resolve(strict=True)
    need(b["sha"](args.compiler) == args.compiler_sha256, "compiler SHA mismatch")
    taskset = shutil.which("taskset")
    need(taskset, "taskset unavailable")
    go = {k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","TMPDIR","GOTMPDIR")
          if k in os.environ}
    go.update(b["GO_ENV"], GOMAXPROCS="1")
    gv = b["run"](["go","version"],go).stdout.decode().strip()
    need(gv == "go version go1.26.3 linux/amd64", "wrong Go version")
    args.out.mkdir(exist_ok=False)
    out = args.out.resolve(strict=True)
    runtime_sha = b["sha"](HERE.parents[1]/"internal/compiler/runtime/native_worker_queue.rs")
    launcher_env = perf_launcher_env()
    perf, env_tool, pre = (perf_preflight(args.cpu, taskset, launcher_env) if args.perf else
                           (None,None,{e:"not requested" for e in EVENTS}))
    events = [e for e in EVENTS if pre[e] == "available"]
    profile = dict(scope="isolated one-core process counters; not measured latency or a startup subtraction",
                   compiler_commit_reported_by_operator=args.compiler_commit,
                   compiler_sha256=args.compiler_sha256, cpu=args.cpu, quota=b["cpu_quota"](),
                   go_version=gv, historical_paired_timing_reference={c:old[c+"/one"] for c in CASES},
                   perf_preflight=pre, builds={}, observations=[], perf_observations=[])
    with tempfile.TemporaryDirectory(prefix="fixed-pool-profile-") as temp:
        work = Path(temp)
        rust, versions = b["rust_tools"](work,go)
        profile.update(versions)
        bins = {}
        for case in CASES:
            jobs, steps = b["CASES"][case]
            for mode in MODES:
                label = f"{case}-{mode}"
                bins[label], result = b["materialize"](case,mode,jobs,steps,work,out,args,go,rust,
                                                       golden["expected_indexed_values"][case],runtime_sha)
                matches_build(result,golden["builds"][label])
                profile["builds"][label] = result
        warmups, samples = 1, 32
        for case in CASES:
            for turn in range(4):
                for language, mode in b["order"](turn):
                    exe = bins[f"{case}-{mode}"][language]
                    argv = [exe,str(warmups),str(samples)]
                    env = go if language == "go" else rust
                    before = resource.getrusage(resource.RUSAGE_CHILDREN)
                    proc = b["run"]([taskset,"-c",str(args.cpu),*argv], env, limit=15)
                    after = resource.getrusage(resource.RUSAGE_CHILDREN)
                    need(not proc.stderr,"unwrapped profiling child wrote stderr")
                    observed = matched_output(b,proc,case,mode,samples,golden)
                    profile["observations"].append(dict(case=case,mode=mode,language=language,repeat=turn,
                        checked_invocations=samples+warmups,indexed_values_sha256=observed,
                        process_usage=process_usage(before,after)))
        # Complete all unwrapped runs before launching optional profilers.
        if events:
            for case in CASES:
                for language, mode in b["order"](0):
                    exe = bins[f"{case}-{mode}"][language]
                    argv = [exe,str(warmups),str(samples)]
                    env = go if language == "go" else rust
                    row = dict(case=case,mode=mode,language=language)
                    command = perf_command(args.cpu,taskset,perf,events,env_tool,argv,env)
                    result = perf_replay(command,launcher_env)
                    if result is not None:
                        row["indexed_values_sha256"] = matched_output(b,result,case,mode,samples,golden)
                        row["counters"] = perf_values(result.stderr.decode(errors="replace"))
                        row["missing_counters"] = [e for e in events if e not in row["counters"]]
                    else:
                        row["counters"] = {}
                        row["status"] = "perf replay unavailable; unwrapped rusage retained"
                    profile["perf_observations"].append(row)
        if args.go_pprof:
            for mode in MODES:
                exe = bins[f"fine-{mode}"]["go"]
                target = out/f"fine-{mode}.go.pprof"
                b["run"]([taskset,"-c",str(args.cpu),exe,"--profile",target],go,limit=15)
                need(target.stat().st_size > 0, "Go CPU profile is empty")
                top = b["run"](["go","tool","pprof","-top","-symbolize=local",exe,target],go)
                (out/f"fine-{mode}.go-pprof-top.txt").write_bytes(top.stdout)
    b["json_file"](out/"profile.json",profile)


if __name__ == "__main__":
    main()
