"""Count the expected rows, distinguish refusals from failures, preserve previous wins."""
import argparse
import csv
import hashlib
import json
import os
import re
import runpy
import shutil
import secrets
import subprocess
import tempfile
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SCORE = runpy.run_path(str(Path(__file__).with_name("scorecard.py")))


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


def jsonl(path):
    return [json.loads(line, object_pairs_hook=SCORE["unique_fields"]) for line in path.read_bytes().splitlines()]


def tutorial(out):
    baseline = tsv(ROOT/"audits/go-by-example/coverage-b728bb0/ledger.tsv")
    a, n = (jsonl(out / name) for name in ("admission.jsonl", "native.jsonl"))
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
    safe = set((ROOT / "audits/go-by-example/safe-run.txt").read_text().splitlines())
    for row in n:
        expected = "verified" if row["id"] in safe else "both-build-not-run"
        require(row["status"] == expected, f"{row['id']}: census runtime disagrees with allowlist")
    print(f"85 unchanged programs: {len(admitted)} admitted; native {dict(Counter(x['status'] for x in n))}")
    return {"admission":dict(Counter(x["status"] for x in a)),
            "native":dict(Counter(x["status"] for x in n))}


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
    reviewed = load_fixed_stock_replay()["REVIEWED_SUITES"]
    for (cohort, package, mode), rows in groups.items():
        if mode == "unit-examples" and (cohort, package) not in reviewed:
            require(set(rows) == {"none"}, f"{package}: unreviewed suite cannot receive runtime credit")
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


FIXED_MODES = ("omit", "unit-examples")
FIXED_PROFILES = {"default": "heap", "purego": "heap-purego"}


def fixed_key(row):
    return row["cohort"], row["package"], row["mode"]


def fixed_admission(out, replay):
    expected = {(tier, name, mode): (role, profile)
                for tier, packages in replay["load_cohorts"]().items()
                for name, role, profile in packages for mode in FIXED_MODES}
    rows = tsv(out / "admission.tsv")
    actual = {fixed_key(row): row for row in rows}
    require(len(rows) == len(actual) == len(expected), "missing fixed package/mode results")
    require(actual.keys() == expected.keys(), "changed fixed cohort")
    for key, row in actual.items():
        require((row["role"], row["profile"]) == expected[key] and row["profile"] in FIXED_PROFILES,
                f"{key}: changed fixed role or profile")
    return actual


def fixed(out):
    old = ROOT/"audits/fixed-27/coverage-48c836e"
    a = fixed_admission(out, load_fixed_stock_replay()).values()
    old_a = tsv(old / "admission.tsv")
    require(all(x["admission"] in {"emitted","compiler-refusal"} for x in a), "infrastructure/contract failures")
    passed = {fixed_key(x) for x in a if x["admission"] == "emitted"}
    prev = {fixed_key(x) for x in old_a if x["admission"] == "emitted"}
    require(not prev - passed, f"lost previously emitted fixed packages: {sorted(prev-passed)}")
    paired = paired_roots(out)
    missing = paired_roots(old) - paired
    require(not missing, f"lost matched original test roots: {sorted(missing)}")
    counts = native_coverage(passed, tsv(out/"native.tsv"), paired)
    print(f"27 fixed packages: {counts['production_builds']} Go-free debug+release production builds; "
          f"{counts['complete_original_suites']} complete original unit/example suites across Go, "
          f"Rust debug and release ({len(paired)} original roots). "
          f"{counts['unreviewed_emitted_suites']} emitted suites not run.")
    return {"emitted": len(passed), "paired_original_roots": len(paired), **counts}


def paired_roots(path):
    roots = tsv(path / "original-roots.tsv")
    keys = {(row["cohort"], row["package"], row["root"]) for row in roots}
    require(len(keys) == len(roots), "duplicate fixed original root")
    require(all(row["root"] and row["go"] == row["rust_debug"] == row["rust_release"] == "pass"
                for row in roots), "unmatched fixed original root")
    return keys


