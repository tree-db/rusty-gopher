#!/usr/bin/env python3
"""Paired native Go / actual generated Rust benchmark of the fixed OS-thread pool."""
import argparse
import csv
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import statistics
import subprocess
import tempfile
import time

HERE = Path(__file__).resolve().parent
ORIGIN = "b843564fe03850bcf6a33ba98eed6f248a0a6f9c"
MODULE = "example.invalid/fixedpoolbench"
PHASES = 8
WORKERS = 4
PROTOCOLS = ("fresh", "reused")
CASES = {"idle": (0, 0), "fine": (64, 7), "coarse": (8, 900)}
VARIANTS = [(lang, mode) for mode in PROTOCOLS for lang in ("go", "rust")]
MASK = (1 << 64) - 1
GO_ENV = dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64",
              GOAMD64="v1", CGO_ENABLED="0", GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="",
              GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off")
RUNTIME = "src/go_worker_queue.rs"
RUST_VERSION = "1.93.1"
UNKNOWN_QUOTA = "visible cgroup v2 CPU quota could not be verified"


def need(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def sha(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def json_file(path, data):
    with path.open("x") as f:
        json.dump(data, f, indent=2, sort_keys=True)
        f.write("\n")


def tree_hashes(root):
    return {p.relative_to(root).as_posix(): sha(p) for p in sorted(root.rglob("*")) if p.is_file()}


def run(argv, env, cwd=None, limit=120):
    proc = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                          capture_output=True, timeout=limit, check=False)
    need(proc.returncode == 0, (argv, proc.returncode, proc.stdout, proc.stderr))
    return proc


def fill(name, **values):
    template = (HERE / name).read_text()
    used = set(re.findall(r"@([A-Z]+)@", template))
    need(used == set(values), ("bad template inventory", name, used, set(values)))
    return re.sub(r"@([A-Z]+)@", lambda m: str(values[m[1]]), template)


def mask_for(jobs):
    need(jobs == 0 or 0 < jobs <= 128 and jobs & (jobs - 1) == 0, "jobs must be zero or a power of two")
    return max(jobs - 1, 0)


def kernel(seed, steps):
    x = seed + 1
    for i in range(steps):
        x = ((x * 5 + i + 1) & MASK) ^ (x >> 1)
    return x | 1


def expected(jobs, steps):
    mask = mask_for(jobs)
    fresh_inputs = list(range(jobs)) * PHASES
    reused_inputs = [i & mask for i in range(PHASES * jobs)]
    need(reused_inputs == fresh_inputs, "fresh/reused recurrence inputs differ")
    return [kernel(x, steps) for x in reused_inputs]


def per_variant(mode, jobs):
    need(mode in PROTOCOLS, 'wrong protocol')
    phases, calls = (1, PHASES) if mode == "fresh" else (PHASES, 1)
    need(phases * calls == PHASES, "protocols must perform the same number of phases")
    return phases, calls, phases * jobs


def source(mode, jobs, steps):
    phases, _, _ = per_variant(mode, jobs)
    # This recurrence has at most 32 fixed expression/statement nodes per
    # invocation outside the loop and 17 per iteration after AST grouping.
    # The real compiler independently enforces its own exact typed budget.
    need((32 + 17 * steps) * phases * jobs <= 1_048_576, "worker proof budget")
    return fill("pool.go.in", WORKERS=WORKERS, BATCHES=phases, JOBS=jobs, MASK=mask_for(jobs), STEPS=steps)


def drivers(mode, jobs, values):
    _, calls, chunk = per_variant(mode, jobs)
    mod = MODULE + "/" + mode
    arguments = dict(TOTAL=len(values), CALLS=calls, CHUNK=chunk,
                     VALUES=", ".join(map(str, values)))
    return (fill("driver.go.in", MODULE=mod, **arguments),
            fill("driver.rs.in", MODULE="p_" + digest(mod.encode())[:16], **arguments))


def check_translation(crate, src, mode, canonical_runtime):
    metadata = json.loads((crate / "go2rust-manifest.json").read_text())
    leaf_path = f"src/ported/{mode}/worker.rs"
    need(metadata["files"] == [dict(go=f"{mode}/worker.go", rust=leaf_path,
                                   package=MODULE+"/"+mode, role="production", sha256=sha(src))],
         ("unexpected manifest inventory", metadata))
    leaf = (crate / leaf_path).read_text()
    need(leaf.count("std::thread::scope(") == leaf.count("spawn_scoped(") == 1
         and leaf.index("spawn_scoped(") < leaf.index("for _g_batch")
         and "g_work(_g_id as u64)" in leaf and "pub fn g_work(" in leaf,
         "compiler output is not the checked reused OS-thread pool")
    if "_g_jobs.enqueue_fixed_cpu_range(" in leaf:
        runtime = HERE.parents[1] / "internal/compiler/runtime"
        base = (runtime / "native_worker_queue.rs").read_bytes()
        need(digest(base) == canonical_runtime, "wrong base checked Queue")
        canonical_runtime = digest(base + (runtime / "fixed_cpu_range_enqueue.rs").read_bytes())
    need(sha(crate / RUNTIME) == canonical_runtime, "not the expected shared checked Queue")


def values_sha(values):
    return digest(json.dumps(values, separators=(',', ':')).encode())


def parse(data, values, samples):
    table = [line.split("\t") for line in data.decode("ascii").splitlines()]
    need(len(table) == samples + 1, ("missing samples", len(table), samples))
    result, *seen = table[0]
    seen = list(map(int, seen))
    need(result == "result" and seen == values, "indexed output differs")
    need(all(len(r) == 2 and r[0] == "ns" and r[1].isdigit() and int(r[1]) > 0
             for r in table[1:]), "invalid duration")
    return [int(r[1]) for r in table[1:]], values_sha(seen)


def order(turn):
    # Four cyclic orders, reversing the next block, equalize order/position.
    k = turn % len(VARIANTS)
    base = VARIANTS[::(-1 if (turn // len(VARIANTS)) % 2 else 1)]
    return base[k:] + base[:k]


def mount_unescape(s):
    # mountinfo encodes space/tab/newline/backslash as octal. Decode a
    # single layer; a literal backslash in a pathname stays literal.
    return re.sub(r"\\(040|011|012|134)", lambda m: chr(int(m[1], 8)), s)


def absolute_proc_path(s):
    p = PurePosixPath(s)
    return p if p.anchor == "/" and ".." not in p.parts else None


def is_unified_cgroup_root(node, read):
    # A private cgroup namespace can also spell its delegated mount root "/".
    # The cgroup core interface identifies the genuine hierarchy root:
    # controllers exists on all cgroups, but type only on non-root cgroups.
    # The root exception says nothing about quotas when CPU is not in v2.
    try:
        if "cpu" not in read(node/"cgroup.controllers").split():
            return False
    except (OSError, ValueError):
        return False
    try:
        read(node/"cgroup.type")
    except FileNotFoundError:
        return True
    except (OSError, ValueError):
        pass
    return False


def mounted_cpu_quota(cgroups, mountinfo, read):
    def result(status, levels=(), visible=0, effective=None, root_na=False):
        return {"status": status, "cpu_max_levels": list(levels), "visible_levels_expected": visible,
                "effective_visible_cores": effective, "root_cpu_max_not_applicable": root_na}

    process = None
    hierarchies = set()
    for line in cgroups.splitlines():
        fields = line.split(":", 2)
        if len(fields) != 3:
            return result("unresolved")
        hierarchy, controllers, path = fields
        if not re.fullmatch(r"0|[1-9][0-9]*", hierarchy) or hierarchy in hierarchies:
            return result("unresolved")
        hierarchies.add(hierarchy)
        if hierarchy == "0":
            if controllers:
                return result("unresolved")
            process = absolute_proc_path(path)
        else:
            names = controllers.split(",")
            # A hybrid hierarchy can place CPU bandwidth in v1 even if the
            # v2 mount is genuine. Do not infer or probe any v1 quota here.
            if "cpu" in names or any(not name or name != name.strip() for name in names):
                return result("unresolved")
    if process is None:
        return result("unresolved")
    mounts = []
    for line in mountinfo.splitlines():
        left, marker, right = line.partition(" - ")
        fields = left.split()
        if not marker or len(fields) < 6 or right.split()[:1] != ["cgroup2"]:
            continue
        root, mount = (absolute_proc_path(mount_unescape(field)) for field in fields[3:5])
        if root is None or mount is None:
            continue
        try:
            within_mount = process.relative_to(root)
        except ValueError:
            continue
        mounts.append((len(root.parts), Path(mount), within_mount, root == PurePosixPath("/")))
    if not mounts:
        return result("unresolved")
    # Prefer the view exposing the most of the ancestor chain, not a
    # narrower bind mount that might omit the limiting parent. Among
    # equivalent views, accept a complete read from any mount.
    widest = min(row[0] for row in mounts)
    partial = result("unresolved")
    for depth, mount, within, root_path in mounts:
        if depth != widest:
            continue
        node = mount.joinpath(*within.parts)
        count = len(within.parts)+1
        levels, finite = [], []
        root_na = False
        while True:
            try:
                limit, period = read(node/"cpu.max").split()
                if not re.fullmatch(r"[1-9][0-9]*", period):
                    raise ValueError("invalid period")
                if limit != "max":
                    if not re.fullmatch(r"[1-9][0-9]*", limit):
                        raise ValueError("invalid quota")
                    finite.append(int(limit)/int(period))
                levels.append(f"{limit} {period}")
            except FileNotFoundError:
                if node == mount and root_path:
                    root_na = is_unified_cgroup_root(node, read)
            except (OSError, ValueError):
                pass
            if node == mount:
                break
            node = node.parent
        accounted = len(levels) + int(root_na)
        if accounted == count:
            return result("verified-limited" if finite else "verified-unlimited",
                          levels, count, min(finite) if finite else None, root_na)
        prior = len(partial["cpu_max_levels"]) + int(partial["root_cpu_max_not_applicable"])
        if not partial["visible_levels_expected"] or accounted > prior:
            partial = result("unresolved", levels, count, root_na=root_na)
    return partial


def cpu_quota():
    try:
        groups = Path("/proc/self/cgroup").read_text()
        mounts = Path("/proc/self/mountinfo").read_text()
    except (OSError, ValueError):
        groups = mounts = ""
    return mounted_cpu_quota(groups, mounts, lambda path: path.read_text())


def choose_affinity(request, available, locations, quota):
    available = sorted(available)
    need(available, "no allowed CPU for one-core timing")
    skip = None
    status = quota["status"]
    effective = quota["effective_visible_cores"]
    need(status in {"verified-limited", "verified-unlimited", "unresolved"}, "invalid quota status")
    if request:
        cpus = [int(i) for i in request.split(",")]
        need(len(cpus) == len(set(cpus)) == 4 and set(cpus) <= set(available),
             "--cpus must select four distinct CPUs allowed by this process")
        topo = [locations.get(c) for c in cpus]
        need(None not in topo and len(set(topo)) == 4 and len({v[0] for v in topo}) == 1,
             "select four physical cores on one socket, not SMT siblings")
        need(status != "unresolved", UNKNOWN_QUOTA + "; use --auto-affinity for one-core")
        need(effective is None or effective >= 4, "visible CPU quota below four cores")
    else:
        sockets = {}
        for c in available:
            socket_core = locations.get(c)
            if socket_core is not None:
                socket, core = socket_core
                sockets.setdefault(socket, {}).setdefault(core, c)
        candidates = [sorted(v.values())[:4] for v in sockets.values() if len(v) >= 4]
        if status == "unresolved":
            skip = UNKNOWN_QUOTA
        elif effective is not None and effective < 4:
            skip = "visible cgroup CPU quota is less than four cores"
        elif not candidates:
            skip = "four distinct same-socket physical core IDs are not exposed in the allowed affinity"
        cpus = (min(candidates) if not skip else [available[0]])
    masks = {"one": str(cpus[0])}
    if skip is None:
        masks["four"] = ",".join(map(str, cpus))
    topo = [{"cpu": c, "socket": locations[c][0] if c in locations else None,
             "core_id": locations[c][1] if c in locations else None} for c in cpus]
    return masks, topo, skip


def cpu_masks(request):
    allowed = os.sched_getaffinity(0)
    locations = {}
    for cpu in sorted(allowed):
        base = Path(f"/sys/devices/system/cpu/cpu{cpu}/topology")
        try:
            socket = int((base/"physical_package_id").read_text())
            core = int((base/"core_id").read_text())
        except (OSError, ValueError):
            continue
        if socket >= 0 and core >= 0:
            locations[cpu] = (socket, core)
    quota = cpu_quota()
    return (*choose_affinity(request, allowed, locations, quota), quota)


def exact_rust_version(exe, label, env, invoke=run):
    report = invoke([exe, "--version"], env).stdout.decode().strip()
    need(report.split()[:2] == [label, RUST_VERSION],
         (f"expected {label} {RUST_VERSION}", report))
    return report


def rust_bin(go_env, invoke=run):
    # Discovery can still call a rustup shim, not the toolchain executable.
    # Set the pin explicitly: the sanitized Go environment has dropped it,
    # and cwd/default rustup selection can change across Actions images.
    discovery = dict(go_env, RUSTUP_TOOLCHAIN=RUST_VERSION)
    if "RUSTUP_HOME" in os.environ:
        discovery["RUSTUP_HOME"] = os.environ["RUSTUP_HOME"]
    exact_rust_version("rustc", "rustc", discovery, invoke)
    sysroot = Path(os.fsdecode(invoke(["rustc", "--print", "sysroot"], discovery).stdout.strip()))
    need(sysroot.is_absolute(), "rustc returned a non-absolute sysroot")
    return sysroot/"bin"


def rust_tools(work, go_env):
    sysroot = rust_bin(go_env)
    tools, home = work/"tools", work/"home"
    tools.mkdir()
    home.mkdir()
    for name in ("cargo", "rustc", "rustdoc"):
        (tools/name).symlink_to((sysroot/name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ld", "ar"):
        sys_tool = shutil.which(name)
        need(sys_tool, ("missing system tool", name))
        (tools/name).symlink_to(Path(sys_tool).resolve(strict=True))
    # These links point to the real toolchain files, not rustup proxies.
    # Pin Cargo's compiler and rustdoc explicitly in the clean HOME/PATH too.
    env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home/"cargo"),
               RUSTC=str(tools/"rustc"), RUSTDOC=str(tools/"rustdoc"),
               CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
    if "TMPDIR" in go_env:
        env["TMPDIR"] = go_env["TMPDIR"]
    need(shutil.which("go", path=env["PATH"]) is None, "Rust build must be Go-free")
    versions = {"rust_version": exact_rust_version(env["RUSTC"], "rustc", env),
                "cargo_version": exact_rust_version(str(tools/"cargo"), "cargo", env)}
    return env, versions


def materialize(case, mode, jobs, steps, work, out, args, go_env, rust_env, values, runtime_sha):
    label = case+"-"+mode
    task = work/label
    gosrc = task/"golib"
    lib = gosrc/mode
    driver = gosrc/"cmd"/"probe"
    lib.mkdir(parents=True)
    driver.mkdir(parents=True)
    worker_source = lib/"worker.go"
    worker_source.write_text(source(mode, jobs, steps))
    (gosrc/"go.mod").write_text("module "+MODULE+"\n\ngo 1.26.3\n")
    go_driver, rs_driver = drivers(mode, jobs, values)
    (driver/"main.go").write_text(go_driver)
    observed = out/"sources"/label
    observed.mkdir(parents=True)
    (observed/"worker.go.txt").write_bytes(worker_source.read_bytes())
    (observed/"driver.go.txt").write_text(go_driver)
    (observed/"driver.rs.txt").write_text(rs_driver)
    crate = observed/"emitted"
    need(not os.path.lexists(crate), "emitted output already exists")
    run([args.compiler, "translate", "--source", gosrc, "--package", "./"+mode,
         "--tests", "omit", "--postprocess", "none", "--out", crate], go_env, cwd=gosrc)
    check_translation(crate, worker_source, mode, runtime_sha)
    generated = tree_hashes(crate)
    go_bin = task/"go-probe"
    run(["go", "build", "-p", "1", "-buildvcs=false", "-o", go_bin, "./cmd/probe"],
        go_env, cwd=gosrc)
    shutil.rmtree(gosrc)  # Only the generated Rust crate is available to Cargo.
    harness = task/"driver"
    (harness/"src").mkdir(parents=True)
    (harness/"src/main.rs").write_text(rs_driver)
    (harness/"Cargo.toml").write_text('[package]\nname="pool-probe"\nversion="0.0.0"\n'
        'edition="2021"\n[dependencies]\npool={package="go2rust-output", path='
        + json.dumps(os.fspath(crate), ensure_ascii=False) + '}\n')
    cargo = shutil.which("cargo", path=rust_env["PATH"])
    build_env = dict(rust_env, CARGO_TARGET_DIR=str(task/"target"))
    run([cargo, "generate-lockfile", "--offline"], build_env, cwd=harness)
    run([cargo, "build", "--release", "--offline", "--locked"], build_env, cwd=harness)
    rust_bin = task/"target/release/pool-probe"
    need(tree_hashes(crate) == generated, "Cargo modified actual emitted files")
    _, calls, chunk = per_variant(mode, jobs)
    return {"go": go_bin, "rust": rust_bin}, {
        "worker_go": sha(observed/"worker.go.txt"), "go_driver": sha(observed/"driver.go.txt"),
        "rust_driver": sha(observed/"driver.rs.txt"), "emitted": generated,
        "executables": {"go": sha(go_bin), "rust": sha(rust_bin)},
        "worker_pool_starts_per_sample": calls, "returned_words_per_call": chunk,
        "workers_per_pool": WORKERS, "logical_jobs_per_sample": len(values),
        "indexed_values_sha256": values_sha(values),
    }


def summarize(by_round):
    ans = {}
    for key, runs in by_round.items():
        for row in runs:
            need(set(row) == set(VARIANTS), "incomplete paired round")
        flat = {language+"_"+mode+"_ns": statistics.median(row[language, mode] for row in runs)
                for language, mode in VARIANTS}
        for mode in PROTOCOLS:
            flat[mode+"_rust_over_go_paired"] = statistics.median(
                row["rust", mode]/row["go", mode] for row in runs)
        for language in ("go", "rust"):
            flat[language+"_fresh_over_reused_paired"] = statistics.median(
                row[language, "fresh"]/row[language, "reused"] for row in runs)
        ans[key] = flat
    return ans


def self_test():
    for case, (jobs, steps) in CASES.items():
        values = expected(jobs, steps)
        need(source("fresh", jobs, steps).replace("batches = 1", "batches = 8", 1) ==
             source("reused", jobs, steps), "Go fixture bodies differ beyond phase count")
        for mode in PROTOCOLS:
            _, calls, chunk = per_variant(mode, jobs)
            need(calls * chunk == len(values), "different flatten length")
            source(mode, jobs, steps)
            drivers(mode, jobs, values)
        trans = b"result"+b"".join(b"\t"+str(v).encode() for v in values)+b"\nns\t100\n"
        need(parse(trans, values, 1) == ([100], values_sha(values)), "sample parser result")
        try:
            parse(trans, values, 2)
        except RuntimeError:
            pass
        else:
            raise RuntimeError("parsed a missing sample")
    for position in range(4):
        need({order(turn)[position] for turn in range(4)} == set(VARIANTS), "imbalanced order")
    need(kernel(0, 7) == 128895, "model does not match qualified #352 recurrence root")
    groups = "0::/tenant/job\n"
    mi = "42 3 0:26 /tenant /mount/cgroup\\040root rw - cgroup2 cgroup rw\n"
    cg_mount = Path("/mount/cgroup root")
    def read_with(parent, job="max 100000"):
        return lambda path: {cg_mount/"cpu.max":parent, cg_mount/"job/cpu.max":job}[path]
    two = mounted_cpu_quota(groups, mi, read_with("200000 100000"))
    need(two == {"status":"verified-limited", "effective_visible_cores":2,
                 "cpu_max_levels":["max 100000","200000 100000"], "visible_levels_expected":2,
                 "root_cpu_max_not_applicable":False},
         "did not resolve delegated mount and limiting ancestor")
    unlimited = mounted_cpu_quota(groups, mi, read_with("max 100000"))
    need(unlimited["status"] == "verified-unlimited" and unlimited["effective_visible_cores"] is None
         and unlimited["visible_levels_expected"] == 2, "known unlimited hierarchy")
    partial = mounted_cpu_quota(groups, mi, read_with("unreadable quota"))
    unknown = mounted_cpu_quota("0::/tenant2/job\n", mi, read_with("max 100000"))
    need(partial["status"] == unknown["status"] == "unresolved" and
         partial["visible_levels_expected"] == 2 and partial["cpu_max_levels"] == ["max 100000"] and
         unknown["visible_levels_expected"] == 0, "missing/other mount must not look unlimited")
    root_mount = "42 3 0:26 / /mount/root rw - cgroup2 cgroup rw\n"
    root_dir = Path("/mount/root")
    core = {root_dir/"cgroup.controllers": "cpu io memory", root_dir/"job/cpu.max": "200000 100000"}
    def fake(files, denied=()):
        def read(path):
            if path in denied:
                raise PermissionError(path)
            if path not in files:
                raise FileNotFoundError(path)
            return files[path]
        return read
    real = mounted_cpu_quota("0::/job\n", root_mount, fake(core))
    need(real == {"status":"verified-limited", "effective_visible_cores":2,
                  "cpu_max_levels":["200000 100000"], "visible_levels_expected":2,
                  "root_cpu_max_not_applicable":True},
         "genuine root has no cpu.max; accessible leaf still limits")
    full_root = mounted_cpu_quota("0::/job\n", root_mount,
                                  fake(core | {root_dir/"job/cpu.max":"max 100000"}))
    need(full_root["status"] == "verified-unlimited" and full_root["root_cpu_max_not_applicable"],
         "genuine root plus unlimited leaf")
    root_only = mounted_cpu_quota("0::/\n", root_mount, fake(core))
    need(root_only["status"] == "verified-unlimited" and root_only["root_cpu_max_not_applicable"]
         and root_only["visible_levels_expected"] == 1 and not root_only["cpu_max_levels"],
         "genuine root-only cgroup does not have a synthetic cpu.max")
    absent_leaf = mounted_cpu_quota("0::/missing\n", root_mount, fake(core))
    need(absent_leaf["status"] == "unresolved" and absent_leaf["root_cpu_max_not_applicable"]
         and absent_leaf["visible_levels_expected"] == 2, "genuine root must not hide a missing leaf")
    cases = (
        fake(core | {root_dir/"cgroup.type": "domain"}),  # Namespace-root spelling, not physical root.
        fake(core, [root_dir/"cgroup.type"]),
        fake(core, [root_dir/"cpu.max"]),
        fake(core | {root_dir/"cpu.max": "malformed"}),
        fake({root_dir/"job/cpu.max": "max 100000"}),    # No independently readable core file.
    )
    for reader in cases:
        bad_root = mounted_cpu_quota("0::/job\n", root_mount, reader)
        need(bad_root["status"] == "unresolved" and not bad_root["root_cpu_max_not_applicable"],
             "accepted an unproven root, permission error or malformed quota")
    delegated_mount = "42 3 0:26 /tenant /mount/root rw - cgroup2 cgroup rw\n"
    delegated = mounted_cpu_quota("0::/tenant/job\n", delegated_mount, fake(core))
    need(delegated["status"] == "unresolved" and not delegated["root_cpu_max_not_applicable"],
         "accepted missing quota at a delegated root with a genuine-root-like core fixture")
    def must_not_probe(path):
        raise RuntimeError(f"ambiguous or v1 CPU membership must not read {path}")
    malformed = ("0::/\n0::/job\n", "0:cpu:/\n0::/\n",
                 "3:cpuset:/one\n3:cpuacct:/two\n0::/\n", "3::/limited\n0::/\n",
                 "broken-v1-record\n0::/\n", "3: cpu,cpuacct:/limited\n0::/\n",
                 "3:cpu,cpuacct:/limited\n")
    # Exercise the exact hybrid witness and the v1 CPU arm independently:
    # even a readable finite v2 leaf in the mocked view must not mask v1 CPU.
    hybrid = mounted_cpu_quota("3:cpu,cpuacct:/limited\n0::/\n", root_mount, must_not_probe)
    hybrid_leaf = mounted_cpu_quota("0::/job\n3:cpu:/limited\n", root_mount, must_not_probe)
    for groups in malformed:
        need(mounted_cpu_quota(groups, root_mount, must_not_probe)["status"] == "unresolved",
             "ambiguous membership was accepted")
    no_v2_cpu = mounted_cpu_quota("0::/\n", root_mount,
                                  fake(core | {root_dir/"cgroup.controllers": "cpuacct cpuset io"}))
    for unsupported in (hybrid, hybrid_leaf, no_v2_cpu):
        need(unsupported["status"] == "unresolved" and not unsupported["root_cpu_max_not_applicable"],
             "wrong-hierarchy or unavailable CPU controller accepted")
    unrelated_v1 = "3:cpuacct:/name:with:colons\n4:cpuset:/team\n0::/job\n"
    need(mounted_cpu_quota(unrelated_v1, root_mount, fake(core)) == real,
         "unrelated v1 controllers interfered with a valid v2 CPU quota")
    topo = {0:(0,0), 1:(0,1), 2:(0,2), 3:(0,3), 4:(0,0)}
    full = choose_affinity(None, range(5), topo, unlimited)
    need(full[0] == {"one":"0", "four":"0,1,2,3"} and full[2] is None, "four distinct cores")
    for allowed, loc, quota in (([0,4], topo, unlimited), (range(5), topo, two),
                               (range(5), topo, unknown), (range(5), topo, partial),
                               (range(5), topo, hybrid), (range(5), topo, no_v2_cpu),
                               (range(4), {i:(i//2,i%2) for i in range(4)}, unlimited),
                               ([3], {}, unlimited)):
        limited = choose_affinity(None, allowed, loc, quota)
        need(set(limited[0]) == {"one"} and limited[2], "four-core skip must not be mislabeled")
        if quota["status"] == "unresolved":
            need(limited[2] == UNKNOWN_QUOTA, "unresolved case lost explicit skip reason")
    for request, quota in (("0,1,2,4",unlimited), ("0,1,2,3",unknown), ("0,1,2,3",two),
                           ("0,1,2,3",hybrid), ("0,1,2,3",no_v2_cpu)):
        try:
            choose_affinity(request, range(5), topo, quota)
        except RuntimeError:
            pass
        else:
            raise RuntimeError("accepted unsupported strict four-core topology or quota")
    # Simulate the exact hosted mismatch without launching any tool: the
    # default changed, but explicit discovery must still choose the pin.
    class Version:
        def __init__(self, stdout):
            self.stdout = stdout
    def fake_rustup(argv, env):
        selected = env.get("RUSTUP_TOOLCHAIN", "1.100.1")
        result = (f"rustc {selected} (mock)\n" if argv == ["rustc", "--version"]
                  else f"/pinned/{selected}\n")
        return Version(result.encode())
    incoming = {"PATH": "/runner/shims", "RUSTUP_TOOLCHAIN": "1.100.1"}
    need(rust_bin(incoming, fake_rustup) == Path("/pinned/1.93.1/bin") and
         incoming["RUSTUP_TOOLCHAIN"] == "1.100.1", "rustup discovery drifted to runner default")
    try:
        exact_rust_version("/pinned/bin/cargo", "cargo", {},
                           lambda argv, env: Version(b"cargo 1.100.1 (mock)\n"))
    except RuntimeError:
        pass
    else:
        raise RuntimeError("accepted a mismatching real Cargo executable")
    print("Model, equality, paired ordering, topology/quota and pinned Rust selection controls passed; no native build or timing.")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--compiler", type=Path, help="Go compiler translation executable (existing trusted artifact)")
    ap.add_argument("--compiler-sha256", help="required provenance for that executable")
    ap.add_argument("--compiler-commit", default=ORIGIN, help="upstream source ID used to build the compiler")
    cpu = ap.add_mutually_exclusive_group()
    cpu.add_argument("--cpus", help="require four physical indices on one socket, e.g. 5,6,7,8")
    cpu.add_argument("--auto-affinity", action="store_true",
                     help="choose four physical cores if exposed; otherwise time one core only")
    ap.add_argument("--timing-budget-seconds", type=int, default=120,
                    help="wall deadline for the timing sweep after building (default: 120)")
    ap.add_argument("--out", type=Path, help="new evidence directory")
    ap.add_argument("--rounds", default=12, type=int)
    ap.add_argument("--warmups", default=3, type=int)
    ap.add_argument("--samples", default=7, type=int)
    ap.add_argument("--profile-go", action="store_true", help="separate post-timing native Go CPU profiles")
    ap.add_argument("--self-test", action="store_true", help="pure source/model checks; no compiled artifacts")
    args = ap.parse_args()
    if args.self_test:
        self_test()
        return
    need(all((args.compiler, args.compiler_sha256, args.cpus or args.auto_affinity, args.out)),
         "missing benchmark arguments")
    need(10 <= args.timing_budget_seconds <= 600, "timing sweep deadline outside limit")
    need(re.fullmatch(r"[0-9a-f]{40}", args.compiler_commit), "expected a full compiler source commit")
    need(args.rounds % 4 == 0 and 4 <= args.rounds <= 64 and 1 <= args.warmups <= 64
         and 3 <= args.samples <= 31, "round/warmup/sample bounds")
    args.compiler = args.compiler.resolve(strict=True)
    need(sha(args.compiler) == args.compiler_sha256, "compiler SHA256 mismatch")
    need(not os.environ.get("GOCACHEPROG"), "unset GOCACHEPROG for this benchmark")
    caps, topology, skip_four, quota = cpu_masks(args.cpus)
    if skip_four is not None:
        print("Four cores skipped:", skip_four)
    affinity = shutil.which("taskset")
    need(affinity, "taskset not found")
    gov = {k: os.environ[k] for k in ("PATH", "HOME", "GOCACHE", "GOMODCACHE", "TMPDIR", "GOTMPDIR") if k in os.environ}
    gov.update(GO_ENV, GOMAXPROCS="4")
    go_version = run(["go", "version"], gov).stdout.decode().strip()
    need(go_version == "go version go1.26.3 linux/amd64", ("wrong Go toolchain", go_version))
    repo = HERE.parents[1]
    runtime_sha = sha(repo / "internal/compiler/runtime/native_worker_queue.rs")
    args.out.mkdir(exist_ok=False)
    out = args.out.resolve(strict=True)
    seen = {}
    methods = {"compiler_source_reported_by_operator": args.compiler_commit, "compiler_sha256": args.compiler_sha256,
               "cases_jobs_per_epoch_and_recurrence_steps": CASES, "epochs_per_sample": PHASES,
               "workers_per_pool": WORKERS, "rounds": args.rounds, "inner_samples": args.samples,
               "warmups": args.warmups, "go_version": go_version, "cpu_masks": caps, "topology": topology,
               "linux_release": os.uname().release, "architecture": os.uname().machine,
               "cpu_quota": quota, "four_core_skip_reason": skip_four,
               "timing_budget_seconds": args.timing_budget_seconds,
               "expected_indexed_values": {case: expected(*size) for case, size in CASES.items()},
               "shared_worker_queue_sha256": runtime_sha, "builds": {}}
    with tempfile.TemporaryDirectory(prefix="rg-fixed-pool-") as temp:
        work = Path(temp)
        rust, versions = rust_tools(work, gov)
        methods.update(versions)
        fixed = {}
        for case, (jobs, steps) in CASES.items():
            values = expected(jobs, steps)
            for mode in PROTOCOLS:
                key = case+"-"+mode
                fixed[key], methods["builds"][key] = materialize(
                    case, mode, jobs, steps, work, out, args, gov, rust, values, runtime_sha)
        json_file(out/"inputs.json", methods)
        deadline = time.monotonic() + args.timing_budget_seconds
        with (out/"raw.tsv").open("x", newline="") as f, (out/"equality.tsv").open("x", newline="") as ef:
            w = csv.writer(f, delimiter="\t", lineterminator="\n")
            w.writerow(["case", "cores", "round", "order", "language", "protocol", "sample", "ns"])
            eq = csv.writer(ef, delimiter="\t", lineterminator="\n")
            eq.writerow(["case", "cores", "round", "order", "language", "protocol",
                         "matched_iterations", "observed_indexed_values_sha256"])
            for case, (jobs, steps) in CASES.items():
                values = expected(jobs, steps)
                for mask, cpus in caps.items():
                    rounds = []
                    for r in range(args.rounds):
                        pair = {}
                        for slot, (language, mode) in enumerate(order(r)):
                            program = fixed[case+"-"+mode][language]
                            env = dict(gov, GOMAXPROCS=str(len(cpus.split(",")))) if language == "go" else rust
                            remaining = deadline-time.monotonic()
                            need(remaining > 0, "timing deadline exceeded; no complete receipt")
                            p = run([affinity, "-c", cpus, program, str(args.warmups), str(args.samples)],
                                    env, limit=min(15, remaining))
                            need(not p.stderr, ("native program wrote stderr", p.stderr))
                            row, checked = parse(p.stdout, values, args.samples)
                            eq.writerow([case, mask, r, slot, language, mode,
                                         args.warmups+args.samples, checked])
                            for i, ns in enumerate(row):
                                w.writerow([case, mask, r, slot, language, mode, i, ns])
                            pair[language, mode] = statistics.median(row)
                        rounds.append(pair)
                    seen[case+"/"+mask] = rounds
        summary = summarize(seen)
        for case, row in summary.items():
            print(case, "| fresh Go/Rust ns", row["go_fresh_ns"], row["rust_fresh_ns"],
                  "| reused Go/Rust ns", row["go_reused_ns"], row["rust_reused_ns"])
        if args.profile_go:
            for mode in PROTOCOLS:
                b = fixed["coarse-"+mode]["go"]
                cp = out/(mode+"-go-cpu.pprof")
                summary_file = out/(mode+"-go-cpu-top.txt")
                selected = caps.get("four", caps["one"])
                profile_env = dict(gov, GOMAXPROCS=str(len(selected.split(","))))
                p = run([affinity, "-c", selected, b, "--profile", cp], profile_env, limit=20)
                need(not p.stdout and not p.stderr and cp.stat().st_size > 0, "incomplete CPU profile")
                top = run(["go", "tool", "pprof", "-top", "-symbolize=local", b, cp], gov)
                summary_file.write_bytes(top.stdout)
        json_file(out/"summary.json", summary)  # Completion marker after all requested stages.


if __name__ == "__main__":
    main()
