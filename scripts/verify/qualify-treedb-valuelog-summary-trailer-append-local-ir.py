#!/usr/bin/env python3
"""Fresh pinned original summary trailer append source-only focused observation."""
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
import zipfile

PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL = "internal/valuelog/vptr_summary.go"
ORIGINAL_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
CONST_START, CONST_END = 435, 464
CONST_BLOB = "e5b427bf9fac1f3b9d6c15d79eee870dfa9bf4ef"
CONST_BYTES = b"valuePtrSummaryLenSize    = 4"
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
DECL_START, DECL_END = 4794, 5071
DECL_BLOB = "83cf81fc9c9bf638a58c6acd507a88922797c214"
ORIGINAL_ID = "go.func/v1:treedb.dev/internal/valuelog#appendFrameSummaryTrailerBytes"
ORIGINAL_CALL_START, ORIGINAL_CALL_END = 4973, 5035
ORIGINAL_CALL_BYTES = b"binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(trailer)))"
SITES = [
    (4864,4876,b"len(trailer)","","len","builtin",False,""),
    (4907,4930,b"append(dst, trailer...)","","append","builtin",False,""),
    (4973,5035,ORIGINAL_CALL_BYTES,"encoding/binary","PutUint32","opaque_callable",False,"opaque_package"),
    (5014,5034,b"uint32(len(trailer))","","","conversion",False,""),
    (5021,5033,b"len(trailer)","","len","builtin",False,""),
    (5044,5069,b"append(dst, lenBuf[:]...)","","append","builtin",False,""),
]
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-summary-trailer-append-local-ir-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    _ = valuelog.RGSummaryTrailerAppendSourceProbe(nil, nil)
}
"""
WRAPPER = "internal/valuelog/rg_summary_trailer_append_source_probe.go"
WRAPPER_BYTES = b"""package valuelog

