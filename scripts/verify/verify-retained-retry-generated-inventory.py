#!/usr/bin/env python3
"""Qualify corrected retained-retry source inventory using exact previous actual output."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path, PurePosixPath
import stat
import tempfile
import zipfile

PREFIX = "retry-proof/utf/generated/"
ZIP_SHA = "3def3bb19a6cd70dc8ee8e79f59689846fb14a4df9fbbe6e08d88549e05aed26"
LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
PINS = json.loads(r'''{
  "retry-proof/utf/generated/Cargo.lock": {
    "bytes": 91,
    "sha256": "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"
  },
  "retry-proof/utf/generated/Cargo.toml": {
    "bytes": 85,
    "sha256": "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"
  },
  "retry-proof/utf/generated/LICENSE-Go": {
    "bytes": 1453,
    "sha256": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
  },
  "retry-proof/utf/generated/PATENTS-Go": {
    "bytes": 1303,
    "sha256": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
  },
  "retry-proof/utf/generated/go2rust-manifest.json": {
    "bytes": 337,
    "sha256": "72c09be097d2a5836cd399adb3eeeb28299a4caec7b17c60faab9c0f9adef1e1"
  },
  "retry-proof/utf/generated/go2rust-typed-ir.json": {
    "bytes": 311,
    "sha256": "cebff3b082395311d02eb7c6c39185064526e6d21e85e3873d54c1a51019efae"
  },
  "retry-proof/utf/generated/src/go/utf.rs": {
    "bytes": 16145,
    "sha256": "3e7fa4c61ef32b0a902dc58efddcc563ce2479f59e72374b6b0d0e0b674c90bc"
  },
  "retry-proof/utf/generated/src/go_callable.rs": {
    "bytes": 4108,
    "sha256": "a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"
  },
  "retry-proof/utf/generated/src/go_exit.rs": {
    "bytes": 4859,
    "sha256": "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"
  },
  "retry-proof/utf/generated/src/go_fmt_scalar.rs": {
    "bytes": 77657,
    "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
  },
  "retry-proof/utf/generated/src/go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  },
  "retry-proof/utf/generated/src/go_interface_std.rs": {
    "bytes": 12871,
    "sha256": "eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"
  },
  "retry-proof/utf/generated/src/go_map.rs": {
    "bytes": 6971,
    "sha256": "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"
  },
  "retry-proof/utf/generated/src/go_memory.rs": {
    "bytes": 23778,
    "sha256": "f81b4238f694e9bb87b2844d40f72dc9638374885789c6b4b6822c12eb07f847"
  },
  "retry-proof/utf/generated/src/go_memory_types.rs": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "retry-proof/utf/generated/src/go_native_utf8_string.rs": {
    "bytes": 1295,
    "sha256": "342907e68027694e27438d8b00f64b4947160fe8996764c9bb8134e36a8737d3"
  },
  "retry-proof/utf/generated/src/go_string_range.rs": {
    "bytes": 2044,
    "sha256": "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"
  },
  "retry-proof/utf/generated/src/ir_pkg_1_g_main.rs": {
    "bytes": 72,
    "sha256": "b9bbf60f29361bc0dbfcf4bbcc25bff9912c894b9521c2626d2d4a8801be4658"
  },
  "retry-proof/utf/generated/src/main.rs": {
    "bytes": 448,
    "sha256": "d3efd17785b374119e5cf557b70046604888bbcf5be74511ea59dde45487006f"
  },
  "retry-proof/utf/generated/src/typed_ir_runtime.rs": {
    "bytes": 279,
    "sha256": "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"
  }
}''')

def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--archive", type=Path, required=True)
    p.add_argument("--receipt", type=Path, required=True)
    args = p.parse_args()
    raw = args.archive.read_bytes()
    need(len(raw) == 77681 and sha(raw) == ZIP_SHA, "different retained #929 artifact")
    script = Path(__file__).with_name("retry-ordinary-retained-native.py")
    spec = importlib.util.spec_from_file_location("retained_retry", script)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    receipts = {}
    with tempfile.TemporaryDirectory() as tmp, zipfile.ZipFile(args.archive) as z:
        need(len(z.infolist()) == len({x.filename for x in z.infolist()}) == 53, "different member census")
        root = Path(tmp) / "generated"
        root.mkdir()
        actual = {x.filename: x for x in z.infolist() if x.filename.startswith(PREFIX) and not x.is_dir()}
        need(set(actual) == set(PINS), "different actual generated leaf census")
        for name, desc in PINS.items():
            leaf = PurePosixPath(name.removeprefix(PREFIX))
            need(not leaf.is_absolute() and ".." not in leaf.parts, "unsafe archive leaf")
            info = actual[name]
            need(stat.S_IFMT(info.external_attr >> 16) in (0, stat.S_IFREG), "nonregular archive member")
            data = z.read(info)
            need((len(data), sha(data)) == (desc["bytes"], desc["sha256"]), "different generated leaf: " + name)
            dest = root.joinpath(*leaf.parts)
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes(data)
        # The previous #918 predicate rejects the actual source inventory.
        old_rejected = sorted(str(x.relative_to(root)) for x in root.rglob("*") if x.is_file() and
                              not (x.name in ("Cargo.toml", "Cargo.lock", "LICENSE") or x.suffix in (".rs", ".json")))
        need(old_rejected == ["LICENSE-Go", "PATENTS-Go"], "different old failure boundary")
        module.validate_generated_source_leaves(root, LICENSE_SHA)
        receipts["actual_retained_generated_leaves"] = len(PINS)
        receipts["old_rejected"] = old_rejected
        receipts["corrected_accepted"] = True
        def expect_refusal(label, fragment):
            try:
                module.validate_generated_source_leaves(root, LICENSE_SHA)
            except RuntimeError as e:
                need(fragment in str(e), label + ": changed refusal")
                receipts[label] = str(e)
            else:
                raise RuntimeError(label + ": unexpectedly accepted")
        patent = root / "PATENTS-Go"
        before = patent.read_bytes()
        patent.write_bytes(before + b"\n")
        expect_refusal("modified_notice", "different canonical Go attribution")
        patent.write_bytes(before)
        patent.unlink()
        expect_refusal("missing_notice", "missing canonical Go attribution")
        patent.write_bytes(before)
        alien = root / "build.rs"
        alien.write_bytes(b"fn main() {}")
        expect_refusal("build_script", "unexpected generated source leaf")
        alien.unlink()
        alien = root / "src" / "unowned.json"
        alien.write_bytes(b"{}")
        expect_refusal("nested_metadata", "unexpected generated source leaf")
        alien.unlink()
        alias = root / "src" / "alias.rs"
        alias.symlink_to("main.rs")
        expect_refusal("symlink", "nonphysical generated source leaf")
        alias.unlink()
        module.validate_generated_source_leaves(root, LICENSE_SHA)
    args.receipt.write_text(json.dumps({"artifact":17844268551, "artifact_sha256":ZIP_SHA,
        "validator_source_sha256":sha(script.read_bytes()), "native_reexecution":False,
        "rust_reexecution":False, "results":receipts}, indent=2) + "\n")
    print("PASS: actual 20 generated leaves accepted, five exact negative controls")

if __name__ == "__main__":
    main()
