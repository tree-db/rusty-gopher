#!/usr/bin/env python3
"""Restore only the already acquired exact TreeDB page source preseed.

The authorized retained artifact came from user-dispatched source
selection run 51608061088. Its metadata command exited zero before the
source roster assertion stopped further evidence retention. Rebuild no
missing archive and fetch no Go toolchain/module; the actual complete
original checkout is a separate pinned source-only input. The corrected
ordinary collector subsequently performs one fresh cache-only go list.
No Go package execution, generator, native reader, DB or Rust translation.
"""
import argparse
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys
import tarfile
import types
import zipfile

ARTIFACT_ID = 17776784654
SOURCE_RUN = 51608061088
SOURCE_HEAD = "cbe1c80022fa21743bc9340604129e8dc9e886de"
ARTIFACT_BYTES = 72989261
ARTIFACT_SHA256 = "299f55dbfbf86202be65e47a042eb91f2c07858edd8a07ac82961f8a7bc746df"
ARTIFACT_MEMBERS = 655
COLLECTOR_SHA256 = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
GO_TAR = "toolchain/go1.26.3.linux-amd64.tar.gz"
GO_TAR_BYTES = 66862230
GO_TAR_SHA256 = "2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556"
GO_BIN_BYTES = 15434598
GO_BIN_SHA256 = "d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"
PRESEED_MEMBER = "preseed/PAGE-MODULE-PRESEED.json"
PRESEED_BYTES = 197682
PRESEED_SHA256 = "978b0140879aaa6fff8d61a911a4f096e771a875591957231ab5ae96a8db628c"
LICENSE_MEMBER = "licenses/TreeDB-LICENSE"
LICENSE_BYTES = 1071
LICENSE_SHA256 = "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"
OLD_LIST_MEMBER = "selection/go-list-page.stdout"
OLD_LIST_BYTES = 222417
OLD_LIST_SHA256 = "22167879c896a6fbf7fa2ce2477903d2c16a7ed2d436e8ac814dd8df8326db04"
OLD_KNOWN_SHA256 = "bd1088264c7871f68e2047447fa8d89d3f9d2d8dbbe12a06c7d7c580d448a123"
MODULE_PIN = (
    ("github.com/tree-db/go-crc32-asm", "v0.1.0",
     "h1:E5SDZL6X4kDosvo+zV4kLtnxV6+Uc0j47wbcfWj/1pk=",
     "h1:EpR2vvQOWOcIJAr5BhzfP6mFNkcoFwf5nE2vAKf/CQY=",
     20, 21363, "f55517e8e8ef800a3b0d1cf8608cd3044924bbd52f6488500e70110437fcf599"),
    ("golang.org/x/sys", "v0.48.0",
     "h1:bbX/i/6MgT9BVLM9RT1thmxL04yeTAhbEz4SyadbXoo=",
     "h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og=",
     554, 2094772, "3a47e06431ba1e24d5b2aca3a7ce31fd13faff34df3e5d8e63f105ff9d0c1786"),
)
MAX_MEMBER = 100 * 1024 * 1024
MAX_TOTAL = 256 * 1024 * 1024


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def regular(path):
    path = Path(path)
    req(path.is_absolute() and path == path.resolve(strict=True)
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical retained input file")
    return path


def directory(path):
    path = Path(path)
    req(path.is_absolute() and path == path.resolve(strict=True)
        and stat.S_ISDIR(path.lstat().st_mode), "noncanonical retained source directory")
    return path


def rel(name):
    path = PurePosixPath(name)
    req(name and not path.is_absolute() and path.as_posix() == name and path.parts
        and all(part not in ("", ".", "..") for part in path.parts)
        and not any(c in name for c in ("\\", "\x00", "\r", "\n")),
        "noncanonical retained artifact member")
    return path


def exact(raw, size, digest, label):
    req(type(size) is int and 0 <= size <= MAX_MEMBER
        and len(raw) == size and isinstance(digest, str) and sha(raw) == digest,
        "different exact retained input: " + label)
    return raw


def obj(raw):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            req(key not in result, "duplicate retained receipt field")
            result[key] = value
        return result
    value = json.loads(raw, object_pairs_hook=unique)
    req(isinstance(value, dict), "different retained receipt object")
    return value


def emit(path, raw):
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as f:
        f.write(raw)
    req(path.read_bytes() == raw, "retained input write changed")


def emit_json(path, value):
    emit(path, (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=True) + "\n").encode())