func RGSummaryTrailerAppendSourceProbe(dst, trailer []byte) []byte {
    return appendFrameSummaryTrailerBytes(dst, trailer)
}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES, WRAPPER: WRAPPER_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n?? "+WRAPPER.encode()+b"\n"
COMPILER_PARENT = "4be1f7314a3186320853bfe908bcc29231a4c7ea"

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
    need(len(data)==17624 and git_blob(data)==ORIGINAL_BLOB and git_blob(mod)==MOD_BLOB and git_blob(summ)==SUM_BLOB,
         "different exact original source/module bytes")
    need(git_blob(data[DECL_START:DECL_END])==DECL_BLOB and data[CONST_START:CONST_END]==CONST_BYTES and
         git_blob(CONST_BYTES)==CONST_BLOB,"different exact pinned original function or physical constant source")
    need(all(data[start:end]==body for start,end,body,*_ in SITES),"different exact original call bytes")
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    return {"commit":PIN,"tree":TREE,"go_file":ORIGINAL,"go_blob":ORIGINAL_BLOB,"go_sha256":sha(data),
            "go_start":DECL_START,"go_end":DECL_END,"declaration_sha256":sha(data[DECL_START:DECL_END]),
            "physical_package_const_source":{"name":"valuePtrSummaryLenSize","start":CONST_START,"end":CONST_END,
               "git_blob":CONST_BLOB,"sha256":sha(CONST_BYTES),"typed_const_identity_proven":False},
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
    native = by.get("treedb.dev/internal/valuelog")
    entry = by.get("treedb.dev/cmd/rg-valuelog-summary-trailer-append-local-ir-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-summary-trailer-append-local-ir-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    valuelog_go_files = native.get("GoFiles") or []
    need("vptr_summary.go" in valuelog_go_files and Path(WRAPPER).name in valuelog_go_files, "actual original declaration file not selected")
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
    need(ORIGINAL in local_source_pins and all(local_source_pins.get(path)==sha(raw) for path,raw in ADDITIONS.items()),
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
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ORIGINAL_ID and focus.get("complete_direct_static_census") is True and
         focus.get("local_body_requested") is True and focus.get("status")=="complete_static_census" and not focus.get("failure") and
         len(focus.get("bodies") or [])==1 and len(focus.get("sites") or [])==len(SITES) and
         focus.get("indexed_owners")==1 and 0<focus.get("indexed_declarations",0)<=4096 and 0<focus.get("visited_nodes",0)<=4096,
         "missing exact complete original checked function focus")
    checked_row=checked_original_declaration(checked["packages"],receipt)
    body=focus["bodies"][0]
    need(checked_row is not None and body==checked_row and body.get("role")=="function" and body.get("generic") is False,
         "different exact original receiverless checked declaration")
    receiver=None
    for start,end,raw,package,name,kind,generic,boundary in SITES:
        edge=one([x for x in focus["sites"] if x.get("site",{}).get("go_start")==start],"different exact call source")
        site=edge["site"]
        need(edge.get("boundary","")==boundary and site.get("owner")==ORIGINAL_ID and site.get("kind")==kind and
             site.get("invocation")=="call" and not site.get("target") and site.get("target_package","")==package and
             site.get("target_name","")==name and bool(site.get("generic"))==generic and not site.get("closure_depth") and
             site.get("go_file")==ORIGINAL and site.get("go_sha256")==receipt["go_sha256"] and site.get("go_end")==end and
             site.get("call_sha256")==sha(raw),"different exact source call edge")
        if start==ORIGINAL_CALL_START:
            selection=site.get("selection")
            need(site.get("receiver")=="encoding/binary.littleEndian" and isinstance(selection,list) and len(selection)==1 and
                 selection==[4] and type(selection[0]) is int and site.get("selection_indirect",False) is False,"different actual checked stock method receiver selection")
            receiver={"package":package,"method":name,"receiver":site["receiver"],"selection":selection,"indirect":False,
                      "source_start":start,"source_end":end,"call_sha256":sha(raw)}
        else:
            need(not site.get("receiver") and not site.get("selection") and site.get("selection_indirect",False) is False,
                 "unexpected selected receiver outside exact stock method")
    need(receiver is not None,"missing actual stock method source receiver")
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":1,"sites":len(SITES),
            "stock_method":receiver}

def verified_local_body(checked,receipt):
    focus=checked["focused_source_calls"]
    local=focus.get("local_body")
    need(isinstance(local,dict) and local.get("schema")=="go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root")==ORIGINAL_ID and local.get("status")=="local_ir_checked" and not local.get("failure") and
         local.get("declaration")==checked_original_declaration(checked["packages"],receipt) and
         local.get("startup_expanded") is False and local.get("emission_authority") is False and not local.get("fragment") and
         not local.get("receiver"),"different exact actual private verified local IR")
    proof=local.get("endian_append")
    need(isinstance(proof,dict) and proof.get("constant_name")=="valuePtrSummaryLenSize" and proof.get("constant_value")==4 and
         proof.get("constant_declaration_start")==CONST_START and proof.get("constant_declaration_end")==CONST_END and
         proof.get("constant_declaration_sha256")==sha(CONST_BYTES) and proof.get("width")==4 and
         proof.get("constant_use")=={"known":True,"go_start":4944,"go_end":4966} and
         proof.get("stock_owner")=="LittleEndian" and proof.get("stock_method")=="PutUint32" and proof.get("stock_selection")==[4] and
         proof.get("startup_authority") is False and proof.get("emission_authority") is False,
         "different actual checked same-file immutable extent/stock method receipt")
    values,places,ir,formals,branches,jumps,returns,calls=(local.get(k) for k in
        ("value_rows","place_rows","instruction_rows","formal_rows","branches","jumps","returns","calls"))
    need(all(isinstance(x,list) for x in (values,places,ir,formals,branches,jumps,returns,calls)) and
         0<len(values)==local.get("values")<=8192 and 0<len(places)==local.get("places")<=8192 and
         0<len(ir)==local.get("instructions")<=8192 and 0<local.get("blocks",0)<=256 and
         len(formals)==2 and len(branches)==1 and len(returns)==2 and len(calls)==1,
         "different complete actual local receipt extent")
    v={r["id"]:r for r in values};p={r["id"]:r for r in places}
    need(set(v)==set(range(1,len(values)+1)) and set(p)==set(range(1,len(places)+1)) and len(v)==len(values) and len(p)==len(places),
         "different complete exact physical value/place IDs")
    byte_types={"[]byte","[]uint8"}
    for row,index,name,start,end,symbol in (
        (formals[0],0,"dst",4830,4833,proof.get("destination_symbol")),
        (formals[1],1,"trailer",4835,4842,proof.get("trailer_symbol"))):
        need(row.get("index")==index and row.get("name")==name and row.get("type") in byte_types and
             source_span(row,start,end) and type(symbol) is int and symbol>0 and row.get("symbol")==symbol,
             "different actual source formal identity")
    dst,trailer,buf=(proof.get(k) for k in ("destination_symbol","trailer_symbol","buffer_symbol"))
    need(all(type(x) is int and x>0 for x in (dst,trailer,buf)) and len({dst,trailer,buf})==3,
         "different exact private formal/local array slots")
    counts={};index={};defs={}
    for row in ir:
        b,ix,op=row.get("block"),row.get("index"),row.get("op")
        need(type(b) is int and 1<=b<=local["blocks"] and type(ix) is int and ix==index.get(b,0) and
             isinstance(op,str) and all(x in v for x in row.get("inputs",[])+row.get("results",[])) and
             all(x in p for x in row.get("places",[])),"invalid physical instruction IDs/extent")
        index[b]=ix+1;counts[op]=counts.get(op,0)+1
        for x in row.get("results",[]):
            need(x not in defs,"nonunique actual SSA definition");defs[x]=row
    need(counts==local.get("operations") and counts.get("append")==2 and counts.get("method_ref")==1 and
         counts.get("call")==1 and counts.get("slice_view")==2 and counts.get("store")==2 and
         counts.get("len")==2 and counts.get("declare")==1 and counts.get("zero")==1,
         "different actual complete append/stock/array operation census")
    def op(kind,start,end):
        return one([r for r in ir if r["op"]==kind and source_span(r,start,end)],"different exact source physical "+kind)
    def result(row):
        need(len(row.get("results") or [])==1,"different exact physical result");return row["results"][0]
    def before(a,b):
        return a["block"]==b["block"] and a["index"]<b["index"]
    def slot(pid,symbol):
        return p[pid].get("kind")=="symbol" and p[pid].get("symbol")==symbol and not p[pid].get("parent") and not p[pid].get("base") and not p[pid].get("index")
    def load(value,symbol,consumer,start,end):
        row=defs.get(value) or {}
        need(row.get("op")=="load" and len(row.get("places") or [])==1 and slot(row["places"][0],symbol) and
             source_span(row,start,end) and before(row,consumer),"different exact source formal load")
        return row
    first=op("append",4907,4930);final=op("append",5044,5069)
    need(first.get("spread") is True and final.get("spread") is True and len(first["inputs"])==len(final["inputs"])==2 and
         result(first)==proof.get("first_append_result") and result(final)==proof.get("final_append_result") and
         v[result(first)]["type"] in byte_types and v[result(final)]["type"] in byte_types,
         "different exact ordinary variadic append")
    load(first["inputs"][0],dst,first,4914,4917);load(first["inputs"][1],trailer,first,4919,4926)
    lastDst=load(final["inputs"][0],dst,final,5051,5054)
    destination=one([r for r in ir if r["op"]=="store" and len(r["places"])==1 and slot(r["places"][0],dst)],
                    "different exact destination write")
    init=one([r for r in ir if r["op"]=="store" and len(r["places"])==1 and slot(r["places"][0],buf)],
             "different exact local array zero write")
    zero=one([r for r in ir if r["op"]=="zero"],"different local array zero producer")
    decl=one([r for r in ir if r["op"]=="declare"],"different local array declaration")
    need(destination["inputs"]==[result(first)] and init["inputs"]==[result(zero)] and decl.get("symbol")==buf and
         before(first,destination) and before(destination,decl) and before(decl,zero) and before(zero,init) and
         v[result(zero)]["type"] in {"[4]byte","[4]uint8"} and p[init["places"][0]].get("array_length")==4,
         "different exact destination assignment and local array initialization")
    putView=op("slice_view",5003,5012);finalView=op("slice_view",5056,5065)
    for row,key in ((putView,"put_view"),(finalView,"final_view")):
        need(row.get("bound_mask")==0 and not row.get("inputs") and len(row.get("places") or [])==1 and
             slot(row["places"][0],buf) and p[row["places"][0]].get("array_length")==4 and
             result(row)==proof.get(key) and v[result(row)]["type"] in byte_types,
             "different same original array full byte view")
    need(before(init,putView) and final["inputs"][1]==result(finalView) and before(finalView,final),
         "different exact live array result use")
    method=op("method_ref",4973,5002);call=op("call",4973,5035)
    globalLoad=defs.get(proof.get("stock_receiver_value")) or {}
    need(globalLoad.get("op")=="load" and len(globalLoad.get("places") or [])==1 and
         globalLoad["places"]==[proof.get("stock_receiver_place")] and
         p[globalLoad["places"][0]].get("name")=="LittleEndian" and source_span(p[globalLoad["places"][0]],4973,4992) and
         source_span(globalLoad,4973,5002) and method["inputs"]==[result(globalLoad)] and
         result(method)==proof.get("stock_callable_value") and method.get("instance")==proof.get("stock_instance") and
         call.get("callee")==result(method) and not call.get("symbol") and len(call["inputs"])==2 and not call["results"] and
         call["inputs"][0]==result(putView) and before(globalLoad,method) and before(method,putView) and before(putView,call) and
         before(call,lastDst) and before(lastDst,finalView),"different exact sampled canonical stock invocation")
    scalar=op("convert",5014,5034);scalarLen=op("len",5021,5033)
    load(scalarLen["inputs"][0],trailer,scalarLen,5025,5032)
    need(scalar["inputs"]==[result(scalarLen)] and result(scalar)==proof.get("put_scalar") and v[result(scalar)]["type"]=="uint32" and
         call["inputs"][1]==result(scalar) and before(putView,scalarLen) and before(scalarLen,scalar) and before(scalar,call),
         "different exact original trailer length scalar conversion")
    c=calls[0];stock=one([e["site"] for e in focus["sites"] if e["site"]["go_start"]==ORIGINAL_CALL_START],
        "missing exact focused stock site")
    need(c.get("site")==stock and stock.get("selection_indirect",False) is False and stock.get("selection")==[4] and
         c.get("instance")==proof.get("stock_instance") and not c.get("type_args") and len(c.get("input_types") or [])==2 and
         c["input_types"][0] in byte_types and c["input_types"][1]=="uint32" and not c.get("result_types"),
         "different exact checked stock method receipt")
    guard=op("len",4864,4876);guardCond=op("binary",4864,4881)
    load(guard["inputs"][0],trailer,guard,4868,4875)
    need(guardCond.get("token")=="==" and len(guardCond["inputs"])==2 and guardCond["inputs"][0]==result(guard) and
         before(guard,guardCond),"different exact original empty guard")
    z=defs.get(guardCond["inputs"][1]) or {}
    if z.get("op")=="convert" and len(z.get("inputs") or [])==1:z=defs[z["inputs"][0]]
    need(z.get("op")=="const" and z.get("scalar_constant")=="0" and before(z,guardCond),
         "different exact empty comparison constant")
    early=one([r for r in returns if source_span(r,4886,4896)],"different empty return source")
    returned=one([r for r in returns if source_span(r,5037,5069)],"different final return source")
    need(len(early.get("inputs") or [])==1,"different exact early descriptor return extent")
    earlyLoad=defs[early["inputs"][0]]
    need(len(earlyLoad.get("places") or [])==1 and earlyLoad.get("op")=="load" and
         slot(earlyLoad["places"][0],dst) and source_span(earlyLoad,4893,4896) and earlyLoad["block"]==early["block"] and
         returned["inputs"]==[result(final)] and returned["block"]==final["block"] and
         early["block"]==proof.get("empty_return_block") and returned["block"]==proof.get("return_block") and
         all(r.get("use_result_slots") is False for r in returns),"different exact two descriptor returns")
    branch=branches[0];jump={r["block"]:r["target"] for r in jumps}
    need(branch["block"]==guardCond["block"]==1 and branch["inputs"]==[result(guardCond)] and len(branch["targets"])==2 and
         len(jump)==len(jumps),"different exact checked empty guard branch")
    def path(start,end):
        seen=set()
        while start not in seen:
            if start==end:return True
            if index.get(start,0)!=0 or start not in jump:return False
            seen.add(start);start=jump[start]
        return False
    need(path(branch["targets"][0],early["block"]) and path(branch["targets"][1],first["block"]) and first["block"]==final["block"] and
         {branch["block"],*jump.keys(),early["block"],returned["block"]}==set(range(1,local["blocks"]+1)),
         "different exact ordered original empty/tail control flow")
    return {"checked":True,"status":"local_ir_checked","root":ORIGINAL_ID,"blocks":local["blocks"],"instructions":local["instructions"],
            "values":local["values"],"places":local["places"],"operations":counts,"proof":proof,
            "stock_call":c,"startup_expanded":False,"emission_authority":False}

