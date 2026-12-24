#!/usr/bin/env python3
"""Create one real frozen TreeDB fixture from the retained original writer test.

The full original source tree and eleven already authenticated Go dependencies
are restored from three immutable same-repository artifacts. The source
extractor selects actual pinned original writer statements; one targeted Go
test binary executes that writer, then the actual database and reference are
frozen. No module acquisition, network dependency, Rust reader or second writer.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import types
import zipfile

REPLAY_SHA = "d12784020f74f3c936cb538b7259c63a537ef361eff963f376fee49a199b7fa8"
LATEST_ARTIFACT = (145068479, "ade0ef622e2746470bc417706f65ed79051207891e533f4a724b21c0e32c0a02")
LATEST_MEMBERS = 556
LATEST_LIST = (976619, "e23d47553b6f8cceab96548a1d9928b30b0a82b31df90bbb3a9f5b2e238bc1c5")
LATEST_LIST_STATUS = (190, "ff0089ab82872d890317d9d0f0779ddd8226f8cca7766e0ec642184be96318fc")
LATEST_COMBINED = (1188055, "e3805aee59c644d27fa890b0a50459e3934a3d9710ce6bb3a453df9ed707d24d")
LATEST_ONE = (681803, "1a8aba97b07b0999e0159a57491be2b45263e0551a85a53cdef6b8d4525ffc7d")
LATEST_EIGHT = (892071, "9ebb2ddbf677b20f49556d4ea04c81c1070da49431b534a23cbdae8ce22fa31c")
LATEST_PRIOR_COMBINED = (1008210, "c33a08b9589686e27b0a4d2217088227033daaa6712502675c21d5fa41628b51")
GENERATOR_SHA = "27d7f64bc7c726928ab99baaacda68f7be3b7095b7c14be60a23fe3958ecd105"
REFERENCE_SHA = "a199a2a676dfad3f3060c9364ff46f333faa384ee598806ca896f1630dd0feb9"
SELECTOR = "./cmd/readonly_597_native_writer"
TEST_NAME = "TestFreezeOriginal597"
_PHASE, _PROOF, _WRITER_LAUNCHED = "prerequisite", None, False


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def load_exact(path, digest, name):
    req(path.is_absolute() and path == path.resolve(strict=True)
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact helper")
    body = path.read_bytes()
    req(hashlib.sha256(body).hexdigest() == digest, "different exact helper: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(body, str(path), "exec"), obj.__dict__)
    return obj


def restore_latest(nd, c, replay, artifact, proof):
    """Rejoin actual one-source success with prior eight/old-two custody."""
    one_cache = proof / "retained-one-cache"
    one_cache.mkdir()
    path = nd.regular(artifact)
    with path.open("rb") as file:
        replay.authenticate_open_archive(file, LATEST_ARTIFACT)
        with zipfile.ZipFile(file) as z:
            roster = replay.members(nd, z, LATEST_MEMBERS)
            def take(name, pin):
                item = roster.get(name)
                req(item is not None and item.file_size == pin[0], "missing retained current member " + name)
                raw = c.archive_member_bytes(z, item)
                req(len(raw) == pin[0] and nd.sha(raw) == pin[1], "different retained current bytes " + name)
                return raw
            # The successful one-source artifact itself contains the same
            # exact full source and earlier measured receipt. It has no
            # second upstream source checkout.
            take("ORIGINAL-SOURCE-CENSUS.json", replay.SOURCE_INDEX)
            take("original-tracked-source.zip", replay.SOURCE_ZIP)
            take("RETAINED-EIGHT-MODULES-PRESEED.json", LATEST_EIGHT)
            old_combined = nd.object_json(take("PRIOR-COMBINED-MODULE-CACHE.json", LATEST_PRIOR_COMBINED))
            all_raw = take("COMBINED-MODULE-CACHE.json", LATEST_COMBINED)
            all_files = nd.object_json(all_raw)
            one_raw = take("one-source/WRITER-ONE-MISSING-MODULE-PRESEED.json", LATEST_ONE)
            one = nd.object_json(one_raw)
            listed = take("go-list-writer.stdout", LATEST_LIST)
            stat_raw = take("go-list-writer.status.json", LATEST_LIST_STATUS)
            empty = c.archive_member_bytes(z, roster["go-list-writer.stderr"])
            req(empty == b"" and nd.object_json(stat_raw) == {
                "exit": 0, "stdout_sha256": LATEST_LIST[1], "stderr_sha256": nd.sha(empty)},
                "different actual completed writer library selection")
            result = nd.object_json(c.archive_member_bytes(z, roster["WRITER-LIBRARY-SELECTION-ONLY.json"]))
            req(result["schema"] == "treedb-writer-library-metadata-only/result-v3"
                and result["selected_rows"] == 302 and result["post_selection_custody_verified"] is True
                and result["program_execution"] is False and result["database_execution"] is False
                and result["new_transitive_acquisition"] is False, "different previous writer selection result")
            req(one["schema"] == "treedb-writer-exact-one-module-preseed/result-v1"
                and one["application_execution"] is False and one["native_build"] is False
                and one["new_transitive_acquisition"] is False
                and one["retained_eight_receipt_sha256"] == replay.PRIOR_EIGHT_RECEIPT_SHA
                and [(m["path"], m["version"], m["sum"], m["go_mod_sum"]) for m in one["modules"]]
                    == [replay.ONE_PIN]
                and one["cache_regular_files"] == 512, "different actual complete one-module receipt")
            req(all_files["schema"] == "treedb-writer-combined-exact-eleven-module-cache/v1"
                and all_files["new_transitive_acquisition"] is False
                and len(all_files["actual_files"]) == 3290 and len(old_combined["actual_files"]) == 2778
                and all(all_files["actual_files"].get(k) == v for k, v in old_combined["actual_files"].items()),
                "different actual prior eleven source file census")
            want = {k: v for k, v in all_files["actual_files"].items() if k not in old_combined["actual_files"]}
            req(len(want) == 512 and {"one-source/modcache/" + n for n in want}
                == {n for n in roster if n.startswith("one-source/modcache/")},
                "different actual complete one-module extracted roster")
            for name, rec in sorted(want.items()):
                nd.emit(one_cache / nd.rel(name),
                        take("one-source/modcache/" + name, (rec["bytes"], rec["sha256"])))
            req(nd.census(one_cache) == want, "different restored exact new cache bytes")
            nd.emit(proof / "ACTUAL-ELEVEN-CACHE.json", all_raw)
            nd.emit(proof / "ACTUAL-ONE-PRESEED.json", one_raw)
            nd.emit(proof / "actual-writer-library.stdout", listed)
            nd.emit(proof / "actual-writer-library.status.json", stat_raw)
        replay.authenticate_open_archive(file, LATEST_ARTIFACT)
    return one_cache, all_files["actual_files"], listed, one


def owner(row):
    m = row.get("Module") or {}
    module_keys = ("Path", "Version", "Sum", "GoModSum", "Main", "GoVersion")
    return {"path": row.get("ImportPath"), "name": row.get("Name"), "standard": bool(row.get("Standard")),
            "module": {k: m.get(k) for k in module_keys}, "for_test": row.get("ForTest"),
            "imports": row.get("Imports", []), "import_map": row.get("ImportMap", {}),
            **{k: row.get(k, []) for k in ("GoFiles", "CompiledGoFiles", "IgnoredGoFiles",
                    "CgoFiles", "CFiles", "CXXFiles", "MFiles", "HFiles", "FFiles", "SFiles",
                    "SwigFiles", "SwigCXXFiles", "SysoFiles", "EmbedFiles")}}


def selected_writer(c, raw, original, pins, root):
    rows = c.decode_rows(raw)
    req(rows and all(not r.get("Error") and not r.get("DepsErrors") and not r.get("Incomplete") for r in rows),
        "selected actual writer fixture metadata incomplete")
    current = {r.get("ImportPath"): r for r in rows}
    base = {r.get("ImportPath"): r for r in c.decode_rows(original)}
    req(len(base) == 302 and None not in base and len(current) == len(rows) and None not in current,
        "different unique actual writer metadata path census")
    req(all(path in current and owner(current[path]) == owner(old) for path, old in base.items()),
        "original writer library source/member/import selection changed")
    pkg = "treedb.dev/cmd/readonly_597_native_writer"
    root_rows = {pkg, pkg + ".test", pkg + " [" + pkg + ".test]"}
    req(root_rows.issubset(current) and current[pkg].get("Name") == "writerfixture"
        and current[pkg + " [" + pkg + ".test]"].get("ForTest") == pkg
        and set(current[pkg].get("TestGoFiles", [])) == {"writer_test.go", "reference_test.go"}
        and set(current[pkg + " [" + pkg + ".test]"].get("GoFiles", [])) == {"writer_test.go", "reference_test.go"}
        and current[pkg + ".test"].get("Name") == "main",
        "different actual standalone test writer ownership")
    for path, row in current.items():
        module = row.get("Module")
        if module and not module.get("Main"):
            key = (module.get("Path"), module.get("Version"), module.get("Sum"), module.get("GoModSum"))
            req(not module.get("Replace") and key in pins, "selected writer dependency outside authenticated eleven")
        if path not in base and path not in root_rows:
            req(row.get("Standard") is True and not module,
                "new nonstandard writer fixture dependency outside previous exact library selection")
    # Source identity for every real existing package; transient generated
    # test-main cache locations and Go action-index details are not original files.
    return {path: owner(r) for path, r in current.items() if path != pkg + ".test"}


def reference_rows(raw):
    lines = raw.split(b"\n")
    req(lines[0] == b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and len(lines) == 599 and lines[-1] == b"",
        "different complete actual original expected reference format")
    prior = None
    keys = []
    empty = 0
    for line in lines[1:-1]:
        fields = line.split(b"\t")
        req(len(fields) == 3 and fields[2] == b"0", "different live expected value ownership")
        key, value = bytes.fromhex(fields[0].decode("ascii")), bytes.fromhex(fields[1].decode("ascii"))
        req(key and key.hex().encode() == fields[0] and value.hex().encode() == fields[1]
            and (prior is None or prior < key), "different canonical sorted expected reference row")
        empty += not value
        prior = key
        keys.append(key)
    deleted = {b"alpha/0005", b"beta/0042", b"gamma/0199"}
    req(keys == sorted(("%s/%04d" % (prefix, i)).encode() for prefix in ("alpha", "beta", "gamma")
                       for i in range(200) if ("%s/%04d" % (prefix, i)).encode() not in deleted),
        "different exact original surviving key census")
    req(empty == 149, "different actual original nonnil empty-value census")
    return {"live_keys": 597, "empty_nonnil_values": empty}


def main():
    global _PHASE, _PROOF, _WRITER_LAUNCHED
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "latest-artifact", "eight-artifact", "preseed-artifact", "evidence"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    req(sys.platform == "linux" and os.uname().machine == "x86_64", "different pinned writer host")
    repo, proof = a.repository, a.evidence
    tools = repo / "scripts/verify"
    replay = load_exact(tools / "restore-treedb-original-writer-selection.py", REPLAY_SHA, "writer_restore_helpers")
    nd = load_exact(tools / "capture-treedb-page-native-baseline.py", replay.NATIVE_SHA, "writer_native_helpers")
    nd.directory(repo)
    req(proof.is_absolute() and proof.parent == proof.parent.resolve(strict=True)
        and not os.path.lexists(proof) and repo not in proof.parents, "nonexclusive writer evidence")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    _PHASE = "restore_exact_actual_source_and_eleven_cache"
    c = nd.module(tools / "capture-treedb-page-library-selection.py", replay.COLLECTOR_SHA, "writer_collector")
    writer = nd.module(tools / "capture-treedb-original-writer-selection.py", replay.WRITER_SHA, "writer_original")
    restore = nd.module(tools / "restore-treedb-page-retained-preseed.py", replay.RESTORE_SHA, "writer_old_restore")
    eight = nd.module(tools / "prepare-treedb-writer-missing-module-cache.py", replay.EIGHT_SHA, "writer_eight_helper")
    root, original_files, modes, selector, retained8, _, prior = replay.restore_source(
        nd, c, writer, eight, a.eight_artifact, proof)
    one_cache, actual_cache_files, old_list, one = restore_latest(nd, c, replay, a.latest_artifact, proof)
    restore.ARTIFACT_ID, restore.SOURCE_RUN, restore.SOURCE_HEAD = nd.ARTIFACT_ID, nd.SOURCE_RUN, nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES, restore.ARTIFACT_SHA256, restore.ARTIFACT_MEMBERS = nd.ARTIFACT_BYTES, nd.ARTIFACT_SHA, nd.ARTIFACT_MEMBERS
    old = proof / "old-custody"
    restore.restore(types.SimpleNamespace(artifact=a.preseed_artifact, original=root, out=old), c)
    goroot, old_cache = old / "toolchain/go", old / "preseed/modcache"
    go = goroot / "bin/go"
    go_pin = nd.record(go)
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    nd.readonly(old_cache)
    nd.readonly(retained8)
    nd.readonly(one_cache)
    combined = proof / "combined-modcache"
    cache_files = replay.cache_union(nd, (old_cache, retained8, one_cache), combined)
    req(cache_files == actual_cache_files and len(cache_files) == 3290,
        "different physical eleven-module source cache projection")
    sums, pins = c.module_sums(root), tuple(c.KNOWN_CACHE_MODULES) + tuple(eight.MISSING) + (replay.ONE_PIN,)
    req(len(pins) == 11 and len({p[:2] for p in pins}) == 11 and selector == "treedb.dev",
        "different exact original writer/module scope")
    def checked_modules():
        return [c.check_cached_module({"Path": path, "Version": version, "Sum": module_sum,
                   "GoModSum": mod_sum, "Dir": str(combined / (c.escape_module(path) + "@" + c.escape_module(version)))},
                   combined, sums) for path, version, module_sum, mod_sum in pins]
    checked = checked_modules()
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
    _PHASE = "extract_exact_original_test_writer_source"
    generator = tools / "treedb-original-writer-source/main.go"
    reference_helper = repo / "testdata/treedb_original_597_native_writer/reference_test.go"
    nd.raw(generator, digest=GENERATOR_SHA)
    ref_source = nd.raw(reference_helper, digest=REFERENCE_SHA)
    selected_dir = root / SELECTOR[2:]
    req(not os.path.lexists(selected_dir), "native writer source overlay collides with original source")
    selected_dir.mkdir(parents=True)
    nd.command(proof, "extract-writer-source", [go, "run", "-mod=readonly", generator, "--original",
                root / "readonly/readonly_test.go", "--out", selected_dir / "writer_test.go",
                "--receipt", proof / "WRITER-SOURCE.json"], root, env, timeout=180, silent=False)
    extracted = nd.object_json(nd.raw(proof / "WRITER-SOURCE.json"))
    original_test = nd.raw(root / "readonly/readonly_test.go", 22986,
                           "5e24b9a8cfbaacc28778f3dc21232a6016455a22c9b45abc749d42248f2f5ae2")
    generated_writer = nd.raw(selected_dir / "writer_test.go")
    def interval(data, span):
        req(type(span["start"]) is int and type(span["end"]) is int
            and 0 <= span["start"] < span["end"] <= len(data), "different actual source extraction interval")
        return data[span["start"]:span["end"]]
    req(extracted["schema"] == "treedb-original-writer-source/v1"
        and extracted["original_git"] == nd.git_blob(original_test)
        and extracted["original_sha256"] == nd.sha(original_test)
        and extracted["original_bytes"] == len(original_test)
        and extracted["writer_start_line"] == 43 and extracted["writer_end_line"] == 97
        and extracted["generated_test"] == TEST_NAME and extracted["generated_bytes"] == len(generated_writer)
        and extracted["generated_sha256"] == nd.sha(generated_writer)
        and extracted["actual_application_execution"] is False
        and nd.sha(interval(original_test, extracted["original_body_prefix"])) == extracted["original_body_prefix_sha256"]
        and nd.sha(interval(original_test, extracted["directory_statement"])) == extracted["directory_source_sha256"]
        and nd.sha(interval(original_test, extracted["unchanged_writer_suffix"])) == extracted["unchanged_writer_suffix_sha256"]
        and interval(original_test, extracted["unchanged_writer_suffix"])
            == interval(generated_writer, extracted["generated_original_suffix"]),
        "different actual original writer source extraction custody")
    nd.emit(selected_dir / "reference_test.go", ref_source)
    nd.emit(proof / "writer_test.go", generated_writer)
    nd.emit(proof / "reference_test.go", ref_source)
    expected = dict(original_files)
    for name in ("writer_test.go", "reference_test.go"):
        path = selected_dir / name
        expected[path.relative_to(root).as_posix()] = {"bytes": path.stat().st_size, "sha256": nd.sha(nd.raw(path))}
    req(nd.census(root) == expected, "original tracked source changed during writer extraction")
    replay.check_source_modes(root, modes)
    nd.readonly(root)
    _PHASE = "actual_targeted_writer_test_metadata"
    argv = [go, "list", "-mod=readonly", "-test", "-deps", "-compiled", "-json", SELECTOR]
    actual_list = nd.command(proof, "go-list-native-writer", argv, root, env, timeout=180)[0]
    selected = selected_writer(c, actual_list, old_list, pins, root)
    _PHASE = "build_one_original_writer_test_binary"
    binary = proof / "native-writer"
    nd.command(proof, "build-native-writer", [go, "test", "-c", "-p=2", "-mod=readonly", "-trimpath",
        "-buildvcs=false", "-o", binary, SELECTOR], root, env, timeout=600, silent=False)
    binary_pin = nd.record(binary)
    req(binary.stat().st_mode & stat.S_IXUSR and nd.census(root) == expected
        and nd.census(combined) == cache_files and checked_modules() == checked
        and nd.record(go) == go_pin, "actual source/cache/toolchain changed during writer build")
    _PHASE = "execute_one_original_writer_fixture"
    db, reference = proof / "database", proof / "expected-reference.tsv"
    db.mkdir(mode=0o700)
    run_env = {"PATH": "/usr/bin:/bin", "HOME": env["HOME"], "TMPDIR": env["TMPDIR"],
               "LC_ALL": "C", "TZ": "UTC", "TREEDB_ORIGINAL_WRITER_DB_DIR": str(db),
               "TREEDB_ORIGINAL_WRITER_REFERENCE": str(reference)}
    _WRITER_LAUNCHED = True
    nd.command(proof, "run-native-writer", [binary, "-test.run=^" + TEST_NAME + "$", "-test.count=1",
        "-test.parallel=1"], proof, run_env, timeout=180, silent=False)
    _PHASE = "freeze_actual_whole_database_and_reference"
    oracle = reference_rows(nd.raw(reference))
    actual_database = nd.census(db)
    req(actual_database and sum(r["bytes"] for r in actual_database.values()) > 0,
        "actual original writer produced no database files")
    directories = sorted(path.relative_to(db).as_posix() for path in db.rglob("*")
                         if path.is_dir() and not path.is_symlink())
    nd.readonly(db)
    reference.chmod(0o400)
    req(nd.census(db) == actual_database and nd.record(binary) == binary_pin
        and nd.census(root) == expected and nd.census(combined) == cache_files
        and nd.record(go) == go_pin and checked_modules() == checked
        and nd.effective(proof, "go-env-after", go, root, env) == profile,
        "actual source, toolchain, database or cache changed after writer")
    replay.check_source_modes(root, modes)
    new_list = nd.command(proof, "go-list-native-writer-after", argv, root, env, timeout=180)[0]
    req(selected_writer(c, new_list, old_list, pins, root) == selected,
        "actual selected original writer source changed after build/run")
    req(nd.census(db) == actual_database and nd.census(root) == expected and nd.census(combined) == cache_files,
        "actual frozen database or source changed during final metadata custody")
    nd.emit_json(proof / "FROZEN-ORIGINAL-597.json", {"schema": "treedb-original-597-frozen-writer/v1",
        "original_commit": nd.ORIGINAL_COMMIT, "original_tree": nd.ORIGINAL_TREE,
        "source_census_sha256": replay.SOURCE_INDEX[1], "prior_writer_library_sha256": LATEST_LIST[1],
        "actual_writer_source": nd.record(proof / "WRITER-SOURCE.json"),
        "actual_selected_writer_metadata": nd.record(proof / "go-list-native-writer.stdout"),
        "native_writer": binary_pin, "actual_database": actual_database, "actual_database_directories": directories,
        "actual_reference": nd.record(reference),
        "live_key_census": oracle, "one_targeted_native_writer": True, "original_source_reused": True,
        "new_original_checkout": False, "new_module_acquisition": False,
        "native_reader_execution": False, "rust_translation": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, RuntimeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile) as exc:
        stop = {"schema": "treedb-original-597-frozen-writer/stop-v1", "phase": _PHASE,
                "reason": str(exc), "native_writer_launch_attempted": _WRITER_LAUNCHED,
                "new_original_checkout": False, "new_module_acquisition": False, "native_reader_execution": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(stop, file, sort_keys=True, indent=2)
                file.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
