#!/usr/bin/env python3
"""Explicit typed local initializer v2 replay; separate from v1 positive proof.

Promises only ordinary command source/ABI/physical link custody and the
normal exact native-vs-Rust result. The typed compiler owns source
InitOrder/SSA/Place proof, not this Python checker. The hand Rust
implementation is explicit trusted behavior, not a sandbox.
"""

import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import runpy
import sys


AUTHOR_SHA256 = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
V1_PROOF_SHA256 = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def number(value, minimum=0):
    require(type(value) is int and value >= minimum, "invalid exact integer receipt")
    return value


def word(value):
    require(isinstance(value, str) and bool(value), "missing exact receipt identity")
    return value


def digest_text(value):
    require(isinstance(value, str) and re.fullmatch("[0-9a-f]{64}", value),
            "invalid SHA256 receipt")
    return value


def rows(value):
    require(isinstance(value, list) and all(isinstance(item, dict) for item in value),
            "missing exact receipt row list")
    return value


def require_keys(row, required, optional=()):
    require(isinstance(row, dict) and set(required) <= set(row)
            and set(row) <= set(required) | set(optional), "different closed receipt fields")


def unique(seen, key, label):
    require(key not in seen, "duplicate " + label)
    seen.add(key)
    return key


def go_name(value):
    raw = word(value).encode("utf-8")
    if all(65 <= b <= 90 or 97 <= b <= 122 or 48 <= b <= 57 or b == 95 for b in raw):
        return "g_" + value
    return "u_" + raw.hex()


def rust_symbol(symbol, name):
    return "s_" + str(number(symbol, 1)) + "_" + go_name(name)


def package_module(package_id, package_name):
    return "ir_pkg_" + str(number(package_id, 1)) + "_" + go_name(package_name)


def rust_quote(value):
    # Exact actual compiler quote(s) for selected physical module paths.
    special = {"\n": "\\n", "\r": "\\r", "\t": "\\t", "\\": "\\\\", '"': '\\"'}
    return '"' + "".join(special.get(ch, "\\u{%x}" % ord(ch)
                                     if ord(ch) < 32 or ord(ch) == 127 else ch)
                         for ch in value) + '"'


def positions(tokens, wanted):
    return [i for i in range(len(tokens)) if tokens[i:i + len(wanted)] == wanted]


def balanced_end(tokens, start):
    require(start < len(tokens) and tokens[start] in ("(", "[", "{"),
            "missing actual generated delimiter")
    closes = {"(": ")", "[": "]", "{": "}"}
    stack = []
    for i in range(start, len(tokens)):
        token = tokens[i]
        if token in closes:
            stack.append(closes[token])
        elif token in closes.values():
            require(bool(stack) and stack.pop() == token, "different generated delimiter")
            if not stack:
                return i
    raise RuntimeError("unclosed generated delimiter")


def top_positions(tokens, wanted):
    # Lexical structure of deterministic generated Rust, not hand source.
    result = []
    i = 0
    while i < len(tokens):
        if tokens[i:i + len(wanted)] == wanted:
            result.append(i)
        if tokens[i] in ("(", "[", "{"):
            i = balanced_end(tokens, i) + 1
        else:
            require(tokens[i] not in (")", "]", "}"), "unbalanced generated source")
            i += 1
    return result


def top_once(tokens, wanted, what):
    found = top_positions(tokens, wanted)
    require(len(found) == 1 and len(positions(tokens, wanted)) == 1,
            "missing unique actual generated " + what)
    return found[0]


def function_extent(tokens, header):
    pos = top_once(tokens, header, "function")
    # Caller supplies complete actual generated header including empty
    # parameter tuple and (where present) return type.
    start = pos + len(header)
    require(start < len(tokens) and tokens[start] == "{",
            "different actual generated function signature")
    return pos, start + 1, balanced_end(tokens, start)


def function_body(tokens, header):
    _, start, end = function_extent(tokens, header)
    return tokens[start:end]


def initializer_entry_block(tokens, owner_name, block):
    require(number(block, 1) == 1, "first manual initializer owner must have one entry block")
    first, first_body, last = function_extent(
        tokens, ["pub", "fn", owner_name, "(", ")", "-", ">", "(", ")"])
    body = tokens[first_body:last]
    control = ["let", "mut", "pc", ":", "u32", "=", "1", ";", "loop", "{", "match", "pc", "{"]
    # The owner has only one actual IR block and ordinary empty return.
    # The typed verifier independently proves this and all row intervals.
    pos = top_once(body, control, "one-block initializer control")
    arm = pos + len(control)
    require(body[arm:arm + 4] == ["1", "=", ">", "{"],
            "missing actual initializer entry arm")
    end = balanced_end(body, arm + 3)
    require(body[end + 1:] == ["_", "=", ">", "unreachable", "!", "(", "<literal>", ")", ",", "}", "}"],
            "different actual initializer CFG tail")
    instructions = body[arm + 4:end]
    require(instructions[-4:] == ["return", "(", ")", ";"]
            and top_positions(instructions, ["return"]) == [len(instructions) - 4],
            "initializer owner lacks its unique ordinary return")
    # Full-file token boundaries of this actual unique function and
    # its entry-arm operations, not the declarations or Return.
    return instructions, (first, last + 1, first_body + arm + 4, first_body + end - 4)


