#!/usr/bin/env python3
"""Copied receipt controls for the independent readable layout gate."""
import copy
import json
import os
from unittest.mock import patch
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
            # A spelling alone in a comment, raw/ordinary string, or nested
            # module/function body is not an actual top-level module item.
            root_path = root / "src/main.rs"
            actual_root = root_path.read_text()
            for copied in ("// pub mod entry;\n", "/* outer /* inner */ pub mod entry; */\n",
                           'const X: &str = r#"pub mod entry;\n"#;\n',
                           'const X: &str = "pub mod entry;\\n";\n',
                           "mod unrelated { pub mod entry; }\n"):
                root_path.write_text(copied)
                with self.assertRaises(RuntimeError):
                    verify(root, manifest)
                root_path.write_text(actual_root)
                self.assertEqual(verify(root, manifest), original)
            actual_wrapper = wrapper.read_text()
            for copied in ("/*\n" + actual_wrapper + "*/\n",
                           'const X: &str = r##"' + actual_wrapper + '"##;\n',
                           "mod unrelated {\n" + actual_wrapper + "}\n"):
                wrapper.write_text(copied)
                with self.assertRaises(RuntimeError):
                    verify(root, manifest)
                wrapper.write_text(actual_wrapper)
                self.assertEqual(verify(root, manifest), original)
            # Real item plus an ignored copied occurrence still counts once.
            root_path.write_text("/* pub mod entry; */\n" + actual_root)
            wrapper.write_text('const X: &str = r##"' + actual_wrapper + '"##;\n' + actual_wrapper)
            self.assertEqual(verify(root, manifest), original)
            root_path.write_text(actual_root)
            wrapper.write_text(actual_wrapper)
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

    def test_independent_native_source_and_cargo_custody(self):
        select = helpers["selected_production_sources"]
        check = helpers["require_production_counterparts"]
        isolated = helpers["isolated_rust_environment"]
        config = helpers["require_no_cargo_config"]
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp).resolve()
            source = base / "source"
            source.mkdir()
            dep = source / "dep"
            dep.mkdir()
            (source / "main.go").write_text("package main\n")
            (dep / "dep.go").write_text("package dep\n")
            rows = [{"Standard": True, "ImportPath": "fmt"},
                    {"Dir": str(dep), "DepOnly": True, "ImportPath": "example.test/dep", "GoFiles": ["dep.go"]},
                    {"Dir": str(source), "ImportPath": "example.test", "GoFiles": ["main.go"]}]
            raw = "\n".join(json.dumps(row) for row in rows).encode()
            selected = select(raw, source, source)
            self.assertEqual(set(selected), {"main.go", "dep/dep.go"})
            manifest = {"files": [{"go": name, "package": package, "sha256": digest,
                                   "role": "production", "rust": "src/go/" + name + ".rs"}
                                  for name, (package, digest) in selected.items()]}
            check(manifest, selected)
            for changed in (manifest["files"][:-1],
                            manifest["files"] + [copy.deepcopy(manifest["files"][0])],
                            [dict(manifest["files"][0], sha256="wrong"), manifest["files"][1]],
                            [dict(manifest["files"][0], package="wrong"), manifest["files"][1]]):
                with self.assertRaises(RuntimeError):
                    check({"files": changed}, selected)
                check(manifest, selected)
            with self.assertRaises(RuntimeError):
                select(raw + b"\n" + json.dumps(rows[-1]).encode(), source, source)
            proof = base / "proof"
            proof.mkdir()
            generated = proof / "generated"
            generated.mkdir()
            tools, empty = proof / "tools", proof / "empty"
            tools.mkdir()
            empty.mkdir()
            poisoned = {"RUSTC_WRAPPER": "/copied/wrapper", "RUSTC_WORKSPACE_WRAPPER": "/copied/workspace",
                        "RUSTFLAGS": "--copied", "CARGO_HOME": "/copied/home",
                        "CARGO_BUILD_RUSTC_WRAPPER": "/copied/config"}
            with patch.dict(os.environ, poisoned):
                clean, run = isolated(proof, tools, empty, Path("/pinned/rustc"))
                for name in poisoned.keys() - {"CARGO_HOME"}:
                    self.assertNotIn(name, clean)
                    self.assertNotIn(name, run)
                self.assertEqual(clean["CARGO_HOME"], str(proof / "cargo-home"))
                self.assertEqual(run["PATH"], str(empty))
            config(generated, clean)
            (generated / ".cargo").mkdir()
            cfg = generated / ".cargo/config.toml"
            cfg.write_text('[build]\nrustc-wrapper="/copied/wrapper"\n')
            with self.assertRaises(RuntimeError):
                config(generated, clean)
            cfg.unlink()
            config(generated, clean)



    def test_generated_manifest_and_source_custody(self):
        snapshot = helpers["physical_generated_snapshot"]
        require = helpers["require_generated_snapshot"]
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            (root / "src/go").mkdir(parents=True)
            manifest = root / "go2rust-manifest.json"
            manifest_data = b'{"files":[]}\n'
            manifest.write_bytes(manifest_data)
            rust = root / "src/go/main.rs"
            rust_data = b"fn main() {}\n"
            rust.write_bytes(rust_data)
            original = snapshot(root)
            require(root, original, manifest_data)
            for path, before, changed in ((manifest, manifest_data, b'{"files":[{}]}\n'),
                                          (rust, rust_data, b"fn main() { loop {} }\n")):
                path.write_bytes(changed)
                with self.assertRaises(RuntimeError):
                    require(root, original, manifest_data)
                path.write_bytes(before)
                require(root, original, manifest_data)
                path.unlink()
                with self.assertRaises(RuntimeError):
                    require(root, original, manifest_data)
                path.write_bytes(before)
                require(root, original, manifest_data)
            extra = root / "src/go/extra.rs"
            extra.write_bytes(rust_data)
            with self.assertRaises(RuntimeError):
                require(root, original, manifest_data)
            extra.unlink()
            require(root, original, manifest_data)
            empty = root / "src/empty"
            empty.mkdir()
            with self.assertRaises(RuntimeError):
                require(root, original, manifest_data)
            empty.rmdir()
            require(root, original, manifest_data)
            link = root / "src/go/aliased.rs"
            link.symlink_to(rust)
            with self.assertRaises(RuntimeError):
                require(root, original, manifest_data)
            link.unlink()
            require(root, original, manifest_data)

if __name__ == "__main__":
    unittest.main()
