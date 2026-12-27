#!/usr/bin/env python3
"""Fresh pinned original valuelog method source-only local IR observation."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import struct
import subprocess
import sys
import tempfile
import zipfile

PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL = "internal/valuelog/vptr_summary.go"
ORIGINAL_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
VALUEPTR_FILE = "engine/page/page.go"
VALUEPTR_FILE_BLOB = "fa4c8cffe1867a3d27013114be62233a4c87cce7"
NOMINAL_TYPES = [
    ("treedb.dev/internal/valuelog.LeafFrameValuePtrEntry", ORIGINAL, 746, 826, "8052f697b71ff58a422497527a1e60db8aa74880"),
    ("treedb.dev/internal/valuelog.LeafFrameValuePtrSummary", ORIGINAL, 1233, 1397, "08fc43bfc4add77487b13c62608d814ef02ce4f4"),
    ("treedb.dev/engine/page.ValuePtr", VALUEPTR_FILE, 2137, 2206, "739a273e382ebf5999e964f7f2e0895255a6af1b"),
]
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
DECL_START, DECL_END = 1730, 2175
DECL_BLOB = "e573bddc76578a896f745b75b2283ee35f5ffa3e"
ORIGINAL_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.MayReferenceAny"
ORIGINAL_CALL_START, ORIGINAL_CALL_END = 1965, 2013
ORIGINAL_CALL_BYTES = b"slices.BinarySearch(s.DistinctFileIDs, singleID)"
SITES = [(1846, 1868, b"len(s.DistinctFileIDs)", "", "len", "builtin", False, ""),
         (1965, 2013, ORIGINAL_CALL_BYTES, "slices", "BinarySearch", "opaque_callable", True, "opaque_package"),
         (2036, 2044, b"len(ids)", "", "len", "builtin", False, "")]
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-mayreference-fragment-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    var summary *valuelog.LeafFrameValuePtrSummary
    _ = summary.MayReferenceAny(300, nil)
}
"""
COMPILER_PARENT = "cf5f76de10cfe4418283fdd2d47bc8ebaf644c5f"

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
    need(git(source, "rev-parse", "HEAD").strip().decode() == PIN, "wrong original commit")
    need(git(source, "rev-parse", "HEAD^{tree}").strip().decode() == TREE, "wrong original tree")
    data = physical(source / ORIGINAL).read_bytes()
    mod = physical(source / "go.mod").read_bytes()
    summ = physical(source / "go.sum").read_bytes()
    need(len(data) == 17624 and git_blob(data) == ORIGINAL_BLOB, "different original vptr_summary.go bytes")
    need(git_blob(mod) == MOD_BLOB and git_blob(summ) == SUM_BLOB, "different pinned Go module manifests")
    need(git_blob(data[DECL_START:DECL_END]) == DECL_BLOB, "different original declaration bytes")
    page = physical(source / VALUEPTR_FILE).read_bytes()
    need(len(page) == 11054 and git_blob(page) == VALUEPTR_FILE_BLOB, "different original ValuePtr source file")
    type_sources = []
    for name, path, start, end, blob in NOMINAL_TYPES:
        raw = data if path == ORIGINAL else page
        decl = raw[start:end]
        need(git_blob(decl) == blob, "different exact original nominal type declaration bytes")
        type_sources.append({"go_type":name,"go_file":path,"go_start":start,"go_end":end,
                             "declaration_git_blob":blob,"declaration_sha256":sha(decl),"file_git_blob":git_blob(raw)})
    need(all(data[start:end] == body for start, end, body, *_ in SITES), "different exact original call bytes")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") in (
        b"", b"?? cmd/rg-valuelog-mayreference-fragment-source-probe/main.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(data[DECL_START:DECL_END]),
            "nominal_type_sources": type_sources,
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-valuelog-mayreference-fragment-source-probe/main.go\n",
         "different declared reachability-only additions")
    for path, want in ((COMMAND, COMMAND_BYTES),):
        need(physical(source / path).read_bytes() == want, f"different reachability wrapper bytes: {path}")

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
    native = by.get("treedb.dev/internal/valuelog")
    entry = by.get("treedb.dev/cmd/rg-valuelog-mayreference-fragment-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-mayreference-fragment-source-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    valuelog_go_files = native.get("GoFiles") or []
    need("vptr_summary.go" in valuelog_go_files, "actual original declaration file not selected")
    need(entry.get("Name") == "main" and entry.get("GoFiles") == ["main.go"], "different selected command source")
    need("treedb.dev/internal/valuelog" in (entry.get("Imports") or []), "missing actual wrapper import")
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
    need(ORIGINAL in local_source_pins and local_source_pins.get(COMMAND) == sha(COMMAND_BYTES),
         "missing exact original/selected command pins")
    return {"package_count": len(by), "external_module_count": len(pins),
            "external_package_rows": external_rows,
            "max_external_owner_package_rows": max((len(pin["Packages"]) for pin in pins), default=0),
            "external_pins": pins, "local_source_pins": local_source_pins,
            "valuelog_go_files": valuelog_go_files, "roster": roster}

def verify_selected_local_tree(source, pins, *, tree=PIN, additions=None):
    # Independently join every selected main-module Go file to its exact
    # tracked regular Git blob, except the declared source-selection command.
    # No ignored filesystem-only source can borrow the compiler's own hash.
    additions = {COMMAND: COMMAND_BYTES} if additions is None else additions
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

def require_preflight_checked_census(checked, modules, packages):
    preflight_refused = any(row.get("status") == "refused" for row in modules) or any(
        row.get("status") in ("refused", "blocked_by_module") for row in packages)
    if preflight_refused:
        need(isinstance(checked, dict) and checked.get("diagnostic_roster_complete") is True,
             "preflight refusal lacks complete independent compact checked-source census")
    return preflight_refused

def checked_original_declaration(rows, receipt):
    owner = next((row for row in rows if row.get("package") == "treedb.dev/internal/valuelog"), None)
    if owner is None or owner.get("status") != "source_typechecked":
        return None
    matches = [decl for decl in owner.get("declarations") or [] if decl.get("go_file") == ORIGINAL and
               decl.get("go_start") == DECL_START and decl.get("go_end") == DECL_END]
    need(len(matches) == 1, "source-typechecked valuelog lacks exact one pinned original declaration")
    row = matches[0]
    need(row.get("id") == ORIGINAL_ID and row.get("go_sha256") == receipt["go_sha256"] and
         row.get("declaration_sha256") == receipt["declaration_sha256"] and
         row.get("status") == "source_checked_unprobed", "different exact pinned original declaration identity")
    return row

def source_span(row, start, end):
    span = row.get("span") or {}
    return span.get("known") is True and span.get("go_start") == start and span.get("go_end") == end


def one(rows, reason):
    need(len(rows) == 1, reason)
    return rows[0]


def verified_focus(checked, receipt):
    focus = checked.get("focused_source_calls")
    need(isinstance(focus, dict) and focus.get("schema") == "go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root") == ORIGINAL_ID and focus.get("complete_direct_static_census") is True and
         focus.get("local_body_requested") is True and focus.get("status") == "complete_static_census" and
         not focus.get("failure") and len(focus.get("bodies") or []) == 1 and
         len(focus.get("sites") or []) == len(SITES) and focus.get("indexed_owners") == 1 and
         0 < focus.get("indexed_declarations", 0) <= 4096 and 0 < focus.get("visited_nodes", 0) <= 100000,
         "missing exact complete original method checked-source focus")
    body = focus["bodies"][0]
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and body == checked_row and body.get("role") == "method" and
         body.get("generic") is False, "focused method differs from complete checked declaration")
    for start, end, body_bytes, package, name, kind, generic, boundary in SITES:
        edge = one([edge for edge in focus["sites"] if edge.get("site", {}).get("go_start") == start],
                   "different exact method source call position")
        site = edge["site"]
        need(edge.get("boundary", "") == boundary and site.get("owner") == ORIGINAL_ID and
             site.get("kind") == kind and site.get("invocation") == "call" and not site.get("target") and
             site.get("target_package", "") == package and site.get("target_name") == name and
             bool(site.get("generic")) == generic and not site.get("closure_depth") and
             site.get("go_file") == ORIGINAL and site.get("go_sha256") == receipt["go_sha256"] and
             site.get("go_end") == end and site.get("call_sha256") == sha(body_bytes),
             "different exact method source call edge")
    return {"complete": True, "status": focus["status"], "root": ORIGINAL_ID, "bodies": 1,
            "sites": len(SITES), "opaque_boundary": "slices.BinarySearch",
            "opaque_call_start": ORIGINAL_CALL_START, "opaque_call_end": ORIGINAL_CALL_END}


