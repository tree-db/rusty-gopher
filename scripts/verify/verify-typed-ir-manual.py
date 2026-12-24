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



def generated_snapshot(root):
    """Record the actual immutable generated crate before either Cargo build."""
    if root.resolve(strict=True) != root or not root.is_dir():
        raise RuntimeError("missing canonical generated crate")
    selected = {}
    for path in sorted(root.rglob("*")):
        if path.is_symlink() or path.resolve(strict=True) != path:
            raise RuntimeError("noncanonical generated crate member")
        if path.is_dir():
            continue
        if not path.is_file():
            raise RuntimeError("nonregular generated crate member")
        selected[path.relative_to(root).as_posix()] = digest(path)
    if not selected:
        raise RuntimeError("empty generated source snapshot")
    return selected


def exact_prerequisites(raw, dependency, executable, generated, selected,
                        parse_deps, dependency_words):
    # Use the immutable author's pinned Cargo parser and its exact word
    # decoder. Do not let normalization/deduplication hide a prerequisite:
    # independently bind EVERY reported token to the selected physical file.
    observed = parse_deps(raw, dependency, executable, generated)
    _, _, rhs = raw.decode("utf-8")[:-1].partition(": ")
    rows, paths = [], set()
    for word in dependency_words(rhs):
        path = Path(word)
        physical_path = path if path.is_absolute() else generated / path
        if (not physical_path.is_relative_to(generated)
                or physical_path.resolve(strict=True) != physical_path
                or physical_path.is_symlink() or not physical_path.is_file()
                or physical_path in paths):
            raise RuntimeError("noncanonical or duplicate actual Cargo prerequisite")
        relative = physical_path.relative_to(generated).as_posix()
        if relative not in selected or digest(physical_path) != selected[relative]:
            raise RuntimeError("actual Cargo prerequisite differs from generated source snapshot")
        paths.add(physical_path)
        rows.append({"token": word, "path": relative, "sha256": selected[relative]})
    if paths != observed:
        raise RuntimeError("different actual Cargo prerequisite census")
    return paths, {"dependency_sha256": hashlib.sha256(raw).hexdigest(), "files": rows}


def rust_tokens(text):
    """Lex generated Rust for identifier/path and delimiter proof, not semantics."""
    import re
    pos, n = 0, len(text)
    tokens = []
    raw_string = re.compile(r'(?:br|cr|r)(#*)"')
    identifier_token = re.compile(r"[A-Za-z_][A-Za-z0-9_]*")

    def quoted(start, quote):
        end = start + 1
        while end < n:
            if text[end] == "\\":
                end += 2
            elif text[end] == quote:
                return end + 1
            else:
                end += 1
        raise RuntimeError("unterminated generated Rust literal")

    while pos < n:
        if text[pos].isspace():
            pos += 1
            continue
        if text.startswith("//", pos):
            end = text.find("\n", pos + 2)
            pos = n if end == -1 else end + 1
            continue
        if text.startswith("/*", pos):
            depth = 1
            pos += 2
            while pos < n and depth:
                if text.startswith("/*", pos):
                    depth += 1
                    pos += 2
                elif text.startswith("*/", pos):
                    depth -= 1
                    pos += 2
                else:
                    pos += 1
            if depth:
                raise RuntimeError("unterminated generated Rust comment")
            continue
        raw = raw_string.match(text, pos)
        if raw is not None:
            closing = '"' + raw.group(1)
            end = text.find(closing, raw.end())
            if end == -1:
                raise RuntimeError("unterminated generated Rust raw string")
            pos = end + len(closing)
            tokens.append("<literal>")
            continue
        if text[pos] == '"':
            pos = quoted(pos, '"')
            tokens.append("<literal>")
            continue
        if text[pos] == "'" and (text.startswith("\\", pos + 1) or
                                  (pos + 2 < n and text[pos + 2] == "'")):
            # A quoted character, as opposed to a Rust lifetime or label.
            pos = quoted(pos, "'")
            tokens.append("<literal>")
            continue
        identifier = identifier_token.match(text, pos)
        if identifier is not None:
            tokens.append(identifier.group(0))
            pos = identifier.end()
            continue
        if text.startswith("::", pos):
            tokens.append("::")
            pos += 2
        else:
            tokens.append(text[pos])
            pos += 1
    return tokens


