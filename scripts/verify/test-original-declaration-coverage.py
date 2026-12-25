"""Neutral physical receipt correlation tests, not compiler/runtime claims.

The temporary text and receipts below are explicitly constructed unit
test data. They test the independent downstream verifier's owner/source
correlation and status accounting, never stand in for actual transpiler
emission, resource behavior or Go/Rust application execution.
"""
import hashlib
import importlib.util
from pathlib import Path
import tempfile
import unittest

SPEC = importlib.util.spec_from_file_location(
    "original_declaration_coverage_unit",
    Path(__file__).with_name("verify-original-declaration-coverage.py"),
)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)
verify = MODULE.verify_original_declaration_coverage

PACKAGE = "example.invalid/boundary"
GO_FILE = "owned/owners.go"
RUST_COUNTERPART = "src/go/owned/owners.rs"
LEFT = "go.method/v1:" + PACKAGE + "#Left.Read"
RIGHT = "go.method/v1:" + PACKAGE + "#Right.Read"
FOLD = "go.func/v1:" + PACKAGE + "#fold"
ABSENT = "go.func/v1:" + PACKAGE + "#absent"
BRIDGE_ONLY = "go.func/v1:" + PACKAGE + "#bridgeOnly"
TYPE_LEFT = "go.type/v1:" + PACKAGE + "#Left"
TYPE_RIGHT = "go.type/v1:" + PACKAGE + "#Right"
ORIGINAL_LINES = [
    (TYPE_LEFT, "type", b"Left struct{}", b"type Left struct{}"),
    (TYPE_RIGHT, "type", b"Right struct{}", b"type Right struct{}"),
    (LEFT, "method", b"func (r *Left) Read() int { return 1 }", b"func (r *Left) Read() int { return 1 }"),
    (RIGHT, "method", b"func (r *Right) Read() int { return 2 }", b"func (r *Right) Read() int { return 2 }"),
    (FOLD, "function", b"func fold(x int) int { return x + 1 }", b"func fold(x int) int { return x + 1 }"),
    (ABSENT, "function", b"func absent() int { return 0 }", b"func absent() int { return 0 }"),
    (BRIDGE_ONLY, "function", b"func bridgeOnly() int { return 7 }", b"func bridgeOnly() int { return 7 }"),
]
ORIGINAL = b"package owned\n\n" + b"\n".join(row[3] for row in ORIGINAL_LINES) + b"\n"


def sha(data):
    return hashlib.sha256(data).hexdigest()


class CoverageFixture:
    def __init__(self, directory):
        base = Path(directory).resolve()
        self.source = base / "original"
        self.generated = base / "generated"
        self.hand = base / "hand_inputs"
        for p in (self.source, self.generated, self.hand):
            p.mkdir()
        self.write(self.source, GO_FILE, ORIGINAL)
        self.declarations = []
        for key, kind, original, _ in ORIGINAL_LINES:
            start = ORIGINAL.index(original)
            self.declarations.append({
                "id": key, "kind": kind, "go_package": PACKAGE,
                "go_file": GO_FILE, "go_sha256": sha(ORIGINAL),
                "declaration_start": start, "declaration_end": start+len(original),
                "declaration_sha256": sha(original),
            })
        self.by_id = {d["id"]: d for d in self.declarations}
        self.counterparts = {GO_FILE: RUST_COUNTERPART}
        self.range_files = []
        self.ownership = []
        prefix = b"// Neutral structural Go counterpart unit text.\n"
        # Two different original nominal receiver methods share the
        # same name and original Go file, but their stable owners and
        # separate handwritten snapshots/wrappers must never merge.
        counterpart_rows = [
            (LEFT, "generated_abi_bridge", b"pub fn left_read_bridge() -> i64 { 1 }\n"),
            (RIGHT, "generated_abi_bridge", b"pub fn right_read_bridge() -> i64 { 2 }\n"),
            (FOLD, "generated_body", b"pub fn fold_generated(x: i64) -> i64 { x + 1 }\n"),
            (FOLD, "generated_body", b"pub fn fold_second_instance(x: i64) -> i64 { x + 1 }\n"),
            (BRIDGE_ONLY, "generated_abi_bridge", b"pub fn bridge_only() -> i64 { 7 }\n"),
        ]
        raw = bytearray(prefix)
        ranges = []
        for key, role, data in counterpart_rows:
            start = len(raw)
            raw.extend(data)
            ranges.append(self.mapped(key, role, start, len(raw)))
        self.add_emitted(RUST_COUNTERPART, bytes(raw), ranges, "go_counterpart", PACKAGE,
                         GO_FILE, sha(ORIGINAL), input_role="production")
        for label, key, value in (("left", LEFT, 1), ("right", RIGHT, 2)):
            input_name = "manual/" + label + ".rs"
            hand = ("pub fn invoke() -> i64 { %d }\n" % value).encode()
            wrapper = ("pub fn bridge() -> i64 { source::invoke() } // %s\n" % label).encode()
            self.write(self.hand, input_name, hand)
            self.add_emitted("src/" + label + "_snapshot.rs", hand,
                             [self.mapped(key, "handwritten_adapter", 0, len(hand))],
                             "manual_snapshot", key, input_name, sha(hand))
            self.add_emitted("src/" + label + "_wrapper.rs", wrapper,
                             [self.mapped(key, "generated_abi_bridge", 0, len(wrapper))],
                             "manual_wrapper", key, input_name, sha(hand))

    @staticmethod
    def write(root, name, data):
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)

    def mapped(self, key, role, low, high):
        d = self.by_id[key]
        return {
            "rust_start": low, "rust_end": high, "declaration_id": key,
            "go_file": d["go_file"], "go_start": d["declaration_start"],
            "go_end": d["declaration_end"], "go_sha256": d["go_sha256"],
            "ownership": role,
        }

    def add_emitted(self, path, raw, ranges, role, owner, input_name, input_digest, input_role=None):
        self.write(self.generated, path, raw)
        self.range_files.append({"path": path, "sha256": sha(raw), "ranges": ranges})
        row = {"path": path, "role": role, "owner": owner, "input": input_name,
               "input_sha256": input_digest, "bytes": len(raw), "sha256": sha(raw)}
        if input_role is not None:
            row["input_role"] = input_role
        self.ownership.append(row)

    def verify(self):
        return verify(self.source, self.generated, self.declarations, self.counterparts,
                      self.range_files, self.ownership, self.hand)

    def file_row(self, name):
        return next(x for x in self.range_files if x["path"] == name)

    def owned(self, name):
        return next(x for x in self.ownership if x["path"] == name)


class PhysicalCoverageTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.fixture = CoverageFixture(self.tmp.name)

    def test_distinct_same_named_resource_methods_and_generated_body(self):
        proof = self.fixture.verify()
        rows = {x["id"]: x for x in proof["original_declarations"]}
        self.assertEqual(rows[LEFT]["physical_body_status"], "manual_implementation_with_bridge")
        self.assertEqual(rows[RIGHT]["physical_body_status"], "manual_implementation_with_bridge")
        self.assertEqual(len(rows[LEFT]["physical_ranges"]), 3)
        self.assertEqual(len(rows[RIGHT]["physical_ranges"]), 3)
        self.assertEqual(rows[FOLD]["physical_body_status"], "generated_body")
        self.assertEqual(len(rows[FOLD]["physical_ranges"]), 2)
        self.assertEqual(rows[ABSENT]["physical_body_status"], "body_mapping_not_observed")
        self.assertFalse(rows[ABSENT]["implementation_coverage"])
        self.assertEqual(rows[BRIDGE_ONLY]["physical_body_status"], "bridge_only_not_implementation")
        self.assertFalse(rows[BRIDGE_ONLY]["implementation_coverage"])
        self.assertEqual(rows[TYPE_LEFT]["physical_body_status"], "source_type_metadata_only")
        self.assertEqual(rows[TYPE_RIGHT]["physical_body_status"], "source_type_metadata_only")
        self.assertEqual(proof["original_callable_declarations"], 5)
        self.assertEqual(proof["original_covered_callable_declarations"], 3)
        self.assertEqual(proof["original_covered_declarations"], 3)
        self.assertFalse(proof["runtime_or_reachability_claim"])
        self.assertFalse(proof["source_or_provider_grant"])

    def test_same_method_name_cannot_swap_manual_owner(self):
        # Same stable function suffix, same physical Go file, actual
        # distinct nominal receiver identity and source region.
        self.fixture.owned("src/left_wrapper.rs")["owner"] = RIGHT
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_same_method_name_cannot_swap_original_declaration_range(self):
        row = self.fixture.file_row("src/left_snapshot.rs")["ranges"][0]
        row["declaration_id"] = RIGHT
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_stale_original_handwritten_bytes_refuse(self):
        self.fixture.write(self.fixture.hand, "manual/left.rs", b"pub fn invoke() -> i64 { 99 }\n")
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_manual_shell_is_not_generated_body(self):
        row = self.fixture.file_row(RUST_COUNTERPART)["ranges"][0]
        row["ownership"] = "generated_body"
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_wrong_original_source_span_refuses_even_same_file_hash(self):
        row = self.fixture.file_row("src/right_wrapper.rs")["ranges"][0]
        row["go_start"] += 1
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_overlapping_physical_original_body_ranges_refuse(self):
        rows = self.fixture.file_row(RUST_COUNTERPART)["ranges"]
        rows[1]["rust_start"] = rows[0]["rust_end"] - 1
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_missing_manual_pair_is_not_an_implementation(self):
        self.fixture.range_files.remove(self.fixture.file_row("src/left_wrapper.rs"))
        with self.assertRaises(ValueError):
            self.fixture.verify()

    def test_shell_without_any_manual_physical_mapping_remains_unproven(self):
        for name in ("src/left_wrapper.rs", "src/left_snapshot.rs"):
            self.fixture.range_files.remove(self.fixture.file_row(name))
        proof = self.fixture.verify()
        row = next(x for x in proof["original_declarations"] if x["id"] == LEFT)
        self.assertEqual(row["physical_body_status"], "bridge_only_not_implementation")
        self.assertFalse(row["implementation_coverage"])
        self.assertEqual(proof["original_covered_callable_declarations"], 2)

    def test_original_type_metadata_is_not_a_callable(self):
        row = self.fixture.file_row(RUST_COUNTERPART)["ranges"][0]
        dec = self.fixture.by_id[TYPE_LEFT]
        row["declaration_id"] = TYPE_LEFT
        row["go_start"] = dec["declaration_start"]
        row["go_end"] = dec["declaration_end"]
        with self.assertRaises(ValueError):
            self.fixture.verify()


if __name__ == "__main__":
    unittest.main()
