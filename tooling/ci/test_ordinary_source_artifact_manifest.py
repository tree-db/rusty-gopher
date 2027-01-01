"""Unit tests for read-only ordinary source acceptance manifest generation."""
import io
import json
import pathlib
import tarfile
import tempfile
import unittest

from ordinary_source_artifact_manifest import archive, bundle, pin, triple, parents


class OrdinarySourceArtifactManifestTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name).resolve()

    def tearDown(self):
        self.tmp.cleanup()

    def make_pair(self, stale_checksum=False, stale_receipt=False, flat=False, mixed=False):
        files = {
            "demo/source/main.go": b"package main\nfunc main() {}\n",
            "demo/source/go.mod": b"module example.test/demo\n\ngo 1.26.3\n",
            "demo/native.status": b"0\n",
            "demo/native.stdout": b"",
            "demo/native.stderr": b"",
        }
        source = {"demo": {}}
        for layout in ("default", "readable"):
            prefix = "demo/generated/" + layout + "/"
            files[prefix + "src/main.rs"] = b"fn main() {}\n"
            row = {**pin(files[prefix + "src/main.rs"]), "mode": 0o600}
            if stale_receipt and layout == "default":
                row["bytes"] += 1
            source["demo"][layout] = {
                "accepted": True, "status": 0, "files": {"src/main.rs": row},
                "rust_files": 1, "roles": {"main.go": "src/main.rs"},
                "typed_ir": {"backend": "typed-ir"},
            }
        receipt = {
            "base": "a" * 40, "tree": "b" * 40,
            "no_rust": True, "no_sdk_adoption": True,
            "source_pins": {name.split("/")[-1]: triple(raw) for name, raw in files.items() if name.startswith("demo/source/")},
            "native": {"demo": {"status": 0, "stdout": triple(b"")[:2], "stderr": triple(b"")[:2]}},
            "source": source,
        }
        if flat:
            receipt["case"] = "demo"
            receipt["source"] = receipt["source"]["demo"]
            receipt["native"] = receipt["native"]["demo"]
            files = {n.removeprefix("demo/"): raw for n, raw in files.items()}
            if mixed:
                files["demo/native.status"] = files["native.status"]
        files["receipt.json"] = json.dumps(receipt).encode()
        files["SHA256SUMS"] = "".join(pin(raw)["sha256"] + "  " + name + "\n" for name, raw in sorted(files.items())).encode()
        if stale_checksum:
            files["SHA256SUMS"] += b"stale\n"
        target = self.root / "pair.tar.gz"
        with tarfile.open(target, "w:gz") as t:
            for name in sorted(parents(files)):
                m = tarfile.TarInfo(name)
                m.type = tarfile.DIRTYPE
                m.mode = 0o700
                t.addfile(m)
            for name, raw in sorted(files.items()):
                m = tarfile.TarInfo(name)
                m.mode = 0o600
                m.size = len(raw)
                t.addfile(m, io.BytesIO(raw))
        return target

    def test_archive_exact(self):
        p = self.make_pair()
        before = p.read_bytes()
        result = archive(p)
        self.assertEqual(result["archive"], pin(before))
        self.assertEqual(result["generated"], 2)
        self.assertEqual(result["cases"]["demo"]["layouts"]["default"]["rust_paths"], ["src/main.rs"])
        self.assertEqual(p.read_bytes(), before)

    def test_flat_exact(self):
        result = archive(self.make_pair(flat=True))
        self.assertEqual(result["schema"], "single-flat")
        self.assertEqual(result["generated"], 2)

    def test_mixed_schema_refused(self):
        with self.assertRaises(AssertionError):
            archive(self.make_pair(flat=True, mixed=True))

    def test_stale_checksum_refused(self):
        with self.assertRaises(AssertionError):
            archive(self.make_pair(stale_checksum=True))

    def test_stale_receipt_refused(self):
        with self.assertRaises(AssertionError):
            archive(self.make_pair(stale_receipt=True))

    def test_exact_recursive_bundle(self):
        p = self.root / "input"
        (p / "helper").mkdir(parents=True)
        (p / "main.go").write_bytes(b"package main\n")
        (p / "helper" / "helper.go").write_bytes(b"package helper\n")
        self.assertEqual(set(bundle(p)["PINS"]), {"main.go", "helper/helper.go"})
        (p / "empty").mkdir()
        with self.assertRaises(AssertionError):
            bundle(p)

    def test_symlink_bundle_refused(self):
        p = self.root / "input"
        p.mkdir()
        source = self.root / "source"
        source.write_bytes(b"x")
        (p / "main.go").symlink_to(source)
        with self.assertRaises(AssertionError):
            bundle(p)


if __name__ == "__main__":
    unittest.main()