def verify_actual_local_controls(checked,receipt):
    def reject(mutator,reason):
        wrong=dict(checked)
        wrong["focused_source_calls"]=dict(checked["focused_source_calls"])
        local=copy.deepcopy(checked["focused_source_calls"]["local_body"])
        wrong["focused_source_calls"]["local_body"]=local
        mutator(local)
        try:verified_local_body(wrong,receipt)
        except ProbeError:return True
        raise ProbeError("counterfeit actual private local receipt accepted: "+reason)
    def wrong_slot(local):
        final=one([r for r in local["instruction_rows"] if r["op"]=="slice_view" and source_span(r,5056,5065)],"missing actual view control")
        other=one([r for r in local["instruction_rows"] if r["op"]=="load" and source_span(r,4914,4917)],
                  "missing exact existing wrong destination slot control")
        final["places"]=other["places"][:]
    def wrong_spread(local):
        first=one([r for r in local["instruction_rows"] if r["op"]=="append" and source_span(r,4907,4930)],"missing actual spread control")
        first["spread"]=False
    def wrong_callee(local):
        call=one([r for r in local["instruction_rows"] if r["op"]=="call"],"missing actual call control")
        call["callee"]=local["endian_append"]["stock_receiver_value"]
    return {"same_local_array":reject(wrong_slot,"different local array slot"),
            "exact_variadic_append":reject(wrong_spread,"missing spread"),
            "canonical_sampled_callable":reject(wrong_callee,"different actual sampled callable")}

