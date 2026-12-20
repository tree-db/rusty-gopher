from contextlib import redirect_stderr, redirect_stdout
import copy
import hashlib
import io
import json
from importlib.util import module_from_spec, spec_from_file_location
from pathlib import Path
import sys
import unittest
from unittest import mock

_sibling_spec = spec_from_file_location("tutorial_pure_batch_receipts", Path(__file__).with_name("tutorial_pure_batch_receipts.py"))
assert _sibling_spec is not None and _sibling_spec.loader is not None
_sibling = module_from_spec(_sibling_spec)
_sibling_spec.loader.exec_module(_sibling)
sys.modules[_sibling_spec.name] = _sibling

from tutorial_pure_batch_receipts import BATCH_SCHEMA, UPSTREAM_TREE, inspect_batch
from tutorial_receipt_union import PIN, git_blob_id


class PureBatch(unittest.TestCase):
    def setUp(self):
        self.source = b"metadata only"
        blob = git_blob_id(self.source)
        sh = hashlib.sha256(self.source).hexdigest()
        self.index = [{"path":f"examples/mock-{n}/mock-{n}.go", "sha":blob, "size":len(self.source)}
                      for n in range(85)]
        self.expected = {"commit":"1"*40, "tree":"2"*40, "compiler_sha256":"3"*64}
        self.link = {"compiler-commit":"1"*40, "compiler-tree":"2"*40, "compiler-sha256":"3"*64}
        self.summary = {"schema":BATCH_SCHEMA, "upstream_commit":PIN, "upstream_tree":UPSTREAM_TREE,
                        "compiler_sha256":"3"*64, "compiler_commit":"1"*40, "compiler_tree":"2"*40,
                        "compiler_unchanged":True, "profile":"default",
                        "go":"go version go1.26.3 linux/amd64",
                        "rust":"rustc 1.93.1 (mock)\nhost: x86_64-unknown-linux-gnu",
                        "counts":{"verified":1}, "selected":["mock-0"]}
        self.streams = {("mock-0",p,s): b"mock output\n" if s=="stdout" else b""
                        for p in ("go","debug","release") for s in ("stdout","stderr")}
        common = {"id":"mock-0", "go_path":self.index[0]["path"], "git_blob":blob,
                  "go_sha256":sh, "profile":"default"}
        outcomes = {p: {"exit":0, **{s+"_sha256":hashlib.sha256(self.streams[("mock-0",p,s)]).hexdigest()
                                    for s in ("stdout","stderr")}} for p in ("go","debug","release")}
        self.rows = [{**common, "status":"verified", "compiler_sha256":"3"*64,
                      "compiler_commit":"1"*40, "compiler_tree":"2"*40,
                      "admission":{**common,"status":"admitted","exit":0},
                      "native":{**common,"stage":"runtime","status":"verified","outcomes":outcomes}}]

    def inspect(self, linkage, expected=None, *, bind=True, ledger=None):
        encoded = b"".join((json.dumps(row, sort_keys=True) + "\n").encode() for row in self.rows)
        if bind:
            self.summary["results_sha256"] = hashlib.sha256(encoded).hexdigest()
        return inspect_batch(self.index, self.summary, encoded if ledger is None else ledger,
                             lambda _: self.source, lambda n,p,s:self.streams.get((n,p,s)), linkage,
                             expected=self.expected if expected is None else expected,
                             allowlist="default mock-0\nheap mock-1\n")

    def test_export_two_validated_shards_and_feed_standalone_union(self):
        union_module = sys.modules["tutorial_receipt_union"]
        root = Path("/mock-artifact")
        options = ["--commit", self.expected["commit"], "--tree", self.expected["tree"],
                   "--compiler-sha256", self.expected["compiler_sha256"]]

        def export(name, *, qualified=True):
            ledger_rows = copy.deepcopy(self.rows)
            row = ledger_rows[0]
            for node in (row, row["admission"], row["native"]):
                node.update(id=name, go_path=f"examples/{name}/{name}.go")
            ledger = (json.dumps(row, sort_keys=True) + "\n").encode()
            summary = {**self.summary, "selected":[name], "results_sha256":hashlib.sha256(ledger).hexdigest()}
            if not qualified:
                del summary["results_sha256"]
            def contained(_, path, limit=None):
                if path == "summary.json":
                    return json.dumps(summary).encode()
                if path == "results.jsonl":
                    return ledger
                if path in self.link:
                    return self.link[path].encode()
                if path.startswith("transcripts/"):
                    return b"mock output\n" if path.endswith(".stdout") else b""
                return self.source
            output = io.StringIO()
            with (mock.patch.object(sys, "argv", ["producer", str(root), "/mock-source", "--emit-bundle", *options]),
                  mock.patch.object(Path, "resolve", lambda self, **_: self),
                  mock.patch.object(Path, "is_dir", return_value=False),
                  mock.patch.object(Path, "exists", lambda path: path.name in self.link),
                  mock.patch.object(Path, "read_bytes", return_value=b"mock index bytes"),
                  mock.patch.object(Path, "read_text", return_value=f"default {name}\n"),
                  mock.patch.object(_sibling, "read_frozen_index", return_value=self.index),
                  mock.patch.object(_sibling, "contained_bytes", side_effect=contained),
                  redirect_stdout(output), redirect_stderr(io.StringIO())):
                if qualified:
                    _sibling.main()
                else:
                    with self.assertRaises(SystemExit) as raised:
                        _sibling.main()
                    self.assertEqual(raised.exception.code, 2)
            return output.getvalue()

        exports = {"1.json":export("mock-0"), "2.json":export("mock-1")}
        self.assertEqual(export("mock-0", qualified=False), "")
        output = io.StringIO()
        with (mock.patch.object(sys, "argv", ["union", *options, *exports]),
              mock.patch.object(Path, "read_bytes", lambda path: exports.get(path.name, "").encode()),
              mock.patch.object(union_module, "read_frozen_index", return_value=self.index),
              redirect_stdout(output)):
            union_module.main()
        result = json.loads(output.getvalue())
        self.assertEqual(result["cohort"], 85)
        self.assertEqual(result["matched_default_exact_lessons"], ["mock-0", "mock-1"])

    def test_accepts_current_pure_batch_with_machine_linkage(self):
        result, bundle = self.inspect(self.link)
        self.assertEqual(result["inspected_exact_source_and_streams"], ["mock-0"])
        self.assertEqual(result["count_blockers"], [])
        self.assertEqual(result["scope"], "default-zero-exit-byte-exact-command")
        # Preserve the legacy key while describing what provenance it actually verifies.
        self.assertEqual(result["same_run_union"]["execution_scope"], "may-span-executions")
        self.assertEqual(result["same_run_union"]["distinct_matched_default_exact_lessons"], 1)
        self.assertEqual(bundle["records"][0]["workload"], "pure-batch-no-input")

    def test_legacy_bytes_are_read_but_missing_tree_blocks_count(self):
        partial = dict(self.link)
        del partial["compiler-tree"]
        result, bundle = self.inspect(partial)
        self.assertEqual(result["count_blockers"], ["missing producer field: compiler-tree"])
        self.assertEqual(result["inspected_exact_source_and_streams"], ["mock-0"])
        self.assertNotIn("same_run_union", result)
        self.assertIsNone(bundle)

    def test_legacy_receipt_without_bound_ledger_is_inspection_only(self):
        del self.rows[0]["compiler_sha256"]
        result, bundle = self.inspect(self.link, bind=False)
        self.assertEqual(result["count_blockers"], ["missing producer field: results_sha256"])
        self.assertEqual(result["inspected_exact_source_and_streams"], ["mock-0"])
        self.assertIsNone(bundle)

    def test_stale_ledger_and_transcripts_fail_under_current_summary(self):
        self.inspect(self.link)
        self.rows[0]["compiler_sha256"] = "e"*64
        for key in list(self.streams):
            if key[-1] == "stdout":
                self.streams[key] = b"older compiler output\n"
                self.rows[0]["native"]["outcomes"][key[1]]["stdout_sha256"] = hashlib.sha256(
                    self.streams[key]).hexdigest()
        with self.assertRaisesRegex(ValueError, "results ledger digest mismatch"):
            self.inspect(self.link, bind=False)
        with self.assertRaisesRegex(ValueError, "stale ledger compiler SHA256"):
            self.inspect(self.link)

    def test_indexed_heap_and_unlisted_commands_are_not_default(self):
        for slug in ("mock-1", "mock-2"):
            with self.subTest(slug=slug), self.assertRaisesRegex(ValueError, "outside default"):
                self.summary["selected"] = [slug]
                self.inspect(self.link)

    def test_identical_compiler_binary_from_other_checkout_does_not_count(self):
        for field in ("compiler_commit", "compiler_tree"):
            with self.subTest(field=field):
                original = self.summary[field]
                self.summary[field] = self.rows[0][field] = "e"*40
                with self.assertRaisesRegex(ValueError, "batch receipt disagrees"):
                    self.inspect(self.link)
                self.summary[field] = original
                with self.assertRaisesRegex(ValueError, "stale ledger checkout"):
                    self.inspect(self.link)
                self.rows[0][field] = original

    def test_batch_without_checkout_binding_is_inspection_only(self):
        for field in ("compiler_commit", "compiler_tree"):
            del self.summary[field]
            del self.rows[0][field]
        result, bundle = self.inspect(self.link)
        self.assertEqual(result["count_blockers"], [
            "missing batch checkout field: compiler-commit", "missing batch checkout field: compiler-tree"])
        self.assertIsNone(bundle)

    def test_missing_trusted_expected_identity_blocks_count(self):
        result, bundle = self.inspect(self.link, {})
        self.assertEqual(set(result["count_blockers"]),
                         {"missing trusted expected "+x for x in ("commit","tree","compiler_sha256")})
        self.assertIsNone(bundle)

    def test_cross_run_machine_linkage_and_compiler_mismatch_rejected(self):
        for field in ("compiler-commit", "compiler-tree", "compiler-sha256"):
            old = dict(self.link)
            old[field] = "e" * (64 if field == "compiler-sha256" else 40)
            with self.subTest(field=field), self.assertRaisesRegex(ValueError, "mismatched producer"):
                self.inspect(old)
        self.summary["compiler_sha256"] = "e"*64
        with self.assertRaisesRegex(ValueError,"stale pure-batch compiler"):
            self.inspect(self.link)

    def test_missing_stream_or_receipt_digest_mismatch_rejected_even_without_linkage(self):
        key = ("mock-0","debug","stdout")
        del self.streams[key]
        with self.assertRaisesRegex(ValueError,"missing or oversized raw"):
            self.inspect({})
        self.streams[key] = b"changed"
        with self.assertRaisesRegex(ValueError,"differs from emitted digest"):
            self.inspect({})

    def test_duplicate_lesson_missing_profile_and_source_changes_rejected(self):
        self.rows += copy.deepcopy(self.rows)
        with self.assertRaisesRegex(ValueError,"incomplete pure-batch inventory"):
            self.inspect({})
        self.rows.pop()
        del self.rows[0]["native"]["outcomes"]["release"]
        with self.assertRaisesRegex(ValueError,"missing Go"):
            self.inspect({})
        self.source = b"same length!!"
        with self.assertRaisesRegex(ValueError,"changed original source"):
            self.inspect({})


if __name__ == "__main__":
    unittest.main()
