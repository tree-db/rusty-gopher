"""Count the expected rows, distinguish refusals from failures, preserve previous wins."""
import argparse
import csv
import hashlib
import json
import os
import re
import runpy
import shutil
import subprocess
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def require(ok, message):
    if not ok:
        raise ValueError(message)


def tsv(p):
    with p.open() as f:
        return list(csv.DictReader(f, delimiter="\t"))


def allowed_go_load(row):
    # The frozen lesson imports encoding/json/v2, which is intentionally
    # disabled on this Go profile. Do not excuse any other loader error, even
    # on this slug or on a lesson already refusing for a different reason.
    if row["id"] != "json" or row.get("git_blob") != "157de3b8c4f29d964c8b0ac2a11458af187d7e93":
        return False
    detail = row.get("diagnostic", {}).get("detail", "")
    lines = [line.strip() for line in detail.splitlines() if line.strip()]
    package = "package example.invalid/gobyexample/json"
    excluded = re.compile(r"imports encoding/json/v2: build constraints exclude all Go files in .*/encoding/json/v2")
    return bool(lines) and any(excluded.fullmatch(line) for line in lines) and all(
        excluded.fullmatch(line) or line in {package, "encoding/json/v2: " + package}
        for line in lines)


def tutorial(out, with_behavior=False):
    baseline = tsv(ROOT/"audits/go-by-example/coverage-b728bb0/ledger.tsv")
    read = lambda name: [json.loads(l) for l in (out/name).read_text().splitlines()]
    a, n = read("admission.jsonl"), read("native.jsonl")
    passed_before = {x["lesson"] for x in baseline if x["admission"] == "admitted"}
    admitted = {x["id"] for x in a if x["status"] == "admitted"}
    require(len(a) == len({x["id"] for x in a}) == 85, "incomplete 85-source admission census")
    require({x["id"] for x in a} == {x["lesson"] for x in baseline}, "changed tutorial cohort")
    require(all(x["status"] in {"admitted","refused"} for x in a), "non-compiler admission failures")
    for row in a:
        if row["status"] == "refused":
            code = row.get("diagnostic", {}).get("code")
            require(bool(code), f"{row['id']}: missing compiler refusal diagnostic")
            require(code != "go-build" or allowed_go_load(row),
                    f"{row['id']}: unexpected Go loader failure: {row.get('diagnostic')}")
    require(not passed_before - admitted, f"lost previous admissions: {sorted(passed_before-admitted)}")
    require(len(n) == len(admitted) and {x["id"] for x in n} == admitted, "missing native results")
    require(all(x["status"] in {"verified","both-build-not-run"} for x in n), "native build or runtime failure")
    print(f"85 unchanged programs: {len(admitted)} admitted; native {dict(Counter(x['status'] for x in n))}")
    report = {"admission":dict(Counter(x["status"] for x in a)),
              "native":dict(Counter(x["status"] for x in n))}
    if with_behavior:
        report["runtime"] = tutorial_behavior(out, {r["id"]: r for r in a if r["id"] in admitted},
                                              {r["id"] for r in n if r["status"] == "verified"})
    return report