def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         not admission.get("diagnostic_local_fragment") and not admission.get("diagnostic_fragment_only_stop") and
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

def verify_no_ordinary_graph(typed,admission):
    need(typed.get("graph_state")=="not_built" and typed.get("functions")==[] and
         typed.get("override_candidates")==[] and not typed.get("emission") and
         admission.get("typecheck_started") is False,"different exact no ordinary graph/typecheck/override authority")

def verified_compiler_refusal(diagnostics,reject,selection,receipt,report):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest
    report["compiler_stage"]=typed.get("stage")
    need(typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and
         typed.get("scope")=="selected" and typed.get("normal_failure")==reject and typed.get("stage")=="source" and
         reject.get("code")=="typed-ir-source" and typed.get("archived_source_input") is None and
         isinstance(typed.get("archive_source_admission"),dict),"nonqualifying source refusal stage")
    verify_no_ordinary_graph(typed,typed["archive_source_admission"])
    report["archive_admission"]=verified_admission_counts(typed["archive_source_admission"],selection,receipt,reject)
    admission=report["archive_admission"]
    need(admission.get("preflight_refused") is True and admission.get("diagnostic_roster_complete") is True and
         admission.get("focused_source_calls",{}).get("complete") is True and
         admission.get("focused_local_ir",{}).get("checked") is True and
         admission["focused_local_ir"].get("status")=="local_ir_checked","different complete actual source-only local IR")
    checked=typed["archive_source_admission"]["diagnostic_checked_source"]
    admission["actual_local_controls"]=verify_actual_local_controls(checked,receipt)
    report["ordinary_graph_state"]="not_built"
    return "original_summary_trailer_append_local_ir_checked_no_emission"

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

