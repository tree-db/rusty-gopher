#!/usr/bin/env python3
"""Freeze one authorized original TreeDB page-wire producer capture.

This helper reads immutable inputs and writes the single authored reader
data file and its freeze receipt. It never builds, runs, acquires or repairs
a program. The caller's separate normal proof must establish actual native
process/toolchain/dependency custody. Nothing here grants compiler support.
"""

import argparse
import binascii
import hashlib
import json
from pathlib import Path
import re
import stat


ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL_PINS = {
    "engine/page/child_ref.go": (4466, "b67896ef0819271935013d5bd0bf0ca0c1935eeb", "6a1981d159a54c2d245aa6035bd39bc73a942bbfa12a852972e6276fe9fd602f"),
    "engine/page/durable_meta_v1.go": (4649, "fe9f182c629a283a81e75a254c4943c6be93ae37", "7e1de9a6d2098d192332d0600cbbd42753522a3a78a205dd7eccc9d8bf993de2"),
    "engine/page/freelist.go": (1334, "12261534a504caff795eb36ae9e2e117250ee41d", "88555adf4846d0d41c53d7e52e1da06e2fa9ea4ca85b2c062617b3c7234a5173"),
    "engine/page/layout_assert.go": (1446, "0bb1f9842304e698e003d7e0c8d2dca0fdb677b7", "4d38f06971e4dfe3ac716bcf4acac65dbb57adf6936c72a7a98b6ef552acfefd"),
    "engine/page/meta.go": (2693, "223268e9b3f0fc4a05efdb1152504c077996d31b", "29b8a1cc7b27d17253561a62af43cebcb2c8a75177f804fa2894cd2b814fc799"),
    "engine/page/page.go": (11054, "fa4c8cffe1867a3d27013114be62233a4c87cce7", "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
    "engine/page/value_log.go": (513, "ab4b274c28c386ede931f045b0a6dafb9d8bd70c", "5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03"),
    "engine/page/value_ptr_flags.go": (3420, "b0ae9af515fd01ba4c42b30161f87af6f26c7f83", "0693297e92a3f68a81ef7ac5981f0f9cb1491faf5ebd44b2b7cac12c6f971141"),
    "internal/crc/combine.go": (4232, "b3e7e2fd16916ecc33d14949664844430c6b8728", "c6c89fad5bfbb8146c04824f83077666938f5121ab2a8241c776bf56099aa967"),
    "internal/crc/crc.go": (3804, "4f8d062a4b6744524306d250d1af62c15fe0eae6", "77d1807753b55aaa2cee24f77d68b2a04b8763908762c03aea3e3ea80bfde8e2"),
    "go.mod": (1613, "01d10380cb96f256d108836a4a5dce102752068d", "679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd"),
    "go.sum": (10487, "fe7fef4db2959524b6e3cd89c721a31c540924ea", "ca4e8b410ea126783110158097733d1343d66c62de721501074d60849cdf1a35"),
}
PRODUCER_PINS = {
    "cmd/page_wire_native_producer/main.go": (3169, "24680f07c4df5c690994a5c8132d2e491d1c3bed", "85d9ba33a0addad85b842b6c29ee1369b613b602fdab9ef2387345b167335b73"),
}
READER_PINS = {
    "cmd/page_wire_probe/main.go": (1047, "828e42a72bec1538320a92375062e5140979a01d", "7181aa3e4cc2f4c431b04865c71fbdf0ea1ece4497f2642f0ff5ae8c7d3da9e6"),
    "cmd/page_wire_probe/page_decode_header.rs": (575, "c518ef26a1d739bdd1a62a7d8241d1005909224c", "97826f7df139e465b5e4eef57d77125a03f02fe19e05ffa39e7a0343175d043d"),
    "cmd/page_wire_probe/page_decode_value_ptr.rs": (554, "2a374b69b97a644ee42cb08bb9f4a6b746489c2e", "7d5ad6f258e1b5fffff1357ddb5ea211d30c065bb9bd4b1701fe63ee44b99fe6"),
    "cmd/page_wire_probe/page_target_endian.rs": (94, "dbdfbe03cb4b5c615b92bc789d6911d34deffc9e", "475af27c635b747b6b04a8558ba8e37b1848cefaefebac5f8779ade9eeb96706"),
    "cmd/page_wire_probe/page-local-adapters.json": (2093, "115d3211bbcf9a46b109200476519c05ef43d71f", "acf2532be633280e05ca2f6c374348f258db0012f1cae803215a4bf11b44013e"),
}
PRODUCER_DIR = Path("cmd/page_wire_native_producer")
READER_DIR = Path("cmd/page_wire_probe")
DATA_PATH = READER_DIR / "wire_inputs.go"
RECORDS = (
    ("headerWire", 16),
    ("valueWire", 16),
    ("packedWire", 12),
    ("fullWire", 4096),
    ("subWire", 728),
)


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(data):
    return hashlib.sha1(
        b"blob " + str(len(data)).encode("ascii") + b"\0" + data,
        usedforsecurity=False,
    ).hexdigest()


def canonical(path, mode):
    path = Path(path)
    require(path.is_absolute() and path.resolve(strict=True) == path,
            f"noncanonical physical input: {path}")
    require(mode(path.lstat().st_mode), f"wrong physical input kind: {path}")
    return path


def read_regular(path, limit):
    path = canonical(path, stat.S_ISREG)
    require(path.stat().st_size <= limit, f"oversized input: {path}")
    with path.open("rb") as stream:
        raw = stream.read(limit + 1)
    require(len(raw) <= limit and len(raw) == path.stat().st_size,
            f"changed or oversized input: {path}")
    return raw


def file_digest(path):
    path = canonical(path, stat.S_ISREG)
    before = path.stat()
    digest = hashlib.sha256()
    size = 0
    with path.open("rb") as stream:
        while True:
            block = stream.read(1024 * 1024)
            if not block:
                break
            digest.update(block)
            size += len(block)
    after = path.stat()
    require(size > 0 and size == before.st_size == after.st_size and
            (before.st_dev, before.st_ino, before.st_mtime_ns, before.st_ctime_ns)
            == (after.st_dev, after.st_ino, after.st_mtime_ns, after.st_ctime_ns),
            f"changed or empty native executable: {path}")
    return {"bytes": size, "sha256": digest.hexdigest()}


def pinned(root, pins):
    result = []
    for relative, (size, git_sha, sha256) in pins.items():
        path = root / relative
        require(root in path.parents, "pin escaped source root")
        raw = read_regular(path, size)
        require((len(raw), git(raw), sha(raw)) == (size, git_sha, sha256),
                f"source pin mismatch: {relative}")
        result.append({"path": relative, "bytes": size, "git": git_sha,
                       "sha256": sha256})
    return result


def absent(path):
    return not path.exists() and not path.is_symlink()


def separate_sources(producer, reader):
    require(producer != reader and producer not in reader.parents
            and reader not in producer.parents, "source snapshots overlap")
    require(absent(producer / READER_DIR), "reader present in producer snapshot")
    require(absent(reader / PRODUCER_DIR), "producer present in reader snapshot")
    for root, rel in ((producer, PRODUCER_DIR), (reader, READER_DIR)):
        directory = canonical(root / rel, stat.S_ISDIR)
        go_names = sorted(x.name for x in directory.iterdir() if x.suffix == ".go")
        require(go_names == ["main.go"], f"unexpected pre-freeze Go files: {rel}")
    require(absent(reader / DATA_PATH), "reader data already exists")


def little(record, start, size):
    return int.from_bytes(record[start:start + size], "little")


def parse_capture(raw):
    require(raw.endswith(b"\n") and b"\r" not in raw,
            "producer capture is not canonical LF data")
    lines = raw[:-1].split(b"\n")
    require(len(lines) == 7 and lines[0] == b"page-wire-v1",
            "producer capture header or record count")
    decoded = {}
    for (name, size), line in zip(RECORDS, lines[1:6]):
        prefix = f"{name} {size} ".encode("ascii")
        require(line.startswith(prefix), f"producer record identity: {name}")
        encoded = line[len(prefix):]
        require(len(encoded) == size * 2 and
                re.fullmatch(rb"[0-9a-f]+", encoded) is not None,
                f"noncanonical hex or length: {name}")
        data = bytes.fromhex(encoded.decode("ascii"))
        require(len(data) == size and data.hex().encode("ascii") == encoded,
                f"changed decoded record: {name}")
        decoded[name] = data

    footer = re.fullmatch(rb"crc ([1-9][0-9]{0,9}) ([1-9][0-9]{0,9})", lines[6])
    require(footer is not None, "producer CRC footer is not canonical")
    full_crc, sub_crc = (int(word) for word in footer.groups())
    require(0 < full_crc <= 0xffffffff and 0 < sub_crc <= 0xffffffff,
            "producer CRC outside uint32")

    header, value, packed = (decoded[name] for name in
                             ("headerWire", "valueWire", "packedWire"))
    require((little(header, 0, 8), little(header, 8, 4),
             little(header, 12, 2), little(header, 14, 2))
            == (123456789, 3735928559, 4, 42), "header fields differ")
    require((little(value, 0, 8), little(value, 8, 4), little(value, 12, 4))
            == (9876543210, 1024, 5), "value pointer fields differ")
    require((little(packed, 0, 4), little(packed, 4, 4), little(packed, 8, 4))
            == (123456789, 1024, 5), "packed pointer fields differ")

    for name, crc in (("fullWire", full_crc), ("subWire", sub_crc)):
        data = decoded[name]
        require(little(data, 8, 4) == crc, f"stored checksum differs: {name}")
        for index, actual in enumerate(data):
            if 8 <= index < 12:
                continue
            if name == "fullWire":
                expected = (index * 17) & 0xff
            elif index < 96:
                expected = (index * 37 + 1) & 0xff
            elif index < 608:
                expected = 0
            else:
                expected = (index * 53 + 3) & 0xff
            require(actual == expected, f"original wire pattern differs: {name}")
        # Independently check the captured ordinary checksum using the
        # standard reflected CRC-32 public algorithm, not generated Rust.
        zeroed = data[:8] + b"\0" * 4 + data[12:]
        require(binascii.crc32(zeroed) & 0xffffffff == crc,
                f"captured CRC differs from independent reference: {name}")
    return decoded, full_crc, sub_crc


def serialize_data(decoded):
    rows = [b"package main\n\nconst (\n"]
    for name, size in RECORDS:
        data = decoded[name]
        body = b"".join(f"\\x{byte:02x}".encode("ascii") for byte in data)
        require(len(body) == size * 4 and
                bytes.fromhex(body.replace(b"\\x", b"").decode("ascii")) == data,
                f"serialized input differs: {name}")
        rows.append(b"\t" + name.encode("ascii") + b' = "' + body + b'"\n')
    rows.append(b")\n")
    return b"".join(rows)


def expected_stderr(full_crc, sub_crc):
    return (
        "header 123456789 3735928559 4 42 true\n"
        "value 9876543210 1024 5 true\n"
        "packed 123456789 1024 5 true\n"
        f"full 4096 {full_crc} true true\n"
        f"sub 728 {sub_crc} true true\n"
    ).encode("ascii")


def file_record(path, data):
    return {"path": str(path), "bytes": len(data), "sha256": sha(data)}


def exclusive(path, data):
    require(absent(path), f"refuse to replace frozen output: {path}")
    with path.open("xb") as stream:
        stream.write(data)
    require(read_regular(path, len(data)) == data, f"output readback differs: {path}")


def inside(root, path):
    return path == root or root in path.parents


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--producer-root", required=True, type=Path)
    parser.add_argument("--reader-root", required=True, type=Path)
    parser.add_argument("--producer-executable", required=True, type=Path)
    parser.add_argument("--producer-stdout", required=True, type=Path)
    parser.add_argument("--producer-stderr", required=True, type=Path)
    parser.add_argument("--producer-exit-status", required=True, type=int)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()

    producer = canonical(args.producer_root, stat.S_ISDIR)
    reader = canonical(args.reader_root, stat.S_ISDIR)
    separate_sources(producer, reader)
    evidence = args.evidence
    require(evidence.is_absolute() and absent(evidence) and
            evidence.parent.resolve(strict=True) == evidence.parent and
            not inside(producer, evidence) and not inside(reader, evidence),
            "evidence must be a fresh canonical directory outside both snapshots")
    before_producer = pinned(producer, ORIGINAL_PINS | PRODUCER_PINS)
    before_reader = pinned(reader, ORIGINAL_PINS | READER_PINS)
    for path in (args.producer_executable, args.producer_stdout,
                 args.producer_stderr):
        canonical(path, stat.S_ISREG)
        require(not inside(producer, path) and not inside(reader, path),
                "capture artifacts must be outside source snapshots")
    require(len({args.producer_executable, args.producer_stdout,
                 args.producer_stderr}) == 3, "capture artifact paths overlap")
    binary = file_digest(args.producer_executable)
    raw = read_regular(args.producer_stdout, 12000)
    stderr = read_regular(args.producer_stderr, 12000)
    require(args.producer_exit_status == 0 and stderr == b"",
            "native producer did not report ordinary success")
    decoded, full_crc, sub_crc = parse_capture(raw)
    data = serialize_data(decoded)
    expected = expected_stderr(full_crc, sub_crc)

    # All original and new authored source pins, raw capture and
    # independent record checks are complete before any data is written.
    # The caller must archive the actual native build/launch proof;
    # supplied capture bytes alone cannot attest the process.
    require(before_producer == pinned(producer, ORIGINAL_PINS | PRODUCER_PINS)
            and before_reader == pinned(reader, ORIGINAL_PINS | READER_PINS)
            and binary == file_digest(args.producer_executable)
            and raw == read_regular(args.producer_stdout, 12000)
            and stderr == read_regular(args.producer_stderr, 12000),
            "source or producer capture changed before freeze")
    separate_sources(producer, reader)
    receipt = {
        "schema": "treedb-page-wire-freeze/v1",
        "original_commit": ORIGINAL_COMMIT,
        "original_tree": ORIGINAL_TREE,
        "producer_source_pins": before_producer,
        "reader_source_pins_before_data": before_reader,
        "producer_executable": binary,
        "producer_exit_status_supplied_by_actual_runner": 0,
        "producer_stdout": file_record("producer.stdout", raw),
        "producer_stderr": file_record("producer.stderr", stderr),
        "capture_authority": "requires separate actual native process/toolchain/selected dependency proof",
        "records": [{"name": name, "bytes": size, "sha256": sha(decoded[name])}
                    for name, size in RECORDS],
        "full_crc": full_crc,
        "sub_crc": sub_crc,
        "data_go": {**file_record(DATA_PATH, data), "git": git(data)},
        "expected_reader_stdout": file_record("expected-reader.stdout", b""),
        "expected_reader_stderr": file_record("expected-reader.stderr", expected),
        "expected_reader_exit_status": 0,
    }
    payload = (json.dumps(receipt, indent=2, sort_keys=True) + "\n").encode("utf-8")
    # Exclusive writes; this helper never replaces an existing case or
    # repairs an incomplete prior freeze. The future normal gate checks
    # all actual retained bytes again before native/translation and Rust.
    evidence.mkdir()
    exclusive(evidence / "producer.stdout", raw)
    exclusive(evidence / "producer.stderr", stderr)
    exclusive(evidence / "expected-reader.stdout", b"")
    exclusive(evidence / "expected-reader.stderr", expected)
    exclusive(evidence / "wire_inputs.go", data)
    exclusive(reader / DATA_PATH, data)
    require(before_producer == pinned(producer, ORIGINAL_PINS | PRODUCER_PINS)
            and before_reader == pinned(reader, ORIGINAL_PINS | READER_PINS),
            "source changed while freezing actual input")
    exclusive(evidence / "PAGE-WIRE-FREEZE.json", payload)


if __name__ == "__main__":
    main()
