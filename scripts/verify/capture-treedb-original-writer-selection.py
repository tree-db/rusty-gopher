#!/usr/bin/env python3
"""One pinned original TreeDB writer-library checkout and metadata selection.

Reuse the previously authenticated Go distribution and two module archives.
No dependency acquisition, original program build/run, database, translation,
or source/effect authority. Missing inputs are a real STOP, not success.
"""
import argparse
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
import types
import zipfile

ND_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
COLLECTOR_SHA = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
RESTORE_SHA = "4f14e94e4b396f34e5561dc83630078577770990c27020bdad26a196eb2fd8f1"
TEST_PATH = "readonly/readonly_test.go"
TEST_GIT = "d94f24932d81e7c032b1b0c680aace82502a8866"
TEST_BYTES = 22986
MAX_SOURCE_BYTES = 512 * 1024 * 1024
_PHASE = "prerequisite"
_PROOF = None


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def writer_import(nd, root):
    body = nd.raw(root / TEST_PATH, TEST_BYTES)
    require(nd.git_blob(body) == TEST_GIT, "different pinned original writer test")
    text = body.decode("utf-8")
    blocks = re.findall(r"(?m)^import[ \t]*\([ \t]*\n(.*?)^\)[ \t]*$", text, re.S | re.M)
    require(len(blocks) == 1, "different original writer test import declaration")
    imports = []
    for line in blocks[0].splitlines():
        if not line.strip() or line.lstrip().startswith("//"):
            continue
        match = re.fullmatch(r'\s*(?:(\w+|\.)\s+)?"([A-Za-z0-9_.\-/]+)"\s*(?://.*)?', line)
        require(match is not None, "unrecognized actual pinned writer import spec")
        alias, path = match.groups()
        if alias == "treedb" or alias is None and (path == nd.ROOT_MODULE or path.endswith("/treedb")):
            require(path == nd.ROOT_MODULE or path.startswith(nd.ROOT_MODULE + "/"),
                    "different actual original writer module import")
            imports.append(path)
    require(len(imports) == 1, "ambiguous actual pinned writer import")
    return imports[0], {"path": TEST_PATH, "git": TEST_GIT, "bytes": TEST_BYTES,
                        "sha256": nd.sha(body), "source_test": "TestOpen_LocalAndRemoteParity",
                        "writer_source_lines": [43, 97], "writer_import": imports[0]}


def tracked(nd, collector, root, git, env, proof, tag, archive=None):
    args = [git, "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
            "-c", "core.hooksPath=/dev/null", "-C", root]
    call = lambda name, tail: nd.command(proof, tag + "-" + name, args + tail, root, env)[0]
    require(call("commit", ["rev-parse", "HEAD"]) == (nd.ORIGINAL_COMMIT + "\n").encode()
            and call("tree", ["rev-parse", "HEAD^{tree}"]) == (nd.ORIGINAL_TREE + "\n").encode(),
            "different actual original commit/tree")
    require(not call("status", ["status", "--porcelain=v1", "-z", "--untracked-files=all",
                                "--ignore-submodules=none"]), "original source is not clean")
    paths = collector.git_rows(call("tracked", ["ls-tree", "-r", "-z", "HEAD"]))
    collector.check_original(root, paths)
    require(paths.get(TEST_PATH) == ("100644", "blob", TEST_GIT),
            "different original writer test tree identity")
    result = []
    total = 0
    for name, (mode, kind, oid) in sorted(paths.items()):
        path = root / nd.rel(name)
        if kind == "commit":
            # A gitlink records only the pinned submodule commit, not acquired
            # submodule bytes. Never traverse or fetch it in this source cut.
            require(mode == "160000" and path.is_dir() and not path.is_symlink(),
                    "different original gitlink path")
            result.append({"path": name, "mode": mode, "kind": kind, "git": oid})
            continue
        require(kind == "blob" and path.parent == path.parent.resolve(strict=True),
                "different original tracked path/type")
        if mode == "120000":
            require(path.is_symlink(), "different original tracked symlink")
            body = os.fsencode(os.readlink(path))
        else:
            require(mode in ("100644", "100755"), "unsupported original tracked mode")
            body = nd.raw(path)
            require(bool(path.stat().st_mode & stat.S_IXUSR) == (mode == "100755"),
                    "different original tracked executable mode")
        require(nd.git_blob(body) == oid, "different original tracked bytes: " + name)
        total += len(body)
        require(total <= MAX_SOURCE_BYTES, "original tracked source byte bound")
        result.append({"path": name, "mode": mode, "kind": kind, "git": oid,
                       "bytes": len(body), "sha256": nd.sha(body)})
        if archive is not None:
            # Source byte archive, including a symlink's literal blob when
            # present. It is not a filesystem extraction or .git archive.
            item = zipfile.ZipInfo("tracked/" + name, (1980, 1, 1, 0, 0, 0))
            item.create_system = 3
            item.external_attr = (stat.S_IFREG | 0o600) << 16
            item.compress_type = zipfile.ZIP_DEFLATED
            archive.writestr(item, body)
    return result