def verify_receipt_controls():
    receipt={"go_mod_sha256":"m","go_sum_sha256":"s","go_sha256":"file","declaration_sha256":"decl"}
    selected={"external_pins":[],"local_source_pins":{"main.go":"good"}}
    pin={"GoModSHA":"m","GoSumSHA":"s","Modules":[],"LocalSourceSHA":{"main.go":"good"}}
    verify_external_pins(pin,selected,receipt,diagnostic=True)
    def must_refuse(fn):
        try:fn()
        except ProbeError:return True
        raise ProbeError("invalid synthetic source receipt accepted")
    decl={"id":ORIGINAL_ID,"go_file":ORIGINAL,"go_start":DECL_START,"go_end":DECL_END,"go_sha256":"file",
          "declaration_sha256":"decl","status":"source_checked_unprobed","role":"function","generic":False}
    owner={"package":OWNER,"status":"source_typechecked","declarations":[decl]}
    sites=[{"boundary":boundary,"site":{"owner":ORIGINAL_ID,"kind":kind,"invocation":"call","target_package":package,
            "target_name":name,"generic":generic,"go_file":ORIGINAL,"go_start":start,"go_end":end,"go_sha256":"file","call_sha256":sha(raw)}}
           for start,end,raw,package,name,kind,generic,boundary in SITES]
    sites[2]["site"].update(receiver="encoding/binary.littleEndian",selection=[4])
    local={"schema":"go2rust-archive-diagnostic-focused-local-ir/v1","root":ORIGINAL_ID,"status":"refused",
           "failure":"local body requires direct canonical opaque stock call only","declaration":decl,
           "startup_expanded":False,"emission_authority":False}
    focus={"schema":"go2rust-archive-diagnostic-focused-source-calls/v1","root":ORIGINAL_ID,
           "complete_direct_static_census":True,"local_body_requested":True,"status":"complete_static_census",
           "bodies":[decl],"sites":sites,"indexed_owners":1,"indexed_declarations":1,"visited_nodes":30,"local_body":local}
    checked={"packages":[owner],"focused_source_calls":focus}
    need(verified_focus(checked,receipt)["complete"],"valid synthetic source-only receipt control rejected")
    no_graph={"graph_state":"not_built","functions":[],"override_candidates":[]}
    no_admission={"typecheck_started":False}
    verify_no_ordinary_graph(no_graph,no_admission)
    wrong=copy.deepcopy(checked);wrong["focused_source_calls"]["sites"][2]["site"]["receiver"]="other.LittleEndian"
    wrong_decl=copy.deepcopy(checked);wrong_decl["focused_source_calls"]["bodies"]=[dict(decl,signature="different")]
    wrong_indirect=copy.deepcopy(checked);wrong_indirect["focused_source_calls"]["sites"][2]["site"]["selection_indirect"]=True
    blocked=copy.deepcopy(checked);blocked["focused_source_calls"]["local_body"]=local
    return {"local_pin":must_refuse(lambda:verify_external_pins(dict(pin,LocalSourceSHA={"main.go":"bad"}),selected,receipt,diagnostic=True)),
            "stock_receiver":must_refuse(lambda:verified_focus(wrong,receipt)),
            "whole_checked_row":must_refuse(lambda:verified_focus(wrong_decl,receipt)),
            "actual_selection_indirect":must_refuse(lambda:verified_focus(wrong_indirect,receipt)),
            "refused_local_does_not_qualify":must_refuse(lambda:verified_local_body(blocked,receipt)),
            "ordinary_graph_not_built":must_refuse(lambda:verify_no_ordinary_graph(dict(no_graph,graph_state="built"),no_admission)),
            "ordinary_typecheck_not_started":must_refuse(lambda:verify_no_ordinary_graph(no_graph,{"typecheck_started":True})),
            "ordinary_functions_empty":must_refuse(lambda:verify_no_ordinary_graph(dict(no_graph,functions=[{"id":"counterfeit"}]),no_admission)),
            "ordinary_override_candidates_empty":must_refuse(lambda:verify_no_ordinary_graph(dict(no_graph,override_candidates=[{"id":"counterfeit"}]),no_admission))}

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
    report = {"schema": "rg-fresh-original-valuelog-summary-trailer-append-local-ir/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        report["receipt_controls"] = verify_receipt_controls()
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-summary-trailer-append-local-ir-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-summary-trailer-append-local-ir-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--rust-source-map"], source, env, 1200)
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
            report["outcome"] = verified_compiler_refusal(diagnostics,reject,report["selection"],receipt,report)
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
                          "compiler_stage": report.get("compiler_stage"),"ordinary_graph_state":report.get("ordinary_graph_state"),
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
