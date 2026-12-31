"""Pure Core Go-test census/partition acceptance logic.
The runner supplies actual selected package metadata and Go test JSON streams.
The required gate recomputes the exact disjoint union from the bounded roster.
"""
import base64
import collections
import hashlib
import json
import re
import unicodedata
import zlib

SCHEMA = "rusty-gopher-core-go-roots/v1"
ALGORITHM = "sha256-pkg-nul-root-first32be-mod3/v1"
COMPILER = "example.invalid/go2rust/internal/compiler"
CAPACITY = "TestCompilerCapacityFactsFailClosed"
ROLES = ("core_a", "core_b", "core_c")
IMPORT = re.compile(r"[A-Za-z0-9_.~+/-]+\Z")
HEX = re.compile(r"[0-9a-f]{64}\Z")
OID = re.compile(r"[0-9a-f]{40}\Z")
MAX_RAW = 512 * 1024
MAX_WIRE = 60 * 1024

def require(ok, message):
    if not ok:
        raise ValueError(message)

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True).encode("ascii")

def sha(value):
    return hashlib.sha256(canonical(value)).hexdigest()

def go_identifier(value):
    if not isinstance(value, str) or not value:
        return False
    # Go identifiers use letter and decimal-digit categories, not Python \w
    # (which admits other numeric categories). A mismatched Unicode database
    # fails closed against the actual Go-generated registry.
    def letter(c):
        return c == "_" or unicodedata.category(c) in ("Lu", "Ll", "Lt", "Lm", "Lo")
    return letter(value[0]) and all(letter(c) or unicodedata.category(c) == "Nd" for c in value[1:])

def root_name(value):
    if not go_identifier(value):
        return False
    for prefix in ("Test", "Example", "Fuzz"):
        if value.startswith(prefix):
            tail = value[len(prefix):]
            return prefix == "Example" or not tail or unicodedata.category(tail[0]) != "Ll"
    return False

def checked_roster(roster):
    """Canonical compact package map, obtained from actual compiled listing."""
    require(isinstance(roster, dict) and set(roster) == {"packages", "roots", "no_tests"}, "bad roster schema")
    packages, roots, no_tests = roster["packages"], roster["roots"], roster["no_tests"]
    require(isinstance(packages, list) and packages == sorted(set(packages))
            and all(isinstance(p, str) and IMPORT.fullmatch(p) for p in packages), "bad package roster")
    require(isinstance(no_tests, list) and no_tests == sorted(set(no_tests))
            and set(no_tests) <= set(packages), "bad no-test packages")
    require(isinstance(roots, dict) and set(roots) == set(packages), "missing package root roster")
    require(COMPILER in packages and CAPACITY in roots[COMPILER], "compiler capacity root missing")
    for p, names in roots.items():
        require(isinstance(names, list) and names == sorted(set(names))
                and all(root_name(n) for n in names), "bad or duplicate compiled root")
        require(p not in no_tests or not names, "no-test package has roots")
    return roster

def source_registry(meta, observed, mode):
    """Exact roots from the actual cmd/go synthetic main source, not test execution."""
    require(mode in ("split", "whole") and isinstance(meta, dict)
            and all(type(v) is bool for v in meta.values()), "bad source package metadata")
    require(isinstance(observed, dict) and set(observed) == set(meta), "incomplete source registry")
    roots = {}
    for p, row in observed.items():
        require(isinstance(row, dict) and set(row) == {"roots", "tests", "fuzz", "examples", "benchmarks", "custom"}
                and type(row["custom"]) is bool, "bad generated source registry")
        require(mode == "whole" or not row["custom"], "custom TestMain requires whole-process source review")
        for field, prefix in (("tests", "Test"), ("fuzz", "Fuzz"), ("examples", "Example"), ("benchmarks", "Benchmark")):
            values = row[field]
            require(isinstance(values, list) and all(go_identifier(n) and n.startswith(prefix) for n in values)
                    and len(values) == len(set(values)), "bad generated source registry group")
        names = row["tests"] + row["fuzz"] + row["examples"]
        require(row["roots"] == sorted(set(names)) and len(names) == len(set(names)),
                "generated source registry root mismatch")
        require(not meta[p] or (not row["custom"] and not names and not row["benchmarks"]),
                "generated source registry on no-test package")
        roots[p] = row["roots"]
    return checked_roster({"packages": sorted(meta), "roots": roots,
                           "no_tests": sorted(p for p, no in meta.items() if no)})

