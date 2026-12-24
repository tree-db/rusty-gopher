#!/usr/bin/env python3
"""One bounded native-only original TreeDB page-wire baseline.

Reuse the exact successful retained source selection. No dependency fetch,
database workload, Go source rewrite, Rust translation, or startup grant.
The only original programs run are the fixed producer and ordinary reader,
once each; the separate metadata tool inspects that same reader binary.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import sys
import tarfile
import types
import zipfile

ARTIFACT_ID = 17777774358
SOURCE_RUN = 51611967426
SOURCE_HEAD = "344e133c25ded772557f5832d2ce7361fb78d7b8"
ARTIFACT_BYTES = 89017249
ARTIFACT_SHA = "a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1"
ARTIFACT_MEMBERS = 2843
SELECTION = "selection/PAGE-LIBRARY-SELECTION-ONLY.json"
SELECTION_SHA = "31ab48da74f20dadc83f4c8c125dd674fa15f2445bc9de405fe38b3ad6d69952"
SELECTION_BYTES = 1652061
GO_LIST_SHA = "22167879c896a6fbf7fa2ce2477903d2c16a7ed2d436e8ac814dd8df8326db04"
RESTORED_SHA = "692a0160d499b128e03359e1c4ac7c9b3dc9a793a50e72deb935d42173ae0138"
REPLAY_SHA = "bae398c677fafe4bdc4b528c1530b77ff28a7f03c8fb0ee295efc6427fcb28ca"
COLLECTOR_SHA = "f63b574638246bd2bf1286e52b453bbb435e3d27ceb6a12f0a44fff9afe535f5"
RESTORE_SHA = "4f14e94e4b396f34e5561dc83630078577770990c27020bdad26a196eb2fd8f1"
FREEZER_SHA = "8a136e1242d0c46100c61e699785630568f8e165a316ea825583a48aee224d64"
ELF_SOURCE_SHA = "681b068a5f0b1be0c7ccaaaf4474370010a2b338e61cd26cd50815373e4e4a59"
ELF_MAIN_SHA = "a61b78f2816a5e7e01554df47ab2a85a79f26cb7d8ef12a9652d581e5ecd88a4"
DERIVED_ELF_SHA = "ec57dcea8c4bd614ade4b283c5d058e38ff003a7c2357ff50f4b9e56698c0e7e"
ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
LICENSE_SHA = "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"
ROOT_MODULE = "treedb.dev"
PRODUCER = "./cmd/page_wire_native_producer"
READER = "./cmd/page_wire_probe"
LIMIT = 128 * 1024 * 1024
_PHASE = "prerequisite"
_OUT = None


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw,
                        usedforsecurity=False).hexdigest()


def regular(path):
    p = Path(path)
    require(p.is_absolute() and p == p.resolve(strict=True)
            and stat.S_ISREG(p.lstat().st_mode), "noncanonical regular input: " + str(p))
    return p


def directory(path):
    p = Path(path)
    require(p.is_absolute() and p == p.resolve(strict=True)
            and stat.S_ISDIR(p.lstat().st_mode), "noncanonical directory: " + str(p))
    return p


def rel(name):
    p = PurePosixPath(name)
    require(name and p.parts and not p.is_absolute() and p.as_posix() == name
            and all(x not in ("", ".", "..") for x in p.parts)
            and not any(c in name for c in "\\\n\r\x00"), "noncanonical relative path")
    return p


def raw(path, size=None, digest=None):
    p = regular(path)
    before = p.stat()
    require(before.st_size <= LIMIT, "physical source/metadata bound")
    body = p.read_bytes()
    after = p.stat()
    require(len(body) == before.st_size == after.st_size
            and (before.st_ino, before.st_mtime_ns) == (after.st_ino, after.st_mtime_ns),
            "input changed during read")
    require((size is None or len(body) == size)
            and (digest is None or sha(body) == digest), "different exact input: " + str(p))
    return body


def record(path):
    body = raw(path)
    return {"path": str(path), "bytes": len(body), "sha256": sha(body)}


def emit(path, body):
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("xb") as f:
        f.write(body)
    require(raw(path) == body, "different retained output")


def emit_json(path, value):
    emit(path, (json.dumps(value, sort_keys=True, indent=2) + "\n").encode())


def object_json(body):
    def unique(pairs):
        out = {}
        for k, v in pairs:
            require(k not in out, "duplicate retained JSON key")
            out[k] = v
        return out
    result = json.loads(body, object_pairs_hook=unique)
    require(isinstance(result, dict), "different retained JSON object")
    return result


def module(path, digest, name):
    body = raw(path, digest=digest)
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(body, str(path), "exec"), obj.__dict__)
    return obj


def census(root):
    result = {}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(), "symlink in exact source projection")
        if p.is_dir():
            directory(p)
        else:
            body = raw(p)
            result[p.relative_to(root).as_posix()] = {"bytes": len(body), "sha256": sha(body)}
    return result


def pinned_asset(assets, name, pin, destination):
    size, git, digest = pin
    body = raw(assets / rel(name), size, digest)
    require(git_blob(body) == git, "different pinned authored/original source blob")
    emit(destination, body)


def restore_and_project(a, out, collector, restore, freezer):
    # Re-authenticate the full successful archive before using any member.
    artifact = raw(a.artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    base = out / "original-selected-source"
    base.mkdir()
    with zipfile.ZipFile(io.BytesIO(artifact)) as z:
        members = {}
        expanded = 0
        for entry in z.infolist():
            name = entry.filename
            require(not entry.is_dir(), "unexpected retained directory member")
            rel(name)
            require(name not in members and stat.S_IFMT(entry.external_attr >> 16)
                    in (0, stat.S_IFREG) and 0 <= entry.file_size <= LIMIT,
                    "different actual retained regular file census")
            expanded += entry.file_size
            require(expanded <= 256 * 1024 * 1024, "retained archive expanded bound")
            members[name] = entry
        require(len(members) == ARTIFACT_MEMBERS, "different retained artifact member count")

        def take(name, size, digest):
            entry = members.get(name)
            require(entry is not None and entry.file_size == size,
                    "missing exact retained input member: " + name)
            body = collector.archive_member_bytes(z, entry)
            require(len(body) == size and sha(body) == digest,
                    "different exact retained input member: " + name)
            return body

        receipt = object_json(take(SELECTION, SELECTION_BYTES, SELECTION_SHA))
        require(receipt["schema"] == "treedb-page-library-selection-only/result-v1"
                and receipt["original_commit"] == ORIGINAL_COMMIT
                and receipt["original_tree"] == ORIGINAL_TREE
                and receipt["raw_go_list"]["sha256"] == GO_LIST_SHA
                and receipt["program_execution"] is False
                and receipt["startup_effect_authority"] is False
                and receipt["native_reader_source_selection"] is False
                and receipt["rust_translation"] is False
                and len(receipt["inventory"]["packages"]) == 97
                and len(receipt["retained_content"]) == 2206,
                "different actual prior library selection success")
        replay = take("RETAINED-SELECTION-PROOF.json", 907, REPLAY_SHA)
        take("RESTORED-PRESEED.json", 218179, RESTORED_SHA)
        raw_list = take("selection/go-list-page.stdout", 222417, GO_LIST_SHA)
        old = collector.decode_rows(raw_list)
        require(len(old) == 97, "different measured original library row count")
        source_pins = {k: v for k, v in freezer.ORIGINAL_PINS.items()
                       if k not in ("go.mod", "go.sum")}
        retained = {x["sha256"]: x for x in receipt["retained_content"]}
        require(len(retained) == 2206
                and sum(x["bytes"] for x in retained.values()) == 55142665,
                "different complete retained content census")
        local_rows = [p for p in receipt["inventory"]["packages"]
                      if p["path"] in ("treedb.dev/engine/page", "treedb.dev/internal/crc")]
        require(len(local_rows) == 2, "different retained original local source owners")
        seen = set()
        for pkg in local_rows:
            prefix = pkg["path"].removeprefix(ROOT_MODULE + "/") + "/"
            for file in pkg["files"]:
                name = prefix + file["relative"]
                require(name in source_pins and file["role"] in ("go", "compiled_go"),
                        "unretained original selected local source role")
                size, blob, digest = source_pins[name]
                require((file["bytes"], file["git"], file["sha256"]) == (size, blob, digest)
                        and retained[digest] == {"sha256": digest, "bytes": size,
                                                "path": "selected-content/" + digest},
                        "different actual retained original source pin")
                data = take("selection/selected-content/" + digest, size, digest)
                require(git_blob(data) == blob, "different actual original source blob")
                if name not in seen:
                    emit(base / rel(name), data)
                    seen.add(name)
        require(seen == set(source_pins), "different original selected production census")
        for name in ("go.mod", "go.sum"):
            pinned_asset(a.assets, "pinned-root/" + name, freezer.ORIGINAL_PINS[name], base / name)
        emit(base / "LICENSE", take("licenses/TreeDB-LICENSE", 1071, LICENSE_SHA))
        emit(out / "prior-library-selection.json", take(SELECTION, SELECTION_BYTES, SELECTION_SHA))
        emit(out / "prior-library-go-list.stdout", raw_list)
        emit(out / "prior-retained-selection-proof.json", replay)
    require(raw(a.artifact, ARTIFACT_BYTES, ARTIFACT_SHA) == artifact,
            "retained archive changed during projection")
    # Reuse the exact prior independent preseed validator/extractor.
    # Only fixed authority constants change to the independently reviewed
    # successful later archive. The original module archive pins, h1,
    # complete cache roster, license/source and toolchain checks are unchanged.
    restore.ARTIFACT_ID = ARTIFACT_ID
    restore.SOURCE_RUN = SOURCE_RUN
    restore.SOURCE_HEAD = SOURCE_HEAD
    restore.ARTIFACT_BYTES = ARTIFACT_BYTES
    restore.ARTIFACT_SHA256 = ARTIFACT_SHA
    restore.ARTIFACT_MEMBERS = ARTIFACT_MEMBERS
    custody = out / "custody"
    restore.restore(types.SimpleNamespace(artifact=a.artifact, original=base, out=custody), collector)
    known = collector.check_known_sources(custody / "toolchain/go", custody / "preseed/modcache",
                                          collector.module_sums(base))
    emit_json(out / "SELECTED-SOURCE-PROJECTION.json", {
        "schema": "treedb-page-native-selected-source-projection/v1",
        "source_artifact": record(a.artifact), "selection_sha256": SELECTION_SHA,
        "original_commit": ORIGINAL_COMMIT, "original_tree": ORIGINAL_TREE,
        "full_original_git_checkout": False, "actual_selected_source_files": census(base),
        "restored_preseed": record(custody / "RESTORED-PRESEED.json"),
        "known_sources": known, "new_dependency_acquisition": False})
    return base, custody, receipt, old, known


def command(proof, tag, argv, cwd, env, timeout=300, silent=True):
    argv = [str(x) for x in argv]
    before = {"argv": argv, "cwd": str(cwd), "environment": env}
    emit_json(proof / (tag + ".request.json"), before)
    try:
        r = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout, check=False)
    except subprocess.TimeoutExpired as exc:
        emit(proof / (tag + ".stdout"), exc.stdout or b"")
        emit(proof / (tag + ".stderr"), exc.stderr or b"")
        emit_json(proof / (tag + ".status.json"), {"timed_out": True})
        raise
    emit(proof / (tag + ".stdout"), r.stdout)
    emit(proof / (tag + ".stderr"), r.stderr)
    emit_json(proof / (tag + ".status.json"), {"exit": r.returncode,
              "stdout_sha256": sha(r.stdout), "stderr_sha256": sha(r.stderr)})
    require(r.returncode == 0 and (not silent or not r.stderr), "failed actual native stage: " + tag)
    return r.stdout, r.stderr


def effective(proof, tag, go, root, env):
    keys = sorted(k for k in env if k.startswith("GO") or k == "CGO_ENABLED")
    keys.append("GOVERSION")
    value = object_json(command(proof, tag, [go, "env", "-json", *keys], root, env)[0])
    require(value == {k: "go1.26.3" if k == "GOVERSION" else "" if k == "GOENV" else env[k]
                      for k in keys}, "different actual pinned effective Go environment")
    return value


def content(out, body):
    path = out / "native-selected-content" / sha(body)
    if path.exists():
        require(raw(path) == body, "different repeated actual content address")
    else:
        emit(path, body)
    return sha(body)


def names(directory_path, values, absolute=False):
    result = []
    for name in values:
        p = Path(name)
        if p.is_absolute():
            require(absolute and p.parent == directory_path and p == Path(os.path.normpath(name)),
                    "different actual compiled source path")
            name = p.name
        result.append(str(rel(name)))
    require(len(set(result)) == len(result), "duplicate actual selected source names")
    return result


ROLE_GROUPS = (("go", "GoFiles"), ("ignored_go", "IgnoredGoFiles"), ("assembly", "SFiles"),
               ("header", "HFiles"), ("c", "CFiles"), ("cxx", "CXXFiles"), ("objc", "MFiles"),
               ("fortran", "FFiles"), ("swig", "SwigFiles"), ("swigcxx", "SwigCXXFiles"),
               ("syso", "SysoFiles"), ("embed", "EmbedFiles"), ("ignored_other", "IgnoredOtherFiles"))


def snapshot(out, collector, listing, root, selector, env):
    rows = collector.decode_rows(listing)
    by_path = {p["ImportPath"]: p for p in rows}
    require(len(by_path) == len(rows), "duplicate actual command selected row")
    main = ROOT_MODULE + selector[1:]
    roots = [p for p in rows if not p.get("DepOnly", False)]
    require(len(roots) == 1 and roots[0]["ImportPath"] == main and roots[0]["Name"] == "main"
            and not roots[0].get("DefaultGODEBUG", "")
            and roots[0]["Dir"] == str(root / selector[2:]),
            "different actual ordinary native command root")
    packages = []
    for p in rows:
        path = p["ImportPath"]
        d = directory(p["Dir"])
        require(not p.get("ForTest") and not p.get("CgoFiles")
                and not p.get("Error") and not p.get("DepsErrors") and not p.get("Incomplete")
                and bool(p.get("Standard")) == bool(p.get("Goroot")),
                "different fixed native source profile")
        std = bool(p.get("Standard"))
        mod = p.get("Module")
        info = {"module_path": "", "module_version": "", "module_sum": "",
                "go_mod_sum": "", "go_mod_sha256": "", "go_version": "go1.26.3"}
        if std:
            require(mod is None and d == Path(env["GOROOT"]) / "src" / rel(path),
                    "different actual stock source owner")
        else:
            require(isinstance(mod, dict) and not mod.get("Replace")
                    and (path == mod["Path"] or path.startswith(mod["Path"] + "/")),
                    "different actual selected module owner")
            mod_dir = directory(mod["Dir"])
            remainder = path[len(mod["Path"]):].lstrip("/")
            require(d == (mod_dir / remainder), "different actual selected package directory")
            if mod.get("Main"):
                require(mod["Path"] == ROOT_MODULE and mod_dir == root, "different original local root")
            else:
                require(Path(env["GOMODCACHE"]) in mod_dir.parents
                        and (mod["Path"], mod.get("Version"), mod.get("Sum"), mod.get("GoModSum"))
                        in collector.KNOWN_CACHE_MODULES,
                        "different actual external module checksum identity")
            info = {"module_path": mod["Path"], "module_version": mod.get("Version", ""),
                    "module_sum": mod.get("Sum", ""), "go_mod_sum": mod.get("GoModSum", ""),
                    "go_mod_sha256": sha(raw(mod_dir / "go.mod")), "go_version": mod["GoVersion"]}
        selected = names(d, p.get("GoFiles", []))
        compiled = names(d, p.get("CompiledGoFiles", []), True)
        require(selected and (set(selected) == set(compiled)
                or path == "unsafe" and std and not compiled),
                "different selected/compiled ordinary physical source")
        files = {}
        for role, key in ROLE_GROUPS:
            for name in names(d, p.get(key, [])):
                if role == "ignored_go" and name.endswith("_test.go"):
                    continue
                require(name not in files, "duplicate actual physical file role")
                physical = d / name
                body = raw(physical)
                files[name] = {"name": name, "role": role, "physical": str(physical),
                               "sha256": content(out, body), "bytes": len(body)}
        imports = [p.get("ImportMap", {}).get(i, i) for i in p.get("Imports", [])]
        require(len(set(imports)) == len(imports) and all(i in by_path for i in imports)
                and all(i in by_path for i in p.get("ImportMap", {}).values()),
                "different actual selected direct dependencies")
        exp = p.get("Export", "")
        exp_sha = ""
        if path == "unsafe":
            require(std and not exp, "different canonical unsafe pseudo-package archive")
        elif exp:
            e = regular(exp)
            require(Path(env["GOCACHE"]) in e.parents and p.get("BuildID"),
                    "different actual selected export archive identity")
            exp_sha = content(out, raw(e))
        else:
            require(not std and mod.get("Main"), "missing actual selected dependency export")
        packages.append({"path": path, "name": p["Name"], "dir": str(d), **info,
                         "go_files": selected, "compiled_go_files": compiled,
                         "files": [files[k] for k in sorted(files)],
                         "export_path": exp, "export_sha256": exp_sha,
                         "imports": imports, "import_map": p.get("ImportMap", {})})
    return {"schema": "go2rust-dependency-capsules/source-snapshot-v1",
            "root": str(root), "main": main, "packages": packages}


def same_library_sources(current, receipt, old):
    prev = {p["path"]: p for p in receipt["inventory"]["packages"]}
    previous_list = {p["ImportPath"]: p for p in old}
    now = {p["path"]: p for p in current["packages"]}
    require(set(now) == set(prev) | {current["main"]}, "native reader selected a different library closure")
    for path, before in prev.items():
        after = now[path]
        def old_role(role):
            return {"swig_cxx": "swigcxx", "object": "syso"}.get(role, role)
        files = {(f["relative"], old_role(f["role"]), f["bytes"], f["sha256"])
                 for f in before["files"] if f["role"] != "compiled_go"
                 and not (f["role"] == "ignored_go" and f["relative"].endswith("_test.go"))}
        require(files == {(f["name"], f["role"], f["bytes"], f["sha256"]) for f in after["files"]}
                and before["name"] == after["name"] and names(Path(before["dir"]), before["go_files"]) == after["go_files"]
                and names(Path(before["dir"]), before["compiled_go_files"], True) == after["compiled_go_files"]
                and before["imports"] == after["imports"] and before["import_map"] == after["import_map"],
                "different reader actual retained library source: " + path)
        mod = previous_list[path].get("Module")
        if mod:
            require((after["module_path"], after["module_version"], after["module_sum"],
                     after["go_mod_sum"], after["go_version"]) ==
                    (mod["Path"], mod.get("Version", ""), mod.get("Sum", ""),
                     mod.get("GoModSum", ""), mod["GoVersion"]),
                    "different reader actual retained module identity")


def native_build_run(out, collector, root, selector, go, env, proof, expected_root,
                     previous=None, expected=None):
    proof.mkdir()
    initial = census(root)
    require(initial == expected_root, "source projection changed before native build")
    profile = effective(proof, "go-env-before", go, root, env)
    require(command(proof, "go-version", [go, "version"], root, env)[0]
            == b"go version go1.26.3 linux/amd64\n", "different actual Go release")
    argv = [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", selector]
    before_list = command(proof, "selection-before", argv, root, env)[0]
    before = snapshot(out, collector, before_list, root, selector, env)
    if previous is not None:
        same_library_sources(before, *previous)
    exe = proof / "native.bin"
    command(proof, "build", [go, "build", "-mod=readonly", "-o", exe, selector], root, env)
    binary = record(exe)
    require(binary["bytes"] > 0, "missing actual native executable")
    command(proof, "native-buildinfo", [go, "version", "-m", exe], root, env)
    listed = command(proof, "selection", argv, root, env)[0]
    actual = snapshot(out, collector, listed, root, selector, env)
    require(actual == before and census(root) == initial, "native selected sources/archive identity changed")
    emit_json(proof / "source.json", actual)
    emit_json(proof / "build-receipt.json", {
        "schema": "treedb-page-native-build/v1", "root": str(root), "selector": selector,
        "source_census": initial, "effective_go_profile": profile,
        "source_snapshot": record(proof / "source.json"),
        "selection": record(proof / "selection.stdout"), "binary": binary,
        "go": record(go), "build_status": record(proof / "build.status.json"),
        "build_request": record(proof / "build.request.json"),
        "buildinfo": record(proof / "native-buildinfo.stdout")})
    # Execute this exact binary once. The later metadata inspector never
    # launches it; there is no second native reader or producer.
    stdout, stderr = command(proof, "process", [exe], root, env, timeout=30, silent=False)
    require(record(exe) == binary and census(root) == initial
            and snapshot(out, collector, listed, root, selector, env) == actual,
            "native executable or actual selected source/archive changed")
    if expected is not None:
        require((stdout, stderr) == expected, "native reader differs from pre-frozen ordinary output")
    else:
        require(not stderr and 0 < len(stdout) <= 12000, "different ordinary native producer capture")
    require(effective(proof, "go-env-after", go, root, env) == profile,
            "different actual native effective profile after execution")
    emit_json(proof / "process-receipt.json", {
        "schema": "treedb-page-native-process/v1", "binary": binary,
        "root": str(root), "effective_go_profile": profile,
        "process_request": record(proof / "process.request.json"),
        "process_status": record(proof / "process.status.json"),
        "stdout": record(proof / "process.stdout"), "stderr": record(proof / "process.stderr"),
        "source_census": initial, "exit": 0})
    return exe, actual


def readonly(root, allow_authenticated_toolchain_links=False):
    for p in root.rglob("*"):
        mode = p.lstat().st_mode
        if stat.S_ISLNK(mode):
            require(allow_authenticated_toolchain_links, "symlink in immutable staged root")
            continue
        p.chmod(stat.S_IMODE(mode) & ~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode) & ~0o222)


def main():
    global _OUT, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    for arg in ("artifact", "assets", "collector", "restore", "freezer", "elf-source", "elf-main", "out"):
        p.add_argument("--" + arg, required=True, type=Path)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "different native host")
    directory(a.assets)
    collector = module(a.collector, COLLECTOR_SHA, "page_actual_collector")
    restore = module(a.restore, RESTORE_SHA, "page_actual_restore")
    freezer = module(a.freezer, FREEZER_SHA, "page_actual_freezer")
    out = a.out
    require(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
            and not out.exists() and not out.is_symlink(), "nonexclusive native evidence output")
    out.mkdir(mode=0o700)
    _OUT = out
    _PHASE = "retained_exact_source_projection"
    base, custody, receipt, old, known = restore_and_project(a, out, collector, restore, freezer)
    base_census = census(base)
    producer, reader = out / "producer", out / "reader"
    shutil.copytree(base, producer)
    shutil.copytree(base, reader)
    for root, pins in ((producer, freezer.PRODUCER_PINS), (reader, freezer.READER_PINS)):
        for name, pin in pins.items():
            pinned_asset(a.assets, name, pin, root / rel(name))
    require(census(base) == base_census, "selected original projection changed")
    for name in ("gocache", "gopath", "home", "tmp", "native-selected-content", "metadata-tool",
                 "metadata-cache", "metadata-gopath"):
        (out / name).mkdir()
    goroot, modcache = custody / "toolchain/go", custody / "preseed/modcache"
    go = goroot / "bin/go"
    go_pin = record(go)
    readonly(modcache)
    # The official retained tar may contain regular toolchain source
    # only; its exact hash and extracted go binary are already checked.
    # Keep inputs immutable before the native commands.
    readonly(goroot, allow_authenticated_toolchain_links=True)
    readonly(base)
    readonly(producer)
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(out / "home"),
           "TMPDIR": str(out / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(out / "gopath"), "GOMODCACHE": str(modcache),
           "GOCACHE": str(out / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    producer_proof, reader_proof, freeze = out / "producer-proof", out / "reader-proof", out / "freeze"
    _PHASE = "ordinary_native_producer_once"
    producer_census = census(producer)
    producer_exe, _ = native_build_run(out, collector, producer, PRODUCER, go, env,
                                       producer_proof, producer_census)
    _PHASE = "freeze_actual_five_records"
    # Invoke only the exact previously reviewed pure freezer on the
    # just-recorded actual process output and exact authored source.
    raw(a.freezer, digest=FREEZER_SHA)
    command(out, "freeze-helper", [Path(sys.executable), "-IB", a.freezer,
            "--producer-root", producer, "--reader-root", reader,
            "--producer-executable", producer_exe, "--producer-stdout", producer_proof / "process.stdout",
            "--producer-stderr", producer_proof / "process.stderr", "--producer-exit-status", "0",
            "--evidence", freeze], out, env, timeout=30)
    fixed = (raw(freeze / "expected-reader.stdout"), raw(freeze / "expected-reader.stderr"))
    require(fixed[0] == b"" and raw(reader / "cmd/page_wire_probe/wire_inputs.go")
            == raw(freeze / "wire_inputs.go"), "different immutable reader data freeze")
    readonly(reader)
    reader_census = census(reader)
    _PHASE = "ordinary_native_reader_once"
    reader_exe, actual = native_build_run(out, collector, reader, READER, go, env, reader_proof,
                                          reader_census, (receipt, old), fixed)
    binary = record(reader_exe)
    _PHASE = "actual_same_native_reader_elf_metadata"
    # The existing pure C ELF parser is copied, not rewritten. Only
    # the package declaration changes for this standalone metadata tool.
    source = raw(a.elf_source, digest=ELF_SOURCE_SHA)
    require(source.count(b"package compiler\n") == 1 and source.startswith(b"package compiler\n"),
            "different exact pure linked metadata parser package")
    standalone = out / "metadata-tool" / "linked.go"
    main_go = out / "metadata-tool" / "main.go"
    derived = source.replace(b"package compiler\n", b"package main\n", 1)
    require(sha(derived) == DERIVED_ELF_SHA, "different exact standalone linked metadata parser")
    emit(standalone, derived)
    emit(main_go, raw(a.elf_main, digest=ELF_MAIN_SHA))
    tool_env = dict(env, GO111MODULE="off", GOCACHE=str(out / "metadata-cache"),
                    GOPATH=str(out / "metadata-gopath"))
    inspector = out / "metadata-tool" / "inspect"
    command(out, "metadata-build", [go, "build", "-buildvcs=false", "-o", inspector, standalone, main_go],
            out / "metadata-tool", tool_env)
    inspector_pin = record(inspector)
    metadata = command(reader_proof, "linked-native-init", [inspector, reader_exe, actual["main"]],
                       out / "metadata-tool", tool_env, timeout=60)[0]
    linked = object_json(metadata)
    require(linked["binary_sha256"] == binary["sha256"] and linked["binary_bytes"] == binary["bytes"]
            and linked["build_path"] == actual["main"] and linked["go_version"] == "go1.26.3"
            and record(reader_exe) == binary and record(inspector) == inspector_pin,
            "linked metadata did not inspect the same native reader")
    # Exact existing F capsule input schema. It describes one actual
    # native capture only; no provider observer/effect grant follows.
    spec = {"schema": "go2rust-fixed-native-artifact/v1", "main_package": actual["main"]}
    for key, name in (("selection", "selection.stdout"), ("source", "source.json"),
                      ("binary", "native.bin"), ("build_receipt", "build-receipt.json"),
                      ("process_receipt", "process-receipt.json")):
        spec[key + "_file"] = name
        spec[key + "_sha256"] = record(reader_proof / name)["sha256"]
    emit_json(reader_proof / "native-artifact.json", spec)
    require(census(base) == base_census and census(producer) == producer_census
            and census(reader) == reader_census and record(go) == go_pin and collector.check_known_sources(goroot, modcache,
                    collector.module_sums(base)) == known,
            "actual retained source/toolchain/module prerequisites changed")
    emit_json(out / "PAGE-NATIVE-BASELINE.json", {
        "schema": "treedb-page-wire-native-baseline/v1", "prior_source_artifact": record(a.artifact),
        "source_projection": record(out / "SELECTED-SOURCE-PROJECTION.json"),
        "frozen_input": record(freeze / "PAGE-WIRE-FREEZE.json"),
        "native_reader": binary, "native_manifest": record(reader_proof / "native-artifact.json"),
        "linked_metadata": record(reader_proof / "linked-native-init.stdout"),
        "metadata_source": record(standalone), "metadata_main": record(main_go),
        "metadata_binary": record(inspector), "source_census": reader_census,
        "selected_rows": len(actual["packages"]), "producer_run_count": 1, "reader_run_count": 1,
        "native_expected_streams_equal": True, "startup_effect_authority": False,
        "rust_translation": False, "database_execution": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired, zipfile.BadZipFile, tarfile.TarError) as exc:
        failure = {"schema": "treedb-page-wire-native-baseline/stop-v1", "phase": _PHASE,
                   "reason": str(exc), "startup_effect_authority": False, "rust_translation": False}
        if _OUT is not None:
            emit_json(_OUT / "PAGE-NATIVE-STOP.json", failure)
        print(json.dumps(failure, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
