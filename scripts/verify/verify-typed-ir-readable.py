#!/usr/bin/env python3
"""Generic typed-IR differential replay for an ordinary command module (#802).

The source directory and package selector are parameters, not compiler
admission keys. Each successful run compares real process outputs and
exit codes, and records the physical generated sources.
"""
import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import stat
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(label, args, directory, env, proof, timeout=180):
    p = subprocess.run([str(x) for x in args], cwd=directory, env=env,
                       stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=timeout, check=False)
    (proof / (label + ".stdout")).write_bytes(p.stdout)
    (proof / (label + ".stderr")).write_bytes(p.stderr)
    (proof / (label + ".status")).write_text(str(p.returncode) + "\n")
    return p


def successful(label, args, directory, env, proof):
    result = run(label, args, directory, env, proof)
    if result.returncode != 0:
        raise RuntimeError(f"{label}: exit {result.returncode}; see captured stderr")
    return result


def native_test_package(raw, directory, source):
    # go list -test has consecutive JSON objects, not a JSON array. Bind the
    # actual original TestGoFiles/XTestGoFiles to the real ForTest variants,
    # then use the documented compiler logical path (drop only the exact
    # matching " [parent.test]" suffix). No guessed external package name
    # may replace the actual Go package graph.
    data = raw.decode("utf-8", "strict")
    decoder = json.JSONDecoder()
    rows, at = [], 0
    while at < len(data):
        while at < len(data) and data[at].isspace():
            at += 1
        if at == len(data):
            break
        row, at = decoder.raw_decode(data, at)
        if not isinstance(row, dict):
            raise RuntimeError("invalid native go list test package row")
        rows.append(row)
    def same_dir(row):
        path = row.get("Dir")
        return isinstance(path, str) and Path(path).resolve() == directory
    originals = [row for row in rows if not row.get("ForTest") and same_dir(row)
                 and (row.get("TestGoFiles") or row.get("XTestGoFiles"))]
    if len(originals) != 1:
        raise RuntimeError("native go list did not bind one actual original test package")
    original = originals[0]
    package = original.get("ImportPath")
    if not isinstance(package, str) or not package:
        raise RuntimeError("missing actual native original package identity")
    variants = [row for row in rows if row.get("ForTest") == package and same_dir(row)]
    suffix = " [" + package + ".test]"
    files = {}
    for field in ("TestGoFiles", "XTestGoFiles"):
        names = original.get(field, [])
        if not isinstance(names, list):
            raise RuntimeError("invalid actual Go test file roster")
        for name in names:
            if (not isinstance(name, str) or not name.endswith("_test.go")
                    or Path(name).name != name or name in ("", ".", "..")):
                raise RuntimeError("invalid actual Go test source file name")
            physical = directory / name
            if (physical.resolve(strict=True) != physical or not physical.is_file()
                    or not physical.is_relative_to(source)):
                raise RuntimeError("actual Go test source file is not a physical selected leaf")
            owners = [row.get("ImportPath") for row in variants if name in (row.get("GoFiles") or [])]
            if len(owners) != 1 or not isinstance(owners[0], str) or not owners[0].endswith(suffix):
                raise RuntimeError("missing actual same/external Go test variant source owner")
            metadata_owner = owners[0]
            logical = metadata_owner[:-len(suffix)]
            want = package if field == "TestGoFiles" else package + "_test"
            if logical != want:
                raise RuntimeError("actual Go test variant logical package identity mismatch")
            rel = physical.relative_to(source).as_posix()
            if rel in files:
                raise RuntimeError("duplicate actual Go test file in native package inventory")
            files[rel] = {"package": logical, "metadata_package": metadata_owner, "role": field}
    if not files:
        raise RuntimeError("native package has no actual selected test files")
    return {"package": package, "files": files}


def native_test_events(raw, package):
    # go test -json -run '^Test' is the actual Go executable inventory.
    # Compare run order and terminal events, not harness timing or log text.
    # Repeated root names in distinct same/external source packages can be
    # legal; only simultaneous duplicate names are invalid in this sequential
    # scope. Each occurrence must have one run and one terminal event.
    active = set()
    runs, completions, roots, package_terminal, timeline = [], [], [], [], []
    starts = 0
    for line in raw.split(b"\n"):
        if not line.strip():
            continue
        row = json.loads(line)
        if not isinstance(row, dict) or not isinstance(row.get("Action"), str):
            raise RuntimeError("invalid native Go test JSON event")
        action, test = row["Action"], row.get("Test")
        if test is None:
            if action in ("start", "pass", "fail", "skip"):
                if row.get("Package") != package:
                    raise RuntimeError("native package event belongs to another package")
                if action == "start":
                    starts += 1
                else:
                    package_terminal.append(action)
            continue
        if not isinstance(test, str) or not test or row.get("Package") != package:
            raise RuntimeError("native test event identity differs from selected actual package")
        if action == "run":
            if test in active:
                raise RuntimeError("duplicate simultaneous native Test event")
            active.add(test)
            runs.append(test)
            timeline.append([test, "run"])
            if "/" not in test:
                roots.append(test)
        elif action in ("pass", "fail", "skip"):
            if test not in active:
                raise RuntimeError("native Test terminal event without actual run")
            active.remove(test)
            completions.append([test, action])
            timeline.append([test, action])
        elif action in ("pause", "cont"):
            raise RuntimeError("native parallel Test scheduling is outside this sequential scope")
        elif action != "output":
            raise RuntimeError("unexpected native Test event: " + action)
    if (starts != 1 or package_terminal != ["pass"] or active or not roots
            or len(runs) != len(completions)):
        raise RuntimeError("native Go package/root execution did not complete exactly")
    return {"runs": runs, "completions": completions, "roots": roots, "timeline": timeline}


def original_test_harness(generated):
    import tomllib
    with (generated / "Cargo.toml").open("rb") as fp:
        config = tomllib.load(fp)
    rows = [t for t in config.get("test", []) if t.get("name") == "original_go"]
    if (len(rows) != 1 or rows[0].get("harness") is not False
            or not isinstance(rows[0].get("path"), str)):
        raise RuntimeError("missing explicit sequential original Go test target")
    relative = Path(rows[0]["path"])
    if relative.is_absolute() or ".." in relative.parts:
        raise RuntimeError("invalid generated original test harness path")
    path = generated / relative
    real = path.resolve(strict=True)
    if real != path or not real.is_relative_to(generated) or not real.is_file():
        raise RuntimeError("missing physical sequential original Go test harness")
    return real


