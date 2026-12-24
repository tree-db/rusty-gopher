#!/usr/bin/env python3
"""Independent ordinary explicit local manual-v3 positive replay.

The compiler owns actual checked Go object identity, InitOrder,
reachability, dynamic-root and raw-unsafe IR proofs. The independent
Go helper parses the same immutable original source for exact qualified
unsafe selector and source-region byte spans; it does not type-check
or execute selected application source. Dot imports and an ambiguous
syntactic qualifier census fail closed here. This first ordinary replay
covers v3 with both a body adapter and an initializer, and at least one
explicit non-reached declaration. It is not a general unsafe or v3
language coverage claim. The v1/v2 verifiers are unchanged.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import subprocess
import sys

AUTHOR_SHA256 = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
V1_SHA256 = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
V2_SHA256 = "d258fd228dc6389243034820f0fa6fbe6172459b03f812b1985f5c11edb8b54a"
SYNTAX_SHA256 = "08c364ea6c849cc88034b334c8cab92b09b38699851540b23275dbfb2bb295c2"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def number(value, minimum=0):
    require(type(value) is int and value >= minimum, "invalid exact integer receipt")
    return value


def keys(row, required, optional=()):
    require(isinstance(row, dict) and set(required) <= set(row)
            and set(row) <= set(required) | set(optional), "different exact receipt keys")


def text(value, empty=False):
    require(type(value) is str and (empty or value != ""), "invalid actual string receipt")
    return value


def sha(value):
    require(type(value) is str and re.fullmatch("[0-9a-f]{64}", value),
            "invalid exact source digest")
    return value


def rows(value):
    require(type(value) is list and all(type(row) is dict for row in value),
            "different actual receipt rows")
    return value


def manifest_rows(manifest):
    # This is the exact v3 input, never a rewritten v2 manifest.
    keys(manifest, ("schema", "adapters", "initializers", "omissions"))
    require(manifest["schema"] == "go2rust-manual-adapters/v3",
            "expected explicit manual-v3 source disposition manifest")
    body, init, omit = (rows(manifest[key]) for key in ("adapters", "initializers", "omissions"))
    require(bool(body) and bool(init) and bool(omit),
            "first independent v3 replay requires body, initializer and omission entries")
    shared = ("package", "go_file", "go_sha256")
    body_map, init_map, omitted = {}, {}, set()
    for spec in body:
        keys(spec, (*shared, "function", "rust_file", "rust_sha256", "args"))
        for field in (*shared, "function", "rust_file", "rust_sha256"):
            text(spec[field])
        sha(spec["go_sha256"]); sha(spec["rust_sha256"])
        require(type(spec["args"]) is list and
                all(type(x) is str and x in ("value", "readonly_visible_bytes") for x in spec["args"]),
                "different explicit manual body argument mode")
        key = (spec["package"], spec["go_file"], spec["function"])
        require(key not in body_map, "repeated actual manual declaration")
        body_map[key] = spec
    for spec in init:
        keys(spec, (*shared, "variable", "rust_file", "rust_sha256"))
        for field in (*shared, "variable", "rust_file", "rust_sha256"):
            text(spec[field])
        sha(spec["go_sha256"]); sha(spec["rust_sha256"])
        key = (spec["package"], spec["go_file"], spec["variable"])
        require(spec["variable"] != "_" and key not in init_map, "repeated actual initializer declaration")
        init_map[key] = spec
    for spec in omit:
        keys(spec, (*shared, "function", "receiver_type", "pointer"))
        for field in (*shared, "function"):
            text(spec[field])
        sha(spec["go_sha256"]); text(spec["receiver_type"], empty=True)
        require(type(spec["pointer"]) is bool and
                (bool(spec["receiver_type"]) or not spec["pointer"]),
                "different explicit omitted receiver identity")
        key = (spec["package"], spec["go_file"], spec["function"], spec["receiver_type"], spec["pointer"])
        require(key not in omitted, "repeated actual omitted declaration")
        omitted.add(key)
    return body_map, init_map, omit


def source_span(value, size, file_id=None):
    if file_id is None:
        keys(value, ("start", "end"))
        start, end = number(value["start"]), number(value["end"], 1)
    else:
        keys(value, ("File", "Start", "End"))
        require(number(value["File"], 1) == file_id, "different actual physical source file ID")
        start, end = number(value["Start"]), number(value["End"], 1)
    require(start < end <= size, "different actual physical source span")
    return start, end


def physical_span(raw, size, file_id):
    start, end = source_span(raw, size)
    return {"File": file_id, "Start": start, "End": end}


def parse_source_regions(proof, syntax_helper, manifest, tool, helper, author, snapshot):
    # The selected source file list comes from the actual per-file
    # compiler receipt already checked against the native snapshot.
    # The helper parses only those original captured Go bytes, not the
    # hand Rust inputs or any generated code.
    paths = sorted({relative for _, relative in proof.counterparts})
    require(bool(paths) and len(paths) == len(proof.counterparts), "different selected source file census")
    for rel in paths:
        proof.physical(proof.source, rel, ".go")
    go = Path(text(tool["go"]))
    require(go.is_absolute() and go.resolve(strict=True) == go and go.is_file(),
            "different actual pinned Go parser tool")
    go_sha = digest(go)
    env = os.environ.copy()
    env.update(GOWORK="off", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local",
               GOENV="off", GOFLAGS="", GO111MODULE="off", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0")
    version = subprocess.run([str(go), "version"], cwd=proof.proof, env=env,
                             capture_output=True, timeout=30)
    require(version.returncode == 0 and version.stdout.strip() == b"go version go1.26.3 linux/amd64",
            "different actual independent source parser Go version")
    actual = subprocess.run([str(go), "run", str(syntax_helper), str(proof.source)], cwd=proof.proof,
                            env=env, input=json.dumps(paths).encode(), capture_output=True, timeout=180)
    (proof.proof / "REGION-SYNTAX.stderr").write_bytes(actual.stderr)
    require(actual.returncode == 0, "independent qualified unsafe source syntax census failed")
    receipt_path = proof.proof / "REGION-SYNTAX.json"
    receipt_path.write_bytes(actual.stdout)
    require(digest(go) == go_sha and digest(syntax_helper) == SYNTAX_SHA256
            and author["physical_source_manifest"](proof.source) == snapshot
            and digest(manifest) == proof.manifest_sha,
            "source or parser changed during independent source census")
    parsed = rows(helper["checked_json"](receipt_path))
    require([row.get("file") for row in parsed] == paths, "different independent selected source order")
    result = {}
    for row in parsed:
        keys(row, ("file", "package_name", "sha256", "bytes", "unsafe_import",
                   "declarations", "initializers", "uses"))
        rel = text(row["file"])
        size = number(row["bytes"], 1)
        require(snapshot.get(rel) == {"sha256": sha(row["sha256"]), "bytes": size},
                "different independently parsed original bytes")
        text(row["package_name"]); text(row["unsafe_import"], empty=True)
        seen_decl = set()
        for decl in rows(row["declarations"]):
            keys(decl, ("name", "receiver_type", "pointer", "receiver_present", "receiver_supported", "span", "body"))
            text(decl["name"]); text(decl["receiver_type"], empty=True)
            require(all(type(decl[key]) is bool for key in ("pointer", "receiver_present", "receiver_supported")),
                    "different parsed original receiver forms")
            start, end = source_span(decl["span"], size)
            require((start, end) not in seen_decl, "duplicate parsed declaration span")
            seen_decl.add((start, end))
            if decl["body"] is not None:
                a, b = source_span(decl["body"], size)
                require(start < a < b <= end, "different parsed declaration body interval")
        for init in rows(row["initializers"]):
            keys(init, ("name", "span", "body")); text(init["name"])
            start, end = source_span(init["span"], size)
            a, b = source_span(init["body"], size)
            require(start < a < b <= end, "different parsed initializer body interval")
        found = set()
        for use in rows(row["uses"]):
            keys(use, ("member", "span", "layout"))
            start, end = source_span(use["span"], size)
            require((start, end) not in found, "duplicate independent source identifier")
            found.add((start, end)); text(use["member"])
            if use["layout"] is not None:
                a, b = source_span(use["layout"], size)
                require(a <= start < end <= b, "different parsed layout query owner")
        require(bool(row["unsafe_import"]) == bool(row["uses"]) and row["unsafe_import"] not in ("_", "."),
                "different independently qualified unsafe import census")
        result[rel] = row
    return result, {"sha256": digest(receipt_path), "go_sha256": go_sha}


def bind_files(proof, parsed, v2):
    # Independently recover physical file IDs from the actual emitted
    # package source modules, not from the unsafe ledger's claimed IDs.
    modules = []
    for path in proof.selected:
        match = re.fullmatch(r"src/(ir_pkg_([1-9][0-9]*)_[A-Za-z0-9_]+)\.rs", path)
        if match:
            modules.append((match.group(1), int(match.group(2)), path))
    require(len(modules) == proof.max_package, "different actual generated package module census")
    by_file = {}
    for (package, rel), item in proof.counterparts.items():
        source = parsed[rel]
        name = source["package_name"]
        prefix = "#[path = " + v2["rust_quote"](item["rust"].removeprefix("src/")) + "]\nmod source_"
        pattern = re.compile(re.escape(prefix) + r"([1-9][0-9]*);\n")
        candidates = []
        for module, package_id, path in modules:
            if module != v2["package_module"](package_id, name):
                continue
            actual = proof.selected_file(proof.generated, path, ".rs").read_text(encoding="utf-8")
            for match in pattern.finditer(actual):
                candidates.append((package_id, int(match.group(1)), path))
        require(len(candidates) == 1, "missing unique actual physical source module")
        package_id, file_id, module_path = candidates[0]
        counter, _ = proof.bind_physical_file(package, rel, file_id, package_id, name)
        require("unsafe" not in proof.tokens(counter), "raw unsafe Rust token in generated source counterpart")
        by_file[rel] = (package, file_id, module_path, counter)
    require(set(proof.ids_files) == set(range(1, proof.max_file + 1))
            and set(proof.pkg_ids) == set(range(1, proof.max_package + 1)),
            "incomplete actual selected package/file identity census")
    return by_file


def exact_declaration(source, name, receiver_type, pointer):
    found = [d for d in source["declarations"]
             if d["name"] == name and d["receiver_supported"]
             and d["receiver_present"] is bool(receiver_type)
             and d["receiver_type"] == receiver_type and d["pointer"] is pointer
             and d["body"] is not None]
    require(len(found) == 1, "missing unique independently parsed source declaration")
    return found[0]


def check_omitted_symbol(proof, by_file, v2, spec):
    _, file_id, module_path, counter = by_file[spec["go_file"]]
    # There is deliberately no omitted-symbol allocation in the
    # compiler. The actual source file is checked for any generated
    # spelling of that non-generic original name, and the package glue
    # for any matching re-export of that physical file. A second
    # same-named method in this file would conservatively refuse this
    # first independent syntax proof, not grant a hidden body.
    symbol = re.compile(r"s_[1-9][0-9]*_" + re.escape(v2["go_name"](spec["function"])) +
                        r"(?:__inst_[1-9][0-9]*)?")
    require(not any(symbol.fullmatch(tok) for tok in proof.tokens(counter)),
            "explicit omitted source name materialized in its actual generated counterpart")
    package_file = proof.selected_file(proof.generated, module_path, ".rs")
    tokens = proof.tokens(package_file)
    prefix = ["self", "::", "source_" + str(file_id), "::"]
    for j in range(len(tokens) - len(prefix)):
        if tokens[j:j + len(prefix)] == prefix:
            require(not symbol.fullmatch(tokens[j + len(prefix)]),
                    "explicit omitted source name reexported from its actual source module")


def region_ledger(proof, parsed, by_file, body_specs, init_specs, omitted, v2):
    path = proof.selected_file(proof.generated, "go2rust-manual-unsafe-regions.json", ".json")
    ledger = proof.check_json(path)
    keys(ledger, ("schema", "manifest_sha256", "graph_instances", "closure_bodies",
                  "omitted_declarations", "uses"))
    require(ledger["schema"] == "go2rust-manual-unsafe-regions/v1"
            and sha(ledger["manifest_sha256"]) == proof.manifest_sha
            and number(ledger["closure_bodies"]) == number(proof.common["closure_bodies"])
            and number(ledger["graph_instances"], 1) >=
                number(proof.common["functions"], 1) - number(proof.common["closure_bodies"]),
            "different actual final graph/manual source disposition identity")
    # The graph count includes external and synthetic instances; never
    # treat it or omitted declarations as automatic generated coverage.
    regions = {rel: [] for rel in parsed}

    def source_for(spec):
        package, fid, _, _ = by_file[spec["go_file"]]
        data = parsed[spec["go_file"]]
        require(package == spec["package"] and data["sha256"] == spec["go_sha256"],
                "different independently parsed explicit source owner")
        return data, fid

    def add(spec, data, fid, source, info):
        a, b = source_span(source["body"], data["bytes"])
        info["owner"] = physical_span(source["span"], data["bytes"], fid)
        for (lo, hi, _) in regions[spec["go_file"]]:
            require(b <= lo or hi <= a, "overlapping actual selected source dispositions")
        regions[spec["go_file"]].append((a, b, info))

    body_seen, init_seen = set(), set()
    for ordinal, row in enumerate(rows(proof.receipt["adapters"]), 1):
        key = (row["go_package"], row["go_file"], row["function"])
        spec = body_specs.get(key)
        require(spec is not None and key not in body_seen and row["module"] == "manual_adapter_" + str(ordinal),
                "different actual body-manual source disposition")
        body_seen.add(key)
        data, fid = source_for(spec)
        decl = exact_declaration(data, spec["function"], "", False)
        require(physical_span(decl["span"], data["bytes"], fid) == row["span"],
                "manual body receipt differs from independently parsed original declaration")
        add(spec, data, fid, decl, {"role": "manual_body", "function_symbol": number(row["symbol"], 1),
                                  "instance": number(row["instance"], 1), "manual_id": ordinal})
    require(body_seen == set(body_specs), "incomplete actual body-manual source disposition")

    owners = {row["package"]: row for row in rows(proof.receipt["initializer_owners"])}
    for ordinal, row in enumerate(rows(proof.receipt["initializers"]), 1):
        key = (row["go_package"], row["go_file"], row["variable"])
        spec = init_specs.get(key)
        owner = owners.get(row["go_package"])
        require(spec is not None and owner is not None and key not in init_seen
                and row["module"] == "manual_initializer_" + str(ordinal)
                and row["instance"] == owner["instance"], "different actual initializer source disposition")
        init_seen.add(key)
        data, fid = source_for(spec)
        found = [v for v in data["initializers"] if v["name"] == spec["variable"]]
        require(len(found) == 1 and physical_span(found[0]["span"], data["bytes"], fid) == row["span"],
                "different independently parsed original immediate initializer")
        add(spec, data, fid, found[0], {"role": "manual_initializer", "function_symbol": number(owner["symbol"], 1),
                                      "instance": number(owner["instance"], 1), "manual_id": ordinal})
    require(init_seen == set(init_specs), "incomplete actual manual initializer source disposition")

    actual_omissions = rows(ledger["omitted_declarations"])
    require(len(actual_omissions) == len(omitted), "different explicit omission census")
    for ordinal, (spec, row) in enumerate(zip(omitted, actual_omissions), 1):
        keys(row, ("entry", "declaration", "role"))
        entry = row["entry"]
        keys(entry, ("package", "go_file", "go_sha256", "function", "receiver_type", "pointer"))
        require(type(entry["pointer"]) is bool and entry == spec and row["role"] == "omitted_unreached",
                "different exact explicit omitted source declaration receipt")
        data, fid = source_for(spec)
        decl = exact_declaration(data, spec["function"], spec["receiver_type"], spec["pointer"])
        require(physical_span(decl["span"], data["bytes"], fid) == row["declaration"],
                "different independently parsed omitted original declaration span")
        check_omitted_symbol(proof, by_file, v2, spec)
        add(spec, data, fid, decl, {"role": "omitted_unreached", "omission": ordinal})

    expected, omission_uses, manual_uses = [], set(), 0
    for rel, data in parsed.items():
        package, fid, _, _ = by_file[rel]
        for use in data["uses"]:
            span = physical_span(use["span"], data["bytes"], fid)
            a, b = span["Start"], span["End"]
            covered = [info for lo, hi, info in regions[rel] if lo <= a < b <= hi]
            require(len(covered) <= 1, "ambiguous actual independent source region")
            row = {"package": package, "file": rel, "go_sha256": data["sha256"],
                   "span": span, "member": use["member"]}
            if covered:
                row.update(covered[0])
                if row["role"] == "omitted_unreached":
                    omission_uses.add(row["omission"])
                else:
                    manual_uses += 1
            else:
                require(use["layout"] is not None, "unclassified potential qualified unsafe source use")
                row.update(role="checked_layout_query",
                           owner=physical_span(use["layout"], data["bytes"], fid))
            expected.append(row)
    require(manual_uses > 0 and omission_uses == set(range(1, len(omitted) + 1)),
            "missing independently parsed actual selected raw source dispositions")
    expected.sort(key=lambda row: (row["span"]["File"], row["span"]["Start"]))
    actual = rows(ledger["uses"])
    require(len(actual) == len(expected), "different complete independent qualified unsafe use census")
    for wanted, offered in zip(expected, actual):
        keys(offered, tuple(wanted))
        require(all(type(offered[key]) is type(value) for key, value in wanted.items()),
                "different exact unsafe source receipt field type")
        size = parsed[wanted["file"]]["bytes"]
        fid = by_file[wanted["file"]][1]
        source_span(offered["span"], size, fid)
        source_span(offered["owner"], size, fid)
        require(offered == wanted, "different independent qualified unsafe member or source-region disposition")
    return {"receipt_sha256": digest(path), "graph_instances": ledger["graph_instances"],
            "closure_bodies": ledger["closure_bodies"], "omitted_declarations": actual_omissions,
            "qualified_source_uses": len(expected)}


def verify(proof, syntax_helper, tool, helper, v2, author, snapshot):
    manifest = proof.physical(proof.source, proof.manifest_rel, ".json")
    require(digest(manifest) == proof.manifest_sha and proof.snapshot.get(proof.manifest_rel) ==
            {"sha256": proof.manifest_sha, "bytes": manifest.stat().st_size},
            "different original v3 input snapshot")
    bodies, initializers, omitted = manifest_rows(proof.check_json(manifest))
    keys(proof.receipt, ("schema", "manifest_path", "manifest_sha256", "manual_bodies",
                         "generated_concrete_instances", "generated_closure_bodies",
                         "generated_package_initializers", "generated_operations", "manual_wrapper_operations",
                         "adapters", "initializers", "initializer_owners", "startup",
                         "manual_initializer_actions", "mixed_package_initializer_owners",
                         "fully_generated_package_initializer_owners", "manual_initializer_bridge_operations"),
         ("readonly_runtime_path", "readonly_runtime_sha256"))
    require(proof.receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
            and proof.receipt["manifest_path"] == proof.manifest_rel
            and sha(proof.receipt["manifest_sha256"]) == proof.manifest_sha,
            "different actual existing body/initializer bridge receipt for the v3 manifest")
    proof.root = proof.selected_file(proof.generated, "src/main.rs", ".rs")
    proof.linked.add(proof.root)
    proof.check_source_counterparts()
    body_result, body_ops = proof.bodies(dict(bodies))
    initializer_result, owners = proof.initializer_rows(dict(initializers))
    startup = proof.startup(owners)
    proof.generated_occurrences(initializer_result, owners)
    accounting = proof.accounting(body_result, body_ops, initializer_result, owners)
    for row in [*proof.receipt["adapters"], *proof.receipt["initializers"]]:
        wrapper = proof.selected_file(proof.generated, row["wrapper_path"], ".rs")
        source = proof.selected_file(proof.generated, row["source_path"], ".rs")
        require(wrapper.read_text(encoding="utf-8").count(
            "#[forbid(unsafe_code)]\n#[path = " + v2["rust_quote"](Path(row["source_path"]).name) +
            "]\nmod source;\n") == 1 and "unsafe" not in proof.tokens(source),
            "different bounded actual safe manual implementation source")
    parsed, syntax = parse_source_regions(proof, syntax_helper, manifest, tool, helper, author, snapshot)
    by_file = bind_files(proof, parsed, v2)
    regions = region_ledger(proof, parsed, by_file, bodies, initializers, omitted, v2)
    source_deps = proof.source_and_dep_receipt()
    native = proof.differential()
    return {"schema": "go2rust-manual-adapters/positive-replay-v3", "status": "PASS",
            "scope": "ordinary-explicit-manual-mixed-source-hybrid",
            "manifest_sha256": proof.manifest_sha,
            "source_disposition_authority": "compiler actual checked object/graph/IR proof; independent original qualified source syntax spans and emitted absence/link checks",
            "source_init_order_authority": "compiler actual Go checker InitOrder; independent emitted ordered row proof and native differential",
            "adapters": body_result, "initializers": initializer_result,
            "initializer_owners": proof.receipt["initializer_owners"], "startup": startup,
            "accounting": accounting, "manual_unsafe_regions": regions, "independent_syntax": syntax,
            "native_differential": native, **source_deps}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--manual-adapters", required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    binary, original, proof = args.binary.resolve(), args.source.resolve(), args.evidence.resolve()
    author_path = Path(__file__).with_name("verify-typed-ir.py").resolve(strict=True)
    v1_path = Path(__file__).with_name("verify-typed-ir-manual.py").resolve(strict=True)
    v2_path = Path(__file__).with_name("verify-typed-ir-manual-initializer.py").resolve(strict=True)
    syntax_helper = Path(__file__).with_name("typed-ir-manual-regions-source.go").resolve(strict=True)

    def immutable_helpers():
        return (digest(author_path) == AUTHOR_SHA256 and digest(v1_path) == V1_SHA256
                and digest(v2_path) == V2_SHA256 and digest(syntax_helper) == SYNTAX_SHA256)

    require(immutable_helpers(), "different immutable independent v3 custody helpers")
    helper = runpy.run_path(str(v1_path), run_name="go2rust_manual_v3_v1_helpers")
    v2 = runpy.run_path(str(v2_path), run_name="go2rust_manual_v3_v2_helpers")
    manifest = helper["physical"](original, args.manual_adapters, ".json")
    manifest_sha = digest(manifest)
    manifest_rows(helper["checked_json"](manifest))
    selected, selected_sizes = None, None
    built, ran = {}, set()
    author_module = runpy.run_path(str(author_path), run_name="go2rust_manual_v3_author")
    base_main = author_module["main"]
    author = base_main.__globals__
    successful, old_run = author["successful"], author["run"]
    parse_deps, dep_words = author["bound_dependency_sources"], author["cargo_dependency_words"]
    original_snapshot = author["physical_source_manifest"](original)
    compiler_sha = digest(binary)

    def require_generated():
        generated = proof / "generated"
        require(selected is not None and selected_sizes is not None
                and helper["generated_snapshot"](generated) == selected
                and all((generated / rel).stat().st_size == selected_sizes[rel] for rel in selected),
                "actual selected generated crate changed")

    def checked_run(label, command, directory, env, actual_proof, timeout=180):
        if label not in ("debug-run", "release-run"):
            return old_run(label, command, directory, env, actual_proof, timeout)
        mode = label.removesuffix("-run")
        expected = proof / "target" / mode / "go2rust-output"
        require(mode not in ran and mode in built and directory == proof / "source"
                and actual_proof == proof and [str(x) for x in command] == [str(expected)],
                "different actual independent Rust run command")
        require_generated()
        result = old_run(label, command, directory, env, actual_proof, timeout)
        require_generated()
        ran.add(mode)
        return result

    def checked_successful(label, command, directory, env, actual_proof):
        nonlocal selected, selected_sizes
        if label in ("debug-build", "release-build"):
            mode = label.removesuffix("-build")
            generated = proof / "generated"
            require(mode not in built and directory == generated and actual_proof == proof,
                    "different actual independent Cargo build")
            require_generated()
            result = successful(label, command, directory, env, actual_proof)
            require_generated()
            executable = proof / "target" / mode / "go2rust-output"
            dependency = executable.with_suffix(".d")
            require(dependency.resolve(strict=True) == dependency and dependency.is_file(),
                    "missing canonical actual Cargo dependency receipt")
            _, built[mode] = helper["exact_prerequisites"](
                dependency.read_bytes(), dependency, executable, generated, selected, parse_deps, dep_words)
            return result
        if label != "translate":
            return successful(label, command, directory, env, actual_proof)
        source, generated = proof / "source", proof / "generated"
        expected = [binary, "translate", "--backend", "typed-ir", "--source", source, "--package", args.package,
                    "--tests", "omit", "--postprocess", "none", "--out", generated]
        require(selected is None and actual_proof == proof and directory == source
                and [str(x) for x in command] == [str(x) for x in expected],
                "different actual immutable author translate command")
        actual_manifest = helper["physical"](source, args.manual_adapters, ".json")
        require(digest(actual_manifest) == manifest_sha, "different captured v3 manifest")
        manifest_rows(helper["checked_json"](actual_manifest))
        result = successful(label, [*command, "--manual-adapters", actual_manifest],
                            directory, env, actual_proof)
        selected = helper["generated_snapshot"](generated)
        selected_sizes = {rel: (generated / rel).stat().st_size for rel in selected}
        return result

    argv = sys.argv
    author["successful"], author["run"] = checked_successful, checked_run
    sys.argv = [str(author_path), "--binary", str(binary), "--source", str(original),
                "--package", args.package, "--tests", "omit", "--evidence", str(proof)]
    try:
        base_main()
    finally:
        sys.argv = argv
        author["successful"], author["run"] = successful, old_run
    require(set(built) == set(ran) == {"debug", "release"} and digest(binary) == compiler_sha
            and immutable_helpers() and digest(manifest) == manifest_sha
            and author["physical_source_manifest"](original) == original_snapshot,
            "missing actual immutable v3 author replay or source custody")
    require_generated()
    require(author["physical_source_manifest"](proof / "source") == original_snapshot,
            "actual copied native/reference source changed")
    tool = helper["checked_json"](proof / "tool-custody.json")
    require(tool.get("compiler_sha256") == compiler_sha and tool.get("go_on_rust_path") is False,
            "different actual compiler or source toolchain custody")
    verifier = v2["Proof"](proof, args.manual_adapters, manifest_sha, helper, author, selected, selected_sizes, built)
    receipt = verify(verifier, syntax_helper, tool, helper, v2, author, original_snapshot)
    require_generated()
    require(immutable_helpers() and digest(binary) == compiler_sha and digest(manifest) == manifest_sha
            and author["physical_source_manifest"](original) == original_snapshot
            and author["physical_source_manifest"](proof / "source") == original_snapshot,
            "actual v3 source or custody changed during independent verification")
    receipt["tool_custody"] = tool
    (proof / "MANUAL-RESULT.json").write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
