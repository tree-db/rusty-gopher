#!/usr/bin/env python3
"""Independent neutral ordinary bounded private value append replay.

The immutable author harness measures one original Go run and Go-free Rust
debug/release on a separate fresh generated crate. This driver adds the
specific opt-in renderer proof, exact source/callable/physical byte checks,
a frozen visible oracle, and compiler-only negative guards. No manual,
capsule, TreeDB, heap oracle, or general Go capacity claim.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import sys


AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
HELPERS_SHA = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
PROFILE = "private-bounded-value-append-v1"
GEOMETRIC_HELPER = b'''pub(crate) fn private_bounded_value_capacity(old: usize, new_len: usize, maximum: usize) -> usize {
    assert!(maximum > 0 && maximum <= 4096 && old < new_len && new_len <= maximum,
        "unproved private bounded append length");
    let doubled = old.checked_mul(2).expect("private bounded append capacity overflow");
    doubled.max(1).min(maximum).max(new_len)
}
'''
GEOMETRIC_HELPER_SHA = "0cb6928dc7ff980235c824ae04edb5ab68c45338ae78702749b7a79951d14309"
GEOMETRIC_RUNTIME_SHA = "f81b4238f694e9bb87b2844d40f72dc9638374885789c6b4b6822c12eb07f847"
FIXTURE = "testdata/typed_ir/private_bounded_value_append"
PACKAGE = "example.invalid/privatebounded"
SOURCE_PINS = {
    "go.mod": "f086ccee69e2d967608b511844a743ebcbda2b324c5ec5b3df29b039dec74ed5",
    "main.go": "979cb716ee869a57cae73bd9334edabd3d4b99d8dd4b226cbec12731b19e74d0",
    "gather.go": "2f7fb6233e702c264fbbe0d21314098081269bc261baffb56547bb22d8a22cba",
}
REGIONS = {
    "declaration": (70, 952, "c08787b18473fc52be5ccca96317a07f60b9e613506ba3cddc9e23ac43d8fab1"),
    "private_zero_slice": (108, 127, "2e29650c960541fcb6b036e1534df011b47943259f8550df4522eaf559733675"),
    "loop": (129, 278, "8441798ca9c8d17b2683f9652556dffbec04329c7aae365e733cc1420048ed13"),
    "append": (194, 271, "de0167cd9fa1888f2259e587dbec51207534f2bc72db03e560da4308739d63f5"),
    "assignment": (181, 271, "99b8549642c176c2159365cb15155d375cdaea7df03d5f3acbf3790ebaa7c6b3"),
}
CLOSURE = (344, 604, "b596e14c0d301efc830b47262a1b5bd8c215b90cea2142e25b9643550a618d63")
CALLS = [
    (606, 623, "7d05299a28005e89cd131c3a747fea1bad2b9e345838ccfc1615f0ae548d3474"),
    (721, 738, "7d05299a28005e89cd131c3a747fea1bad2b9e345838ccfc1615f0ae548d3474"),
]
EXPECTED = (b"before true 0\n"
            b"after true 0\n"
            b"empty 0\n"
            b"before false 2\n"
            b"first 13 2\n"
            b"after false 2\n"
            b"item 23 2 1\n"
            b"item 1 0 1\n"
            b"filled 24\n")
EXPECTED_SHA = "41f755be37302b1d4ea7337909201f33c48877a62350458508addbb8ee6ec576"
NEGATIVES = {
    "capacity-after-growth": (
        "666fcc758c49065caebda1b167288e1642729bb52af521eb0b1f460d3a477d30",
        [('\tprintln("before", candidates == nil, len(candidates))',
          '\tprintln("before", candidates == nil, len(candidates), cap(candidates))')]),
    "callback-capacity": (
        "d27c99f52ccf57b00368123995a8501b84a1dc7d13665ef9675fe3bd26e7a241",
        [("\torder := func(items []ticket) {\n",
          "\torder := func(items []ticket) {\n\t\tif cap(items) > 0 {\n"
          "\t\t\titems[0].priority += 1\n\t\t}\n")]),
    "retained-header-during-growth": (
        "d887f96cbe10a505dda3e09e8af1b01ce8248b2b76c8da71e350bf2943a06b8d",
        [("\tvar candidates []ticket\n", "\tvar candidates []ticket\n\tvar saved []ticket\n"),
         ("\t\t\tcandidates = append(candidates, ticket{priority: uint32(1+i), label: [2]byte{byte(i), 1}})\n",
          "\t\t\tcandidates = append(candidates, ticket{priority: uint32(1+i), label: [2]byte{byte(i), 1}})\n"
          "\t\t\tsaved = candidates\n"),
         ('\tprintln("after", candidates == nil, len(candidates))',
          '\tprintln("after", candidates == nil, len(candidates), len(saved))')]),
}


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def positive(value):
    return type(value) is int and value > 0


def nonnegative(value):
    return type(value) is int and value >= 0


def region(source, expected, actual, file_id=None):
    start, end, sha = expected
    require(type(actual) is dict and set(actual) == {"span", "sha256"},
            "different actual physical Go source region keys")
    span = actual["span"]
    require(type(span) is dict and set(span) == {"File", "Start", "End"}
            and positive(span["File"]) and (file_id is None or span["File"] == file_id)
            and type(span["Start"]) is int and type(span["End"]) is int
            and span["Start"] == start and span["End"] == end
            and 0 <= start < end <= len(source)
            and actual["sha256"] == sha == digest(source[start:end]),
            "different actual checked original source bytes/span")
    return span["File"]


def source_derived_geometric_schedule():
    # Independently calculate the exact proposed bounded arithmetic
    # for single-element growth. This is not a measured Go capacity
    # or allocation/timing claim. The selected real Rust Slice kernel
    # unit separately checks actual growth callbacks and copied values.
    observed = []
    for maximum in (1, 3, 17, 4095, 4096):
        cap, copied, growths = 0, 0, 0
        for new_len in range(1, maximum + 1):
            if new_len > cap:
                require(cap == new_len - 1, "different single-element growth boundary")
                copied += cap
                growths += 1
                cap = max(new_len, min(maximum, max(1, 2 * cap)))
            require(new_len <= cap <= maximum, "inadequate bounded geometric capacity")
        require(growths <= 1 + (maximum - 1).bit_length() and copied < 2 * maximum,
                "different analytic bounded geometric growth upper bound")
        observed.append({"maximum": maximum, "growth_callbacks": growths,
                         "previous_full_values_copied": copied})
    return observed


def classified_physical_receipt(source, generated, helpers):
    go_raw = (source / "gather.go").read_bytes()
    require(digest(go_raw) == SOURCE_PINS["gather.go"], "changed original gather.go")
    data = helpers["checked_json"](generated / "go2rust-private-bounded-value-append.json")
    require(type(data) is dict and set(data) == {"schema", "proof", "physical_sites"}
            and data["schema"] == "go2rust-private-bounded-value-append-physical/v1",
            "different exact bounded private append physical sidecar")
    proof = data["proof"]
    require(type(proof) is dict and set(proof) == {
                "schema", "capacity_and_growth_backing_unobserved_only", "sites"}
            and proof["schema"] == "go2rust-private-bounded-value-append/receipt-v1"
            and proof["capacity_and_growth_backing_unobserved_only"] is True
            and type(proof["sites"]) is list and len(proof["sites"]) == 1,
            "different exact private value append logical proof scope")
    site = proof["sites"][0]
    ids = ("function", "instance", "block", "destination_symbol", "counter_symbol",
           "destination", "element", "result", "loop_branch")
    require(type(site) is dict and set(site) == {
                "go_package", "go_file", "go_sha256", "declaration", "private_zero_slice",
                "loop", "append", "assignment", *ids, "instruction", "start", "bound",
                "maximum_appends", "element_bytes", "post_growth_callables",
                "capacity_and_growth_backing_unobserved"}
            and site["go_package"] == PACKAGE and site["go_file"] == "gather.go"
            and site["go_sha256"] == SOURCE_PINS["gather.go"]
            and site["capacity_and_growth_backing_unobserved"] is True
            and all(positive(site[name]) for name in ids)
            and nonnegative(site["instruction"])
            and len({site["destination"], site["element"], site["result"]}) == 3
            and site["destination_symbol"] != site["counter_symbol"]
            and all(type(site[name]) is int for name in ("start", "bound", "maximum_appends", "element_bytes"))
            and (site["start"], site["bound"], site["maximum_appends"], site["element_bytes"]) == (0, 3, 3, 8),
            "different actual neutral checked bounded append site")
    file_id = None
    for name, expected in REGIONS.items():
        file_id = region(go_raw, expected, site[name], file_id)
    post = site["post_growth_callables"]
    require(type(post) is list and len(post) == len(CALLS),
            "different actual two selected post-growth callable samples")
    locations, owners = set(), set()
    for row, call in zip(post, CALLS):
        require(type(row) is dict and set(row) == {
                    "source", "closure_source", "block", "index", "callable_symbol",
                    "closure_symbol", "closure"}
                and all(positive(row[name]) for name in ("block", "callable_symbol", "closure_symbol", "closure"))
                and nonnegative(row["index"]) and row["closure_symbol"] != site["function"]
                and (row["block"], row["index"]) != (site["block"], site["instruction"]),
                "different actual checked post-growth caller site")
        region(go_raw, call, row["source"], file_id)
        region(go_raw, CLOSURE, row["closure_source"], file_id)
        locations.add((row["block"], row["index"]))
        owners.add((row["callable_symbol"], row["closure_symbol"], row["closure"]))
    require(len(locations) == 2 and len(owners) == 1,
            "two original calls must sample the same known closure at distinct actual sites")

    manifest = helpers["checked_json"](generated / "go2rust-manifest.json")
    rows = manifest["files"]
    require(type(rows) is list and len(rows) == 2 and all(type(row) is dict for row in rows),
            "different original ordinary command counterpart census")
    by_go = {row["go"]: row for row in rows}
    require(set(by_go) == {"main.go", "gather.go"}, "different original caller/body source files")
    for name, row in by_go.items():
        require(row["package"] == PACKAGE and row["role"] == "production"
                and row["sha256"] == SOURCE_PINS[name] and row["rust"] == "src/go/" + name[:-3] + ".rs",
                "different original ordinary caller/body ownership")
    require(not any((generated / name).exists() for name in (
        "go2rust-append-profile.json", "go2rust-manual-adapters.json",
        "go2rust-dependency-capsules.json")), "unexpected heap/manual/capsule sidecar")
    physical = data["physical_sites"]
    require(type(physical) is list and len(physical) == 1 and type(physical[0]) is dict,
            "different actual single bounded append physical site")
    row = physical[0]
    require(set(row) == {"function", "instance", "block", "index", "go_span",
                        "rust_file", "rust_start", "rust_end", "rust_sha256", "maximum_length"}
            and all(row[name] == site[name] and type(row[name]) is int for name in ("function", "instance", "block"))
            and type(row["index"]) is int and row["index"] == site["instruction"]
            and row["go_span"] == site["append"]["span"]
            and type(row["maximum_length"]) is int and row["maximum_length"] == site["maximum_appends"]
            and row["rust_file"] == by_go["gather.go"]["rust"],
            "different actual checked and emitted bounded append identities")
    original_rust = helpers["physical"](generated, row["rust_file"], ".rs")
    raw = original_rust.read_bytes()
    require(raw.startswith(b"// Typed Go source counterpart: gather.go\n"),
            "different exact bounded append generated counterpart")
    headers = list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(", raw))
    caller = ("s_%d_g_gather" % site["function"]).encode("ascii")
    matches = [idx for idx, item in enumerate(headers) if item.group(1) == caller]
    require(len(matches) == 1, "missing unique actual generated original gather")
    idx = matches[0]
    low = headers[idx].start()
    high = headers[idx+1].start() if idx+1 < len(headers) else len(raw)
    start, end = row["rust_start"], row["rust_end"]
    require(type(start) is int and type(end) is int and low <= start < end <= high,
            "actual append instruction outside its original counterpart function")
    piece = raw[start:end]
    statement = ('t_%d = (t_%d).clone().append_values(vec![(t_%d).clone()], '
                 '|old, new_len| crate::go_memory::private_bounded_value_capacity(old, new_len, %d));' %
                 (site["result"], site["destination"], site["element"], site["maximum_appends"])).encode("ascii")
    require(digest(piece) == row["rust_sha256"] and piece.strip() == statement
            and raw.count(statement) == 1 and b"qualified_heap_capacity(" not in raw[low:high],
            "different actual emitted bounded geometric append statement/no heap growth profile")
    runtime = helpers["physical"](generated, "src/go_memory.rs", ".rs").read_bytes()
    header = b"pub(crate) fn private_bounded_value_capacity("
    require(digest(GEOMETRIC_HELPER) == GEOMETRIC_HELPER_SHA
            and runtime.count(header) == 1 and runtime.count(GEOMETRIC_HELPER) == 1
            and (runtime.startswith(GEOMETRIC_HELPER) or b"\n" + GEOMETRIC_HELPER in runtime),
            "different actual emitted checked/clamped geometric runtime helper")
    return data, {by_go[name]["rust"] for name in by_go} | {"src/main.rs", "src/go_memory.rs"}


def check_negatives(binary, proof, env, author, fixture, helpers):
    original = (fixture / "gather.go").read_text(encoding="utf-8")
    cases = [("default-ungranted", original, SOURCE_PINS["gather.go"], None,
              b"append needs the authenticated Go target heap-growth profile")]
    for name, (expected, edits) in NEGATIVES.items():
        text = original
        for old, new in edits:
            require(text.count(old) == 1, "different exact neutral negative source edit")
            text = text.replace(old, new, 1)
        require(digest(text.encode("utf-8")) == expected, "different pinned neutral negative corpus")
        cases.append((name, text, expected, PROFILE,
                      b"unproved checked bounded private value append (capacity/backing-observer-or-unbounded-counter)"))
    negatives = []
    for name, text, expected, profile, reason in cases:
        directory = proof / "negative" / name
        source = directory / "source"
        source.mkdir(parents=True, exist_ok=False)
        for filename in ("go.mod", "main.go"):
            (source / filename).write_bytes((fixture / filename).read_bytes())
        (source / "gather.go").write_bytes(text.encode("utf-8"))
        source_snapshot = {**SOURCE_PINS, "gather.go": expected}
        require(helpers["generated_snapshot"](source) == source_snapshot,
                "different physical negative checked-source variant")
        output = directory / "generated"
        command = [binary, "translate", "--backend", "typed-ir", "--source", source,
                   "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", output]
        if profile:
            command.extend(["--append-profile", profile])
        # Negative source is ordinary valid Go; enforce rejection in the actual
        # source proof, never from an unrelated parser/network/typecheck failure.
        # Do not build/run the negative original or any Rust process.
        result = author["run"]("translate", command, source, env, directory)
        require(result.returncode == 2 and result.stdout == b"" and reason in result.stderr
                and not output.exists() and not output.is_symlink()
                and helpers["generated_snapshot"](source) == source_snapshot,
                "negative case did not refuse at its exact proof boundary: " + name)
        negatives.append({"case": name, "profile": profile, "go_sha256": expected,
                          "exit": result.returncode, "stderr_sha256": digest(result.stderr),
                          "no_published_output": True})
    return negatives


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repository", type=Path, required=True)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    repository = args.repository.resolve(strict=True)
    binary = args.compiler.resolve(strict=True)
    proof = args.out.resolve(strict=False)
    require(repository.is_dir() and binary.is_file() and os.access(binary, os.X_OK)
            and not proof.exists() and not proof.is_symlink()
            and not proof.is_relative_to(repository),
            "require existing repository/compiler and fresh external evidence directory")
    fixture = repository / FIXTURE
    author_path = repository / "scripts/verify/verify-typed-ir.py"
    helper_path = repository / "scripts/verify/verify-typed-ir-manual.py"
    require(author_path.resolve(strict=True) == author_path and helper_path.resolve(strict=True) == helper_path
            and digest(author_path.read_bytes()) == AUTHOR_SHA
            and digest(helper_path.read_bytes()) == HELPERS_SHA,
            "immutable existing ordinary differential harness differs")
    binary_pin = digest(binary.read_bytes())
    runtime_source = repository / "internal/compiler/runtime/go_memory.rs"
    require(runtime_source.resolve(strict=True) == runtime_source and runtime_source.is_file(),
            "missing exact current compiler memory runtime source")
    runtime_pin = digest(runtime_source.read_bytes())
    require(runtime_pin == GEOMETRIC_RUNTIME_SHA, "different exact reviewed geometric runtime source")
    schedule = source_derived_geometric_schedule()
    author = runpy.run_path(str(author_path), run_name="bounded_private_append_author")
    helpers = runpy.run_path(str(helper_path), run_name="bounded_private_append_helpers")
    require(helpers["generated_snapshot"](fixture) == SOURCE_PINS
            and digest(EXPECTED) == EXPECTED_SHA, "different neutral original source/visible oracle")
    base_main = author["main"]
    globals_ = base_main.__globals__
    successful = globals_["successful"]
    translated = False
    generated = proof / "generated"
    selected = None
    linked_observations = {}
    final_receipt = None
    required_linked = set()
    native_env = None

    def explicit(label, command, directory, env, original_proof):
        nonlocal translated, selected, final_receipt, required_linked, native_env
        if label == "translate":
            expected = [binary, "translate", "--backend", "typed-ir", "--source", proof / "source",
                        "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", generated]
            require(not translated and [str(x) for x in command] == [str(x) for x in expected]
                    and directory == proof / "source" and original_proof == proof
                    and helpers["generated_snapshot"](directory) == SOURCE_PINS,
                    "different exact immutable ordinary author translation")
            # The previous author recognizes only the actual heap growth
            # profile. Leave its argument unset (ordinary Go, no oracle
            # gcflag) and add only the explicitly reviewed new compiler flag.
            native_env = env.copy()
            result = successful(label, [*command, "--append-profile", PROFILE],
                                directory, env, original_proof)
            selected = helpers["generated_snapshot"](generated)
            final_receipt, required_linked = classified_physical_receipt(directory, generated, helpers)
            require(digest((generated / "src/go_memory.rs").read_bytes()) == runtime_pin
                    and digest(runtime_source.read_bytes()) == runtime_pin,
                    "different exact actual compiler runtime source and generated linked bytes")
            translated = True
            return result
        if label in ("debug-build", "release-build"):
            mode = label.removesuffix("-build")
            require(translated and selected is not None and directory == generated
                    and original_proof == proof and mode not in linked_observations
                    and helpers["generated_snapshot"](generated) == selected
                    and author["shutil"].which("go", path=env["PATH"]) is None,
                    "different generated source before ordinary Go-free Cargo build")
            result = successful(label, command, directory, env, original_proof)
            require(helpers["generated_snapshot"](generated) == selected,
                    "actual Cargo changed emitted private bounded appendix source")
            exe = proof / "target" / mode / "go2rust-output"
            dep = exe.with_suffix(".d")
            linked, retained = helpers["exact_prerequisites"](
                dep.read_bytes(), dep, exe, generated, selected,
                globals_["bound_dependency_sources"], globals_["cargo_dependency_words"])
            require({generated / name for name in required_linked}.issubset(linked),
                    "actual generated private body/caller/runtime absent from Cargo dependencies")
            linked_observations[mode] = retained
            return result
        return successful(label, command, directory, env, original_proof)

    argv = sys.argv
    globals_["successful"] = explicit
    sys.argv = [str(author_path), "--binary", str(binary), "--source", str(fixture), "--package", ".",
                "--tests", "omit", "--evidence", str(proof)]
    try:
        base_main()
    finally:
        sys.argv = argv
        globals_["successful"] = successful
    require(translated and selected is not None and native_env is not None
            and set(linked_observations) == {"debug", "release"}
            and helpers["generated_snapshot"](generated) == selected
            and helpers["generated_snapshot"](fixture) == SOURCE_PINS
            and helpers["generated_snapshot"](proof / "source") == SOURCE_PINS
            and digest(binary.read_bytes()) == binary_pin and digest(author_path.read_bytes()) == AUTHOR_SHA
            and digest(helper_path.read_bytes()) == HELPERS_SHA
            and digest(runtime_source.read_bytes()) == runtime_pin,
            "different retained actual generated/input/author/Go-free build custody")
    result = helpers["checked_json"](proof / "RESULT.json")
    require(result["status"] == "PASS" and result["scope"] == "ordinary-command-differential"
            and all(type(result[name]) is int and result[name] == 0 for name in ("native", "debug", "release"))
            and result["append_profile"] is None and result["oracle_go_flags"] == []
            and result["file_counterparts"] == 2 and result["stdout_sha256"] == digest(b"")
            and result["stderr_sha256"] == EXPECTED_SHA,
            "actual ordinary differential proof missing or differs from frozen expected output")
    for name in ("native", "debug", "release"):
        stem = proof / (name + "-run")
        require(stem.with_suffix(".status").read_bytes() == b"0\n"
                and stem.with_suffix(".stdout").read_bytes() == b""
                and stem.with_suffix(".stderr").read_bytes() == EXPECTED,
                "actual " + name + " nil/len/copied-record/shared-callback oracle differs")
    negatives = check_negatives(binary, proof, native_env, globals_, fixture, helpers)
    require(helpers["generated_snapshot"](generated) == selected
            and helpers["generated_snapshot"](fixture) == SOURCE_PINS
            and digest(binary.read_bytes()) == binary_pin,
            "changed positive generated/source/compiler custody during negative checks")
    report = {
        "schema": "go2rust-private-bounded-value-append-independent-runtime/v1",
        "status": "PASS", "compiler_sha256": binary_pin, "profile": PROFILE,
        "author_sha256": AUTHOR_SHA, "helpers_sha256": HELPERS_SHA,
        "native_tool_profile": "ordinary Go without heap oracle gcflags",
        "exact_source_sha256": SOURCE_PINS, "expected_stderr_sha256": EXPECTED_SHA,
        "expected_stderr_bytes": len(EXPECTED), "native": 0, "debug": 0, "release": 0,
        "actual_physical_receipt": final_receipt, "actual_generated_sha256": selected,
        "actual_linked_prerequisites": linked_observations, "negative_compiler_only": negatives,
        "exact_generated_memory_runtime_sha256": runtime_pin,
        "exact_geometric_helper_sha256": GEOMETRIC_HELPER_SHA,
        "source_derived_geometric_growth_schedule": schedule,
        "growth_schedule_is_not_go_capacity_or_measured_performance": True,
        "observed": ["nil private empty result", "nonempty length", "sorted pure record values",
                     "two synchronous calls sharing the same backing after final growth"],
        "capacity_parity_claim": False, "growth_backing_parity_claim": False,
        "manual_resource_claim": False, "application_claim": False,
    }
    (proof / "PRIVATE-BOUNDED-APPEND-RESULT.json").write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