def test_executable(raw, target, mode, harness):
    candidates, finished = [], []
    for line in raw.split(b"\n"):
        if not line.strip():
            continue
        event = json.loads(line)
        if event.get("reason") == "build-finished":
            finished.append(event.get("success"))
        info = event.get("target", {})
        if (event.get("reason") == "compiler-artifact"
                and info.get("name") == "original_go"
                and "test" in info.get("kind", [])
                and event.get("executable")):
            source = Path(info.get("src_path", ""))
            if not source.is_absolute() or source.resolve(strict=True) != harness:
                raise RuntimeError("Cargo artifact is not the actual generated sequential test harness")
            candidates.append(Path(event["executable"]))
    if len(candidates) != 1 or finished != [True]:
        raise RuntimeError("Cargo did not finish one actual original Go test executable")
    path = candidates[0]
    expected_parent = target / mode / "deps"
    if (not path.is_absolute() or path.resolve(strict=True) != path
            or path.parent != expected_parent or not path.is_file()
            or not os.access(path, os.X_OK)):
        raise RuntimeError("invalid actual profile-specific original test executable")
    return path


def ordinary_executable(raw, target, mode, generated):
    # Cargo's executable .d identifies input files, not the actual bin
    # crate root. Bind the fresh executable to the inspected root via
    # Cargo's independently emitted compiler-artifact message.
    main = generated / "src/main.rs"
    if main.is_symlink() or not main.is_file() or main.resolve(strict=True) != main:
        raise RuntimeError("missing physical inspected ordinary Rust crate root")
    candidates, finished = [], []
    def unique_object(pairs):
        result = {}
        for key, value in pairs:
            if key in result:
                raise RuntimeError("duplicate Cargo JSON artifact field")
            result[key] = value
        return result
    for line in raw.split(b"\n"):
        if not line.strip():
            continue
        event = json.loads(line, object_pairs_hook=unique_object)
        if not isinstance(event, dict):
            raise RuntimeError("invalid ordinary Cargo JSON message")
        if event.get("reason") == "build-finished":
            finished.append(event.get("success"))
        if event.get("reason") != "compiler-artifact" or event.get("executable") is None:
            continue
        info, executable = event.get("target"), event.get("executable")
        if (not isinstance(info, dict) or info.get("name") != "go2rust-output"
                or info.get("kind") != ["bin"] or info.get("crate_types") != ["bin"]
                or not isinstance(executable, str) or not executable
                or event.get("fresh") is not False
                or not isinstance(info.get("src_path"), str)):
            raise RuntimeError("unexpected actual ordinary Cargo executable artifact")
        source = Path(info["src_path"])
        if not source.is_absolute() or source != main or source.resolve(strict=True) != main:
            raise RuntimeError("Cargo did not compile the inspected ordinary Rust crate root")
        candidates.append(Path(executable))
    if len(candidates) != 1 or len(finished) != 1 or finished[0] is not True:
        raise RuntimeError("Cargo did not finish one actual ordinary executable")
    path = candidates[0]
    expected = target / mode / "go2rust-output"
    if (not path.is_absolute() or path != expected or path.is_symlink()
            or not path.is_file() or path.resolve(strict=True) != path
            or not os.access(path, os.X_OK)):
        raise RuntimeError("invalid actual profile-specific ordinary Cargo executable")
    return path


def direct_rustc_test_sources(raw, dependency, executable, directory):
    # rustc 1.93.1 compiler/rustc_interface/src/passes.rs:
    # escape_dep_filename escapes spaces only (556-560), but each output
    # target is path.display() with no Make escaping (708-726). The fake
    # input targets are NOT link evidence. This is the direct rustc .d
    # adjacent to a Cargo test artifact, not Cargo's root .d dialect.
    if (dependency.resolve(strict=True) != dependency or not dependency.is_file()
            or dependency.is_symlink()):
        raise RuntimeError("missing physical direct rustc test dependency file")
    targets = {dependency, executable}
    if any(": " in str(t) or any(c in str(t) for c in "\r\n\0\t") for t in targets):
        raise RuntimeError("ambiguous direct rustc dep-info target path")
    def lexical_path(word):
        p = Path(word)
        return Path(os.path.abspath(directory / p if not p.is_absolute() else p))
    def prerequisites(text):
        words, word, i = [], [], 0
        while i < len(text):
            ch = text[i]
            if ch == "\\" and i + 1 < len(text) and text[i + 1] == " ":
                word.append(" ")
                i += 2
                continue
            if ch == " ":
                if not word:
                    raise RuntimeError("empty direct rustc prerequisite")
                words.append("".join(word))
                word = []
            elif ch in "\r\n\0\t":
                raise RuntimeError("ambiguous direct rustc prerequisite")
            else:
                word.append(ch)
            i += 1
        if not word:
            raise RuntimeError("empty direct rustc prerequisite rule")
        words.append("".join(word))
        if " ".join(w.replace(" ", "\\ ") for w in words) != text:
            raise RuntimeError("noncanonical direct rustc prerequisite dialect")
        linked = set()
        for w in words:
            lexical = lexical_path(w)
            real = lexical.resolve(strict=True)
            if real != lexical or not real.is_relative_to(directory) or not real.is_file():
                raise RuntimeError("direct rustc test dependency is not an actual generated file")
            linked.add(real)
        return linked
    rules = {}
    for line in raw.decode("utf-8", "strict").split("\n"):
        if not line or line.startswith("#"):
            continue
        lhs, sep, rhs = line.partition(": ")
        if not sep:
            continue
        target = lexical_path(lhs)
        if target not in targets:
            continue
        if target in rules:
            raise RuntimeError("multiple direct rustc rules for one actual output")
        rules[target] = prerequisites(rhs)
    # Require the rule for the actual linked test executable. Matching only
    # the dep-info name, another artifact, or a union of fake rules is not
    # sufficient. When a dep-info target is present it must agree exactly.
    sources = rules.get(executable)
    if not sources or (dependency in rules and rules[dependency] != sources):
        raise RuntimeError("missing or inconsistent actual executable rustc dependency rule")
    return sources


def cargo_dependency_words(text):
    """Cargo 1.93.1 output_depinfo escapes ASCII spaces, and only spaces."""
    words, current = [], []
    pos = 0
    while pos < len(text):
        ch = text[pos]
        pos += 1
        if ch == "\\" and pos < len(text) and text[pos] == " ":
            current.append(" ")
            pos += 1
        elif ch == " ":
            if current:
                words.append("".join(current))
                current = []
        else:
            current.append(ch)
    if current:
        words.append("".join(current))
    return words