def checked_local_body_identity(checked, receipt):
    focus = checked.get("focused_source_calls") or {}
    local = focus.get("local_body")
    need(isinstance(local, dict) and local.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root") == ORIGINAL_ID and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and local.get("status") == "local_ir_checked" and
         not local.get("failure"), "actual original method local IR was not verified")
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and len(focus.get("bodies") or []) == 1 and
         local.get("declaration") == checked_row == focus["bodies"][0],
         "verified local IR method differs from full checked source")
    values, places, instructions, returns, calls, formals, branches = (local.get(k) for k in
        ("value_rows", "place_rows", "instruction_rows", "returns", "calls", "formal_rows", "branches"))
    need(all(isinstance(x, list) for x in (values, places, instructions, returns, calls, formals, branches)) and
         0 < len(values) == local.get("values") <= 8192 and 0 < len(places) == local.get("places") <= 8192 and
         0 < len(instructions) == local.get("instructions") <= 8192 and 0 < local.get("blocks", 0) <= 256 and
         len(returns) > 0 and len(calls) == 1 and len(formals) == 2,
         "different complete method IR receipt extent")
    value_by_id = {row["id"]: row for row in values}
    place_by_id = {row["id"]: row for row in places}
    need(set(value_by_id) == set(range(1, len(values)+1)) and set(place_by_id) == set(range(1, len(places)+1)),
         "different exact method IR value or place IDs")
    receiver = local.get("receiver")
    need(isinstance(receiver, dict) and receiver.get("index") == -1 and receiver.get("name") == "s" and
         receiver.get("type") == "*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and
         source_span(receiver, 1736, 1737), "different exact original typed receiver")
    for formal, index, name, typ, start, end in (
        (formals[0], 0, "singleID", "uint32", 1781, 1789),
        (formals[1], 1, "ids", "map[uint32]struct{}", 1798, 1801)):
        need(formal.get("index") == index and formal.get("name") == name and formal.get("type") == typ and
             source_span(formal, start, end), "different actual original checked formal")
    formal_symbols = [receiver.get("symbol")] + [row.get("symbol") for row in formals]
    need(all(type(x) is int and x > 0 for x in formal_symbols) and len(set(formal_symbols)) == 3,
         "different exact receiver/formal slot identity")
    counts, indices, producers = {}, {}, {}
    for ins in instructions:
        op, block, ix = ins.get("op"), ins.get("block"), ins.get("index")
        need(isinstance(op, str) and type(block) is int and 1 <= block <= local["blocks"] and
             type(ix) is int and ix == indices.get(block, 0) and
             all(v in value_by_id for v in ins.get("inputs", []) + ins.get("results", [])) and
             all(p in place_by_id for p in ins.get("places", [])), "invalid exact method IR instruction IDs")
        indices[block] = ix + 1
        counts[op] = counts.get(op, 0) + 1
        for v in ins["results"]:
            need(v not in producers, "nonunique physical method SSA definition")
            producers[v] = ins
    need(counts == local.get("operations"), "different exact method IR operation census")
    def slot_place(place_id, symbol):
        row = place_by_id.get(place_id) or {}
        return row.get("kind") == "symbol" and row.get("symbol") == symbol
    def load_slot(value, symbol):
        p = producers.get(value) or {}
        return p.get("op") == "load" and len(p.get("places") or []) == 1 and slot_place(p["places"][0], symbol)
    def receiver_place(place_id):
        seen = set()
        while place_id:
            need(place_id in place_by_id and place_id not in seen, "invalid method IR place ancestry")
            seen.add(place_id)
            row = place_by_id[place_id]
            if slot_place(place_id, formal_symbols[0]):
                return True
            if row.get("base") and load_slot(row["base"], formal_symbols[0]):
                return True
            place_id = row.get("parent")
        return False
    def field_read(value):
        p = producers.get(value) or {}
        for place_id in p.get("places") or []:
            row = place_by_id[place_id]
            if row.get("field_path") == [1] and receiver_place(place_id):
                return p.get("op") == "load" and value_by_id[value].get("type") == "[]uint32"
        return (p.get("field_path") == [1] and len(p.get("inputs") or []) == 1 and
                load_slot(p["inputs"][0], formal_symbols[0]) and value_by_id[value].get("type") == "[]uint32")
    # The receiver and read-only map formal cannot be mutably aliased by
    # direct source stores. Local range/found result stores are allowed.
    for ins in instructions:
        if ins["op"] == "store":
            need(ins.get("places") and all(place_by_id[p].get("kind") == "symbol" and
                 type(place_by_id[p].get("symbol")) is int and place_by_id[p]["symbol"] > 0 and
                 place_by_id[p]["symbol"] not in formal_symbols and not receiver_place(p) for p in ins["places"]),
                 "unexpected write through original receiver/formal/map or other nonlocal storage")
    stock = calls[0]
    focused_stock = one([edge["site"] for edge in focus["sites"] if edge["site"].get("target_name") == "BinarySearch"],
                        "missing exact opaque method call site")
    need(stock.get("site") == focused_stock and stock.get("type_args") == ["[]uint32", "uint32"] and
         stock.get("input_types") == ["[]uint32", "uint32"] and stock.get("result_types") == ["int", "bool"] and
         isinstance(stock.get("signature"), str) and stock["signature"] and
         type(stock.get("instance")) is int and stock["instance"] > 0,
         "different exact checked concrete opaque BinarySearch instance receipt")
    call = one([ins for ins in instructions if ins["op"] == "call" and
                source_span(ins, ORIGINAL_CALL_START, ORIGINAL_CALL_END)], "different physical opaque method call")
    need(counts.get("call") == 1 and call.get("instance") == stock["instance"] and len(call["inputs"]) == 2 and
         len(call["results"]) == 2 and field_read(call["inputs"][0]) and
         load_slot(call["inputs"][1], formal_symbols[1]) and
         value_by_id[call["results"][0]]["type"] == "int" and value_by_id[call["results"][1]]["type"] == "bool",
         "opaque instance operands/results differ from exact receiver field and scalar formal")
    nils = [ins for ins in instructions if ins["op"] == "is_nil"]
    receiver_nil = one([ins for ins in nils if source_span(ins, 1834, 1842)], "different exact receiver nil source operation")
    map_nil = one([ins for ins in nils if source_span(ins, 1898, 1908)], "different exact map nil source operation")
    need(len(nils) == 2 and all(ins.get("token") == "==" and len(ins["inputs"]) == 1 and len(ins["results"]) == 1
                                for ins in (receiver_nil, map_nil)) and
         load_slot(receiver_nil["inputs"][0], formal_symbols[0]) and
         load_slot(map_nil["inputs"][0], formal_symbols[2]),
         "missing actual receiver and map nil equality")
    lookup = one([ins for ins in instructions if ins["op"] == "map_lookup" and source_span(ins, 2124, 2131)],
                 "different actual map membership operation")
    need(counts.get("map_lookup") == 1 and not lookup["inputs"] and len(lookup["places"]) == 1,
         "different checked map lookup place")
    map_place = place_by_id[lookup["places"][0]]
    need(map_place.get("kind") == "index" and load_slot(map_place.get("base"), formal_symbols[2]) and
         map_place.get("index") in value_by_id and value_by_id[map_place["index"]]["type"] == "uint32" and
         len(lookup["results"]) == 2 and value_by_id[lookup["results"][1]]["type"] == "bool",
         "different actual typed comma-ok map membership")
    ranges = [ins for ins in instructions if ins["op"] == "range_init"]
    next_row = one([ins for ins in instructions if ins["op"] == "range_next"], "different actual range next")
    need(len(ranges) == 1 and len(ranges[0].get("inputs") or []) == 1 and field_read(ranges[0]["inputs"][0]) and
         len(ranges[0]["results"]) == 1 and next_row["inputs"] == ranges[0]["results"] and
         value_by_id[ranges[0]["results"][0]]["type"] == "range_state<[]uint32,int,uint32>" and
         len(next_row["results"]) == 3 and value_by_id[next_row["results"][0]]["type"] == "bool" and
         value_by_id[next_row["results"][1]]["type"] == "int" and value_by_id[next_row["results"][2]]["type"] == "uint32",
         "different actual readonly receiver slice range")
    def from_local_slot(value, original, name, consumer_block, consumer_index=None):
        if value == original:
            return True
        ins = producers.get(value) or {}
        if ins.get("op") != "load" or len(ins.get("places") or []) != 1 or ins.get("block") != consumer_block:
            return False
        p = place_by_id[ins["places"][0]]
        symbol = p.get("symbol")
        if p.get("kind") != "symbol" or p.get("name") != name or symbol in formal_symbols:
            return False
        stores = [row for row in instructions if row["op"] == "store" and
                  any(slot_place(pid, symbol) for pid in row.get("places") or [])]
        return (len(stores) == 1 and stores[0]["inputs"] == [original] and
                stores[0]["block"] == consumer_block and stores[0]["index"] < ins["index"] and
                (consumer_index is None or ins["index"] < consumer_index))
    need(from_local_slot(map_place["index"], next_row["results"][2], "id", lookup["block"], lookup["index"]),
         "map membership key does not derive from actual range item")
    for row in branches:
        need(type(row.get("block")) is int and 1 <= row["block"] <= local["blocks"] and
             len(row.get("targets") or []) == 2 and all(type(b) is int and 1 <= b <= local["blocks"] for b in row["targets"]) and
             len(row.get("inputs") or []) == 1 and row["inputs"][0] in value_by_id and
             value_by_id[row["inputs"][0]]["type"] in ("bool", "untyped bool"), "different typed conditional branch receipt")
    need(any(row["inputs"] == receiver_nil["results"] for row in branches) and
         any(row["inputs"] == map_nil["results"] for row in branches) and
         any(row["inputs"] == [next_row["results"][0]] for row in branches) and
         any(from_local_slot(row["inputs"][0], lookup["results"][1], "ok", row["block"]) for row in branches),
         "actual range and map membership results not consumed by conditional branches")
    found_return = one([row for row in returns if source_span(row, 2016, 2028)],
                       "missing exact original found return")
    found = call["results"][1]
    need(len(found_return.get("inputs") or []) == 1 and
         value_by_id[found_return["inputs"][0]]["type"] == "bool" and found_return.get("use_result_slots") is False and
         found_return["block"] == call["block"],
         "different exact returned BinarySearch found value")
    if found_return["inputs"] != [found]:
        ins = producers.get(found_return["inputs"][0]) or {}
        need(ins.get("op") == "load" and len(ins.get("places") or []) == 1, "found return not a physical local load")
        p = place_by_id[ins["places"][0]]
        symbol = p.get("symbol")
        need(p.get("kind") == "symbol" and p.get("name") == "found" and symbol not in formal_symbols,
             "found return does not read the exact local found slot")
        stores = [row for row in instructions if row["op"] == "store" and
                  any(slot_place(pid, symbol) for pid in row.get("places") or [])]
        need(len(stores) == 1 and stores[0]["inputs"] == [found] and
             stores[0]["block"] == call["block"] == ins["block"] == found_return["block"] and
             call["index"] < stores[0]["index"] < ins["index"], "found result not uniquely stored and returned in order")
    # Return only authenticated basic identities; this is not a complete
    # CFG or original source result. The actual caller always requires
    # the explicit full verified_local_body wrapper below.
    return (local, branches, returns, value_by_id, instructions, producers, load_slot, field_read, place_by_id, formal_symbols, counts, call, ranges, receiver_nil, map_nil, slot_place, next_row, from_local_slot, lookup, receiver, formals, stock, found_return)