def load_collector(path):
    raw = regular(path).read_bytes()
    req(sha(raw) == COLLECTOR_SHA256, "different exact corrected selection collector")
    module = types.ModuleType("retained_page_library_collector")
    module.__file__ = str(path)
    sys.dont_write_bytecode = True
    exec(compile(raw, str(path), "exec"), module.__dict__)
    req(tuple(module.KNOWN_CACHE_MODULES) == tuple(row[:4] for row in MODULE_PIN)
        and module.COMMIT == ORIGINAL_COMMIT and module.TREE == ORIGINAL_TREE,
        "different fixed source pins in selection collector")
    return module


def restore(a, collector):
    artifact = regular(a.artifact)
    req(artifact.stat().st_size == ARTIFACT_BYTES, "different actual retained artifact length")
    raw_zip = exact(artifact.read_bytes(), ARTIFACT_BYTES, ARTIFACT_SHA256, "raw source artifact")
    # This is the single previously authenticated immutable artifact.
    # Copy solely enumerated members, never extract ZIP paths wholesale.
    out = a.out
    req(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
        and not out.exists() and not out.is_symlink(), "nonexclusive retained replay output")
    original = directory(a.original)
    req(out != original and out not in original.parents and original not in out.parents,
        "retained source replay overlaps original checkout")
    out.mkdir(mode=0o700)
    records = {}
    with zipfile.ZipFile(io.BytesIO(raw_zip)) as z:
        members = {}
        expanded = 0
        for entry in z.infolist():
            name = entry.filename
            rel(name.rstrip("/") if entry.is_dir() else name)
            req(name not in members and entry.file_size >= 0
                and entry.file_size <= MAX_MEMBER, "different retained artifact member census")
            if entry.is_dir():
                req(entry.file_size == 0, "nonempty retained artifact directory")
            else:
                req(stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG),
                    "nonregular retained artifact member")
            expanded += entry.file_size
            req(expanded <= MAX_TOTAL, "retained artifact expanded byte bound")
            members[name] = entry
        req(len(members) == ARTIFACT_MEMBERS, "different actual retained artifact member count")

        def take(name, size, digest, destination=None):
            rel(name)
            entry = members.get(name)
            req(entry is not None and not entry.is_dir() and entry.file_size == size,
                "missing exact retained artifact member: " + name)
            data = exact(collector.archive_member_bytes(z, entry), size, digest, name)
            if destination is not None:
                emit(out / rel(destination), data)
                req(destination not in records, "duplicate retained output")
                records[destination] = {"bytes": size, "sha256": digest}
            return data

        take(GO_TAR, GO_TAR_BYTES, GO_TAR_SHA256, GO_TAR)
        prior_raw = take(PRESEED_MEMBER, PRESEED_BYTES, PRESEED_SHA256, PRESEED_MEMBER)
        preseed = obj(prior_raw)
        req(preseed.get("schema") == "treedb-page-module-preseed/result-v1"
            and preseed.get("original_commit") == ORIGINAL_COMMIT
            and preseed.get("original_tree") == ORIGINAL_TREE
            and preseed.get("application_execution") is False
            and preseed.get("startup_effect_authority") is False,
            "different actual successful retained preseed receipt")
        take(LICENSE_MEMBER, LICENSE_BYTES, LICENSE_SHA256, LICENSE_MEMBER)
        req(regular(original / "LICENSE").read_bytes() == (out / LICENSE_MEMBER).read_bytes(),
            "different actual pinned original source notice")
        take(OLD_LIST_MEMBER, OLD_LIST_BYTES, OLD_LIST_SHA256, "retained-before-selection/go-list-page.stdout")
        old_known = "selection/known-source-prerequisites.json"
        take(old_known, members[old_known].file_size, OLD_KNOWN_SHA256,
             "retained-before-selection/known-source-prerequisites.json")
        old_cache = PurePosixPath(preseed["actual_module_cache"])
        req(old_cache.is_absolute() and old_cache.name == "modcache",
            "different original retained module cache identity")
        old_preseed = old_cache.parent
        req(len(preseed["modules"]) == len(MODULE_PIN), "different actual retained module receipt census")
        expected_cache_members = set()
        for j, (pin, module) in enumerate(zip(MODULE_PIN, preseed["modules"], strict=True), 1):
            path, version, module_sum, mod_sum, count, zip_bytes, zip_sha = pin
            req((module["path"], module["version"], module["sum"], module["go_mod_sum"]) == pin[:4],
                "different exact retained original module identity")
            cache = module["cache"]
            req((cache["path"], cache["version"], cache["sum"], cache["go_mod_sum"]) == pin[:4],
                "different exact retained cache identity")
            req(cache["archive"]["bytes"] == zip_bytes and cache["archive"]["sha256"] == zip_sha,
                "different exact retained original module archive")
            prefix = f"cache/download/{path}/@v/{version}"
            module_root = f"{path}@{version}"
            req(cache["root"] == str(old_cache / module_root)
                and isinstance(cache["extracted"], dict) and len(cache["extracted"]) == count
                and cache["extracted"] == module["members"],
                "different exact retained extracted module census")
            for field, suffix in (("archive", ".zip"), ("mod", ".mod"), ("info", ".info"), ("ziphash", ".ziphash")):
                record = cache[field]
                cache_rel = prefix + suffix
                req(record["path"] == str(old_cache / cache_rel), "different retained cache record path")
                name = "preseed/modcache/" + cache_rel
                take(name, record["bytes"], record["sha256"], name)
                expected_cache_members.add(name)
            for member, record in sorted(cache["extracted"].items()):
                rel(member)
                name = "preseed/modcache/" + module_root + "/" + member
                take(name, record["bytes"], record["sha256"], name)
                expected_cache_members.add(name)
            for suffix in (".zip", ".mod", ".info"):
                record = module["official_responses"][suffix]
                req(record["file"] == f"{path}/@v/{version}" + suffix,
                    "different retained raw module response member")
                name = "preseed/file-proxy/" + record["file"]
                take(name, record["bytes"], record["sha256"], name)
            for notice in module["notices"]:
                prior_path = PurePosixPath(notice["path"])
                req(prior_path.parent == old_preseed / "licenses" / str(j),
                    "different original retained module license path")
                name = f"preseed/licenses/{j}/{prior_path.name}"
                take(name, notice["bytes"], notice["sha256"], name)
        actual_cache_members = {name for name, item in members.items()
                                if name.startswith("preseed/modcache/") and not item.is_dir()}
        req(actual_cache_members == expected_cache_members, "different complete retained module cache member set")
    req(artifact.read_bytes() == raw_zip, "retained artifact changed during extraction")
    # Only the exact checksum-authenticated official tar is expanded.
    with tarfile.open(out / GO_TAR, mode="r:gz") as tar:
        tar.extractall(path=out / "toolchain", filter="data")
    goroot = directory(out / "toolchain/go")
    go = regular(goroot / "bin/go")
    exact(go.read_bytes(), GO_BIN_BYTES, GO_BIN_SHA256, "actual retained Go executable")
    req(regular(goroot / "VERSION").read_bytes().splitlines()[0] == b"go1.26.3",
        "different retained Go release")
    modcache = directory(out / "preseed/modcache")
    # Existing independent checksum/source validator repeats the original
    # h1 and complete extracted archive/byte census before the fresh go list.
    known = collector.check_known_sources(goroot, modcache, collector.module_sums(original))
    emit_json(out / "RESTORED-PRESEED.json", {
        "schema": "treedb-page-retained-preseed/result-v1",
        "source_run": SOURCE_RUN, "source_head": SOURCE_HEAD, "artifact_id": ARTIFACT_ID,
        "artifact_sha256": ARTIFACT_SHA256, "prior_preseed_sha256": PRESEED_SHA256,
        "prior_go_list_sha256": OLD_LIST_SHA256, "original_commit": ORIGINAL_COMMIT,
        "original_tree": ORIGINAL_TREE, "go_binary_sha256": GO_BIN_SHA256,
        "restored_files": records, "current_known_source_prerequisites": known,
        "new_toolchain_or_module_acquisition": False, "program_execution": False,
        "startup_effect_authority": False,
    })
    return out