def bound_dependency_sources(raw, dependency, executable, directory):
    # Cargo's root executable .d file is one actual rule. Its pinned
    # writer escapes ASCII spaces only. Preserve all other path bytes;
    # do not interpret comments, variables or general Make escaping.
    text = raw.decode("utf-8")
    if not text.endswith("\n"):
        raise RuntimeError("Cargo dependency receipt lacks its complete rule")
    line = text[:-1]
    if any(ch in line for ch in ("\n", "\r", "\t", "\0")):
        raise RuntimeError("unsupported path spelling in Cargo dependency receipt")
    lhs, sep, rhs = line.partition(": ")
    def lexical(word):
        path = Path(word)
        return Path(os.path.normpath(path if path.is_absolute() else directory / path))
    targets = cargo_dependency_words(lhs)
    if not sep or len(targets) != 1 or lexical(targets[0]) != lexical(executable):
        raise RuntimeError("Cargo dependency receipt lacks exact executable target")
    result = {lexical(word) for word in cargo_dependency_words(rhs)}
    if not result:
        raise RuntimeError("Cargo executable dependency rule has no prerequisites")
    return result


def exact_test_roots(raw, files, count, native, native_meta):
    obj = json.loads(raw)
    roots = obj.get("roots")
    if not isinstance(roots, list) or not roots or len(roots) != count:
        raise RuntimeError("missing original typed Test root receipt")
    by_source = {row["go"]: row for row in files}
    observed_files = {row["go"]: row["package"] for row in files if row["role"] == "test"}
    wanted_files = {path: row["package"] for path, row in native_meta["files"].items()}
    if observed_files != wanted_files:
        raise RuntimeError("Rust test-role source/owner inventory differs from actual Go same/external variants")
    symbols, names = set(), []
    for row in roots:
        if not isinstance(row, dict):
            raise RuntimeError("invalid typed Test root row")
        symbol, name, source, package = (row.get(k) for k in ("symbol", "name", "go", "package"))
        if (type(symbol) is not int or symbol <= 0 or symbol in symbols
                or not isinstance(name, str) or not name.startswith("Test") or "/" in name
                or not isinstance(source, str) or not source.endswith("_test.go")
                or not isinstance(package, str) or not package):
            raise RuntimeError("invalid actual typed original Test identity")
        file = by_source.get(source)
        if not file or file.get("role") != "test" or file.get("package") != package:
            raise RuntimeError("typed Test root lacks its same-owner physical _test.go counterpart")
        symbols.add(symbol)
        names.append(name)
    if names != native["roots"]:
        raise RuntimeError("typed original Test root order/census differs from actual Go root runs")
    return roots


def rust_test_events(path, roots):
    # The native harness is sequential. Receipts are actual root invocation
    # reports, not stdout-like sentinel text. Refuse missing/extra roots,
    # incomplete children and malformed fields before comparing outcomes.
    limit = 16 * 1024 * 1024
    if path.is_symlink() or path.resolve(strict=True) != path or not path.is_file():
        raise RuntimeError("missing physical original Rust Test receipt")
    with path.open("rb") as fp:
        raw = fp.read(limit + 1)
    if len(raw) > limit:
        raise RuntimeError("original Test receipt exceeds fixed proof bound")
    def unique_object(pairs):
        result = {}
        for k, v in pairs:
            if k in result:
                raise RuntimeError("duplicate field in original Test receipt")
            result[k] = v
        return result
    result = json.loads(raw, object_pairs_hook=unique_object)
    if (not isinstance(result, dict) or set(result) != {"schema", "roots", "events"}
            or result["schema"] != "go2rust-generic-tests/v1"
            or not isinstance(result["roots"], list) or len(result["roots"]) != len(roots)
            or not isinstance(result["events"], list)):
        raise RuntimeError("missing exact original Rust Test root receipt")
    def hex_bytes(value):
        if not isinstance(value, str) or not re.fullmatch(r"(?:[0-9a-f]{2})*", value):
            raise RuntimeError("noncanonical original Test receipt byte field")
        return bytes.fromhex(value)
    def text(value):
        return hex_bytes(value).decode("utf-8", "strict")
    def status(report):
        if (not isinstance(report, dict)
                or set(report) != {"name_hex", "failed", "skipped", "finished", "logs", "children"}
                or any(type(report[k]) is not bool for k in ("failed", "skipped", "finished"))
                or not report["finished"]
                or not isinstance(report["logs"], list) or not isinstance(report["children"], list)):
            raise RuntimeError("invalid or incomplete original Rust Test report")
        for log in report["logs"]:
            if (not isinstance(log, dict) or set(log) != {"symbol", "file", "offset", "text_hex"}
                    or any(type(log[k]) is not int or log[k] < 0 for k in ("symbol", "file", "offset"))):
                raise RuntimeError("invalid actual original Test log record")
            hex_bytes(log["text_hex"])
        return "fail" if report["failed"] else "skip" if report["skipped"] else "pass"
    runs, completions, root_names = [], [], []
    for row, expected in zip(result["roots"], roots):
        if (not isinstance(row, dict) or set(row) != {"symbol", "declared_name_hex", "package_hex", "source_hex", "report"}
                or type(row["symbol"]) is not int or row["symbol"] != expected["symbol"]
                or text(row["declared_name_hex"]) != expected["name"]
                or text(row["package_hex"]) != expected["package"]
                or text(row["source_hex"]) != expected["go"]):
            raise RuntimeError("Rust Test root receipt does not bind actual original root")
        report = row["report"]
        if not isinstance(report, dict):
            raise RuntimeError("missing actual Rust Test root report")
        actual_name = text(report.get("name_hex"))
        if not actual_name:
            raise RuntimeError("empty actual Rust Test root name")
        root_names.append(actual_name)
        seen = set()
        stack = [("visit", report, None)]
        while stack:
            task, node, parent = stack.pop()
            if task == "finish":
                completions.append(node)
                continue
            outcome = status(node)
            name = text(node["name_hex"])
            if (not name or name in seen or (parent is not None and not name.startswith(parent + "/"))):
                raise RuntimeError("invalid actual Rust Test child identity")
            seen.add(name)
            runs.append(name)
            stack.append(("finish", [name, outcome], None))
            for child in reversed(node["children"]):
                if not isinstance(child, dict) or child.get("failed") is True and not node["failed"]:
                    raise RuntimeError("actual failed subtest did not propagate to its parent")
                stack.append(("visit", child, name))
    # The retained tree binds actual parent/child identities and final
    # states, but tree traversal alone is not a scheduling observation.
    # Consume the shared Suite's real enter/finish ledger and require that
    # it contains exactly the same reported identities and statuses.
    actual_runs, actual_completions, actual_roots, timeline = [], [], [], []
    active = set()
    for event in result["events"]:
        if (not isinstance(event, dict) or set(event) != {"name_hex", "action"}
                or event["action"] not in ("run", "pass", "skip", "fail")):
            raise RuntimeError("invalid chronological Rust Test event")
        name = text(event["name_hex"])
        action = event["action"]
        if not name:
            raise RuntimeError("empty chronological Rust Test identity")
        if action == "run":
            if name in active:
                raise RuntimeError("duplicate simultaneous Rust Test run")
            active.add(name)
            actual_runs.append(name)
            if "/" not in name:
                actual_roots.append(name)
        else:
            if name not in active:
                raise RuntimeError("Rust Test terminal event without actual run")
            active.remove(name)
            actual_completions.append([name, action])
        timeline.append([name, action])
    if (active or actual_roots != root_names
            or sorted(actual_runs) != sorted(runs)
            or sorted(actual_completions) != sorted(completions)):
        raise RuntimeError("actual Rust Test event ledger differs from the structural root reports")
    return {"runs": actual_runs, "completions": actual_completions,
            "roots": actual_roots, "timeline": timeline}


