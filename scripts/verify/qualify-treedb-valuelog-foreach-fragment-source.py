#!/usr/bin/env python3
"""Fresh pinned original ForEach two-method fragment source proof, no execution."""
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
DECL_START, DECL_END = 2858, 3082
DECL_BLOB = "9d2f06a73d9874c46bc042da2b60085484c09cbb"
ORIGINAL_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.ForEachSubIndexPtr"
SUBINDEX_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.SubIndexPtrs"
SUBINDEX_START, SUBINDEX_END = 2305, 2712
SUBINDEX_BLOB = "cd2bb1a6c11f295461708644ff698a3ae9d47da8"
ROOT_SIGNATURE = "func(subIndex uint8, fn func(treedb.dev/engine/page.ValuePtr) error) error"
SUBINDEX_SIGNATURE = "func(subIndex uint8) []treedb.dev/engine/page.ValuePtr"
RECEIVER = "*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
SITES = [(2403, 2417, b"len(s.Entries)", "", "len", "builtin", False, ""),
         (2455, 2469, b"len(s.Entries)", "", "len", "builtin", False, ""),
         (2494, 2515, b"int(uint(lo+hi) >> 1)", "", "", "conversion", False, ""),
         (2498, 2509, b"uint(lo+hi)", "", "", "conversion", False, ""),
         (2613, 2627, b"len(s.Entries)", "", "len", "builtin", False, ""),
         (2987, 3011, b"s.SubIndexPtrs(subIndex)", "treedb.dev/internal/valuelog", "SubIndexPtrs", "direct_method", False, ""),
         (3026, 3033, b"fn(ptr)", "treedb.dev/internal/valuelog", "fn", "indirect", False, "indirect")]
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-foreach-fragment-source-probe/main.go"
COMMAND_BYTES = b"""package main

import (
    "treedb.dev/engine/page"
    "treedb.dev/internal/valuelog"
)

func main() {
    var summary *valuelog.LeafFrameValuePtrSummary
    _ = summary.ForEachSubIndexPtr(3, func(page.ValuePtr) error { return nil })
}
"""
COMPILER_PARENT = "2c5c1bcb5e14dc6ee8a9a0e35f7be7a0905994ef"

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
    need(git_blob(data[DECL_START:DECL_END]) == DECL_BLOB and git_blob(data[SUBINDEX_START:SUBINDEX_END]) == SUBINDEX_BLOB,
         "different exact two original declaration bytes")
    root_decl, subindex_decl = data[DECL_START:DECL_END], data[SUBINDEX_START:SUBINDEX_END]
    root_body, subindex_body = root_decl[root_decl.index(b"{"):], subindex_decl[subindex_decl.index(b"{"):]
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
        b"", b"?? cmd/rg-valuelog-foreach-fragment-source-probe/main.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(root_decl), "body_sha256": sha(root_body),
            "subindex":{"id":SUBINDEX_ID,"go_start":SUBINDEX_START,"go_end":SUBINDEX_END,
                        "declaration_git_blob":SUBINDEX_BLOB,"declaration_sha256":sha(subindex_decl),"body_sha256":sha(subindex_body)},
            "nominal_type_sources": type_sources,
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-valuelog-foreach-fragment-source-probe/main.go\n",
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
    entry = by.get("treedb.dev/cmd/rg-valuelog-foreach-fragment-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-foreach-fragment-source-probe")):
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

def one(rows, reason):
    need(len(rows) == 1, reason)
    return rows[0]

def checked_method(rows, receipt, *, child=False):
    owner = next((row for row in rows if row.get("package") == OWNER), None)
    if owner is None or owner.get("status") != "source_typechecked":
        return None
    row_id = SUBINDEX_ID if child else ORIGINAL_ID
    start,end = (SUBINDEX_START,SUBINDEX_END) if child else (DECL_START,DECL_END)
    expected = receipt["subindex"] if child else receipt
    matches = [decl for decl in owner.get("declarations") or [] if decl.get("go_file") == ORIGINAL and
               decl.get("go_start") == start and decl.get("go_end") == end]
    row = one(matches,"source-typechecked owner lacks exact original checked method declaration")
    need(row.get("id") == row_id and row.get("go_sha256") == receipt["go_sha256"] and
         row.get("declaration_sha256") == expected["declaration_sha256"] and row.get("body_sha256") == expected["body_sha256"] and
         row.get("status") == "source_checked_unprobed" and row.get("role") == "method" and row.get("generic") is False and
         row.get("go_signature") == (SUBINDEX_SIGNATURE if child else ROOT_SIGNATURE),
         "different exact original checked declaration identity, body or concrete signature")
    return row

def checked_original_declaration(rows, receipt):
    return checked_method(rows,receipt)