def verified_local_body(checked, receipt):
    (local, branches, returns, value_by_id, instructions, producers, load_slot, field_read, place_by_id, formal_symbols, counts, call, ranges, receiver_nil, map_nil, slot_place, next_row, from_local_slot, lookup, receiver, formals, stock, found_return) = checked_local_body_identity(checked, receipt)
    # Independently authenticate the complete actual method CFG, ordered
    # short-circuit source fields, typed len operands/guards and every
    # literal/dynamic return. This is evidence validation only.
    jumps=local.get("jumps")
    need(isinstance(jumps,list) and len(jumps)>0, "missing exact method jump receipt")
    term_blocks=set()
    jump_to={}
    branch_by_value={}
    targets={}
    for row in branches:
        block=row["block"]
        need(block not in term_blocks and row["inputs"][0] not in branch_by_value,"duplicate actual conditional terminator")
        term_blocks.add(block);branch_by_value[row["inputs"][0]]=row;targets[block]=row["targets"]
    for row in jumps:
        block=row.get("block");target=row.get("target")
        need(type(block) is int and 1<=block<=local["blocks"] and block not in term_blocks and
             type(target) is int and 1<=target<=local["blocks"],"different exact actual jump terminator")
        term_blocks.add(block);jump_to[block]=target;targets[block]=[target]
    for row in returns:
        block=row.get("block")
        need(type(block) is int and 1<=block<=local["blocks"] and block not in term_blocks and
             row.get("use_result_slots") is False and len(row.get("inputs") or [])==1 and
             row["inputs"][0] in value_by_id,"different exact direct return terminator")
        term_blocks.add(block);targets[block]=[]
    need(term_blocks==set(range(1,local["blocks"]+1)) and all(1 not in xs for xs in targets.values()),
         "different complete root entry/terminator census")
    reached=set();todo=[1]
    while todo:
        block=todo.pop()
        if block not in reached:
            reached.add(block);todo.extend(targets[block])
    need(reached==term_blocks,"unreachable block in actual completed method receipt")
    def result(op):
        need(len(op.get("results") or [])==1,"different exact scalar result")
        return op["results"][0]
    def op_at(kind,start,end):
        return one([op for op in instructions if op["op"]==kind and source_span(op,start,end)],
                   "different exact method source physical "+kind)
    def branch_for(value):
        need(value in branch_by_value,"missing exact actual branch condition")
        return branch_by_value[value]
    def follows_jumps(start,target):
        seen=set()
        while start and start not in seen:
            if start==target:return True
            seen.add(start);start=jump_to.get(start)
        return False
    def scalar_constant(value,want):
        producer=producers.get(value) or {}
        if producer.get("op")=="convert" and len(producer.get("inputs") or [])==1:
            producer=producers.get(producer["inputs"][0]) or {}
        return producer.get("op")=="const" and producer.get("scalar_constant")==want
    def direct_slot_load(value,symbol,consumer,start,end):
        op=producers.get(value) or {}
        need(load_slot(value,symbol) and source_span(op,start,end) and op["block"]==consumer["block"] and op["index"]<consumer["index"],
             "different actual checked formal load block/order")
        return op
    def direct_field_load(value,consumer,start,end,receiver_start,receiver_end):
        op=producers.get(value) or {}
        need(field_read(value) and op.get("op")=="load" and len(op.get("places") or [])==1 and
             source_span(op,start,end) and op["block"]==consumer["block"] and op["index"]<consumer["index"],
             "different exact receiver descriptor load block/order")
        field=place_by_id[op["places"][0]]
        need(field.get("field_path")==[1] and source_span(field,start,end) and field.get("parent") in place_by_id,
             "different exact actual source receiver field place")
        ptr=place_by_id[field["parent"]]
        need(ptr.get("kind")=="deref" and ptr.get("base") in value_by_id,
             "different exact checked receiver dereference place")
        direct_slot_load(ptr["base"],formal_symbols[0],op,receiver_start,receiver_end)
        return op
    first_len=op_at("len",1846,1868)
    map_len=op_at("len",2036,2044)
    need(counts.get("len")==2 and len(first_len["inputs"])==len(map_len["inputs"])==1 and
         value_by_id[result(first_len)]["type"]==value_by_id[result(map_len)]["type"]=="int",
         "different exact original typed length operations")
    direct_field_load(first_len["inputs"][0],first_len,1850,1867,1850,1851)
    direct_slot_load(map_len["inputs"][0],formal_symbols[2],map_len,2040,2043)
    direct_field_load(call["inputs"][0],call,1985,2002,1985,1986)
    direct_slot_load(call["inputs"][1],formal_symbols[1],call,2004,2012)
    direct_field_load(ranges[0]["inputs"][0],ranges[0],2090,2107,2090,2091)
    direct_slot_load(receiver_nil["inputs"][0],formal_symbols[0],receiver_nil,1834,1835)
    direct_slot_load(map_nil["inputs"][0],formal_symbols[2],map_nil,1898,1901)
    first_empty=op_at("binary",1846,1873)
    map_empty=op_at("binary",2036,2049)
    wildcard=op_at("binary",1916,1929)
    for op,base in ((first_empty,first_len),(map_empty,map_len)):
        need(op.get("token")=="==" and len(op["inputs"])==2 and op["inputs"][0]==result(base) and
             scalar_constant(op["inputs"][1],"0") and base["block"]==op["block"] and base["index"]<op["index"],
             "different actual exact len==0 guard")
    need(wildcard.get("token")=="==" and len(wildcard["inputs"])==2 and scalar_constant(wildcard["inputs"][1],"0"),
         "different actual nil-map wildcard predicate")
    direct_slot_load(wildcard["inputs"][0],formal_symbols[1],wildcard,1916,1924)
    nil_branch=branch_for(result(receiver_nil))
    need(receiver_nil["block"]==1 and nil_branch["block"]==1 and nil_branch["targets"][1]==first_len["block"],
         "actual nil guard does not protect nonnil RHS field load")
    def store_for(value):
        return one([op for op in instructions if op["op"]=="store" and op.get("inputs")==[value] and
                    len(op.get("places") or [])==1 and place_by_id[op["places"][0]].get("kind")=="symbol"],
                   "different exact short-circuit value store")
    left,right=store_for(result(receiver_nil)),store_for(result(first_empty))
    symbol=place_by_id[left["places"][0]]["symbol"]
    join=jump_to.get(left["block"])
    need(left["block"]==nil_branch["targets"][0] and right["block"]==nil_branch["targets"][1] and
         symbol not in formal_symbols and symbol==place_by_id[right["places"][0]]["symbol"] and
         join and jump_to.get(right["block"])==join,"different ordered actual temporary stores/join")
    all_stores=[op for op in instructions if op["op"]=="store" and len(op.get("places") or [])==1 and slot_place(op["places"][0],symbol)]
    zero=one([op for op in all_stores if len(op.get("inputs") or [])==1 and producers.get(op["inputs"][0],{}).get("op")=="zero"],
             "different exact actual temporary zero")
    zero_producer=producers[zero["inputs"][0]]
    declaration=one([op for op in instructions if op["op"]=="declare" and op.get("symbol")==symbol],
                    "different exact actual temporary declaration")
    slot_type=place_by_id[left["places"][0]]["type"]
    need(slot_type in ("bool","untyped bool") and len(all_stores)==3 and left in all_stores and right in all_stores and
         all(place_by_id[op["places"][0]]["type"]==slot_type and value_by_id[op["inputs"][0]]["type"]==slot_type for op in all_stores) and
         declaration.get("type")==slot_type and zero_producer["block"]==zero["block"]==declaration["block"]==nil_branch["block"] and
         declaration["index"]<zero_producer["index"]<zero["index"] and
         declaration["span"]==zero_producer["span"]==zero["span"]==left["span"]==right["span"],
         "different actual complete temporary zero/declaration/write census")
    joined=one([op for op in instructions if op["block"]==join and op["op"]=="load" and
                len(op.get("places") or [])==1 and slot_place(op["places"][0],symbol)],"different actual joined logical load")
    need(place_by_id[joined["places"][0]]["type"]==slot_type and value_by_id[result(joined)]["type"]==slot_type,
         "different actual joined logical temporary result type")
    initial=branch_for(result(joined))
    map_nil_branch=branch_for(result(map_nil))
    wildcard_branch=branch_for(result(wildcard))
    map_empty_branch=branch_for(result(map_empty))
    range_branch=branch_for(next_row["results"][0])
    map_ok_branch=one([row for row in branches if from_local_slot(row["inputs"][0],lookup["results"][1],"ok",row["block"])],
                      "different actual comma-ok conditional branch")
    def literal_return(start,end,want):
        row=one([r for r in returns if source_span(r,start,end)],"different exact source literal return")
        need(value_by_id[row["inputs"][0]]["type"]=="bool" and scalar_constant(row["inputs"][0],want),
             "different actual literal return constant")
        return row
    early_false=literal_return(1878,1890,"false")
    wildcard_true=literal_return(1935,1946,"true")
    empty_false=literal_return(2054,2066,"false")
    membership_true=literal_return(2141,2152,"true")
    exhausted_false=literal_return(2161,2173,"false")
    need(len(returns)==6 and len(branches)==7 and len({x["block"] for x in (nil_branch,initial,map_nil_branch,wildcard_branch,
         map_empty_branch,range_branch,map_ok_branch)})==7 and
         follows_jumps(initial["targets"][0],early_false["block"]) and follows_jumps(initial["targets"][1],map_nil["block"]) and
         follows_jumps(map_nil_branch["targets"][0],wildcard["block"]) and follows_jumps(map_nil_branch["targets"][1],map_len["block"]) and
         follows_jumps(wildcard_branch["targets"][0],wildcard_true["block"]) and follows_jumps(wildcard_branch["targets"][1],call["block"]) and
         follows_jumps(map_empty_branch["targets"][0],empty_false["block"]) and follows_jumps(map_empty_branch["targets"][1],ranges[0]["block"]) and
         follows_jumps(range_branch["targets"][0],lookup["block"]) and follows_jumps(range_branch["targets"][1],exhausted_false["block"]) and
         follows_jumps(map_ok_branch["targets"][0],membership_true["block"]) and follows_jumps(map_ok_branch["targets"][1],next_row["block"]),
         "different complete ordered original receiver/map/wildcard/search/range branch and return geometry")
    return {"checked": True, "status": "local_ir_checked", "root": ORIGINAL_ID,
            "blocks": local["blocks"], "instructions": local["instructions"], "values": local["values"], "places": local["places"],
            "operations": counts, "receiver": receiver, "formal_rows": formals,
            "stock_call": "slices.BinarySearch", "stock_signature": stock["signature"],
            "stock_instance": stock["instance"], "type_args": stock["type_args"],
            "map_lookup_results": lookup["results"], "branches": len(branches), "jumps": len(jumps), "return_rows":len(returns),
            "cfg_controls_complete":True,"short_circuit_slot_type":slot_type,
            "found_return_value": found_return["inputs"][0], "startup_expanded": False, "emission_authority": False}