def physical_source_manifest(root):
    """One ordinary local module, regular files only, no VCS internals."""
    manifest = {}
    def walk_error(error):
        raise error
    for directory, subdirs, files in os.walk(root, topdown=True, followlinks=False,
                                             onerror=walk_error):
        subdirs[:] = sorted(name for name in subdirs if name != ".git")
        for name in subdirs:
            item = Path(directory) / name
            if item.is_symlink() or not stat.S_ISDIR(item.lstat().st_mode):
                raise RuntimeError("noncanonical directory in ordinary source snapshot")
        for name in sorted(files):
            if name == ".git":
                continue
            item = Path(directory) / name
            info = item.lstat()
            if not stat.S_ISREG(info.st_mode):
                raise RuntimeError("nonregular file in ordinary source snapshot")
            relative = item.relative_to(root).as_posix()
            manifest[relative] = {"sha256": sha(item), "bytes": info.st_size}
    return manifest


def snapshot_source(original, proof):
    if proof.is_relative_to(original):
        raise RuntimeError("evidence directory must be outside the selected source module")
    expected = physical_source_manifest(original)
    snapshot = proof / "source"
    snapshot.mkdir()
    for relative in sorted(expected):
        from_path = original / relative
        to_path = snapshot / relative
        to_path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(from_path, to_path)
        # Retain ordinary executable mode where applicable while excluding
        # unrelated owner/group permissions from the copied source.
        to_path.chmod(0o755 if from_path.stat().st_mode & 0o111 else 0o644)
    if physical_source_manifest(snapshot) != expected or physical_source_manifest(original) != expected:
        raise RuntimeError("local source changed while taking the physical replay snapshot")
    (proof / "SOURCE-SNAPSHOT.json").write_text(json.dumps(expected, indent=2, sort_keys=True) + "\n")
    return snapshot, expected


def require_source_snapshot(source, expected):
    if physical_source_manifest(source) != expected:
        raise RuntimeError("physical module snapshot changed during replay")


def readable_rust_path_literal(text):
    escaped = []
    for ch in text:
        if ch in ('\\', '"'):
            escaped.append('\\' + ch)
        elif ch == '\n':
            escaped.append('\\n')
        elif ch == '\r':
            escaped.append('\\r')
        elif ch == '\t':
            escaped.append('\\t')
        elif ord(ch) < 32 or ord(ch) == 127:
            escaped.append("\\u{" + format(ord(ch), "x") + "}")
        else:
            escaped.append(ch)
    return '"' + "".join(escaped) + '"'


def readable_top_level_rust_tokens(raw):
    """Scan only the Rust token structure needed for emitted module items.

    Comments (including nested block comments), normal/byte/C/raw strings,
    character literals and all nested delimiter groups are opaque to the
    top-level matcher. No source text is executed or interpreted.
    """
    source = raw.decode("utf-8", "strict")
    stack = [("", [])]
    at = 0
    while at < len(source):
        ch = source[at]
        if ch.isspace():
            at += 1
            continue
        if source.startswith("//", at):
            end = source.find("\n", at + 2)
            at = len(source) if end < 0 else end + 1
            continue
        if source.startswith("/*", at):
            depth = 1
            at += 2
            while depth and at < len(source):
                if source.startswith("/*", at):
                    depth += 1
                    at += 2
                elif source.startswith("*/", at):
                    depth -= 1
                    at += 2
                else:
                    at += 1
            if depth:
                raise RuntimeError("unterminated Rust block comment")
            continue
        start = at
        raw_start = re.match(r'(?:br|cr|r)(#*)"', source[at:])
        quoted = re.match(r'(?:b|c)?"', source[at:])
        char = re.match(r"(?:b)?'(?:[^'\\\n\r]|\\(?:u\{[0-9a-fA-F_]+\}|x[0-9a-fA-F]{2}|[^\n\r]))'", source[at:])
        if raw_start:
            stop = '"' + raw_start.group(1)
            end = source.find(stop, at + raw_start.end())
            if end < 0:
                raise RuntimeError("unterminated Rust raw string")
            at = end + len(stop)
        elif quoted:
            at += quoted.end()
            while at < len(source) and source[at] != '"':
                at += 2 if source[at] == '\\' else 1
            if at >= len(source):
                raise RuntimeError("unterminated Rust string")
            at += 1
        elif char:
            at += char.end()
        elif ch in "([{":
            stack.append((ch, []))
            at += 1
            continue
        elif ch in ")]}":
            if len(stack) == 1 or stack[-1][0] != {")": "(", "]": "[", "}": "{"}[ch]:
                raise RuntimeError("unbalanced Rust token groups")
            opening, items = stack.pop()
            stack[-1][1].append((opening, tuple(items)) if opening == "[" else (opening,))
            at += 1
            continue
        else:
            ident = re.match(r'(?:r#)?[^\W\d]\w*', source[at:])
            at += ident.end() if ident else 1
        stack[-1][1].append(source[start:at])
    if len(stack) != 1:
        raise RuntimeError("unterminated Rust token group")
    return stack[0][1]


