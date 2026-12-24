#!/usr/bin/env python3
"""Restore the nine actual #861 SHA source archives without reacquisition.

The first native Meta Rust source-preparation run authenticated all nine
sources and stopped only at offline resolution of already-locked libc.
This helper restores exactly those prior raw archives for the one permitted
metadata completion attempt. It does not download, compile, or run anything.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import stat
import zipfile

OUTER_BYTES = 467059
OUTER_SHA = "501143163b5bf7a43ef0277cd2ba3bc0b9ab28e1c18f7f9b9c446c965dafa899"
SOURCE_RECEIPT = (87970, "7dd9ab6792800707f1c03c445dfb9e162afe9013103d0bc1d03dd41f6ffc85e4")
STDERR_SHA = "e65f617c9d8e21f7bb8cde4fb7c4263733dd28497085758049b73c030425ff5b"
OLD_MANIFEST_SHA = "45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0"
OLD_LOCK_SHA = "6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198"
PINS = {
    "archives/block-buffer-0.10.4.crate": (10538, "3078c7629b62d3f0439517fa394996acacc5cbc91c5a20d8c658e77abd503a71"),
    "archives/cfg-if-1.0.4.crate": (9360, "9330f8b2ff13f34540b44e946ef35111825727b38d33286ef986142615121801"),
    "archives/cpufeatures-0.2.17.crate": (13466, "59ed5838eebb26a2bb2e58f6d5b5316989ae9d08bab10e0e6d103e656d1b0280"),
    "archives/crypto-common-0.1.6.crate": (8760, "1bfb12502f3fc46cca1bb51ac28df9d618d813cdc3d2f25b9fe775a34af26bb3"),
    "archives/digest-0.10.7.crate": (19557, "9ed9a281f7bc9b7576e61468ba615a66a5c8cfdff42420a70aa82701a3b1e292"),
    "archives/generic-array-0.14.7.crate": (15950, "85649ca51fd72272d7821adaf274ad91c288277713d9c18820d8499a7ff69e9a"),
    "archives/sha2-0.10.9.crate": (29271, "a7507d819769d01a365ab707794a4084392c824f54a7a6a7862f8c3d0892b283"),
    "archives/typenum-1.19.0.crate": (76414, "562d481066bde0658276a35467c4af00bdc6ee726305698a55b86e61d7ad82bb"),
    "archives/version_check-0.9.5.crate": (15554, "0b928f33d975fc6ad9f86c8f283853ad26bdd5b10b7f1542aa2fa15e2289105a"),
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def object_json(raw):
    def unique(pairs):
        answer = {}
        for key, value in pairs:
            req(key not in answer, "duplicate prior source custody JSON key")
            answer[key] = value
        return answer
    value = json.loads(raw, object_pairs_hook=unique)
    req(type(value) is dict, "different prior source custody JSON object")
    return value


def canonical_relative(name):
    p = PurePosixPath(name)
    req(bool(p.parts) and not p.is_absolute() and p.as_posix() == name
        and all(k not in ("", ".", "..") for k in p.parts)
        and not any(c in name for c in "\\\x00\r\n"), "different actual prior source member path")
    return p


def restore_actual_nine(artifact, out):
    req(artifact.is_absolute() and artifact.resolve(strict=True) == artifact
        and stat.S_ISREG(artifact.lstat().st_mode), "noncanonical prior source artifact")
    raw = artifact.read_bytes()
    req(len(raw) == OUTER_BYTES and sha(raw) == OUTER_SHA, "different actual #861 nine-source artifact")
    req(out.is_absolute() and out.parent.resolve(strict=True) == out.parent
        and not os.path.lexists(out), "nonexclusive prior archive restoration")
    out.mkdir(mode=0o700)
    staged = out / "archives"
    staged.mkdir()
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members = {}
        expanded = 0
        for item in z.infolist():
            name = item.filename
            canonical_relative(name)
            req(not item.is_dir() and name not in members
                and stat.S_IFMT(item.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= item.file_size <= 16 * 1024 * 1024, "different exact prior regular ZIP member")
            expanded += item.file_size
            members[name] = item
        req(len(members) == 190 and expanded <= 16 * 1024 * 1024, "different prior complete source artifact census")
        def read(name, size=None, digest=None):
            item = members.get(name)
            req(item is not None and (size is None or item.file_size == size), "missing prior exact source member " + name)
            value = z.read(item)
            req(len(value) == item.file_size and (digest is None or sha(value) == digest),
                "different exact prior source bytes " + name)
            return value
        source_raw = read("SHA256-LOCKED-SOURCES.json", *SOURCE_RECEIPT)
        source = object_json(source_raw)
        stop_raw = read("STOP.json")
        stop = object_json(stop_raw)
        req(source["schema"] == "treedb-meta-sha256-source/result-v1"
            and source["manifest_sha256"] == OLD_MANIFEST_SHA and source["lock_sha256"] == OLD_LOCK_SHA
            and source["target"] == "x86_64-unknown-linux-gnu" and len(source["packages"]) == 9
            and source["locked_inactive_archive_not_requested"] == "libc"
            and source["application_execution"] is False and source["compilation"] is False
            and source["target_features_resolved"] is False
            and stop == {"schema": "treedb-meta-sha256-source/stop-v1", "phase": "offline_target_metadata",
                         "reason": "offline exact SHA metadata refused; preserve source artifacts, no additional acquisition",
                         "additional_acquisition_authorized": False, "application_execution": False, "compilation": False},
            "different actual prior nine-source metadata stop")
        status_raw = read("logs/cargo-metadata.status.json")
        status = object_json(status_raw)
        stderr_raw = read("logs/cargo-metadata.stderr", digest=STDERR_SHA)
        req(not read("logs/cargo-metadata.stdout")
            and status == {"exit": 101, "stdout_sha256": sha(b""), "stderr_sha256": STDERR_SHA}
            and stderr_raw.startswith(b"error: no matching package named `libc` found\n"),
            "different actual only measured metadata input miss")
        req(set(PINS) == {name for name in members if name.startswith("archives/")}
            and len(source["archives"]) == 9 and len(source["vendor"]) == 164
            and {"vendor/" + name for name in source["vendor"]} ==
                {name for name in members if name.startswith("vendor/")},
            "different prior exact nine archive and vendor roster")
        for name, rec in sorted(source["vendor"].items()):
            read("vendor/" + name, rec["bytes"], rec["sha256"])
        archive_rows = []
        for name, pin in sorted(PINS.items()):
            value = read(name, *pin)
            filename = PurePosixPath(name).name
            rec = source["archives"][filename]
            req((rec["bytes"], rec["sha256"]) == pin, "different actual prior locked archive")
            target = staged / filename
            with target.open("xb") as file:
                file.write(value)
            req(sha(target.read_bytes()) == pin[1], "different restored actual prior archive")
            target.chmod(0o444)
            archive_rows.append({"file": filename, "bytes": pin[0], "sha256": pin[1]})
        req(len(list(staged.iterdir())) == 9 and artifact.read_bytes() == raw,
            "prior source artifact or actual retained archive projection changed")
    for name, value in (("SHA256-LOCKED-SOURCES.json",source_raw),("PRIOR-STOP.json",stop_raw),
                        ("prior-cargo-metadata.status.json",status_raw),("prior-cargo-metadata.stderr",stderr_raw)):
        with (out / name).open("xb") as file:
            file.write(value)
    staged.chmod(0o555)
    doc = {"schema": "treedb-meta-sha256-retained-nine-restoration/v1", "source_artifact_sha256": OUTER_SHA,
           "source_artifact_bytes": OUTER_BYTES, "prior_source_receipt_sha256": SOURCE_RECEIPT[1],
           "prior_metadata_stderr_sha256": STDERR_SHA, "archives": archive_rows,
           "prior_sources_reacquired": False, "new_source_acquisition": False}
    with (out / "RESTORED-NINE-SOURCES.json").open("x", encoding="utf-8") as file:
        json.dump(doc, file, sort_keys=True, indent=2)
        file.write("\n")
    return staged


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--artifact", type=Path, required=True)
    p.add_argument("--out", type=Path, required=True)
    a = p.parse_args()
    restore_actual_nine(a.artifact, a.out)