def fixed_score_rows(out, identity):
    replay = load_fixed_stock_replay()
    manifests = {f"{tier}.tsv": pin[1] for tier, pin in replay["PIN"].items()}
    manifests["stock-files.tsv"] = replay["STOCK_FILES_SHA"]
    for name, expected in manifests.items():
        data = (out / name).read_bytes()
        require(hashlib.sha256(data).hexdigest() == expected, f"stale fixed-27 replay {name}")
        if name == "stock-files.tsv":
            stock_files = len(data.splitlines()) - 1
    metadata_bytes = (out / "metadata.json").read_bytes()
    metadata = json.loads(metadata_bytes, object_pairs_hook=SCORE["unique_fields"])
    pins = {
        "treedb_source_pin": replay["SOURCE_PIN"],
        "stock_manifest_sha256": manifests["stock.tsv"],
        "treedb_manifest_sha256": manifests["treedb.tsv"],
        "stock_files_sha256": manifests["stock-files.tsv"],
        "stock_original_distribution_sha256": replay["STOCK_ARCHIVE_SHA"],
        "stock_files_verified": stock_files,
        "modes": list(FIXED_MODES),
    }
    require(type(metadata.get("stock_files_verified")) is int
            and all(metadata.get(k) == value for k, value in pins.items()), "stale fixed-27 replay inputs")
    require(metadata["compiler_ref_supplied"] == identity["source"]["commit"]
            and metadata["compiler_sha256"] == identity["compiler_sha256"]
            and metadata["stock_go"] == identity["toolchains"]["go"]
            and metadata["rustc"] == identity["toolchains"]["rustc"]
            and metadata["native_requested"] is True,
            "stale fixed-27 replay compiler, source or toolchain")
    try:
        completion = SCORE["read_json"](out / "completion.json")
        expected = replay["completion_receipt"](out, hashlib.sha256(metadata_bytes).hexdigest(), identity["build_sha256"])
    except (OSError, ValueError) as exc:
        raise ValueError(f"invalid fixed-27 replay completion: {exc}") from exc
    require(completion == expected, "stale fixed-27 replay completion or result ledgers")
    paired = paired_roots(out)
    counts = Counter((cohort, pkg) for cohort, pkg, _ in paired)
    entry = SCORE["entry_row"]
    rows = []
    admission = fixed_admission(out, replay)
    native = tsv(out / "native.tsv")
    native_coverage({key for key, item in admission.items() if item["admission"] == "emitted"}, native, paired)
    profiles = {k: FIXED_PROFILES[item["profile"]] + "/" + item["mode"]
                for k, item in admission.items()}
    for k, item in sorted(admission.items()):
        subject = f"{item['cohort']}/{item['package']}"
        if item["admission"] == "compiler-refusal":
            rows.append(entry("fixed-27", subject, "legacy", profiles[k], "refused", detail=item["code"]))
    for item in sorted(native, key=lambda r: (fixed_key(r), r["rust_profile"])):
        subject = f"{item['cohort']}/{item['package']}"
        require(item["role"] == admission[fixed_key(item)]["role"], "changed fixed native role")
        profile = profiles[fixed_key(item)] + "/" + item["rust_profile"]
        status = item["status"]
        status_text = {"build-pass": "built", "original-roots-pass": "full suite passed",
                       "new-suite-awaiting-source-inspection": "unrun"}[status]
        roots = counts[item["cohort"], item["package"]] if status == "original-roots-pass" else None
        rows.append(entry("fixed-27", subject, "Go" if item["rust_profile"] == "go" else "legacy",
                          profile, status_text, roots))
    return rows


def batch_selection(profile):
    lines = (ROOT / "audits/go-by-example/batch-safe-run.txt").read_text().splitlines()
    return [line.split()[1] for line in lines if line.split() and line.split()[0] == profile]