def discover_list(meta, rows):
    """Parse actual go test -json -list output. No unknown nonempty lines.
    meta: import path -> true iff go list reports zero selected TestGoFiles and XTestGoFiles.
    Actual source registry and custom-entrypoint guard precede this invocation.
    """
    require(isinstance(meta, dict) and all(type(v) is bool for v in meta.values()), "bad compiled package metadata")
    names = {p: [] for p in meta}
    starts, ends = collections.Counter(), collections.Counter()
    for r in rows:
        a = r.get("Action")
        p = r.get("Package")
        if a == "build-output":
            require(not r.get("Test") and isinstance(r.get("ImportPath"), str), "bad build output")
            continue
        require(p in meta and "Test" not in r, "unexpected listing event")
        require(not ends[p], "listing event after package completion")
        if a == "start":
            starts[p] += 1
            require(starts[p] == 1, "duplicate package listing")
        elif a == "output":
            require(starts[p] == 1, "listing output before start")
            line = r.get("Output")
            require(isinstance(line, str) and line.endswith("\n") and line.count("\n") == 1, "bad listing output")
            line = line[:-1]
            if root_name(line):
                require(not meta[p], "test root from no-test package")
                names[p].append(line)
            else:
                # cmd/go summary is not a root. Exact package name retained,
                # no arbitrary stdout/initialization text silently discarded.
                summary = (r"\?\s+" + re.escape(p) + r"\s+\[no test files\]" if meta[p] else
                           r"ok\s+" + re.escape(p) + r"\s+[0-9]+(?:\.[0-9]+)?s")
                require(bool(re.fullmatch(summary, line)), "unrecognized listing output")
        elif a in ("pass", "skip"):
            require(starts[p] == 1 and a == ("skip" if meta[p] else "pass"), "wrong listing terminal")
            ends[p] += 1
        else:
            raise ValueError("unsupported/failing list action")
    require(starts == ends == collections.Counter({p: 1 for p in meta}), "incomplete listing")
    require(all(len(ns) == len(set(ns)) for ns in names.values()), "duplicate compiled root")
    return checked_roster({"packages": sorted(meta), "roots": {p: sorted(ns) for p, ns in names.items()},
                           "no_tests": sorted(p for p, no in meta.items() if no)})

def event_mode(event, ref):
    if event in ("pull_request", "merge_group"):
        return "split"
    if event == "workflow_dispatch" or (event == "push" and ref == "refs/heads/main"):
        return "whole"
    raise ValueError("unexpected Core Go qualification event")

def split(roster, mode):
    checked_roster(roster)
    require(mode in ("split", "whole"), "unknown run mode")
    result = [{}, {}, {}]
    for p, names in roster["roots"].items():
        if mode == "whole" or p != COMPILER:
            result[0][p] = list(names)
            continue
        for i in range(3):
            result[i][p] = []
        for n in names:
            key = hashlib.sha256((p + "\0" + n).encode("utf-8")).digest()
            result[int.from_bytes(key[:4], "big") % 3][p].append(n)
        require(all(result[i][p] for i in range(3)), "empty split compiler shard")
    return result

def flatten(mapping):
    return sorted([p, n] for p, names in mapping.items() for n in names)

def exact_selector(names):
    require(names == sorted(set(names)) and names and all(root_name(n) for n in names), "invalid exact selector")
    selector = "^(" + "|".join(names) + ")$"
    require(len(selector.encode("utf-8")) <= MAX_WIRE, "exact selector too large")
    return selector

def check_actual(mapping, no_tests, rows):
    """Verify exactly assigned roots and all observed descendant outcomes."""
    expected = {(p, n) for p, names in mapping.items() for n in names}
    starts, ends, runs, passes = (collections.Counter() for _ in range(4))
    observed = set()
    for r in rows:
        a, p, test = r.get("Action"), r.get("Package"), r.get("Test")
        if a == "build-output":
            require(test is None and isinstance(r.get("ImportPath"), str), "bad build-output row")
            continue
        require(p in mapping and not ends[p], "unexpected package/action after terminal")
        if test is None:
            if a == "start":
                starts[p] += 1
                require(starts[p] == 1, "duplicate package start")
            elif a in ("pass", "skip"):
                require(starts[p] == 1 and a == ("skip" if p in no_tests else "pass"), "wrong package terminal")
                ends[p] += 1
            else:
                require(starts[p] == 1 and a == "output", "bad package event")
            continue
        require(isinstance(test, str) and test and starts[p] == 1 and p not in no_tests, "bad test event")
        require((p, test.split("/", 1)[0]) in expected, "unexpected test root")
        k = (p, test)
        observed.add(k)
        if a == "run":
            runs[k] += 1
            require(runs[k] == 1, "duplicate test run")
        elif a == "pass":
            require(runs[k] == 1 and not passes[k], "pass without unique run")
            passes[k] += 1
        else:
            if a == "skip":
                raise ValueError(f"unexpected skipped Go test package={p!r} test={test!r} action=skip")
            require(a in ("pause", "cont", "output"), "skipped/failed/unsupported test event")
    require(starts == ends == collections.Counter({p: 1 for p in mapping}), "incomplete package completion")
    require(runs == passes and observed == set(runs) == set(passes),
            "incomplete observed descendant/root pass census")
    actual = sorted([p, n] for p, n in runs if "/" not in n)
    require(actual == sorted([p, n] for p, n in expected), "missing assigned test root")
    return actual