def exact_symbol_bridge(original, symbol, function, module):
    # The actual compiler's e.unqualified(id) uses s_<id>_<name>;
    # name(s) preserves ASCII identifier bytes with g_, otherwise
    # uses u_ plus lower-case UTF-8 hex. Bind the receipt's actual
    # symbol and original checked declaration to that emitted body.
    if not isinstance(function, str) or not function:
        raise RuntimeError("missing actual manual function name")
    raw_name = function.encode("utf-8")
    ascii_name = all(65 <= b <= 90 or 97 <= b <= 122 or
                     48 <= b <= 57 or b == 95 for b in raw_name)
    name = "s_" + str(symbol) + "_" + ("g_" + function if ascii_name
                                        else "u_" + raw_name.hex())
    tokens = rust_tokens(original.read_text(encoding="utf-8"))
    header = ["pub", "fn", name, "("]
    call = ["crate", "::", module, "::", "call", "("]
    depth, bodies = 0, []
    for pos, token in enumerate(tokens):
        if depth == 0 and tokens[pos:pos + len(header)] == header:
            # Find the real body delimiter, not braces in type syntax
            # or strings; generated formal types are balanced.
            cursor = pos + len(header)
            parens, brackets = 1, 0
            while cursor < len(tokens):
                item = tokens[cursor]
                if item == "(": parens += 1
                elif item == ")": parens -= 1
                elif item == "[": brackets += 1
                elif item == "]": brackets -= 1
                elif item == "{" and parens == brackets == 0:
                    break
                if parens < 0 or brackets < 0:
                    raise RuntimeError("invalid generated manual function signature")
                cursor += 1
            if cursor == len(tokens):
                raise RuntimeError("missing actual generated manual body")
            start = cursor + 1
            inner = 1
            cursor += 1
            while cursor < len(tokens) and inner:
                if tokens[cursor] == "{": inner += 1
                elif tokens[cursor] == "}": inner -= 1
                cursor += 1
            if inner:
                raise RuntimeError("unclosed actual generated manual body")
            bodies.append((start, cursor - 1))
        if token == "{": depth += 1
        elif token == "}": depth -= 1
        if depth < 0:
            raise RuntimeError("invalid generated Rust delimiter structure")
    if depth != 0 or len(bodies) != 1:
        raise RuntimeError("missing unique actual receipt symbol body")
    start, end = bodies[0]
    positions = [pos for pos in range(len(tokens))
                 if tokens[pos:pos + len(call)] == call]
    if len(positions) != 1 or not (start <= positions[0] and positions[0] + len(call) <= end):
        raise RuntimeError("manual bridge invocation is not in its actual receipt symbol body")
    return name


def positive_manual_receipt(proof, manifest_rel, original_sha, parse_deps,
                            dependency_words, selected_sources, build_prerequisites):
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
                or manual_source.read_bytes() != rust_input.read_bytes()):
            raise RuntimeError("manual source/wrapper or original typed bridge differs")
        rust_symbol = exact_symbol_bridge(original, row["symbol"], spec["function"], module)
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
                            "wrapper_sha256": digest(wrapper), "original_rust": row["original_rust"],
                            "rust_symbol": rust_symbol})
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
    if generated_snapshot(generated) != selected_sources:
        raise RuntimeError("retained generated crate differs from selected source snapshot")
    if set(build_prerequisites) != {"debug", "release"}:
        raise RuntimeError("missing actual manual Cargo build prerequisites")
    for mode in ("debug", "release"):
        target = proof / "target" / mode / "go2rust-output"
        observed, retained = exact_prerequisites(
            (proof / (mode + "-sources.d")).read_bytes(),
            target.with_suffix(".d"), target, generated, selected_sources,
            parse_deps, dependency_words)
        if retained != build_prerequisites[mode]:
            raise RuntimeError(mode + ": archived Cargo prerequisites differ from actual build")
        if not linked.issubset(observed):
            raise RuntimeError(mode + ": actual manual source/wrapper/counterpart not linked")
    data = {"schema": "go2rust-manual-adapters/positive-replay-v1",
            "status": "PASS", "manifest_sha256": original_sha,
            "manual_bodies": len(rows), "generated_concrete_instances": receipt["generated_concrete_instances"],
            "linked_paths": sorted(path.relative_to(generated).as_posix() for path in linked),
            "adapters": observation, "build_prerequisites": build_prerequisites}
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
    selected_sources = None
    build_prerequisites = {}
    parse_deps = globals_["bound_dependency_sources"]
    dependency_words = globals_["cargo_dependency_words"]

    def explicit_translate(label, command, directory, env, original_proof):
        nonlocal translated, selected_sources
        if label in ("debug-build", "release-build"):
            mode = label.removesuffix("-build")
            generated = proof / "generated"
            if (not translated or selected_sources is None or
                    directory != generated or original_proof != proof or
                    mode in build_prerequisites or
                    generated_snapshot(generated) != selected_sources):
                raise RuntimeError("different actual generated source before manual Cargo build")
            result = successful(label, command, directory, env, original_proof)
            if generated_snapshot(generated) != selected_sources:
                raise RuntimeError("actual manual Cargo build changed selected generated source")
            target = proof / "target" / mode / "go2rust-output"
            dep = target.with_suffix(".d")
            if dep.resolve(strict=True) != dep or not dep.is_file():
                raise RuntimeError("missing canonical actual manual Cargo dependency receipt")
            _, build_prerequisites[mode] = exact_prerequisites(
                dep.read_bytes(), dep, target, generated, selected_sources,
                parse_deps, dependency_words)
            return result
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
        result = successful(label, [*command, "--manual-adapters", actual],
                            directory, env, original_proof)
        selected_sources = generated_snapshot(generated)
        translated = True
        return result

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
    positive_manual_receipt(proof, manifest_rel, original_sha, parse_deps,
                            dependency_words, selected_sources, build_prerequisites)


if __name__ == "__main__":
    main()