def tutorial_inputs():
    audit = ROOT / "audits/go-by-example"
    ledger = {r["lesson"]: r for r in tsv(audit / "coverage-b728bb0/ledger.tsv")}
    assets = SCORE["read_json"](audit / "auxiliary-index.json")
    inputs = {}
    for row in SCORE["read_json"](audit / "source-index.json"):
        package = Path(row["path"]).parent
        name = package.name
        require(name not in inputs and ledger[name]["upstream_blob"] == row["sha"],
                f"{name}: inconsistent tutorial source index")
        primary = {"go_path": row["path"], "git_blob": row["sha"],
                   "go_sha256": ledger[name]["go_source_sha256"]}
        inputs[name] = (primary, [a for a in assets if package in Path(a["path"]).parents])
    return inputs


def verify_tutorial_input(stage, primary, profile):
    require(stage.get("profile") == profile and all(stage.get(k) == v for k, v in primary.items()),
            f"{profile}/{stage['id']}: mismatched tutorial source")


def tutorial_batch_rows(out, profile, identity):
    batch = out / profile
    summary = SCORE["read_json"](batch / "summary.json")
    provenance = SCORE["read_json"](ROOT / "audits/go-by-example/provenance.json")
    checkout_fields = {"compiler_commit": identity["source"]["commit"], "compiler_tree": identity["source"]["tree"]}
    expected = {"compiler_sha256": identity["compiler_sha256"], "profile": profile, **checkout_fields,
                "build_sha256": identity["build_sha256"]}
    require(summary["schema"] == "rusty-gopher-gbe-pure-batch-v1"
            and summary["compiler_unchanged"] is True
            and summary["upstream_commit"] == provenance["input"]["commit"]
            and summary["upstream_tree"] == provenance["input"]["tree"]
            and summary["go"] == identity["toolchains"]["go"]
            and summary["rust"].splitlines()[0] == identity["toolchains"]["rustc"]
            and all(summary.get(key) == value for key, value in expected.items()),
            f"{profile}: stale tutorial batch identity")
    ledger = (batch / "results.jsonl").read_bytes()
    require(summary["results_sha256"] == hashlib.sha256(ledger).hexdigest(), f"{profile}: stale tutorial batch ledger")
    rows = [json.loads(line, object_pairs_hook=SCORE["unique_fields"]) for line in ledger.splitlines()]
    selected = batch_selection(profile)
    inputs = tutorial_inputs()
    require(len(rows) == len(selected) == len(set(selected))
            and set(selected) == set(summary["selected"]) == {row["id"] for row in rows}
            and len(summary["selected"]) == len(selected)
            and summary["counts"] == {"verified": len(selected)}, f"{profile}: lost tutorial runtime coverage")
    entry = SCORE["entry_row"]
    results = []
    for row in sorted(rows, key=lambda r: r["id"]):
        require(row["status"] == "verified" and all(row.get(key) == value for key, value in expected.items()),
                f"{profile}: stale or unverified tutorial runtime row {row['id']}")
        verify_tutorial_batch_outcomes(row, profile, batch, inputs[row["id"]])
        results.append(entry("tutorial safe commands", row["id"], "legacy", profile + "/debug+release",
                             "executed", detail="matched Go exit and streams"))
    return results


