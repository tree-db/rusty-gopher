#!/usr/bin/env python3
"""Fresh original Iterator.Next private ordinary typed IR, with actual checked unexpanded source cuts."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import zipfile

PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL = "internal/tree/iterator.go"
ORIGINAL_BLOB = "0daf56a8bc0835e5df32a244012a0c8a42bc054b"
DECL_START, DECL_END = 31253, 32732
DECL_SHA = "2073fef1c883589db16c09da903ceab45d3d07162f592865abd3365a614a04e7"
BODY_SHA = "58a987c6036d188a23db23a6de149990c247aeab1328040a3de4eb122ca6d587"
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
ORIGINAL_ID = "go.method/v1:treedb.dev/internal/tree#Iterator.Next"
OWNER = "treedb.dev/internal/tree"
COMMAND = "cmd/rg-iterator-next-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/tree"

var _ = (*tree.Iterator).Next

func main() {}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n"
SITES = [
    (31300, 31325, b"panic(\"iterator invalid\")"),
    (31333, 31346, b"len(it.stack)"),
    (31409, 31422, b"len(it.stack)"),
    (31555, 31578, b"int(it.leafState.count)"),
    (31582, 31597, b"uint16(nextIdx)"),
    (31834, 31857, b"int(it.leafState.count)"),
    (31900, 31927, b"top.Node.SearchLeaf(it.end)"),
    (31967, 31978, b"int(endIdx)"),
    (32119, 32159, b"it.leafState.advanceOne(uint16(nextIdx))"),
    (32143, 32158, b"uint16(nextIdx)"),
    (32279, 32310, b"compareTreeKey(keyView, it.end)"),
    (32438, 32454, b"it.loadCurrent()"),
    (32671, 32687, b"it.loadCurrent()"),
    (32714, 32730, b"it.loadCurrent()"),
]
COMPILER_PARENT = "808ea268657aaceb603b6a521644779e1c23c17b"
CUT_PINS = [
    {
        "id": "go.func/v1:treedb.dev/internal/tree#compareTreeKey",
        "path": "internal/tree/tree.go",
        "signature": "func(a []byte, b []byte) int",
        "blob": "d946511327daa800222b4443cce322b8203168cc",
        "start": 4224,
        "end": 4472,
        "fileSHA": "ea6b6690eb6969d6dc8e35c9ef2229cafb3a520bdb84e02781983af6f4c0a097",
        "declSHA": "81995eb1c7a3b8a9b620a81824b30ee9f2107437567e7d6a00886668ae82bb54",
        "bodySHA": "5aea2b027f4cd8c572af5b3885f8d513604165f2ab1384cb1b5db8829d119396",
        "bodySize": 211,
        "declSize": 248
    },
    {
        "id": "go.method/v1:treedb.dev/internal/node#Node.SearchLeaf",
        "path": "internal/node/leaf.go",
        "signature": "func(key []byte) (uint16, bool, error)",
        "blob": "913593ff4c8dfe486f62f51879f3d9b9e090bce6",
        "start": 34202,
        "end": 37869,
        "fileSHA": "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
        "declSHA": "f9e41947e3ae087865dc71b28163586fc4cc07d58f4a4b75f48e0ea58e9f8302",
        "bodySHA": "8bef3a586372702f3c56769907f807e2fdda60edb163b20af5ec732ec9983b75",
        "bodySize": 3607,
        "declSize": 3667
    },
    {
        "id": "go.method/v1:treedb.dev/internal/tree#Iterator.loadCurrent",
        "path": "internal/tree/iterator.go",
        "signature": "func()",
        "blob": "0daf56a8bc0835e5df32a244012a0c8a42bc054b",
        "start": 24593,
        "end": 25985,
        "fileSHA": "39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c",
        "declSHA": "b9fff8f71356d2e579d339ea54e3d9cd1751c96f9909f4f203fd7ef011ff772a",
        "bodySHA": "fd72b29916da8cd9cc22beb52a01d09b040d0ef7e31e6adfeab711b0a4e69590",
        "bodySize": 1358,
        "declSize": 1392
    },
    {
        "id": "go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne",
        "path": "internal/tree/iterator.go",
        "signature": "func(index uint16) (key []byte, flags byte, err error)",
        "blob": "0daf56a8bc0835e5df32a244012a0c8a42bc054b",
        "start": 8234,
        "end": 9650,
        "fileSHA": "39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c",
        "declSHA": "04c91472b649f306d93956d727c1053c3b403586d61f43a4da5050f6ceb6830b",
        "bodySHA": "3b2986ba8c159da126c927cd33d1394f79ca6f674b57559b5ab9403cef1222db",
        "bodySize": 1324,
        "declSize": 1416
    }
]


class ProbeError(RuntimeError):
    pass

def need(condition, message):
    if not condition:
        raise ProbeError(message)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode("ascii") + b"\0" + data).hexdigest()

def physical(path, *, directory=False):
    path = Path(path)
    need(path.is_absolute(), f"not an absolute input: {path}")
    need(path.resolve(strict=True) == path, f"nonphysical input: {path}")
    need(path.is_dir() if directory else path.is_file(), f"different input kind: {path}")
    return path

def under(root, relative):
    relative = Path(relative)
    need(not relative.is_absolute() and ".." not in relative.parts, f"invalid generated relative path: {relative}")
    path = physical(root / relative)
    need(path.is_relative_to(root), f"generated path outside output: {relative}")
    return path

def call(args, cwd, env, timeout):
    # Fixed argv; no shell, no native application/Cargo invocations.
    return subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                          capture_output=True, check=False, timeout=timeout)

def git(source, *args):
    result = call(["git", "--no-replace-objects", *args], source, None, 120)
    need(result.returncode == 0, f"git source custody failed: {args[0]}: {result.stderr.decode(errors='replace')}")
    return result.stdout

def original_receipt(source):
    need(git(source,"rev-parse","HEAD").strip().decode()==PIN and git(source,"rev-parse","HEAD^{tree}").strip().decode()==TREE,
         "wrong pinned original commit or tree")
    data=physical(source/ORIGINAL).read_bytes()
    mod=physical(source/"go.mod").read_bytes()
    summ=physical(source/"go.sum").read_bytes()
    need(len(data)==53600 and git_blob(data)==ORIGINAL_BLOB and git_blob(mod)==MOD_BLOB and git_blob(summ)==SUM_BLOB,
         "different exact original source/module bytes")
    decl=data[DECL_START:DECL_END]
    need(sha(decl)==DECL_SHA and sha(decl[decl.index(b"{"):])==BODY_SHA,"different exact pinned original method body")
    need(all(data[start:end]==body for start,end,body in SITES),"different exact original call bytes")
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    return {"commit":PIN,"tree":TREE,"go_file":ORIGINAL,"go_blob":ORIGINAL_BLOB,"go_sha256":sha(data),
            "go_start":DECL_START,"go_end":DECL_END,"declaration_sha256":sha(data[DECL_START:DECL_END]),
            "body_sha256":BODY_SHA,
            "go_mod_sha256":sha(mod),"go_sum_sha256":sha(summ)}

def full_custody(source,receipt):
    need(original_receipt(source)==receipt and git(source,"status","--porcelain=v1","--untracked-files=all")==STATUS,
         "different declared reachability-only source additions")
    for path,want in ADDITIONS.items():
        need(physical(source/path).read_bytes()==want,"different exact reachability wrapper bytes")

def save(result, root, label):
    (root / (label + ".stdout")).write_bytes(result.stdout)
    (root / (label + ".stderr")).write_bytes(result.stderr)
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout),
            "stderr_sha256": sha(result.stderr), "stdout_bytes": len(result.stdout),
            "stderr_bytes": len(result.stderr)}

def stream_json(data):
    text = data.decode("utf-8")
    decoder = json.JSONDecoder()
    pos = 0
    rows = []
    while pos < len(text):
        while pos < len(text) and text[pos].isspace():
            pos += 1
        if pos == len(text):
            break
        row, pos = decoder.raw_decode(text, pos)
        need(isinstance(row, dict), "invalid go-list row")
        rows.append(row)
    return rows

def selected_package(rows, source):
    by = {}
    for row in rows:
        path = row.get("ImportPath")
        need(isinstance(path, str) and path not in by, "nonunique selected package row")
        by[path] = row
    native = by.get("treedb.dev/internal/tree")
    entry = by.get("treedb.dev/cmd/rg-iterator-next-source-probe")
    need(native is not None and entry is not None, "missing actual original/selector package")
    for row, directory in ((native, "internal/tree"), (entry, "cmd/rg-iterator-next-source-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    tree_go_files = native.get("GoFiles") or []
    need("iterator.go" in tree_go_files, "actual original declaration file not selected")
    node=by.get("treedb.dev/internal/node")
    need(node is not None and "leaf.go" in node.get("GoFiles",[]) and tree_go_files==sorted(tree_go_files) and
         node["GoFiles"]==sorted(node["GoFiles"]),"different selected checked named-method file order")
    need(entry.get("Name") == "main" and entry.get("GoFiles") == ["main.go"], "different selected command source")
    need("treedb.dev/internal/tree" in (entry.get("Imports") or []), "missing actual wrapper import")
    roster = []
    external = {}
    local_source_pins = {}
    local_source_bytes = 0
    external_rows = 0
    for path, row in sorted(by.items()):
        module = row.get("Module") or {}
        standard = bool(row.get("Standard"))
        main_module = bool(module.get("Main"))
        go_files = row.get("GoFiles") or []
        need(isinstance(go_files, list) and all(isinstance(name, str) for name in go_files), "invalid actual selected GoFiles")
        roster.append({"import": path, "standard": standard,
                       "module": module.get("Path", ""), "version": module.get("Version", ""),
                       "main_module": main_module, "go_files": go_files})
        if main_module:
            need(not standard and module.get("Path") == "treedb.dev" and
                 physical(Path(module["Dir"]), directory=True) == source and
                 not module.get("Version") and not module.get("Sum") and not module.get("GoModSum"),
                 "different actual selected local module identity")
            directory = physical(Path(row["Dir"]), directory=True)
            need(directory.is_relative_to(source), "selected local source directory outside original checkout")
            relative = directory.relative_to(source)
            expected_import = "treedb.dev" + ("/" + relative.as_posix() if relative != Path(".") else "")
            need(path == expected_import, "different selected local package identity")
            names = row.get("GoFiles") or []
            need(isinstance(names, list), "invalid selected local GoFiles")
            for name in names:
                need(isinstance(name, str) and Path(name).name == name and name.endswith(".go"),
                     "different selected local Go basename")
                file = physical(directory / name)
                relative_file = file.relative_to(source).as_posix()
                size = file.stat().st_size
                need(relative_file not in local_source_pins and len(local_source_pins) < 4096 and
                     size <= 8 * 1024 * 1024 and local_source_bytes + size <= 256 * 1024 * 1024,
                     "duplicate or oversized selected local source")
                local_source_bytes += size
                with file.open("rb") as handle:
                    raw = handle.read(8 * 1024 * 1024 + 1)
                need(len(raw) == size, "selected local source changed extent")
                local_source_pins[relative_file] = sha(raw)
            continue
        if standard:
            continue
        owner = {"Path": module.get("Path", ""), "Version": module.get("Version", ""),
                 "Sum": module.get("Sum", ""), "GoModSum": module.get("GoModSum", ""),
                 "Language": module.get("GoVersion", "")}
        need(owner["Path"] and owner["Version"], "missing selected external owner identity")
        pin = external.setdefault(owner["Path"], dict(owner, Packages=[]))
        need(all(pin[key] == value for key, value in owner.items()), "inconsistent selected external owner identity")
        pin["Packages"].append(path)
        external_rows += 1
    pins = [external[key] for key in sorted(external)]
    need(ORIGINAL in local_source_pins and all(local_source_pins.get(path)==sha(raw) for path,raw in ADDITIONS.items()),
         "missing exact original/selected command pins")
    return {"package_count": len(by), "external_module_count": len(pins),
            "external_package_rows": external_rows,
            "max_external_owner_package_rows": max((len(pin["Packages"]) for pin in pins), default=0),
            "external_pins": pins, "local_source_pins": local_source_pins,
            "tree_go_files": tree_go_files, "roster": roster}

def verify_selected_local_tree(source, pins, *, tree=PIN, additions=None):
    # Independently join every selected main-module Go file to its exact
    # tracked regular Git blob, except the declared source-selection command.
    # No ignored filesystem-only source can borrow the compiler's own hash.
    additions = ADDITIONS if additions is None else additions
    need(isinstance(pins, dict) and 0 < len(pins) <= 4096 and set(additions) <= set(pins),
         "invalid bounded selected local tree roster")
    paths = sorted(pins)
    found = {}
    for start in range(0, len(paths), 128):
        batch = paths[start:start+128]
        raw = git(source, "--literal-pathspecs", "ls-tree", "-r", "-z", "-l", "--full-tree", tree, "--", *batch)
        for item in raw.split(b"\0"):
            if not item:
                continue
            fields, sep, name = item.partition(b"\t")
            need(sep == b"\t", "invalid selected Git tree row")
            name = name.decode("utf-8")
            cell = fields.split()
            need(len(cell) == 4 and cell[0] in (b"100644", b"100755") and cell[1] == b"blob" and
                 name in batch and name not in found and name not in additions and
                 re.fullmatch(rb"[0-9a-f]{40}", cell[2]) is not None,
                 "selected local tree path is not an exact regular Git blob")
            size = int(cell[3])
            need(0 <= size <= 8 * 1024 * 1024, "selected Git blob exceeds local source bound")
            found[name] = (cell[2].decode("ascii"), size)
    need(set(found) == set(pins) - set(additions), "selected local file missing from pinned Git tree")
    records = []
    total = 0
    for name in paths:
        file = under(source, name)
        if name in additions:
            raw = additions[name]
            need(file.stat().st_size == len(raw) and file.read_bytes() == raw and pins[name] == sha(raw),
                 "different exact selected reachability addition")
            records.append({"path": name, "addition": True, "sha256": pins[name]})
            continue
        blob, size = found[name]
        need(total + size <= 256 * 1024 * 1024 and file.stat().st_size == size,
             "selected local Git source extent differs or exceeds total bound")
        total += size
        with file.open("rb") as handle:
            actual = handle.read(size + 1)
        need(len(actual) == size and git_blob(actual) == blob and sha(actual) == pins[name],
             "selected local file bytes differ from pinned regular Git blob")
        original = git(source, "cat-file", "blob", blob)
        need(original == actual and git_blob(original) == blob, "different exact pinned selected Git blob bytes")
        records.append({"path": name, "blob": blob, "sha256": pins[name]})
    return {"selected_local_files": len(pins), "tracked_files": len(found), "tracked_source_bytes": total,
            "roster_sha256": sha(json.dumps(records, sort_keys=True, separators=(",", ":")).encode("utf-8"))}

def first_reject(result):
    try:
        row = json.loads(result.stderr)
    except (ValueError, UnicodeDecodeError):
        return None
    return row if isinstance(row, dict) and isinstance(row.get("code"), str) else None

def bounded_json(path, *, extent_report=None):
    data_path = physical(path)
    with data_path.open("rb") as handle:
        before = os.fstat(handle.fileno())
        need(stat.S_ISREG(before.st_mode), "diagnostic or receipt is not a regular file")
        if extent_report is not None:
            extent_report["diagnostics_bytes"] = before.st_size
            extent_report["diagnostics_max_bytes"] = 64 * 1024 * 1024
        need(before.st_size <= 64 * 1024 * 1024, "diagnostic or receipt exceeds bounded evidence size")
        raw = handle.read(64 * 1024 * 1024 + 1)
        after = os.fstat(handle.fileno())
    current = data_path.lstat()
    def identity(st):
        return (st.st_dev, st.st_ino, st.st_mode, st.st_size, st.st_mtime_ns, st.st_ctime_ns)
    need(identity(before) == identity(after) == identity(current) and len(raw) == before.st_size and
         len(raw) <= 64 * 1024 * 1024, "diagnostic or receipt changed identity or extent")
    digest = sha(raw)
    if extent_report is not None:
        extent_report["diagnostics_sha256"] = digest
    row = json.loads(raw)
    need(isinstance(row, dict), "invalid evidence JSON shape")
    return row, digest

def verify_external_pins(pin, selection, receipt, *, diagnostic=False):
    need(isinstance(pin, dict) and pin.get("GoModSHA") == receipt["go_mod_sha256"] and
         pin.get("GoSumSHA") == receipt["go_sum_sha256"] and
         pin.get("Modules") == selection["external_pins"],
         "compiler archive pin receipt differs from actual selected module identities")
    if diagnostic:
        need(pin.get("LocalSourceSHA") == selection["local_source_pins"],
             "compiler diagnostic local source pins differ from actual selected GoFiles")

def status_counts(rows, key):
    counts = {}
    for row in rows:
        status = row.get(key)
        need(isinstance(status, str) and status, "missing archive evidence status")
        counts[status] = counts.get(status, 0) + 1
    return counts

def bounded_failure_detail(value):
    need(isinstance(value, str) and value, "missing actual admission refusal detail")
    raw = value.encode("utf-8")
    # Keep exact short public compiler details. Large details remain in
    # the authenticated physical diagnostic artifact and are identified by
    # their exact byte length and digest instead of enlarging raw logs.
    if len(json.dumps(value).encode("utf-8")) <= 1024:
        return {"detail": value}
    return {"detail_bytes": len(raw), "detail_sha256": sha(raw)}

def verified_refusal_census(modules, packages):
    module_failures = []
    groups = {}
    for row in modules:
        if row["status"] == "refused":
            module_failures.append({"path": row["path"], "version": row["version"],
                                    **bounded_failure_detail(row.get("failure"))})
    for row in packages:
        if row["status"] not in ("refused", "blocked_by_module"):
            continue
        detail = row.get("failure")
        bounded = bounded_failure_detail(detail)
        key = (row["status"], detail)
        if key not in groups:
            groups[key] = {"status": row["status"], "count": 0, "example_package": row["package"], **bounded}
        groups[key]["count"] += 1
    # Distinct exact reasons, not heuristic categories. At most one row
    # per actual selected package and one per module, each bounded above.
    package_groups = sorted(groups.values(), key=lambda row: (-row["count"], row["status"], row["example_package"]))
    need(len(module_failures) <= 24 and len(package_groups) <= 512 and
         len(module_failures) == sum(row["status"] == "refused" for row in modules) and
         sum(row["count"] for row in package_groups) == sum(row["status"] in ("refused", "blocked_by_module") for row in packages),
         "incomplete bounded actual refusal census")
    return module_failures, package_groups

def verify_admission_package_files(packages, selection):
    need(isinstance(packages, list), "invalid actual archive package status roster")
    actual = []
    for row in packages:
        files = row.get("go_files")
        need(isinstance(files, list) and all(isinstance(name, str) for name in files), "missing actual census GoFiles")
        actual.append((row["package"], row["module"], files))
    expected = [(row["import"], row["module"], row["go_files"]) for row in selection["roster"] if not row["standard"]]
    need(sorted(actual) == sorted(expected), "archive package census differs from independently selected GoFiles")

def verify_compact_checked_census(checked, selection):
    need(isinstance(checked, dict) and checked.get("census_only") is True and
         all(name not in checked for name in ("source_calls", "source_references", "startup_roots")),
         "explicit compact checked-source receipt contains missing marker or optional graphs")
    rows = checked.get("packages")
    need(isinstance(rows, list) and all(isinstance(row, dict) for row in rows) and
         isinstance(checked.get("diagnostic_roster_complete"), bool),
         "invalid compact checked-source package roster")
    if not checked["diagnostic_roster_complete"]:
        need(not rows and isinstance(checked.get("failure"), str) and checked["failure"],
             "incomplete compact checked-source roster lacks exact failure")
        return rows
    expected = sorted(row["import"] for row in selection["roster"] if not row["standard"])
    names = [row.get("package") for row in rows]
    need(all(isinstance(name, str) for name in names) and len(set(names)) == len(names) and
         sorted(names) == expected, "compact checked-source packages differ from actual selected source owners")
    typechecked = declarations = bodyless = 0
    for row in rows:
        status, decls = row.get("status"), row.get("declarations")
        need(status in ("blocked_by_module", "source_refused", "blocked_by_dependency",
                        "source_typecheck_refused", "source_typechecked", "source_typechecked_declaration_census_refused") and
             isinstance(decls, list), "unknown compact source package status or declaration roster")
        if status in ("source_typechecked", "source_typechecked_declaration_census_refused"):
            typechecked += 1
        if status != "source_typechecked":
            need(not decls, "unchecked compact source package reported declarations")
        seen = set()
        for decl in decls:
            need(isinstance(decl, dict) and isinstance(decl.get("id"), str) and decl["id"] not in seen and
                 decl.get("status") in ("source_checked_unprobed", "bodyless_source_checked_unprobed"),
                 "invalid duplicate or unchecked compact source declaration")
            seen.add(decl["id"])
            declarations += 1
            bodyless += decl["status"] == "bodyless_source_checked_unprobed"
    need((typechecked, declarations, bodyless) == (checked.get("typechecked_packages"),
         checked.get("checked_declarations"), checked.get("bodyless_declarations")),
         "compact checked-source totals differ from actual rows")
    work = checked.get("focused_base_work")
    need(isinstance(work, dict) and all(type(work.get(k)) is int and work[k] >= 0 for k in
         ("file_bytes", "hash_bytes", "type_budget_bytes", "receipt_budget_bytes")) and
         0 < work["file_bytes"] <= 128 * 1024 * 1024 and
         work["file_bytes"] <= work["hash_bytes"] <= 3 * work["file_bytes"] and
         0 < work["type_budget_bytes"] <= 256 * 1024 * 1024 and
         0 < work["receipt_budget_bytes"] <= 256 * 1024 * 1024,
         "different bounded actual focused base work receipt")
    retained = 0
    for row in rows:
        sources = row.get("sources")
        need(isinstance(sources, list), "missing actual focused package source rows")
        for item in sources:
            need(type(item.get("bytes")) is int and item["bytes"] >= 0, "invalid actual focused source extent")
            retained += item["bytes"]
    need(retained <= work["file_bytes"], "retained source exceeds attempted parser work receipt")
    return rows

def checked_original_declaration(rows, receipt):
    owner=next((row for row in rows if row.get("package")==OWNER),None)
    if owner is None or owner.get("status")!="source_typechecked":
        return None
    matches=[row for row in owner.get("declarations",[]) if row.get("id")==ORIGINAL_ID]
    need(len(matches)==1,"source-typechecked owner lacks unique exact original Next")
    row=matches[0]
    need(row.get("go_file")==ORIGINAL and row.get("go_start")==DECL_START and row.get("go_end")==DECL_END and
         row.get("go_sha256")==receipt["go_sha256"] and row.get("declaration_sha256")==DECL_SHA and
         row.get("body_sha256")==BODY_SHA and row.get("status")=="source_checked_unprobed" and
         row.get("role")=="method" and row.get("generic") is False,"different pinned checked original method")
    return row


def independently_pinned_cut_rows(cuts, source):
    expected = {p["id"]: p for p in CUT_PINS}
    need(len(cuts)==len(expected) and set(c["id"] for c in cuts)==set(expected),
         "different independent original checked cut roster")
    for row in cuts:
        p=expected[row["id"]]
        raw=under(source,p["path"]).read_bytes()
        need(git_blob(raw)==p["blob"] and sha(raw)==p["fileSHA"] and
             sha(raw[p["start"]:p["end"]])==p["declSHA"] and
             sha(raw[p["end"]-p["bodySize"]:p["end"]])==p["bodySHA"],
             "different independently pinned source cut bytes")
        need(row["go_file"]==p["path"] and row["go_sha256"]==p["fileSHA"] and
             row["go_start"]==p["start"] and row["go_end"]==p["end"] and
             row["declaration_sha256"]==p["declSHA"] and row["body_sha256"]==p["bodySHA"] and
             row["go_signature"]==p["signature"] and row["status"]=="source_checked_unprobed",
             "different independent source cut signature/extent/body")

def independently_pinned_cut_controls(cuts, roster, source):
    independently_pinned_cut_rows(cuts,source)
    for key,value in (("go_signature","func()"),("go_start",CUT_PINS[0]["start"]+1),
                      ("body_sha256","0"*64),("declaration_sha256","0"*64)):
        forged=[dict(row) for row in cuts]
        i=next(i for i,row in enumerate(forged) if row["id"]==CUT_PINS[0]["id"])
        forged[i][key]=value
        # Both prior compiler receipt copies are forged consistently.
        forged_roster=dict(roster);forged_roster[forged[i]["id"]]=dict(forged[i])
        need(all(forged_roster[row["id"]]==row for row in forged),"invalid same-row control")
        try:
            independently_pinned_cut_rows(forged,source)
        except ProbeError:
            continue
        raise ProbeError("independent cut pin accepted consistent forged "+key)

def verified_private_ir(focus,root,cutmap,root_sites):
    ir=focus.get("root_cut_local_ir")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and
         ir.get("root")==ORIGINAL_ID and ir.get("declaration")==root and
         ir.get("startup_expanded") is False and ir.get("emission_authority") is False and
         ir.get("provider_authority") is False,"different actual private cut IR scope")
    if ir.get("status")=="refused":
        need(isinstance(ir.get("failure"),str) and ir["failure"] and not ir.get("calls") and not ir.get("fields") and not ir.get("instruction_rows"),
             "partial rejected private IR presented as verified")
        return {"status":"refused","reason":ir["failure"]}
    need(ir.get("status")=="local_ir_checked" and not ir.get("failure"),"different actual private root IR status")
    for key,limit in (("type_rows",4096),("blocks",1024),("instructions",8192),("values",8192),("places",4096)):
        need(type(ir.get(key)) is int and 0<ir[key]<=limit,"invalid private IR extent: "+key)
    need(len(ir.get("instruction_rows",[]))==ir["instructions"] and len(ir.get("value_rows",[]))==ir["values"] and
         len(ir.get("place_rows",[]))==ir["places"] and len(ir.get("formal_rows",[]))==1 and
         ir["formal_rows"][0]["type"]=="*treedb.dev/internal/tree.Iterator","different complete actual private IR rows")
    ins={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    need(len(ins)==ir["instructions"],"duplicate private instruction geometry")
    values={r["id"]:r for r in ir["value_rows"]}
    places={r["id"]:r for r in ir["place_rows"]}
    need(len(values)==ir["values"] and len(places)==ir["places"],"duplicate private physical IR rows")
    calls=ir.get("calls")
    expected={row["site"]["go_start"]:row["site"] for row in root_sites if row.get("boundary")=="explicit_root_cut"}
    need(isinstance(calls,list) and len(calls)==len(expected)==6,"different physical cut invocation census")
    for row in calls:
        site=row["site"];start=site["go_start"]
        need(expected.pop(start,None)==site and row["declaration"]==cutmap[site["target"]] and
             type(row["instance"]) is int and row["instance"]>0 and type(row["symbol"]) is int and row["symbol"]>0,
             "different verified actual physical cut site/declaration")
        call=ins.get((row["block"],row["instruction"]))
        need(call is not None and call["op"]=="call" and call["inputs"]==row["inputs"] and call["results"]==row["results"],
             "different actual cut physical instruction")
        if site["kind"]=="direct_method":
            need(row.get("method_value") in values and row.get("receiver_value") in values and call.get("callee")==row["method_value"],
                 "different actual method receiver/physical callable")
        else:
            need(call.get("instance")==row["instance"] and call.get("symbol")==row["symbol"] and not row.get("method_value"),
                 "different actual cut function symbol")
    need(not expected,"missing physical actual cut call")
    alias=ir.get("slice_element_alias")
    need(isinstance(alias,dict) and alias.get("index_place") in places and alias.get("address_value") in values and
         type(alias.get("local")) is int and alias["local"]>0,"missing actual stack-index alias receipt")
    fields=ir.get("fields")
    need(isinstance(fields,list) and len(fields)>0 and all(r.get("place") in places for r in fields),
         "missing actual checked field place census")
    names={r["name"] for r in fields}
    need({"stack","Index","Node","valid","keyValid","leafState","count","currKey","flags","currPtr","currVal","ptrOK","valOK","end","reverse","leafEndBound","leafSamePageSteps","prefetchArmed","includeTombstones","mode","err","index"}<=names,
         "missing original actual iterator state representation")
    need(ir.get("operations",{}).get("store",0)>0 and ir["operations"].get("method_ref")==5 and
         len(ir.get("returns",[]))>0,"different actual mutable root operation census")
    return {"status":"local_ir_checked","types":ir["type_rows"],"blocks":ir["blocks"],"instructions":ir["instructions"],
            "values":ir["values"],"places":ir["places"],"fields":len(fields),"state_field_names":sorted(names),
            "typed_cut_calls":len(calls),"slice_element_alias":alias,"operations":ir["operations"],
            "receipt_sha256":sha(json.dumps(ir,sort_keys=True,separators=(",",":")).encode())}

def verified_focus(checked, receipt, source, local_pins):
    rows=checked["packages"]
    root=checked_original_declaration(rows,receipt)
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ORIGINAL_ID and not focus.get("local_body_requested") and not focus.get("local_body") and
         focus.get("root_cuts_only") is True and focus.get("root_cut_local_ir_requested") is True and focus.get("complete_direct_static_census") is False and
         isinstance(focus.get("complete_root_cut_census",False),bool),"different exact source-only immediate root focus")
    bodies,sites,cuts=focus.get("bodies"),focus.get("sites"),focus.get("cut_declarations",[])
    need(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=2048 and len(cuts)<=len(sites),
         "invalid bounded actual focus rows")
    for key,limit in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
        need(type(focus.get(key)) is int and 0<=focus[key]<=limit,"invalid actual focus budget: "+key)
    if not focus.get("complete_root_cut_census",False):
        need(focus.get("status") in ("incomplete","root_unavailable") and isinstance(focus.get("failure"),str) and
             focus["failure"] and not bodies and not sites and not cuts,"incomplete focus presented as graph")
        return {"complete":False,"status":focus["status"],"reason":focus["failure"],
                "root_independently_source_checked":root is not None,"indexed_owners":focus["indexed_owners"],
                "indexed_declarations":focus["indexed_declarations"],"visited_nodes":focus["visited_nodes"]}
    need(root is not None and focus.get("status")=="complete_root_cut_census" and not focus.get("failure") and
         bodies==[root],"different exact complete root focus")
    decls={}
    for package in rows:
        for row in package.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual declaration across checked roster")
            decls[row["id"]]=row
    bodymap={}
    local_files={}
    # Rebind every local focused body and site to the independently
    # selected pinned original bytes, not just to its compiler row.
    def actual_local(row):
        name=row["go_file"]
        if name not in local_pins:
            return None # externally authenticated archive logical identity
        need(local_pins[name]==row["go_sha256"],"focused local row differs from independently selected pin")
        raw=local_files.get(name)
        if raw is None:
            raw=under(source,name).read_bytes()
            need(len(raw)<=8*1024*1024 and sha(raw)==row["go_sha256"],"different selected local focused file bytes")
            local_files[name]=raw
        return raw
    def verify_local_body(body):
        raw=actual_local(body)
        owner_name=body["id"].split(":",1)[1].split("#",1)[0]
        if owner_name=="treedb.dev" or owner_name.startswith("treedb.dev/"):
            need(raw is not None,"focused original body missing exact selected local file")
        if raw is not None:
            start,end=body["go_start"],body["go_end"]
            need(type(start) is int and type(end) is int and 0<=start<end<=len(raw) and sha(raw[start:end])==body["declaration_sha256"],"different actual local focused body extent")
    verify_local_body(root)
    bodymap[root["id"]]=root
    cutmap={}
    for cut in cuts:
        need(cut["id"] not in cutmap and decls.get(cut["id"])==cut and cut.get("go_signature") and
             cut.get("declaration_sha256") and cut.get("status") in ("source_checked_unprobed","bodyless_source_checked_unprobed"),
             "different exact checked direct cut declaration")
        verify_local_body(cut)
        cutmap[cut["id"]]=cut
    need(list(cutmap)==sorted(cutmap),"unstable checked direct cut declaration roster")
    independently_pinned_cut_controls(cuts,decls,source)
    observed_root={}
    physical_sites=set()
    boundaries={}
    used_cuts=set()
    for item in sites:
        site=item["site"];owner=bodymap.get(site.get("owner"))
        start,end=site.get("go_start"),site.get("go_end")
        need(owner is not None and type(start) is int and type(end) is int and owner["go_start"]<=start<end<=owner["go_end"] and
             site.get("go_file")==owner["go_file"] and site.get("go_sha256")==owner["go_sha256"] and
             isinstance(site.get("call_sha256"),str) and re.fullmatch(r"[0-9a-f]{64}",site["call_sha256"]),
             "different actual checked source site or owner extent")
        physical=(site["go_file"],start,end)
        need(physical not in physical_sites,"duplicate physical checked source site")
        physical_sites.add(physical)
        raw=actual_local(site)
        if raw is not None:
            need(end<=len(raw) and sha(raw[start:end])==site["call_sha256"],"different actual local focused call bytes")
        boundary=item.get("boundary","")
        need(isinstance(boundary,str),"invalid source boundary")
        if boundary:
            boundaries[boundary]=boundaries.get(boundary,0)+1
        target=site.get("target")
        kind=site.get("kind")
        if target:
            need(target in cutmap and kind in ("direct_method","direct_function") and boundary in ("explicit_root_cut","nested_closure","go_invocation","defer_invocation","generic_body","bodyless_source"),
                 "direct target lacks exact checked cut declaration/reason")
            used_cuts.add(target)
            if boundary=="explicit_root_cut":
                need(site.get("invocation")=="call" and not site.get("generic") and not site.get("closure_depth") and
                     cutmap[target].get("status")=="source_checked_unprobed" and not cutmap[target].get("generic"),"different ordinary explicit source cut")
        elif kind in ("direct_method","direct_function","opaque_callable"):
            need(boundary in ("selected_owner_unavailable","opaque_package"),"unresolved callable missing explicit boundary")
        if owner["id"]==ORIGINAL_ID:
            need(start not in observed_root and site.get("invocation")=="call" and not site.get("closure_depth") and not site.get("generic"),
                 "unexpected original call shape")
            observed_root[start]=item
    need(list(observed_root)==[start for start,_,_ in SITES],"different exact original Next checked call traversal order")
    # Independently inspected original Go1.26.3 selected file declaration
    # order: Node SearchLeaf is ordinal44, combinedLeafKeyState advanceOne
    # and Iterator loadCurrent ordinal8. Named methods are collected in
    # checked file/declaration order; value receivers here are addressable.
    method_receivers={"SearchLeaf":("treedb.dev/internal/node.Node",44,False),
                      "advanceOne":("treedb.dev/internal/tree.combinedLeafKeyState",8,False),
                      "loadCurrent":("*treedb.dev/internal/tree.Iterator",8,True)}
    for start,end,raw in SITES:
        item=observed_root[start];site=item["site"]
        need(site["go_end"]==end and site["call_sha256"]==sha(raw),"different actual original Next call extent/hash")
        name=raw.split(b"(",1)[0].rsplit(b".",1)[-1].decode()
        kind=site.get("kind")
        if name in ("panic","len"):
            need(kind=="builtin" and site.get("target_name")==name and not site.get("target") and not item.get("boundary") and not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),"different original builtin call")
        elif name in ("int","uint16"):
            need(kind=="conversion" and not site.get("target") and not item.get("boundary") and not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),"different original scalar conversion")
        else:
            need(site.get("target_name")==name and kind==("direct_method" if name in method_receivers else "direct_function"),"different selected original callable")
            if name in method_receivers:
                selection=site.get("selection")
                recv,ordinal,indirect=method_receivers[name]
                need(isinstance(selection,list) and selection==[ordinal] and type(selection[0]) is int and
                     site.get("receiver")==recv and site.get("selection_indirect",False) is indirect,"different exact original direct method selection geometry")
            else:
                need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"unexpected method selection for original direct function")
    expected_targets={"SearchLeaf":"go.method/v1:treedb.dev/internal/node#Node.SearchLeaf",
                      "advanceOne":"go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne",
                      "compareTreeKey":"go.func/v1:treedb.dev/internal/tree#compareTreeKey",
                      "loadCurrent":"go.method/v1:treedb.dev/internal/tree#Iterator.loadCurrent"}
    actual_counts={}
    for item in observed_root.values():
        site=item["site"];name=site.get("target_name")
        if name in expected_targets:
            need(site.get("target")==expected_targets[name] and item.get("boundary")=="explicit_root_cut","different actual original direct checked cut declaration")
            actual_counts[name]=actual_counts.get(name,0)+1
    need(actual_counts=={"SearchLeaf":1,"advanceOne":1,"compareTreeKey":1,"loadCurrent":3} and
         used_cuts==set(cutmap)==set(expected_targets.values()),"incomplete exact actual direct cut correspondence")
    local=verified_private_ir(focus,root,cutmap,list(observed_root.values()))
    return {"private_ir":local,"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":1,"sites":len(sites),
            "boundaries":boundaries,"root_calls":list(observed_root.values()),"cut_declarations":cuts,
            "root_independently_source_checked":True,"transitive_graph_complete":False}

def verified_admission_counts(admission, selection, receipt, reject,source):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         not admission.get("diagnostic_local_fragment") and not admission.get("diagnostic_fragment_only_stop") and
         not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and admission.get("diagnostic_focus_cut_local_ir") is True and admission.get("typecheck_started") is False and
         admission.get("selected_package_rows") == selection["package_count"] and
         admission.get("external_module_pins") == selection["external_module_count"] and
         admission.get("external_package_rows") == selection["external_package_rows"],
         "different actual archive admission stage or profile counts")
    verify_external_pins(admission.get("selected_source_input"), selection, receipt, diagnostic=True)
    modules, packages = admission.get("modules"), admission.get("packages")
    need(isinstance(modules, list) and isinstance(packages, list), "missing actual archive admission status roster")
    need([(row["path"], row["version"], row["language"]) for row in modules] ==
         [(pin["Path"], pin["Version"], pin["Language"]) for pin in selection["external_pins"]],
         "different actual module admission status roster")
    verify_admission_package_files(packages, selection)
    need([row["package"] for row in packages]==sorted(row["import"] for row in selection["roster"] if not row["standard"]),
         "different actual ordered preflight package roster")
    for row in modules:
        need(row["status"] in ("refused", "manifest_authenticated"), "unknown ordinary module admission status")
        if row["status"] == "manifest_authenticated":
            pin = next(x for x in selection["external_pins"] if x["Path"] == row["path"])
            manifest = row.get("manifest") or {}
            need(row.get("archive_h1") == pin["Sum"] and row.get("go_mod_sha256") and
                 manifest.get("sha256") == row["go_mod_sha256"] and manifest.get("language") == pin["Language"],
                 "manifest-authenticated module has no matching physical receipt")
    for row in packages:
        need(row["status"] in ("blocked_by_module", "refused", "source_preflight_checked"),
             "unknown ordinary package admission status")
    module_failures, package_groups = verified_refusal_census(modules, packages)
    observed = {"state": "measured_archive_source_preflight", "module_status_counts": status_counts(modules, "status"),
                "package_status_counts": status_counts(packages, "status"),
                "typecheck_started": admission.get("typecheck_started") is True,
                "module_failures": module_failures, "package_refusal_groups": package_groups}
    checked = admission.get("diagnostic_checked_source")
    first=next((row for row in modules if row["status"]=="refused"),None)
    if first is None:
        first=next((row for row in packages if row["status"]=="refused"),None)
    need(isinstance(checked,dict),"missing explicit checked-source receipt")
    if admission.get("diagnostic_focus_cuts_only_stop") is True:
        need(first is None and reject.get("detail")=="explicit root cuts-only checked source report stop" and
             all(row["status"]=="manifest_authenticated" for row in modules) and all(row["status"]=="source_preflight_checked" for row in packages),
             "different explicit clean source-only cut stop")
        observed["preflight_refused"]=False
    else:
        need(first is not None and first.get("failure")==reject.get("detail"),"missing exact first ordered preflight refusal")
        observed["preflight_refused"]=True
    if checked is not None:
        rows = verify_compact_checked_census(checked, selection)
        need(checked.get("schema") == "go2rust-archive-diagnostic-checked-source/v1" and
             isinstance(rows, list) and isinstance(checked.get("diagnostic_roster_complete"), bool) and
             isinstance(checked.get("typechecked_packages"), int) and checked["typechecked_packages"] >= 0 and
             isinstance(checked.get("checked_declarations"), int) and checked["checked_declarations"] >= 0,
             "invalid diagnostic checked-source roster")
        observed["diagnostic_census_only"] = True
        observed["diagnostic_roster_complete"] = checked["diagnostic_roster_complete"]
        if not checked["diagnostic_roster_complete"]:
            observed["diagnostic_checked_source_failure"] = checked["failure"]
        observed["diagnostic_typechecked_packages"] = checked["typechecked_packages"]
        observed["diagnostic_checked_declarations"] = checked["checked_declarations"]
        observed["focused_base_work"] = checked.get("focused_base_work")
        row = checked_original_declaration(rows, receipt)
        if row is not None:
            observed["original_checked_only"] = {"id": row["id"], "go_file": row["go_file"],
                                                  "go_start": row["go_start"], "go_end": row["go_end"],
                                                  "status": row["status"]}
        if checked["diagnostic_roster_complete"]:
            observed["focused_source_calls"]=verified_focus(checked,receipt,source,selection["local_source_pins"])
        else:
            need(not checked.get("focused_source_calls"),"incomplete checked roster reported focus")
    return observed

def verified_compiler_refusal(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest
    report["compiler_stage"]=typed.get("stage")
    need(typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and
         typed.get("scope")=="selected" and typed.get("normal_failure")==reject and typed.get("stage")=="source" and
         reject.get("code")=="typed-ir-source" and typed.get("archived_source_input") is None and typed.get("graph_state")=="not_built" and typed.get("functions")==[] and typed.get("override_candidates")==[] and
         isinstance(typed.get("archive_source_admission"),dict),"nonqualifying source refusal stage")
    report["archive_admission"]=verified_admission_counts(typed["archive_source_admission"],selection,receipt,reject,source)
    admission=report["archive_admission"]
    focus=admission.get("focused_source_calls")
    if focus and focus["complete"]:
        if focus.get("private_ir",{}).get("status")=="local_ir_checked":
            return "original_next_private_root_ir_verified"
        return "original_next_private_root_ir_refused"
    return "original_next_source_boundary_observed_no_complete_root_cuts"

def bounded_summary_text(value, limit=2048):
    value = value if isinstance(value, str) else ""
    raw = value.encode("utf-8")
    if len(raw) <= limit:
        return value
    return {"bytes": len(raw), "sha256": sha(raw), "omitted": True}

def summary_rejection(report):
    reject = report.get("first_reject")
    if not isinstance(reject, dict):
        return None
    detail = reject.get("detail", "")
    raw = detail.encode("utf-8") if isinstance(detail, str) else b""
    return {"code": bounded_summary_text(reject.get("code"), 64), "path": bounded_summary_text(reject.get("path"), 1024),
            "line": reject.get("line") if type(reject.get("line")) is int else None,
            "column": reject.get("column") if type(reject.get("column")) is int else None,
            "detail_bytes": len(raw), "detail_sha256": sha(raw)}

def summary_reason(report):
    reject = report.get("first_reject")
    if isinstance(reject, dict) and report.get("outcome") != "probe_integrity_or_operation_failure":
        return bounded_summary_text(reject.get("detail", ""))
    return bounded_summary_text(report.get("first_reason", ""))

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-tree-iterator-next-private-root-ir/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        report["original"] = receipt
        report["reachability_additions"] = {path:sha(raw) for path,raw in ADDITIONS.items()}
        need(not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        for path,data in ADDITIONS.items():
            with (source / path).open("xb") as handle:
                handle.write(data)
        full_custody(source, receipt)
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        env = {
            "PATH": os.environ["PATH"],
            "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
            "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
            "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
            "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
            "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": "",
            "LC_ALL": "C", "TZ": "UTC",
        }
        actual_root=call([go,"env","GOROOT"],source,env,120)
        need(actual_root.returncode==0 and actual_root.stdout.strip() and not actual_root.stderr,"actual pinned Go root unavailable")
        stock_root=Path(actual_root.stdout.strip().decode()).resolve(strict=True)
        need((stock_root/"bin/go").resolve(strict=True)==go,"different actual selected stock Go toolchain")
        chosen_go = shutil.which("go", path=env["PATH"])
        need(chosen_go is not None and Path(chosen_go).resolve(strict=True) == go, "compiler Go path differs from checked tool")
        keys = ["GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "GOTOOLCHAIN",
                "GOPROXY", "GOSUMDB", "GOWORK", "GOENV"]
        version = call([go, "env", "-json", *keys], source, env, 120)
        report["profile_command"] = save(version, out, "profile")
        need(version.returncode == 0, "actual Go profile unavailable")
        profile = json.loads(version.stdout)
        # Go 1.26.3 envcmd reports cfg.EnvFile() as an empty path when
        # the process GOENV is explicitly off; the launch env above stays off.
        expected_profile = {"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
                            "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "local",
                            "GOPROXY": "off", "GOSUMDB": "off", "GOWORK": "off", "GOENV": ""}
        need(isinstance(profile, dict), "different actual profile JSON shape")
        # Measurement-only: preserve strict equality and the exact
        # requested configuration. Expose only the fixed public profile
        # fields; never print an unexpected path, URL, or other value.
        def public_profile_value(key, value):
            if value is None:
                return None
            if key in {"GOPROXY", "GOSUMDB", "GOWORK", "GOENV"}:
                return value if value in ("", "off") else "<non-off-value>"
            if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9_.+-]{0,40}", value):
                return "<noncanonical-value>"
            return value
        observed = {key: public_profile_value(key, profile.get(key)) for key in expected_profile}
        report["profile_observed"] = observed
        report["profile_expected"] = expected_profile
        report["profile_unexpected_key_count"] = len(set(profile) - set(expected_profile))
        need(profile == expected_profile, "different actual ordinary cache-only profile: " +
             json.dumps({"expected": expected_profile, "observed": observed,
                         "unexpected_key_count": report["profile_unexpected_key_count"]}, sort_keys=True))
        report["profile"] = profile
        # The compiler always keeps its cache-only policy. Only this
        # separately authorized setup obtains pinned module source from
        # the ordinary public Go proxy/checksum service, no direct VCS.
        setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        downloaded = call([go, "mod", "download", "-json"], source, setup, 900)
        report["cache_setup"] = save(downloaded, out, "cache")
        full_custody(source, receipt)
        if downloaded.returncode != 0:
            # A failed setup has no verified pinned checksum receipt. Never
            # classify it as an ordinary checked-source blocker, regardless
            # of the text of a downloader or checksum error.
            reason = downloaded.stderr.decode(errors="replace")
            if not reason:
                try:
                    reason = next((row["Error"] for row in stream_json(downloaded.stdout) if row.get("Error")), "")
                except (ProbeError, ValueError, UnicodeDecodeError):
                    reason = downloaded.stdout.decode(errors="replace")
            report["cache_setup_failure_detail"] = reason
            raise ProbeError("module cache setup failed before verified pinned checksum receipts")
        pins = {tuple(line.split()) for line in (source / "go.sum").read_text().splitlines()}
        need(all(len(pin) == 3 for pin in pins), "invalid pinned Go checksum rows")
        cache_rows = []
        for row in stream_json(downloaded.stdout):
            path, version = row.get("Path"), row.get("Version")
            need(isinstance(path, str) and isinstance(version, str) and not row.get("Error"),
                 "invalid actual module cache receipt")
            for file_key, sum_key, pinned_version in (
                ("Zip", "Sum", version), ("GoMod", "GoModSum", version + "/go.mod")
            ):
                digest = row.get(sum_key)
                if row.get(file_key) or digest:
                    need(isinstance(digest, str) and (path, pinned_version, digest) in pins,
                         f"downloaded module receipt is absent from pinned go.sum: {path}@{pinned_version}")
            zip_relative = None
            if row.get("Zip"):
                cache = physical(Path(env["GOMODCACHE"]), directory=True)
                selected_zip = physical(Path(row["Zip"]))
                need(selected_zip.is_relative_to(cache), "downloaded pinned ZIP outside selected private cache")
                zip_relative = selected_zip.relative_to(cache).as_posix()
            cache_rows.append({"path": path, "version": version, "zip_relative": zip_relative,
                               "sum": row.get("Sum", ""), "go_mod_sum": row.get("GoModSum", "")})
        report["cache_modules"] = cache_rows
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-next-source-probe"],
                      source, env, 900)
        report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            report["outcome"] = "go_list_blocked"
            report["first_reason"] = listed.stderr.decode(errors="replace")
            return exit_code
        report["selection"] = selected_package(stream_json(listed.stdout), source)
        report["selected_local_tree"] = verify_selected_local_tree(source, report["selection"]["local_source_pins"])
        project, diagnostics = out / "generated", out / "diagnostics.json"
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-iterator-next-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-cut-local-ir", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        if translated.returncode != 0:
            reject = first_reject(translated)
            report["first_reject"] = reject
            report["first_reason"] = translated.stderr.decode(errors="replace")
            need(translated.returncode == 2 and reject is not None and not project.exists() and not project.is_symlink(),
                 "unexpected source probe failure or partial output")
            report["outcome"] = verified_compiler_refusal(diagnostics,reject,report["selection"],receipt,report,source)
            exit_code = 0 if report["outcome"]=="original_next_private_root_ir_verified" else 1
            return exit_code
        raise ProbeError("ordinary source unexpectedly emitted output; this dedicated proof is non-emitting only")
    except (ProbeError, OSError, ValueError, KeyError, subprocess.TimeoutExpired, zipfile.BadZipFile, RuntimeError) as error:
        report["outcome"] = "probe_integrity_or_operation_failure"
        report["first_reason"] = str(error)
        return exit_code
    finally:
        (out / "RESULT.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
        selection = report.get("selection") or {}
        admission = report.get("archive_admission") or {}
        # Separate bounded records prevent a single huge runner-log line
        # while retaining all verified module rows and distinct exact
        # package refusal groups in this fresh source-only measurement.
        for row in admission.get("module_failures", []):
            print(json.dumps({"archive_module_refusal": row}, sort_keys=True))
        for row in admission.get("package_refusal_groups", []):
            print(json.dumps({"archive_package_refusal_group": row}, sort_keys=True))
        admission_summary = {key: value for key, value in admission.items()
                             if key not in ("module_failures", "package_refusal_groups")}
        if admission:
            admission_summary["module_failure_records"] = len(admission.get("module_failures", []))
            admission_summary["package_refusal_group_records"] = len(admission.get("package_refusal_groups", []))
        print(json.dumps({"outcome": report["outcome"], "result_sha256":sha((out/"RESULT.json").read_bytes()), "native_original_executed": False,
                          "rust_application_built_or_executed": False,
                          "archive_source_module_limit": 24,
                          "selected_package_rows": selection.get("package_count"),
                          "selected_external_module_pins": selection.get("external_module_count"),
                          "selected_external_package_rows": selection.get("external_package_rows"),
                          "max_selected_external_owner_package_rows": selection.get("max_external_owner_package_rows"),
                          "compiler_stage": report.get("compiler_stage"),
                          "diagnostics_bytes": report.get("diagnostics_bytes"),
                          "diagnostics_max_bytes": report.get("diagnostics_max_bytes"),
                          "diagnostics_sha256": report.get("diagnostics_sha256"),
                          "archive_admission": admission_summary or None,
                          "located_original_emission": report.get("generated_original") is not None,
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