def emitted_initializer_rows(raw, tokens, bounds, owner, tokenize):
    # The actual emitter records byte offsets while appending each
    # verified IR operation to this physical owner function. Bind all
    # source rows to these bytes, including ordinary blank LHS rows
    # that can still execute an effect. No store-pattern search can
    # replace the emitted interval census.
    first, last, first_op, end_op = bounds
    fun_lo, fun_hi = number(owner["rust_function_start"]), number(owner["rust_function_end"])
    ops_lo, ops_hi = number(owner["rust_operations_start"]), number(owner["rust_operations_end"])
    require(0 <= fun_lo < ops_lo < ops_hi < fun_hi <= len(raw),
            "different physical emitted initializer function/operation interval")
    def lex(data):
        return tokenize(data.decode("utf-8"))
    require(lex(raw[:fun_lo]) == tokens[:first]
            and lex(raw[fun_lo:fun_hi]) == tokens[first:last]
            and lex(raw[fun_hi:]) == tokens[last:],
            "emitted initializer function range is not its actual lexical owner")
    require(lex(raw[fun_lo:ops_lo]) == tokens[first:first_op]
            and lex(raw[ops_hi:fun_hi]) == tokens[end_op:last],
            "emitted initializer operation range is not its actual lexical entry arm")
    cursor, joined, pieces = ops_lo, [], []
    for row in owner["rows"]:
        lo, hi = number(row["rust_start"]), number(row["rust_end"])
        require(lo == cursor and lo <= hi <= ops_hi
                and (row["begin"] == row["end"]) == (lo == hi),
                "different ordered actual emitted InitOrder row range")
        data = raw[lo:hi]
        require(hashlib.sha256(data).hexdigest() == digest_text(row["rust_sha256"]),
                "different actual emitted initializer row bytes")
        piece = lex(data)
        require(bool(piece) == (lo < hi),
                "nonempty initializer operation row lacks actual emitted tokens")
        joined.extend(piece)
        pieces.append(piece)
        cursor = hi
    require(cursor == ops_hi and joined == tokens[first_op:end_op],
            "emitted InitOrder row bytes do not partition the actual lexical operations")
    return pieces


def source_span(source_file, span, max_file, expected=None):
    require_keys(span, ("File", "Start", "End"))
    fid = number(span["File"], 1)
    start, end = number(span["Start"]), number(span["End"])
    raw = source_file.read_bytes()
    require(fid <= max_file and start < end <= len(raw), "invalid actual physical source span")
    if expected is not None:
        require(raw[start:end] == expected.encode("utf-8"),
                "different actual source variable/name span")
    return fid


def manifest_rows(manifest):
    require_keys(manifest, ("schema", "initializers"), ("adapters",))
    require(manifest["schema"] == "go2rust-manual-adapters/v2",
            "expected explicit local manual initializer v2 manifest")
    body_rows, init_rows = rows(manifest.get("adapters", [])), rows(manifest["initializers"])
    require(bool(init_rows), "missing explicit initializer entries")
    shared = ("package", "go_file", "go_sha256", "rust_file", "rust_sha256")
    bodies, initializers = {}, {}
    for spec in body_rows:
        require_keys(spec, (*shared, "function", "args"))
        for key in (*shared, "function"):
            word(spec[key])
        digest_text(spec["go_sha256"])
        digest_text(spec["rust_sha256"])
        require(isinstance(spec["args"], list)
                and all(mode in ("value", "readonly_visible_bytes") for mode in spec["args"]),
                "unsupported explicit manual body argument mode")
        key = (spec["package"], spec["go_file"], spec["function"])
        require(key not in bodies, "duplicate manual body declaration")
        bodies[key] = spec
    for spec in init_rows:
        require_keys(spec, (*shared, "variable"))
        for key in (*shared, "variable"):
            word(spec[key])
        digest_text(spec["go_sha256"])
        digest_text(spec["rust_sha256"])
        require(spec["variable"] != "_", "manual initializer has no original global destination")
        key = (spec["package"], spec["go_file"], spec["variable"])
        require(key not in initializers, "duplicate manual initializer source declaration")
        initializers[key] = spec
    return bodies, initializers