def pack_roster(roster):
    checked_roster(roster)
    raw = canonical(roster)
    require(len(raw) <= MAX_RAW, "roster too large")
    wire = base64.b64encode(zlib.compress(raw, 9)).decode("ascii")
    require(len(wire) <= MAX_WIRE, "encoded roster too large")
    return wire

def unpack_roster(wire):
    require(isinstance(wire, str) and len(wire) <= MAX_WIRE, "bad encoded roster")
    raw = base64.b64decode(wire, validate=True)
    d = zlib.decompressobj()
    data = d.decompress(raw, MAX_RAW + 1)
    require(len(data) <= MAX_RAW and d.eof and not d.unused_data and not d.unconsumed_tail,
            "bad bounded roster compression")
    roster = json.loads(data)
    require(canonical(roster) == data, "noncanonical roster")
    checked_roster(roster)
    require(pack_roster(roster) == wire, "noncanonical roster wire")
    return roster

def receipt(roster, mode, role, identity, source_sha256, rows):
    require(isinstance(source_sha256, str) and HEX.fullmatch(source_sha256), "bad source census digest")
    require(role in ROLES, "unknown shard")
    parts = split(roster, mode)
    i = ROLES.index(role)
    actual = check_actual(parts[i], set(roster["no_tests"]), rows)
    return {"schema": SCHEMA, "algorithm": ALGORITHM, "role": role, "mode": mode,
            "identity": identity, "source_sha256": source_sha256, "roster_sha256": sha(roster),
            "count": sum(len(v) for v in roster["roots"].values()),
            "parts_count": [len(flatten(p)) for p in parts],
            "parts_sha256": [sha(flatten(p)) for p in parts],
            "actual_count": len(actual), "actual_sha256": sha(actual),
            "packages_sha256": sha(sorted(parts[i])), "skip_count": 0}

def receipt_from_wire(wire):
    require(isinstance(wire, str) and len(wire) <= MAX_WIRE, "bad bounded receipt")
    value = json.loads(wire)
    require(isinstance(value, dict) and canonical(value) == wire.encode("ascii"),
            "noncanonical Core Go root receipt")
    return value


def gate(roster_wire, receipts, mode, identity):
    roster = unpack_roster(roster_wire)
    require(isinstance(identity, dict) and set(identity) == {"commit", "tree", "compiler"}
            and bool(OID.fullmatch(identity["commit"])) and bool(OID.fullmatch(identity["tree"]))
            and bool(HEX.fullmatch(identity["compiler"])), "bad required identity")
    parts = split(roster, mode)
    union = [r for p in parts for r in flatten(p)]
    require(sorted(union) == flatten(roster["roots"]) and len({tuple(x) for x in union}) == len(union),
            "partition does not form exact disjoint union")
    require(isinstance(receipts, list) and len(receipts) == 3, "wrong receipt count")
    require(all(isinstance(r, dict) for r in receipts), "invalid receipts")
    require([r.get("role") for r in receipts] == list(ROLES), "wrong or duplicate shard receipt")
    source_sha256 = receipts[0].get("source_sha256")
    require(isinstance(source_sha256, str) and HEX.fullmatch(source_sha256), "bad actual source census digest")
    for i, r in enumerate(receipts):
        expected = {"schema": SCHEMA, "algorithm": ALGORITHM, "role": ROLES[i], "mode": mode,
                    "identity": identity, "source_sha256": source_sha256,
                    "roster_sha256": sha(roster), "count": len(union),
                    "parts_count": [len(flatten(p)) for p in parts],
                    "parts_sha256": [sha(flatten(p)) for p in parts],
                    "actual_count": len(flatten(parts[i])), "actual_sha256": sha(flatten(parts[i])),
                    "packages_sha256": sha(sorted(parts[i])), "skip_count": 0}
        require(type(r.get("actual_count")) is int and type(r.get("skip_count")) is int
                and type(r.get("count")) is int and all(type(n) is int for n in r.get("parts_count", []))
                and r == expected, "wrong actual shard receipt")
    return {"roots": len(union), "skipped": 0, "parts": [len(flatten(p)) for p in parts]}