def tutorial_behavior(out, admitted, broad_exact):
    replay = runpy.run_path(str(ROOT/"tooling/ci/tutorial_behavior.py"))
    cases, profiles, trials = (replay[k] for k in ("CASES", "PROFILES", "TRIALS"))
    digest = (out/"compiler-sha256").read_text().strip()
    require(re.fullmatch("[0-9a-f]{64}", digest), "missing compiler identity")
    paths = ROOT/"audits/go-by-example/batch-safe-run.txt"
    allowed = {line.split()[1] for line in paths.read_text().splitlines() if line.startswith("default ")}
    summary = json.loads((out/"default/summary.json").read_text())
    require(summary["compiler_sha256"] == digest and summary["compiler_unchanged"]
            and summary["upstream_commit"] == replay["PIN"] and summary["profile"] == "default"
            and len(summary["selected"]) == len(allowed) and set(summary["selected"]) == allowed,
            "exact tutorial batch provenance mismatch")
    exact = [json.loads(l) for l in (out/"default/results.jsonl").read_text().splitlines()]
    require(len(exact) == len(allowed) and {r["id"] for r in exact} == allowed,
            "incomplete exact tutorial batch")

    def source_matches(row, expected):
        return row.get("git_blob") == expected["git_blob"] and row.get("go_sha256") == expected["go_sha256"]

    def stream(stem, suffix, receipt):
        path = Path(str(stem) + "." + suffix)
        raw = path.read_bytes()
        require(hashlib.sha256(raw).hexdigest() == receipt[suffix+"_sha256"],
                f"{path}: transcript digest mismatch")
        return raw

    for row in exact:
        slug = row["id"]
        outcomes = row["native"]["outcomes"]
        require(slug in admitted and row["profile"] == "default" and row["status"] == "verified"
                and row["native"]["status"] == "verified" and row["admission"]["status"] == "admitted"
                and source_matches(row["admission"], admitted[slug])
                and source_matches(row["native"], admitted[slug])
                and set(outcomes) == set(profiles) and outcomes["go"]["exit"] == 0
                and all(outcomes[p] == outcomes["go"] for p in profiles),
                f"{slug}: exact replay did not match paired default profiles")
        for profile, receipt in outcomes.items():
            for suffix in ("stdout", "stderr"):
                stream(out/"default/transcripts"/slug/profile, suffix, receipt)

    seen = set()
    expected = {(slug, p, i) for slug in cases for p in profiles for i in range(trials)}
    timed = runpy.run_path(str(ROOT/"scripts/verify/verify-timed-workers.py"))
    pools = runpy.run_path(str(ROOT/"scripts/verify/verify-native-worker-pool.py"))
    behavior_data = (out/"behavior/behavior.jsonl").read_bytes()
    for line in behavior_data.splitlines():
        row = json.loads(line)
        slug, profile, trial = key = (row["id"], row["profile"], row["trial"])
        require(key in expected and key not in seen, f"unexpected or duplicate causal replay {key}")
        require(slug in admitted and row["oracle"] == cases[slug] and row["outcome"] == "verified"
                and row["compiler_sha256"] == digest and row["upstream"] == replay["PIN"]
                and source_matches({**row, "go_sha256": row["source_sha256"]}, admitted[slug])
                and row["exit"] == 0 and type(row["elapsed_ns"]) is int,
                f"{key}: causal replay did not verify at this compiler and source")
        seen.add(key)
        stem = out/"behavior/transcripts"/slug/f"{profile}.{trial}"
        raw = stream(stem, "stdout", row)
        err = stream(stem, "stderr", row)
        if slug == "worker-pools":
            require(not err, f"{key}: unexpected stderr")
            pools["trace"](raw, False, row["elapsed_ns"])
        else:
            # The live replay also verifies the separately observable prefix for
            # Channel Synchronization; a post-run transcript cannot prove that edge.
            timed["observe"](slug, (row["exit"], raw, err), row["elapsed_ns"]/1e9)
            if slug == "waitgroups":
                replay["validate_waitgroup_timing"](raw, row.get("stdout_line_observations_ns"), row["elapsed_ns"])
    require(seen == expected, f"missing causal Rust or Go trials: {sorted(expected-seen)}")
    runtime = allowed | set(cases)
    report = {"cohort": 85, "scope": "no-input exact and causal; input-aware union is runtime-union.json",
              "default_three_way_exact": sorted(allowed),
              "default_three_way_exact_count": len(allowed), "default_three_way_causal": sorted(cases),
              "default_three_way_causal_count": len(cases), "default_three_way_verified": len(runtime),
              "causal_receipts_sha256": hashlib.sha256(behavior_data).hexdigest(),
              "broad_default_debug_exact_only_rows": sorted(broad_exact - runtime),
              "default_admitted_without_no_input_or_causal_proof": sorted(set(admitted)-runtime)}
    print(f"Default no-input or causal scope on this compiler: {len(runtime)}/85 "
          f"({len(allowed)}/85 exact three-way, {len(cases)}/85 causal three-way).")
    return report


