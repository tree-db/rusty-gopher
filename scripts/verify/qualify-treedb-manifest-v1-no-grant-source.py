#!/usr/bin/env python3
"""One actual V1 checked-source, empty-observer preflight; no native or Rust run.

The retained original source/cache and historical native proofs are restored
only through an exact pinned pure custody helper. The current compiler is
invoked exactly once, on the explicit empty-observer candidate. A structured
observer census is evidence of the checked source/IR transaction only. Any
other refusal is retained as a STOP, never promoted to a provider grant.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import tarfile
import time
import types
import zipfile

SOURCE_HELPER_SHA = "917deb3b0d3171c2a236ff3297b5cfc413245d98610b72c89242bf2820697300"
CENSUS_HELPER_SHA = "a01eca7a1f703a6b6d9cc53f7db686ae543d3b11d42939346c7181212d1f2f2b"
# The first actual selected checked-source attempt authenticated this
# exact old Base-only empty observer input before the measured lexical
# operation refusal. Independently re-derive all old bytes by reversing
# only the two actual source-bound additional public filepath members.
ACTUAL_PREVIOUS_MANIFEST_BYTES = 6696996
ACTUAL_PREVIOUS_MANIFEST_SHA = "ad8d24503f4b55c02bcd261f4f50e2922c69d22dc568e45b24371491dbb01ea9"
# The measured expanded profile also materialized and reached the full
# IR verifier in the fourth actual run. Preserve both exact manifests
# and the independently authenticated minimal source-only delta.
ACTUAL_EXTENDED_MANIFEST_BYTES = 6696850
ACTUAL_EXTENDED_MANIFEST_SHA = "e83af0112b648454e99c6c62adfc9433571d1539a2139b2376fb31e2d213f930"
ACTUAL_FILEPATH_DELTA_BYTES = 3221
ACTUAL_FILEPATH_DELTA_SHA = "c989af1e70a2156dfa345ade31d81515c3d56b0cd615ad4b1df5e7b7d18e50e0"
TIMEOUT = 2400
PHASE = "authenticate_current_source_only_compiler"
PROOF = None
LAUNCHED = False

def require(ok, detail):
    if not ok:
        raise ValueError(detail)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path, digest, name):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different exact preflight helper path")
    raw = path.read_bytes()
    require(sha(raw) == digest, "different exact pinned preflight helper: " + str(path))
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module

def record(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different physical compiler path")
    raw = path.read_bytes()
    return {"path": str(path), "bytes": len(raw), "sha256": sha(raw)}

def canonical(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"),
                      sort_keys=False, allow_nan=False).encode("utf-8")

def verify_measured_filepath_delta(proof, prepared, manifest_raw, manifest):
    # Re-check the complete actual previous input by independently
    # reversing only the two measured additions. A new manifest hash is
    # necessary, not an excuse to accept changes to any other policy.
    delta_path = prepared["filepath_lexical_role_delta_path"]
    require(delta_path == proof / "FILEPATH-LEXICAL-ROLE-DELTA.json",
            "different measured filepath role delta evidence path")
    delta_pin = record(delta_path)
    delta_raw = delta_path.read_bytes()
    delta = prepared["filepath_lexical_role_delta"]
    require(len(delta_raw) == ACTUAL_FILEPATH_DELTA_BYTES and sha(delta_raw) == ACTUAL_FILEPATH_DELTA_SHA
            and delta_raw == canonical(delta) and json.loads(delta_raw) == delta
            and set(delta) == {"schema", "source", "package", "package_index", "old_manifest",
                "new_manifest", "old_package_sha256", "new_package_sha256", "old_provider",
                "new_provider", "old_supported", "new_supported", "moved_unsupported",
                "only_changed_fields", "provider_observers", "provider_grant",
                "source_effect_authority", "native_reexecution", "rust_translation"}
            and delta["schema"] == "treedb-v1-measured-linux-filepath-role-delta/v1"
            and delta["package"] == "path/filepath"
            and delta["old_provider"] == "stock_filepath_base_checked"
            and delta["new_provider"] == "stock_filepath_base_dir_fromslash_checked"
            and delta["only_changed_fields"] == ["provider", "supported", "unsupported"]
            and delta["provider_observers"] == []
            and all(delta[k] is False for k in ("provider_grant", "source_effect_authority",
                "native_reexecution", "rust_translation"))
            and delta["old_manifest"] == {"bytes": ACTUAL_PREVIOUS_MANIFEST_BYTES,
                "sha256": ACTUAL_PREVIOUS_MANIFEST_SHA}
            and delta["new_manifest"] == {"bytes": len(manifest_raw), "sha256": sha(manifest_raw)}
            and manifest_raw == canonical(manifest) and manifest == json.loads(manifest_raw)
            and delta["new_manifest"] != delta["old_manifest"],
            "different exact measured source-only filepath role delta")
    # Compare the actual archived original source span in the restored
    # physical selected input, not its function name or reported line alone.
    source = delta["source"]
    raw = prepared["nd"].raw(prepared["root"] / "readonly/vlog.go")
    expected_calls = [
        {"member": "Base", "start": 6127, "end": 6183,
         "sha256": "a8ec2a71fd8b2b22dad702ba9cc6ed52cd4ed6568a3952ba0bb3c163a9b2c62c",
         "literal": "filepath.Base(filepath.Dir(filepath.FromSlash(segPath)))"},
        {"member": "Dir", "start": 6141, "end": 6182,
         "sha256": "d412b0573c1521fa880c0914aff2238178ac86aec8179b7734a59be2ddb6e446",
         "literal": "filepath.Dir(filepath.FromSlash(segPath))"},
        {"member": "FromSlash", "start": 6154, "end": 6181,
         "sha256": "435a372add33c144baa243b575815b198549a912eee89a4fe1591a6ec970ab4a",
         "literal": "filepath.FromSlash(segPath)"}]
    require(source == {"file": "readonly/vlog.go", "file_bytes": 24121,
            "file_sha256": "f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40",
            "declaration": "allowsCompactLeafPayload", "declaration_start": 5996,
            "declaration_end": 6215,
            "declaration_sha256": "c9f4dc8c23081752553a8f7108f9e1dfe56d78d6c0baac1c219e81b52b5650c1",
            "calls": expected_calls,
            "observed_refusal": {"run": 51718189402, "job": 159878203728,
                "head": "7051ce36ea525478b11773ff785be4fc293fefa3", "path": "readonly/vlog.go",
                "line": 243, "column": 39, "code": "typed-ir-unsupported",
                "detail": "unrepresented actual selected byte lexical dependency operation"}}
            and len(raw) == source["file_bytes"] and sha(raw) == source["file_sha256"]
            and sha(raw[5996:6215]) == source["declaration_sha256"]
            and raw[:6154].count(b"\n") + 1 == 243
            and 6154 - raw.rfind(b"\n", 0, 6154) == 39
            and all(raw[c["start"]:c["end"]] == c["literal"].encode("ascii")
                and sha(raw[c["start"]:c["end"]]) == c["sha256"] for c in expected_calls),
            "different original actual measured nested filepath call")
    prior = json.loads(manifest_raw)
    matches = [(i, row) for i, row in enumerate(prior["packages"])
               if row["path"] == "path/filepath"]
    require(len(prior["packages"]) == 150 and len(matches) == 1,
            "different exact current filepath owner")
    index, row = matches[0]
    require(type(delta["package_index"]) is int and index == delta["package_index"]
            and row["role"] == "stock_checked" and row["provider"] == delta["new_provider"]
            and row["supported"] == delta["new_supported"]
            and [(m["name"], m["kind"]) for m in row["supported"]] ==
                [("Base", "function"), ("Dir", "function"), ("FromSlash", "function")]
            and len(row["unsupported"]) == 24
            and row["supported"][1:] == [dict(row["supported"][0], name=name)
                for name in ("Dir", "FromSlash")]
            and sha(canonical(row)) == delta["new_package_sha256"],
            "different exact three member lexical source scope")
    row["provider"] = delta["old_provider"]
    row["supported"] = row["supported"][:1]
    require(row["supported"] == delta["old_supported"]
            and type(delta["moved_unsupported"]) is list and len(delta["moved_unsupported"]) == 2,
            "different measured prior Base-only selected member")
    last = -1
    for item, name in zip(delta["moved_unsupported"], ("Dir", "FromSlash"), strict=True):
        require(type(item) is dict and set(item) == {"index", "member"}
                and type(item["index"]) is int and last < item["index"] <= len(row["unsupported"])
                and item["member"]["name"] == name and item["member"]["kind"] == "function"
                and all(m["name"] != name for m in row["unsupported"]),
                "different indexed actual original unsupported member")
        row["unsupported"].insert(item["index"], item["member"])
        last = item["index"]
    old_raw = canonical(prior)
    require(len(old_raw) == ACTUAL_PREVIOUS_MANIFEST_BYTES and sha(old_raw) == ACTUAL_PREVIOUS_MANIFEST_SHA
            and len(row["unsupported"]) == 26 and sha(canonical(row)) == delta["old_package_sha256"]
            and record(delta_path) == delta_pin,
            "different complete actual previous materialized input after inverse role delta")
    return delta_pin

def run():
    global PHASE, PROOF, LAUNCHED
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "compiler", "compiler-toolchain-custody", "evidence", "native-artifact", "manifest-artifact",
                 "latest-artifact", "eight-artifact", "preseed-artifact", "candidate-artifact"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64",
            "different pinned V1 source-only host")
    repo = a.repository.resolve(strict=True)
    proof = a.evidence
    require(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents
            and repo not in a.compiler.parents and os.access(a.compiler, os.X_OK),
            "different fresh independent V1 source-only evidence context")
    compiler = record(a.compiler)
    toolchain_receipt_pin = record(a.compiler_toolchain_custody)
    toolchain_receipt = json.loads(a.compiler_toolchain_custody.read_bytes())
    require(type(toolchain_receipt) is dict and toolchain_receipt["schema"] == "go2rust-v1-current-compiler-retained-go-toolchain/v1"
            and toolchain_receipt["actual_go_bytes"] == 15434598
            and toolchain_receipt["actual_go_sha256"] == "d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"
            and toolchain_receipt["toolchain_acquired"] is False and toolchain_receipt["executable_invoked_by_restore"] is False,
            "different actual current compiler retained Go toolchain receipt")
    early_go = record(Path(toolchain_receipt["actual_go_binary"]))
    require(early_go["bytes"] == toolchain_receipt["actual_go_bytes"] and early_go["sha256"] == toolchain_receipt["actual_go_sha256"],
            "different exact retained current Go compiler build tool identity")
    proof.mkdir(mode=0o700)
    PROOF = proof
    helper = load_exact(repo / "scripts/verify/restore-treedb-manifest-v1-capsule-source-custody.py",
                        SOURCE_HELPER_SHA, "exact_v1_source_custody")
    checker = load_exact(repo / "scripts/verify/verify-treedb-v1-no-grant-census.py", CENSUS_HELPER_SHA, "exact_v1_no_grant_census")
    PHASE = "exact_retained_original_source_cache_and_native_evidence"
    prepared = helper.prepare_manifest_v1_inputs(repo, proof, native_artifact=a.native_artifact,
        manifest_artifact=a.manifest_artifact, latest_artifact=a.latest_artifact,
        eight_artifact=a.eight_artifact, preseed_artifact=a.preseed_artifact,
        candidate_artifact=a.candidate_artifact)
    nd = prepared["nd"]
    require(prepared["recheck"]() is True and record(a.compiler) == compiler
            and record(a.compiler_toolchain_custody) == toolchain_receipt_pin
            and record(Path(toolchain_receipt["actual_go_binary"])) == early_go
            and prepared["go_pin"]["bytes"] == early_go["bytes"]
            and prepared["go_pin"]["sha256"] == early_go["sha256"]
            and not os.access(prepared["native_binary"], os.X_OK),
            "different exact original retained V1 source or current compiler")
    manifest_raw = nd.raw(prepared["manifest"])
    manifest = prepared["policy_receipt"]["manifest"]
    require(sha(manifest_raw) == prepared["manifest_sha256"] == ACTUAL_EXTENDED_MANIFEST_SHA
            and len(manifest_raw) == prepared["manifest_bytes"] == ACTUAL_EXTENDED_MANIFEST_BYTES
            and manifest["schema"] == "go2rust-dependency-capsules/v5"
            and manifest["provider_observers"] == [],
            "different explicit empty observer current manifest")
    delta_pin = verify_measured_filepath_delta(proof, prepared, manifest_raw, manifest)
    output = proof / "no-observer-output"
    argv = [str(x) for x in (a.compiler, "translate", "--backend", "typed-ir",
        "--source", prepared["root"], "--package", prepared["selector"], "--tests", "omit",
        "--postprocess", "none", "--out", output, "--manual-adapters", prepared["local_manifest"],
        "--manual-dependency-capsules", prepared["manifest"], "--native-init-evidence",
        prepared["native_manifest"])]
    env = dict(prepared["env"], GO2RUST_TYPED_IR_CAPSULE_PROGRESS="1")
    require(not os.path.lexists(output) and env["GOPROXY"] == "off"
            and env["GOSUMDB"] == "off" and env["GOVCS"] == "*:off"
            and env["GOENV"] == "off" and env["GOTOOLCHAIN"] == "local",
            "different actual fixed cache-only source process")
    PHASE = "sole_actual_v1_checked_source_empty_observer_preflight"
    nd.emit_json(proof / "v1-preflight.request.json", {"argv": argv,
        "cwd": str(prepared["root"]), "environment": env, "timeout_seconds": TIMEOUT,
        "compiler": compiler, "compiler_toolchain_custody": toolchain_receipt_pin,
        "same_retained_current_go_tool_identity": True, "no_provider_grant": True,
        "measured_filepath_role_delta": delta_pin,
        "current_empty_manifest": {"bytes": len(manifest_raw), "sha256": sha(manifest_raw)},
        "previous_actual_empty_manifest": {"bytes": ACTUAL_PREVIOUS_MANIFEST_BYTES,
            "sha256": ACTUAL_PREVIOUS_MANIFEST_SHA}})
    start = time.monotonic_ns()
    LAUNCHED = True
    try:
        try:
            result = subprocess.run(argv, cwd=prepared["root"], env=env, stdin=subprocess.DEVNULL,
                stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=TIMEOUT, check=False)
            stdout, stderr = result.stdout, result.stderr
            status = {"exit": result.returncode}
        except subprocess.TimeoutExpired as exc:
            stdout, stderr = exc.stdout or b"", exc.stderr or b""
            status = {"timed_out": True}
        status.update({"elapsed_ns": time.monotonic_ns() - start, "timeout_seconds": TIMEOUT,
                       "stdout_sha256": sha(stdout), "stderr_sha256": sha(stderr)})
        nd.emit(proof / "v1-preflight.stdout", stdout)
        nd.emit(proof / "v1-preflight.stderr", stderr)
        nd.emit_json(proof / "v1-preflight.status.json", status)
        if stderr:
            sys.stderr.buffer.write(stderr)
            if not stderr.endswith(b"\n"):
                sys.stderr.buffer.write(b"\n")
            sys.stderr.flush()
        require("exit" in status, "actual source-only preflight timed out; raw partial evidence retained")
        require(not os.path.lexists(output), "actual empty observer compiler unexpectedly published output")
    finally:
        require(record(a.compiler) == compiler and prepared["recheck"]() is True
                and record(a.compiler_toolchain_custody) == toolchain_receipt_pin
                and record(Path(toolchain_receipt["actual_go_binary"])) == early_go
                and record(prepared["filepath_lexical_role_delta_path"]) == delta_pin,
                "different current source-only compiler or exact retained input custody")
    PHASE = "independent_actual_v1_no_grant_census_source_receipts"
    observed = checker.verify_v1_no_grant_census(stderr, stdout, status["exit"], manifest,
        prepared["manifest_sha256"], prepared["source_sha256"], prepared["native_binary_sha256"])
    nd.emit_json(proof / "ACTUAL-V1-NO-GRANT-OBSERVER-CENSUS.json", observed)
    require(not os.path.lexists(output) and prepared["recheck"]() is True,
            "actual empty observer source evidence changed")
    nd.emit_json(proof / "RESULT.json", {"schema": "treedb-original597-v1-manifest-no-grant-preflight/v1",
        "status": "PASS", "compiler": compiler, "compiler_toolchain_custody": toolchain_receipt_pin,
        "same_retained_current_go_tool_identity": True,
        "source_custody": nd.record(proof / "ACTUAL-V1-NO-GRANT-SOURCE-CUSTODY.json"),
        "actual_checked_census": nd.record(proof / "ACTUAL-V1-NO-GRANT-OBSERVER-CENSUS.json"),
        "manifest_sha256": prepared["manifest_sha256"],
        "previous_actual_empty_manifest": {"bytes": ACTUAL_PREVIOUS_MANIFEST_BYTES,
            "sha256": ACTUAL_PREVIOUS_MANIFEST_SHA},
        "measured_filepath_role_delta": delta_pin, "only_measured_filepath_manifest_delta": True,
        "source_sha256": prepared["source_sha256"],
        "native_binary_sha256": prepared["native_binary_sha256"], "actual_preflight_processes": 1,
        "provider_grant": False, "source_effect_authority": False, "generated_output": False,
        "native_reexecution": False, "rust_execution": False, "new_source_acquisition": False,
        "database_open": False, "selected_root_claim": False, "v2_directory_validation": False,
        "root_closure_validation": False, "node_traversal": False})

if __name__ == "__main__":
    try:
        run()
    except (OSError, ValueError, TypeError, KeyError, IndexError, AttributeError, RuntimeError,
            subprocess.TimeoutExpired, zipfile.BadZipFile, tarfile.TarError) as exc:
        if PROOF is not None:
            with (PROOF / "STOP.json").open("x", encoding="utf-8") as out:
                json.dump({"schema": "treedb-original597-v1-manifest-no-grant-preflight/stop-v1",
                    "phase": PHASE, "reason": str(exc), "current_preflight_launched": LAUNCHED,
                    "provider_grant": False, "source_effect_authority": False,
                    "native_reexecution": False, "rust_execution": False,
                    "new_source_acquisition": False}, out, sort_keys=True)
                out.write("\n")
        print("STOP: " + str(exc), file=sys.stderr)
        raise SystemExit(1)
