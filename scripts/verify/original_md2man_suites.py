"""Original go-md2man and Blackfriday packages, separate from the staged libraries."""
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
from runpy import run_path
import shutil

LIB = run_path(str(Path(__file__).resolve().parents[2] / "tooling/ci/library_parity.py"))
TYPED = LIB["TYPED"]
require = LIB["require"]
MODULE = "github.com/cpuguy83/go-md2man/v2"
RENDERER = MODULE + "/md2man"
DEP = "github.com/russross/blackfriday/v2"
# Digests of the ordered (physical path, declaration) census and of all
# actual Test and child invocations at the two immutable source revisions.
PINS = {
    RENDERER: (17, 88, "28c086dde8d51e5ce722d8321d704660b5a9905aae58da3f1125a52cef5837e1",
               "5cfa6cda5c6772e964238834c00c8852a2588c0b9130a56bd1a0b96aa3f04b01"),
    DEP: (65, 0, "8e679690d9f6a4942d94ab9d80c95251616b7437d21c1fc259fef4cfe99aa443",
          "7243cd4394270c5d443c7733408cd646ea6e9a8c3d866cd1666c7758160fd421"),
}


def digest(records):
    return hashlib.sha256(json.dumps(records).encode()).hexdigest()


def original_roots(source, metadata):
    # These exact files have only single-line Test declarations. Any change
    # to that assumption must also change the independently pinned census.
    roots = {}
    for name in sorted(metadata["files"]):
        code = (source / name).read_bytes()
        matches = re.findall(rb"(?m)^func[ \t]+((?:Test|Example)\w*)[ \t]*\(", code)
        roots[name] = [item.decode() for item in matches]
    declared = [(path, name) for path, names in roots.items() for name in names]
    require(not any(n.startswith("Example") for _, n in declared),
            "unsupported-example", "a Go Example requires separate execution evidence")
    count, _, expected, _ = PINS[metadata["package"]]
    require(len(declared) == len({n for _, n in declared}) == count and digest(declared) == expected,
            "source-census", "missing, moved or duplicate Test declaration")
    return roots


def package_events(raw, package):
    groups = {package: []}
    if package == RENDERER:
        groups[MODULE] = []
    for line in raw.splitlines():
        event = LIB["decode"](line)
        require(event.get("Package") in groups, "package-census", "unexpected original test package")
        groups[event["Package"]].append(event)
    if MODULE in groups:
        command = groups[MODULE]
        require([e["Action"] for e in command] == ["start", "output", "skip"]
                and "[no test files]" in command[1]["Output"] and all("Test" not in e for e in command),
                "package-census", "missing or unexpected testless command result")
    return groups[package]


def native_comparison(events, package):
    """Retain raw events. Compare root outcomes independently of worker scheduling."""
    count, children, _, run_pin = PINS[package]
    runs = [e["Test"] for e in events if e["Action"] == "run"]
    require(not any(name.startswith("Example") for name in runs),
            "unsupported-example", "cannot credit a runnable Example as a Test")
    require(len(runs) == count + children and digest(runs) == run_pin,
            "native-census", "actual Test and child inventory changed")
    if package == RENDERER:
        return events
    # The pinned Blackfriday tests have no subtests. 64 call t.Parallel.
    # Require every real pause, continuation and terminal event. Retain the
    # native root discovery order for the sequential Rust outcome comparison.
    control = [e for e in events if "Test" not in e and e["Action"] != "output"]
    require([e["Action"] for e in control] == ["start", "pass"]
            and events[0] == control[0] and events[-1] == control[1],
            "package-census", "incomplete Blackfriday package events")
    grouped = {name: [] for name in runs}
    for e in events:
        if "Test" in e and e["Action"] != "output":
            grouped[e["Test"]].append(e)
    sequences = Counter(tuple(e["Action"] for e in row) for row in grouped.values())
    require(sequences == {("run", "pause", "cont", "pass"): 64, ("run", "pass"): 1},
            "native-outcome", "incomplete, failed or skipped Blackfriday Test")
    return [control[0], *(e for row in grouped.values() for e in (row[0], row[-1])), control[1]]