def native_coverage(passed, native, paired):
    """Count matched native profiles, not merely compiler emissions."""
    groups = {}
    for row in native:
        key = row["cohort"], row["package"], row["mode"]
        profile = row["rust_profile"]
        by_profile = groups.setdefault(key, {})
        require(profile not in by_profile, f"{key}: duplicate native profile {profile}")
        by_profile[profile] = row
    require(set(groups) == passed, "native rows do not cover exactly the emitted package/mode rows")
    counts = Counter()
    confirmed = set()
    root_counts = Counter((cohort, package) for cohort, package, _ in paired)
    for (cohort, package, mode), rows in groups.items():
        if mode == "unit-examples" and set(rows) == {"none"}:
            require(rows["none"]["status"] == "new-suite-awaiting-source-inspection",
                    f"{package}: unknown untested suite status")
            counts["unreviewed_emitted_suites"] += 1
            continue
        production = mode == "omit"
        profiles = {"debug", "release"} if production else {"go", "debug", "release"}
        status = "build-pass" if production else "original-roots-pass"
        require(set(rows) == profiles and all(row["exit"] == "0" and row["status"] == status
                                               for row in rows.values()),
                f"{package}: incomplete native {mode}")
        if not production:
            nroots = root_counts[cohort, package]
            require(nroots > 0 and all(row["original_roots_selected"] == str(nroots)
                                       and not row["original_roots_omitted"] for row in rows.values()),
                    f"{package}: original-root coverage disagrees with native suite")
            confirmed.add((cohort, package))
        counts["production_builds" if production else "complete_original_suites"] += 1
    require(set(root_counts) == confirmed, "orphan paired original roots")
    return {key: counts[key] for key in ("production_builds", "complete_original_suites",
                                           "unreviewed_emitted_suites")}


def fixed(out):
    old = ROOT/"audits/fixed-27/coverage-48c836e"
    def key(row):
        return row["cohort"], row["package"], row["mode"]
    a, old_a = tsv(out/"admission.tsv"), tsv(old/"admission.tsv")
    require(len(a) == 54 and len({key(x) for x in a}) == 54, "missing fixed package/mode results")
    require({key(x) for x in a} == {key(x) for x in old_a}, "changed fixed cohort")
    require(all(x["admission"] in {"emitted","compiler-refusal"} for x in a), "infrastructure/contract failures")
    passed = {key(x) for x in a if x["admission"] == "emitted"}
    prev = {key(x) for x in old_a if x["admission"] == "emitted"}
    require(not prev - passed, f"lost previously emitted fixed packages: {sorted(prev-passed)}")
    def roots(p):
        return {(r["cohort"],r["package"],r["root"]) for r in tsv(p/"original-roots.tsv")
                if r["go"] == r["rust_debug"] == r["rust_release"] == "pass"}
    missing = roots(old) - roots(out)
    require(not missing, f"lost matched original test roots: {sorted(missing)}")
    paired = roots(out)
    counts = native_coverage(passed, tsv(out/"native.tsv"), paired)
    print(f"27 fixed packages: {counts['production_builds']} Go-free debug+release production builds; "
          f"{counts['complete_original_suites']} complete original unit/example suites across Go, "
          f"Rust debug and release ({len(paired)} original roots). "
          f"{counts['unreviewed_emitted_suites']} emitted suites not run.")
    return {"emitted": len(passed), "paired_original_roots": len(paired), **counts}



# Reviewed against the pinned Go source inventory. Deliberately omit runtime
# allocation assertions and Go tests with worker goroutines: this sidecar is
# a small observable-behavior baseline, not the full original suite.
STOCK_CODEC_ROOTS = {
    "encoding/base32": ("TestEncode", "TestDecode", "TestDecodeCorrupt", "TestNewLineCharacters"),
    "encoding/base64": ("TestEncode", "TestDecode", "TestDecodeCorrupt", "TestNewLineCharacters"),
    "unicode/utf16": ("TestEncode", "TestDecode", "TestAppendRune", "TestDecodeRune"),
}


