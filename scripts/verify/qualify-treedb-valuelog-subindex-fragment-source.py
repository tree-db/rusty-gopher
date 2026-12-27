#!/usr/bin/env python3
"""Fresh pinned original valuelog method source-only local IR observation."""
import argparse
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
DECL_START, DECL_END = 2305, 2712
DECL_BLOB = "cd2bb1a6c11f295461708644ff698a3ae9d47da8"
ORIGINAL_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.SubIndexPtrs"
SITES = [(2403, 2417, b"len(s.Entries)", "", "len", "builtin", False, ""),
         (2455, 2469, b"len(s.Entries)", "", "len", "builtin", False, ""),
         (2494, 2515, b"int(uint(lo+hi) >> 1)", "", "", "conversion", False, ""),
         (2498, 2509, b"uint(lo+hi)", "", "", "conversion", False, ""),
         (2613, 2627, b"len(s.Entries)", "", "len", "builtin", False, "")]
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-subindex-fragment-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    var summary *valuelog.LeafFrameValuePtrSummary
    _ = summary.SubIndexPtrs(3)
}
"""
COMPILER_PARENT = "5976f10348fdd8feddf0cdf45694a0cb98d62d8d"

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
        b"", b"?? cmd/rg-valuelog-subindex-fragment-source-probe/main.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(data[DECL_START:DECL_END]),
            "nominal_type_sources": type_sources,
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-valuelog-subindex-fragment-source-probe/main.go\n",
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
    entry = by.get("treedb.dev/cmd/rg-valuelog-subindex-fragment-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-subindex-fragment-source-probe")):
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
         focus.get("local_body_requested") is True and focus.get("local_fragment_requested") is True and focus.get("status") == "complete_static_census" and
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
             site.get("target_package", "") == package and site.get("target_name", "") == name and
             bool(site.get("generic")) == generic and not site.get("closure_depth") and
             site.get("go_file") == ORIGINAL and site.get("go_sha256") == receipt["go_sha256"] and
             site.get("go_end") == end and site.get("call_sha256") == sha(body_bytes),
             "different exact method source call edge")
    return {"complete": True, "status": focus["status"], "root": ORIGINAL_ID, "bodies": 1,
            "sites": len(SITES), "builtin_sites": 3, "conversion_sites": 2, "opaque_boundary": ""}


def verified_local_body(checked, receipt):
    focus = checked.get("focused_source_calls") or {}
    local = focus.get("local_body")
    need(isinstance(local, dict) and local.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root") == ORIGINAL_ID and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and local.get("status") == "local_ir_checked" and
         not local.get("failure"), "actual original SubIndexPtrs local IR was not verified")
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and len(focus.get("bodies") or []) == 1 and
         local.get("declaration") == checked_row == focus["bodies"][0],
         "verified local IR method differs from full checked source")
    values, places, instructions, returns, calls, formals, branches, jumps, aliases = (local.get(k) for k in
        ("value_rows", "place_rows", "instruction_rows", "returns", "calls", "formal_rows", "branches",
         "jumps", "returned_receiver_descriptors"))
    need(all(isinstance(x, list) for x in (values, places, instructions, returns, calls, formals, branches, jumps, aliases)) and
         0 < len(values) == local.get("values") <= 8192 and 0 < len(places) == local.get("places") <= 8192 and
         0 < len(instructions) == local.get("instructions") <= 8192 and 0 < local.get("blocks", 0) <= 256 and
         len(returns) == 3 and len(calls) == 0 and len(formals) == 1 and len(aliases) == 1,
         "different complete original indexed method IR receipt extent")
    value_by_id = {row["id"]: row for row in values}
    place_by_id = {row["id"]: row for row in places}
    need(set(value_by_id) == set(range(1, len(values)+1)) and set(place_by_id) == set(range(1, len(places)+1)),
         "different exact method IR value or place IDs")
    receiver = local.get("receiver")
    formal = formals[0]
    need(isinstance(receiver, dict) and receiver.get("index") == -1 and receiver.get("name") == "s" and
         receiver.get("type") == "*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and
         source_span(receiver, 2311, 2312), "different exact original typed receiver")
    need(formal.get("index") == 0 and formal.get("name") == "subIndex" and formal.get("type") == "uint8" and
         source_span(formal, 2353, 2361), "different actual original checked index formal")
    recv_symbol, needle_symbol = receiver.get("symbol"), formal.get("symbol")
    need(all(type(x) is int and x > 0 for x in (recv_symbol, needle_symbol)) and recv_symbol != needle_symbol,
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
    # Exact operation roster independently measured for this unchanged
    # pinned declaration (no address op_13, calls or extra storage).
    expected_operations = {"binary": 8, "const": 4, "convert": 2, "declare": 5, "is_nil": 1,
                           "len": 3, "load": 30, "store": 11, "zero": 4}
    need(counts == local.get("operations") == expected_operations, "different exact indexed method operation allowlist/roster")
    slot_symbols = {}
    for name in ("lo", "hi", "mid"):
        symbols = {p.get("symbol") for p in places if p.get("kind") == "symbol" and p.get("name") == name}
        need(len(symbols) == 1 and all(type(x) is int and x > 0 and x not in (recv_symbol, needle_symbol) for x in symbols),
             "different exact private lower-bound local slot")
        slot_symbols[name] = next(iter(symbols))
    need(len(set(slot_symbols.values())) == 3, "nonunique lower-bound local symbols")
    def slot_place(place_id, symbol=None, name=None):
        row = place_by_id.get(place_id) or {}
        return row.get("kind") == "symbol" and type(row.get("symbol")) is int and row["symbol"] > 0 and (
            symbol is None or row["symbol"] == symbol) and (
            name is None or (row.get("name") == name and row["symbol"] == slot_symbols.get(name)))
    def load_slot(value, symbol=None, name=None):
        p = producers.get(value) or {}
        return p.get("op") == "load" and len(p.get("places") or []) == 1 and slot_place(p["places"][0], symbol, name)
    def result(op):
        need(len(op.get("results") or []) == 1, "different exact single-result physical operation")
        return op["results"][0]
    def op_at(kind, start, end):
        return one([op for op in instructions if op["op"] == kind and source_span(op, start, end)],
                   "different exact method physical " + kind + " source operation")
    def load_place(place_id):
        return one([op for op in instructions if op["op"] == "load" and op.get("places") == [place_id]],
                   "different exact checked field load")
    def stores_to(name, value=None):
        return [op for op in instructions if op["op"] == "store" and len(op.get("places") or []) == 1 and
                slot_place(op["places"][0], name=name) and (value is None or op.get("inputs") == [value])]
    def branch_for(value):
        return one([row for row in branches if row.get("inputs") == [value]], "different exact source conditional branch")
    block_count = local["blocks"]
    term_blocks = set()
    jump_to = {}
    for row in branches:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             len(row.get("targets") or []) == 2 and all(type(b) is int and 1 <= b <= block_count for b in row["targets"]) and
             len(row.get("inputs") or []) == 1 and row["inputs"][0] in value_by_id and
             value_by_id[row["inputs"][0]]["type"] in ("bool", "untyped bool"), "different typed conditional branch receipt")
        term_blocks.add(row["block"])
    for row in jumps:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             type(row.get("target")) is int and 1 <= row["target"] <= block_count, "different actual loop jump receipt")
        term_blocks.add(row["block"])
        jump_to[row["block"]] = row["target"]
    def follows_jumps(start, target):
        seen = set()
        while start and start not in seen:
            if start == target:
                return True
            seen.add(start)
            start = jump_to.get(start)
        return False
    join_write_inventory = {}
    def shared_join(left_value, right_value, left_block, right_block):
        def store_for(value):
            return one([op for op in instructions if op["op"] == "store" and op.get("inputs") == [value] and
                        len(op.get("places") or []) == 1 and slot_place(op["places"][0])],
                       "different exact short-circuit value store")
        left, right = store_for(left_value), store_for(right_value)
        symbol = place_by_id[left["places"][0]]["symbol"]
        join = jump_to.get(left["block"])
        need(left["block"] == left_block and right["block"] == right_block and
             symbol == place_by_id[right["places"][0]]["symbol"] and
             symbol not in (recv_symbol, needle_symbol, *slot_symbols.values()) and join and
             jump_to.get(right["block"]) == join, "different ordered short-circuit stores/common join")
        all_stores = [op for op in instructions if op["op"] == "store" and len(op.get("places") or []) == 1 and
                      slot_place(op["places"][0], symbol)]
        zero = one([op for op in all_stores if len(op.get("inputs") or []) == 1 and
                    producers.get(op["inputs"][0], {}).get("op") == "zero" and value_by_id[op["inputs"][0]]["type"] == "bool"],
                   "different exact short-circuit slot zero initialization")
        need(len(all_stores) == 3 and left in all_stores and right in all_stores and symbol not in join_write_inventory and
             zero["block"] == branch_for(left_value)["block"], "different complete short-circuit slot write inventory")
        join_write_inventory[symbol] = all_stores
        joined = one([op for op in instructions if op["block"] == join and op["op"] == "load" and
                      len(op.get("places") or []) == 1 and slot_place(op["places"][0], symbol)],
                     "different actual joined boolean load")
        return branch_for(result(joined))
    for row in returns:
        need(type(row.get("block")) is int and 1 <= row["block"] <= block_count and row["block"] not in term_blocks and
             row.get("use_result_slots") is False and len(row.get("inputs") or []) == 1 and row["inputs"][0] in value_by_id,
             "different actual direct return receipt")
        term_blocks.add(row["block"])
    for op in instructions:
        if op["op"] == "store":
            need(op.get("places") and all(slot_place(p) and place_by_id[p].get("symbol") not in (recv_symbol, needle_symbol) for p in op["places"]),
                 "unexpected write through original receiver/formal or nonlocal storage")
        need(op["op"] not in ("address", "call", "range_init", "range_next", "map_lookup"),
             "unexpected original indexed method effect or call")
    # Exact direct receiver fields and their three indexed nested uses.
    direct_spans = [(2407, 2416), (2459, 2468), (2521, 2530), (2617, 2626), (2631, 2640), (2677, 2686)]
    record_type = "treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    element_slice = "[]" + record_type
    result_slice = "[]treedb.dev/engine/page.ValuePtr"
    direct = {}
    all_fields = [p for p in places if p.get("kind") == "field"]
    need(len(all_fields) == 9, "actual original receiver/nested field census differs")
    for start, end in direct_spans:
        field = one([p for p in all_fields if source_span(p, start, end)], "different direct Entries source span")
        parent = place_by_id.get(field.get("parent")) or {}
        need(field.get("field_path") == [2] and field.get("type") == element_slice and parent.get("kind") == "deref" and
             load_slot(parent.get("base"), recv_symbol), "actual Entries field lacks exact receiver ancestry")
        direct[(start, end)] = field
    nested = {}
    for name, start, end, index_end, direct_end, idx, ordinal, typ in (
        ("mid", 2521, 2544, 2535, 2530, "mid", 0, "uint8"),
        ("final", 2631, 2653, 2644, 2640, "lo", 0, "uint8"),
        ("descriptor", 2677, 2695, 2690, 2686, "lo", 1, result_slice)):
        field = one([p for p in all_fields if source_span(p, start, end)], "different exact nested field source span")
        index = place_by_id.get(field.get("parent")) or {}
        root_load = load_place(direct[(start, direct_end)]["id"])
        need(field.get("field_path") == [ordinal] and field.get("type") == typ and index.get("kind") == "index" and
             index.get("type") == record_type and source_span(index, start, index_end) and
             index.get("base") == result(root_load) and load_slot(index.get("index"), name=idx),
             "different exact nested receiver field/index/slot chain")
        nested[name] = (field, index, load_place(field["id"]))
    # Nil short-circuit and counted length guards; canonical builtin
    # operations consume exactly the corresponding receiver field loads.
    receiver_nil = op_at("is_nil", 2391, 2399)
    need(receiver_nil.get("token") == "==" and len(receiver_nil["inputs"]) == 1 and load_slot(receiver_nil["inputs"][0], recv_symbol),
         "different original nil receiver predicate")
    first_len, initial_len, last_len = (op_at("len", a, b) for a, b in ((2403,2417),(2455,2469),(2613,2627)))
    for length, key in zip((first_len, initial_len, last_len), (direct_spans[0], direct_spans[1], direct_spans[3])):
        need(length.get("inputs") == [result(load_place(direct[key]["id"]))] and value_by_id[result(length)]["type"] == "int",
             "length does not observe exact receiver slice descriptor")
    nil_branch = branch_for(result(receiver_nil))
    empty = op_at("binary",2403,2422)
    need(receiver_nil["block"] == 1 and not any(1 in row["targets"] for row in branches) and
         not any(row["target"] == 1 for row in jumps) and nil_branch["targets"][1] == first_len["block"] and
         empty.get("token") == "==" and empty["inputs"][0] == result(first_len) and
         producers.get(empty["inputs"][1], {}).get("scalar_constant") == "0",
         "different initial receiver nil/empty short-circuit block and length predicate")
    initial_branch = shared_join(result(receiver_nil), result(empty), nil_branch["targets"][0], nil_branch["targets"][1])
    hi_initial = one(stores_to("hi", result(initial_len)), "different initial hi slot")
    lo_initial = one([op for op in stores_to("lo") if len(op["inputs"]) == 1 and
                      producers.get(op["inputs"][0], {}).get("scalar_constant") == "0"], "different initial lo slot")
    need(follows_jumps(initial_branch["targets"][1], initial_len["block"]) and
         hi_initial["block"] == lo_initial["block"] == initial_len["block"],
         "actual lower-bound initial lo/hi ordered slots differ")
    # Exact arithmetic and branch/jump geometry of the lower-bound body.
    plus, uint_cast, shift, int_cast = (
        op_at("binary",2503,2508), op_at("convert",2498,2509), op_at("binary",2498,2514), op_at("convert",2494,2515))
    need(plus.get("token") == "+" and len(plus["inputs"]) == 2 and load_slot(plus["inputs"][0], name="lo") and
         load_slot(plus["inputs"][1], name="hi") and uint_cast["inputs"] == [result(plus)] and
         value_by_id[result(uint_cast)]["type"] == "uint" and shift.get("token") == ">>" and len(shift["inputs"]) == 2 and
         shift["inputs"][0] == result(uint_cast) and producers.get(shift["inputs"][1], {}).get("scalar_constant") == "1" and
         int_cast["inputs"] == [result(shift)] and value_by_id[result(int_cast)]["type"] == "int" and
         len(stores_to("mid", result(int_cast))) == 1, "different original lower-bound midpoint arithmetic/slot")
    loop = op_at("binary",2475,2482)
    need(loop.get("token") == "<" and len(loop["inputs"]) == 2 and load_slot(loop["inputs"][0], name="lo") and
         load_slot(loop["inputs"][1], name="hi") and any(j["target"] == loop["block"] and j["block"] > loop["block"] for j in jumps),
         "different original lower-bound loop predicate/backedge")
    loop_branch = branch_for(result(loop))
    need(loop_branch["targets"][0] == plus["block"] and initial_len["block"] != loop["block"] and
         follows_jumps(jump_to.get(initial_len["block"]), loop["block"]),
         "different initialized lower-bound entry/body control edge")
    cmp = op_at("binary",2521,2555)
    need(cmp.get("token") == "<" and cmp["inputs"][0] == result(nested["mid"][2]) and load_slot(cmp["inputs"][1], needle_symbol),
         "different original midpoint SubIndex comparison")
    mid_branch = branch_for(result(cmp))
    lo_next = op_at("binary",2566,2573)
    lo_update = one(stores_to("lo", result(lo_next)), "different actual lo update")
    hi_update = one([op for op in stores_to("hi") if len(op["inputs"]) == 1 and load_slot(op["inputs"][0], name="mid")],
                    "different actual hi update")
    lo_join = jump_to.get(lo_update["block"])
    need(lo_next.get("token") == "+" and len(lo_next["inputs"]) == 2 and load_slot(lo_next["inputs"][0], name="mid") and
         producers.get(lo_next["inputs"][1], {}).get("scalar_constant") == "1" and
         lo_update["block"] == mid_branch["targets"][0] and hi_update["block"] == mid_branch["targets"][1] and
         lo_join and jump_to.get(hi_update["block"]) == lo_join and follows_jumps(lo_join, loop["block"]),
         "different original ordered midpoint branch updates/rejoined loop backedge")
    final_guard = op_at("binary",2608,2627)
    final_cmp = op_at("binary",2631,2665)
    guard_branch = branch_for(result(final_guard))
    need(loop_branch["targets"][1] == final_guard["block"] and
         final_guard.get("token") == "<" and load_slot(final_guard["inputs"][0], name="lo") and
         final_guard["inputs"][1] == result(last_len) and guard_branch["targets"][0] == nested["final"][2]["block"] and
         final_cmp.get("token") == "==" and final_cmp["inputs"][0] == result(nested["final"][2]) and
         load_slot(final_cmp["inputs"][1], needle_symbol), "different final short-circuit index/equality predicate")
    ret = one([row for row in returns if source_span(row,2670,2695)], "different original descriptor return")
    field, index, load = nested["descriptor"]
    alias = aliases[0]
    need(ret["inputs"] == [result(load)] and ret["block"] == load["block"] and
         value_by_id[result(load)]["type"] == result_slice and alias.get("field_place") == field["id"] and
         alias.get("index_place") == index["id"] and alias.get("receiver_field_place") == direct[(2677,2686)]["id"] and
         alias.get("descriptor_value") == result(load) and alias.get("return_block") == ret["block"] and
         source_span({"span": alias.get("source_span")},2677,2695), "different actual returned descriptor alias ancestry")
    final_branch = shared_join(result(final_guard), result(final_cmp), guard_branch["targets"][1], guard_branch["targets"][0])
    need(final_branch["targets"][0] == ret["block"], "true final equality branch does not return exact descriptor alias")
    # Every bound slot and both joined temporaries have the exact
    # independently identified writes, not merely a matching total.
    mid_init = one(stores_to("mid", result(int_cast)), "different exact midpoint slot")
    expected_bound_writes = {"lo": [lo_initial, lo_update], "hi": [hi_initial, hi_update], "mid": [mid_init]}
    for name, expected in expected_bound_writes.items():
        actual = stores_to(name)
        need(actual == expected or (len(actual) == len(expected) and all(op in actual for op in expected)),
             "unexpected additional/missing lower-bound local write: " + name)
    expected_symbols = set(slot_symbols.values()) | set(join_write_inventory)
    actual_store_symbols = {place_by_id[op["places"][0]]["symbol"] for op in instructions if op["op"] == "store"}
    declaration_rows = [op for op in instructions if op["op"] == "declare"]
    declarations = [op.get("symbol") for op in declaration_rows]
    expected_slot_types = {symbol:"int" for symbol in slot_symbols.values()}
    expected_slot_types.update({symbol:"bool" for symbol in join_write_inventory})
    need(len(join_write_inventory) == 2 and len(expected_symbols) == 5 and actual_store_symbols == expected_symbols and
         set(declarations) == expected_symbols and len(declarations) == 5 and
         all(op.get("type") == expected_slot_types[op["symbol"]] for op in declaration_rows) and
         all(p.get("type") == expected_slot_types[p["symbol"]] for p in places if p.get("kind") == "symbol" and p.get("symbol") in expected_symbols),
         "different complete private local typed declaration/write roster")
    for start, end, branch in ((2427,2437,initial_branch), (2700,2710,final_branch)):
        miss = one([row for row in returns if source_span(row,start,end)], "different nil miss return")
        val = miss["inputs"][0]
        target = branch["targets"][0 if start == 2427 else 1]
        need(value_by_id[val]["type"] == result_slice and producers.get(val, {}).get("op") == "zero" and
             follows_jumps(target, miss["block"]), "different ordered typed nil descriptor return")
    return {"checked": True, "status": "local_ir_checked", "root": ORIGINAL_ID,
            "blocks": block_count, "instructions": local["instructions"], "values": local["values"], "places": local["places"],
            "operations": counts, "receiver": receiver, "formal_rows": formals, "branches": len(branches), "jumps": len(jumps),
            "direct_receiver_fields": 6, "nested_fields": 3, "midpoint_value": result(int_cast),
            "returned_receiver_descriptor": alias, "startup_expanded": False, "emission_authority": False}


def verified_method_fragment(checked, output):
    local = checked["focused_source_calls"]["local_body"]
    observation = local.get("fragment")
    need(isinstance(observation, dict) and observation.get("status") == "fragment_rendered" and not observation.get("failure") and
         observation.get("receipt") is None, "missing exact distinct no-stock method fragment observation")
    receipt = observation.get("method_receipt")
    need(isinstance(receipt, dict) and receipt.get("declaration") == local["declaration"] and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         len(local["returned_receiver_descriptors"]) == 1 and
         receipt.get("returned_receiver_descriptor") == local["returned_receiver_descriptors"][0],
         "different actual method fragment checked source/descriptor identity")
    rust, types_rust = receipt.get("rust_fragment"), receipt.get("rust_types")
    symbol = receipt.get("rust_symbol")
    need(isinstance(rust, str) and 0 < len(rust.encode()) <= 64*1024 and
         isinstance(types_rust, str) and 0 < len(types_rust.encode()) <= 64*1024 and
         isinstance(symbol, str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", symbol) and
         rust.startswith("pub fn " + symbol + "(") and sha(rust.encode()) == receipt.get("rust_sha256") and
         sha(types_rust.encode()) == receipt.get("rust_types_sha256"), "different actual renderer fragment/type module identity")
    metadata = receipt.get("metadata_only_types")
    need(isinstance(metadata, list) and len(metadata) == 1 and type(metadata[0].get("type_id")) is int and metadata[0]["type_id"] > 0 and
         len(metadata[0].get("canonical_len_symbols") or []) == 1 and metadata[0].get("canonical_len_uses") == 3,
         "different exact canonical len-only nonruntime type metadata")
    len_symbol = metadata[0]["canonical_len_symbols"][0]
    length_rows = [row for row in local["instruction_rows"] if row["op"] == "len"]
    need(type(len_symbol) is int and len_symbol > 0 and len(length_rows) == 3 and
         all(row.get("symbol") == len_symbol and row.get("type") == "int" for row in length_rows),
         "different actual source length metadata and typed operation identity")
    records = receipt.get("records")
    need(isinstance(records, list) and 0 < len(records) <= 64, "missing complete generated nominal record roster")
    ids, names, named, complete = set(), set(), {}, []
    for row in records:
        typ_id, name, fields = row.get("type_id"), row.get("rust_name"), row.get("fields")
        need(type(typ_id) is int and typ_id > 0 and typ_id not in ids and name == "Record_" + str(typ_id) and name not in names and
             isinstance(row.get("go_type"), str) and row["go_type"] and isinstance(fields, list) and len(fields) <= 128,
             "different complete generated record identity")
        ids.add(typ_id); names.add(name)
        if row.get("go_owner"):
            need(row["go_type"] not in named and row["go_type"].startswith(row["go_owner"] + "."), "different actual named record owner")
            named[row["go_type"]] = row
        else:
            need(row["go_type"].startswith("struct{"), "non-record anonymous concrete type in generated roster")
        decl = "#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct " + name + " {\n"
        field_names = set()
        for ordinal, field in enumerate(fields):
            rn, rt = field.get("rust_name"), field.get("rust_type")
            need(field.get("ordinal") == ordinal and isinstance(field.get("go_name"), str) and
                 isinstance(field.get("go_type"), str) and isinstance(rn, str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", rn) and
                 rn not in field_names and isinstance(rt, str) and rt and "\n" not in rt,
                 "different actual checked field ABI row")
            field_names.add(rn)
            decl += "    pub " + rn + ": " + rt + ",\n"
        decl += "}\n"
        need(sha(decl.encode()) == row.get("rust_sha256"), "generated record does not match complete field roster")
        complete.append(decl + "\n")
    need("".join(complete) == types_rust, "generated type module does not exactly match all record rows")
    recv_name = "treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry_name = "treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    value_name = "treedb.dev/engine/page.ValuePtr"
    expected = {
        recv_name: ("treedb.dev/internal/valuelog", [("K","uint8"), ("DistinctFileIDs","[]uint32"),
            ("Entries","[]"+entry_name), ("ptrArena","[]"+value_name)]),
        entry_name: ("treedb.dev/internal/valuelog", [("SubIndex","uint8"), ("Ptrs","[]"+value_name)]),
        value_name: ("treedb.dev/engine/page", [("Offset","uint64"), ("Length","uint32"), ("FileID","uint32")]),
    }
    need(set(named) == set(expected), "different actual complete original nominal record roster")
    for key, (owner, fields) in expected.items():
        row = named[key]
        need(row.get("go_owner") == owner and [(f["go_name"],f["go_type"]) for f in row["fields"]] == fields,
             "different actual complete original record fields: " + key)
    receiver_type = "crate::go_memory::Ptr<crate::go_memory_types::" + named[recv_name]["rust_name"] + ">"
    result_type = "crate::go_memory::Slice<crate::go_memory_types::" + named[value_name]["rust_name"] + ">"
    need(receipt.get("receiver") == {"go_type":"*"+recv_name,"rust_type":receiver_type} and
         receipt.get("params") == [{"go_type":"uint8","rust_type":"u8"}] and
         receipt.get("results") == [{"go_type":"[]"+value_name,"rust_type":result_type}] and
         receiver_type in rust and result_type in rust, "different actual generated complete nominal method ABI")
    assets = receipt.get("runtime_assets")
    need(isinstance(assets, list) and 1 <= len(assets) <= 2, "different exact generated method runtime asset roster")
    compiler_root = Path(__file__).resolve(strict=True).parents[2]
    memory_path = "internal/compiler/runtime/go_memory.rs"
    memory = physical(compiler_root / memory_path).read_bytes()
    memory_blob = git(compiler_root,"rev-parse","HEAD:"+memory_path).strip().decode()
    need(git_blob(memory) == memory_blob, "different exact checked memory runtime source blob")
    expected_assets = {"go_memory.rs": sha(memory)}
    asset_bytes = {"go_memory.rs": memory}
    runtime_sources = [{"asset":"go_memory.rs","source_path":memory_path,"source_git_blob":memory_blob}]
    if "crate::typed_ir_runtime::" in rust + types_rust:
        primitive_path = "internal/compiler/typed_ir_rust.go"
        primitive = physical(compiler_root / primitive_path).read_bytes()
        primitive_blob = git(compiler_root,"rev-parse","HEAD:"+primitive_path).strip().decode()
        need(git_blob(primitive) == primitive_blob, "different exact checked primitive runtime source blob")
        marker = b"const typedIRRustRuntime = " + bytes([96])
        start = primitive.index(marker) + len(marker)
        end = primitive.index(bytes([96]), start)
        expected_assets["typed_ir_runtime.rs"] = sha(primitive[start:end])
        asset_bytes["typed_ir_runtime.rs"] = primitive[start:end]
        runtime_sources.append({"asset":"typed_ir_runtime.rs","source_path":primitive_path,"source_git_blob":primitive_blob,
                                "go_start":start,"go_end":end})
    need({row.get("path"):row.get("sha256") for row in assets} == expected_assets and len(assets) == len(expected_assets),
         "different exact embedded runtime asset hashes")
    # The fragment receipt is source evidence only, not a crate/output
    # project. Preserve exact bytes for a later independently scoped
    # Go-free execution proof without compiler/source replay.
    files = [("method.rs", rust.encode()), ("go_memory_types.rs", types_rust.encode()),
             ("method-fragment.json", (json.dumps(receipt, indent=2, sort_keys=True)+"\n").encode())] + sorted(asset_bytes.items())
    for name, data in files:
        path = output / name
        need(not path.exists() and not path.is_symlink(), "method fragment evidence path not fresh")
        with path.open("xb") as handle:
            handle.write(data)
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":receipt["rust_sha256"],
            "rust_types_sha256":receipt["rust_types_sha256"],"records":len(records),
            "named_records":sorted(named),"receiver":receipt["receiver"],"params":receipt["params"],"results":receipt["results"],
            "runtime_assets":assets,"runtime_sources":runtime_sources,"metadata_only_types":metadata,
            "method_fragment_json_sha256":sha((output/"method-fragment.json").read_bytes()),
            "returned_receiver_descriptor":receipt["returned_receiver_descriptor"],
            "startup_authority":False,"application_authority":False}


def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         admission.get("diagnostic_local_body") is True and admission.get("diagnostic_local_fragment") is True and
         not admission.get("diagnostic_fragment_only_stop") and admission.get("selected_package_rows") == selection["package_count"] and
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
            observed["actual_receipt_controls"] = verify_actual_receipt_controls(checked, receipt)
    return observed

def verified_compiler_refusal(diagnostics, reject, selection, receipt, report):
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
    checked = typed["archive_source_admission"]["diagnostic_checked_source"]
    admission["focused_method_fragment"] = verified_method_fragment(checked, diagnostics.parent)
    return "original_method_fragment_rendered_no_execution"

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

def must_refuse(operation, reason):
    try:
        operation()
    except ProbeError:
        return True
    raise ProbeError("invalid indexed method evidence accepted: " + reason)


def verify_receipt_controls(proof):
    # Pure receipt-shape controls before the actual source observation.
    receipt = {"go_mod_sha256": "m", "go_sum_sha256": "s", "go_sha256": "file", "declaration_sha256": "decl"}
    selected = {"external_pins": [], "local_source_pins": {"main.go": "good"}}
    pin = {"GoModSHA": "m", "GoSumSHA": "s", "Modules": [], "LocalSourceSHA": {"main.go": "good"}}
    verify_external_pins(pin, selected, receipt, diagnostic=True)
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
             "complete_direct_static_census": True, "local_body_requested": True, "local_fragment_requested": True, "status": "complete_static_census",
             "bodies": [decl], "sites": sites, "indexed_owners": 1, "indexed_declarations": 1, "visited_nodes": 5}
    checked = {"packages": [owner], "focused_source_calls": focus}
    need(verified_focus(checked, receipt)["complete"], "valid exact method source receipt control rejected")
    wrong = dict(focus, bodies=[dict(decl, signature="different")])
    row_mismatch = must_refuse(lambda: verified_focus(dict(checked, focused_source_calls=wrong), receipt), "complete row mismatch")
    edge_wrong = [dict(x, site=dict(x["site"])) for x in sites]
    edge_wrong[2]["site"]["kind"] = "builtin"
    edge_mismatch = must_refuse(lambda: verified_focus(dict(checked, focused_source_calls=dict(focus, sites=edge_wrong)), receipt),
                               "wrong original conversion call")
    refused = dict(focus, local_body={"schema": "go2rust-archive-diagnostic-focused-local-ir/v1",
                    "root": ORIGINAL_ID, "startup_expanded": False, "emission_authority": False,
                    "status": "refused", "failure": "pure control"})
    incomplete = must_refuse(lambda: verified_local_body(dict(checked, focused_source_calls=refused), receipt),
                            "incomplete local IR status")
    return {"local_pin_identity": pins, "full_checked_row_identity": row_mismatch,
            "conversion_edge_identity": edge_mismatch, "local_ir_refusal_not_qualification": incomplete}


def verify_actual_receipt_controls(checked, receipt):
    # Mutations of the already measured compact local evidence only,
    # never another source/compiler/application invocation.
    focus = checked["focused_source_calls"]
    local = focus["local_body"]
    def copy_local():
        return json.loads(json.dumps(local))
    def check(row):
        return verified_local_body(dict(checked, focused_source_calls=dict(focus, local_body=row)), receipt)
    wrong = copy_local()
    alias = wrong["returned_receiver_descriptors"][0]
    alias["receiver_field_place"] = alias["field_place"]
    root_alias = must_refuse(lambda: check(wrong), "wrong returned receiver alias ancestry")
    wrong = copy_local()
    alias = wrong["returned_receiver_descriptors"][0]
    alias["descriptor_value"] = next(row["inputs"][0] for row in wrong["returns"] if row["inputs"][0] != alias["descriptor_value"])
    return_alias = must_refuse(lambda: check(wrong), "wrong returned descriptor SSA")
    wrong = copy_local()
    alias = wrong["returned_receiver_descriptors"][0]
    index = next(p for p in wrong["place_rows"] if p["id"] == alias["index_place"])
    index["index"] = index["base"]
    wrong_index = must_refuse(lambda: check(wrong), "wrong receiver index value")
    wrong = copy_local()
    shift = one([op for op in wrong["instruction_rows"] if op["op"] == "binary" and source_span(op,2498,2514)],
                "different actual shift control target")
    producer = one([op for op in wrong["instruction_rows"] if shift["inputs"][1] in op.get("results", [])],
                   "different actual shift constant control target")
    producer["scalar_constant"] = "2"
    shift_count = must_refuse(lambda: check(wrong), "wrong midpoint shift")
    wrong = copy_local()
    cmp = one([op for op in wrong["instruction_rows"] if op["op"] == "binary" and source_span(op,2521,2555)],
              "different actual midpoint comparison control target")
    branch = one([r for r in wrong["branches"] if r["inputs"] == cmp["results"]], "different actual midpoint branch control target")
    branch["targets"].reverse()
    swapped_mid = must_refuse(lambda: check(wrong), "swapped ordered midpoint branch targets")
    wrong = copy_local()
    alias = wrong["returned_receiver_descriptors"][0]
    branch = one([r for r in wrong["branches"] if r["targets"][0] == alias["return_block"]], "different actual final branch control target")
    branch["targets"].reverse()
    swapped_final = must_refuse(lambda: check(wrong), "swapped ordered final branch targets")
    wrong = copy_local()
    loop = one([op for op in wrong["instruction_rows"] if op["op"] == "binary" and source_span(op,2475,2482)],
               "different actual loop predicate control target")
    wrong["jumps"] = [r for r in wrong["jumps"] if not (r["target"] == loop["block"] and r["block"] > loop["block"])]
    missing_backedge = must_refuse(lambda: check(wrong), "missing lower-bound backedge")
    wrong = copy_local()
    miss = one([r for r in wrong["returns"] if source_span(r,2700,2710)], "different actual nil return control target")
    miss["inputs"] = [wrong["returned_receiver_descriptors"][0]["descriptor_value"]]
    wrong_nil = must_refuse(lambda: check(wrong), "descriptor value substituted for nil miss")
    wrong = copy_local()
    initial_len = one([op for op in wrong["instruction_rows"] if op["op"] == "len" and source_span(op,2455,2469)],
                      "different actual initialization edge control")
    final_guard = one([op for op in wrong["instruction_rows"] if op["op"] == "binary" and source_span(op,2608,2627)],
                      "different final guard control")
    init_jump = one([r for r in wrong["jumps"] if r["block"] == initial_len["block"]], "different actual initialization jump control")
    init_jump["target"] = final_guard["block"]
    wrong_entry = must_refuse(lambda: check(wrong), "initialized path bypasses binary search")
    wrong = copy_local()
    lo_next = one([op for op in wrong["instruction_rows"] if op["op"] == "binary" and source_span(op,2566,2573)],
                  "different actual lo update control")
    lo_store = one([op for op in wrong["instruction_rows"] if op["op"] == "store" and op["inputs"] == lo_next["results"]],
                   "different actual lo store control")
    added = dict(lo_store, index=lo_store["index"] + 1)
    for op in wrong["instruction_rows"]:
        if op["block"] == added["block"] and op["index"] >= added["index"]:
            op["index"] += 1
    pos = wrong["instruction_rows"].index(lo_store)
    wrong["instruction_rows"].insert(pos+1, added)
    wrong["instructions"] += 1
    wrong["operations"]["store"] += 1
    extra_write = must_refuse(lambda: check(wrong), "extra local bound write")
    wrong = copy_local()
    lo_place = one([p for p in wrong["place_rows"] if p["id"] == lo_store["places"][0]], "different actual local address control")
    address_id = wrong["values"]+1
    wrong["value_rows"].append({"id": address_id, "type": "*int"})
    wrong["values"] += 1
    added = dict(lo_store, op="op_13", inputs=[], results=[address_id], places=[lo_place["id"]], index=lo_store["index"]+1)
    for op in wrong["instruction_rows"]:
        if op["block"] == added["block"] and op["index"] >= added["index"]:
            op["index"] += 1
    pos = next(i for i,op in enumerate(wrong["instruction_rows"]) if op["block"] == lo_store["block"] and op["index"] == lo_store["index"])
    wrong["instruction_rows"].insert(pos+1, added)
    wrong["instructions"] += 1
    wrong["operations"]["op_13"] = 1
    serialized_address = must_refuse(lambda: check(wrong), "serialized local address operation")
    return {"returned_receiver_alias_ancestry": root_alias, "returned_descriptor_identity": return_alias,
            "receiver_index_identity": wrong_index, "midpoint_shift_identity": shift_count,
            "ordered_midpoint_targets": swapped_mid, "ordered_final_targets": swapped_final,
            "loop_backedge": missing_backedge, "typed_nil_miss": wrong_nil,
            "initialized_loop_entry": wrong_entry, "additional_bound_write": extra_write,
            "serialized_address_operation": serialized_address}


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
    report = {"schema": "rg-fresh-original-valuelog-subindex-fragment/v1",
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-subindex-fragment-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-subindex-fragment-source-probe",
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
            report["outcome"] = verified_compiler_refusal(diagnostics, reject, report["selection"], receipt, report)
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
                          "ordinary_project_emitted": False,
                          "method_fragment_rendered": (admission.get("focused_method_fragment") or {}).get("status") == "fragment_rendered",
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
