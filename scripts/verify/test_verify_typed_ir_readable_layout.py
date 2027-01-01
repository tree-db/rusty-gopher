#!/usr/bin/env python3
"""Copied receipt controls for the independent readable layout gate."""
import copy
import json
from pathlib import Path
import runpy
import tempfile
import unittest

helpers = runpy.run_path(str(Path(__file__).with_name("verify-typed-ir-readable.py")))
verify = helpers["verify_readable_layout"]
require_linked = helpers["require_readable_linked_wrappers"]


class ReadableReceiptTest(unittest.TestCase):
    def test_actual_layout_receipt(self):
        manifest = {"files": [{"go": "main.go", "rust": "src/go/main.rs",
                              "package": "example.test/main"}]}
        receipt = {"schema": "go2rust-rust-layout/v1", "layout": "readable",
                   "packages": [{"go_package": "example.test/main", "rust_module": "entry"}],
                   "files": [{"go": "main.go", "rust": "src/go/main.rs",
                              "go_package": "example.test/main", "rust_module": "entry::main"}]}
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            path = root / "go2rust-rust-layout.json"
            with self.assertRaises(RuntimeError):
                verify(root, manifest)
            (root / "src/go").mkdir(parents=True)
            (root / "src/main.rs").write_text("pub mod entry;\n")
            wrapper = root / "src/entry.rs"
            wrapper.write_text('#[path = "go/main.rs"]\nmod main;\n')
            (root / "src/go/main.rs").write_text("// actual source counterpart\n")
            path.write_text(json.dumps(receipt))
            original = verify(root, manifest)
            self.assertEqual(original["layout"], "readable")
            self.assertEqual(original["files"], 1)
            self.assertEqual(original["wrapper_paths"], ["src/entry.rs"])
            linked = {root / "src/main.rs", wrapper, root / "src/go/main.rs"}
            require_linked(root, original, linked)
            for missing in (wrapper, root / "src/main.rs"):
                with self.subTest(missing_linked=missing.name):
                    copied = linked - {missing}
                    with self.assertRaises(RuntimeError):
                        require_linked(root, original, copied)
                    self.assertEqual(verify(root, manifest), original)
                    require_linked(root, original, linked)
            wrapper.write_text('#[path = "go/wrong.rs"]\nmod main;\n')
            with self.assertRaises(RuntimeError):
                verify(root, manifest)
            wrapper.write_text('#[path = "go/main.rs"]\nmod main;\n')
            self.assertEqual(verify(root, manifest), original)
            def wrong_layout(r):
                r["layout"] = "default"
            def wrong_path(r):
                r["files"][0]["rust"] = "src/go/wrong.rs"
            def wrong_package(r):
                r["files"][0]["go_package"] = "example.test/other"
            def wrong_module(r):
                r["files"][0]["rust_module"] = "other::main"
            def duplicate(r):
                r["files"].append(copy.deepcopy(r["files"][0]))
            for mutate in (wrong_layout, wrong_path, wrong_package, wrong_module, duplicate):
                with self.subTest(mutate=mutate.__name__):
                    changed = copy.deepcopy(receipt)
                    mutate(changed)
                    path.write_text(json.dumps(changed))
                    with self.assertRaises(RuntimeError):
                        verify(root, manifest)
                    path.write_text(json.dumps(receipt))
                    self.assertEqual(verify(root, manifest), original)


if __name__ == "__main__":
    unittest.main()