def verified_search_method_fragment(checked,output,stock_root):
    local=checked["focused_source_calls"]["local_body"]
    observation=local.get("fragment")
    need(isinstance(observation,dict) and observation.get("status")=="fragment_rendered" and not observation.get("failure") and
         observation.get("receipt") is None and observation.get("method_receipt") is None,
         "missing exact distinct private search method fragment observation")
    receipt=observation.get("search_method_receipt")
    need(isinstance(receipt,dict) and receipt.get("declaration")==local["declaration"] and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         not local.get("returned_receiver_descriptors"),"different exact original private bool method fragment")
    rust,types_rust=receipt.get("rust_fragment"),receipt.get("rust_types")
    symbol=receipt.get("rust_symbol")
    need(isinstance(rust,str) and 0<len(rust.encode())<=64*1024 and isinstance(types_rust,str) and
         0<len(types_rust.encode())<=64*1024 and isinstance(symbol,str) and re.fullmatch(r"s_[0-9]+_g_MayReferenceAny",symbol) and
         rust.startswith("pub fn "+symbol+"(") and rust.count("pub fn ")==1 and "fn main(" not in rust and
         sha(rust.encode())==receipt.get("rust_sha256") and sha(types_rust.encode())==receipt.get("rust_types_sha256"),
         "different actual generated search method and complete type module")
    metadata=receipt.get("metadata_only_types")
    need(isinstance(metadata,list) and len(metadata)==1 and type(metadata[0].get("type_id")) is int and metadata[0]["type_id"]>0 and
         len(metadata[0].get("canonical_len_symbols") or [])==1 and metadata[0].get("canonical_len_uses")==2 and
         metadata[0].get("canonical_map_len_uses")==1,"different exact actual len-only metadata census")
    len_symbol=metadata[0]["canonical_len_symbols"][0]
    length_rows=[row for row in local["instruction_rows"] if row["op"]=="len"]
    need(type(len_symbol) is int and len_symbol>0 and len(length_rows)==2 and
         all(row.get("symbol")==len_symbol and row.get("type")=="int" for row in length_rows),
         "different exact actual length metadata/typed operation identity")
    stock=receipt.get("stock_search")
    call=one([row for row in local["instruction_rows"] if row["op"]=="call" and
              source_span(row,ORIGINAL_CALL_START,ORIGINAL_CALL_END)],"different actual physical source search call")
    opaque=local["calls"][0]
    need(isinstance(stock,dict) and stock.get("function")=="slices.BinarySearch" and
         stock.get("signature")==opaque["signature"] and stock.get("type_arguments")==opaque["type_args"]==["[]uint32","uint32"] and
         stock.get("instance")==call["instance"]==opaque["instance"] and stock.get("symbol")==call["symbol"] and
         stock.get("block")==call["block"] and stock.get("instruction")==call["index"] and
         stock.get("inputs")==call["inputs"] and stock.get("results")==call["results"] and
         stock.get("source_call_span")=={"File":1,"Start":ORIGINAL_CALL_START,"End":ORIGINAL_CALL_END} and
         stock.get("source_call_sha256")==sha(ORIGINAL_CALL_BYTES) and stock.get("receiver_field")=="DistinctFileIDs" and
         stock.get("scalar_formal")=="singleID" and stock.get("go_version")=="go1.26.3",
         "different actual exact private canonical BinarySearch receipt")
    stock_pins={
        "slices":{"slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
                  "iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
                  "sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
                  "zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
                  "zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9"},
        "cmp":{"cmp.go":"9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b"}}
    need(stock.get("slices_sources")==stock_pins["slices"] and stock.get("cmp_sources")==stock_pins["cmp"],
         "different exact canonical stock source inventory receipt")
    for package,files in stock_pins.items():
        directory=physical(stock_root/"src"/package,directory=True)
        actual={p.name for p in directory.iterdir() if p.name.endswith(".go") and not p.name.endswith("_test.go")}
        need(actual==set(files),"different actual canonical stock Go source inventory")
        for name,digest in files.items():
            p=physical(directory/name)
            need(0<p.stat().st_size<=2*1024*1024 and sha(p.read_bytes())==digest,"different actual pinned stock source bytes")
    compiler_root=Path(__file__).resolve(strict=True).parents[2]
    license_path="internal/compiler/runtime/typed_ir_slices_equal_license.txt"
    embedded=physical(compiler_root/license_path).read_bytes()
    need(git_blob(embedded)==git(compiler_root,"rev-parse","HEAD:"+license_path).strip().decode() and
         physical(stock_root/"LICENSE").read_bytes()==embedded and stock.get("go_license_sha256")==sha(embedded),
         "different actual pinned canonical Go license")
    records=receipt.get("records")
    need(isinstance(records,list) and 0<len(records)<=64,"different complete generated nominal record roster")
    ids,names,named,anon=set(),set(),{},[]
    for row in records:
        ident,name,fields=row.get("type_id"),row.get("rust_name"),row.get("fields")
        need(type(ident) is int and ident>0 and ident not in ids and name=="Record_"+str(ident) and name not in names and
             isinstance(row.get("go_type"),str) and isinstance(fields,list) and len(fields)<=128,
             "different actual generated record identity")
        ids.add(ident);names.add(name)
        if row.get("go_owner"):
            need(row["go_type"] not in named and row["go_type"].startswith(row["go_owner"]+"."),"different actual nominal owner")
            named[row["go_type"]]=row
        else:
            need(row["go_type"].startswith("struct{"),"different anonymous concrete record type")
            anon.append(row)
    summary="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    ptr="treedb.dev/engine/page.ValuePtr"
    need(set(named)=={summary,entry,ptr},"different actual complete original named records")
    def record_type(name):
        return "crate::go_memory_types::"+named[name]["rust_name"]
    def slice_type(typ):
        return "crate::go_memory::Slice<"+typ+">"
    expected={
        summary:("treedb.dev/internal/valuelog",[("K","uint8","u8"),("DistinctFileIDs","[]uint32",slice_type("u32")),
            ("Entries","[]"+entry,slice_type(record_type(entry))),("ptrArena","[]"+ptr,slice_type(record_type(ptr)))]),
        entry:("treedb.dev/internal/valuelog",[("SubIndex","uint8","u8"),("Ptrs","[]"+ptr,slice_type(record_type(ptr)))]),
        ptr:("treedb.dev/engine/page",[("Offset","uint64","u64"),("Length","uint32","u32"),("FileID","uint32","u32")])}
    shapes={}
    for key,(owner,fields) in expected.items():
        row=named[key]
        need(row["go_owner"]==owner and [(f["go_name"],f["go_type"],f["rust_type"]) for f in row["fields"]]==fields,
             "different independently expected full nominal Rust field types")
        shapes[tuple(fields)]=0
    empty=[r for r in anon if r["go_type"] in ("struct{}","struct {}") and r["fields"]==[]]
    need(len(empty)==1,"different actual canonical empty map value record")
    empty_type="crate::go_memory_types::"+empty[0]["rust_name"]
    complete=[]
    for row in records:
        fields=row["fields"]
        actual=tuple((f["go_name"],f["go_type"],f["rust_type"]) for f in fields)
        if row not in empty:
            need(actual in shapes,"different independently expected complete record shape")
            shapes[actual]+=1
        names=set()
        rendered="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+row["rust_name"]+" {\n"
        for i,field in enumerate(fields):
            rn,rt=field.get("rust_name"),field.get("rust_type")
            need(field.get("ordinal")==i and isinstance(rn,str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",rn) and rn not in names and
                 isinstance(rt,str) and rt and "\n" not in rt,"different actual generated record field identity")
            names.add(rn);rendered+="    pub "+rn+": "+rt+",\n"
        rendered+="}\n"
        need(sha(rendered.encode())==row.get("rust_sha256"),"different reconstructed physical record bytes")
        complete.append(rendered+"\n")
    need(all(n==2 for n in shapes.values()) and "".join(complete)==types_rust,"different complete named/anonymous record module")
    recv="crate::go_memory::Ptr<"+record_type(summary)+">"
    map_type="crate::go_map::Map<u32, "+empty_type+">"
    need(receipt.get("receiver")=={"go_type":"*"+summary,"rust_type":recv} and
         receipt.get("params")==[{"go_type":"uint32","rust_type":"u32"},{"go_type":"map[uint32]struct{}","rust_type":map_type}] and
         receipt.get("results")==[{"go_type":"bool","rust_type":"bool"}],"different exact actual private method ABI manifest")
    ident=r"(?:mut )?([A-Za-z_][A-Za-z0-9_]*): "
    signature=re.fullmatch(r"pub fn "+re.escape(symbol)+r"\("+ident+re.escape(recv)+", "+ident+"u32, "+
                           ident+re.escape(map_type)+r"\) -> bool \{",rust.splitlines()[0])
    need(signature is not None and len(set(signature.groups()))==3,"different exact actual emitted method signature")
    for marker in ("let _g_search_slice =","let _g_search_target =","while _g_search_lo < _g_search_hi",".lookup("):
        need(marker in rust,"missing actual generated search/map operation marker")
    assets=receipt.get("runtime_assets")
    need(isinstance(assets,list) and 2<=len(assets)<=3,"different exact generated search method runtime assets")
    expected_assets={};asset_bytes={};runtime_sources=[]
    for name in ("go_memory.rs","go_map.rs"):
        path="internal/compiler/runtime/"+name
        data=physical(compiler_root/path).read_bytes()
        blob=git(compiler_root,"rev-parse","HEAD:"+path).strip().decode()
        need(git_blob(data)==blob,"different exact checked runtime source blob")
        expected_assets[name]=sha(data);asset_bytes[name]=data
        runtime_sources.append({"asset":name,"source_path":path,"source_git_blob":blob})
    if "crate::typed_ir_runtime::" in rust+types_rust:
        path="internal/compiler/typed_ir_rust.go"
        data=physical(compiler_root/path).read_bytes();blob=git(compiler_root,"rev-parse","HEAD:"+path).strip().decode()
        need(git_blob(data)==blob,"different exact checked primitive runtime source blob")
        marker=b"const typedIRRustRuntime = "+bytes([96])
        start=data.index(marker)+len(marker);end=data.index(bytes([96]),start)
        expected_assets["typed_ir_runtime.rs"]=sha(data[start:end]);asset_bytes["typed_ir_runtime.rs"]=data[start:end]
        runtime_sources.append({"asset":"typed_ir_runtime.rs","source_path":path,"source_git_blob":blob,"go_start":start,"go_end":end})
    need({row.get("path"):row.get("sha256") for row in assets}==expected_assets and len(assets)==len(expected_assets),
         "different exact generated search method runtime asset roster")
    files=[("method.rs",rust.encode()),("go_memory_types.rs",types_rust.encode()),
           ("method-fragment.json",(json.dumps(receipt,indent=2,sort_keys=True)+"\n").encode())]+sorted(asset_bytes.items())
    for name,data in files:
        path=output/name
        need(not path.exists() and not path.is_symlink(),"nonfresh retained method fragment artifact path")
        with path.open("xb") as handle:handle.write(data)
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":receipt["rust_sha256"],"rust_types_sha256":receipt["rust_types_sha256"],
            "records":len(records),"named_records":sorted(named),"receiver":receipt["receiver"],"params":receipt["params"],"results":receipt["results"],
            "runtime_assets":assets,"runtime_sources":runtime_sources,"metadata_only_types":metadata,"stock_search":stock,
            "method_fragment_json_sha256":sha((output/"method-fragment.json").read_bytes()),"startup_authority":False,"application_authority":False}

def verify_actual_cfg_controls(checked,receipt):
    def must_refuse(mutator,reason):
        wrong=copy.deepcopy(checked)
        local=wrong["focused_source_calls"]["local_body"]
        mutator(local)
        try:
            verified_local_body(wrong,receipt)
        except ProbeError:
            return True
        raise ProbeError("different actual method CFG receipt accepted: "+reason)
    def swap_nil(local):
        row=one([r for r in local["branches"] if any(op["op"]=="is_nil" and source_span(op,1834,1842) and op["results"]==r["inputs"]
                                                   for op in local["instruction_rows"])],"missing actual nil branch control")
        row["targets"].reverse()
    def wrong_len(local):
        first=one([r for r in local["instruction_rows"] if r["op"]=="len" and source_span(r,1846,1868)],"missing actual receiver len control")
        other=one([r for r in local["instruction_rows"] if r["op"]=="len" and source_span(r,2036,2044)],"missing actual map len control")
        first["inputs"]=other["inputs"][:]
    def wrong_return(local):
        row=one([r for r in local["returns"] if source_span(r,1878,1890)],"missing actual early false return control")
        value=row["inputs"][0]
        prod=one([op for op in local["instruction_rows"] if value in op["results"]],"missing actual return producer control")
        if prod["op"]=="convert":
            prod=one([op for op in local["instruction_rows"] if prod["inputs"][0] in op["results"]],"missing actual converted return constant control")
        need(prod["op"]=="const" and prod["scalar_constant"]=="false","different actual return constant control")
        prod["scalar_constant"]="true"
    def wrong_range(local):
        next_row=one([r for r in local["instruction_rows"] if r["op"]=="range_next"],"missing actual range branch control")
        row=one([r for r in local["branches"] if r["inputs"]==[next_row["results"][0]]],"missing actual range condition control")
        row["targets"].reverse()
    return {"ordered_nil_targets":must_refuse(swap_nil,"ordered initial nil guard"),
            "exact_len_operand":must_refuse(wrong_len,"exact sampled receiver len"),
            "literal_return_constant":must_refuse(wrong_return,"literal return constant"),
            "ordered_range_targets":must_refuse(wrong_range,"ordered range branch")}

def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         admission.get("diagnostic_local_fragment") is True and not admission.get("diagnostic_fragment_only_stop") and
         admission.get("diagnostic_local_body") is True and
         admission.get("selected_package_rows") == selection["package_count"] and
         admission.get("external_module_pins") == selection["external_module_count"] and
         admission.get("external_package_rows") == selection["external_package_rows"],
         "different actual archive admission stage or profile counts")
    verify_external_pins(admission.get("selected_source_input"), selection, receipt, diagnostic=True)
    modules, packages = admission.get("modules"), admission.get("packages")
    need(isinstance(modules, list) and isinstance(packages, list), "missing actual archive admission status roster")
    need(sorted((row["path"], row["version"], row["language"]) for row in modules) ==
         sorted((pin["Path"], pin["Version"], pin["Language"]) for pin in selection["external_pins"]),
         "different actual module admission status roster")
    verify_admission_package_files(packages, selection)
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
    preflight_refused = require_preflight_checked_census(checked, modules, packages)
    observed["preflight_refused"] = preflight_refused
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
        observed["focused_base_work"] = checked["focused_base_work"]
        row = checked_original_declaration(rows, receipt)
        if row is not None:
            observed["original_checked_only"] = {"id": row["id"], "go_file": row["go_file"],
                                                  "go_start": row["go_start"], "go_end": row["go_end"],
                                                  "status": row["status"]}
        observed["focused_source_calls"] = verified_focus(checked, receipt)
        if observed["focused_source_calls"]["complete"]:
            observed["focused_local_ir"] = verified_local_body(checked, receipt)
    return observed