def readable_module_declarations(raw):
    """Collect the complete top-level module declaration roster.

    Track the complete outer attribute list on each declaration, including
    rejected declarations of the same alias. A flat dependency set cannot
    prove which module alias loads a file. Rust tokens within comments,
    literals, inner attributes or nested groups are already opaque.
    """
    tokens = readable_top_level_rust_tokens(raw)
    declarations = {}
    for index, token in enumerate(tokens):
        if token != "mod" or index + 2 >= len(tokens):
            continue
        spelling, ending = tokens[index + 1:index + 3]
        if (not isinstance(spelling, str)
                or not re.fullmatch(r"(?:r#)?[A-Za-z_][A-Za-z_0-9]*", spelling)
                or ending not in (";", ("{",))):
            continue
        # A raw identifier names the same alias as its plain counterpart,
        # but the compiler emits only plain identifiers. Any alternate
        # spelling or inline/restricted declaration still counts against
        # the alias's uniqueness.
        name = spelling.removeprefix("r#")
        first = index
        visibility = "private"
        if first and tokens[first - 1] == "pub":
            first -= 1
            visibility = "public"
        elif first >= 2 and tokens[first - 2:first] == ["pub", ("(",)]:
            first -= 2
            visibility = "restricted"
        outer = []
        while (first >= 2 and tokens[first - 2] == "#"
               and isinstance(tokens[first - 1], tuple)
               and tokens[first - 1][0] == "["):
            outer.insert(0, tokens[first - 1])
            first -= 2
        declarations.setdefault(name, []).append(
            (spelling, visibility, outer, ending))
    return declarations


def readable_module_items(raw, *, public, path=None):
    declarations = readable_module_declarations(raw)
    expected_visibility = "public" if public else "private"
    expected_outer = [] if path is None else [
        ("[", ("path", "=", readable_rust_path_literal(path)))]
    if path is not None:
        # The same physical source may appear once in a flat .d set even
        # when multiple module aliases target it. Count all declarations
        # with the exact generated path attribute, including declarations
        # with other visibility or additional outer attributes.
        targets = [name for name, rows in declarations.items()
                   for _, _, outer, _ in rows if expected_outer[0] in outer]
        if len(targets) != 1:
            return []
    return [name for name, rows in declarations.items()
            if rows == [(name, expected_visibility, expected_outer, ";")]]


def require_readable_wrapper_module_bijection(raw, expected):
    # Generated package wrappers contain only the planned out-of-line
    # source modules and their reexports. Authenticate the complete
    # module declaration roster, not just each requested spelling.
    # Require the one canonical relative target per alias; even an
    # alternative spelling resolving to the same file is an extra
    # declaration, and cannot hide in a flat linked dependency set.
    declarations = readable_module_declarations(raw)
    canonical = {}
    targets = set()
    for alias, relative in expected.items():
        normalized = os.path.normpath(relative)
        if (normalized != relative or not relative.startswith("go/")
                or normalized in targets or os.path.isabs(relative)):
            raise RuntimeError("duplicate or noncanonical readable wrapper target")
        targets.add(normalized)
        canonical[alias] = [(alias, "private",
                            [("[", ("path", "=", readable_rust_path_literal(normalized)))], ";")]
    if declarations != canonical:
        raise RuntimeError("readable wrapper module declarations disagree with actual canonical counterpart bijection")


def verify_readable_layout(generated, manifest):
    # The requested flag is not evidence. Authenticate the actual emitted
    # layout and its complete file mapping against the independently checked
    # canonical source manifest used by rustc linkage verification.
    path = generated / "go2rust-rust-layout.json"
    if path.is_symlink() or not path.is_file():
        raise RuntimeError("missing actual readable layout receipt")
    raw = path.read_bytes()
    data = json.loads(raw)
    if data.get("schema") != "go2rust-rust-layout/v1" or data.get("layout") != "readable":
        raise RuntimeError("invalid actual readable layout receipt")
    expected = {row["go"]: (row["rust"], row["package"]) for row in manifest["files"]}
    root = (generated / "src/main.rs").read_bytes()
    packages = {}
    modules = set()
    for row in data["packages"]:
        package, module = row["go_package"], row["rust_module"]
        if (not package or not re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*", module)
                or package in packages or module in modules):
            raise RuntimeError("duplicate or invalid readable package module")
        wrapper = generated / ("src/" + module + ".rs")
        if (wrapper.is_symlink() or not wrapper.is_file()
                or readable_module_items(root, public=True).count(module) != 1):
            raise RuntimeError("missing actual readable root/wrapper module")
        packages[package] = module
        modules.add(module)
    actual = {}
    leaves = set()
    wrapper_modules = {module: {} for module in modules}
    for row in data["files"]:
        go, rust, package = row["go"], row["rust"], row["go_package"]
        module = row["rust_module"]
        parts = module.split("::")
        if (go in actual or module in leaves or len(parts) != 2 or not parts[1]
                or package not in packages or parts[0] != packages[package]
                or not re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*", parts[1])
                or not rust.startswith("src/go/")):
            raise RuntimeError("duplicate or invalid actual readable file module")
        wrapper = generated / ("src/" + parts[0] + ".rs")
        counterpart = generated / rust
        if (not counterpart.resolve().is_relative_to(generated.resolve()) or counterpart.is_symlink()
                or not counterpart.is_file()):
            raise RuntimeError("missing actual readable wrapper/counterpart mapping")
        wrapper_modules[parts[0]][parts[1]] = rust.removeprefix("src/")
        actual[go] = (rust, package)
        leaves.add(module)
    for module, mapping in wrapper_modules.items():
        wrapper = generated / ("src/" + module + ".rs")
        require_readable_wrapper_module_bijection(wrapper.read_bytes(), mapping)
    if actual != expected or set(packages) != {package for _, package in expected.values()}:
        raise RuntimeError("readable layout contradicts canonical linked file mapping")
    return {"layout": data["layout"], "sha256": hashlib.sha256(raw).hexdigest(), "files": len(actual),
            "wrapper_paths": sorted("src/" + module + ".rs" for module in modules)}


def require_readable_linked_wrappers(generated, verified_layout, linked):
    # Require actual executable dependency evidence for the authenticated
    # emitted root and all package wrappers, not only the counterparts.
    for relative in ["src/main.rs", *verified_layout["wrapper_paths"]]:
        if Path(os.path.normpath(generated / relative)) not in linked:
            raise RuntimeError(f"actual readable root/wrapper not linked: {relative}")


