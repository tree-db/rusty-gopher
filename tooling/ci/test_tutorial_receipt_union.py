import copy
import hashlib
from importlib.util import module_from_spec, spec_from_file_location
from pathlib import Path
import sys
import unittest

_sibling_spec = spec_from_file_location("tutorial_receipt_union", Path(__file__).with_name("tutorial_receipt_union.py"))
assert _sibling_spec is not None and _sibling_spec.loader is not None
_sibling = module_from_spec(_sibling_spec)
_sibling_spec.loader.exec_module(_sibling)
sys.modules[_sibling_spec.name] = _sibling

from tutorial_receipt_union import PIN, SCHEMA, no_duplicate_json_keys, source_index, union


class SyntheticReceipts(unittest.TestCase):
    def setUp(self):
        self.identity = dict(commit="1"*40, tree="2"*40, compiler_sha256="3"*64)
        self.p = {**self.identity, "upstream": PIN, "profile": "default",
                  "go": "go1.26.3 linux/amd64", "rust": "1.93.1 x86_64-unknown-linux-gnu"}
        self.raw = b"MOCK ONLY\n"
        self.blob = hashlib.sha1(f"blob {len(self.raw)}\0".encode()+self.raw).hexdigest()
        self.index = [{"path":f"examples/mock-{n}/mock-{n}.go", "sha":self.blob, "size":len(self.raw)}
                      for n in range(84)]
        self.index.append({"path":"examples/testing-and-benchmarking/main_test.go",
                           "sha":self.blob, "size":len(self.raw)})
        self.r = self.record("mock-0", "first")

    @staticmethod
    def stream(raw):
        return dict(hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest())

    def record(self, slug, workload):
        path = "examples/testing-and-benchmarking/main_test.go" if slug == "testing-and-benchmarking" else (
               f"examples/{slug}/{slug}.go")
        return dict(lesson=slug, workload=workload, source_path=path, source_blob=self.blob,
                    source_hex=self.raw.hex(), outcomes={p:dict(exit=0,
                    stdout=self.stream(b"synthetic stdout\n"), stderr=self.stream(b""))
                    for p in ("go", "debug", "release")})

    def bundle(self, *records):
        return dict(schema=SCHEMA, provenance=self.p.copy(), records=list(records))

    def qualify(self, *bundles):
        return union(self.index, bundles, **self.identity)

    def test_deduplicates_lesson_not_workloads(self):
        out = self.qualify(self.bundle(self.r), self.bundle(self.record("mock-0","second"),
                            self.record("mock-1","first")))
        self.assertEqual(out["cohort"], 85)
        self.assertEqual(out["scope"], "default-zero-exit-byte-exact-command")
        self.assertEqual(out["execution_scope"], "may-span-executions")
        self.assertEqual(out["distinct_matched_default_exact_lessons"], 2)
        self.assertEqual(out["matched_workloads"], 3)
        self.assertEqual(out["matched_default_exact_lessons"], ["mock-0","mock-1"])

    def test_rejects_stale_provenance(self):
        for key in ("compiler_sha256", "tree", "commit", "upstream", "profile", "rust"):
            b = self.bundle(self.r)
            b["provenance"][key] = "stale"
            with self.subTest(key=key), self.assertRaisesRegex(ValueError,"provenance"):
                self.qualify(b)

    def test_rejects_duplicate_workload_and_duplicate_json_key(self):
        with self.assertRaisesRegex(ValueError,"duplicate workload"):
            self.qualify(self.bundle(self.r), self.bundle(copy.deepcopy(self.r)))
        with self.assertRaisesRegex(ValueError,"duplicate JSON key"):
            no_duplicate_json_keys([("source","a"),("source","b")])

    def test_rejects_changed_source_identity_or_bytes(self):
        for key, change, diag in [("source_path","examples/mock-2/mock-2.go","identity"),
                                  ("source_blob","e"*40,"identity"),("source_hex",(b"X"+self.raw[1:]).hex(),"bytes")]:
            r = copy.deepcopy(self.r)
            r[key] = change
            with self.subTest(key=key), self.assertRaisesRegex(ValueError,diag):
                self.qualify(self.bundle(r))

    def test_rejects_unknown_id_and_test_only_source(self):
        with self.assertRaisesRegex(ValueError,"unknown lesson"):
            self.qualify(self.bundle(self.record("mock-99","first")))
        with self.assertRaisesRegex(ValueError,"test-only"):
            self.qualify(self.bundle(self.record("testing-and-benchmarking","first")))

    def test_stock_profile_cannot_count_opt_in_json_even_when_streams_match(self):
        self.index[2]["path"] = "examples/json/json.go"
        r = self.record("json", "first")
        with self.assertRaisesRegex(ValueError, "opt-in Go experiment"):
            self.qualify(self.bundle(r))

    def test_embed_cannot_count_without_pinned_assets_even_when_go_and_streams_match(self):
        self.index[2]["path"] = "examples/embed-directive/embed-directive.go"
        r = self.record("embed-directive", "first")
        altered = self.stream(b"same altered asset reported by all three processes\n")
        for outcome in r["outcomes"].values():
            outcome["stdout"] = altered
        with self.assertRaisesRegex(ValueError, "pinned auxiliary assets"):
            self.qualify(self.bundle(r))

    def test_rejects_bad_digest_and_even_valid_unequal_output(self):
        r = copy.deepcopy(self.r)
        r["outcomes"]["debug"]["stderr"]["sha256"] = "a"*64
        with self.assertRaisesRegex(ValueError,"output digest"):
            self.qualify(self.bundle(r))
        r["outcomes"]["debug"]["stderr"] = self.stream(b"changed but correctly hashed\n")
        with self.assertRaisesRegex(ValueError,"streams differ"):
            self.qualify(self.bundle(r))

    def test_rejects_missing_profile_and_nonzero_return(self):
        r = copy.deepcopy(self.r)
        del r["outcomes"]["release"]
        with self.assertRaisesRegex(ValueError,"expected Go"):
            self.qualify(self.bundle(r))
        r = copy.deepcopy(self.r)
        for x in r["outcomes"].values():
            x["exit"] = 1
        with self.assertRaisesRegex(ValueError,"not a successful"):
            self.qualify(self.bundle(r))

    def test_cannot_shrink_or_duplicate_denominator(self):
        with self.assertRaisesRegex(ValueError,"full 85"):
            source_index(self.index[:-1])
        altered = copy.deepcopy(self.index)
        altered[1] = altered[0]
        with self.assertRaisesRegex(ValueError,"duplicate source-index"):
            source_index(altered)


if __name__ == "__main__":
    unittest.main()
