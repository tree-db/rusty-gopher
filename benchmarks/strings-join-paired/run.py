#!/usr/bin/env python3
"""Stage and run an offline Go / exact old emitter / exact new emitter comparison."""
import argparse
import collections
import csv
import hashlib
import itertools
import json
import os
from pathlib import Path
import platform
import re
import resource
import signal
import shutil
import statistics
import subprocess

HERE = Path(__file__).resolve().parent
LANES = ("go", "before", "after")
ORDERS = tuple(itertools.permutations(LANES))
SHAPES = {
    # Workload: (app, timed calls per process, counted calls per process).
    "nil": ("raw", 800_000, 2048),
    "empty-nonnil": ("raw", 800_000, 2048),
    "singleton-view": ("raw", 600_000, 2048),
    "two-tiny": ("raw", 350_000, 1024),
    "eight-empty-separator": ("raw", 220_000, 1024),
    "eight-offset-raw": ("raw", 180_000, 1024),
    "eight-all-empty": ("raw", 220_000, 1024),
    "64-short-growing": ("raw", 24_000, 512),
    "64-long-growing": ("raw", 2_000, 64),
    "quoted-fallback-early": ("flag", 8_000, 128),
    "quoted-fallback-late": ("flag", 8_000, 128),
    "quoted-success": ("flag", 8_000, 128),
}
QUOTED_SHA = "f93bc428b4c69cfcba69715e98e83d984bc897aae9074c55f27c88dc9b118ac7"
STRINGS_SHA = "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"


def require(predicate, message):
    if not predicate:
        raise ValueError(message)


def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def cmd(argv, env, cwd, deadline=90, quiet_output=False):
    with subprocess.Popen(list(map(str, argv)), cwd=cwd, env=env, stdout=subprocess.PIPE,
                          stderr=subprocess.PIPE, start_new_session=True) as proc:
        try:
            out, stderr = proc.communicate(timeout=deadline)
        except subprocess.TimeoutExpired:
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            proc.communicate()
            raise
    if proc.returncode or (quiet_output and stderr):
        raise RuntimeError(f"{argv[0]} failed ({proc.returncode}):\n{stderr.decode(errors='replace')}"
                           f"\n{out.decode(errors='replace')}")
    return out


def tape_cases(shape):
    for i in range(16):
        a = f"{i:02d}".encode()
        if shape == "nil":
            yield "nil", b"ignored", [], 0, 0, 0
            continue
        if shape.startswith("quoted-"):
            # Shell-style flags for external linking: single-quoted and
            # double-quoted args, spaces, long search paths and raw bytes.
            ordinary = [b"-Wl,--rpath", b"/opt/library with spaces/${ORIGIN}", b"-Xlinker", b"-rpath",
                        b"-Wl,-z,now", b"-Wl,-z,relro", b"-L/opt/" + b"bundle/" * 24 + a,
                        b"--tag='section one'", b'--name="section two"', b"--raw=\xff\x00",
                        b"-Wl,--whole-archive", b"libone.a", b"libtwo.a", b"-Wl,--no-whole-archive",
                        b"-Wl,-O2", b"./input " + a + b".o"]
            # Early and late contain exactly the same components; success
            # changes two quote bytes and still needs escaping.
            mixed = b'--define=\'path with "spaces"\'/' + a
            good = mixed.replace(b'"', b'?')
            args = ([mixed] + ordinary if shape.endswith("early") else ordinary + [mixed])
            if shape == "quoted-success":
                args[-1] = good
            yield "slice", b" ", args, 0, len(args), len(args)
            continue
        sep = b":"
        if shape == "empty-nonnil":
            args = []
        elif shape == "singleton-view":
            args = [b"held\x00\xff-" + a]
        elif shape == "two-tiny":
            args = [a, b"z"]
        elif shape == "eight-empty-separator":
            args, sep = [a, b"\x00", b"", b"abc", b"0", b"x", b"\xff", b"last"], b""
        elif shape == "eight-all-empty":
            args, sep = [b""] * 8, b""
        elif shape == "eight-offset-raw":
            args = [b"first" + a, b"\xff\xfe", "κ".encode(), b"", b"\x00\x80", b"u", b"\xed\xa0\x80", b"last"]
            sep = b":\x00\xff:"
        elif shape == "64-short-growing":
            args = [f"{j:02d}".encode() + a + b"abc" for j in range(64)]
            sep = b", "
        elif shape == "64-long-growing":
            args = [bytes([0x20 + j]) * (128 * (1 + j % 8)) + a + b"\x00\xff" for j in range(64)]
            sep = b"\t:|"
        else:
            raise ValueError(shape)
        # No offset in empty/two/tiny cases; short/long growing includes
        # trailing capacity; singleton/raw also tests nonzero start.
        if shape in {"singleton-view", "eight-offset-raw"}:
            yield "slice", sep, [b"BADLEFT"] + args + [b"BADEND"], 1, 1 + len(args), 1 + len(args)
        elif shape.endswith("growing"):
            yield "slice", sep, args + [b"BADCAP"], 0, len(args), len(args) + 1
        else:
            yield "slice", sep, args, 0, len(args), len(args)


