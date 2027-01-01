"""Unit tests for read-only ordinary source acceptance manifest generation."""
import gzip
import io
import json
import os
import pathlib
import tarfile
import tempfile
import unittest
from unittest import mock
import importlib.util

module_path = pathlib.Path(__file__).with_name("ordinary_source_artifact_manifest.py")
spec = importlib.util.spec_from_file_location("ordinary_source_artifact_manifest", module_path)
manifest = importlib.util.module_from_spec(spec)
spec.loader.exec_module(manifest)
archive, bundle, pin, triple, parents = (manifest.archive, manifest.bundle, manifest.pin,
                                       manifest.triple, manifest.parents)


class OrdinarySourceArtifactManifestTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name).resolve()

    def tearDown(self):
        self.tmp.cleanup()

    def make_pair(self, stale_checksum=False, stale_receipt=False, flat=False, mixed=False,
                  source_pins=None, missing_source=False, missing_rust=False,
                  receipt_bytes=None, extension=False, regular_slash=False):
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
        if source_pins is not None:
            receipt["source_pins"] = source_pins(receipt["source_pins"])
        if missing_source:
            files = {n: raw for n, raw in files.items() if "/source/" not in n and not n.startswith("source/")}
            receipt["source_pins"] = {"demo": {}}
        if missing_rust:
            prefix = "" if flat else "demo/"
            del files[prefix + "generated/default/src/main.rs"]
            layouts = receipt["source"] if flat else receipt["source"]["demo"]
            layouts["default"]["files"] = {}
            layouts["default"]["rust_files"] = 0
        raw_receipt = json.dumps(receipt).encode()
        files["receipt.json"] = receipt_bytes(raw_receipt) if receipt_bytes else raw_receipt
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
                m = tarfile.TarInfo(name + '/' if regular_slash and name == 'receipt.json' else name)
                if extension and name == 'receipt.json':m.pax_headers={'comment':'ordinary pair does not need this'}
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

    def test_extension_and_noncanonical_regular_name_refused(self):
        for options in ({'extension': True}, {'regular_slash': True}):
            with self.subTest(options=options), self.assertRaises(AssertionError):
                archive(self.make_pair(**options))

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

    def test_bad_gzip_trailer_refused(self):
        p = self.make_pair()
        data = bytearray(p.read_bytes())
        data[-8] ^= 1
        p.write_bytes(data)
        with self.assertRaises(gzip.BadGzipFile):
            archive(p)

    def test_nonpadding_after_tar_end_refused(self):
        p = self.make_pair()
        data = gzip.decompress(p.read_bytes())
        p.write_bytes(gzip.compress(data + b"x" * tarfile.BLOCKSIZE))
        with self.assertRaises(AssertionError):
            archive(p)

    def test_nonzero_inter_member_padding_refused(self):
        p = self.make_pair()
        data = bytearray(gzip.decompress(p.read_bytes()))
        with tarfile.open(fileobj=io.BytesIO(data), mode="r:") as tar:
            member = next(m for m in tar if m.isfile() and m.size % tarfile.BLOCKSIZE)
        end = member.offset_data + member.size
        self.assertEqual(data[end], 0)
        data[end] = 1
        p.write_bytes(gzip.compress(data))
        with self.assertRaises(AssertionError):
            archive(p)

    def test_incremental_walk_entry_budget(self):
        p = self.root / "input"
        p.mkdir()
        for name in ("a.go", "b.go", "c.go", "d.go"):
            (p / name).write_bytes(b"x")
        real_scan = os.scandir
        consumed = []

        class CountingScan:
            def __init__(self, directory):
                self.entries = real_scan(directory)
            def __enter__(self):
                return self
            def __exit__(self, *args):
                self.entries.close()
            def __iter__(self):
                return self
            def __next__(self):
                entry = next(self.entries)
                consumed.append(entry.name)
                return entry

        with mock.patch.object(manifest.os, "scandir", side_effect=CountingScan):
            with self.assertRaises(AssertionError):
                list(manifest.walk_entries(p, limit=2))
            # Two accepted, third detects over-limit; fourth never enumerated.
            self.assertEqual(len(consumed), 3)
        self.assertEqual(len(list(manifest.walk_entries(p, limit=4))), 4)

    def test_per_case_pins_exact_and_extra_refused(self):
        self.assertEqual(archive(self.make_pair(source_pins=lambda pins: {"demo": pins}))["generated"], 2)
        for extra in (lambda pins: {"demo": pins, "extra": pins},
                      lambda pins: {"demo": pins, "stray.go": triple(b"x")}):
            with self.subTest(extra=extra), self.assertRaises(AssertionError):
                archive(self.make_pair(source_pins=extra))

    def test_missing_source_refused(self):
        with self.assertRaises(AssertionError):
            archive(self.make_pair(missing_source=True))

    def test_missing_rust_refused(self):
        with self.assertRaises(AssertionError):
            archive(self.make_pair(missing_rust=True))

    def test_duplicate_receipt_keys_refused(self):
        with self.assertRaisesRegex(ValueError, "duplicate receipt key"):
            archive(self.make_pair(receipt_bytes=lambda raw: raw.replace(b'"backend": "typed-ir"', b'"backend": "old", "backend": "typed-ir"')))

    def test_nonstandard_receipt_constants_refused(self):
        for constant in (b"NaN", b"Infinity", b"-Infinity"):
            with self.subTest(constant=constant), self.assertRaisesRegex(ValueError, "nonstandard receipt constant"):
                archive(self.make_pair(receipt_bytes=lambda raw: raw.replace(b'"backend": "typed-ir"', b'"backend": '+constant)))

    def test_exact_recursive_bundle(self):
        p = self.root / "input"
        (p / "helper").mkdir(parents=True)
        (p / "main.go").write_bytes(b"package main\n")
        (p / "helper" / "helper.go").write_bytes(b"package helper\n")
        self.assertEqual(set(bundle(p)["PINS"]), {"main.go", "helper/helper.go"})
        (p / "empty").mkdir()
        with self.assertRaises(AssertionError):
            bundle(p)

    def test_fifo_replacement_refused_without_blocking(self):
        p = self.root / "input"
        p.write_bytes(b"original")
        real_open = os.open

        def racing_open(path, flags, *args, **kwargs):
            if not flags & os.O_NONBLOCK or not flags & os.O_NOFOLLOW:
                raise RuntimeError("open is missing nonblocking/no-follow guard")
            p.unlink()
            os.mkfifo(p)
            return real_open(path, flags, *args, **kwargs)

        with mock.patch.object(manifest.os, "open", side_effect=racing_open):
            with self.assertRaises(AssertionError):
                manifest.read(p)

    def test_previously_read_file_mutation_refused(self):
        p = self.root / "input"
        p.mkdir()
        (p / "main.go").write_bytes(b"old")
        (p / "helper.go").write_bytes(b"same")
        real_read = manifest.read
        seen = []

        def racing_read(path, *args, **kwargs):
            raw = real_read(path, *args, **kwargs)
            if seen:
                # Same path and size, changed content after its validated read.
                seen[0].write_bytes(b"new" if len(seen[0].read_bytes()) == 3 else b"edit")
            seen.append(path)
            return raw

        with mock.patch.object(manifest, "read", side_effect=racing_read):
            with self.assertRaises(AssertionError):
                bundle(p)

    def test_nested_entries_changed_during_scan_refused(self):
        p = self.root / "input"
        (p / "helper").mkdir(parents=True)
        (p / "helper" / "one.go").write_bytes(b"x")
        real_read = manifest.read

        def racing_read(path, *args, **kwargs):
            raw = real_read(path, *args, **kwargs)
            (p / "helper" / "added.go").write_bytes(b"y")
            return raw

        with mock.patch.object(manifest, "read", side_effect=racing_read):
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
