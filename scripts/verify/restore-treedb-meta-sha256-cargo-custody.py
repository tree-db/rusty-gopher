#!/usr/bin/env python3
"""Restore the one authenticated #861 resolution-only Cargo source artifact.

No source/index/network acquisition, metadata command, Rust build, or
application execution occurs here. The actual reader driver owns the separate
offline Cargo metadata/process and build evidence. The prior source-only probe
is historical custody, not a substitute for the generated reader's metadata.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import stat
from types import SimpleNamespace
import zipfile


HELPER_SHA256 = "447ee2276165c85b60a66fb79f0cd891a95570c089e30398c28de0634d69f10b"
ARTIFACT_ID = 17792242242
ARTIFACT_BYTES = 2258282
ARTIFACT_SHA256 = "51a58da132c4f72c5c4a4e7357c91aab2e9b5bb4086ceb718aad4855abe94918"
OLD_ROOT = Path("/home/runner/work/_temp/treedb-meta-sha256-source-custody")
EVIDENCE = {
    "SHA256-LOCKED-SOURCES.json": (174093, "ae17829f5b9702a654046252bfd37d15709eb520a4a7a2e48a80ca3a1455ced7"),
    "SHA256-LOCKED-TARGET.json": (14264, "5d694f2f281c8866997e883a0a45b86861a07e579af889a8fd7a984dcb24c986"),
    "cargo-home/config.toml": (232, "e8774743592501a33473bb73db6be7c68ccfe1800fd1ecb59686384982e74af9"),
    "logs/cargo-metadata.status.json": (190, "1748b0b3799f6c205743528bb360f5d5a185866ca61de5a0cc7d0bc881339570"),
    "logs/cargo-metadata.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "logs/cargo-metadata.stdout": (24888, "b3c7bb5510c6c06732246e9fdd6f2a03925a719eae0ce4b0fc16efc090e6db79"),
    "logs/cargo-version.status.json": (190, "f1762fb5d0f22e344b3aaecae31efcdd2081a3af01be7235988891240a4d4f42"),
    "logs/cargo-version.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "logs/cargo-version.stdout": (336, "4156fad61d15fbbe7720ea2eafb4637f026c1b07751c4d8f4c673742ef6f2ecd"),
    "logs/rustc-version.status.json": (190, "8cc7094af54ead18a87f53c303d33dfe830bf319f18db88ab4434dfb1dcf3719"),
    "logs/rustc-version.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "logs/rustc-version.stdout": (196, "b1008d5f7681db91d446d2bb0a07af00372bb6cb4d4599e95212e3a8edce4e11"),
    "metadata-request.json": (1075, "49dcb1ed59251ca32cb3ab98b13386a707ae8adb98839f6c6161ec43012ffa7a"),
    "prior-SHA256-LOCKED-SOURCES.json": (87970, "7dd9ab6792800707f1c03c445dfb9e162afe9013103d0bc1d03dd41f6ffc85e4"),
    "probe/Cargo.lock": (2397, "6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198"),
    "probe/Cargo.toml": (118, "45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0"),
    "probe/src/main.rs": (48, "b1fdb2010fddfd6f2dcfbdbcaf871385d2e1c7943a84fa021531dacd95dac642"),
    "request.json": (1577, "9a773d235eb68374b73b3bfb5b39d6d867a04d697ffb754c58edfa4c2384444d"),
}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def _source_helper():
    # Reuse only the exact protected source-custody implementation's pure
    # archive/member/license/metadata routines. No CLI or downloader call,
    # no bytecode writes to the protected compiler checkout.
    file = Path(__file__).resolve(strict=True).with_name(
        "prepare-treedb-meta-sha256-sources.py")
    require(file.is_file() and not file.is_symlink(), "missing protected SHA custody helper")
    raw = file.read_bytes()
    require(digest(raw) == HELPER_SHA256, "different protected SHA custody helper")
    ns = {"__file__": str(file), "__name__": "_exact_sha256_custody_source"}
    exec(compile(raw, str(file), "exec"), ns)
    return SimpleNamespace(**ns)


def _evidence_pin(name, raw):
    require((len(raw), digest(raw)) == EVIDENCE[name], "different actual retained evidence: " + name)


def _source_and_target(h, members):
    for name in EVIDENCE:
        _evidence_pin(name, members[name])
    source = h.unique_object(members["SHA256-LOCKED-SOURCES.json"])
    target = h.unique_object(members["SHA256-LOCKED-TARGET.json"])
    prior = h.unique_object(members["prior-SHA256-LOCKED-SOURCES.json"])
    require(source["schema"] == "treedb-meta-sha256-resolution-source/result-v1"
            and source["target"] == h.TARGET
            and source["manifest_sha256"] == h.CARGO_SHA256
            and source["lock_sha256"] == h.LOCK_SHA256
            and source["retained_source_sha256"] == h.RETAINED_SOURCE_SHA256
            and source["retained_stop_proof_sha256"] == h.RETAINED_STOP_PROOF_SHA256
            and source["resolution_only_archive_requested"] == "libc"
            and source["target_runtime_grant"] is False
            and source["application_execution"] is False and source["compilation"] is False
            and source["target_features_resolved"] is False
            and source["directory_source_config_sha256"] == digest(members["cargo-home/config.toml"]),
            "different actual resolution source scope")
    require(target["schema"] == "treedb-meta-sha256-resolution-target/result-v1"
            and target["source_receipt"] == {"path": str(OLD_ROOT / "SHA256-LOCKED-SOURCES.json"),
                                                "bytes": EVIDENCE["SHA256-LOCKED-SOURCES.json"][0],
                                                "sha256": EVIDENCE["SHA256-LOCKED-SOURCES.json"][1]}
            and target["metadata_sha256"] == digest(members["logs/cargo-metadata.stdout"])
            and target["target"] == h.TARGET
            and target["dependency_source_and_features_verified"] is True
            and target["resolution_only_archive"] == "libc"
            and target["resolution_only_metadata"] == {}
            and target["resolution_only_active_target"] is False
            and target["retained_source_sha256"] == h.RETAINED_SOURCE_SHA256
            and target["target_runtime_grant"] is False
            and target["actual_meta_translation_or_runtime_grant"] is False
            and target["application_execution"] is False and target["compilation"] is False,
            "different actual successful source-only target receipt")
    status = h.unique_object(members["logs/cargo-metadata.status.json"])
    require(status == {"exit": 0, "stderr_sha256": digest(b""),
                        "stdout_sha256": target["metadata_sha256"]},
            "different actual retained Cargo metadata completion")
    actual = h.unique_object(members["logs/cargo-metadata.stdout"])
    names = {p["name"] for p in actual["packages"]}
    require(names == set(h.ACTIVE) | {"go2rust-output"} and len(actual["packages"]) == len(names)
            and len(actual["resolve"]["nodes"]) == len(names)
            and set(target["features"]) == names,
            "different retained actual target-only package roster")
    return source, target, prior


def _source_projection(h, members, source, prior):
    expected_archives, expected_vendor = {}, {}
    old = {p["name"]: p for p in prior["packages"]}
    rows = {p["name"]: p for p in source["packages"]}
    require(set(old) == set(h.ACTIVE) and len(old) == len(prior["packages"]) == 9
            and set(rows) == set(h.LOCK_ROWS) and len(rows) == len(source["packages"]) == 10,
            "different retained actual archive source package roster")
    for name in (*h.ACTIVE, "libc"):
        row = rows[name]
        version, checksum, _ = h.LOCK_ROWS[name]
        dirname = name + "-" + version
        filename = dirname + ".crate"
        raw = members["archives/" + filename]
        require(row["name"] == name and row["version"] == version and row["checksum"] == checksum
                and digest(raw) == checksum
                and row["role"] == ("resolution_only" if name == "libc" else "target_source")
                and row["archive"] == {"path": str(OLD_ROOT / "archives" / filename),
                                        "bytes": len(raw), "sha256": checksum},
                "different actual original locked SHA archive: " + name)
        expected_archives[filename] = {"bytes": len(raw), "sha256": checksum, "execute_mode": 0}
        contents, modes, dirs = h.archive_members(raw, name, version)
        profiles = h.package_inputs(contents, name, version)
        rec = {}
        for rel, data in sorted(contents.items()):
            value = {"bytes": len(data), "sha256": digest(data),
                     "execute_mode": modes[rel] & 0o111, "archive_mode": modes[rel]}
            rec[rel] = value
            member = dirname + "/" + rel
            require(members["vendor/" + member] == data, "different original archive/vendor byte: " + member)
            expected_vendor[member] = {k: value[k] for k in ("bytes", "sha256", "execute_mode")}
        check = (json.dumps({"files": {k: v["sha256"] for k, v in rec.items()},
                             "package": checksum}, sort_keys=True) + "\n").encode()
        member = dirname + "/.cargo-checksum.json"
        require(members["vendor/" + member] == check
                and row["members"] == rec and row["explicit_archive_directories"] == sorted(dirs)
                and row["source_inputs"] == profiles
                and row["directory_source_checksum_sha256"] == digest(check),
                "different actual locked member/mode/source/license/checksum receipt: " + name)
        expected_vendor[member] = {"bytes": len(check), "sha256": digest(check), "execute_mode": 0}
        if name in old:
            for key in ("name", "version", "checksum", "members", "explicit_archive_directories",
                        "source_inputs", "directory_source_checksum_sha256"):
                require(row[key] == old[name][key], "different original nine source receipt: " + name)
    require(expected_archives == source["archives"]
            and expected_vendor == source["vendor"]
            and len(expected_vendor) == 360 and len(expected_archives) == 10
            and sum(len(p["members"]) for p in rows.values()) == 350
            and prior["archives"] == {k: v for k, v in expected_archives.items() if not k.startswith("libc-")}
            and prior["vendor"] == {k: v for k, v in expected_vendor.items() if not k.startswith("libc-")}
            and len(prior["vendor"]) == 164,
            "different complete actual ten archive/360 vendor or original nine source census")
    require(set(members) == set(EVIDENCE) | {"archives/" + k for k in expected_archives}
            | {"vendor/" + k for k in expected_vendor},
            "different complete retained 388-file artifact ownership")
    return expected_archives, expected_vendor


def restore_sha256_cargo_custody(artifact, output):
    h = _source_helper()
    artifact = h.canonical(artifact)
    raw = h.checked_bytes(artifact, ARTIFACT_BYTES, ARTIFACT_SHA256)
    require(len(raw) == ARTIFACT_BYTES, "different actual artifact byte length")
    out = Path(output)
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not os.path.lexists(out)
            and out != artifact and out not in artifact.parents,
            "nonexclusive restored SHA custody directory")
    members = {}
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        infos = archive.infolist()
        require(len(infos) == 388, "different actual retained source artifact member count")
        expanded = 0
        for info in infos:
            name = info.filename
            h.relative(name)
            mode = info.external_attr >> 16
            require(name not in members and not info.is_dir() and not info.flag_bits & 1
                    and stat.S_IFMT(mode) in (0, stat.S_IFREG)
                    and 0 <= info.file_size <= h.MAX_MEMBER,
                    "unexpected physical retained source member")
            expanded += info.file_size
            require(expanded <= h.MAX_EXPANDED, "retained SHA source member size limit")
            data = archive.read(info)
            require(len(data) == info.file_size, "different retained physical member length")
            members[name] = data
    source, target, prior = _source_and_target(h, members)
    archives, vendor = _source_projection(h, members, source, prior)
    out.mkdir(mode=0o700)
    # Upload artifacts retain regular files. Reproduce any explicit empty
    # archive source directories too, from the authenticated archive census.
    for row in source["packages"]:
        owner = out / "vendor" / (row["name"] + "-" + row["version"])
        owner.mkdir(parents=True, exist_ok=True)
        for rel in row["explicit_archive_directories"]:
            (owner / h.relative(rel)).mkdir(parents=True, exist_ok=True)
    for name, data in sorted(members.items()):
        member = out / h.relative(name)
        h.emit(member, data)
        if name.startswith("vendor/"):
            member.chmod(0o644 | vendor[name[len("vendor/"):]]["execute_mode"])
    require(h.directory_census(out / "archives") == archives
            and h.directory_census(out / "vendor") == vendor
            and set(h.directory_census(out)) == set(members),
            "different complete restored source/artifact physical census")
    # The historical cargo-home/config.toml and probe are evidence only.
    # The actual driver writes its own fresh offline directory-source config
    # referring to the new immutable vendor location.
    h.freeze_directory(out)
    require(h.checked_bytes(artifact, ARTIFACT_BYTES, ARTIFACT_SHA256) == raw,
            "different authenticated SHA source artifact during restoration")
    result = {"root": out, "vendor": out / "vendor", "source": source, "target": target,
              "source_sha256": EVIDENCE["SHA256-LOCKED-SOURCES.json"][1],
              "target_sha256": EVIDENCE["SHA256-LOCKED-TARGET.json"][1],
              "artifact_id": ARTIFACT_ID, "artifact_sha256": ARTIFACT_SHA256}
    _check_restored(h, result)
    return result


def _check_restored(h, custody):
    root = h.canonical(custody["root"], directory=True)
    vendor = h.canonical(custody["vendor"], directory=True)
    require(vendor == root / "vendor" and custody["artifact_id"] == ARTIFACT_ID
            and custody["artifact_sha256"] == ARTIFACT_SHA256,
            "different restored Cargo source custody root")
    for name, (size, pin) in EVIDENCE.items():
        raw = h.checked_bytes(root / h.relative(name), size, pin)
        require(len(raw) == size, "different restored exact source evidence bytes")
    source = h.unique_object(h.checked_bytes(root / "SHA256-LOCKED-SOURCES.json",
                                            EVIDENCE["SHA256-LOCKED-SOURCES.json"][0],
                                            EVIDENCE["SHA256-LOCKED-SOURCES.json"][1]))
    target = h.unique_object(h.checked_bytes(root / "SHA256-LOCKED-TARGET.json",
                                            EVIDENCE["SHA256-LOCKED-TARGET.json"][0],
                                            EVIDENCE["SHA256-LOCKED-TARGET.json"][1]))
    expected_dirs = set()
    for rel in source["vendor"]:
        for p in h.relative(rel).parents:
            if str(p) != ".":
                expected_dirs.add(p.as_posix())
    for row in source["packages"]:
        owner = row["name"] + "-" + row["version"]
        for rel in row["explicit_archive_directories"]:
            for p in (h.relative(owner + "/" + rel), *h.relative(owner + "/" + rel).parents):
                if str(p) != ".":
                    expected_dirs.add(p.as_posix())
    actual_dirs = set()
    for folder, dirs, _ in os.walk(vendor, followlinks=False):
        for dirname in dirs:
            directory = h.canonical(Path(folder) / dirname, directory=True)
            actual_dirs.add(directory.relative_to(vendor).as_posix())
    require(actual_dirs == expected_dirs, "different restored actual vendor directory census")
    require(source == custody["source"] and target == custody["target"]
            and custody["source_sha256"] == EVIDENCE["SHA256-LOCKED-SOURCES.json"][1]
            and custody["target_sha256"] == EVIDENCE["SHA256-LOCKED-TARGET.json"][1]
            and h.directory_census(root / "archives") == source["archives"]
            and h.directory_census(vendor) == source["vendor"],
            "different actual restored immutable archive/vendor/receipt bytes")
    return source, target, vendor


def _relative_resolution(records, crate, vendor):
    result = {}
    for name, original in records.items():
        record = dict(original)
        if name == "go2rust-output":
            owner = crate
            require(record["id"] == "path+" + owner.as_uri() + "#go2rust-output@0.0.0",
                    "different actual selected Cargo root path identity")
            # The generated reader root differs physically from the retained
            # metadata-only probe, but its actual package/version and target
            # shape still must match after the one root path relocation.
            record["id"] = "actual-command-root"
        else:
            owner = vendor / (name + "-" + record["version"])
        targets = []
        for original_target in record["targets"]:
            target = dict(original_target)
            absolute = Path(target["src_path"])
            require(absolute.is_absolute() and owner in absolute.parents
                    and Path(os.path.normpath(absolute)) == absolute,
                    "different actual Cargo target owner during relocation")
            target["src_path"] = absolute.relative_to(owner).as_posix()
            targets.append(target)
        record["targets"] = targets
        result[name] = record
    return result


def verify_generated_metadata(raw, generated, custody):
    """Verify actual separately recorded offline Cargo metadata. No subprocess."""
    h = _source_helper()
    source, target, vendor = _check_restored(h, custody)
    generated = h.canonical(generated, directory=True)
    root = h.canonical(custody["root"], directory=True)
    require(generated != root and generated not in root.parents and root not in generated.parents,
            "generated crate intersects historical immutable source/probe custody")
    manifest = h.checked_bytes(generated / "Cargo.toml", h.MAX_METADATA, h.CARGO_SHA256)
    lock = h.checked_bytes(generated / "Cargo.lock", h.MAX_METADATA, h.LOCK_SHA256)
    require(len(raw) <= h.MAX_METADATA and raw and source["target"] == h.TARGET,
            "missing actual bounded generated Cargo metadata")
    actual, inactive = h.resolve_features(raw, generated, vendor, resolution_only=True)
    require(inactive == target["resolution_only_metadata"] == {}
            and set(actual) == set(h.ACTIVE) | {"go2rust-output"}
            and _relative_resolution(actual, generated, vendor) ==
                _relative_resolution(target["features"], OLD_ROOT / "probe", OLD_ROOT / "vendor"),
            "different actual generated target-only locked graph/features/targets")
    require(h.checked_bytes(generated / "Cargo.toml", h.MAX_METADATA, h.CARGO_SHA256) == manifest
            and h.checked_bytes(generated / "Cargo.lock", h.MAX_METADATA, h.LOCK_SHA256) == lock,
            "different actual generated Cargo pair during metadata verification")
    _check_restored(h, custody)
    return {"schema": "treedb-meta-generated-sha256-resolution/v1",
            "artifact_id": ARTIFACT_ID, "artifact_sha256": ARTIFACT_SHA256,
            "source_sha256": custody["source_sha256"], "target_sha256": custody["target_sha256"],
            "metadata_sha256": digest(raw), "target": h.TARGET,
            "root_package_id": actual["go2rust-output"]["id"], "features": actual,
            "resolution_only_archive": "libc", "resolution_only_metadata": inactive,
            "resolution_only_active_target": False,
            "custody_verification_only": True}