def verified_compiler_refusal(diagnostics, reject, selection, receipt, report, stock_root):
    # This dedicated source-only target qualifies only its measured
    # complete checked local IR, never a count/early/setup/other stage.
    typed, digest = bounded_json(diagnostics, extent_report=report)
    report["diagnostics_sha256"] = digest
    report["compiler_stage"] = typed.get("stage")
    need(typed.get("schema") == "go2rust-typed-ir-diagnostics/v1" and
         typed.get("status") == "failed" and typed.get("scope") == "selected" and
         typed.get("normal_failure") == reject and typed.get("stage") == "source" and
         reject.get("code") == "typed-ir-source" and typed.get("archived_source_input") is None and
         isinstance(typed.get("archive_source_admission"), dict),
         "nonqualifying original method compiler stage or missing authenticated source admission")
    report["archive_admission"] = verified_admission_counts(typed["archive_source_admission"], selection, receipt, reject)
    admission = report["archive_admission"]
    need(admission.get("preflight_refused") is True and admission.get("diagnostic_roster_complete") is True and
         admission.get("focused_source_calls", {}).get("complete") is True and
         admission.get("focused_local_ir", {}).get("checked") is True,
         "original method did not produce complete checked local IR")
    checked=typed["archive_source_admission"]["diagnostic_checked_source"]
    controls=verify_actual_cfg_controls(checked,receipt)
    # The artifact consumer must never receive a partially verified fragment.
    # Use private sibling staging on the same filesystem, then one atomic
    # directory rename only after all source, ABI, and CFG checks succeed.
    output=diagnostics.parent
    published=output/"verified-fragment"
    need(not published.exists() and not published.is_symlink(),"nonfresh verified fragment destination")
    with tempfile.TemporaryDirectory(prefix=".mayreference-stage-",dir=output) as temp:
        staged=Path(temp)/"fragment"
        staged.mkdir(mode=0o700)
        fragment=verified_search_method_fragment(checked,staged,stock_root)
        expected={"method.rs","go_memory_types.rs","method-fragment.json"} | {row["path"] for row in fragment["runtime_assets"]}
        need({path.name for path in staged.iterdir()}==expected and
             all(path.is_file() and not path.is_symlink() for path in staged.iterdir()),
             "different complete staged fragment roster")
        os.rename(staged,published)
    admission["focused_method_fragment"]=fragment
    admission["actual_cfg_controls"]=controls
    return "original_method_search_fragment_rendered_no_execution"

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

