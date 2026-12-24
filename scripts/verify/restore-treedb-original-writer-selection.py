#!/usr/bin/env python3
"""Replay the actual #857 source-only writer metadata after its eight measured misses.

Restore the already retained source tree and old Go/two-module archive.
Only the separately reviewed exact-eight source acquisition is permitted.
No new checkout, arbitrary transitive fetch, native program or DB execution.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import types
import zipfile

NATIVE_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
WRITER_SHA = "b2a01183c04a3a612079f1866de79d98bd7e1f69293c779c08677c54f9b8fb93"
COLLECTOR_SHA = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
RESTORE_SHA = "4f14e94e4b396f34e5561dc83630078577770990c27020bdad26a196eb2fd8f1"
EIGHT_SHA = "ca114a8d68048d92ed38fc82746e2ede368bde3ce8cad5b42693d12002dcbb27"
SOURCE_ARTIFACT = (24301719, "98526e09e491caea09a9dc6388c9a299a06afaa3d01abe02f7dca84eb9e59216")
SOURCE_MEMBERS = 54
SOURCE_BLOBS = 5702
SOURCE_BYTES = 105431299
SOURCE_INDEX = (1593437, "b3501896ea1bc40069992ccc9f0c32decbdac990646c88fcc3532136bdc11a65")
SOURCE_ZIP = (23983235, "28f9c7b312af976459e5ebf99b6419d0897c9630867ecc2d8167aa4e02634af8")
PRIOR_TRACKED = (541379, "2fe6d6a7d1d5bd508e512d7bc6f7c0aa9f848b5a6d1042de5e47d4e09becc3e8")
PRIOR_STOP = (321, "ea977e63322504409c20bec26707c575a69daf06b8772b5d1bf1f24322183f70")
PRIOR_LIST = (813973, "543994604b61d5b1d815e4624e9c65984cb4ad017a8d4e285f65493d28ac4c8b")
PRIOR_STDERR = (442, "d84be32812f35be383c5600a7d0df8ce22f8052a754cd6c1259a3ba2b5d42145")
PRIOR_ISSUES = (61253, "5fef5ce4cd73bf74dbdae0c3a9c6ee270a4f76ef01a71c4ea7fea579fa1f5c81")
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


def restore_source(nd, c, writer, artifact, proof):
    outer = nd.raw(artifact, *SOURCE_ARTIFACT)
    with zipfile.ZipFile(io.BytesIO(outer)) as z:
        roster = members(nd, z, SOURCE_MEMBERS)
        def take(name, pin):
            item = roster.get(name)
            require(item is not None and item.file_size == pin[0], "missing retained original source member " + name)
            raw = c.archive_member_bytes(z, item)
            require(len(raw) == pin[0] and nd.sha(raw) == pin[1], "different retained original source member " + name)
            return raw
        census_raw = take("ORIGINAL-SOURCE-CENSUS.json", SOURCE_INDEX)
        source_zip = take("original-tracked-source.zip", SOURCE_ZIP)
        tracked = take("before-tracked.stdout", PRIOR_TRACKED)
        require(tracked == take("after-tracked.stdout", PRIOR_TRACKED), "different prior original tree before/after")
        prior = take("STOP.json", PRIOR_STOP)
        require(nd.object_json(prior)["phase"] == "actual_cache_only_writer_library_metadata",
                "different actual prior source-only STOP")
        for name, raw in (("ORIGINAL-SOURCE-CENSUS.json", census_raw),
                          ("original-tracked-source.zip", source_zip),
                          ("prior-writer-STOP.json", prior),
                          ("prior-writer-list.stdout", take("go-list-writer.stdout", PRIOR_LIST)),
                          ("prior-writer-list.stderr", take("go-list-writer.stderr", PRIOR_STDERR)),
                          ("prior-writer-issues.json", take("ACTUAL-METADATA-ISSUES.json", PRIOR_ISSUES))):
            nd.emit(proof / name, raw)
    doc = nd.object_json(census_raw)
    require(doc["schema"] == "treedb-original-source-census/v1" and doc["commit"] == nd.ORIGINAL_COMMIT
            and doc["tree"] == nd.ORIGINAL_TREE and doc["archive_bytes"] == SOURCE_ZIP[0]
            and doc["archive_sha256"] == SOURCE_ZIP[1] and doc["database_execution"] is False
            and doc["git_metadata_archived"] is False and len(doc["files"]) == SOURCE_BLOBS,
            "different actual original source census")
    paths = c.git_rows(tracked)
    require(len(paths) == SOURCE_BLOBS and len({r["path"] for r in doc["files"]}) == SOURCE_BLOBS,
            "different exact original tracked source rows")
    # This metadata replay intentionally permits only a regular source
    # projection. Never materialize or follow a source archive symlink.
    for row in doc["files"]:
        require(row["kind"] == "blob" and row["mode"] in ("100644", "100755")
                and paths.get(row["path"]) == (row["mode"], row["kind"], row["git"]),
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
        "source_artifact": nd.record(artifact), "original_commit": nd.ORIGINAL_COMMIT,
        "original_tree": nd.ORIGINAL_TREE, "source_blobs": SOURCE_BLOBS,
        "source_bytes": SOURCE_BYTES, "source_zip_sha256": SOURCE_ZIP[1],
        "source_census_sha256": SOURCE_INDEX[1], "writer_test": source_test,
        "new_original_checkout": False, "full_original_tracked_source": True,
        "git_metadata_restored": False, "program_execution": False})
    return root, expected, modes, selector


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
    root, source, modes, selector = restore_source(nd, c, writer, a.source_artifact, proof)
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
    _PHASE = "exact_eight_measured_missing_module_source_preseed"
    new = eight.prepare_exact_eight(repo, root, goroot, old_cache, proof / "eight-source")
    new_cache = nd.directory(Path(new["actual_module_cache"]))
    require(new["schema"] == "treedb-writer-exact-eight-module-preseed/result-v1"
            and new["application_execution"] is False and new["native_build"] is False
            and new["new_transitive_acquisition"] is False
            and [(x["path"], x["version"], x["sum"], x["go_mod_sum"]) for x in new["modules"]]
                == list(eight.MISSING), "different exact eight-only source preseed")
    nd.readonly(new_cache)
    combined = proof / "combined-modcache"
    _PHASE = "exact_disjoint_ten_module_cache_projection"
    cache_files = cache_union(nd, (old_cache, new_cache), combined)
    pins = tuple(c.KNOWN_CACHE_MODULES) + tuple(eight.MISSING)
    require(len(pins) == 10 and len({p[:2] for p in pins}) == 10,
            "different exact ten-module source scope")
    def checked_modules():
        result = []
        for path, version, module_sum, mod_sum in pins:
            directory = combined / (c.escape_module(path) + "@" + c.escape_module(version))
            result.append(c.check_cached_module({"Path": path, "Version": version, "Sum": module_sum,
                "GoModSum": mod_sum, "Dir": str(directory)}, combined, sums))
        return result
    combined_proof = checked_modules()
    nd.emit_json(proof / "COMBINED-MODULE-CACHE.json", {
        "schema": "treedb-writer-combined-exact-ten-module-cache/v1",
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
            and checked_modules() == combined_proof,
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
            require(not module.get("Replace") and key in pins, "actual selected module outside exact ten")
            if key not in actual_modules:
                actual_modules[key] = c.check_cached_module(module, combined, sums)
    nd.emit_json(proof / "WRITER-LIBRARY-SELECTION-ONLY.json", {
        "schema": "treedb-writer-library-metadata-only/result-v2",
        "original_source_replay": nd.record(proof / "RESTORED-ORIGINAL-SOURCE.json"),
        "exact_missing_module_preseed": nd.record(proof / "eight-source/WRITER-MISSING-MODULES-PRESEED.json"),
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
        stop = {"schema": "treedb-writer-library-metadata-only/stop-v2", "phase": _PHASE,
                "reason": str(exc), "new_original_checkout": False,
                "program_execution": False, "database_execution": False, "new_transitive_acquisition": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(stop, file, sort_keys=True, indent=2)
                file.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
