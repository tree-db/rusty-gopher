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
DECL_START, DECL_END = 1399, 1580
DECL_BLOB = "1d507dbe80ba4bdfc9d9198640ef92ab8b0e0f75"
ORIGINAL_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset"
SITES = []
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-reset-fragment-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    var summary *valuelog.LeafFrameValuePtrSummary
    summary.Reset()
}
"""
COMPILER_PARENT = "e69fd485581218ec633546d0eab74c94a5e78874"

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
        b"", b"?? cmd/rg-valuelog-reset-fragment-source-probe/main.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(data[DECL_START:DECL_END]),
            "body_sha256": sha(data[DECL_START:DECL_END][data[DECL_START:DECL_END].index(b"{"):]),
            "nominal_type_sources": type_sources,
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-valuelog-reset-fragment-source-probe/main.go\n",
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
    entry = by.get("treedb.dev/cmd/rg-valuelog-reset-fragment-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-reset-fragment-source-probe")):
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
    local_source_sizes = {}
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
                local_source_sizes[relative_file] = len(raw)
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
            "external_pins": pins, "local_source_pins": local_source_pins,"local_source_sizes":local_source_sizes,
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

def verify_local_parser_inventory(rows,selection):
    local={row["import"]:row for row in selection["roster"] if row["main_module"]}
    pins,sizes=selection["local_source_pins"],selection["local_source_sizes"]
    for row in rows:
        name=row.get("package")
        if name not in local or row.get("status") not in ("source_typechecked","source_typechecked_declaration_census_refused"):
            continue
        prefix=name.removeprefix("treedb.dev").lstrip("/")
        expected={str(Path(prefix)/n):{"go_file":str(Path(prefix)/n),"sha256":pins[str(Path(prefix)/n)],"bytes":sizes[str(Path(prefix)/n)]}
                  for n in local[name]["go_files"]}
        actual={}
        for item in row.get("sources") or []:
            path=item.get("go_file")
            need(path not in actual and path in expected and item==expected[path],"different actual checked local parser file path/digest/size")
            actual[path]=item
        need(actual==expected,"incomplete actual checked local parser file inventory")
    return True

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
    need(verify_local_parser_inventory(rows,selection),"missing exact checked local parser inventory")
    return rows

def require_preflight_checked_census(checked, modules, packages):
    preflight_refused = any(row.get("status") == "refused" for row in modules) or any(
        row.get("status") in ("refused", "blocked_by_module") for row in packages)
    if preflight_refused:
        need(isinstance(checked, dict) and checked.get("diagnostic_roster_complete") is True,
             "preflight refusal lacks complete independent compact checked-source census")
    return preflight_refused

def checked_original_declaration(rows,receipt):
    owner=one([r for r in rows if r.get("package")==OWNER and r.get("status")=="source_typechecked"],"missing actual checked original owner")
    row=one([d for d in owner["declarations"] if d.get("go_file")==ORIGINAL and d.get("go_start")==DECL_START and d.get("go_end")==DECL_END],
            "missing exact original checked Reset declaration")
    need(row.get("id")==ORIGINAL_ID and row.get("role")=="method" and row.get("generic") is False and
         row.get("status")=="source_checked_unprobed" and row.get("go_signature")=="func()" and
         row.get("go_sha256")==receipt["go_sha256"] and row.get("declaration_sha256")==receipt["declaration_sha256"] and
         row.get("body_sha256")==receipt["body_sha256"],"different actual checked Reset source/body/signature")
    return row

def one(rows,reason):
    need(len(rows)==1,reason)
    return rows[0]

def span(row,start,end):
    return row=={"known":True,"go_start":start,"go_end":end}

def verified_focus(checked,receipt):
    f=checked.get("focused_source_calls")
    actual=checked_original_declaration(checked["packages"],receipt)
    need(isinstance(f,dict) and f.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         f.get("root")==ORIGINAL_ID and f.get("complete_direct_static_census") is True and
         f.get("local_body_requested") is True and f.get("local_fragment_requested") is True and
         f.get("status")=="complete_static_census" and not f.get("failure") and f.get("bodies")==[actual] and f.get("sites")==[] and
         f.get("indexed_owners")==1 and 0<f.get("indexed_declarations",0)<=4096 and 0<f.get("visited_nodes",0)<=4096,
         "different exact no-stock original checked method source closure")
    return {"complete":True,"status":f["status"],"root":ORIGINAL_ID,"bodies":1,"sites":0}

def verified_local_body(checked,receipt):
    local=checked["focused_source_calls"].get("local_body")
    need(isinstance(local,dict) and local.get("schema")=="go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root")==ORIGINAL_ID and local.get("declaration")==checked_original_declaration(checked["packages"],receipt) and
         local.get("status")=="local_ir_checked" and not local.get("failure") and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and local.get("calls")==[] and local.get("formal_rows")==[] and
         not local.get("returned_receiver_descriptors") and not local.get("endian_append") and not local.get("method_closure") and
         local.get("blocks")==4,"different actual private checked mutation frame")
    mutation=local.get("method_mutation")
    recv=local.get("receiver")
    need(isinstance(mutation,dict) and mutation.get("schema")=="go2rust-archive-diagnostic-focused-receiver-mutation/v1" and
         mutation.get("startup_authority") is False and mutation.get("emission_authority") is False and
         isinstance(recv,dict) and recv.get("index")==-1 and recv.get("name")=="s" and recv.get("type")=="*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and
         type(recv.get("symbol")) is int and recv["symbol"]>0 and span(recv.get("span"),1405,1406),
         "different actual checked receiver/root mutation provenance")
    values=local.get("value_rows");places=local.get("place_rows");ops=local.get("instruction_rows")
    need(isinstance(values,list) and isinstance(places,list) and isinstance(ops,list) and
         len(values)==local.get("values") and len(places)==local.get("places") and len(ops)==local.get("instructions") and
         [v["id"] for v in values]==list(range(1,len(values)+1)) and [v["id"] for v in places]==list(range(1,len(places)+1)),
         "different complete private physical value/place/instruction roster")
    by_value={};by_place={p["id"]:p for p in places};val={v["id"]:v for v in values};used_ops=set();used_places=set();uses={i:0 for i in val}
    for op in ops:
        need(op.get("op") in ("load","const","convert","is_nil","slice_view","store"),"unproved physical mutation opcode")
        for v in op["results"]:
            need(v in val and v not in by_value,"different unique actual value producer");by_value[v]=op
        for v in op["inputs"]:
            need(v in uses,"foreign actual operand");uses[v]+=1
    for p in places:
        need(p.get("kind") in ("symbol","field","deref") and not p.get("index"),"unproved projected place")
        for key in ("base","index"):
            if p.get(key):
                need(p[key] in uses,"foreign actual place value");uses[p[key]]+=1
    branches,jumps,returns=local.get("branches"),local.get("jumps"),local.get("returns")
    need(isinstance(branches,list) and len(branches)==1 and isinstance(jumps,list) and len(jumps)==1 and isinstance(returns,list) and len(returns)==2,
         "different complete actual mutation CFG census")
    branch=branches[0];gb=mutation.get("guard_block");nb=mutation.get("nil_return_block");fb=mutation.get("nonnil_target");wb=mutation.get("final_return_block")
    predicate=mutation.get("nil_predicate")
    need(set((gb,nb,fb,wb))==set(range(1,5)) and branch.get("block")==gb and branch.get("inputs")==[predicate] and
         branch.get("targets")==[nb,fb] and jumps[0].get("block")==fb and jumps[0].get("target")==wb and
         span(mutation.get("nil_guard"),1448,1456) and span(branch.get("span"),1445,1470),
         "different actual ordered nil/nonnil CFG")
    by_return={r["block"]:r for r in returns}
    need(set(by_return)=={nb,wb} and all(r.get("inputs")==[] and r.get("use_result_slots") is False for r in returns) and
         span(by_return[nb]["span"],1461,1467),"different exact original nil/final void returns")
    uses[predicate]+=1
    def op_use(op,kind):
        need(isinstance(op,dict) and op.get("op")==kind,"different exact physical operation")
        key=(op["block"],op["index"]);need(key not in used_ops,"duplicate mutation operation use");used_ops.add(key)
    def place_use(pid,kind):
        p=by_place.get(pid)
        need(isinstance(p,dict) and p.get("kind")==kind and pid not in used_places,"different exact physical place")
        used_places.add(pid);return p
    def recv_load(value,source_start,source_end,block):
        load=by_value.get(value);op_use(load,"load")
        need(load.get("block")==block and load.get("results")==[value] and load.get("inputs")==[] and len(load.get("places",[]))==1 and
             val[value].get("type")==recv["type"] and span(load["span"],source_start,source_end),"different exact receiver load")
        p=place_use(load["places"][0],"symbol")
        need(p.get("symbol")==recv["symbol"] and p.get("type")==recv["type"] and span(p["span"],source_start,source_end),
             "different exact receiver source symbol")
        return load
    pred=by_value.get(predicate);op_use(pred,"is_nil")
    need(pred.get("block")==gb and pred.get("token")=="==" and pred.get("results")==[predicate] and len(pred.get("inputs",[]))==1 and
         not pred.get("places") and span(pred["span"],1448,1456),"different physical nil predicate")
    guard_load=recv_load(pred["inputs"][0],1448,1449,gb)
    need(guard_load["index"]<pred["index"],"different actual guard operand order")
    def field(pid,field_ordinal,start,end,receiver_value=None):
        p=place_use(pid,"field")
        need(p.get("field_path")==[field_ordinal] and span(p["span"],start,end) and p.get("parent") and not p.get("base"),
             "different checked receiver field ordinal/source")
        parent=place_use(p["parent"],"deref")
        need(parent.get("base") and not parent.get("parent") and span(parent["span"],start,end),"different actual receiver dereference")
        if receiver_value is not None:need(parent["base"]==receiver_value,"different exact destination receiver")
        return recv_load(parent["base"],start,start+1,wb)
    expected=[("K","uint8",0,1472,1479,1472,1475,None,None,1478),
              ("DistinctFileIDs","[]uint32",1,1481,1522,1481,1498,1501,1518,1520),
              ("Entries","[]treedb.dev/internal/valuelog.LeafFrameValuePtrEntry",2,1524,1549,1524,1533,1536,1545,1547),
              ("ptrArena","[]treedb.dev/engine/page.ValuePtr",3,1551,1578,1551,1561,1564,1574,1576)]
    writes=mutation.get("writes")
    need(isinstance(writes,list) and len(writes)==4,"different exact mutation field count")
    prior=-1
    for row,(name,typ,ordinal,a,b,d0,d1,p0,p1,z) in zip(writes,expected):
        need(row.get("field")==name and row.get("go_type")==typ and row.get("field_ordinal")==ordinal and
             span(row.get("source"),a,b) and span(row.get("destination"),d0,d1) and row.get("store_block")==wb and
             type(row.get("store_index")) is int and row["store_index"]>prior,
             "different actual checked ordered receiver mutation source")
        dest=field(row["destination_place"],ordinal,d0,d1,row["receiver_value"])
        zero=by_value.get(row["zero_value"]);op_use(zero,"const")
        need(zero.get("scalar_constant")=="0" and span(zero["span"],z,z+1) and zero.get("block")==wb and
             zero.get("inputs")==[] and zero.get("places")==[],"different actual checked zero bound/value")
        store=one([op for op in ops if op["block"]==wb and op["index"]==row["store_index"]],"missing actual mutation destination store")
        op_use(store,"store")
        need(store.get("places")==[row["destination_place"]] and store.get("inputs")==[row["stored_value"]] and
             store.get("results")==[] and span(store["span"],a,b) and val[row["stored_value"]]["type"]==typ and
             prior<dest["index"]<zero["index"]<store["index"],"different exact source-ordered field store")
        if ordinal==0:
            need(row.get("kind")=="scalar_zero" and row.get("same_slice_header_base") is False and not row.get("previous_place") and
                 not row.get("previous_descriptor"),"different scalar-zero mutation")
            if row["stored_value"]!=row["zero_value"]:
                conversion=by_value.get(row["stored_value"]);op_use(conversion,"convert")
                need(conversion.get("inputs")==[row["zero_value"]] and conversion.get("block")==wb and
                     zero["index"]<conversion["index"]<store["index"],"different actual scalar type conversion")
        else:
            need(row.get("kind")=="same_slice_zero_length" and row.get("same_slice_header_base") is True and
                 span(row.get("previous_source"),p0,p1) and row.get("previous_place")!=row["destination_place"],
                 "different exact original same-field descriptor receipt")
            old=field(row["previous_place"],ordinal,p0,p1)
            load=by_value.get(row["previous_descriptor"]);op_use(load,"load")
            view=by_value.get(row["stored_value"]);op_use(view,"slice_view")
            need(load.get("places")==[row["previous_place"]] and load.get("block")==wb and span(load["span"],p0,p1) and
                 val[row["previous_descriptor"]]["type"]==typ and view.get("block")==wb and span(view["span"],p0,b) and
                 view.get("bound_mask")==2 and view.get("places")==[] and view.get("inputs")==[row["previous_descriptor"],row["zero_value"]] and
                 dest["index"]<old["index"]<load["index"]<zero["index"]<view["index"]<store["index"],
                 "different actual same-field zero-length live descriptor")
        prior=store["index"]
    need(len(used_ops)==len(ops) and len(used_places)==len(places) and set(by_value)==set(val) and all(n==1 for n in uses.values()) and
         sum(bool(key) for key in by_value)==len(values) and
         all(op["block"] in (gb,wb) for op in ops),
         "incomplete actual opcode/place/SSA use inventory or unguarded writes")
    return {"checked":True,"status":"local_ir_checked","root":ORIGINAL_ID,"blocks":local["blocks"],"instructions":local["instructions"],
            "values":local["values"],"places":local["places"],"mutation":mutation,"receiver":recv,
            "startup_authority":False,"emission_authority":False}

def verified_method_fragment(checked, output, *, publish=True):
    local = checked["focused_source_calls"]["local_body"]
    observation = local.get("fragment")
    need(isinstance(observation, dict) and observation.get("status") == "fragment_rendered" and not observation.get("failure") and
         observation.get("receipt") is None, "missing exact distinct no-stock method fragment observation")
    need(observation.get("method_receipt") is None and observation.get("search_method_receipt") is None,"different fragment authority kind")
    receipt = observation.get("mutation_method_receipt")
    need(isinstance(receipt, dict) and receipt.get("declaration") == local["declaration"] and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("method_mutation")==local.get("method_mutation"),
         "different actual method fragment checked source/mutation identity")
    rust, types_rust = receipt.get("rust_fragment"), receipt.get("rust_types")
    symbol = receipt.get("rust_symbol")
    need(isinstance(rust, str) and 0 < len(rust.encode()) <= 64*1024 and
         isinstance(types_rust, str) and 0 < len(types_rust.encode()) <= 64*1024 and
         isinstance(symbol, str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", symbol) and
         rust.startswith("pub fn " + symbol + "(") and sha(rust.encode()) == receipt.get("rust_sha256") and
         sha(types_rust.encode()) == receipt.get("rust_types_sha256"), "different actual renderer fragment/type module identity")
    metadata=receipt.get("metadata_only_types",[])
    need(metadata==[],"unexpected nonruntime metadata type in zero-mutation method")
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
    value= "crate::go_memory_types::"+named[value_name]["rust_name"]
    entry= "crate::go_memory_types::"+named[entry_name]["rust_name"]
    rust_fields={
        recv_name:["u8","crate::go_memory::Slice<u32>","crate::go_memory::Slice<"+entry+">","crate::go_memory::Slice<"+value+">"],
        entry_name:["u8","crate::go_memory::Slice<"+value+">"],
        value_name:["u64","u32","u32"]}
    for name,row in named.items():
        need([f["rust_type"] for f in row["fields"]]==rust_fields[name],"different complete nominal generated field ABI")
    first=rust.splitlines()[0]
    need(receipt.get("receiver")=={"go_type":"*"+recv_name,"rust_type":receiver_type} and receipt.get("params")==[] and
         receipt.get("results")==[] and re.fullmatch(r"pub fn "+re.escape(symbol)+r"\(mut [A-Za-z_][A-Za-z0-9_]*: "+
         re.escape(receiver_type)+r"\) -> \(\) \{",first) and rust.count(".view(")==3 and rust.count(".store(")>=4,
         "different actual complete emitted pointer-to-void method ABI/descriptor operations")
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
    if not publish:return {"status":"fragment_rendered","rust_sha256":receipt["rust_sha256"]}
    # Commit the complete success-only source asset set atomically.
    # A later failure must never expose a partial materialization.
    stage=output.parent/(output.name+"-mutation-assets-staging")
    destination=output/"fragment-proof"
    need(not stage.exists() and not stage.is_symlink() and not destination.exists() and not destination.is_symlink(),"nonfresh fragment evidence publication path")
    try:
        stage.mkdir(mode=0o700)
        for name,data in files:
            with (stage/name).open("xb") as handle:handle.write(data)
        need(sorted(p.name for p in stage.iterdir())==sorted(name for name,_ in files) and
             all((stage/name).is_file() and not (stage/name).is_symlink() and (stage/name).read_bytes()==data for name,data in files),
             "different complete staged fragment asset set")
        os.replace(stage,destination)
    except BaseException:
        if stage.exists():shutil.rmtree(stage)
        raise
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":receipt["rust_sha256"],
            "rust_types_sha256":receipt["rust_types_sha256"],"records":len(records),
            "named_records":sorted(named),"receiver":receipt["receiver"],"params":receipt["params"],"results":receipt["results"],
            "runtime_assets":assets,"runtime_sources":runtime_sources,"metadata_only_types":metadata,
            "method_fragment_json_sha256":sha((destination/"method-fragment.json").read_bytes()),
            "asset_directory":"fragment-proof","method_mutation":receipt["method_mutation"],
            "startup_authority":False,"application_authority":False}



def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and admission.get("typecheck_started") is False and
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
         typed.get("normal_failure") == reject and typed.get("stage") == "source" and typed.get("graph_state")=="not_built" and
         typed.get("functions")==[] and typed.get("override_candidates")==[] and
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
    import copy
    changed=copy.deepcopy(checked)
    mutant=changed["focused_source_calls"]["local_body"]["fragment"]["mutation_method_receipt"]
    raw=mutant["rust_fragment"];first,sep,tail=raw.partition("\n")
    need(sep and " -> () {" in first,"missing actual void ABI negative control source")
    mutant["rust_fragment"]=first.replace(" -> () {"," -> u8 {")+sep+tail
    mutant["rust_sha256"]=sha(mutant["rust_fragment"].encode())
    admission["actual_receipt_controls"]["emitted_void_abi"]=must_refuse(lambda:verified_method_fragment(changed,diagnostics.parent,publish=False),"changed generated return ABI")
    admission["focused_method_fragment"] = verified_method_fragment(checked, diagnostics.parent)
    return "original_reset_method_fragment_rendered_no_execution"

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
    receipt={"go_mod_sha256":"m","go_sum_sha256":"s"}
    selection={"external_pins":[],"local_source_pins":{"main.go":"good"},"local_source_sizes":{"main.go":7},
               "roster":[{"import":"treedb.dev","main_module":True,"go_files":["main.go"]}]}
    pin={"GoModSHA":"m","GoSumSHA":"s","Modules":[],"LocalSourceSHA":{"main.go":"good"}}
    verify_external_pins(pin,selection,receipt,diagnostic=True)
    row={"package":"treedb.dev","status":"source_typechecked","sources":[{"go_file":"main.go","sha256":"good","bytes":7}]}
    need(verify_local_parser_inventory([row],selection),"actual parser inventory control refused")
    return {"local_pin_identity":must_refuse(lambda:verify_external_pins(dict(pin,LocalSourceSHA={"main.go":"bad"}),selection,receipt,diagnostic=True),"different actual local pin"),
            "missing_parser_file":must_refuse(lambda:verify_local_parser_inventory([dict(row,sources=[])],selection),"missing actual local parser file"),
            "wrong_parser_digest":must_refuse(lambda:verify_local_parser_inventory([dict(row,sources=[{"go_file":"main.go","sha256":"foreign","bytes":7}])],selection),"wrong actual local parser digest"),
            "wrong_parser_size":must_refuse(lambda:verify_local_parser_inventory([dict(row,sources=[{"go_file":"main.go","sha256":"good","bytes":8}])],selection),"wrong actual local parser size")}

def verify_actual_receipt_controls(checked,receipt):
    import copy
    def mutate(fn,label):
        value=copy.deepcopy(checked)
        fn(value["focused_source_calls"]["local_body"])
        return must_refuse(lambda:verified_local_body(value,receipt),label)
    def sibling(local):
        write=local["method_mutation"]["writes"][1]
        place=one([p for p in local["place_rows"] if p["id"]==write["previous_place"]],"missing sibling descriptor control")
        place["field_path"]=[2]
    def reverse(local):
        local["branches"][0]["targets"].reverse()
    def wrong_bound(local):
        write=local["method_mutation"]["writes"][1]
        row=one([op for op in local["instruction_rows"] if write["stored_value"] in op["results"]],"missing bound control")
        row["bound_mask"]=3
    def wrong_zero(local):
        write=local["method_mutation"]["writes"][0]
        row=one([op for op in local["instruction_rows"] if write["zero_value"] in op["results"]],"missing scalar zero control")
        row["scalar_constant"]="1"
    def wrong_source(local):
        local["method_mutation"]["writes"][2]["previous_source"]["go_start"]+=1
    return {"sibling_previous_descriptor":mutate(sibling,"same-type sibling descriptor"),
            "ordered_nil_branch":mutate(reverse,"swapped nil branch"),
            "wrong_slice_bound":mutate(wrong_bound,"wrong descriptor bounds"),
            "wrong_zero_payload":mutate(wrong_zero,"wrong actual zero payload"),
            "wrong_source_span":mutate(wrong_source,"wrong actual source span")}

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
    report = {"schema": "rg-fresh-original-valuelog-reset-fragment/v1",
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-reset-fragment-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-reset-fragment-source-probe",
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