STOCK_CODEC_GO_VERSION = "go version go1.26.3 linux/amd64"
STOCK_CODEC_GO_ENV = {
    "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
    "GOFLAGS": "", "GOEXPERIMENT": "", "GOMAXPROCS": "1", "CGO_ENABLED": "0",
    "GOPROXY": "off", "GOSUMDB": "off", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
}
STOCK_CODEC_REPLAY_ENV = (
    "GOENV", "GOWORK", "GOMAXPROCS", "CGO_ENABLED", "GOPROXY", "GOOS", "GOARCH", "GOAMD64",
)
STOCK_CODEC_EFFECTIVE_GO = {
    "GOVERSION": "go1.26.3", "GOHOSTOS": "linux", "GOHOSTARCH": "amd64",
    **{key: STOCK_CODEC_GO_ENV[key] for key in (
        "GOWORK", "GOTOOLCHAIN", "GOFLAGS", "GOEXPERIMENT", "CGO_ENABLED",
        "GOPROXY", "GOOS", "GOARCH", "GOAMD64",
    )},
}


def load_fixed_stock_replay():
    return runpy.run_path(str(ROOT/"audits/fixed-27/replay.py"))


def verify_codec_reference_source(source, metadata):
    # Reuse the full frozen cohort verifier, including stock dependencies.
    # The source is from the running Go, not the historical absolute path.
    replay = load_fixed_stock_replay()
    require(metadata.get("stock_files_sha256") == replay["STOCK_FILES_SHA"],
            "fixed stock focus replay source inventory differs from the frozen inventory")
    rows = replay["COHORTS"]/"stock.tsv"
    size, expected = replay["PIN"]["stock"]
    require(replay["sha"](rows) == expected == metadata.get("stock_manifest_sha256"),
            "fixed stock focus replay stock manifest differs from the frozen manifest")
    packages = [row.split("\t", 1)[0] for row in rows.read_text().splitlines()]
    require(len(packages) == len(set(packages)) == size, "invalid frozen stock package list")
    verified = replay["verify_stock"](source, packages)
    require(verified == metadata.get("stock_files_verified"),
            "fixed stock focus replay source count disagrees with the active verification")


def stock_codec_go(metadata):
    """Bind fresh reference results to the pinned cohort's Go executable/profile."""
    require(metadata.get("stock_go") == STOCK_CODEC_GO_VERSION,
            "fixed stock focus requires pinned Go 1.26.3 Linux/amd64 replay metadata")
    saved = metadata.get("go_env", {})
    require(isinstance(saved, dict)
            and all(saved.get(key) == STOCK_CODEC_GO_ENV[key] for key in STOCK_CODEC_REPLAY_ENV),
            "fixed stock focus replay Go environment is not the pinned profile")
    go = shutil.which("go")
    require(go is not None, "fixed stock focus could not find the active Go executable")
    go = str(Path(go).resolve())
    env = os.environ.copy()
    for key in ("GOROOT", "GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG"):
        env.pop(key, None)
    env.update(STOCK_CODEC_GO_ENV)
    result = subprocess.run([go, "env", "-json", "GOROOT", *STOCK_CODEC_EFFECTIVE_GO],
                            env=env, capture_output=True, text=True, timeout=15, check=False)
    require(result.returncode == 0, f"fixed stock focus could not inspect active Go: {result.stderr.strip()}")
    active = json.loads(result.stdout)
    require(isinstance(active, dict), "fixed stock focus could not read the active Go settings")
    goroot = active.pop("GOROOT", None)
    require(active == STOCK_CODEC_EFFECTIVE_GO,
            f"fixed stock focus active Go toolchain or environment does not match the pinned replay: {active}")
    require(isinstance(goroot, str) and Path(goroot).is_absolute(),
            "fixed stock focus requires the active absolute GOROOT")
    go_root = Path(goroot).resolve(strict=True)
    verify_codec_reference_source(go_root/"src", metadata)
    env["GOROOT"] = str(go_root)
    return go, env


def run_stock_codec_reference(package, roots, log, *, go, env):
    pattern = "^(" + "|".join(roots) + ")$"
    result = subprocess.run(
        [go, "test", "-json", "-p", "1", "-count=1", "-timeout=45s",
         "-gcflags=all=-d=variablemakethreshold=0", "-run", pattern, package],
        env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180, check=False,
    )
    log.write_bytes(result.stdout)
    require(result.returncode == 0, f"{package}: failed native Go reference, see {log.name}")
    events = [json.loads(line) for line in result.stdout.splitlines()]
    return Counter(event["Test"] for event in events
                   if event.get("Package") == package and event.get("Action") == "pass"
                   and "Test" in event and "/" not in event["Test"])


