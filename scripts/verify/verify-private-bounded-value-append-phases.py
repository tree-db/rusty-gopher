#!/usr/bin/env python3
"""Independent future neutral ordinary grouped private append phases.

No TreeDB/manual/capsule/heap oracle. Actual ordinary Go and Go-free
Rust D/R via the immutable existing author. The explicit separate
future profile must prove both private roots, all growth, exact same
slot min prefix and the sole independently sampled common callable.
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
GEOMETRIC_AUTHOR_SHA = "5ad87fbea525920863339d214c02ec29664a9389702fcc5f6df103ec64bc0ea7"
GEOMETRIC_RUNTIME_SHA = "f81b4238f694e9bb87b2844d40f72dc9638374885789c6b4b6822c12eb07f847"
PROFILE = "private-bounded-value-append-phases-v1"
OLD_PROFILE = "private-bounded-value-append-v1"
FIXTURE = "testdata/typed_ir/private_bounded_value_append_phases"
PACKAGE = "example.invalid/privatephases"
EXPECTED = "before true 0 true 0\nafter true 0 true 0\nempty-prefix 0\nbefore false 2 false 2\nleft-sorted 12 1\nright-sorted 14 1\nafter false 3 false 1\nleft 12 1 1\nleft 1 0 1\nleft 9 9 1\nright 14 1 2\nboth-phases 36\nbefore true 0 false 2\nright-sorted 14 1\nafter false 1 false 2\nleft 9 9 1\nright 14 1 2\nright 3 0 2\nlate-only-left 26\n".encode("ascii")
EXPECTED_SHA = "d9f9229fe62cd67c154478418dc2c4f2d621dd1b077d6270b44698052cf52525"
SOURCE_PINS = {
    "go.mod": "6efa934bf8857d405d1fb99b6b2c84c647a751ac4030e2f1c05d8f6ddc8f11dc",
    "main.go": "550503b0fbcbcc9c5d15a61bd103997cc7086b70382cba03e1cb7a3d1e315292",
    "paired.go": "840eeb4bbd5a6ae8e260ce17f366df3d7fc27d57ebe8decb0a564b84c93f2098"
}
NEGATIVES = {
    "caller-capacity": {
        "sha": "d6e85234bbd820a198982596c3e515a48829c94d23f20ed84e134e6b01e8f118",
        "edits": [
            [
                "\tprintln(\"after\", left == nil, len(left), right == nil, len(right))",
                "\tprintln(\"after\", left == nil, cap(left), right == nil, len(right))"
            ]
        ]
    },
    "callback-capacity": {
        "sha": "2d1dbeaa126c944dee618336f048b15d7c9b58f3d440aef65a027a925c94de44",
        "edits": [
            [
                "\torder := func(items []packet) {\n",
                "\torder := func(items []packet) {\n\t\t_ = cap(items)\n"
            ]
        ]
    },
    "retained-header": {
        "sha": "e31f94d95d69f8cc082805baeaf99a922d5348f064994f6909b2cecf422ccfec",
        "edits": [
            [
                "\tfor slot := 0;",
                "\tvar saved []packet\n\tfor slot := 0;"
            ],
            [
                "\t\t\tleft = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})",
                "\t\t\tleft = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})\n\t\t\tsaved = left"
            ],
            [
                "\treturn total",
                "\tif len(saved) > 0 { total += saved[0].priority }\n\treturn total"
            ]
        ]
    },
    "prefix-capacity": {
        "sha": "5adbf290d7179b82dc8c2b5219314a2f4290fe6559740ed1050e08951e7526a5",
        "edits": [
            [
                "right[:min(1, len(right))]",
                "right[:min(1, cap(right))]"
            ]
        ]
    },
    "prefix-cross-root": {
        "sha": "ba509c584c55e5e060beed53d02904adaa91d5a37ddd7efc7bacde9a4fcabade",
        "edits": [
            [
                "right[:min(1, len(right))]",
                "right[:min(1, len(left))]"
            ]
        ]
    },
    "growth-after-prefix": {
        "sha": "e4a8a053145c8b0e9c12992b16df40526f65d9a5d50e7a9f43f9be0cfc53cf0f",
        "edits": [
            [
                "right = right[:min(1, len(right))]",
                "right = right[:min(1, len(right))]\n\t\tright = append(right, packet{})"
            ]
        ]
    }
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
            "different actual exact grouped source region")
    span = actual["span"]
    require(type(span) is dict and set(span) == {"File", "Start", "End"}
            and positive(span["File"]) and (file_id is None or span["File"] == file_id)
            and type(span["Start"]) is int and type(span["End"]) is int
            and (span["Start"], span["End"]) == (start, end)
            and 0 <= start < end <= len(source)
            and actual["sha256"] == sha == digest(source[start:end]),
            "different exact actual original source bytes/span")
    return span["File"]


REGIONS = {
    "declaration": (70, 1368, "d90eb6aafa71d4d603f88ead3d630272ad19ced2dea08d72115de87746c244ee"),
    "left_spec": (139, 152, "e66167baf4815682a4ee0f88e3b7e28d0a443876372521031af79fd9ae19728f"),
    "right_spec": (155, 169, "0b3d23878664d40ba6a241f5ca28f0dd224da83b22627d81350f96e2436352ac"),
    "loop": (174, 425, "6ff4034044cd0ae5237e6b689443f16e8d5fdc0403c46b12bb8b24c86ff0bc8d"),
    "left_append1": (232, 309, "1930549c775de014791757a255f6bf98ca67da27e302216f06c8138c75f762ee"),
    "left_assignment1": (225, 309, "ce6df903f25ae3384d695d81150a185d74cb7aef4134ce319f9d955ab20a0839"),
    "left_append2": (915, 970, "8334d1a302a392d9e60ce5eb94df1d501b12a113cd9b6fb93ce53dcce0cfe1ea"),
    "left_assignment2": (908, 970, "730378f0bedb9bc45e984fcc480335d3c4d255632712515966fe8a732164a4ed"),
    "right_append": (340, 418, "aab1900e1e7c36d87fd562b344964fa4e419d2cc5fc9d90445b565535209c712"),
    "right_assignment": (332, 418, "95c0d5819218a0c246849a180244428087016aa23c50d25e64bdc2ae699d5df2"),
    "closure": (505, 694, "2d2196358596bdba1d7b5d7250159acc0f601aadd622b3df5e3df9d3c5f23245"),
    "left_call": (696, 707, "2f307d419d8a9624f1921c9db2d7b5d12c68fb6536bcc83941ff5cc29cf48d24"),
    "right_call": (709, 721, "4dfd69f2013045e6ff655562e418f8c25283c4801a5490a25d176114ac05b257"),
    "prefix_assignment": (987, 1021, "e007677537d72406405d673482000bea59caaf6b182d4549c7620312da734e4f"),
    "prefix_view": (995, 1021, "8e7116916477f3b66d6c43981cad93fbdd79b249b5ad5651665281cebd4e4ac0"),
    "prefix_min": (1002, 1020, "e6fcf107f7205b84f3fed5b8dbf8020f0ad70fe6d3c281cf39d4c20de25d8f64"),
    "prefix_len": (1009, 1019, "df5f427ddbd1f69e5ddd4380093aa8f502b00a92f9ce0588dfbeac8cccd59974"),
}

def checked_grouped_logical(source, proof):
    original = (source / "paired.go").read_bytes()
    require(digest(original) == SOURCE_PINS["paired.go"], "different exact original paired.go")
    require(type(proof) is dict and set(proof) == {"schema", "capacity_and_growth_backing_unobserved_only", "roots"}
            and proof["schema"] == "go2rust-private-bounded-value-append-phases/receipt-v1"
            and proof["capacity_and_growth_backing_unobserved_only"] is True
            and type(proof["roots"]) is list and len(proof["roots"]) == 2,
            "different actual grouped private root proof scope")
    roots = {}
    all_locations = set()
    same_owner = set()
    calls = set()
    closure_owners = set()
    destinations = set()
    file_id = None
    expected_appends = {
        "left": [("left_append1", "left_assignment1", False), ("left_append2", "left_assignment2", True)],
        "right": [("right_append", "right_assignment", False)],
    }
    for row in proof["roots"]:
        ids = ("function", "instance", "destination_symbol", "counter_symbol", "loop_branch", "loop_done")
        keys = {"go_package", "go_file", "go_sha256", "declaration", "private_zero_slice", "loop",
                *ids, "start", "bound", "maximum_length", "element_bytes", "appends", "post_growth_callables"}
        require(type(row) is dict and set(row) in (keys, keys | {"prefix"})
                and row["go_package"] == PACKAGE and row["go_file"] == "paired.go"
                and row["go_sha256"] == SOURCE_PINS["paired.go"]
                and all(positive(row[name]) for name in ids)
                and row["destination_symbol"] != row["counter_symbol"]
                and row["loop_branch"] != row["loop_done"]
                and all(type(row[name]) is int for name in ("start", "bound", "maximum_length", "element_bytes"))
                and (row["start"], row["bound"], row["element_bytes"]) == (0, 2, 8),
                "different exact grouped private root receipt")
        file_id = region(original, REGIONS["declaration"], row["declaration"], file_id)
        region(original, REGIONS["loop"], row["loop"], file_id)
        matching = [name for name in ("left", "right")
                    if row["private_zero_slice"]["sha256"] == REGIONS[name + "_spec"][2]]
        require(len(matching) == 1 and matching[0] not in roots, "unknown/duplicate original private root region")
        name = matching[0]
        region(original, REGIONS[name + "_spec"], row["private_zero_slice"], file_id)
        require(row["maximum_length"] == (3 if name == "left" else 2)
                and row["destination_symbol"] not in destinations,
                "different independent actual private root and maximum length")
        destinations.add(row["destination_symbol"])
        same_owner.add(tuple(row[key] for key in ("function", "instance", "counter_symbol", "loop_branch", "loop_done")))
        expected = expected_appends[name]
        require(type(row["appends"]) is list and len(row["appends"]) == len(expected),
                "different complete actual grouped append-site census")
        for actual, (call, assignment, later) in zip(row["appends"], expected):
            require(type(actual) is dict and set(actual) == {"call", "assignment", "after_loop", "block",
                                                               "index", "destination", "element", "result"}
                    and actual["after_loop"] is later and positive(actual["block"]) and nonnegative(actual["index"])
                    and all(positive(actual[key]) for key in ("destination", "element", "result"))
                    and len({actual["destination"], actual["element"], actual["result"]}) == 3,
                    "different actual checked grouped nonspread append site")
            region(original, REGIONS[call], actual["call"], file_id)
            region(original, REGIONS[assignment], actual["assignment"], file_id)
            loc = (actual["block"], actual["index"])
            require(loc not in all_locations, "duplicate actual grouped append operation")
            all_locations.add(loc)
        post = row["post_growth_callables"]
        require(type(post) is list and len(post) == 1, "different actual original synchronous callable sample")
        c = post[0]
        require(type(c) is dict and set(c) == {"source", "closure_source", "block", "index",
                                                "callable_symbol", "closure_symbol", "closure"}
                and positive(c["block"]) and nonnegative(c["index"])
                and all(positive(c[key]) for key in ("callable_symbol", "closure_symbol", "closure"))
                and c["closure_symbol"] != row["function"],
                "different actual grouped local callable role")
        region(original, REGIONS[name + "_call"], c["source"], file_id)
        region(original, REGIONS["closure"], c["closure_source"], file_id)
        calls.add((c["block"], c["index"]))
        closure_owners.add(tuple(c[key] for key in ("callable_symbol", "closure_symbol", "closure")))
        if name == "left":
            require("prefix" not in row, "different unexpected late growth root prefix")
        else:
            p = row["prefix"]
            values = ("destination", "length_base", "length_result", "ceiling_value", "minimum_result", "result")
            require(type(p) is dict and set(p) == {"assignment", "view", "minimum", "length", "ceiling",
                       "block", "index", "length_block", "length_index", "minimum_block", "minimum_index", *values}
                    and type(p["ceiling"]) is int and p["ceiling"] == 1
                    and all(positive(p[key]) for key in ("block", "length_block", "minimum_block", *values))
                    and p["block"] == p["length_block"] == p["minimum_block"]
                    and all(nonnegative(p[key]) for key in ("index", "length_index", "minimum_index"))
                    and p["length_index"] < p["minimum_index"] < p["index"]
                    and len({p[key] for key in values}) == len(values),
                    "different actual same-root minimum/length/prefix SSA chain")
            for key in ("assignment", "view", "minimum", "length"):
                region(original, REGIONS["prefix_" + ("min" if key == "minimum" else "len" if key == "length" else key)], p[key], file_id)
            prefix_locs = {(p["block"], p["index"]), (p["length_block"], p["length_index"]),
                           (p["minimum_block"], p["minimum_index"])}
            require(len(prefix_locs) == 3 and not (prefix_locs & all_locations),
                    "different duplicate actual grouped append and prefix operation")
            all_locations |= prefix_locs
        roots[name] = row
    require(set(roots) == {"left", "right"} and len(same_owner) == 1
            and len(destinations) == len(calls) == 2 and len(closure_owners) == 1
            and len(all_locations) == 6 and not (calls & all_locations),
            "different exact grouped roots/independent same synchronous local closure identity")
    return roots

def classified_grouped_receipt(source, generated, helpers, geometry):
    data = helpers["checked_json"](generated / "go2rust-private-bounded-value-append-phases.json")
    require(type(data) is dict and set(data) == {"schema", "proof", "physical_sites"}
            and data["schema"] == "go2rust-private-bounded-value-append-phases-physical/v1",
            "different grouped physical compiler receipt schema")
    roots = checked_grouped_logical(source, data["proof"])
    manifest = helpers["checked_json"](generated / "go2rust-manifest.json")
    rows = manifest["files"]
    require(type(rows) is list and len(rows) == 2 and all(type(row) is dict for row in rows),
            "different original grouped ordinary command counterpart census")
    by_go = {row["go"]: row for row in rows}
    require(set(by_go) == {"paired.go", "main.go"}, "different original grouped caller/body source files")
    for name, row in by_go.items():
        require(row["package"] == PACKAGE and row["role"] == "production"
                and row["sha256"] == SOURCE_PINS[name]
                and row["rust"] == "src/go/" + name[:-3] + ".rs",
                "different exact grouped original ordinary counterpart")
    require(not any((generated / name).exists() for name in (
        "go2rust-append-profile.json", "go2rust-private-bounded-value-append.json",
        "go2rust-manual-adapters.json", "go2rust-dependency-capsules.json")),
            "unexpected old/heap/manual/capsule grant in grouped profile")
    raw = helpers["physical"](generated, by_go["paired.go"]["rust"], ".rs").read_bytes()
    require(raw.startswith(b"// Typed Go source counterpart: paired.go\n"),
            "different actual grouped generated original counterpart")
    caller = ("s_%d_g_gatherPair" % roots["left"]["function"]).encode("ascii")
    headers = list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(", raw))
    matching = [i for i, header in enumerate(headers) if header.group(1) == caller]
    require(len(matching) == 1, "missing exact actual grouped original generated function")
    idx = matching[0]
    body_start = headers[idx].start()
    body_end = headers[idx+1].start() if idx+1 < len(headers) else len(raw)
    body = raw[body_start:body_end]
    require(b"qualified_heap_capacity(" not in body, "unexpected actual old heap policy in grouped body")

    expected = {}
    def add(role, root, block, index, span, statement):
        key = (root["function"], root["instance"], root["destination_symbol"], block, index)
        require(key not in expected, "duplicate actual logical grouped physical location")
        expected[key] = (role, span, statement.encode("ascii"), root["maximum_length"])
    for root in roots.values():
        maximum = root["maximum_length"]
        for row in root["appends"]:
            statement = ('t_%d = (t_%d).clone().append_values(vec![(t_%d).clone()], '
                         '|old, new_len| crate::go_memory::private_bounded_value_capacity(old, new_len, %d));' %
                         (row["result"], row["destination"], row["element"], maximum))
            add("append", root, row["block"], row["index"], row["call"]["span"], statement)
        if "prefix" in root:
            p = root["prefix"]
            length = "t_%d = (t_%d).len();" % (p["length_result"], p["length_base"])
            minimum = ('t_%d = { let mut __rg_extreme: i64 = (t_%d).clone();\n'
                       '{ let __rg_candidate = &(t_%d); if __rg_candidate < &__rg_extreme { '
                       '__rg_extreme = (*__rg_candidate).clone(); } }\n__rg_extreme };'
                       % (p["minimum_result"], p["ceiling_value"], p["length_result"]))
            prefix = ('t_%d = (t_%d).view(None, Some(i64::try_from(t_%d.clone()).unwrap_or(-1)), None);'
                      % (p["result"], p["destination"], p["minimum_result"]))
            add("prefix-length", root, p["length_block"], p["length_index"], p["length"]["span"], length)
            add("prefix-minimum", root, p["minimum_block"], p["minimum_index"], p["minimum"]["span"], minimum)
            add("prefix-view", root, p["block"], p["index"], p["view"]["span"], prefix)
            # The actual original neutral high ceiling is the literal 1.
            # Bind the same SSA identifier used in the canonical emitted
            # min expression to its unique independently emitted integer
            # constant, not a guessed numeric symbol or text alone.
            constant = ("t_%d = (1i64);" % p["ceiling_value"]).encode("ascii")
            require(body.count(constant) == 1 and body.index(constant) < body.index(minimum.encode("ascii").split(b"\n")[0]),
                    "different actual emitted neutral prefix ceiling value")
    physical = data["physical_sites"]
    require(type(physical) is list and len(physical) == len(expected) == 6,
            "different exact grouped append/prefix physical site census")
    all_bounds = []
    for row in physical:
        require(type(row) is dict and set(row) == {"role", "function", "instance", "destination_symbol",
                    "block", "index", "go_span", "rust_file", "rust_start", "rust_end", "rust_sha256", "maximum_length"}
                and all(positive(row[name]) for name in ("function", "instance", "destination_symbol", "block"))
                and nonnegative(row["index"]),
                "different actual grouped physical role row")
        key = tuple(row[name] for name in ("function", "instance", "destination_symbol", "block", "index"))
        want = expected.pop(key, None)
        require(want is not None and row["role"] == want[0] and row["go_span"] == want[1]
                and type(row["maximum_length"]) is int and row["maximum_length"] == want[3]
                and row["rust_file"] == by_go["paired.go"]["rust"],
                "different actual grouped original root/IR/physical role")
        start, end = row["rust_start"], row["rust_end"]
        require(type(start) is int and type(end) is int and body_start <= start < end <= body_end,
                "actual grouped operation outside original generated function")
        piece = raw[start:end]
        require(digest(piece) == row["rust_sha256"] and piece.strip() == want[2]
                and body.count(want[2]) == 1,
                "different exact actual grouped append/min/length/prefix Rust statement")
        all_bounds.append((start, end))
    require(not expected, "omitted actual grouped append/prefix physical operation")
    prior = body_start
    for start, end in sorted(all_bounds):
        require(prior <= start < end, "overlapping actual grouped physical operation ranges")
        prior = end
    runtime = helpers["physical"](generated, "src/go_memory.rs", ".rs").read_bytes()
    helper = geometry["GEOMETRIC_HELPER"]
    require(digest(runtime) == GEOMETRIC_RUNTIME_SHA
            and digest(helper) == geometry["GEOMETRIC_HELPER_SHA"] and runtime.count(helper) == 1,
            "different actual checked bounded geometric runtime source")
    required = {by_go[name]["rust"] for name in by_go} | {"src/main.rs", "src/go_memory.rs"}
    return data, required



def check_negatives(binary, proof, env, author, fixture, helpers):
    original = (fixture / "paired.go").read_text(encoding="utf-8")
    cases = [
        ("default-ungranted", original, SOURCE_PINS["paired.go"], None,
         b"append needs the authenticated Go target heap-growth profile"),
        ("old-v1-ungranted", original, SOURCE_PINS["paired.go"], OLD_PROFILE,
         b"unproved checked bounded private value append (capacity/backing-observer-or-unbounded-counter)"),
    ]
    for name, entry in NEGATIVES.items():
        text = original
        for old, new in entry["edits"]:
            require(text.count(old) == 1, "different exact neutral grouped negative edit")
            text = text.replace(old, new, 1)
        require(digest(text.encode("utf-8")) == entry["sha"], "different exact grouped negative Go source")
        reason = (b"unproved checked bounded private value append phases (exact-post-growth-same-slot-minimum-prefix)"
                  if name in ("prefix-capacity", "prefix-cross-root", "growth-after-prefix") else
                  b"unproved checked bounded private value append phases (capacity/backing-observer-or-unbounded-counter)")
        cases.append((name, text, entry["sha"], PROFILE, reason))
    negatives = []
    for name, text, expected, profile, reason in cases:
        directory = proof / "negative" / name
        source = directory / "source"
        source.mkdir(parents=True, exist_ok=False)
        for filename in ("go.mod", "main.go"):
            (source / filename).write_bytes((fixture / filename).read_bytes())
        (source / "paired.go").write_bytes(text.encode("utf-8"))
        source_snapshot = {**SOURCE_PINS, "paired.go": expected}
        require(helpers["generated_snapshot"](source) == source_snapshot,
                "different actual physical grouped negative source")
        output = directory / "generated"
        command = [binary, "translate", "--backend", "typed-ir", "--source", source,
                   "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", output]
        if profile:
            command.extend(["--append-profile", profile])
        # No negative Go or Rust native build/run. The error must
        # come through the actual checked grouped proof or exact
        # original old-mode refusal, not parsing/network/setup.
        result = author["run"]("translate", command, source, env, directory)
        require(result.returncode == 2 and result.stdout == b"" and reason in result.stderr
                and not output.exists() and not output.is_symlink()
                and helpers["generated_snapshot"](source) == source_snapshot,
                "negative case did not refuse at its actual exact proof boundary: " + name)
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
    geometric_author = repository / "scripts/verify/verify-private-bounded-value-append.py"
    require(author_path.resolve(strict=True) == author_path and helper_path.resolve(strict=True) == helper_path
            and digest(author_path.read_bytes()) == AUTHOR_SHA
            and digest(helper_path.read_bytes()) == HELPERS_SHA
            and geometric_author.resolve(strict=True) == geometric_author
            and digest(geometric_author.read_bytes()) == GEOMETRIC_AUTHOR_SHA,
            "immutable existing ordinary differential harness differs")
    binary_pin = digest(binary.read_bytes())
    runtime_source = repository / "internal/compiler/runtime/go_memory.rs"
    require(runtime_source.resolve(strict=True) == runtime_source and runtime_source.is_file(),
            "missing exact current compiler memory runtime source")
    runtime_pin = digest(runtime_source.read_bytes())
    require(runtime_pin == GEOMETRIC_RUNTIME_SHA, "different exact reviewed geometric runtime source")
    geometry = runpy.run_path(str(geometric_author), run_name="grouped_ordinary_geometric_pure")
    schedule = geometry["source_derived_geometric_schedule"]()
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
            final_receipt, required_linked = classified_grouped_receipt(directory, generated, helpers, geometry)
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
            raw_dep = dep.read_bytes()
            (proof / (mode + "-sources.d")).write_bytes(raw_dep)
            linked, retained = helpers["exact_prerequisites"](
                raw_dep, dep, exe, generated, selected,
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
            and digest(runtime_source.read_bytes()) == runtime_pin
            and digest(geometric_author.read_bytes()) == GEOMETRIC_AUTHOR_SHA,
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
        "schema": "go2rust-private-bounded-value-append-phases-independent-runtime/v1",
        "status": "PASS", "compiler_sha256": binary_pin, "profile": PROFILE,
        "author_sha256": AUTHOR_SHA, "helpers_sha256": HELPERS_SHA,
        "native_tool_profile": "ordinary Go without heap oracle gcflags",
        "exact_source_sha256": SOURCE_PINS, "expected_stderr_sha256": EXPECTED_SHA,
        "expected_stderr_bytes": len(EXPECTED), "native": 0, "debug": 0, "release": 0,
        "actual_physical_receipt": final_receipt, "actual_generated_sha256": selected,
        "actual_linked_prerequisites": linked_observations, "negative_compiler_only": negatives,
        "exact_generated_memory_runtime_sha256": runtime_pin,
        "exact_geometric_helper_sha256": geometry["GEOMETRIC_HELPER_SHA"],
        "geometric_author_sha256": GEOMETRIC_AUTHOR_SHA,
        "source_derived_geometric_growth_schedule": schedule,
        "growth_schedule_is_not_go_capacity_or_measured_performance": True,
        "observed": ["nil private empty prefix preserves nil and length", "two independent private roots",
                     "same synchronous sorting closure on separate headers, visible record mutation",
                     "actual bounded late append after prior sort, including from nil and after loop growth",
                     "same-slot min prefix with no additional growth"],
        "capacity_parity_claim": False, "growth_backing_parity_claim": False,
        "manual_resource_claim": False, "application_claim": False,
    }
    (proof / "PRIVATE-BOUNDED-APPEND-PHASES-RESULT.json").write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