def verify_tutorial_batch_outcomes(row, profile, batch, inputs):
    name = row["id"]
    admission, native = row.get("admission"), row.get("native")
    require(all(isinstance(part, dict) and part.get("id") == name and part.get("profile") == profile
                for part in (admission, native))
            and admission.get("status") == "admitted"
            and type(admission.get("exit")) is int and admission["exit"] == 0
            and native.get("stage") == "runtime" and native.get("status") == "verified",
            f"{profile}/{name}: missing or mismatched tutorial admission and runtime evidence")
    primary, assets = inputs
    for stage in (admission, native):
        verify_tutorial_input(stage, primary, profile)
    supplied = row.get("auxiliary_inputs", [])
    require(isinstance(supplied, list) and len(supplied) == len(assets)
            and all(isinstance(asset, dict) and type(asset.get("bytes")) is int
                    and SCORE["hex_digest"](asset.get("sha256"), 64) for asset in supplied)
            and Counter((a.get("path"), a.get("git_blob"), a["bytes"]) for a in supplied)
            == Counter((a["path"], a["sha"], a["size"]) for a in assets),
            f"{profile}/{name}: missing or mismatched auxiliary inputs")
    outcomes = native.get("outcomes")
    require(isinstance(outcomes, dict) and outcomes.keys() == {"go", "debug", "release"},
            f"{profile}/{name}: expected Go, debug and release outcomes")
    streams = set()
    for mode, result in outcomes.items():
        require(isinstance(result, dict) and type(result.get("exit")) is int and result["exit"] == 0,
                f"{profile}/{name}/{mode}: expected successful integer exit")
        pair = (result.get("stdout_sha256"), result.get("stderr_sha256"))
        require(all(SCORE["hex_digest"](digest, 64) for digest in pair),
                f"{profile}/{name}/{mode}: invalid stdout or stderr digest")
        for stream, expected in zip(("stdout", "stderr"), pair):
            path = batch / "transcripts" / name / f"{mode}.{stream}"
            require(path.is_file() and SCORE["digest"](path) == expected,
                    f"{profile}/{name}: missing or changed {mode}.{stream}")
        streams.add(pair)
    require(len(streams) == 1, f"{profile}/{name}: different stdout or stderr across outcomes")


def verify_census(out, identity):
    provenance = SCORE["read_json"](ROOT / "audits/go-by-example/provenance.json")["input"]
    expected = {"build_sha256": identity["build_sha256"],
                "schema": "rusty-gopher-gbe-census-v1", "compiler_sha256": identity["compiler_sha256"],
                "compiler_commit": identity["source"]["commit"], "compiler_tree": identity["source"]["tree"],
                "upstream_commit": provenance["commit"], "upstream_tree": provenance["tree"],
                "ledgers": {name: SCORE["digest"](out / name) for name in ("admission.jsonl", "native.jsonl")}}
    require(SCORE["read_json"](out / "census.json") == expected, "stale tutorial census identity or ledger")


def tutorial_score_rows(out, identity):
    verify_census(out, identity)
    inputs = tutorial_inputs()
    native = {row["id"]: row for row in jsonl(out / "native.jsonl")}
    entry = SCORE["entry_row"]
    rows = []
    for row in sorted(jsonl(out / "admission.jsonl"), key=lambda r: r["id"]):
        name = row["id"]
        verify_tutorial_input(row, inputs[name][0], "default")
        if row["status"] == "refused":
            rows.append(entry("all 85 lessons", name, "legacy", "default/translate", "refused",
                              detail=row["diagnostic"]["code"]))
            continue
        result = native[name]
        verify_tutorial_input(result, inputs[name][0], "default")
        if result["status"] == "both-build-not-run":
            rows.append(entry("all 85 lessons", name, "legacy", "default/debug", "built, unrun"))
            continue
        require(result["go_exit"] == result["rust_exit"] == 0,
                f"{name}: unsuccessful tutorial command or test")
        roots = result.get("go_tests")
        if result["go_path"].endswith("_test.go") or roots is not None:
            require(bool(roots) and roots == result.get("rust_tests") and len(set(roots)) == len(roots),
                    f"{name}: missing or different tutorial original test roots")
        rows.append(entry("all 85 lessons", name, "legacy", "default/debug", "executed",
                          len(roots) if roots is not None else None))
    for profile in ("default", "heap"):
        rows.extend(tutorial_batch_rows(out, profile, identity))
    return rows