def selected_production_sources(raw, source, package_directory):
    """Independently pin the native-selected local production file roster."""
    data = raw.decode("utf-8", "strict")
    decoder = json.JSONDecoder()
    rows, at = [], 0
    while at < len(data):
        while at < len(data) and data[at].isspace():
            at += 1
        if at == len(data):
            break
        row, at = decoder.raw_decode(data, at)
        if not isinstance(row, dict):
            raise RuntimeError("invalid native production go list row")
        rows.append(row)
    selected, packages, root_count = {}, set(), 0
    for row in rows:
        if row.get("Error") or row.get("DepsErrors") or row.get("Incomplete"):
            raise RuntimeError("incomplete native production package inventory")
        if row.get("Standard") is True:
            continue
        directory, package = row.get("Dir"), row.get("ImportPath")
        if not isinstance(directory, str) or not isinstance(package, str) or not package or package in packages:
            raise RuntimeError("duplicate or incomplete native production package")
        directory = Path(directory).resolve(strict=True)
        if not directory.is_relative_to(source) or not directory.is_dir():
            raise RuntimeError("native production inventory is outside the local module")
        packages.add(package)
        if directory == package_directory and not row.get("DepOnly"):
            root_count += 1
        files = row.get("GoFiles")
        if not isinstance(files, list) or not files or row.get("CgoFiles"):
            raise RuntimeError("missing exact ordinary native GoFiles inventory")
        for name in files:
            if not isinstance(name, str) or Path(name).name != name or not name.endswith(".go"):
                raise RuntimeError("invalid native production source name")
            physical = directory / name
            if physical.is_symlink() or not physical.is_file():
                raise RuntimeError("missing physical native production source")
            relative = physical.relative_to(source).as_posix()
            if relative in selected:
                raise RuntimeError("duplicate native production source")
            selected[relative] = (package, sha(physical))
    if root_count != 1 or not selected:
        raise RuntimeError("missing actual native selected entry package")
    return selected


def require_production_counterparts(manifest, selected):
    # The Rust path is derived independently from the native-selected
    # Go file path, not from either generated receipt or their agreement.
    expected = {}
    for go_path, (package, digest) in selected.items():
        if not isinstance(go_path, str) or not go_path.endswith(".go"):
            raise RuntimeError("invalid independently selected Go counterpart path")
        expected[go_path] = (package, digest, "src/go/" + go_path[:-3] + ".rs")
    actual = {}
    for row in manifest["files"]:
        if row.get("role") != "production" or row["go"] in actual:
            raise RuntimeError("invalid or duplicate ordinary production counterpart")
        actual[row["go"]] = (row["package"], row["sha256"], row["rust"])
    if actual != expected:
        raise RuntimeError("translator production inventory differs from independently selected GoFiles/counterpart paths")


def isolated_rust_environment(proof, rust_tools, empty_path, rust):
    # Build and runtime never inherit Cargo wrappers, RUSTFLAGS, registry or
    # user toolchain configuration. Existing absolute pinned tools remain.
    home, cargo_home, tmp = proof / "rust-home", proof / "cargo-home", proof / "rust-tmp"
    for directory in (home, cargo_home, tmp):
        directory.mkdir()
    build = {"PATH": str(rust_tools), "HOME": str(home), "CARGO_HOME": str(cargo_home),
             "TMPDIR": str(tmp), "RUSTC": str(rust), "CARGO_NET_OFFLINE": "true",
             "LANG": "C", "LC_ALL": "C"}
    return build, build | {"PATH": str(empty_path)}


def require_no_cargo_config(generated, clean):
    # Cargo discovers project/ancestor config independently of CARGO_HOME.
    # Refuse rather than silently override a wrapper or compiler selection.
    for directory in [generated, *generated.parents, Path(clean["CARGO_HOME"])]:
        config = directory / ".cargo"
        candidates = [config / "config", config / "config.toml"]
        if directory == Path(clean["CARGO_HOME"]):
            candidates += [directory / "config", directory / "config.toml"]
        if config.is_symlink() or any(path.exists() or path.is_symlink() for path in candidates):
            raise RuntimeError("unexpected Cargo configuration in isolated readable replay")


def physical_generated_snapshot(root):
    """Exact generated artifact input custody, including empty directories."""
    if root.is_symlink() or root.resolve(strict=True) != root or not root.is_dir():
        raise RuntimeError("noncanonical generated artifact root")
    snapshot = {"directories": {}, "files": {}}

    def walk_error(error):
        raise error

    for directory, subdirs, files in os.walk(root, topdown=True, followlinks=False,
                                             onerror=walk_error):
        subdirs.sort()
        for name in subdirs:
            path = Path(directory) / name
            meta = path.lstat()
            if path.is_symlink() or not stat.S_ISDIR(meta.st_mode):
                raise RuntimeError("noncanonical generated artifact directory")
            relative = path.relative_to(root).as_posix()
            snapshot["directories"][relative] = stat.S_IMODE(meta.st_mode)
        for name in sorted(files):
            path = Path(directory) / name
            meta = path.lstat()
            if not stat.S_ISREG(meta.st_mode):
                raise RuntimeError("nonregular generated artifact file")
            data = path.read_bytes()
            if len(data) != meta.st_size:
                raise RuntimeError("generated artifact file changed during snapshot")
            relative = path.relative_to(root).as_posix()
            snapshot["files"][relative] = {"sha256": hashlib.sha256(data).hexdigest(),
                                           "bytes": len(data), "mode": stat.S_IMODE(meta.st_mode)}
    if not snapshot["files"] or "go2rust-manifest.json" not in snapshot["files"]:
        raise RuntimeError("missing generated canonical source inventory")
    return snapshot