def selection_roster(collector, raw):
    # Compare the actual source and dependency roster, not transient
    # export archives, build IDs, stale/cache status or compiler timings.
    fields = (
        "ImportPath", "Name", "Standard", "Goroot", "DepOnly", "ForTest",
        "GoFiles", "CompiledGoFiles", "IgnoredGoFiles", "SFiles", "HFiles",
        "CFiles", "CXXFiles", "MFiles", "FFiles", "SwigFiles", "SwigCXXFiles",
        "SysoFiles", "EmbedFiles", "EmbedPatterns", "IgnoredOtherFiles",
        "CgoFiles", "Imports", "ImportMap", "Deps",
    )
    rows = collector.decode_rows(raw)
    req(len(rows) == 97, "different actual retained selected package count")
    out = []
    for row in rows:
        module = row.get("Module")
        module_identity = None if module is None else {
            k: module.get(k) for k in ("Path", "Version", "Sum", "GoModSum", "GoVersion", "Main", "Replace")
        }
        out.append(({key: row.get(key) for key in fields}, module_identity))
    return out


def compare(a, collector):
    out = directory(a.out)
    prior = regular(out / "RESTORED-PRESEED.json").read_bytes()
    doc = obj(prior)
    req(doc.get("schema") == "treedb-page-retained-preseed/result-v1"
        and doc.get("artifact_sha256") == ARTIFACT_SHA256
        and doc.get("prior_go_list_sha256") == OLD_LIST_SHA256,
        "missing actual retained preseed success")
    old = exact(regular(out / "retained-before-selection/go-list-page.stdout").read_bytes(),
                OLD_LIST_BYTES, OLD_LIST_SHA256, "prior successful metadata bytes")
    current = regular(out / "selection/go-list-page.stdout").read_bytes()
    now = regular(out / "selection/PAGE-LIBRARY-SELECTION-ONLY.json").read_bytes()
    result = obj(now)
    req(result.get("schema") == "treedb-page-library-selection-only/result-v1"
        and result.get("original_commit") == ORIGINAL_COMMIT
        and result.get("original_tree") == ORIGINAL_TREE
        and result.get("raw_go_list", {}).get("sha256") == sha(current)
        and result.get("program_execution") is False
        and result.get("rust_translation") is False
        and result.get("startup_effect_authority") is False
        and result.get("native_reader_source_selection") is False,
        "different actual corrected source-only selection success")
    req(selection_roster(collector, old) == selection_roster(collector, current),
        "different real selected source/dependency roster on retained-input replay")
    emit_json(out / "RETAINED-SELECTION-PROOF.json", {
        "schema": "treedb-page-retained-selection/result-v1",
        "source_run": SOURCE_RUN, "source_head": SOURCE_HEAD, "artifact_id": ARTIFACT_ID,
        "artifact_sha256": ARTIFACT_SHA256, "prior_go_list_sha256": OLD_LIST_SHA256,
        "restored_preseed_receipt_sha256": sha(prior),
        "current_go_list_sha256": sha(current), "current_selection_receipt_sha256": sha(now),
        "same_actual_selected_source_and_import_roster": True,
        "current_fresh_export_inventory": True,
        "native_reader_source_selection": False, "program_execution": False,
        "rust_translation": False, "startup_effect_authority": False,
    })


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("mode", choices=("restore", "compare"))
    p.add_argument("--artifact", type=Path)
    p.add_argument("--original", type=Path)
    p.add_argument("--collector", required=True, type=Path)
    p.add_argument("--out", required=True, type=Path)
    a = p.parse_args()
    collector = load_collector(a.collector)
    if a.mode == "restore":
        req(a.artifact is not None and a.original is not None,
            "missing exact retained artifact or original checkout")
        restore(a, collector)
    else:
        req(a.artifact is None and a.original is None,
            "unneeded source acquisition inputs for retained replay comparison")
        compare(a, collector)


if __name__ == "__main__":
    main()