def verified_focus(checked, receipt):
    focus = checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema") == "go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root") == ORIGINAL_ID and focus.get("complete_direct_static_census") is True and
         focus.get("local_body_requested") is True and focus.get("local_fragment_requested") is True and
         focus.get("status") == "complete_static_census" and not focus.get("failure") and
         len(focus.get("bodies") or []) == 2 and len(focus.get("sites") or []) == 7 and
         focus.get("indexed_owners") == 1 and 0 < focus.get("indexed_declarations",0) <= 4096 and
         0 < focus.get("visited_nodes",0) <= 100000,
         "different actual complete original two-method direct-static focus")
    root,child = checked_method(checked["packages"],receipt),checked_method(checked["packages"],receipt,child=True)
    need(root is not None and child is not None and focus["bodies"] == [root,child],
         "different actual ordered root/callee checked declaration closure")
    direct_selection = None
    for start,end,body_bytes,package,name,kind,generic,boundary in SITES:
        edge = one([edge for edge in focus["sites"] if edge.get("site",{}).get("go_start") == start],
                   "different exact selected original focus site")
        site = edge["site"]
        site_owner = ORIGINAL_ID if start >= DECL_START else SUBINDEX_ID
        target = SUBINDEX_ID if kind == "direct_method" else ""
        need(edge.get("boundary","") == boundary and site.get("owner") == site_owner and
             site.get("kind") == kind and site.get("invocation") == "call" and site.get("target","") == target and
             site.get("target_package","") == package and site.get("target_name","") == name and
             bool(site.get("generic")) == generic and not site.get("closure_depth") and
             site.get("go_file") == ORIGINAL and site.get("go_sha256") == receipt["go_sha256"] and
             site.get("go_end") == end and site.get("call_sha256") == sha(body_bytes),
             "different exact actual source edge or dynamic boundary")
        if kind == "direct_method":
            selection = site.get("selection")
            need(site.get("receiver") == RECEIVER and selection == [2] and type(selection[0]) is int,
                 "different actual direct nonpromoted receiver method selection")
            direct_selection = selection
        else:
            need(not site.get("receiver") and not site.get("selection"),"unexpected receiver selection on nonmethod call")
    need(direct_selection is not None,"missing actual direct checked receiver method")
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":2,"ordered_body_ids":[ORIGINAL_ID,SUBINDEX_ID],
            "sites":7,"direct_method_sites":1,"direct_method_selection":direct_selection,"builtin_sites":3,"conversion_sites":2,
            "dynamic_indirect_sites":1,"dynamic_callback_resolved":False,
            "dynamic_callback":{"owner":ORIGINAL_ID,"source_start":3026,"source_end":3033,"name":"fn","boundary":"indirect"}}

def exact_span(value,start,end):
    return value == {"known":True,"go_start":start,"go_end":end}

