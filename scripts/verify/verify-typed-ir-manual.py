#!/usr/bin/env python3
"""Ordinary explicit manual-body replay via the immutable typed-IR author verifier."""

import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import runpy
import sys


AUTHOR_SHA256 = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def checked_json(path):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            if key in result:
                raise RuntimeError("duplicate receipt key")
            result[key] = value
        return result
    return json.loads(path.read_bytes(), object_pairs_hook=unique)


def physical(root, relative, suffix):
    if not isinstance(relative, str) or not relative or "\\" in relative:
        raise RuntimeError("invalid physical manual source path")
    rel = PurePosixPath(relative)
    if (rel.is_absolute() or rel.as_posix() != relative or
            any(part in (".", "..", "") for part in rel.parts)
            or rel.suffix != suffix):
        raise RuntimeError("noncanonical physical manual source path")
    path = root / relative
    if (path.resolve(strict=True) != path or not path.is_file()
            or path.is_symlink() or not path.is_relative_to(root)):
        raise RuntimeError("missing canonical physical manual source")
    return path


def positive_manual_receipt(proof, manifest_rel, original_sha, parse_deps):
    source = proof / "source"
    generated = proof / "generated"
    result = checked_json(proof / "RESULT.json")
    if (result.get("status") != "PASS"
            or result.get("scope") != "ordinary-command-differential"
            or any(result.get(key) != 0 for key in ("native", "debug", "release"))
            or result.get("append_profile") is not None):
        raise RuntimeError("original ordinary differential did not pass")
    manifest = physical(source, manifest_rel, ".json")
    if digest(manifest) != original_sha:
        raise RuntimeError("manual manifest differs from actual original source")
    selected = checked_json(manifest)
    declared = selected.get("adapters")
    if (selected.get("schema") != "go2rust-manual-adapters/v1"
            or not isinstance(declared, list) or not declared):
        raise RuntimeError("missing explicit manual declarations")
    snapshot = checked_json(proof / "SOURCE-SNAPSHOT.json")
    if snapshot.get(manifest_rel, {}).get("sha256") != original_sha:
        raise RuntimeError("manual manifest not in authenticated source snapshot")
    mapped = checked_json(generated / "go2rust-manifest.json")
    counterparts = {(row["package"], row["go"]): row for row in mapped["files"]}
    common = checked_json(generated / "go2rust-typed-ir.json")
    receipt = checked_json(generated / "go2rust-manual-adapters.json")
    rows = receipt.get("adapters")
    if (receipt.get("schema") != "go2rust-manual-adapters/receipt-v1"
            or receipt.get("manifest_path") != manifest_rel
            or receipt.get("manifest_sha256") != original_sha
            or not isinstance(rows, list) or len(rows) != len(declared)
            or receipt.get("manual_bodies") != len(declared)):
        raise RuntimeError("missing complete actual manual manifest receipt")
    expected = {}
    for row in declared:
        key = (row["package"], row["go_file"], row["function"])
        if key in expected:
            raise RuntimeError("duplicate source declaration")
        expected[key] = row
    symbols = set()
    instances = set()
    paths = set()
    linked = set()
    readonly = False
    observation = []
    for ordinal, row in enumerate(rows, 1):
        key = (row["go_package"], row["go_file"], row["function"])
        spec = expected.pop(key, None)
        if (spec is None or row.get("role") != "manual"
                or row.get("go_sha256") != spec["go_sha256"]
                or row.get("rust_sha256") != spec["rust_sha256"]
                or row.get("input_rust_file") != spec["rust_file"]
                or row.get("argument_modes") != spec["args"]):
            raise RuntimeError("different actual explicit manual declaration")
        for label, seen in (("symbol", symbols), ("instance", instances)):
            value = row.get(label)
            if type(value) is not int or value < 1 or value in seen:
                raise RuntimeError("invalid actual manual source/instance identity")
            seen.add(value)
        go_file = physical(source, spec["go_file"], ".go")
        rust_input = physical(manifest.parent, spec["rust_file"], ".rs")
        rust_rel = rust_input.relative_to(source).as_posix()
        if (digest(go_file) != spec["go_sha256"]
                or digest(rust_input) != spec["rust_sha256"]
                or snapshot.get(spec["go_file"], {}).get("sha256") != spec["go_sha256"]
                or snapshot.get(rust_rel, {}).get("sha256") != spec["rust_sha256"]):
            raise RuntimeError("manual Go/Rust inputs lack exact source custody")
        counter = counterparts.get((spec["package"], spec["go_file"]))
        if (counter is None or counter["rust"] != row.get("original_rust")
                or counter["sha256"] != spec["go_sha256"]):
            raise RuntimeError("manual body lacks its original Go counterpart")
        module = "manual_adapter_" + str(ordinal)
        if (row.get("module") != module
                or row.get("wrapper_path") != "src/" + module + ".rs"
                or row.get("source_path") != "src/" + module + "_source.rs"):
            raise RuntimeError("different deterministic manual module identity")
        wrapper = physical(generated, row["wrapper_path"], ".rs")
        manual_source = physical(generated, row["source_path"], ".rs")
        original = physical(generated, row["original_rust"], ".rs")
        if (wrapper in paths or manual_source in paths
                or digest(wrapper) != row["wrapper_sha256"]
                or digest(manual_source) != spec["rust_sha256"]
                or manual_source.read_bytes() != rust_input.read_bytes()
                or original.read_text().count("crate::" + module + "::call(") != 1):
            raise RuntimeError("manual source/wrapper or original typed bridge differs")
        span = row.get("span", {})
        if (any(type(span.get(k)) is not int for k in ("File", "Start", "End"))
                or span["File"] < 1 or not 0 <= span["Start"] < span["End"] <= go_file.stat().st_size):
            raise RuntimeError("manual declaration lacks real source span")
        needs = "readonly_visible_bytes" in spec["args"]
        if row.get("readonly_bytes") is not needs:
            raise RuntimeError("different actual read-only ABI")
        readonly = readonly or needs
        paths.update((wrapper, manual_source))
        linked.update((wrapper, manual_source, original))
        observation.append({"package": spec["package"], "go_file": spec["go_file"],
                            "function": spec["function"], "source_sha256": digest(manual_source),
                            "wrapper_sha256": digest(wrapper), "original_rust": row["original_rust"]})
    if expected:
        raise RuntimeError("omitted explicit manual declaration")
    runtime_path = generated / "src/go_manual_readonly.rs"
    if readonly:
        if receipt.get("readonly_runtime_path") != "src/go_manual_readonly.rs":
            raise RuntimeError("missing actual selected readonly runtime")
        runtime = physical(generated, receipt["readonly_runtime_path"], ".rs")
        if digest(runtime) != receipt.get("readonly_runtime_sha256"):
            raise RuntimeError("different actual read-only runtime asset")
        linked.add(runtime)
    elif (receipt.get("readonly_runtime_path") is not None
          or receipt.get("readonly_runtime_sha256") is not None or runtime_path.exists()):
        raise RuntimeError("unexpected read-only runtime")
    counts = ("generated_concrete_instances", "generated_closure_bodies",
              "generated_package_initializers", "generated_operations",
              "manual_wrapper_operations")
    if any(type(receipt.get(key)) is not int or receipt[key] < 0 for key in counts):
        raise RuntimeError("invalid separate manual/generated accounting")
    if (common["concrete_instances"] != receipt["generated_concrete_instances"]
            or common["closure_bodies"] != receipt["generated_closure_bodies"]
            or common["package_initializers"] != receipt["generated_package_initializers"]
            or common["functions"] != sum(receipt[k] for k in counts[:3]) + len(rows)
            or common["operations"] != receipt["generated_operations"] + receipt["manual_wrapper_operations"]
            or receipt["manual_wrapper_operations"] < len(rows)):
        raise RuntimeError("manual wrappers counted as automatic generated Go bodies")
    for mode in ("debug", "release"):
        target = proof / "target" / mode / "go2rust-output"
        observed = parse_deps((proof / (mode + "-sources.d")).read_bytes(),
                              target.with_suffix(".d"), target, generated)
        if not linked.issubset(observed):
            raise RuntimeError(mode + ": actual manual source/wrapper/counterpart not linked")
    data = {"schema": "go2rust-manual-adapters/positive-replay-v1",
            "status": "PASS", "manifest_sha256": original_sha,
            "manual_bodies": len(rows), "generated_concrete_instances": receipt["generated_concrete_instances"],
            "linked_paths": sorted(path.relative_to(generated).as_posix() for path in linked),
            "adapters": observation}
    (proof / "MANUAL-RESULT.json").write_text(json.dumps(data, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--manual-adapters", required=True,
                        help="explicit canonical path relative to local source module")
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    binary, original, proof = args.binary.resolve(), args.source.resolve(), args.evidence.resolve()
    manifest_rel = args.manual_adapters
    manifest = physical(original, manifest_rel, ".json")
    original_sha = digest(manifest)
    author = Path(__file__).with_name("verify-typed-ir.py").resolve(strict=True)
    if digest(author) != AUTHOR_SHA256:
        raise RuntimeError("immutable author verifier differs")
    module = runpy.run_path(str(author), run_name="go2rust_manual_author")
    base_main = module["main"]
    globals_ = base_main.__globals__
    successful = globals_["successful"]
    translated = False

    def explicit_translate(label, command, directory, env, original_proof):
        nonlocal translated
        if label != "translate":
            return successful(label, command, directory, env, original_proof)
        source = proof / "source"
        generated = proof / "generated"
        expected = [binary, "translate", "--backend", "typed-ir",
                    "--source", source, "--package", args.package,
                    "--tests", "omit", "--postprocess", "none", "--out", generated]
        if (translated or directory != source or original_proof != proof
                or [str(x) for x in command] != [str(x) for x in expected]):
            raise RuntimeError("different actual immutable author translation command")
        actual = physical(source, manifest_rel, ".json")
        if digest(actual) != original_sha:
            raise RuntimeError("actual source snapshot manual manifest differs")
        translated = True
        return successful(label, [*command, "--manual-adapters", actual],
                          directory, env, original_proof)

    argv = sys.argv
    globals_["successful"] = explicit_translate
    sys.argv = [str(author), "--binary", str(binary), "--source", str(original),
                "--package", args.package, "--tests", "omit", "--evidence", str(proof)]
    try:
        base_main()
    finally:
        sys.argv = argv
        globals_["successful"] = successful
    if not translated or digest(author) != AUTHOR_SHA256 or digest(manifest) != original_sha:
        raise RuntimeError("missing actual opt-in translation or changed source custody")
    positive_manual_receipt(proof, manifest_rel, original_sha, globals_["bound_dependency_sources"])


if __name__ == "__main__":
    main()