def main():
    global _PROOF, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "original", "artifact", "evidence"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64",
            "different source metadata host")
    # Load precisely the already reviewed local helper bytes.
    nd_path = a.repository / "scripts/verify/capture-treedb-page-native-baseline.py"
    nd_bytes = nd_path.read_bytes()
    import hashlib
    require(nd_path == nd_path.resolve(strict=True) and nd_path.is_file()
            and hashlib.sha256(nd_bytes).hexdigest() == ND_SHA, "different known native helper source")
    nd = types.ModuleType("writer_metadata_native_helpers")
    nd.__file__ = str(nd_path)
    exec(compile(nd_bytes, str(nd_path), "exec"), nd.__dict__)
    root = nd.directory(a.original)
    repo = nd.directory(a.repository)
    proof = a.evidence
    require(root == repo / "original-treedb" and proof.is_absolute()
            and proof.parent == proof.parent.resolve(strict=True)
            and not os.path.lexists(proof) and proof not in root.parents and root not in proof.parents,
            "nonexclusive actual source/evidence paths")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    collector = nd.module(repo / "scripts/verify/capture-treedb-page-library-selection.py",
                          COLLECTOR_SHA, "writer_metadata_collector")
    restore = nd.module(repo / "scripts/verify/restore-treedb-page-retained-preseed.py",
                        RESTORE_SHA, "writer_metadata_restore")
    for name in ("home", "tmp", "gocache", "gopath"):
        (proof / name).mkdir(mode=0o700)
    git = nd.regular(Path("/usr/bin/git").resolve(strict=True))
    git_env = {"PATH": "/usr/bin:/bin", "HOME": str(proof / "home"), "TMPDIR": str(proof / "tmp"),
               "LC_ALL": "C", "TZ": "UTC", "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
               "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_REPLACE_OBJECTS": "1", "GIT_NO_LAZY_FETCH": "1",
               "GIT_TERMINAL_PROMPT": "0"}
    _PHASE = "exact_original_source_custody"
    selector, writer = writer_import(nd, root)
    source_archive = proof / "original-tracked-source.zip"
    with zipfile.ZipFile(source_archive, "x") as z:
        source_before = tracked(nd, collector, root, git, git_env, proof, "before", z)
    # Retain all exact tracked source blob bytes once even if the later
    # cache-only metadata query finds missing modules.
    nd.emit_json(proof / "ORIGINAL-SOURCE-CENSUS.json", {
        "schema": "treedb-original-source-census/v1", "commit": nd.ORIGINAL_COMMIT,
        "tree": nd.ORIGINAL_TREE, "files": source_before, "writer_test": writer,
        "archive_bytes": source_archive.stat().st_size,
        "archive_sha256": nd.sha(source_archive.read_bytes()),
        "database_execution": False, "git_metadata_archived": False})
    nd.emit(proof / "LICENSE-TreeDB", nd.raw(root / "LICENSE", 1071, nd.LICENSE_SHA))
    nd.readonly(root, allow_authenticated_toolchain_links=True)
    _PHASE = "restore_exact_retained_toolchain_and_modules"
    # Same immutable #853 input and the same independently reviewed
    # restore routine used by the successful #855 native capture.
    restore.ARTIFACT_ID = nd.ARTIFACT_ID
    restore.SOURCE_RUN = nd.SOURCE_RUN
    restore.SOURCE_HEAD = nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES = nd.ARTIFACT_BYTES
    restore.ARTIFACT_SHA256 = nd.ARTIFACT_SHA
    restore.ARTIFACT_MEMBERS = nd.ARTIFACT_MEMBERS
    custody = proof / "custody"
    restore.restore(types.SimpleNamespace(artifact=a.artifact, original=root, out=custody), collector)
    nd.emit(proof / "RESTORED-PRESEED.json", nd.raw(custody / "RESTORED-PRESEED.json"))
    goroot = custody / "toolchain/go"
    go = goroot / "bin/go"
    modcache = custody / "preseed/modcache"
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    nd.readonly(modcache)
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(proof / "home"),
           "TMPDIR": str(proof / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(proof / "gopath"), "GOMODCACHE": str(modcache),
           "GOCACHE": str(proof / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    go_pin = nd.record(go)
    known = collector.check_known_sources(goroot, modcache, collector.module_sums(root))
    profile = nd.effective(proof, "go-env-before", go, root, env)
    require(nd.command(proof, "go-version-before", [go, "version"], root, env)[0]
            == b"go version go1.26.3 linux/amd64\n", "different pinned Go toolchain")
    _PHASE = "actual_cache_only_writer_library_metadata"
    # -e retains exact package error rows for the bounded source inventory.
    # Any Error, DepsErrors, Incomplete or nonzero result remains STOP.
    # No -export, package build, test, generator, or executable launch.
    argv = [str(go), "list", "-mod=readonly", "-e", "-deps", "-compiled", "-json", selector]
    nd.emit_json(proof / "go-list-writer.request.json", {
        "argv": argv, "cwd": str(root), "environment": env, "writer_test": writer})
    try:
        r = subprocess.run(argv, cwd=root, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                           stderr=subprocess.PIPE, timeout=180, check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof / "go-list-writer.stdout", exc.stdout or b"")
        nd.emit(proof / "go-list-writer.stderr", exc.stderr or b"")
        nd.emit_json(proof / "go-list-writer.status.json", {"timed_out": True})
        raise
    nd.emit(proof / "go-list-writer.stdout", r.stdout)
    nd.emit(proof / "go-list-writer.stderr", r.stderr)
    nd.emit_json(proof / "go-list-writer.status.json", {
        "exit": r.returncode, "stdout_sha256": nd.sha(r.stdout), "stderr_sha256": nd.sha(r.stderr)})
    rows = collector.decode_rows(r.stdout) if r.stdout.strip() else []
    problems = [{"package": row.get("ImportPath"), "module": row.get("Module"),
                 "error": row.get("Error"), "deps_errors": row.get("DepsErrors"),
                 "incomplete": bool(row.get("Incomplete"))}
                for row in rows if row.get("Error") or row.get("DepsErrors") or row.get("Incomplete")]
    nd.emit_json(proof / "ACTUAL-METADATA-ISSUES.json", {"rows": len(rows), "issues": problems,
                 "stage_exit": r.returncode, "new_module_acquisition": False})
    # Recheck original source and the actual two module/toolchain custody
    # even on the ordinary metadata-missing-input STOP.
    _PHASE = "source_and_cache_recheck"
    require(tracked(nd, collector, root, git, git_env, proof, "after") == source_before
            and nd.record(go) == go_pin and nd.effective(proof, "go-env-after", go, root, env) == profile
            and collector.check_known_sources(goroot, modcache, collector.module_sums(root)) == known,
            "source/module/toolchain custody changed during metadata selection")
    _PHASE = "actual_cache_only_writer_library_metadata"
    names = [row.get("ImportPath") for row in rows]
    selected = [row for row in rows if row.get("ImportPath") == selector and not row.get("DepOnly")]
    require(r.returncode == 0 and not r.stderr and not problems and rows,
            "actual cache-only writer metadata incomplete; inspect exact retained raw package/error rows")
    require(len(set(names)) == len(names) and None not in names and len(selected) == 1
            and selected[0].get("Name") == "treedb"
            and selected[0].get("Module", {}).get("Main") is True
            and selected[0]["Module"]["Path"] == nd.ROOT_MODULE,
            "different actual writer library root")
    for row in rows:
        module = row.get("Module")
        if module and not module.get("Main"):
            require(not module.get("Replace") and (module.get("Path"), module.get("Version"),
                     module.get("Sum"), module.get("GoModSum")) in collector.KNOWN_CACHE_MODULES,
                    "actual selected external module outside the authenticated two-version cache")
    nd.emit_json(proof / "WRITER-LIBRARY-SELECTION-ONLY.json", {
        "schema": "treedb-writer-library-metadata-only/result-v1", "writer_test": writer,
        "source_census": nd.record(proof / "ORIGINAL-SOURCE-CENSUS.json"),
        "metadata": nd.record(proof / "go-list-writer.stdout"), "selected_rows": len(rows),
        "effective_profile": profile, "retained_preseed": nd.record(proof / "RESTORED-PRESEED.json"),
        "post_selection_custody_verified": True, "producer_command_selection": False,
        "program_execution": False, "database_execution": False, "new_module_acquisition": False,
        "rust_translation": False, "startup_effect_authority": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile, zipfile.LargeZipFile) as exc:
        stop = {"schema": "treedb-writer-library-metadata-only/stop-v1", "phase": _PHASE,
                "reason": str(exc), "program_execution": False, "database_execution": False,
                "new_module_acquisition": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(stop, file, sort_keys=True, indent=2)
                file.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