def checked_local_closure(checked, receipt):
    focus = checked["focused_source_calls"]
    local = focus.get("local_body")
    need(isinstance(local,dict) and local.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root") == ORIGINAL_ID and local.get("status") == "local_method_closure_checked" and not local.get("failure") and
         local.get("declaration") == focus["bodies"][0] and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and isinstance(local.get("fragment"),dict) and
         all(local.get(k) == 0 for k in ("blocks","instructions","values","places")) and
         all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns",
                                        "receiver","branches","jumps","returned_receiver_descriptors")),
         "different actual separate two-method local-IR report or unexpected singleton/fragment authority")
    c = local.get("method_closure")
    need(isinstance(c,dict) and c.get("schema") == "go2rust-archive-diagnostic-focused-two-method-ir/v1" and
         c.get("startup_authority") is False and c.get("emission_authority") is False and c.get("dynamic_target_resolved") is False,
         "different actual bounded two-method local IR authority")
    bodies=c.get("bodies")
    need(isinstance(bodies,list) and len(bodies)==2 and [row.get("declaration") for row in bodies]==focus["bodies"],
         "different actual two original checked method frames")
    positive = lambda i: type(i) is int and i>0
    need(all(positive(row.get("instance")) and positive(row.get("symbol")) and
             all(type(row.get(k)) is int and 0<row[k]<=bound for k,bound in (("blocks",256),("instructions",8192),("values",8192),("places",8192)))
             for row in bodies) and bodies[0]["instance"]!=bodies[1]["instance"] and bodies[0]["symbol"]!=bodies[1]["symbol"] and
         all(sum(row[k] for row in bodies)<=bound for k,bound in (("blocks",256),("instructions",8192),("values",8192),("places",8192))),
         "different independently bounded two method graph frame extent")
    child=c.get("child_source_proof")
    alias={"descriptor_value":51,"field_place":46,"index_place":45,"receiver_field_place":43,"return_block":18,
           "source_span":{"known":True,"go_start":2677,"go_end":2695}}
    extent={"blocks":20,"instructions":68,"values":52,"places":46}
    need(isinstance(child,dict) and child.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         child.get("root")==SUBINDEX_ID and child.get("declaration")==focus["bodies"][1] and
         child.get("status")=="local_ir_checked" and not child.get("failure") and child.get("startup_expanded") is False and
         child.get("emission_authority") is False and not child.get("fragment") and not child.get("method_closure") and
         all(child.get(k)==v==bodies[1][k] for k,v in extent.items()) and
         child.get("returned_receiver_descriptors")==[alias] and not child.get("calls") and
         child.get("operations")=={"binary":8,"const":4,"convert":2,"declare":5,"is_nil":1,"len":3,"load":30,"store":11,"zero":4} and
         len(child.get("branches") or [])==6 and len(child.get("jumps") or [])==11 and len(child.get("returns") or [])==3,
         "different independently verified original child source/physical rejoin and alias")
    direct,dynamic,range_row,error=c.get("static_call"),c.get("dynamic_call"),c.get("range"),c.get("error")
    need(all(isinstance(x,dict) for x in (direct,dynamic,range_row,error)),"missing actual distinct physical calls/range/error receipts")
    need(exact_span(direct.get("source"),2987,3011) and direct.get("dynamic") is False and
         direct.get("target_instance")==bodies[1]["instance"] and direct.get("target_symbol")==bodies[1]["symbol"] and
         positive(direct.get("receiver_value")) and not direct.get("formal_symbol") and direct.get("signature")==SUBINDEX_SIGNATURE and
         isinstance(direct.get("inputs"),list) and len(direct["inputs"])==1 and positive(direct["inputs"][0]) and
         positive(direct.get("callee")) and positive(direct.get("result")) and positive(direct.get("block")) and
         type(direct.get("index")) is int and direct["index"]>=0,"different actual direct local bound method call")
    need(exact_span(dynamic.get("source"),3026,3033) and dynamic.get("dynamic") is True and
         not dynamic.get("target_instance") and not dynamic.get("target_symbol") and not dynamic.get("receiver_value") and
         positive(dynamic.get("formal_symbol")) and dynamic.get("signature")=="func(treedb.dev/engine/page.ValuePtr) error" and
         isinstance(dynamic.get("inputs"),list) and len(dynamic["inputs"])==1 and positive(dynamic["inputs"][0]) and
         positive(dynamic.get("callee")) and dynamic["callee"]!=direct["callee"] and positive(dynamic.get("result")) and
         positive(dynamic.get("block")) and type(dynamic.get("index")) is int and dynamic["index"]>=0,
         "different actual unresolved formal callback invocation")
    need(exact_span(range_row.get("source"),2967,3068) and range_row.get("descriptor")==direct["result"] and
         range_row.get("init_block")==direct["block"] and range_row.get("continue_block")==dynamic["block"] and
         all(positive(range_row.get(k)) for k in ("state","next_block","exhausted_block","element","element_symbol")) and
         len({range_row["init_block"],range_row["next_block"],range_row["continue_block"],range_row["exhausted_block"]})==4 and
         range_row.get("element_type")=="treedb.dev/engine/page.ValuePtr",
         "different actual once-sampled returned descriptor/range value receipt")
    need(error.get("callback_result")==dynamic["result"] and error.get("predicate_block")==dynamic["block"] and
         all(positive(error.get(k)) for k in ("symbol","nil_predicate","error_target","continue_target","error_return_block","error_return_value","nil_return_block","nil_return_value")) and
         error["error_target"]!=error["continue_target"] and error["error_return_block"]!=error["nil_return_block"] and
         error["error_return_value"]!=error["nil_return_value"] and error["symbol"]!=dynamic["formal_symbol"],
         "different actual callback result/error forwarding/nil exhaustion receipt")
    # The compiler's local closure proof contains the actual checked
    # roots and physical relationship receipts; it does not expose a
    # second complete root instruction table or a callable ABI.
    return {"checked":True,"status":local["status"],"root":ORIGINAL_ID,"bodies":bodies,
            "static_call":direct,"dynamic_call":dynamic,"range":range_row,"error":error,
            "child_source_alias":alias,"startup_expanded":False,"emission_authority":False,"dynamic_target_resolved":False}