def selected_inputs(source, metadata, listed, files, selected, dependency):
    package = metadata["package"]
    packages = {MODULE, RENDERER} if package == RENDERER else {DEP}
    require(Counter(r["ImportPath"] for r in listed) == Counter(packages),
            "package-census", "original go list package selection changed")
    tests = {}
    for row in listed:
        owner = row["ImportPath"]
        parent = Path("md2man") if owner == RENDERER else Path(".")
        require(row["Dir"] == str(source / parent) and row["Module"].get("Main")
                and row["Module"]["Path"] == selected[owner]["owner"] and not row["Module"].get("Replace")
                and not any(row.get(k) for k in ("Error", "DepsErrors", "Incomplete", "CgoFiles"))
                and sorted(str(parent / name) for name in row["GoFiles"]) ==
                sorted(item["path"] for item in selected[owner]["source"]),
                "package-census", "original package files differ from verified selection")
        for role in ("TestGoFiles", "XTestGoFiles"):
            for name in row.get(role, []):
                path = str(parent / name)
                require(owner == package and path not in tests, "package-census", "unexpected test file")
                tests[path] = role
    require(tests == {name: item["role"] for name, item in metadata["files"].items()}
            and set(tests) == {name for name in files if name.endswith("_test.go")},
            "package-census", "original test source selection differs")
    roster = {name: files[name] for name in tests}
    production = {}
    for owner in sorted({package, DEP}):
        external = owner != package
        prefix = f"@modules/{DEP}@v2.1.0/" if external else ""
        for item in selected[owner]["source"]:
            name = item["path"]
            leaf = (dependency if external else files)[name]
            require(leaf["sha256"] == item["sha256"], "source-census", "production input changed")
            roster[prefix + name] = leaf
            production[prefix + name] = owner
    metadata.update(selected_files=roster, production_packages=production)


def run_suite(row, rows, folder, source_dir, verified, selected, dependency, package, parse_stream,
              cli, go, env, rust_env, tools):
    folder.mkdir()
    source = folder / "source"
    shutil.copytree(source_dir, source, ignore=shutil.ignore_patterns(".git"))
    files, sha = LIB["source_inventory"](source)
    require({k: v["sha256"] for k, v in files.items()} == {k: v["sha256"] for k, v in verified.items()},
            "source-census", "staged originals differ from the verified source")
    row["source"] = {"sha256": sha, "files": files}
    pattern = "./md2man" if package == RENDERER else "."
    native = row["native"]

    def run(label, *args):
        tools.verify()
        with LIB["checkpoint"](folder, rows):
            return LIB["successful"]([go, *args], source, env, folder, label, native["steps"])

    listed = parse_stream(run("packages", "list", "-json", "-mod=readonly", "./..."))
    info = run("variants", "list", "-test", "-json", "-mod=readonly", pattern)
    metadata = TYPED["native_test_package"](info, (source / pattern).resolve(), source)
    require(metadata["package"] == package, "package-census", "unexpected original test variant")
    metadata["pattern"] = pattern
    selected_inputs(source, metadata, listed, files, selected, dependency)
    row["selection"] = metadata
    native["packages"] = [r["ImportPath"] for r in listed]
    roots = original_roots(source, metadata)
    raw = run("original", "test", "-mod=readonly", "-json", "-buildvcs=false", "-count=1",
              "-parallel=1", "-timeout=2m", "./...")
    observed = package_events(raw, package)
    if package == RENDERER:
        native["command"] = {"package": MODULE, "status": "no-test-files", "roots": []}
    comparison = native_comparison(observed, package)
    normalized = b"\n".join(json.dumps(e).encode() for e in comparison)
    events, expected = LIB["collect_native"](normalized, source, {"roots": roots}, metadata)
    native.update(status="passed", roots=LIB["record"](expected), events=events,
                  raw_sha256=hashlib.sha256(raw).hexdigest(),
                  parallel=[e["Test"] for e in observed if e["Action"] == "pause"])
    for backend in ("typed-ir", "legacy"):
        tools.verify()
        product = {"backend": backend, "status": "unrun", "emitted": False,
                   "expect_refusal": None, "steps": {}, "baseline_match": False,
                   "profiles": {mode: {"status": "unrun", "executed": False, "built": False,
                                       "full_suite": False, "roots": []} for mode in LIB["PROFILES"]}}
        row["products"][backend] = product
        LIB["collect_product"](product, cli, source, files, expected, metadata, events, env,
                               rust_env, tools, folder / backend, rows)
        if product["steps"].get("translate", {}).get("exit") == 2:
            record_diagnostic(product, folder / backend / "translate.stderr")


def record_diagnostic(product, path):
    try:
        with LIB["retained_file"](path, "invalid-evidence") as stream:
            raw = stream.read()
    except (OSError, RuntimeError) as exc:
        product["diagnostic_error"] = LIB["failure"](exc)
        return
    try:
        product["diagnostic"] = LIB["decode"](raw)
    except (ValueError, RecursionError, LIB["Failure"]):
        product["diagnostic"] = raw.decode("utf-8", errors="replace")


def check_receipt(path, expected, detail):
    try:
        with LIB["retained_file"](path, "stale-receipt") as stream:
            actual = hashlib.file_digest(stream, "sha256").hexdigest()
    except (OSError, RuntimeError) as exc:
        raise LIB["Failure"]("stale-receipt", f"{detail}: {exc}") from exc
    require(actual == expected, "stale-receipt", detail)