def require_generated_snapshot(root, expected, manifest_bytes):
    path = root / "go2rust-manifest.json"
    if path.is_symlink() or not path.is_file() or path.read_bytes() != manifest_bytes:
        raise RuntimeError("generated common manifest changed during qualification")
    if physical_generated_snapshot(root) != expected:
        raise RuntimeError("generated artifact inputs changed during qualification")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--tests", choices=["omit", "unit"], default="omit")
    parser.add_argument("--append-profile", choices=["go1.26.3-linux-amd64-v1-heap"])
    parser.add_argument("--rust-layout", choices=["readable"], required=True, help="Explicit readable ordinary command replay")
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    if args.rust_layout and (args.tests != "omit" or args.append_profile):
        parser.error("readable replay requires an ordinary command without an append profile")
    binary, source, proof = (args.binary.resolve(), args.source.resolve(),
                             args.evidence.resolve())
    if proof.is_relative_to(source):
        raise RuntimeError("evidence directory must be outside the selected source module")
    proof.mkdir(parents=True, exist_ok=False)
    source, expected_source = snapshot_source(source, proof)
    env = os.environ.copy()
    env.update(GOWORK="off", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local",
               GOENV="off", GOFLAGS="", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", RUSTUP_TOOLCHAIN="1.93.1")
    go = Path(shutil.which("go") or "").resolve()
    if not go.is_file():
        raise RuntimeError("missing pinned Go toolchain")
    version = successful("go-version", [go, "version"], source, env, proof).stdout
    if version.strip() != b"go version go1.26.3 linux/amd64":
        raise RuntimeError("unexpected Go toolchain")
    rust = Path(successful("rustc-path", ["rustup", "which", "rustc"],
                           source, env, proof).stdout.decode().strip()).resolve()
    cargo = Path(successful("cargo-path", ["rustup", "which", "cargo"],
                            source, env, proof).stdout.decode().strip()).resolve()
    # Direct pinned Rust executables and an allowlist of the ordinary
    # linker tools, as in the repository's existing Go-free proof drivers.
    # The hosted image may also have Go installed under /usr/bin.
    rust_tools, empty_path = proof / "rust-tools", proof / "empty-path"
    rust_tools.mkdir()
    empty_path.mkdir()
    selected_tools = {}
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "ar", "as", "ld"):
        candidate = rust.parent / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
        if not candidate:
            raise RuntimeError(f"missing Rust build tool: {name}")
        real = Path(candidate).resolve(strict=True)
        if not real.is_file() or not os.access(real, os.X_OK):
            raise RuntimeError(f"invalid Rust build tool: {name}")
        (rust_tools / name).symlink_to(real)
        selected_tools[name] = str(real)
    clean, clean_run = isolated_rust_environment(proof, rust_tools, empty_path, rust)
    if shutil.which("go", path=clean["PATH"]) or shutil.which("go", path=clean_run["PATH"]):
        raise RuntimeError("Go must not be on the Rust build/run PATH")
    check = successful("rustc-version", [rust, "--version"], source, clean, proof)
    if not check.stdout.startswith(b"rustc 1.93.1 "):
        raise RuntimeError("unexpected Rust toolchain")
    successful("cargo-version", [cargo, "--version"], source, clean, proof)
    (proof / "tool-custody.json").write_text(json.dumps({
        "compiler_sha256": sha(binary), "go": str(go), "rustc": str(rust),
        "cargo": str(cargo), "rust_path": clean["PATH"], "rust_run_path": clean_run["PATH"],
        "rust_tools": selected_tools, "go_on_rust_path": False,
        "commit": os.environ.get("GITHUB_SHA", ""),
        "run": os.environ.get("GITHUB_RUN_ID", "")
    }, indent=2) + "\n")
    require_source_snapshot(source, expected_source)
    native = proof / "native"
    oracle = (["-gcflags=all=-d=variablemakethreshold=0"]
              if args.append_profile else [])
    is_test = args.tests == "unit"
    package_directory = (source / args.package).resolve()
    if not package_directory.is_relative_to(source) or not package_directory.is_dir():
        raise RuntimeError("selected native package directory is not in the source module")
    if is_test:
        listed = successful("native-test-package", [go, "list", "-test", "-json", "-mod=readonly",
                            args.package], source, env, proof)
        native_meta = native_test_package(listed.stdout, package_directory, source)
        native_package = native_meta["package"]
        original = successful("native-test", [go, "test", "-json", "-mod=readonly",
                              "-count=1", "-parallel=1", "-run", "^Test", *oracle,
                              args.package], source, env, proof)
        native_events = native_test_events(original.stdout, native_package)
    else:
        listed = successful("native-production-package", [go, "list", "-deps", "-json", "-mod=readonly",
                            args.package], source, env, proof)
        selected = selected_production_sources(listed.stdout, source, package_directory)
        successful("native-build", [go, "build", "-mod=readonly", *oracle,
                                    "-trimpath", "-buildvcs=false", "-o", native,
                                    args.package], source, env, proof)
        original = run("native-run", [native], source, env, proof)
        if original.returncode != 0:
            raise RuntimeError("ordinary reference command did not succeed")
    require_source_snapshot(source, expected_source)
    generated = proof / "generated"
    successful("translate", [binary, "translate", "--backend", "typed-ir",
                             "--source", source, "--package", args.package,
                             "--tests", args.tests, "--postprocess", "none",
                             "--out", generated,
                             *(["--rust-layout", args.rust_layout, "--rust-layout-receipt"] if args.rust_layout else []),
                             *(["--append-profile", args.append_profile] if args.append_profile else [])], source, env, proof)
    if args.append_profile:
        heap = json.loads((generated / "go2rust-append-profile.json").read_text())
        if heap["profile"] != args.append_profile or heap["oracle_go_flag"] != oracle[0]:
            raise RuntimeError("heap profile and actual native oracle disagree")
    require_source_snapshot(source, expected_source)
    receipt = json.loads((generated / "go2rust-typed-ir.json").read_text())
    manifest_path = generated / "go2rust-manifest.json"
    if manifest_path.is_symlink() or not manifest_path.is_file():
        raise RuntimeError("missing actual canonical source manifest")
    manifest_bytes = manifest_path.read_bytes()
    manifest = json.loads(manifest_bytes)
    expected_generated = physical_generated_snapshot(generated)
    require_generated_snapshot(generated, expected_generated, manifest_bytes)
    (proof / "GENERATED-SNAPSHOT.json").write_text(json.dumps(expected_generated, indent=2, sort_keys=True) + "\n")
    if (receipt["backend"] != "typed-ir" or receipt["legacy_fallback"] is not False
            or any(type(receipt[k]) is not int or receipt[k] < 1 for k in ("packages", "files", "functions", "blocks"))
            or type(receipt["operations"]) is not int or receipt["operations"] < 0
            or receipt["files"] != len(manifest["files"])):
        raise RuntimeError("invalid or empty common IR receipt")
    rust_paths = set()
    go_paths = set()
    for item in manifest["files"]:
        go_path, rust_path = item["go"], item["rust"]
        if go_path in go_paths or rust_path in rust_paths:
            raise RuntimeError("source counterparts must be one-to-one")
        go_paths.add(go_path)
        rust_paths.add(rust_path)
        counterpart = (generated / rust_path).resolve()
        if not counterpart.is_relative_to(generated) or not counterpart.is_file():
            raise RuntimeError("missing physical Rust source counterpart")
        # Local modules have an exact parser-byte source hash. External
        # module-cache origins are reported separately by the translator.
        physical = (source / go_path).resolve()
        if physical.is_relative_to(source) and physical.is_file():
            if sha(physical) != item["sha256"]:
                raise RuntimeError("Go source snapshot hash mismatch")
        else:
            raise RuntimeError("this local-module replay cannot independently locate all source counterparts")
    require_production_counterparts(manifest, selected)
    verified_layout = verify_readable_layout(generated, manifest)
    target = proof / "target"
    test_roots = []
    if is_test:
        # Verify actual stock testing provider source custody independently
        # of generated root/child reports. Standard-library source pins
        # never pick an original test package or root body.
        profile = json.loads((generated / "go2rust-testing-profile.json").read_text())
        if (profile["schema"] != "go2rust-testing-profile/v1"
                or profile["go_version"] != "go1.26.3"
                or profile["translator_go_version"] != "go1.26.3"):
            raise RuntimeError("invalid actual typed testing stock profile")
        go_root = Path(successful("testing-stock-goroot", [go, "env", "GOROOT"],
                                  source, env, proof).stdout.decode().strip()).resolve()
        stock_sources = profile["stock_sources"]
        expected_stock = {"testing/match.go", "testing/testing.go", "strconv/quote.go"}
        if {row["Path"] for row in stock_sources} != expected_stock or len(stock_sources) != len(expected_stock):
            raise RuntimeError("incomplete testing stock source profile")
        for row in stock_sources:
            if sha(go_root / "src" / row["Path"]) != row["Digest"]:
                raise RuntimeError("actual testing stock source profile differs")
        test_roots = exact_test_roots((generated / "go2rust-original-test-roots.json").read_bytes(),
                                      manifest["files"], receipt["original_test_roots"], native_events, native_meta)
        harness = original_test_harness(generated)
    binaries = {} if is_test else {"native": sha(native)}
    for mode in ("debug", "release"):
        if is_test:
            build = [cargo, "test", "--no-run", "--locked", "--offline",
                     "--test", "original_go", "--message-format=json", "--target-dir", target]
        else:
            build = [cargo, "build", "--locked", "--offline", "--message-format=json", "--target-dir", target]
        if mode == "release":
            build.append("--release")
        require_no_cargo_config(generated, clean)
        require_generated_snapshot(generated, expected_generated, manifest_bytes)
        compiled = successful(mode + "-build", build, generated, clean, proof)
        require_no_cargo_config(generated, clean)
        require_generated_snapshot(generated, expected_generated, manifest_bytes)
        if is_test:
            exe = test_executable(compiled.stdout, target, mode, harness)
            dependency = exe.with_suffix(".d")
        else:
            exe = ordinary_executable(compiled.stdout, target, mode, generated)
            dependency = exe.with_suffix(".d")
        binaries[mode] = sha(exe)
        if not dependency.is_file():
            raise RuntimeError(f"missing {mode} rustc source dependency receipt")
        dep = dependency.read_bytes()
        (proof / (mode + "-sources.d")).write_bytes(dep)
        if is_test:
            linked = direct_rustc_test_sources(dep, dependency, exe, generated)
            required = {harness, generated / "src/go_testing.rs", generated / "src/go_test_report.rs",
                        generated / "src/go_exit.rs"}
            if not required.issubset(linked):
                raise RuntimeError(f"{mode}: actual sequential test harness/runtime is not linked")
        else:
            linked = bound_dependency_sources(dep, dependency, exe, generated)
        require_readable_linked_wrappers(generated, verified_layout, linked)
        for relative in rust_paths:
            if Path(os.path.normpath(generated / relative)) not in linked:
                raise RuntimeError(f"{mode}: source counterpart not linked: {relative}")
        require_source_snapshot(source, expected_source)
        require_generated_snapshot(generated, expected_generated, manifest_bytes)
        if is_test:
            result_path = proof / (mode + "-original-tests.json")
            test_env = clean_run | {"GO2RUST_TEST_RECEIPT": str(result_path)}
            result = run(mode + "-run", [exe], package_directory, test_env, proof)
            require_source_snapshot(source, expected_source)
            if result.returncode != original.returncode:
                raise RuntimeError(f"{mode}: native and Rust original test exit differ")
            observed = rust_test_events(result_path, test_roots)
            if observed != native_events:
                raise RuntimeError(f"{mode}: original root/subtest completion events differ")
        else:
            result = run(mode + "-run", [exe], source, clean_run, proof)
            require_source_snapshot(source, expected_source)
            if (result.returncode, result.stdout, result.stderr) != (
                    original.returncode, original.stdout, original.stderr):
                raise RuntimeError(f"{mode}: native and Rust process results differ")
        require_generated_snapshot(generated, expected_generated, manifest_bytes)
    # Keep raw process/compiler outputs and all generated source, not the
    # large ephemeral Cargo target directories.
    shutil.rmtree(target)
    if native.exists():
        native.unlink()
    final_listed = successful("native-production-package-final", [go, "list", "-deps", "-json", "-mod=readonly",
                              args.package], source, env, proof)
    if selected_production_sources(final_listed.stdout, source, package_directory) != selected:
        raise RuntimeError("native production selection changed during qualification")
    require_production_counterparts(manifest, selected)
    require_no_cargo_config(generated, clean)
    require_generated_snapshot(generated, expected_generated, manifest_bytes)
    if verify_readable_layout(generated, manifest) != verified_layout:
        raise RuntimeError("actual readable layout receipt changed during qualification")
    (proof / "RESULT.json").write_text(json.dumps({
        "status": "PASS", "scope": ("original-unit-root-completion-differential" if is_test else "ordinary-command-differential"),
        "rust_layout": verified_layout["layout"],
        "rust_layout_sha256": verified_layout["sha256"],
        "rust_layout_file_counterparts": verified_layout["files"],
        "native": original.returncode, "debug": 0, "release": 0,
        "stdout_sha256": hashlib.sha256(original.stdout).hexdigest(),
        "stderr_sha256": hashlib.sha256(original.stderr).hexdigest(),
        "file_counterparts": len(rust_paths), "binaries_sha256": binaries,
        "append_profile": args.append_profile, "oracle_go_flags": oracle,
        "original_test_roots": len(test_roots),
        "original_test_events": (native_events["completions"] if is_test else []),
        "original_test_runs": (native_events["runs"] if is_test else []),
        "original_test_timeline": (native_events["timeline"] if is_test else []),
        "native_test_package": (native_package if is_test else None),
        "native_test_files": (native_meta["files"] if is_test else {}),
        "original_test_passed": (sum("/" not in name and status == "pass"
                                     for name, status in native_events["completions"]) if is_test else 0),
        "original_test_skipped": (sum("/" not in name and status == "skip"
                                      for name, status in native_events["completions"]) if is_test else 0),
        "test_output_scope": ("structured actual root/subtest outcomes; raw framework logs retained separately" if is_test else "exact stdout/stderr")
    }, indent=2) + "\n")


if __name__ == "__main__":
    main()