def verified_focus_controls(checked,receipt):
    import copy
    def refuse_focus(value,label):
        return must_refuse(lambda:verified_focus(value,receipt),label)
    def refuse_local(value,label):
        return must_refuse(lambda:checked_local_closure(value,receipt),label)
    missing=copy.deepcopy(checked)
    missing["focused_source_calls"]["bodies"].pop()
    body=refuse_focus(missing,"missing actual direct callee checked body")
    wrong=copy.deepcopy(checked)
    edge=one([e for e in wrong["focused_source_calls"]["sites"] if e["site"]["go_start"]==3026],"missing dynamic source control")
    edge["site"]["kind"]="direct_method";edge["site"]["target"]=SUBINDEX_ID;edge["boundary"]=""
    dynamic=refuse_focus(wrong,"invented resolved dynamic callback source target")
    wrong=copy.deepcopy(checked)
    edge=one([e for e in wrong["focused_source_calls"]["sites"] if e["site"]["go_start"]==2987],"missing direct method source control")
    edge["site"]["target"]=ORIGINAL_ID
    target=refuse_focus(wrong,"different actual direct method target")
    wrong=copy.deepcopy(checked)
    edge=one([e for e in wrong["focused_source_calls"]["sites"] if e["site"]["go_start"]==2987],"missing exact selection control")
    edge["site"]["selection"]=[3]
    selection=refuse_focus(wrong,"different actual selection index")
    wrong=copy.deepcopy(checked)
    local=wrong["focused_source_calls"]["local_body"]
    local["receiver"]={"injected":True}
    singleton=refuse_local(wrong,"invented singleton IR receiver in separate closure receipt")
    wrong=copy.deepcopy(checked)
    c=wrong["focused_source_calls"]["local_body"]["method_closure"]
    c["dynamic_call"]["target_instance"]=c["static_call"]["target_instance"]
    physical_dynamic=refuse_local(wrong,"fabricated physical dynamic target")
    wrong=copy.deepcopy(checked)
    c=wrong["focused_source_calls"]["local_body"]["method_closure"]
    c["range"]["descriptor"]=c["dynamic_call"]["result"]
    descriptor=refuse_local(wrong,"different sampled returned descriptor")
    wrong=copy.deepcopy(checked)
    c=wrong["focused_source_calls"]["local_body"]["method_closure"]
    c["error"]["callback_result"]=c["static_call"]["result"]
    error=refuse_local(wrong,"different callback error result")
    wrong=copy.deepcopy(checked)
    c=wrong["focused_source_calls"]["local_body"]["method_closure"]
    c["child_source_proof"]["returned_receiver_descriptors"][0]["descriptor_value"]+=1
    child=refuse_local(wrong,"different child receiver descriptor proof")
    return {"missing_direct_body":body,"fabricated_dynamic_source_target":dynamic,"wrong_direct_target":target,
            "wrong_direct_selection_index":selection,"unexpected_singleton_receiver":singleton,
            "fabricated_physical_dynamic_target":physical_dynamic,"wrong_range_descriptor":descriptor,
            "wrong_callback_error_result":error,"wrong_child_alias":child}

def verified_package_module_join(modules,packages):
    by={m["path"]:m for m in modules}
    need(len(by)==len(modules),"different exact module owner roster")
    for row in packages:
        owner=by.get(row.get("module"))
        if owner is not None and owner.get("status")=="refused":
            need(row.get("status")=="blocked_by_module" and row.get("failure")==owner.get("failure"),
                 "different actual package blockage from refused module")
        else:
            need(row.get("status")!="blocked_by_module","package blockage without actual refused owning module")

def verified_ordinary_boundary(typed,admission):
    need(admission.get("typecheck_started") is False and typed.get("graph_state")=="not_built" and
         not typed.get("functions") and not typed.get("override_candidates"),
         "contradictory ordinary preflight/graph or override stage")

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
    verified_package_module_join(modules,packages)
    import copy
    counterfeit=copy.deepcopy(packages)
    victim=next((row for row in counterfeit if any(m.get("path")==row.get("module") and m.get("status")=="manifest_authenticated" for m in modules)),None)
    need(victim is not None,"missing actual authenticated-owner package for adverse blockage control")
    victim["status"]="blocked_by_module";victim["failure"]="counterfeit module blockage"
    moduleControl=must_refuse(lambda:verified_package_module_join(modules,counterfeit),"fabricated authenticated-owner blockage")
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
            observed["focused_local_ir"] = checked_local_closure(checked, receipt)
            observed["actual_receipt_controls"] = verified_focus_controls(checked, receipt)
            observed["actual_receipt_controls"]["wrong_module_blockage"] = moduleControl
    return observed

