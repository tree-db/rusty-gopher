#!/usr/bin/env python3
"""Replay the actual #857 source-only writer metadata after its single further measured miss.

Restore the already retained source tree, old Go/two-module archive and actual
verified eight-module cache. Only the separately reviewed exact-one source acquisition is permitted.
No new checkout, arbitrary transitive fetch, native program or DB execution.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys
import types
import zipfile

NATIVE_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
WRITER_SHA = "b2a01183c04a3a612079f1866de79d98bd7e1f69293c779c08677c54f9b8fb93"
COLLECTOR_SHA = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
RESTORE_SHA = "4f14e94e4b396f34e5561dc83630078577770990c27020bdad26a196eb2fd8f1"
EIGHT_SHA = "4eae2ee300a6934f482bae59556eaecde313648c089ebd23c6d7131eb882652b"
SOURCE_ARTIFACT = (329166554, "bfc92bcf04f90637639aca717d5bbc1121219644cffecc9dd60e767fb283ffdb")
SOURCE_MEMBERS = 2266
PRIOR_EIGHT_RECEIPT_SHA = "9ebb2ddbf677b20f49556d4ea04c81c1070da49431b534a23cbdae8ce22fa31c"
PRIOR_COMBINED_SHA = "c33a08b9589686e27b0a4d2217088227033daaa6712502675c21d5fa41628b51"
PRIOR_EIGHT_CACHE_FILES = 2196
PRIOR_COMBINED_CACHE_FILES = 2778
ONE_PIN = ("github.com/klauspost/compress", "v1.20.5",
           "h1:rJj5VjH4xQxbnLphg6eqUcDxRFCw1jpMdDY9qXlrwSs=",
           "h1:LUdAzn7YLVvxLpc7y3V1m40wESHTgc1422pwwBSKYuI=")
SOURCE_BLOBS = 5702
SOURCE_BYTES = 105431299
SOURCE_INDEX = (1593437, "b3501896ea1bc40069992ccc9f0c32decbdac990646c88fcc3532136bdc11a65")
SOURCE_ZIP = (23983235, "28f9c7b312af976459e5ebf99b6419d0897c9630867ecc2d8167aa4e02634af8")
PRIOR_STOP = (321, "ea977e63322504409c20bec26707c575a69daf06b8772b5d1bf1f24322183f70")
PRIOR_LIST = (954937, "d3ca4b870d11dca5dc890d1f634404dbeceab13f0afbd699e57dcb9b3889570e")
PRIOR_ISSUES = (20616, "1eb3e206b4ae1143408bb3616a926efdd351ca0891ad76ffdab2e4ccf41e0fda")
PRIOR_STDERR = b"go: downloading github.com/klauspost/compress v1.20.5\n"
_PHASE, _PROOF = "prerequisite", None


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def members(nd, z, count):
    rows = {}
    for item in z.infolist():
        nd.rel(item.filename)
        require(not item.is_dir() and item.filename not in rows
                and stat.S_IFMT(item.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= item.file_size <= nd.LIMIT, "different retained regular ZIP member")
        rows[item.filename] = item
    require(len(rows) == count, "different exact retained ZIP roster")
    return rows


def tree_hash(rows):
    """Reconstruct original Git tree identity from exact modeful blob rows."""
    root = {}
    for row in rows:
        path = row["path"].split("/")
        owner = root
        for part in path[:-1]:
            owner = owner.setdefault(part, {})
            require(isinstance(owner, dict), "different original tree path collision")
        require(path[-1] not in owner, "duplicate original source blob")
        owner[path[-1]] = (row["mode"], row["git"])
    def digest(node):
        body = bytearray()
        names = sorted(node, key=lambda k: (k + ("/" if isinstance(node[k], dict) else "")).encode("utf-8"))
        for name in names:
            value = node[name]
            mode, oid = ("40000", digest(value)) if isinstance(value, dict) else value
            body.extend(mode.encode("ascii") + b" " + name.encode("utf-8") + b"\0" + bytes.fromhex(oid))
        return hashlib.sha1(b"tree " + str(len(body)).encode("ascii") + b"\0" + body,
                            usedforsecurity=False).hexdigest()
    return digest(root)


def check_source_modes(root, modes):
    for name, mode in modes.items():
        actual = (root / name).lstat().st_mode
        require(stat.S_ISREG(actual) and bool(actual & stat.S_IXUSR) == (mode == "100755"),
                "different actual original source executable mode: " + name)


def authenticate_open_archive(file, expected):
    before = os.fstat(file.fileno())
    file.seek(0)
    digest = hashlib.sha256()
    for chunk in iter(lambda: file.read(1024 * 1024), b""):
        digest.update(chunk)
    after = os.fstat(file.fileno())
    require(before.st_size == after.st_size == expected[0]
            and (before.st_ino, before.st_mtime_ns) == (after.st_ino, after.st_mtime_ns)
            and digest.hexdigest() == expected[1], "different exact retained replay artifact")
    file.seek(0)


def restore_source(nd, c, writer, eight, artifact, proof):
    # The latest actual retained replay already contains the exact full
    # original source ZIP, census, prior STOP and authenticated eight
    # module source/cache receipt. Do not fetch or checkout them again.
    path = nd.regular(artifact)
    with path.open("rb") as artifact_file:
        authenticate_open_archive(artifact_file, SOURCE_ARTIFACT)
        with zipfile.ZipFile(artifact_file) as z:
            roster = members(nd, z, SOURCE_MEMBERS)
            def take(name, pin):
                item = roster.get(name)
                require(item is not None and (pin[0] is None or item.file_size == pin[0]),
                        "missing retained source/cache member " + name)
                raw = c.archive_member_bytes(z, item)
                require(len(raw) == item.file_size and nd.sha(raw) == pin[1],
                        "different retained source/cache member " + name)
                return raw
            census_raw = take("ORIGINAL-SOURCE-CENSUS.json", SOURCE_INDEX)
            source_zip = take("original-tracked-source.zip", SOURCE_ZIP)
            prior = take("prior-writer-STOP.json", PRIOR_STOP)
            require(nd.object_json(prior)["phase"] == "actual_cache_only_writer_library_metadata",
                    "different actual first source-only STOP")
            latest_stop = c.archive_member_bytes(z, roster["STOP.json"])
            require(nd.object_json(latest_stop) == {
                "database_execution": False, "new_original_checkout": False,
                "new_transitive_acquisition": False, "phase": "actual_cache_only_writer_library_metadata",
                "program_execution": False,
                "reason": "actual writer metadata incomplete; retain exact new missing-input STOP, no additional acquisition",
                "schema": "treedb-writer-library-metadata-only/stop-v2"},
                "different actual retained second metadata STOP")
            stderr = c.archive_member_bytes(z, roster["go-list-writer.stderr"])
            require(stderr == PRIOR_STDERR, "different actual measured single new module intent")
            eight_raw = take("eight-source/WRITER-MISSING-MODULES-PRESEED.json",
                             (None, PRIOR_EIGHT_RECEIPT_SHA))
            combined_raw = take("COMBINED-MODULE-CACHE.json", (None, PRIOR_COMBINED_SHA))
            eighth = nd.object_json(eight_raw)
            prior_combined = nd.object_json(combined_raw)
            for name, raw in (("ORIGINAL-SOURCE-CENSUS.json", census_raw),
                              ("original-tracked-source.zip", source_zip),
                              ("prior-writer-STOP.json", prior), ("prior-eight-writer-STOP.json", latest_stop),
                              ("prior-eight-writer-list.stdout", take("go-list-writer.stdout", PRIOR_LIST)),
                              ("prior-eight-writer-list.stderr", stderr),
                              ("prior-eight-writer-issues.json", take("ACTUAL-METADATA-ISSUES.json", PRIOR_ISSUES)),
                              ("RETAINED-EIGHT-MODULES-PRESEED.json", eight_raw),
                              ("PRIOR-COMBINED-MODULE-CACHE.json", combined_raw)):
                nd.emit(proof / name, raw)
            require(eighth["schema"] == "treedb-writer-exact-eight-module-preseed/result-v1"
                    and eighth["original_commit"] == nd.ORIGINAL_COMMIT and eighth["original_tree"] == nd.ORIGINAL_TREE
                    and eighth["cache_regular_files"] == PRIOR_EIGHT_CACHE_FILES
                    and eighth["application_execution"] is False and eighth["native_build"] is False
                    and eighth["new_transitive_acquisition"] is False
                    and [(x["path"],x["version"],x["sum"],x["go_mod_sum"]) for x in eighth["modules"]]
                        == list(eight.MISSING),
                    "different actual retained eight-module source receipt")
            prior_cache = PurePosixPath(eighth["actual_module_cache"])
            require(str(prior_cache) == "/home/runner/work/_temp/treedb-original-writer-source-replay/eight-source/modcache",
                    "different actual prior eight cache location")
            retained = proof / "retained-eight-cache"
            retained.mkdir()
            expected = set()
            for module in eighth["modules"]:
                path, version = module["path"], module["version"]
                escaped = c.escape_module(path) + "@" + c.escape_module(version)
                prefix = "cache/download/" + c.escape_module(path) + "/@v/" + c.escape_module(version)
                rec = module["cache"]
                require(rec["root"] == str(prior_cache / escaped)
                        and rec["extracted"] == module["members"], "different prior eight cache owner")
                for key, suffix in (("archive",".zip"),("mod",".mod"),("info",".info"),("ziphash",".ziphash")):
                    relative = prefix + suffix
                    pin = rec[key]
                    require(pin["path"] == str(prior_cache / relative), "different prior eight raw cache path")
                    member = "eight-source/modcache/" + relative
                    require(member not in expected, "duplicate prior eight cache member")
                    expected.add(member)
                    nd.emit(retained / nd.rel(relative), take(member, (pin["bytes"],pin["sha256"])))
                for name, pin in rec["extracted"].items():
                    relative = escaped + "/" + name
                    member = "eight-source/modcache/" + relative
                    require(member not in expected, "duplicate prior eight extracted member")
                    expected.add(member)
                    nd.emit(retained / nd.rel(relative), take(member, (pin["bytes"],pin["sha256"])))
            require(len(expected) == PRIOR_EIGHT_CACHE_FILES
                    and expected == {name for name in roster if name.startswith("eight-source/modcache/")},
                    "different complete retained eight source cache census")
        authenticate_open_archive(artifact_file, SOURCE_ARTIFACT)
    doc = nd.object_json(census_raw)
    require(doc["schema"] == "treedb-original-source-census/v1" and doc["commit"] == nd.ORIGINAL_COMMIT
            and doc["tree"] == nd.ORIGINAL_TREE and doc["archive_bytes"] == SOURCE_ZIP[0]
            and doc["archive_sha256"] == SOURCE_ZIP[1] and doc["database_execution"] is False
            and doc["git_metadata_archived"] is False and len(doc["files"]) == SOURCE_BLOBS,
            "different actual original source census")
    require(len({r["path"] for r in doc["files"]}) == SOURCE_BLOBS,
            "different exact original tracked source rows")
    # Same H-authenticated complete original census, modeful tree and
    # per-blob bytes as the actual prior source replay.
    for row in doc["files"]:
        require(row["kind"] == "blob" and row["mode"] in ("100644", "100755"),
                "unsupported or different original source mode/path: " + row["path"])
    require(tree_hash(doc["files"]) == nd.ORIGINAL_TREE
            and sum(r["bytes"] for r in doc["files"]) == SOURCE_BYTES,
            "different reconstructed original source tree")
    root = proof / "original-source"
    root.mkdir()
    with zipfile.ZipFile(io.BytesIO(source_zip)) as z:
        roster = members(nd, z, SOURCE_BLOBS)
        require(set(roster) == {"tracked/" + r["path"] for r in doc["files"]},
                "different complete original source archive roster")
        for row in doc["files"]:
            item = roster["tracked/" + row["path"]]
            require(item.file_size == row["bytes"], "different original source member length")
            raw = c.archive_member_bytes(z, item)
            require(len(raw) == row["bytes"] and nd.sha(raw) == row["sha256"]
                    and nd.git_blob(raw) == row["git"],
                    "different actual original source member bytes")
            out = root / nd.rel(row["path"])
            nd.emit(out, raw)
            if row["mode"] == "100755":
                out.chmod(0o755)
    expected = {r["path"]: {"bytes": r["bytes"], "sha256": r["sha256"]} for r in doc["files"]}
    modes = {r["path"]: r["mode"] for r in doc["files"]}
    require(nd.census(root) == expected, "different replayed original source bytes")
    check_source_modes(root, modes)
    selector, source_test = writer.writer_import(nd, root)
    require(selector == "treedb.dev" and source_test == doc["writer_test"],
            "different actual original writer import/test")
    nd.emit(proof / "LICENSE-TreeDB", nd.raw(root / "LICENSE", 1071, nd.LICENSE_SHA))
    nd.emit_json(proof / "RESTORED-ORIGINAL-SOURCE.json", {
        "schema": "treedb-original-retained-source-replay/v1",
        "source_artifact": {"path": str(nd.regular(artifact)), "bytes": SOURCE_ARTIFACT[0], "sha256": SOURCE_ARTIFACT[1]}, "original_commit": nd.ORIGINAL_COMMIT,
        "original_tree": nd.ORIGINAL_TREE, "source_blobs": SOURCE_BLOBS,
        "source_bytes": SOURCE_BYTES, "source_zip_sha256": SOURCE_ZIP[1],
        "source_census_sha256": SOURCE_INDEX[1], "writer_test": source_test,
        "new_original_checkout": False, "full_original_tracked_source": True,
        "git_metadata_restored": False, "program_execution": False})
    return root, expected, modes, selector, retained, eighth, prior_combined


def cache_union(nd, paths, output):
    output.mkdir()
    expected = {}
    for path in paths:
        rows = nd.census(path)
        require(not (set(rows) & set(expected)), "old/new module cache file collision")
        for name, rec in sorted(rows.items()):
            nd.emit(output / nd.rel(name), nd.raw(path / nd.rel(name), rec["bytes"], rec["sha256"]))
        expected.update(rows)
    require(nd.census(output) == expected, "different disjoint combined source cache")
    return expected


def main():
    global _PHASE, _PROOF
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "source-artifact", "preseed-artifact", "evidence"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "different writer source host")
    repo = a.repository
    np = repo / "scripts/verify/capture-treedb-page-native-baseline.py"
    body = np.read_bytes()
    require(np == np.resolve(strict=True) and np.is_file()
            and hashlib.sha256(body).hexdigest() == NATIVE_SHA, "different exact native helper bytes")
    nd = types.ModuleType("writer_replay_source_helpers")
    nd.__file__ = str(np)
    exec(compile(body, str(np), "exec"), nd.__dict__)
    nd.directory(repo)
    proof = a.evidence
    require(proof.is_absolute() and proof.parent == proof.parent.resolve(strict=True)
            and not os.path.lexists(proof) and repo not in proof.parents, "nonexclusive source replay evidence")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    tools = repo / "scripts/verify"
    c = nd.module(tools / "capture-treedb-page-library-selection.py", COLLECTOR_SHA, "writer_replay_collector")
    writer = nd.module(tools / "capture-treedb-original-writer-selection.py", WRITER_SHA, "writer_replay_prior")
    restore = nd.module(tools / "restore-treedb-page-retained-preseed.py", RESTORE_SHA, "writer_replay_restore")
    eight = nd.module(tools / "prepare-treedb-writer-missing-module-cache.py", EIGHT_SHA, "writer_replay_eight")
    _PHASE = "exact_original_source_replay"
    root, source, modes, selector, retained8, prior8, prior_combined = restore_source(nd, c, writer, eight, a.source_artifact, proof)
    nd.readonly(root)
    _PHASE = "old_retained_go_and_two_modules"
    restore.ARTIFACT_ID = nd.ARTIFACT_ID
    restore.SOURCE_RUN = nd.SOURCE_RUN
    restore.SOURCE_HEAD = nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES = nd.ARTIFACT_BYTES
    restore.ARTIFACT_SHA256 = nd.ARTIFACT_SHA
    restore.ARTIFACT_MEMBERS = nd.ARTIFACT_MEMBERS
    old = proof / "old-custody"
    restore.restore(types.SimpleNamespace(artifact=a.preseed_artifact, original=root, out=old), c)
    nd.emit(proof / "RESTORED-PRESEED.json", nd.raw(old / "RESTORED-PRESEED.json"))
    goroot, old_cache = old / "toolchain/go", old / "preseed/modcache"
    go = goroot / "bin/go"
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    nd.readonly(old_cache)
    sums = c.module_sums(root)
    old_known = c.check_known_sources(goroot, old_cache, sums)
    go_pin = nd.record(go)
    _PHASE = "actual_retained_eight_source_cache_recheck"
    old_files, eight_files = nd.census(old_cache), nd.census(retained8)
    require(not (set(old_files) & set(eight_files)) and len(eight_files) == PRIOR_EIGHT_CACHE_FILES
            and len(old_files) + len(eight_files) == PRIOR_COMBINED_CACHE_FILES
            and {**old_files, **eight_files} == prior_combined["actual_files"],
            "different actual previous combined cache file custody")
    for module in prior8["modules"]:
        path, version = module["path"], module["version"]
        rec = c.check_cached_module({"Path": path, "Version": version,
            "Dir": str(retained8 / (c.escape_module(path) + "@" + c.escape_module(version))),
            "Sum": module["sum"], "GoModSum": module["go_mod_sum"]}, retained8, sums)
        require(rec["extracted"] == module["cache"]["extracted"]
                and all(rec[k]["bytes"] == module["cache"][k]["bytes"] and
                        rec[k]["sha256"] == module["cache"][k]["sha256"]
                        for k in ("archive", "mod", "info", "ziphash")),
                "different independently rechecked retained eight module bytes")
    nd.readonly(retained8)
    _PHASE = "exact_single_measured_missing_module_source_preseed"
    new = eight.prepare_exact_one(repo, root, goroot, old_cache, retained8, proof / "one-source")
    new_cache = nd.directory(Path(new["actual_module_cache"]))
    require(new["schema"] == "treedb-writer-exact-one-module-preseed/result-v1"
            and new["application_execution"] is False and new["native_build"] is False
            and new["new_transitive_acquisition"] is False
            and new["retained_eight_receipt_sha256"] == PRIOR_EIGHT_RECEIPT_SHA
            and [(x["path"], x["version"], x["sum"], x["go_mod_sum"]) for x in new["modules"]]
                == [ONE_PIN], "different exact one-only source preseed")
    nd.readonly(new_cache)
    combined = proof / "combined-modcache"
    _PHASE = "exact_disjoint_eleven_module_cache_projection"
    cache_files = cache_union(nd, (old_cache, retained8, new_cache), combined)
    pins = tuple(c.KNOWN_CACHE_MODULES) + tuple(eight.MISSING) + (ONE_PIN,)
    require(len(pins) == 11 and len({p[:2] for p in pins}) == 11,
            "different exact eleven-module source scope")
    def checked_modules():
        result = []
        for path, version, module_sum, mod_sum in pins:
            directory = combined / (c.escape_module(path) + "@" + c.escape_module(version))
            result.append(c.check_cached_module({"Path": path, "Version": version, "Sum": module_sum,
                "GoModSum": mod_sum, "Dir": str(directory)}, combined, sums))
        return result
    combined_proof = checked_modules()
    nd.emit_json(proof / "COMBINED-MODULE-CACHE.json", {
        "schema": "treedb-writer-combined-exact-eleven-module-cache/v1",
        "modules": combined_proof, "actual_files": cache_files, "new_transitive_acquisition": False})
    nd.readonly(combined)
    for name in ("home", "tmp", "gopath", "gocache"):
        (proof / name).mkdir()
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(proof / "home"),
           "TMPDIR": str(proof / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(proof / "gopath"), "GOMODCACHE": str(combined),
           "GOCACHE": str(proof / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    profile = nd.effective(proof, "go-env-before", go, root, env)
    _PHASE = "actual_cache_only_writer_library_metadata"
    argv = [str(go), "list", "-mod=readonly", "-e", "-deps", "-compiled", "-json", selector]
    nd.emit_json(proof / "go-list-writer.request.json", {"argv": argv, "cwd": str(root), "environment": env})
    try:
        r = subprocess.run(argv, cwd=root, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=180, check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof / "go-list-writer.stdout", exc.stdout or b"")
        nd.emit(proof / "go-list-writer.stderr", exc.stderr or b"")
        nd.emit_json(proof / "go-list-writer.status.json", {"timed_out": True})
        raise
    nd.emit(proof / "go-list-writer.stdout", r.stdout)
    nd.emit(proof / "go-list-writer.stderr", r.stderr)
    nd.emit_json(proof / "go-list-writer.status.json", {
        "exit": r.returncode, "stdout_sha256": nd.sha(r.stdout), "stderr_sha256": nd.sha(r.stderr)})
    rows = c.decode_rows(r.stdout) if r.stdout.strip() else []
    problems = [{"package": row.get("ImportPath"), "module": row.get("Module"),
                 "error": row.get("Error"), "deps_errors": row.get("DepsErrors"),
                 "incomplete": bool(row.get("Incomplete"))}
                for row in rows if row.get("Error") or row.get("DepsErrors") or row.get("Incomplete")]
    nd.emit_json(proof / "ACTUAL-METADATA-ISSUES.json", {"rows": len(rows), "issues": problems,
                 "stage_exit": r.returncode, "new_transitive_acquisition": False})
    _PHASE = "source_and_cache_recheck"
    check_source_modes(root, modes)
    require(nd.census(root) == source and nd.census(combined) == cache_files
            and nd.record(go) == go_pin and nd.effective(proof, "go-env-after", go, root, env) == profile
            and c.check_known_sources(goroot, old_cache, sums) == old_known
            and nd.census(retained8) == eight_files and checked_modules() == combined_proof,
            "original source/toolchain/old and combined cache custody changed")
    _PHASE = "actual_cache_only_writer_library_metadata"
    require(r.returncode == 0 and not r.stderr and not problems and rows,
            "actual writer metadata incomplete; retain exact new missing-input STOP, no additional acquisition")
    names = [row.get("ImportPath") for row in rows]
    selected = [row for row in rows if row.get("ImportPath") == selector and not row.get("DepOnly")]
    require(len(set(names)) == len(names) and None not in names and len(selected) == 1
            and selected[0].get("Name") == "treedb"
            and selected[0].get("Module", {}).get("Main") is True
            and selected[0]["Module"]["Path"] == nd.ROOT_MODULE,
            "different actual original writer library root")
    actual_modules = {}
    for row in rows:
        module = row.get("Module")
        if module and not module.get("Main"):
            key = (module.get("Path"), module.get("Version"), module.get("Sum"), module.get("GoModSum"))
            require(not module.get("Replace") and key in pins, "actual selected module outside exact eleven")
            if key not in actual_modules:
                actual_modules[key] = c.check_cached_module(module, combined, sums)
    nd.emit_json(proof / "WRITER-LIBRARY-SELECTION-ONLY.json", {
        "schema": "treedb-writer-library-metadata-only/result-v3",
        "original_source_replay": nd.record(proof / "RESTORED-ORIGINAL-SOURCE.json"),
        "retained_eight_module_preseed": nd.record(proof / "RETAINED-EIGHT-MODULES-PRESEED.json"),
        "exact_one_missing_module_preseed": nd.record(proof / "one-source/WRITER-ONE-MISSING-MODULE-PRESEED.json"),
        "combined_module_cache": nd.record(proof / "COMBINED-MODULE-CACHE.json"),
        "metadata": nd.record(proof / "go-list-writer.stdout"), "selected_rows": len(rows),
        "actual_selected_modules": list(actual_modules.values()), "effective_profile": profile,
        "post_selection_custody_verified": True, "producer_command_selection": False,
        "program_execution": False, "database_execution": False, "new_transitive_acquisition": False,
        "rust_translation": False, "startup_effect_authority": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, RuntimeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile) as exc:
        stop = {"schema": "treedb-writer-library-metadata-only/stop-v3", "phase": _PHASE,
                "reason": str(exc), "new_original_checkout": False,
                "program_execution": False, "database_execution": False, "new_transitive_acquisition": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(stop, file, sort_keys=True, indent=2)
                file.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