def verify_receipt_controls(proof):
    # Pure receipt-shape tests, no original source execution.
    receipt = {"go_mod_sha256": "m", "go_sum_sha256": "s", "go_sha256": "file", "declaration_sha256": "decl"}
    selected = {"external_pins": [], "local_source_pins": {"main.go": "good"}}
    pin = {"GoModSHA": "m", "GoSumSHA": "s", "Modules": [], "LocalSourceSHA": {"main.go": "good"}}
    verify_external_pins(pin, selected, receipt, diagnostic=True)
    def must_refuse(operation, reason):
        try:
            operation()
        except ProbeError:
            return True
        raise ProbeError("invalid method evidence accepted: " + reason)
    pins = must_refuse(lambda: verify_external_pins(dict(pin, LocalSourceSHA={"main.go": "bad"}), selected, receipt, diagnostic=True),
                       "different local pin")
    decl = {"id": ORIGINAL_ID, "go_file": ORIGINAL, "go_start": DECL_START, "go_end": DECL_END,
            "go_sha256": "file", "declaration_sha256": "decl", "status": "source_checked_unprobed",
            "role": "method", "generic": False}
    owner = {"package": OWNER, "status": "source_typechecked", "declarations": [decl]}
    sites = [{"boundary": boundary, "site": {"owner": ORIGINAL_ID, "kind": kind, "invocation": "call",
              "target_package": package, "target_name": name, "generic": generic, "go_file": ORIGINAL,
              "go_sha256": "file", "go_start": start, "go_end": end, "call_sha256": sha(body)}}
             for start, end, body, package, name, kind, generic, boundary in SITES]
    focus = {"schema": "go2rust-archive-diagnostic-focused-source-calls/v1", "root": ORIGINAL_ID,
             "complete_direct_static_census": True, "local_body_requested": True, "status": "complete_static_census",
             "bodies": [decl], "sites": sites, "indexed_owners": 1, "indexed_declarations": 1, "visited_nodes": 5}
    checked = {"packages": [owner], "focused_source_calls": focus}
    need(verified_focus(checked, receipt)["complete"], "valid exact method source receipt control rejected")
    wrong = dict(focus, bodies=[dict(decl, signature="different")])
    row_mismatch = must_refuse(lambda: verified_focus(dict(checked, focused_source_calls=wrong), receipt), "complete row mismatch")
    edge_wrong = [dict(x, site=dict(x["site"])) for x in sites]
    edge_wrong[1]["site"]["generic"] = False
    edge_mismatch = must_refuse(lambda: verified_focus(dict(checked, focused_source_calls=dict(focus, sites=edge_wrong)), receipt),
                               "wrong generic opaque call")
    refused = dict(focus, local_body={"schema": "go2rust-archive-diagnostic-focused-local-ir/v1",
                    "root": ORIGINAL_ID, "startup_expanded": False, "emission_authority": False,
                    "status": "refused", "failure": "pure control"})
    incomplete = must_refuse(lambda: verified_local_body(dict(checked, focused_source_calls=refused), receipt),
                            "incomplete local IR status")
    # Synthetic evidence shape only; not an original result or emitted
    # program. This checks the independent consumer refuses a typed
    # same-shape-but-wrong identity and an unexpected receiver store.
    def span(start, end):
        return {"known": True, "go_start": start, "go_end": end}
    def op(index, name, inputs=(), results=(), places=(), **kw):
        return dict({"block": 1, "index": index, "op": name, "inputs": list(inputs),
                     "results": list(results), "places": list(places)}, **kw)
    recv_type = "*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    types = [recv_type, "[]uint32", "uint32", "int", "bool", "map[uint32]struct{}", "bool",
             "bool", "range_state<[]uint32,int,uint32>", "bool", "int", "uint32", "struct{}", "bool"]
    vr = [{"id": j+1, "type": typ} for j, typ in enumerate(types)]
    pr = [{"id": 1, "kind": "symbol", "symbol": 11, "name": "s"},
          {"id": 2, "kind": "deref", "base": 1}, {"id": 3, "kind": "field", "parent": 2, "field_path": [1]},
          {"id": 4, "kind": "symbol", "symbol": 12, "name": "singleID"},
          {"id": 5, "kind": "symbol", "symbol": 13, "name": "ids"},
          {"id": 6, "kind": "index", "base": 6, "index": 12}]
    ir = [op(0, "load", results=[1], places=[1]),
          op(1, "load", results=[2], places=[3]),
          op(2, "load", results=[3], places=[4]),
          op(3, "call", [2, 3], [4, 5], instance=21, span=span(ORIGINAL_CALL_START, ORIGINAL_CALL_END)),
          op(4, "is_nil", [1], [7], token="==", span=span(1834, 1842)),
          op(5, "load", results=[6], places=[5]),
          op(6, "is_nil", [6], [8], token="==", span=span(1898, 1908)),
          op(7, "range_init", [2], [9]), op(8, "range_next", [9], [10, 11, 12]),
          op(9, "map_lookup", results=[13, 14], places=[6], span=span(2124, 2131))]
    counts = {}
    for ins in ir:
        counts[ins["op"]] = counts.get(ins["op"], 0) + 1
    local = {"schema": "go2rust-archive-diagnostic-focused-local-ir/v1", "root": ORIGINAL_ID,
             "status": "local_ir_checked", "declaration": decl, "startup_expanded": False, "emission_authority": False,
             "blocks": 5, "instructions": len(ir), "values": len(vr), "places": len(pr), "operations": counts,
             "receiver": {"index": -1, "symbol": 11, "name": "s", "type": recv_type, "span": span(1736, 1737)},
             "formal_rows": [{"index": 0, "symbol": 12, "name": "singleID", "type": "uint32", "span": span(1781, 1789)},
                             {"index": 1, "symbol": 13, "name": "ids", "type": "map[uint32]struct{}", "span": span(1798, 1801)}],
             "calls": [{"site": sites[1]["site"], "signature": "synthetic checked signature", "instance": 21,
                        "type_args": ["[]uint32", "uint32"], "input_types": ["[]uint32", "uint32"], "result_types": ["int", "bool"]}],
             "value_rows": vr, "place_rows": pr, "instruction_rows": ir,
             "branches": [{"block": j+2, "inputs": [v], "targets": [1, 5]} for j, v in enumerate([7, 8, 10, 14])],
             "returns": [{"block": 1, "inputs": [5], "use_result_slots": False, "span": span(2016, 2028)}]}
    def check_local(row):
        return checked_local_body_identity(dict(checked, focused_source_calls=dict(focus, local_body=row)), receipt)
    need(bool(check_local(local)), "valid synthetic method identity receipt control rejected")
    # This deliberately small, synthetic receipt must not satisfy the
    # original full CFG proof or be substituted for a measured result.
    incomplete_cfg = must_refuse(lambda: verified_local_body(dict(checked, focused_source_calls=dict(focus, local_body=local)), receipt),
                                 "incomplete synthetic CFG cannot qualify original")
    wrong_recv = must_refuse(lambda: check_local(dict(local, receiver=dict(local["receiver"], symbol=99))), "wrong receiver symbol")
    wrong_type_arg = must_refuse(lambda: check_local(dict(local, calls=[dict(local["calls"][0], type_args=["[]uint64", "uint64"])])),
                                 "wrong generic type arguments")
    extra = ir + [op(len(ir), "store", [3], places=[3])]
    wrong_store = must_refuse(lambda: check_local(dict(local, instruction_rows=extra, instructions=len(extra),
                                                       operations=dict(counts, store=1))), "extra receiver field store")
    extra_map = ir + [op(len(ir), "store", [13], places=[6])]
    wrong_map_store = must_refuse(lambda: check_local(dict(local, instruction_rows=extra_map, instructions=len(extra_map),
                                                           operations=dict(counts, store=1))), "extra map index store")
    return {"local_pin_identity": pins, "full_checked_row_identity": row_mismatch,
            "generic_opaque_edge_identity": edge_mismatch, "local_ir_refusal_not_qualification": incomplete,
            "synthetic_identity_not_full_cfg": incomplete_cfg,
            "receiver_symbol_identity": wrong_recv, "generic_instance_type_arguments": wrong_type_arg,
            "receiver_store_refusal": wrong_store, "map_store_refusal": wrong_map_store}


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
    report = {"schema": "rg-fresh-original-valuelog-mayreference-fragment/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        report["receipt_controls"] = verify_receipt_controls(out)
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        report["original"] = receipt
        report["reachability_additions"] = {COMMAND: sha(COMMAND_BYTES)}
        need(not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        for path, data in ((COMMAND, COMMAND_BYTES),):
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-mayreference-fragment-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-mayreference-fragment-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--archive-admission-local-fragment", "--rust-source-map"], source, env, 1200)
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
            report["outcome"] = verified_compiler_refusal(diagnostics, reject, report["selection"], receipt, report, stock_root)
            exit_code = 0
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
                          "receipt_controls": report.get("receipt_controls"),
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