def verified_closure_fragment(checked, go_root):
    local = checked["focused_source_calls"]["local_body"]
    detail = local["method_closure"]
    observation = local.get("fragment") or {}
    need(observation.get("status") == "fragment_rendered" and not observation.get("failure") and
         all(observation.get(k) is None for k in ("receipt","method_receipt","search_method_receipt")),
         "actual original closure fragment refused or different: " + str(observation.get("failure","")))
    receipt = observation.get("closure_receipt")
    need(isinstance(receipt,dict) and receipt.get("schema") == "go2rust-focused-local-two-method-fragment/v1" and
         receipt.get("package_module") == "ir_pkg_1_g_valuelog" and receipt.get("caller_owned_callback_abi") is True and
         all(receipt.get(k) is False for k in ("dynamic_target_resolved","nil_callback_execution_qualified","startup_authority","application_authority")) and
         receipt.get("returned_child_receiver_descriptor") == detail["child_source_proof"]["returned_receiver_descriptors"][0],
         "different actual checked closure fragment authority/source/alias")
    root,child = receipt["root_method"],receipt["child_method"]
    for method,frame,decl in zip((root,child),detail["bodies"],("ForEachSubIndexPtr","SubIndexPtrs")):
        symbol = "s_"+str(frame["symbol"])+"_g_"+decl
        rust=method.get("rust_fragment")
        need(method.get("declaration")==frame["declaration"] and method.get("rust_symbol")==symbol and
             isinstance(rust,str) and 0<len(rust.encode())<=64*1024 and rust.startswith("pub fn "+symbol+"(") and
             sha(rust.encode()) == method.get("rust_sha256"),"different actual complete generated method source/symbol")
    types_rust=receipt.get("rust_types")
    need(isinstance(types_rust,str) and 0<len(types_rust.encode())<=64*1024 and
         sha(types_rust.encode())==receipt.get("rust_types_sha256"),"different generated full type module bytes")
    records=receipt.get("records")
    need(isinstance(records,list) and len(records)==6,"different exact full nominal/underlying record roster")
    recv_name="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry_name="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    value_name="treedb.dev/engine/page.ValuePtr"
    expected={
        recv_name:("treedb.dev/internal/valuelog",[("K","uint8"),("DistinctFileIDs","[]uint32"),("Entries","[]"+entry_name),("ptrArena","[]"+value_name)]),
        entry_name:("treedb.dev/internal/valuelog",[("SubIndex","uint8"),("Ptrs","[]"+value_name)]),
        value_name:("treedb.dev/engine/page",[("Offset","uint64"),("Length","uint32"),("FileID","uint32")]),
    }
    named={row["go_type"]:row for row in records if row.get("go_owner")}
    need(set(named)==set(expected) and sum(bool(row.get("go_owner")) for row in records)==3,"different actual nominal source owner roster")
    def record(name):
        return "crate::go_memory_types::"+named[name]["rust_name"]
    def rust_type(go_type):
        if go_type.startswith("[]"):return "crate::go_memory::Slice<"+rust_type(go_type[2:])+">"
        if go_type in named:return record(go_type)
        return {"uint8":"u8","uint32":"u32","uint64":"u64"}[go_type]
    complete,ids,shapes=[],set(),{key:0 for key in expected}
    for row in records:
        typ,name,fields=row["type_id"],row["rust_name"],row["fields"]
        need(type(typ) is int and typ>0 and typ not in ids and name=="Record_"+str(typ) and isinstance(fields,list),
             "different exact generated record identity")
        ids.add(typ)
        shape=[(field["go_name"],field["go_type"]) for field in fields]
        matched=one([key for key,(_,want) in expected.items() if shape==want],"different original nominal record field shape")
        shapes[matched]+=1
        if row.get("go_owner"):
            need(row["go_type"]==matched and row["go_owner"]==expected[matched][0],"different actual original nominal owner")
        else:
            need(row["go_type"].startswith("struct{"),"different actual anonymous underlying record")
        decl="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"
        for ordinal,field in enumerate(fields):
            gn,gt=shape[ordinal]
            need(field["ordinal"]==ordinal and field["rust_name"]=="f_"+str(ordinal)+"_g_"+gn and
                 field["rust_type"]==rust_type(gt),"different exact original field Rust ABI")
            decl+="    pub "+field["rust_name"]+": "+field["rust_type"]+",\n"
        decl+="}\n"
        need(sha(decl.encode())==row.get("rust_sha256"),"different exact reconstructed renderer record")
        complete.append(decl+"\n")
    need(all(n==2 for n in shapes.values()) and "".join(complete)==types_rust,"different complete actual named/underlying type module")
    receiver_type="crate::go_memory::Ptr<"+record(recv_name)+">"
    slice_type=rust_type("[]"+value_name)
    callback_type="crate::go_callable::Func<("+record(value_name)+",), crate::go_interface::InterfaceValue>"
    recv={"go_type":"*"+recv_name,"rust_type":receiver_type}
    key={"go_type":"uint8","rust_type":"u8"}
    error={"go_type":"error","rust_type":"crate::go_interface::InterfaceValue"}
    need(root.get("receiver")==child.get("receiver")==recv and root.get("params")==[key,{"go_type":"func("+value_name+") error","rust_type":callback_type}] and
         root.get("results")==[error] and child.get("params")==[key] and child.get("results")==[{"go_type":"[]"+value_name,"rust_type":slice_type}],
         "different exact original runtime receiver/formal/result ABI")
    root_rust,child_rust=root["rust_fragment"],child["rust_fragment"]
    def exact_rust_signature(method, params, result):
        raw=method["rust_fragment"]
        first=raw.splitlines()[0]
        pattern=r"pub fn "+re.escape(method["rust_symbol"])+r"\("+", ".join(
            r"mut ([A-Za-z_][A-Za-z0-9_]*): "+re.escape(t) for t in params)+r"\) -> "+re.escape(result)+r" \{"
        matched=re.fullmatch(pattern,first)
        need(matched is not None and len(set(matched.groups()))==len(params),"different exact emitted method first-line ABI")
    exact_rust_signature(root,[receiver_type,"u8",callback_type],error["rust_type"])
    exact_rust_signature(child,[receiver_type,"u8"],slice_type)
    need(receiver_type in root_rust and receiver_type in child_rust and callback_type in root_rust and error["rust_type"] in root_rust and
         slice_type in child_rust and root_rust.count(".call_or(")==2 and ".is_nil()" in root_rust and
         "crate::"+receipt["package_module"]+"::"+child["rust_symbol"]+"(" in root_rust and
         "crate::go_callable::" not in child_rust and "crate::go_interface::" not in child_rust,
         "different exact ordinary two-method function and forwarding source")
    metadata=receipt.get("metadata_only_types")
    child_ir=detail["child_source_proof"]
    lengths=[row for row in child_ir["instruction_rows"] if row["op"]=="len"]
    # Global symbol IDs differ between the singleton child proof and
    # the actual two-method graph; compare exact physical use count
    # and canonical metadata symbol roster rather than ID equality.
    need(isinstance(metadata,list) and len(metadata)==1 and len(metadata[0].get("canonical_len_symbols") or [])==1 and
         metadata[0].get("canonical_len_uses")==3 and not metadata[0].get("canonical_map_len_uses") and
         len(lengths)==3 and all(row.get("type")=="int" and type(row.get("symbol")) is int and row["symbol"]>0 for row in lengths),
         "different exact original child canonical len metadata")
    compiler_root=Path(__file__).resolve(strict=True).parents[2]
    def tracked(path):
        data=physical(compiler_root/path).read_bytes()
        blob=git(compiler_root,"rev-parse","HEAD:"+path).strip().decode()
        need(git_blob(data)==blob,"different exact compiler runtime source blob")
        return data,blob
    assets=receipt.get("runtime_assets")
    sources=receipt.get("runtime_sources")
    paths=["go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"]
    if "crate::typed_ir_runtime::" in root_rust+child_rust+types_rust:paths.append("typed_ir_runtime.rs")
    need(isinstance(assets,list) and isinstance(sources,list) and [row.get("path") for row in assets]==paths and
         [row.get("path") for row in sources]==paths,"different exact closure runtime asset/source inventory")
    statuses=[];asset_bytes={}
    fixed={"go_memory.rs":"runtime/go_memory.rs","go_callable.rs":"runtime/typed_ir_callable.rs",
           "go_interface.rs":"runtime/go_interface.rs","go_interface_std.rs":"runtime/go_interface_std.rs"}
    pinned_stock={
        "fmt/format.go":"a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
        "fmt/print.go":"57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
        "internal/fmtsort/sort.go":"46d972102d8d6900ce8d1eb24be5c8ee92f6a0a8c78aed946292ecb50ff6a81b",
        "internal/strconv/ftoa.go":"2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d",
        "internal/strconv/ftoadbox.go":"131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3",
        "internal/strconv/math.go":"88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
        "internal/strconv/pow10tab.go":"1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
    }
    for asset,row in zip(assets,sources):
        path=row["path"];data=row["source"].encode()
        need(0<len(data)<=512*1024 and row.get("sha256")==asset.get("sha256")==sha(data),"different exact runtime source digest")
        if path in fixed:
            source_path="internal/compiler/"+fixed[path]
            raw,blob=tracked(source_path)
            need(raw==data,"different actual embedded runtime source")
            evidence={"path":path,"source_path":source_path,"source_git_blob":blob}
        elif path=="typed_ir_runtime.rs":
            source_path="internal/compiler/typed_ir_rust.go"
            raw,blob=tracked(source_path)
            marker=b"const typedIRRustRuntime = "+bytes([96])
            start=raw.index(marker)+len(marker);end=raw.index(bytes([96]),start)
            need(raw[start:end]==data,"different exact primitive runtime source")
            evidence={"path":path,"source_path":source_path,"source_git_blob":blob,"go_start":start,"go_end":end}
        else:
            scalar,scalar_blob=tracked("internal/compiler/runtime/go_fmt_scalar.rs")
            floating,float_blob=tracked("internal/compiler/runtime/go_shortest_float.rs")
            stocks={}
            for rel,want in pinned_stock.items():
                stock=physical(go_root/"src"/rel).read_bytes()
                need(sha(stock)==want,"different exact pinned formatter source dependency")
                stocks[rel]=stock
            table=re.findall(rb"(?m)^\s+\{(0x[0-9a-f]{16}), (0x[0-9a-f]{16})\}, // 1e-?[0-9]+ \* 2\*\*-?[0-9]+$",stocks["internal/strconv/pow10tab.go"])
            need(len(table)==696,"different pinned Dragonbox source table")
            prefix=scalar+b"\n"+floating+b"\nconst GO_SHORTEST_FLOAT_DBOX_TABLE: [(u64,u64);696] = [\n"
            prefix+=b"".join(b"    ("+a+b","+b+b"),\n" for a,b in table)+b"];\n\nconst GO_FMT_PRINT_RANGES: &[(u32,u32)] = &[\n"
            need(data.startswith(prefix) and data.endswith(b"];\n"),"different exact materialized fmt/float and Dragonbox runtime prefix")
            ranges=data[len(prefix):-3].splitlines()
            previous=-1
            for line in ranges:
                m=re.fullmatch(rb"    \(0x([0-9a-f]+),0x([0-9a-f]+)\),",line)
                need(m is not None,"different materialized printable range grammar")
                lo,hi=(int(x,16) for x in m.groups())
                need(previous<lo<=hi<=0x10ffff,"different ordered materialized printable ranges")
                previous=hi
            need(len(ranges)>100,"incomplete materialized printable range table")
            evidence={"path":path,"scalar_git_blob":scalar_blob,"float_git_blob":float_blob,
                      "pinned_stock_sources":pinned_stock,"dragonbox_rows":len(table),"print_range_rows":len(ranges),
                      "print_range_scope":"materialized ordered ranges and exact receipt digest; not independent IsPrint semantic equality"}
        statuses.append(evidence)
        asset_bytes[path]=data
    need(sum(len(data) for data in asset_bytes.values())<=512*1024,"different bounded complete runtime asset bytes")
    files={"root.rs":root_rust.encode(),"child.rs":child_rust.encode(),"go_memory_types.rs":types_rust.encode(),
           "closure-fragment.json":(json.dumps(receipt,indent=2,sort_keys=True)+"\n").encode(),**asset_bytes}
    summary={"status":"fragment_rendered","package_module":receipt["package_module"],"root_symbol":root["rust_symbol"],
             "child_symbol":child["rust_symbol"],"root_sha256":root["rust_sha256"],"child_sha256":child["rust_sha256"],
             "rust_types_sha256":receipt["rust_types_sha256"],"records":len(records),"named_records":sorted(named),
             "runtime_assets":assets,"runtime_source_custody":statuses,"file_hashes":{path:sha(data) for path,data in files.items()},
             "caller_owned_callback_abi":True,"dynamic_target_resolved":False,"startup_authority":False,"application_authority":False}
    return summary,files