class Proof:
    def __init__(self, proof, manifest_rel, manifest_sha, helper, author,
                 selected, selected_sizes, built):
        self.proof, self.source, self.generated = proof, proof / "source", proof / "generated"
        self.manifest_rel, self.manifest_sha = manifest_rel, manifest_sha
        self.check_json, self.physical = helper["checked_json"], helper["physical"]
        self.rust_tokens, self.body_bridge = helper["rust_tokens"], helper["exact_symbol_bridge"]
        self.generated_snapshot = helper["generated_snapshot"]
        self.exact_prerequisites = helper["exact_prerequisites"]
        self.parse_deps, self.dep_words = author["bound_dependency_sources"], author["cargo_dependency_words"]
        self.selected, self.selected_sizes, self.built = selected, selected_sizes, built
        self.snapshot = self.check_json(proof / "SOURCE-SNAPSHOT.json")
        self.common = self.check_json(self.generated / "go2rust-typed-ir.json")
        self.receipt = self.check_json(self.generated / "go2rust-manual-adapters.json")
        self.result = self.check_json(proof / "RESULT.json")
        require(self.common.get("schema") == "go2rust-typed-ir/v1"
                and self.common.get("backend") == "typed-ir" and self.common.get("legacy_fallback") is False
                and number(self.common.get("original_test_roots")) == 0,
                "not the actual ordinary typed compiler receipt")
        self.max_file = number(self.common["files"], 1)
        self.max_package = number(self.common["packages"], 1)
        self.counterparts = {}
        self.file_ids = {}
        self.ids_files = {}
        self.pkg_infos = {}
        self.pkg_ids = {}
        self.input_rust = set()
        self.assets = set()
        self.hand_paths = set()
        self.linked = set()
        self.token_cache = {}
        self.global_symbols = set()
        self.ordered_lhs_symbols = set()
        self.body_symbols = set()
        self.body_instances = set()
        self.owner_symbols = set()
        self.owner_instances = set()

    def selected_file(self, root, relative, suffix):
        file = self.physical(root, relative, suffix)
        require(file.is_relative_to(self.generated), "not an actual selected generated member")
        key = file.relative_to(self.generated).as_posix()
        require(key in self.selected and digest(file) == self.selected[key]
                and file.stat().st_size == self.selected_sizes[key],
                "different selected generated file")
        return file

    def inputs(self, spec):
        go_file = self.physical(self.source, spec["go_file"], ".go")
        rust = self.physical((self.source / self.manifest_rel).parent, spec["rust_file"], ".rs")
        unique(self.input_rust, rust, "actual supplied Rust source")
        for path, sha in ((go_file, spec["go_sha256"]), (rust, spec["rust_sha256"])):
            rel = path.relative_to(self.source).as_posix()
            require(digest(path) == sha and self.snapshot.get(rel) ==
                    {"sha256": sha, "bytes": path.stat().st_size},
                    "manual source lacks exact physical snapshot custody")
        return go_file, rust

    def tokens(self, path):
        if path not in self.token_cache:
            self.token_cache[path] = self.rust_tokens(path.read_bytes().decode("utf-8"))
        return self.token_cache[path]

    def check_source_counterparts(self):
        manifest = self.check_json(self.generated / "go2rust-manifest.json")
        require(manifest.get("schema") == "go2rust-manifest/v1" and manifest.get("backend") == "typed-ir"
                and manifest.get("not_selected") == [], "different actual selected source manifest")
        files = rows(manifest["files"])
        require(len(files) == self.max_file, "different actual selected file census")
        mapped_go, mapped_rust = set(), set()
        for item in files:
            rel = unique(mapped_go, word(item["go"]), "original file")
            rust = unique(mapped_rust, word(item["rust"]), "generated file")
            require(item["role"] == "production"
                    and rust == "src/go/" + rel[:-3] + ".rs", "different production source counterpart")
            go_file = self.physical(self.source, rel, ".go")
            match = {"sha256": digest(go_file), "bytes": go_file.stat().st_size}
            require(self.snapshot.get(rel) == match and item["sha256"] == match["sha256"],
                    "original source counterpart differs from the native snapshot")
            generated = self.selected_file(self.generated, rust, ".rs")
            require(generated.read_text(encoding="utf-8").startswith("// Typed Go source counterpart: " + rel + "\n"),
                    "different actual physical Go counterpart")
            self.counterparts[(word(item["package"]), rel)] = item
            self.linked.add(generated)

    def counter(self, package, go_file):
        item = self.counterparts.get((package, go_file))
        require(item is not None, "missing actual original physical Go counterpart")
        return self.selected_file(self.generated, item["rust"], ".rs")

    def bind_package(self, path, package_id, package_name):
        number(package_id, 1)
        require(package_id <= self.max_package, "invalid actual package identity")
        require(any(key[0] == path for key in self.counterparts),
                "missing actual local package source counterpart")
        old = self.pkg_infos.setdefault(path, (package_id, package_name))
        require(old == (package_id, package_name)
                and self.pkg_ids.setdefault(package_id, path) == path,
                "different actual source package identity")
        module = package_module(package_id, package_name)
        file = self.selected_file(self.generated, "src/" + module + ".rs", ".rs")
        self.linked.add(file)
        top_once(self.tokens(self.root), ["pub", "mod", module, ";"], "source package module")
        return module, file

    def bind_physical_file(self, package, go_file, file_id, package_id, package_name, exported=None):
        number(file_id, 1)
        require(file_id <= self.max_file, "invalid selected physical file identity")
        key = (package, go_file)
        require(self.file_ids.setdefault(key, file_id) == file_id
                and self.ids_files.setdefault(file_id, key) == key,
                "different actual source/file identity")
        counter = self.counter(package, go_file)
        module, package_file = self.bind_package(package, package_id, package_name)
        local = "source_" + str(file_id)
        counterpart = self.counterparts[key]["rust"]
        path_text = "#[path = " + rust_quote(counterpart.removeprefix("src/")) + "]\nmod " + local + ";\n"
        require(package_file.read_text(encoding="utf-8").count(path_text) == 1,
                "different actual selected package source path")
        top_once(self.tokens(package_file), ["mod", local, ";"], "physical source module")
        if exported is not None:
            top_once(self.tokens(package_file), ["pub", "use", "self", "::", local, "::", exported, ";"],
                     "actual generated source symbol reexport")
        return counter, module

    def manual_assets(self, row, spec, module):
        go_file, rust_input = self.inputs(spec)
        require(row.get("module") == module
                and row.get("wrapper_path") == "src/" + module + ".rs"
                and row.get("source_path") == "src/" + module + "_source.rs"
                and row.get("input_rust_file") == spec["rust_file"]
                and row.get("go_sha256") == spec["go_sha256"]
                and row.get("rust_sha256") == spec["rust_sha256"],
                "different actual manual Rust source identity")
        wrapper = self.selected_file(self.generated, row["wrapper_path"], ".rs")
        manual = self.selected_file(self.generated, row["source_path"], ".rs")
        require(digest(wrapper) == digest_text(row["wrapper_sha256"])
                and digest(manual) == spec["rust_sha256"]
                and manual.read_bytes() == rust_input.read_bytes(),
                "different actual manual wrapper or implementation source")
        unique(self.assets, wrapper, "generated manual wrapper")
        unique(self.assets, manual, "generated hand implementation")
        self.hand_paths.add(manual)
        self.linked.update((wrapper, manual))
        top_once(self.tokens(self.root), ["mod", module, ";"], "manual module")
        source_decl = "#[path = " + rust_quote(module + "_source.rs") + "]\nmod source;\n"
        require(wrapper.read_text(encoding="utf-8").count(source_decl) == 1,
                "manual wrapper lacks its selected physical implementation")
        return go_file, wrapper

    def bodies(self, expected):
        result, readonly, operations = [], False, 0
        actual = rows(self.receipt["adapters"])
        require(len(actual) == len(expected), "incomplete actual body-manual manifest")
        for ordinal, row in enumerate(actual, 1):
            require_keys(row, ("module", "go_package", "go_file", "go_sha256", "function", "go_signature",
                               "instance", "symbol", "span", "original_rust", "wrapper_path", "source_path",
                               "input_rust_file", "rust_sha256", "wrapper_sha256", "argument_modes", "role", "readonly_bytes"))
            word(row["go_signature"])
            key = (row["go_package"], row["go_file"], row["function"])
            spec = expected.pop(key, None)
            require(spec is not None and row["role"] == "manual"
                    and row["argument_modes"] == spec["args"],
                    "different actual body-manual declaration")
            symbol = unique(self.body_symbols, number(row["symbol"], 1), "manual body symbol")
            unique(self.body_instances, number(row["instance"], 1), "manual body instance")
            module = "manual_adapter_" + str(ordinal)
            go_file, wrapper = self.manual_assets(row, spec, module)
            source_span(go_file, row["span"], self.max_file)
            original = self.counter(spec["package"], spec["go_file"])
            require(row["original_rust"] == original.relative_to(self.generated).as_posix(),
                    "different actual manual body counterpart")
            name = self.body_bridge(original, symbol, spec["function"], module)
            needs = "readonly_visible_bytes" in spec["args"]
            require(row["readonly_bytes"] is needs, "different actual read-only body ABI")
            readonly = readonly or needs
            operations += len(spec["args"]) + 1
            result.append({"symbol": symbol, "rust_symbol": name, "package": spec["package"],
                           "go_file": spec["go_file"], "function": spec["function"],
                           "source_sha256": spec["rust_sha256"], "wrapper_sha256": digest(wrapper)})
        require(not expected, "omitted explicit manual body")
        readonly_runtime = self.generated / "src/go_manual_readonly.rs"
        if readonly:
            require(self.receipt.get("readonly_runtime_path") == "src/go_manual_readonly.rs",
                    "missing actual selected read-only runtime")
            runtime = self.selected_file(self.generated, "src/go_manual_readonly.rs", ".rs")
            require(digest(runtime) == self.receipt.get("readonly_runtime_sha256"),
                    "different actual read-only runtime asset")
            self.linked.add(runtime)
        else:
            require("readonly_runtime_path" not in self.receipt
                    and "readonly_runtime_sha256" not in self.receipt and not readonly_runtime.exists(),
                    "unexpected read-only runtime")
        return result, operations

    def source_owner_rows(self, initializers):
        owners = {}
        for owner in rows(self.receipt["initializer_owners"]):
            require_keys(owner, ("package", "package_id", "package_name", "symbol", "instance",
                                 "go_file", "file_id", "rust", "entry_block", "operations", "rows",
                                 "rust_function_start", "rust_function_end",
                                 "rust_operations_start", "rust_operations_end"))
            package, package_id, package_name = word(owner["package"]), number(owner["package_id"], 1), word(owner["package_name"])
            symbol = unique(self.owner_symbols, number(owner["symbol"], 1), "actual initializer owner symbol")
            instance = unique(self.owner_instances, number(owner["instance"], 1), "actual initializer owner instance")
            require(package not in owners and symbol not in self.body_symbols
                    and instance not in self.body_instances, "different actual mixed initializer owner")
            name = rust_symbol(symbol, "init_vars_" + str(package_id))
            counterpart, module = self.bind_physical_file(package, word(owner["go_file"]),
                                                           owner["file_id"], package_id, package_name, name)
            require(owner["rust"] == counterpart.relative_to(self.generated).as_posix(),
                    "different physical synthetic initializer owner")
            owner_tokens = self.tokens(counterpart)
            instructions, emitted_bounds = initializer_entry_block(owner_tokens, name, owner["entry_block"])
            body = function_body(owner_tokens, ["pub", "fn", name, "(", ")", "-", ">", "(", ")"])
            total, cursor, manual_rows, lhs_symbols = number(owner["operations"], 2), 0, [], set()
            source_rows = rows(owner["rows"])
            require(bool(source_rows), "missing actual complete affected InitOrder")
            require(source_rows[0]["go_file"] == owner["go_file"],
                    "synthetic owner is not assigned to first actual initializer source file")
            for ordinal, row in enumerate(source_rows):
                require_keys(row, ("ordinal", "go_file", "span", "lhs", "role", "begin", "end", "manual_id",
                                   "rust_start", "rust_end", "rust_sha256"))
                require(number(row["ordinal"]) == ordinal and number(row["begin"]) == cursor
                        and cursor <= number(row["end"]) <= total, "different actual ordered initializer interval")
                rhs_file = self.physical(self.source, word(row["go_file"]), ".go")
                fid = source_span(rhs_file, row["span"], self.max_file)
                self.bind_physical_file(package, row["go_file"], fid, package_id, package_name)
                lhs = rows(row["lhs"])
                require(bool(lhs), "missing actual initializer destinations")
                for item in lhs:
                    require_keys(item, ("name", "span", "symbol"))
                    target = word(item["name"])
                    lhs_id = source_span(rhs_file, item["span"], self.max_file, target)
                    require(lhs_id == fid, "initializer destination differs from actual RHS file")
                    slot = number(item["symbol"])
                    if target == "_":
                        require(slot == 0, "blank initializer has fabricated storage symbol")
                    else:
                        unique(lhs_symbols, number(slot, 1), "actual ordered initializer destination")
                        unique(self.ordered_lhs_symbols, slot, "actual whole selected initializer destination symbol")
                if row["role"] == "generated":
                    require(number(row["manual_id"]) == 0, "ordinary initializer has manual ID")
                else:
                    require(row["role"] == "manual_initializer" and len(lhs) == 1
                            and lhs[0]["name"] != "_" and row["end"] == row["begin"] + 2,
                            "different actual manual value/store interval")
                    aid = number(row["manual_id"], 1)
                    manual_rows.append((aid, row))
                cursor = row["end"]
            require(cursor == total and bool(manual_rows), "incomplete actual mixed initializer owner")
            emitted_rows = emitted_initializer_rows(counterpart.read_bytes(), owner_tokens, emitted_bounds,
                                                    owner, self.rust_tokens)
            owners[package] = {"receipt": owner, "module": module, "name": name,
                               "counterpart": counterpart, "instructions": instructions, "body": body,
                               "manual_rows": manual_rows, "emitted_rows": emitted_rows}
        require(bool(owners) and not (self.ordered_lhs_symbols & (self.body_symbols | self.owner_symbols)),
                "missing mixed initializer owner or different original global identity")
        seen = {}
        for package, owner in owners.items():
            for aid, row in owner["manual_rows"]:
                require(aid not in seen and aid in initializers, "duplicate or unowned manual initializer source row")
                seen[aid] = (owner, row)
        require(set(seen) == set(initializers), "incomplete exact initializer owner/source-row census")
        return owners, seen

    def global_storage(self, counterpart, global_name, wrapper, module):
        tokens = self.tokens(counterpart)
        prefix = ["thread_local", "!", "{", "pub", "static", global_name, ":", "crate", "::",
                  "go_memory", "::", "Place", "<"]
        at = top_once(tokens, prefix, "original global Place declaration")
        end = balanced_end(tokens, at + 2)
        start_type = at + len(prefix)
        depth, cursor = 1, start_type
        while cursor < end and depth:
            if tokens[cursor] == "<":
                depth += 1
            elif tokens[cursor] == ">":
                depth -= 1
            cursor += 1
        require(depth == 0 and cursor > start_type + 1, "missing actual global value carrier")
        rust_type = tokens[start_type:cursor - 1]
        init = ["=", "crate", "::", "go_memory", "::", "Place", "::", "new", "("]
        require(tokens[cursor:cursor + len(init)] == init,
                "original global is not ordinary stable zero-created Place")
        call_end = balanced_end(tokens, cursor + len(init) - 1)
        require(tokens[call_end + 1:end + 1] == [";", "}"], "different original global Place body")
        # Same exact Rust owned carrier as the original global declaration;
        # safe function-pointer assignment is checked by normal rustc.
        expected = ["#", "[", "forbid", "(", "unsafe_code", ")", "]",
                    "#", "[", "path", "=", "<literal>", "]", "mod", "source", ";",
                    "pub", "(", "crate", ")", "type", "Result0", "=", *rust_type, ";",
                    "const", "IMPLEMENTATION", ":", "fn", "(", ")", "-", ">", "Result0",
                    "=", "source", "::", "invoke", ";",
                    "pub", "(", "crate", ")", "fn", "call", "(", ")", "-", ">", "Result0",
                    "{", "IMPLEMENTATION", "(", ")", "}"]
        require(self.tokens(wrapper) == expected, "different actual initializer typed ABI bridge")
        return rust_type

    def initializer_rows(self, expected):
        actual = rows(self.receipt["initializers"])
        require(len(actual) == len(expected), "incomplete actual manual initializer manifest")
        by_id = {}
        for aid, row in enumerate(actual, 1):
            require_keys(row, ("module", "go_package", "go_file", "go_sha256", "variable", "init_ordinal",
                               "go_result", "instance", "symbol", "span", "original_rust", "init_owner_rust",
                               "wrapper_path", "source_path", "input_rust_file", "rust_sha256", "wrapper_sha256", "role",
                               "id", "owner_symbol", "result_type", "block", "instruction", "result",
                               "store_instruction", "place", "variable_span", "owner_file", "owner_file_id"))
            require(number(row["id"], 1) == aid and row["module"] == "manual_initializer_" + str(aid),
                    "different deterministic manual initializer module ID")
            by_id[aid] = row
        owners, seen = self.source_owner_rows(by_id)
        result, sites, owner_values, owner_places = [], set(), set(), set()
        for aid, row in by_id.items():
            key = (row["go_package"], row["go_file"], row["variable"])
            spec = expected.pop(key, None)
            require(spec is not None and row["role"] == "manual_initializer",
                    "different actual explicit manual initializer declaration")
            owner, order_row = seen[aid]
            o = owner["receipt"]
            require(row["go_package"] == o["package"] and row["go_file"] == order_row["go_file"]
                    and row["span"] == order_row["span"] and number(row["init_ordinal"]) == order_row["ordinal"]
                    and row["owner_file"] == o["go_file"] and row["owner_file_id"] == o["file_id"]
                    and row["init_owner_rust"] == o["rust"]
                    and number(row["owner_symbol"], 1) == o["symbol"]
                    and number(row["instance"], 1) == o["instance"]
                    and number(row["block"], 1) == o["entry_block"]
                    and number(row["instruction"]) == order_row["begin"]
                    and number(row["store_instruction"]) == row["instruction"] + 1
                    and order_row["end"] == row["store_instruction"] + 1,
                    "different actual source initializer owner/ordinal/operation site")
            lhs = order_row["lhs"][0]
            slot = unique(self.global_symbols, number(row["symbol"], 1), "manual original global destination")
            require(slot == lhs["symbol"] and slot not in self.body_symbols and slot not in self.owner_symbols
                    and row["variable"] == lhs["name"] and row["variable_span"] == lhs["span"],
                    "manual initializer has different actual original global")
            unique(sites, (o["symbol"], row["block"], row["instruction"]), "manual initializer operation site")
            value = unique(owner_values, (o["symbol"], number(row["result"], 1)), "manual initializer result site")[1]
            unique(owner_places, (o["symbol"], number(row["place"], 1)), "manual initializer store Place")
            number(row["result_type"], 1)
            word(row["go_result"])  # display only; final compiler verified actual Go type identity
            module = "manual_initializer_" + str(aid)
            go_file, wrapper = self.manual_assets(row, spec, module)
            fid = source_span(go_file, row["span"], self.max_file)
            require(source_span(go_file, row["variable_span"], self.max_file, spec["variable"]) == fid,
                    "different original initializer destination source span")
            global_name = rust_symbol(slot, spec["variable"])
            original, pkg_module = self.bind_physical_file(spec["package"], spec["go_file"],
                                                            fid, o["package_id"], o["package_name"], global_name)
            require(row["original_rust"] == original.relative_to(self.generated).as_posix()
                    and pkg_module == owner["module"],
                    "different original initializer storage counterpart")
            rust_type = self.global_storage(original, global_name, wrapper, module)
            t = "t_" + str(value)
            top_once(owner["body"], ["let", "mut", t, ":", *rust_type, "="],
                     "actual sampled initializer result carrier")
            call = [t, "=", "crate", "::", module, "::", "call", "(", ")", ";"]
            store = ["(", "crate", "::", pkg_module, "::", global_name, ".", "with", "(",
                     "|", "slot", "|", "slot", ".", "clone", "(", ")", ")", ")",
                     ".", "store", "(", "(", t, ")", ".", "clone", "(", ")", ")", ";"]
            actual_tokens = owner["instructions"]
            top_once(actual_tokens, call + store, "manual initializer direct same-Place store")
            require(owner["emitted_rows"][order_row["ordinal"]] == call + store,
                    "manual value and Store differ from their own ordered emitted source row")
            require(actual_tokens.count(t) == 2
                    and len(positions(self.tokens(owner["counterpart"]), ["crate", "::", module, "::", "call", "("])) == 1,
                    "different actual generated initializer result use or duplicate invocation")
            result.append({"id": aid, "package": spec["package"], "go_file": spec["go_file"],
                           "variable": spec["variable"], "destination_symbol": slot,
                           "owner_symbol": o["symbol"], "owner_instance": o["instance"],
                           "init_ordinal": row["init_ordinal"], "store_instruction": row["store_instruction"],
                           "original_rust": row["original_rust"], "init_owner_rust": row["init_owner_rust"],
                           "source_sha256": spec["rust_sha256"], "wrapper_sha256": digest(wrapper)})
        require(not expected, "omitted explicit manual initializer")
        return result, owners

    def startup(self, owners):
        expected = []
        seen_symbols, prior_packages = set(), set()
        previous_package = None
        package_has_work = set()
        entries = 0
        mixed_in_startup = []
        actual_startup = rows(self.receipt["startup"])
        for i, item in enumerate(actual_startup):
            require_keys(item, ("package", "package_id", "package_name", "symbol", "go_name", "kind"))
            package, package_id, package_name = word(item["package"]), number(item["package_id"], 1), word(item["package_name"])
            module, package_file = self.bind_package(package, package_id, package_name)
            symbol = unique(seen_symbols, number(item["symbol"], 1), "actual generated root call")
            kind, go = item["kind"], word(item["go_name"])
            require(symbol not in self.ordered_lhs_symbols and symbol not in self.body_symbols,
                    "generated root call has different owner kind")
            if kind == "entry":
                require(i == len(actual_startup) - 1 and go == "main", "different actual entry sequence")
                entries += 1
            else:
                require(kind in ("package_initializer", "explicit_init"), "unknown actual source startup role")
                if package != previous_package:
                    unique(prior_packages, package, "actual startup package group")
                    previous_package = package
                if kind == "package_initializer":
                    require(go == "init_vars_" + str(package_id) and package not in package_has_work,
                            "different actual synthetic initializer call order")
                    package_has_work.add(package)
                    if package in owners:
                        mixed_in_startup.append(package)
                else:
                    require(go == "init", "different actual explicit source init function")
                    package_has_work.add(package)
            name = rust_symbol(symbol, go)
            expected.append(["crate", "::", module, "::", name, "(", ")", ";"])
        require(entries == 1 and sum(item["kind"] == "package_initializer" for item in actual_startup) ==
                number(self.common["package_initializers"]) and mixed_in_startup == list(owners),
                "incomplete or different ordered actual source root startup roster")
        for owner in owners.values():
            o = owner["receipt"]
            require(sum(item["symbol"] == o["symbol"] and item["package"] == o["package"]
                        and item["package_id"] == o["package_id"] and item["package_name"] == o["package_name"]
                        and item["kind"] == "package_initializer" for item in actual_startup) == 1,
                    "missing actual selected synthetic initializer root")
        main = function_body(self.tokens(self.root), ["fn", "main", "(", ")"])
        # All actual source calls in root main, in order. Prepared stock
        # startup calls have their own owner and are not source roots.
        actual = []
        for i in top_positions(main, ["crate", "::"]):
            candidate = main[i:i + 8]
            if len(candidate) >= 3 and candidate[2].startswith("ir_pkg_"):
                require(len(candidate) == 8 and candidate[3] == "::" and candidate[4].startswith("s_")
                        and candidate[5:] == ["(", ")", ";"],
                        "different actual generated source root call")
                actual.append(candidate)
        require(actual == expected, "different actual emitted source initializer/entry sequence")
        return actual_startup

    def generated_occurrences(self, initializer_result, owners):
        # Only generated sources, not the explicit trusted hand Rust
        # implementations. This is source/bridge ownership, not a sandbox.
        required_calls = {}
        for row in initializer_result:
            aid = row["id"]
            required_calls[tuple(["crate", "::", "manual_initializer_" + str(aid), "::", "call", "("])] = (
                self.generated / row["init_owner_rust"])
        for owner in owners.values():
            required_calls[tuple(["crate", "::", owner["module"], "::", owner["name"], "("])] = self.root
        found = {key: [] for key in required_calls}
        for path in sorted(self.selected):
            physical = self.generated / path
            if physical.suffix != ".rs" or physical in self.hand_paths:
                continue
            tokens = self.tokens(physical)
            for key in required_calls:
                found[key].extend([physical] * len(positions(tokens, list(key))))
        for key, file in required_calls.items():
            require(found[key] == [file], "extra or missing actual generated initializer owner/bridge call")

    def accounting(self, body_result, body_ops, initializer_result, owners):
        r, c = self.receipt, self.common
        keys = ("manual_bodies", "manual_initializer_actions", "mixed_package_initializer_owners",
                "fully_generated_package_initializer_owners", "generated_package_initializers",
                "manual_wrapper_operations", "manual_initializer_bridge_operations", "generated_operations",
                "generated_concrete_instances", "generated_closure_bodies")
        for key in keys:
            number(r[key])
        for key in ("functions", "blocks", "operations", "concrete_instances", "closure_bodies", "package_initializers"):
            number(c[key])
        require(r["manual_bodies"] == len(body_result) and r["manual_initializer_actions"] == len(initializer_result)
                and r["mixed_package_initializer_owners"] == len(owners)
                and r["fully_generated_package_initializer_owners"] + len(owners) == r["generated_package_initializers"]
                and c["package_initializers"] == r["generated_package_initializers"]
                and c["concrete_instances"] == r["generated_concrete_instances"]
                and c["closure_bodies"] == r["generated_closure_bodies"]
                and c["functions"] == r["generated_concrete_instances"] + r["generated_closure_bodies"] +
                    r["generated_package_initializers"] + len(body_result)
                and r["manual_wrapper_operations"] == body_ops
                and r["manual_initializer_bridge_operations"] == 2 * len(initializer_result)
                and c["operations"] == r["generated_operations"] + body_ops + 2 * len(initializer_result),
                "different exact generated/manual body/initializer owner accounting")
        require(sum(owner["receipt"]["operations"] for owner in owners.values()) <= c["operations"] - body_ops,
                "mixed owner operation receipt exceeds actual compiler count")
        return {key: r[key] for key in keys}

    def source_and_dep_receipt(self):
        require(self.generated_snapshot(self.generated) == self.selected
                and set(self.selected_sizes) == set(self.selected), "retained generated output changed")
        require(all((self.generated / p).stat().st_size == self.selected_sizes[p] for p in self.selected),
                "retained generated byte sizes changed")
        # Restrict the separate compiler-owned root module namespace,
        # not user-chosen source file names under src/go/.
        actual_assets = {self.generated / path for path in self.selected
                         if PurePosixPath(path).parent == PurePosixPath("src")
                         and PurePosixPath(path).name.startswith(("manual_adapter_", "manual_initializer_"))}
        require(actual_assets == self.assets, "unaccounted generated manual source file")
        require(set(self.built) == {"debug", "release"}, "missing actual ordinary Cargo build receipts")
        for mode in ("debug", "release"):
            target = self.proof / "target" / mode / "go2rust-output"
            observed, retained = self.exact_prerequisites(
                (self.proof / (mode + "-sources.d")).read_bytes(), target.with_suffix(".d"),
                target, self.generated, self.selected, self.parse_deps, self.dep_words)
            require(retained == self.built[mode]
                    and self.linked <= observed, mode + ": different actual physical source links")
        return {"generated_files": {p: {"sha256": self.selected[p], "bytes": self.selected_sizes[p]}
                                    for p in sorted(self.selected)},
                "build_prerequisites": self.built,
                "required_linked_paths": sorted(p.relative_to(self.generated).as_posix() for p in self.linked)}

    def differential(self):
        require(self.result.get("status") == "PASS" and self.result.get("scope") == "ordinary-command-differential"
                and all(type(self.result.get(k)) is int and self.result[k] == 0 for k in ("native", "debug", "release"))
                and self.result.get("append_profile") is None and self.result.get("oracle_go_flags") == [],
                "original actual ordinary process differential failed")
        for channel in ("stdout", "stderr"):
            native = (self.proof / ("native-run." + channel)).read_bytes()
            require(hashlib.sha256(native).hexdigest() == self.result[channel + "_sha256"]
                    and all((self.proof / (mode + "-run." + channel)).read_bytes() == native
                            for mode in ("debug", "release")), "different retained actual process output")
        for mode in ("native", "debug", "release"):
            require((self.proof / (mode + "-run.status")).read_text(encoding="utf-8") == "0\n",
                    "different retained actual process status")
        binaries = self.result["binaries_sha256"]
        require_keys(binaries, ("native", "debug", "release"))
        for sha in binaries.values():
            digest_text(sha)
        require(number(self.result["file_counterparts"], 1) == self.max_file,
                "different actual native/Rust replay source file census")
        return {k: self.result[k] for k in ("native", "debug", "release", "stdout_sha256", "stderr_sha256", "binaries_sha256")}

    def verify(self):
        manifest = self.physical(self.source, self.manifest_rel, ".json")
        require(digest(manifest) == self.manifest_sha and self.snapshot.get(self.manifest_rel) ==
                {"sha256": self.manifest_sha, "bytes": manifest.stat().st_size},
                "different actual original manifest source snapshot")
        bodies, initializers = manifest_rows(self.check_json(manifest))
        require_keys(self.receipt, ("schema", "manifest_path", "manifest_sha256", "manual_bodies",
                                    "generated_concrete_instances", "generated_closure_bodies",
                                    "generated_package_initializers", "generated_operations", "manual_wrapper_operations",
                                    "adapters", "initializers", "initializer_owners", "startup",
                                    "manual_initializer_actions", "mixed_package_initializer_owners",
                                    "fully_generated_package_initializer_owners", "manual_initializer_bridge_operations"),
                     ("readonly_runtime_path", "readonly_runtime_sha256"))
        require(self.receipt.get("schema") == "go2rust-manual-adapters/receipt-v2"
                and self.receipt.get("manifest_path") == self.manifest_rel
                and self.receipt.get("manifest_sha256") == self.manifest_sha,
                "different actual explicit v2 compiler receipt")
        self.root = self.selected_file(self.generated, "src/main.rs", ".rs")
        self.linked.add(self.root)
        self.check_source_counterparts()
        body_result, body_ops = self.bodies(bodies)
        initializer_result, owners = self.initializer_rows(initializers)
        startup = self.startup(owners)
        self.generated_occurrences(initializer_result, owners)
        accounting = self.accounting(body_result, body_ops, initializer_result, owners)
        source_deps = self.source_and_dep_receipt()
        native = self.differential()
        return {"schema": "go2rust-manual-adapters/positive-replay-v2", "status": "PASS",
                "scope": "ordinary-explicit-manual-initializer-hybrid",
                "manifest_sha256": self.manifest_sha,
                "source_init_order_authority": "compiler-verified actual Go checker InitOrder; independent complete ordered emitted row ranges and native differential",
                "adapters": body_result, "initializers": initializer_result,
                "initializer_owners": self.receipt["initializer_owners"], "startup": startup,
                "accounting": accounting, "native_differential": native, **source_deps}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--manual-adapters", required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    binary, original, proof = args.binary.resolve(), args.source.resolve(), args.evidence.resolve()
    v1 = Path(__file__).with_name("verify-typed-ir-manual.py").resolve(strict=True)
    author = Path(__file__).with_name("verify-typed-ir.py").resolve(strict=True)
    require(digest(v1) == V1_PROOF_SHA256 and digest(author) == AUTHOR_SHA256,
            "immutable independent source custody helpers differ")
    helper = runpy.run_path(str(v1), run_name="go2rust_manual_v1_helpers")
    manifest = helper["physical"](original, args.manual_adapters, ".json")
    manifest_sha = digest(manifest)
    manifest_rows(helper["checked_json"](manifest))
    original_snapshot = None
    selected, selected_sizes = None, None
    built, ran = {}, set()
    author_module = runpy.run_path(str(author), run_name="go2rust_manual_v2_author")
    base_main = author_module["main"]
    env_globals = base_main.__globals__
    successful, old_run = env_globals["successful"], env_globals["run"]
    parse_deps, dep_words = env_globals["bound_dependency_sources"], env_globals["cargo_dependency_words"]
    original_snapshot = env_globals["physical_source_manifest"](original)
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
        require(digest(actual_manifest) == manifest_sha, "different captured v2 manifest")
        result = successful(label, [*command, "--manual-adapters", actual_manifest],
                            directory, env, actual_proof)
        selected = helper["generated_snapshot"](generated)
        selected_sizes = {rel: (generated / rel).stat().st_size for rel in selected}
        return result

    argv = sys.argv
    env_globals["successful"], env_globals["run"] = checked_successful, checked_run
    sys.argv = [str(author), "--binary", str(binary), "--source", str(original),
                "--package", args.package, "--tests", "omit", "--evidence", str(proof)]
    try:
        base_main()
    finally:
        sys.argv = argv
        env_globals["successful"], env_globals["run"] = successful, old_run
    require(set(built) == set(ran) == {"debug", "release"} and digest(binary) == compiler_sha
            and digest(v1) == V1_PROOF_SHA256 and digest(author) == AUTHOR_SHA256
            and digest(manifest) == manifest_sha
            and env_globals["physical_source_manifest"](original) == original_snapshot,
            "missing actual immutable author replay or source custody")
    require_generated()
    require(env_globals["physical_source_manifest"](proof / "source") == original_snapshot,
            "actual copied native/reference source changed")
    tool = helper["checked_json"](proof / "tool-custody.json")
    require(tool.get("compiler_sha256") == compiler_sha and tool.get("go_on_rust_path") is False,
            "different actual compiler or source toolchain custody")
    verifier = Proof(proof, args.manual_adapters, manifest_sha, helper, env_globals,
                     selected, selected_sizes, built)
    receipt = verifier.verify()
    receipt["tool_custody"] = tool
    (proof / "MANUAL-RESULT.json").write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