def recheck_receipts(out, rows):
    for key, row in rows.items():
        if "error" in row:
            continue
        directory = out / key
        check_receipt(directory / "original.stdout", row["native"]["raw_sha256"], "native original events changed")
        typed = row["products"]["typed-ir"]
        for mode, profile in typed["profiles"].items():
            if profile["full_suite"]:
                receipt = directory / "typed-ir" / f"{mode}-original-tests.json"
                check_receipt(receipt, profile["receipt_sha256"], "typed execution receipt changed")


def accepted(rows):
    if set(rows) != {"renderer", "blackfriday"}:
        return False
    for key, package in (("renderer", RENDERER), ("blackfriday", DEP)):
        row = rows[key]
        native = row["native"]
        if row.get("error") or native["status"] != "passed" or row["selection"]["package"] != package:
            return False
        if package == RENDERER and native.get("command") != {
                "package": MODULE, "status": "no-test-files", "roots": []}:
            return False
        typed = row["products"]["typed-ir"]
        if (typed.get("error") or typed["status"] != "passed" or not typed["emitted"]
                or set(typed["profiles"]) != {"debug", "release"}):
            return False
        for profile in typed["profiles"].values():
            if (profile["status"] != "passed" or not profile["built"] or not profile["executed"]
                    or not profile["full_suite"] or not profile.get("executable_sha256")
                    or not profile.get("receipt_sha256")
                    or not native["roots"] or profile["roots"] != native["roots"]):
                return False
    return True


def recheck(report, out, dep_root, archive):
    """Revoke stale observations without promoting any earlier failure."""
    if "error" in report:
        return
    rows = report["rows"]
    try:
        LIB["recheck_inputs"](out, rows)
        recheck_receipts(out, rows)
        LIB["verify_tools"](report["tools"])
        LIB["verify_tree"](dep_root, archive, "source-mutated")
        if not accepted(rows):
            report["status"] = "failed"
    except LIB["EVIDENCE_ERRORS"] as exc:
        report.update(status="failed", error=LIB["failure"](exc))
        for row in rows.values():
            LIB["fail_row"](row, exc)


def qualify(cli, compiler_sha, out, upstream, tracked, dep_root, archive, cache, selected, go, parse_stream):
    out.mkdir(mode=0o700)
    tmp = out / "tmp"
    tmp.mkdir()
    rows, steps = {}, {}
    report = {"schema": "rg-original-md2man-suites/v1", "compiler_sha256": compiler_sha,
              "status": "failed", "steps": steps, "rows": rows}
    try:
        env = LIB["go_environment"](tmp)
        env.update(GOMODCACHE=str(cache), GOMAXPROCS="2")
        require(LIB["select_go"](env) == str(Path(go).resolve()), "wrong-toolchain", "suite SDK differs")
        go = str(Path(go).resolve())
        pinned = {"compiler": LIB["tool_identity"](cli), "go": LIB["tool_identity"](go)}
        require(pinned["compiler"]["sha256"] == compiler_sha,
                "tool-mutated", "staged compiler changed before suite qualification")
        report["tools"] = pinned
        rust_env = LIB["native_tools"](out, env, steps, go, pinned)
        LIB["bind_go_path"](env, go)
        keys = [k for k in LIB["PROFILE"] if k.startswith("GO") or k == "CGO_ENABLED"]
        keys.extend(["GOROOT", "GOVERSION", "GOCACHE", "GOCACHEPROG", "GOMODCACHE"])
        effective = LIB["decode"](LIB["successful"]([go, "env", "-json", *keys], out, env, out, "env", steps))
        LIB["check_go_profile"](effective, env, go)
        report["go_environment"] = effective
        tools = LIB["RunTools"](pinned)
        for key, package, original, roster in (("renderer", RENDERER, upstream, tracked),
                                               ("blackfriday", DEP, dep_root, archive)):
            row = {"native": {"status": "failed", "steps": {}, "roots": []}, "products": {}}
            rows[key] = row
            try:
                run_suite(row, rows, out / key, original, roster, selected, archive, package,
                          parse_stream, cli, go, env, rust_env, tools)
            except LIB["EVIDENCE_ERRORS"] as exc:
                LIB["fail_row"](row, exc)
        tools.verify()
        if accepted(rows):
            report["status"] = "passed"
        recheck(report, out, dep_root, archive)
    except LIB["EVIDENCE_ERRORS"] as exc:
        report.update(status="failed", error=LIB["failure"](exc))
        for row in rows.values():
            LIB["fail_row"](row, exc)
    (out / "result.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    return report