def extended_identity(out, compiler):
    identity = SCORE["identity"](compiler, os.environ)
    for key, value in {"compiler-commit": identity["source"]["commit"],
                       "compiler-tree": identity["source"]["tree"],
                       "compiler-sha256": identity["compiler_sha256"]}.items():
        require((out / key).read_text().strip() == value, f"stale extended qualification {key}")
    return identity


def publish_extended(lane, out, compiler):
    files = ("compiler-commit", "compiler-tree", "compiler-sha256", "compiler-build.json", "counts.json")
    if lane == "fixed-27":
        files += ("admission.tsv", "native.tsv", "original-roots.tsv", "metadata.json", "completion.json",
                  "stock.tsv", "treedb.tsv", "stock-files.tsv")
        score_rows = fixed_score_rows
    else:
        files += ("admission.jsonl", "native.jsonl", "census.json", "default/summary.json", "default/results.jsonl",
                  "heap/summary.json", "heap/results.jsonl")
        files += tuple(f"{profile}/transcripts/{name}/{mode}.{stream}"
                       for profile in ("default", "heap") for name in batch_selection(profile)
                       for mode in ("go", "debug", "release") for stream in ("stdout", "stderr"))
        score_rows = tutorial_score_rows
    # Count, score and hash one private snapshot. Recheck the upload against it before publication.
    with tempfile.TemporaryDirectory() as tmp:
        snapshot = Path(tmp)
        for name in files:
            dest = snapshot / name
            dest.parent.mkdir(exist_ok=True, parents=True)
            shutil.copyfile(out / name, dest)
        identity = extended_identity(snapshot, compiler)
        build = SCORE["read_json"](snapshot / "compiler-build.json")
        require(build.get("lane") == lane and build.get("identity") == identity
                and SCORE["hex_digest"](build.get("invocation"), 32), "missing or stale extended build receipt")
        evidence = SCORE["stamp"](snapshot, files, identity)
        counts = (fixed if lane == "fixed-27" else tutorial)(snapshot)
        require(counts == SCORE["read_json"](snapshot / "counts.json"), "stale or incorrect extended coverage counts")
        rows = score_rows(snapshot, {**identity, "build_sha256": evidence["files"]["compiler-build.json"]})
    verify_tracked = runpy.run_path(str(Path(__file__).with_name("compiler_tree_inputs.py")))["verify_tracked_tree"]
    verify_tracked(ROOT, identity["source"]["commit"])
    SCORE["verify_stamp"](out, evidence, files, extended_identity(out, compiler))
    SCORE["publish"](out, {"schema": "rusty-gopher-scorecard/v1", "lane": lane,
                           "evidence": evidence, "rows": rows})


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
    scoring = p.add_mutually_exclusive_group()
    scoring.add_argument("--scorecard-compiler", type=Path,
                         help="publish from the finished lane's active compiler and reports")
    scoring.add_argument("--record-compiler-build", type=Path, help="record the fresh extended compiler identity")
    a = p.parse_args()
    if a.record_compiler_build is not None:
        if a.stock_codec_focus:
            p.error("record the compiler build before running the cohort")
        identity = extended_identity(a.reports, a.record_compiler_build)
        SCORE["write_json"](a.reports / "compiler-build.json",
                            {"lane": a.lane, "identity": identity, "invocation": secrets.token_hex(16)})
        raise SystemExit(0)
    if a.scorecard_compiler is not None:
        if a.stock_codec_focus:
            p.error("publish the scorecard after completing the stock codec focus")
        publish_extended(a.lane, a.reports, a.scorecard_compiler)
        raise SystemExit(0)
    if a.stock_codec_focus and a.lane != "fixed-27":
        p.error("--stock-codec-focus requires fixed-27")
    counts = (tutorial if a.lane == "tutorial" else fixed)(a.reports)
    (a.reports/"counts.json").write_text(json.dumps(counts, indent=2, sort_keys=True)+"\n")
    if a.stock_codec_focus:
        stock_codec_focus(a.reports)