def classify_expected(app, parts, sep):
    if app == "raw":
        return b"raw", sep.join(parts)
    if any(b'"' in v and b"'" in v for v in parts):
        return b"fallback", b" ".join(parts)
    quoted = []
    for v in parts:
        if not any(c in v for c in (b" ", b"\n", b"\r", b"\t", b"'", b'"')):
            quoted.append(v)
        else:
            q = b'"' if b"'" in v else b"'"
            quoted.append(q + v + q)
    return b"quoted", b" ".join(quoted)


def tapes(output):
    plan = {}
    for shape, (app, _, _) in SHAPES.items():
        weights = []
        lines, truth = bytearray(), bytearray()
        path = output / (shape + ".tape")
        expected = output / (shape + ".expected")
        for kind, sep, full, lo, hi, cap in tape_cases(shape):
            tag, data = classify_expected(app, full[lo:hi], sep)
            wanted = "raw" if app == "raw" else ("fallback" if "fallback" in shape else "quoted")
            require(tag.decode() == wanted, f"unintended path in {shape}")
            require(b"BADLEFT" not in data and b"BADEND" not in data and b"BADCAP" not in data, f"bad view in {shape}")
            cols = [kind, sep.hex(), str(lo), str(hi), str(cap), *(x.hex() for x in full)]
            lines.extend(("\t".join(cols) + "\n").encode("ascii"))
            truth.extend(tag + b"\t" + data.hex().encode("ascii") + b"\n")
            weights.append((len(data) + data[0] + data[len(data) // 2] + data[-1]) if data else 0)
        path.write_bytes(lines)
        expected.write_bytes(truth)
        plan[shape] = (path, expected, weights)
    return plan


def provenance(cli, env, work):
    gv = cmd(["go", "version"], env, work).decode().strip()
    rv = cmd(["rustc", "-vV"], env, work).decode().strip()
    require(gv.split()[-2:] == ["go1.26.3", "linux/amd64"], gv)
    require(rv.splitlines()[0].split()[1] == "1.93.1" and "host: x86_64-unknown-linux-gnu" in rv, rv)
    origin = Path(cmd(["go", "env", "GOROOT"], env, work).decode().strip()) / "src"
    require(sha(origin / "strings/strings.go") == STRINGS_SHA, "strings.go altered")
    require(sha(origin / "cmd/internal/quoted/quoted.go") == QUOTED_SHA, "quoted.go altered")
    compilers = {}
    for lane, pin in (("before", cli.before_sha256), ("after", cli.after_sha256)):
        p = getattr(cli, lane)
        require(sha(p) == pin, f"{lane}: sha256 not expected")
        meta = cmd(["go", "version", "-m", p], env, work).decode().splitlines()[0]
        require(meta.split()[-1] == "go1.26.3", f"{lane}: wrong build-time Go")
        compilers[lane] = pin
    require(len(set(compilers.values())) == 2, "old/new compiler same bytes")
    return origin, {"go": gv, "rustc": rv, "compiler_sha256": compilers}


def emitted_group(crate, package):
    # Mirror packageName() for the already-verified manifest import path.
    # --postprocess none emits the path attribute and declaration on one line.
    mod = "p_" + hashlib.sha256(package.encode("utf-8")).hexdigest()[:16]
    group = f"groups/{mod}/mod.rs"
    declaration = f'#[path="{group}"] pub mod {mod};'
    src = crate / "src"
    require((src / "lib.rs").read_text().splitlines().count(declaration) == 1
            and (src / group).is_file(), f"missing/ambiguous emitted module for {package}")
    return mod


def prepare(cli, env, rust_env, origin, work):
    src = work / "go-src"
    q = src / "cmd/internal/quoted"
    q.mkdir(parents=True)
    build_go = src / "cmd/bench"
    build_go.mkdir()
    probe = src / "joinprobe"
    probe.mkdir()
    (src / "go.mod").write_text("module example.invalid/joinbench\n\ngo 1.26.3\n")
    shutil.copyfile(origin / "cmd/internal/quoted/quoted.go", q / "quoted.go")
    shutil.copyfile(HERE / "raw-api.go.in", probe / "main.go")
    for file in ("driver", "go-time", "go-alloc"):
        shutil.copyfile(HERE / (file + ".go.in"), build_go / (file.replace("-", "_") + ".go"))

    bins, generated = {}, {}
    # Match the qualified stock-quoted Go profile in both Go drivers and
    # in both generated crates; no mixed stock/heap comparison.
    gflag = "-gcflags=all=-d=variablemakethreshold=0"
    profile = "go1.26.3-linux-amd64-v1-heap"
    for mode in ("time", "alloc"):
        dest = work / ("go-" + mode)
        tags = ["-tags", "rgalloc"] if mode == "alloc" else []
        cmd(["go", "build", "-p", "1", "-buildvcs=false", "-trimpath", gflag, *tags,
             "-o", dest, "./cmd/bench"], env, src, 180)
        for app in ("raw", "flag"):
            bins[app, "go", mode] = dest
    dirs = {}
    for lane in LANES[1:]:
        for app, path in (("raw", "./joinprobe"), ("flag", "./cmd/internal/quoted")):
            crate = work / f"{lane}-{app}-rust"
            cmd([getattr(cli, lane), "translate", "--source", src, "--package", path, "--tests", "omit",
                 "--postprocess", "none", "--append-profile", profile, "--out", crate], env, work)
            manifest = crate / "go2rust-manifest.json"
            rows = json.loads(manifest.read_text())["files"]
            source_file = "joinprobe/main.go" if app == "raw" else "cmd/internal/quoted/quoted.go"
            package = "example.invalid/joinbench/" + path.removeprefix("./")
            require([(r["go"], r["package"], r["role"], r["sha256"]) for r in rows] ==
                    [(source_file, package, "production", sha(src / source_file))], f"wrong emission {lane}/{app}")
            mod = emitted_group(crate, package)
            require(not list(crate.rglob("*.go")), f"Go source in generated crate {lane}/{app}")
            generated[lane, app] = {str(f.relative_to(crate)): sha(f) for f in sorted(crate.rglob("*")) if f.is_file()}
            if lane == "after":
                base = generated["before", app]
                tip = generated[lane, app]
                require(base.get("src/go_std.rs") != tip.get("src/go_std.rs"), f"{app}: adapter identical")
                require(base.keys() == tip.keys() and all(
                    base[k] == tip[k] for k in base if k not in {"src/go_std.rs", "src/go_string.rs"}),
                    f"{app}: change outside measured runtime helpers")
            (crate / "src/bin").mkdir()
            code = (HERE / (app + ".rs.in")).read_text().replace("PACKAGE", mod) + (HERE / "driver.rs.in").read_text()
            (crate / "src/bin/paired.rs").write_text(code)
            with (crate / "Cargo.toml").open("a") as f:
                f.write("\n[features]\ncount-alloc=[]\n")
            dirs[lane, app] = crate
    # Go oracle bins already built, private staged original Go absent for the
    # Rust builds/calls. Only the explicitly staged Rust driver code is added.
    shutil.rmtree(src)
    for (lane, app), crate in dirs.items():
        for mode in ("time", "alloc"):
            flags = ["--features", "count-alloc"] if mode == "alloc" else []
            cmd(["cargo", "build", "--quiet", "--offline", "--locked", "--release", "--bin", "paired", *flags],
                rust_env, crate, 120)
            dest = work / f"{lane}-{app}-{mode}"
            shutil.copyfile(crate / "target/release/paired", dest)
            dest.chmod(0o500)
            bins[app, lane, mode] = dest
            shutil.rmtree(crate / "target")
        require(sha(bins[app, lane, "time"]) != sha(bins[app, lane, "alloc"]), "same timing/instrumented binary")
    require(sha(bins["raw", "go", "time"]) != sha(bins["raw", "go", "alloc"]), "same timing/instrumented Go binary")
    return bins, generated


def measurement(cli, work, plan, bins):
    os.sched_setaffinity(0, {cli.cpu})
    empty = work / "empty"
    empty.mkdir()
    pin = os.sched_getaffinity(0)
    require(pin == {cli.cpu}, "not pinned")
    orders = [(i // 6, ORDERS[i % 6]) for i in range(cli.rounds)]
    positions = collections.Counter(tuple(order) for _, order in orders)
    require(len(positions) == 6 and set(positions.values()) == {cli.rounds // 6}, "unbalanced order")
    controls = {}
    samples = collections.defaultdict(dict)

    def one(app, lane, mode, path, n=None):
        count = mode.startswith("alloc")
        env = {"PATH": str(empty), "HOME": str(empty), "GOMAXPROCS": "1"}
        if count:
            # Disable collections, not allocation. Each count process is
            # independently launched with a fixed/small workload.
            env["GOGC"] = "off"
        p = bins[app, lane, "alloc" if count else "time"]
        cpu0 = resource.getrusage(resource.RUSAGE_CHILDREN)
        out = cmd([p, app, path, mode, *([n] if n is not None else [])], env, empty, 45, quiet_output=True)
        cpu1 = resource.getrusage(resource.RUSAGE_CHILDREN)
        return out, round(1e9 * ((cpu1.ru_utime - cpu0.ru_utime) + (cpu1.ru_stime - cpu0.ru_stime)))

    for app in ("raw", "flag"):
        path = next(plan[x][0] for x in SHAPES if SHAPES[x][0] == app)
        for lane in LANES:
            row = list(map(int, one(app, lane, "alloc-control", path)[0].split()))
            require(len(row) == 4 and row[:2] == [0, 0] and row[2] == 128 and
                    (row[3] >= 128 * 13 if lane == "go" else row[3] == 128 * 13),
                    f"{app}/{lane}: allocator calibration {row}")
            controls[f"{app}/{lane}"] = row

    for shape, (path, expected, _) in plan.items():
        for lane in LANES:
            got, _ = one(SHAPES[shape][0], lane, "check", path)
            require(got == expected.read_bytes(), f"{shape}/{lane}: byte or branch mismatch")

    def expected_checksum(weights, n):
        q, r = divmod(n, len(weights))
        return q * sum(weights) + sum(weights[:r])

    shapes = tuple(SHAPES)
    with (work / "raw.csv").open("x", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(("shape", "mode", "round", "position", "lane", "calls", "wall_ns",
                         "child_cpu_ns_including_start_setup_and_checks", "alloc_events", "alloc_bytes", "checksum"))
        for mode in ("time", "alloc"):
            for round_num, (_, order) in enumerate(orders):
                # Also rotate the workload order. Alloc passes use the same
                # balanced lane orders but binaries are separately compiled.
                k = round_num % len(shapes)
                for shape in shapes[k:] + shapes[:k]:
                    app, n_time, n_alloc = SHAPES[shape]
                    path, _, weights = plan[shape]
                    n = (max(16, round(n_time * cli.scale)) if mode == "time" else n_alloc)
                    check = expected_checksum(weights, n)
                    for pos, lane in enumerate(order):
                        raw, cpu = one(app, lane, mode, path, n)
                        vals = list(map(int, raw.split()))
                        require(vals[-1] == check and all(x >= 0 for x in vals), f"{shape}/{mode}/{lane}: incorrect output")
                        if mode == "time":
                            wall, h = vals
                            require(wall > 0 and cpu > 0, f"{shape}/{lane}: bad timing")
                            events = count_bytes = ""
                            sample = {"wall_ns": wall / n, "child_cpu_ns": cpu / n}
                        else:
                            events, count_bytes, h = vals
                            wall = ""
                            sample = {"alloc_events": events / n, "alloc_bytes": count_bytes / n}
                        samples[shape, mode, round_num][lane] = sample
                        writer.writerow((shape, mode, round_num, pos, lane, n, wall, cpu, events, count_bytes, h))
                    f.flush()

    def statistics_for(results):
        return {"median": statistics.median(results),
                "iqr": statistics.quantiles(results, n=4, method="inclusive")[::2],
                "min": min(results), "max": max(results)}

    summaries = {}
    for shape in shapes:
        values = {}
        for mode in ("time", "alloc"):
            for key in samples[shape, mode, 0]["go"]:
                data = {lane: [samples[shape, mode, n][lane][key] for n in range(cli.rounds)] for lane in LANES}
                values[key] = {lane: statistics_for(data[lane]) for lane in LANES}
                if mode == "time":
                    comparisons = (("after", "before"), ("after", "go"), ("before", "go"))
                    values[key]["paired_ratios"] = {
                        f"{a}/{b}": statistics_for([x / y for x, y in zip(data[a], data[b])])
                        for a, b in comparisons
                    }
        summaries[shape] = values
    (work / "summary.json").write_text(json.dumps(summaries, indent=2, sort_keys=True) + "\n")
    return controls


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--before", type=lambda x: Path(x).resolve(strict=True), required=True)
    p.add_argument("--after", type=lambda x: Path(x).resolve(strict=True), required=True)
    p.add_argument("--before-sha256", required=True)
    p.add_argument("--after-sha256", required=True)
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--cpu", type=int, required=True)
    p.add_argument("--rounds", type=int, default=18)
    p.add_argument("--scale", type=float, default=1.0, help="change # timed calls only (0.01-2.0)")
    p.add_argument("--go-cache-prog", help="explicit trusted local no-copy Go cache helper; off by default")
    cli = p.parse_args()
    require(cli.cpu in os.sched_getaffinity(0), "CPU not available")
    require(cli.rounds >= 18 and cli.rounds % 6 == 0, "require a multiple of six rounds, minimum 18")
    require(0.01 <= cli.scale <= 2.0, "scale must be between 0.01 and 2.0")
    require(all(re.fullmatch("[0-9a-f]{64}", x) for x in (cli.before_sha256, cli.after_sha256)), "invalid compiler pin")
    w = cli.out.resolve()
    w.mkdir(exist_ok=False)
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1", GOTOOLCHAIN="local", GOTELEMETRY="off",
               GOPROXY="off", GOSUMDB="off")
    for k in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(k, None)
    if cli.go_cache_prog is not None:
        env["GOCACHEPROG"] = cli.go_cache_prog
    origin, identity = provenance(cli, env, w)
    rust_tools = w / "rust-tools"
    rust_tools.mkdir()
    sysbin = Path(cmd(["rustc", "--print", "sysroot"], env, w).decode().strip()) / "bin"
    for tool in ("rustc", "rustdoc", "cargo"):
        (rust_tools / tool).symlink_to(sysbin / tool)
    for tool in ("cc", "gcc", "as", "ar", "ld"):
        (rust_tools / tool).symlink_to(Path(shutil.which(tool)).resolve(strict=True))
    require(not shutil.which("go", path=str(rust_tools)), "Go reachable in Rust build")
    native_home = w / "rust-home"
    native_home.mkdir()
    rust_env = {"PATH": str(rust_tools), "HOME": str(native_home), "CARGO_HOME": str(native_home / "cargo"),
                "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "RUSTFLAGS": "-Awarnings"}
    plan = tapes(w)
    binaries, emitted = prepare(cli, env, rust_env, origin, w)
    hashes = {"/".join(k): sha(v) for k, v in binaries.items()}
    pin_policy = Path(f"/sys/devices/system/cpu/cpu{cli.cpu}/cpufreq/scaling_governor")
    current_governor = pin_policy.read_text().strip() if pin_policy.is_file() else None
    identity.update({
        "cpu": cli.cpu, "governor": current_governor, "kernel": platform.release(),
        "cpu_model": next((line.split(":", 1)[1].strip() for line in Path("/proc/cpuinfo").read_text().splitlines()
                           if line.startswith("model name")), "unknown"),
        "rounds_per_mode": cli.rounds, "orders_per_block": ORDERS, "timed_calls_scale": cli.scale,
        "workloads": {shape: {"source": sha(v[0]), "expected_exact_bytes": sha(v[1]),
                              "logical_records": len(v[2]), "plan": SHAPES[shape]} for shape, v in plan.items()},
        "binaries_sha256": hashes, "go_strings_sha256": STRINGS_SHA, "go_quoted_sha256": QUOTED_SHA,
        "emission_before_driver_injection_sha256": {"/".join(k): v for k, v in emitted.items()},
        "driver_sha256": {f.name: sha(f) for f in sorted(HERE.glob("*.in"))}, "runner_sha256": sha(Path(__file__)),
        "go_append_profile": "go1.26.3-linux-amd64-v1-heap",
        "alloc_bytes_meaning": "Go TotalAlloc (allocator-rounded); Rust System requests incl full realloc sizes",
        "cpu_time_meaning": "child process user + system CPU incl startup, parsing, prewarm, and stdout",
    })
    (w / "environment.json").write_text(json.dumps(identity, indent=2, sort_keys=True) + "\n")
    controls = measurement(cli, w, plan, binaries)
    require(hashes == {"/".join(k): sha(v) for k, v in binaries.items()}, "prepared executable changed")
    for shape, (tape, expected, _) in plan.items():
        r = identity["workloads"][shape]
        require((sha(tape), sha(expected)) == (r["source"], r["expected_exact_bytes"]), f"{shape}: inputs changed")
    (w / "allocator-controls.json").write_text(json.dumps(controls, indent=2, sort_keys=True) + "\n")
    receipt = {n: sha(w / n) for n in ("allocator-controls.json", "environment.json", "raw.csv", "summary.json")}
    (w / "validated.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(f"Verified {len(SHAPES)} workloads, {cli.rounds} balanced rounds per mode, Go / old / new")


if __name__ == "__main__":
    main()