def stock_codec_focus(out, reference=None):
    """Read validated same-compiler fixed-cohort rows; add reviewed Go outcomes."""
    metadata = json.loads((out/"metadata.json").read_text())
    ref = (out/"compiler-commit").read_text().strip()
    digest = (out/"compiler-sha256").read_text().strip()
    require(ref == metadata["compiler_ref_supplied"] and digest == metadata["compiler_sha256"],
            "fixed stock focus does not identify the fixed replay compiler")
    go, env = stock_codec_go(metadata)
    if reference is None:
        def reference(package, roots, log):
            return run_stock_codec_reference(package, roots, log, go=go, env=env)
    a, n, paired = (tsv(out/name) for name in ("admission.tsv", "native.tsv", "original-roots.tsv"))
    focus = out/"stock-codecs"
    focus.mkdir()
    reports = []
    for package, roots in STOCK_CODEC_ROOTS.items():
        observed = reference(package, roots, focus/(package.replace("/", "-") + ".go.jsonl"))
        require(observed == Counter(roots), f"{package}: missing or duplicate native Go reference root")
        rows = {row["mode"]: row for row in a if row["cohort"] == "stock" and row["package"] == package}
        require(set(rows) == {"omit", "unit-examples"} and
                all(row["profile"] == "default" for row in rows.values()),
                f"{package}: unexpected fixed profile or mode")
        result = {"package": package, "reviewed_go_pass_roots": list(roots)}
        for mode, row in rows.items():
            profiles = {r["rust_profile"]: r["status"] for r in n
                        if r["cohort"] == "stock" and r["package"] == package and r["mode"] == mode}
            mode_data = {"admission": row["admission"], "native_profiles": profiles}
            if row["admission"] == "compiler-refusal":
                mode_data["first_blocker"] = {name: row[name] for name in
                    ("code", "first_path", "first_line", "first_detail")}
            result[mode] = mode_data
        result["reviewed_roots_matched_in_go_and_both_rust_profiles"] = sorted(
            row["root"] for row in paired if row["cohort"] == "stock" and row["package"] == package
            and row["root"] in roots and row["go"] == row["rust_debug"] == row["rust_release"] == "pass"
        )
        reports.append(result)
    (focus/"summary.json").write_text(json.dumps({
        "compiler_ref": ref, "compiler_sha256": digest,
        "toolchain": {"go": metadata["stock_go"], "rust": metadata["rustc"]},
        "append_profile": "go1.26.3-linux-amd64-v1-heap",
        "scope": "Supplemental named Go reference roots and already-validated fixed replay outcomes; no new score or Rust parity claims.",
        "packages": reports,
    }, indent=2, sort_keys=True) + "\n")
    for row in reports:
        print(f"{row['package']}: {len(row['reviewed_go_pass_roots'])} named Go references passed; "
              f"production {row['omit']['admission']}, original suite {row['unit-examples']['admission']}; "
              f"{len(row['reviewed_roots_matched_in_go_and_both_rust_profiles'])} focused roots matched by both Rust profiles.")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("lane", choices=["tutorial","fixed-27"])
    p.add_argument("reports", type=Path)
    p.add_argument("--stock-codec-focus", action="store_true", help="add the reviewed stock codec Go-reference sidecar")
    p.add_argument("--with-behavior", action="store_true", help="also require current three-way tutorial archives")
    a = p.parse_args()
    if a.stock_codec_focus and a.lane != "fixed-27":
        p.error("--stock-codec-focus requires fixed-27")
    if a.with_behavior and a.lane != "tutorial":
        p.error("--with-behavior only applies to tutorial reports")
    counts = tutorial(a.reports, a.with_behavior) if a.lane == "tutorial" else fixed(a.reports)
    (a.reports/"counts.json").write_text(json.dumps(counts, indent=2, sort_keys=True)+"\n")
    if a.stock_codec_focus:
        stock_codec_focus(a.reports)