def verified_compiler_refusal(diagnostics, reject, selection, receipt, report, go_root):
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
    verified_ordinary_boundary(typed,typed["archive_source_admission"])
    import copy
    wrong=copy.copy(typed);wrong["graph_state"]="built"
    graphControl=must_refuse(lambda:verified_ordinary_boundary(wrong,typed["archive_source_admission"]),"invented ordinary graph")
    badAdmission=dict(typed["archive_source_admission"],typecheck_started=True)
    typecheckControl=must_refuse(lambda:verified_ordinary_boundary(typed,badAdmission),"invented ordinary typecheck")
    report["archive_admission"] = verified_admission_counts(typed["archive_source_admission"], selection, receipt, reject)
    report["archive_admission"]["actual_receipt_controls"].update({"wrong_ordinary_graph_state":graphControl,"wrong_ordinary_typecheck_state":typecheckControl})
    admission = report["archive_admission"]
    need(admission.get("preflight_refused") is True and admission.get("diagnostic_roster_complete") is True and
         admission.get("focused_source_calls", {}).get("complete") is True and
         admission.get("focused_local_ir", {}).get("checked") is True and report.get("ordinary_project_emitted") is False,
         "original two-method focus did not produce exact checked local IR without ordinary output")
    checked=typed["archive_source_admission"]["diagnostic_checked_source"]
    summary,files=verified_closure_fragment(checked,go_root)
    wrong=copy.deepcopy(checked)
    wrong["focused_source_calls"]["local_body"]["method_closure"]["error"]["nil_predicate"]=0
    admission["actual_receipt_controls"]["missing_actual_nil_predicate"]=must_refuse(
        lambda:checked_local_closure(wrong,receipt),"missing actual nil predicate")
    for name,mutate in (
        ("different package module",lambda f:f.update(package_module="ir_pkg_counterfeit")),
        ("different callback ABI",lambda f:f["root_method"]["params"][1].update(rust_type="()")),
        ("different source child symbol",lambda f:f["child_method"].update(rust_symbol=f["root_method"]["rust_symbol"])),
    ):
        wrong=copy.deepcopy(checked)
        mutate(wrong["focused_source_calls"]["local_body"]["fragment"]["closure_receipt"])
        admission["actual_receipt_controls"][name.replace(" ","_")]=must_refuse(lambda:verified_closure_fragment(wrong,go_root),name)
    wrong=copy.deepcopy(checked)
    forged=wrong["focused_source_calls"]["local_body"]["fragment"]["closure_receipt"]
    forged["runtime_sources"][0]["source"]+="\n// counterfeit"
    forged["runtime_sources"][0]["sha256"]=sha(forged["runtime_sources"][0]["source"].encode())
    forged["runtime_assets"][0]["sha256"]=forged["runtime_sources"][0]["sha256"]
    admission["actual_receipt_controls"]["different_runtime_source_with_hash"]=must_refuse(
        lambda:verified_closure_fragment(wrong,go_root),"different exact runtime source with self-consistent hash")
    wrong=copy.deepcopy(checked)
    method=wrong["focused_source_calls"]["local_body"]["fragment"]["closure_receipt"]["root_method"]
    first,rest=method["rust_fragment"].split("\n",1)
    need(first.count(": u8,")==1,"missing exact emitted key width for adverse source ABI control")
    method["rust_fragment"]=first.replace(": u8,",": u16,")+"\n"+rest
    method["rust_sha256"]=sha(method["rust_fragment"].encode())
    admission["actual_receipt_controls"]["different_emitted_key_width_with_hash"]=must_refuse(
        lambda:verified_closure_fragment(wrong,go_root),"different exact emitted key width with self-consistent source hash")
    admission["focused_closure_fragment"]=summary
    # Materialize only after all actual source and receipt controls,
    # atomically move the complete evidence set into its own upload path.
    import tempfile
    output=diagnostics.parent/"fragment"
    need(not output.exists() and not output.is_symlink(),"fragment output not fresh")
    staged=Path(tempfile.mkdtemp(prefix=".closure-stage-",dir=diagnostics.parent))
    try:
        for name,data in files.items():
            with (staged/name).open("xb") as handle:handle.write(data)
        need(set(p.name for p in staged.iterdir())==set(files),"different staged source asset roster")
        need(not output.exists() and not output.is_symlink(),"fragment output acquired another owner")
        staged.rename(output)
    finally:
        if staged.exists():shutil.rmtree(staged)
    return "original_foreach_two_method_fragment_rendered_no_execution"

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
    receipt = {"go_mod_sha256":"m","go_sum_sha256":"s"}
    selection = {"external_pins":[],"local_source_pins":{"main.go":"good"}}
    pin = {"GoModSHA":"m","GoSumSHA":"s","Modules":[],"LocalSourceSHA":{"main.go":"good"}}
    verify_external_pins(pin,selection,receipt,diagnostic=True)
    control = must_refuse(lambda:verify_external_pins(dict(pin,LocalSourceSHA={"main.go":"bad"}),selection,receipt,diagnostic=True),
                          "different actual local pin")
    return {"local_pin_identity":control}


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
    report = {"schema": "rg-fresh-original-valuelog-foreach-two-method-fragment/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "translation_attempted": False, "ordinary_project_emitted": None, "outcome": "incomplete"}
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-foreach-fragment-source-probe"],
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
        report["translation_attempted"] = True
        try:
            translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-foreach-fragment-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--archive-admission-local-fragment"], source, env, 1200)
        finally:
            report["ordinary_project_emitted"] = project.exists() or project.is_symlink()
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
            report["outcome"] = verified_compiler_refusal(diagnostics, reject, report["selection"], receipt, report, go.parent.parent)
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
                          "translation_attempted":report["translation_attempted"],
                          "ordinary_project_emitted":report["ordinary_project_emitted"],
                          "local_ir_checked": (admission.get("focused_local_ir") or {}).get("checked"),
                          "dynamic_callback_execution_authority": False,
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
