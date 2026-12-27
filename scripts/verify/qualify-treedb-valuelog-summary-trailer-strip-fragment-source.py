#!/usr/bin/env python3
"""Fresh pinned original summary trailer strip source-only focused observation."""
import argparse
import base64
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
DECL_START, DECL_END = 3683, 4403
DECL_BLOB = "2fd418900aa92f57a3fc087dd438ba69dc3f87ef"
ORIGINAL_ID = "go.func/v1:treedb.dev/internal/valuelog#stripFrameSummaryTrailerBytes"
ORIGINAL_CALL_START, ORIGINAL_CALL_END = 3977, 4058
ORIGINAL_CALL_BYTES = b"binary.LittleEndian.Uint32(afterPrefix[len(afterPrefix)-valuePtrSummaryLenSize:])"
GLOBAL_FILE = "internal/valuelog/valuelog.go"
GLOBAL_FILE_BLOB = "ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd"
FLAG_START, FLAG_END = 403, 444
FLAG_BYTES = b"FrameFlagHasValuePtrSummary byte = 1 << 2"
FLAG_BLOB = "d784131c37474353a6cc139cd69f2ea9cc4ae40f"
ERROR_START, ERROR_END = 639, 698
ERROR_BYTES = b"ErrCorrupt         = errors.New(\"valuelog: corrupt record\")"
ERROR_BLOB = "f07f9e1101d28ba77b9c9e42a8183ef683fb314e"
SITES = [
    (3885,3901,b"len(afterPrefix)","","len","builtin",False,""),
    (3977,4058,b"binary.LittleEndian.Uint32(afterPrefix[len(afterPrefix)-valuePtrSummaryLenSize:])","encoding/binary","Uint32","opaque_callable",False,"opaque_package"),
    (4016,4032,b"len(afterPrefix)","","len","builtin",False,""),
    (4118,4136,b"uint64(trailerLen)","","","conversion",False,""),
    (4162,4186,b"uint64(len(afterPrefix))","","","conversion",False,""),
    (4169,4185,b"len(afterPrefix)","","len","builtin",False,""),
    (4237,4253,b"len(afterPrefix)","","len","builtin",False,""),
    (4281,4296,b"int(trailerLen)","","","conversion",False,""),
    (4356,4372,b"len(afterPrefix)","","len","builtin",False,""),
]
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    _, _, _ = valuelog.RGSummaryTrailerStripFragmentSourceProbe(nil, 0)
}
"""
WRAPPER = "internal/valuelog/rg_summary_trailer_strip_fragment_source_probe.go"
WRAPPER_BYTES = b"""package valuelog

func RGSummaryTrailerStripFragmentSourceProbe(afterPrefix []byte, flags byte) ([]byte, []byte, error) {
    return stripFrameSummaryTrailerBytes(afterPrefix, flags)
}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES, WRAPPER: WRAPPER_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n?? "+WRAPPER.encode()+b"\n"
COMPILER_PARENT = "790be4dc75a3b52ad32e8bae6af44820101b920c"
QUALIFIED_LOCAL_SOURCE_PARENT = "874cb7e1b063c69770ebff52bcab9e867abebabb"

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
    globals_raw=physical(source/GLOBAL_FILE).read_bytes()
    need(git_blob(globals_raw)==GLOBAL_FILE_BLOB and globals_raw[FLAG_START:FLAG_END]==FLAG_BYTES and
         git_blob(FLAG_BYTES)==FLAG_BLOB and globals_raw[ERROR_START:ERROR_END]==ERROR_BYTES and
         git_blob(ERROR_BYTES)==ERROR_BLOB,"different exact physical cross-file flag/error declarations")
    need(all(data[start:end]==body for start,end,body,*_ in SITES),"different exact original call bytes")
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    return {"commit":PIN,"tree":TREE,"go_file":ORIGINAL,"go_blob":ORIGINAL_BLOB,"go_sha256":sha(data),
            "go_start":DECL_START,"go_end":DECL_END,"declaration_sha256":sha(data[DECL_START:DECL_END]),
            "body_sha256":sha(data[DECL_START:DECL_END][data[DECL_START:DECL_END].index(b"{"):]),
            "physical_cross_file_globals":{"go_file":GLOBAL_FILE,"go_blob":GLOBAL_FILE_BLOB,"go_sha256":sha(globals_raw),
                "flag":{"name":"FrameFlagHasValuePtrSummary","start":FLAG_START,"end":FLAG_END,"git_blob":FLAG_BLOB,"sha256":sha(FLAG_BYTES),"typed_identity_proven":False},
                "error":{"name":"ErrCorrupt","start":ERROR_START,"end":ERROR_END,"git_blob":ERROR_BLOB,"sha256":sha(ERROR_BYTES),"runtime_identity_proven":False}},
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
    entry = by.get("treedb.dev/cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe")):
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
    need(ORIGINAL in local_source_pins and all(local_source_pins.get(path)==sha(raw) for path,raw in ADDITIONS.items()),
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

def verify_local_parser_inventory(rows,selection):
    local={row["import"]:row for row in selection["roster"] if row["main_module"]}
    pins,sizes=selection["local_source_pins"],selection["local_source_sizes"]
    for row in rows:
        name=row.get("package")
        if name not in local or row.get("status") not in ("source_typechecked","source_typechecked_declaration_census_refused","blocked_by_dependency","source_typecheck_refused"):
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

def checked_original_declaration(rows, receipt):
    owner = next((row for row in rows if row.get("package") == "treedb.dev/internal/valuelog"), None)
    if owner is None or owner.get("status") != "source_typechecked":
        return None
    matches = [decl for decl in owner.get("declarations") or [] if decl.get("go_file") == ORIGINAL and
               decl.get("go_start") == DECL_START and decl.get("go_end") == DECL_END]
    need(len(matches) == 1, "source-typechecked valuelog lacks exact one pinned original declaration")
    row = matches[0]
    need(row.get("id") == ORIGINAL_ID and row.get("go_sha256") == receipt["go_sha256"] and
         row.get("declaration_sha256") == receipt["declaration_sha256"] and row.get("body_sha256")==receipt["body_sha256"] and
         row.get("status") == "source_checked_unprobed" and
         re.fullmatch(r"func\(afterPrefix \[\](?:byte|uint8), flags (?:byte|uint8)\) \(framePayload \[\](?:byte|uint8), summaryEnvelope \[\](?:byte|uint8), err error\)",row.get("go_signature","")) is not None,
         "different exact pinned original declaration identity or checked signature")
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
         focus.get("local_body_requested") is True and focus.get("local_fragment_requested") is True and focus.get("status")=="complete_static_census" and not focus.get("failure") and
         len(focus.get("bodies") or [])==1 and len(focus.get("sites") or [])==len(SITES) and
         focus.get("indexed_owners")==1 and 0<focus.get("indexed_declarations",0)<=4096 and 0<focus.get("visited_nodes",0)<=4096,
         "missing exact complete original checked function focus")
    checked_row=checked_original_declaration(checked["packages"],receipt)
    body=focus["bodies"][0]
    need(checked_row is not None and body==checked_row and body.get("role")=="function" and body.get("generic") is False,
         "different exact original receiverless checked declaration")
    need([x.get("site",{}).get("go_start") for x in focus["sites"]]==[row[0] for row in SITES],"different exact ordered original source call sites")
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
            need(site.get("receiver")=="encoding/binary.littleEndian" and selection==[3] and type(selection[0]) is int and not site.get("selection_indirect"),"different actual checked stock method receiver selection")
            receiver={"package":package,"method":name,"receiver":site["receiver"],"selection":selection,"indirect":False,
                      "source_start":start,"source_end":end,"call_sha256":sha(raw)}
        else:
            need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
                 "unexpected selected receiver outside exact stock method")
    need(receiver is not None,"missing actual stock method source receiver")
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":1,"sites":len(SITES),
            "stock_method":receiver}

def verified_local_body(checked,receipt):
    local=checked["focused_source_calls"].get("local_body")
    need(isinstance(local,dict) and local.get("schema")=="go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root")==ORIGINAL_ID and local.get("declaration")==checked_original_declaration(checked["packages"],receipt) and
         local.get("status")=="local_ir_checked" and not local.get("failure") and local.get("startup_expanded") is False and
         local.get("emission_authority") is False and not local.get("receiver") and not local.get("endian_append") and
         len(local.get("formal_rows") or [])==2 and len(local.get("calls") or [])==1 and local.get("blocks")==13,
         "different actual complete checked private endian read local IR")
    proof=local.get("endian_read")
    need(isinstance(proof,dict) and proof.get("schema")=="go2rust-archive-diagnostic-focused-endian-read/v1" and
         proof.get("startup_authority") is False and proof.get("emission_authority") is False and
         proof.get("stock_owner")=="LittleEndian" and proof.get("stock_method")=="Uint32" and proof.get("stock_width")==4 and
         proof.get("stock_selection")==[3] and type(proof.get("stock_instance")) is int and proof["stock_instance"]>0,
         "different exact canonical checked endian read proof")
    formals=local["formal_rows"]
    need([(r["index"],r["name"]) for r in formals]==[(0,"afterPrefix"),(1,"flags")] and
         formals[0]["type"] in ("[]byte","[]uint8") and formals[1]["type"] in ("byte","uint8"),
         "different checked actual original formal ABI")
    data,flags=proof.get("data_formal"),proof.get("scalar_formal")
    need([r["symbol"] for r in formals]==[data,flags] and data!=flags and data>0 and flags>0,"different exact checked formal symbols")
    cc=proof.get("constants")
    need(isinstance(cc,list) and len(cc)==2,"missing exact checked constant roster")
    const={row["name"]:row for row in cc}
    physical=receipt["physical_cross_file_globals"]
    width=receipt["physical_package_const_source"]
    need(set(const)=={"FrameFlagHasValuePtrSummary","valuePtrSummaryLenSize"} and
         const["FrameFlagHasValuePtrSummary"].get("value")=="4" and const["valuePtrSummaryLenSize"].get("value")=="4",
         "different actual checked constant values")
    for row,src,path,file_sha in ((const["FrameFlagHasValuePtrSummary"],physical["flag"],physical["go_file"],physical["go_sha256"]),
                                  (const["valuePtrSummaryLenSize"],width,ORIGINAL,receipt["go_sha256"])):
        need(row.get("go_file")==path and row.get("go_sha256")==file_sha and row.get("declaration_start")==src["start"] and
             row.get("declaration_end")==src["end"] and row.get("declaration_sha256")==src["sha256"],
             "different exact checked constant declaration and physical source")
    cut=proof.get("caller_error")
    need(isinstance(cut,dict) and cut.get("name")=="ErrCorrupt" and cut.get("go_type")=="error" and cut.get("go_file")==physical["go_file"] and
         cut.get("go_sha256")==physical["go_sha256"] and cut.get("declaration_start")==physical["error"]["start"] and
         cut.get("declaration_end")==physical["error"]["end"] and cut.get("declaration_sha256")==physical["error"]["sha256"] and
         type(proof.get("caller_error_symbol")) is int and proof["caller_error_symbol"]>0,
         "different exact caller-owned error source identity (not value initialization)")
    ops,values,places=local.get("instruction_rows"),local.get("value_rows"),local.get("place_rows")
    need(isinstance(ops,list) and isinstance(values,list) and isinstance(places,list) and
         len(ops)==local.get("instructions") and len(values)==local.get("values") and len(places)==local.get("places") and
         [v["id"] for v in values]==list(range(1,len(values)+1)) and [p["id"] for p in places]==list(range(1,len(places)+1)),
         "different complete private physical operand/place/instruction census")
    by_value={};by_place={p["id"]:p for p in places};value_type={v["id"]:v["type"] for v in values};use_count={i:0 for i in value_type}
    used_ops=set();used_places=set();used_blocks=set()
    for op in ops:
        need(op.get("op") in ("declare","zero","load","store","len","const","binary","convert","slice_view","method_ref","call"),"unproved physical endian read opcode")
        for value in op["results"]:
            need(value in value_type and value not in by_value,"different unique actual SSA producer")
            by_value[value]=op
        for value in op["inputs"]+([op["callee"]] if op.get("callee") else []):
            need(value in use_count,"foreign physical operand value");use_count[value]+=1
    need(all(p.get("kind")=="symbol" and not p.get("base") and not p.get("parent") and not p.get("index") and not p.get("field_path") for p in places),
         "unexpected projected storage in read-only private frame")
    def exact_span(row,start,end):
        return row=={"known":True,"go_start":start,"go_end":end}
    def use(op,kind):
        need(isinstance(op,dict) and op.get("op")==kind,"different exact physical operation "+kind)
        key=(op["block"],op["index"])
        need(key not in used_ops,"duplicate physical instruction custody");used_ops.add(key)
    def place(id,symbol,start,end):
        p=by_place.get(id)
        need(isinstance(p,dict) and id not in used_places and p.get("symbol")==symbol and exact_span(p.get("span"),start,end),
             "different actual physical symbol/place source")
        used_places.add(id);return p
    def source_store(block,start,end,symbol):
        return one([op for op in ops if op["block"]==block and op["op"]=="store" and exact_span(op["span"],start,end) and
                    len(op["places"])==1 and by_place[op["places"][0]].get("symbol")==symbol],"different actual source/slot store")
    def declaration(block,start,end,symbol):
        return one([op for op in ops if op["block"]==block and op["op"]=="declare" and exact_span(op["span"],start,end) and op.get("symbol")==symbol],
                   "different actual source/slot declaration")
    # Independently reconstructed exact expression tree for this one
    # pinned original declaration; not a compiler recognition heuristic.
    def S(kind,start,end,*args):return (kind,start,end,args)
    def L(symbol,start,end):return S("load",start,end,symbol)
    def K(value,start,end):return S("const",start,end,value)
    def N(start,end):return S("zero",start,end)
    def Len(start,end,argStart,argEnd):return S("len",start,end,L(data,argStart,argEnd))
    def B(token,start,end,left,right):return S("binary",start,end,token,left,right)
    def Conv(typ,start,end,arg):return S("convert",start,end,typ,arg)
    def View(mask,start,end,*args):return S("slice_view",start,end,mask,*args)
    def guard_exprs(trailer):
        return [
            B("==",3806,3844,B("&",3806,3839,L(flags,3806,3811),K("4",3812,3839)),K("0",3843,3844)),
            B("<",3885,3926,Len(3885,3901,3889,3900),K("4",3904,3926)),
            B("==",4063,4078,L(trailer,4063,4073),K("0",4077,4078)),
            B(">",4118,4186,B("+",4118,4159,Conv("uint64",4118,4136,L(trailer,4125,4135)),K("4",4137,4159)),
              Conv("uint64",4162,4186,Len(4169,4185,4173,4184)))]
    stock_receiver=proof["stock_receiver"];stock_callable=proof["stock_callable"];stock_call=proof["stock_call"]
    cut_sites={row["value"]:row for row in proof.get("caller_error_loads",[])}
    need(len(cut_sites)==3 and all(row.get("place") for row in cut_sites.values()),"different actual three direct caller error loads")
    cut_symbol=proof["caller_error_symbol"]
    # Expression validator permits only existing actual implicit constant
    # integer conversion with exact source span; explicit conversions
    # retain their original target and checked child.
    def expression(spec,id,block,limit):
        kind,start,end,args=spec
        op=by_value.get(id)
        need(isinstance(op,dict) and op["block"]==block and op["index"]<limit and op["results"]==[id],
             "different actual source expression producer/order")
        if kind=="const" and op["op"]=="convert":
            use(op,"convert")
            need(len(op["inputs"])==1 and not op["places"] and exact_span(op["span"],start,end),"different actual checked implicit constant conversion")
            return expression(spec,op["inputs"][0],block,op["index"])
        use(op,kind)
        need(exact_span(op["span"],start,end),"different exact physical expression source span")
        def children(specs,ids):
            need(len(specs)==len(ids) and len(ids)>0,"different actual expression operand arity")
            first=previous=None
            for child,value in zip(specs,ids):
                begin=expression(child,value,block,op["index"])
                need(previous is None or begin>previous,"different actual expression evaluation order")
                if first is None:first=begin
                previous=by_value[value]["index"]
            return first
        if kind=="load":
            need(op["inputs"]==[] and len(op["places"])==1,"different actual source symbol load")
            place(op["places"][0],args[0],start,end)
            if args[0]==cut_symbol:
                site=cut_sites.get(id)
                need(site=={"block":block,"index":op["index"],"value":id,"place":op["places"][0]} and value_type[id]=="error",
                     "different exact caller error load")
            return op["index"]
        if kind=="const":
            need(op["inputs"]==[] and op["places"]==[] and op.get("scalar_constant")==args[0],"different actual checked numeric constant")
            return op["index"]
        if kind=="zero":
            need(op["inputs"]==[] and op["places"]==[] and value_type[id] in ("[]uint8","[]byte","error"),
                 "different actual typed nil result")
            return op["index"]
        if kind=="binary":
            need(op.get("token")==args[0] and op["places"]==[],"different actual checked numeric operation")
            return children(args[1:],op["inputs"])
        if kind=="convert":
            need(value_type[id]==args[0] and op["places"]==[],"different actual checked conversion result type")
            return children(args[1:],op["inputs"])
        if kind=="len":
            need(op.get("name")=="len" and op.get("symbol",0)>0 and value_type[id]=="int" and op["places"]==[],
                 "different actual canonical length result")
            return children(args,op["inputs"])
        if kind=="slice_view":
            need(op.get("bound_mask")==args[0] and op["places"]==[] and value_type[id] in ("[]uint8","[]byte"),"different actual live descriptor bounds")
            return children(args[1:],op["inputs"])
        if kind=="call":
            need(id==stock_call["value"] and stock_call["block"]==block and stock_call["index"]==op["index"] and
                 len(op["inputs"])==1 and op["inputs"][0]==proof["stock_descriptor"] and op.get("callee")==stock_callable["value"] and
                 value_type[id]=="uint32" and re.fullmatch(r"func\([^)]*\[\](?:byte|uint8)\) uint32",op.get("type","")) is not None,
                 "different exact canonical read callable signature and sole result")
            ref=by_value.get(stock_callable["value"]);use(ref,"method_ref")
            receiver=by_value.get(stock_receiver["value"]);use(receiver,"load")
            need(ref["block"]==block==receiver["block"] and receiver["index"]<ref["index"]<op["index"] and
                 stock_callable["index"]==ref["index"] and stock_receiver["index"]==receiver["index"] and
                 ref["inputs"]==[stock_receiver["value"]] and ref.get("instance")==proof["stock_instance"] and
                 receiver["places"]==[stock_receiver["place"]] and receiver["inputs"]==[] and
                 exact_span(ref["span"],3977,4003) and exact_span(receiver["span"],3977,4003),
                 "different sampled stock receiver/callable source")
            sym=by_place[stock_receiver["place"]]["symbol"]
            place(stock_receiver["place"],sym,3977,3996)
            first=children(args,op["inputs"]);need(first>ref["index"],"stock call argument evaluated before sampled receiver")
            return receiver["index"]
        raise ProbeError("unproved source expression expectation")
    returns=proof.get("returns");guards=proof.get("guards")
    actual_returns=local.get("returns");actual_branches=local.get("branches");actual_jumps=local.get("jumps")
    need(isinstance(returns,list) and len(returns)==5 and isinstance(guards,list) and len(guards)==4 and
         isinstance(actual_returns,list) and len(actual_returns)==5 and isinstance(actual_branches,list) and len(actual_branches)==4 and
         isinstance(actual_jumps,list) and len(actual_jumps)==4,"different complete actual guard/return CFG")
    slots=returns[0]["result_slots"]
    need(len(slots)==3 and len(set(slots))==3 and all(row.get("result_slots")==slots for row in returns),"different actual three named result slots")
    branch_by={row["block"]:row for row in actual_branches};jump_by={row["block"]:row for row in actual_jumps};return_by={row["block"]:row for row in actual_returns}
    def block_use(id):
        need(type(id) is int and 1<=id<=local["blocks"] and id not in used_blocks,"different actual straight guard/return block")
        used_blocks.add(id)
    current=guards[0]["block"];need(current==1,"different actual original entry")
    block_use(current);previous=-1
    for symbol in slots:
        d=declaration(current,DECL_START,DECL_END,symbol);use(d,"declare")
        st=source_store(current,DECL_START,DECL_END,symbol);use(st,"store")
        need(previous<d["index"]<st["index"] and len(st["inputs"])==1,"different ordered named result initialization")
        z=by_value[st["inputs"][0]];use(z,"zero")
        need(z["block"]==current and d["index"]<z["index"]<st["index"] and exact_span(z["span"],DECL_START,DECL_END),"different exact initial named result zero")
        place(st["places"][0],symbol,DECL_START,DECL_END);previous=st["index"]
    def assign(block,start,end,lhs0,lhs1,name,spec,after):
        d=one([row for row in ops if row["block"]==block and row["op"]=="declare" and exact_span(row["span"],start,end) and row.get("name")==name],
              "different checked private scalar declaration")
        symbol=d["symbol"];use(d,"declare")
        st=source_store(block,start,end,symbol);use(st,"store");place(st["places"][0],symbol,lhs0,lhs1)
        need(len(st["inputs"])==1 and st["index"]>d["index"],"different original scalar store order")
        first=expression(spec,st["inputs"][0],block,d["index"])
        need(first>after,"different scalar expression order")
        return symbol,st["index"]
    def returned(index,block,after,specs,start,end,aliases,has_cut):
        row=returns[index];term=return_by[block]
        need(row["block"]==block and exact_span(row["source"],start,end) and row["input_alias"]==aliases and
             row["caller_error_cut"] is has_cut and len(row["values"])==3 and term["use_result_slots"] is True and term["inputs"]==[] and
             exact_span(term["span"],start,end),"different exact original result/caller-cut/alias return")
        previous=after
        for spec,value in zip(specs,row["values"]):
            first=expression(spec,value,block,len([o for o in ops if o["block"]==block]))
            need(first>previous,"different actual ordered named return expression");previous=by_value[value]["index"]
        for symbol,value in zip(slots,row["values"]):
            st=source_store(block,start,end,symbol);use(st,"store");place(st["places"][0],symbol,start,end)
            need(st["inputs"]==[value] and st["index"]>previous,"different actual ordered named return slot transfer");previous=st["index"]
    def guarded(index,spec,ifstart,ifend,rets,retstart,retend,aliases,has_cut):
        nonlocal current,previous
        g=guards[index];b=branch_by[current]
        need(g["block"]==current and b["inputs"]==[g["predicate"]] and b["targets"]==[g["true_return"],g["false_target"]] and
             exact_span(g["source"],ifstart,ifend) and exact_span(b["span"],ifstart,ifend),"different actual ordered source guard branch")
        first=expression(spec,g["predicate"],current,len([o for o in ops if o["block"]==current]))
        need(first>previous,"different actual original predicate order")
        use_count[g["predicate"]]+=1
        yes,no=g["true_return"],g["false_target"];block_use(yes)
        returned(index,yes,-1,rets,retstart,retend,aliases,has_cut)
        block_use(no);jump=jump_by[no]
        need(not any(o["block"]==no for o in ops) and exact_span(jump["span"],ifstart,ifend),"different exact original empty false continuation")
        current=jump["target"];block_use(current);previous=-1
    g=guard_exprs(-1)
    guarded(0,g[0],3803,3880,[L(data,3856,3867),N(3869,3872),N(3874,3877)],3849,3877,[True,False],False)
    guarded(1,g[1],3882,3961,[N(3938,3941),N(3943,3946),L(cut_symbol,3948,3958)],3931,3958,[False,False],True)
    trailer,previous=assign(current,3963,4058,3963,3973,"trailerLen",
        S("call",3977,4058,View(1,4004,4057,L(data,4004,4015),B("-",4016,4055,Len(4016,4032,4020,4031),K("4",4033,4055)))),previous)
    g=guard_exprs(trailer)
    guarded(2,g[2],4060,4113,[N(4090,4093),N(4095,4098),L(cut_symbol,4100,4110)],4083,4110,[False,False],True)
    guarded(3,g[3],4115,4221,[N(4198,4201),N(4203,4206),L(cut_symbol,4208,4218)],4191,4218,[False,False],True)
    end,previous=assign(current,4223,4296,4223,4233,"payloadEnd",
        B("-",4237,4296,B("-",4237,4278,Len(4237,4253,4241,4252),K("4",4256,4278)),
          Conv("int",4281,4296,L(trailer,4285,4295))),previous)
    returned(4,current,previous,[View(2,4305,4329,L(data,4305,4316),L(end,4318,4328)),
        View(3,4331,4396,L(data,4331,4342),L(end,4343,4353),B("-",4356,4395,Len(4356,4372,4360,4371),K("4",4373,4395))),
        N(4398,4401)],4298,4401,[True,True],False)
    need(len(used_blocks)==local["blocks"] and len(used_ops)==len(ops) and len(used_places)==len(places) and
         set(by_value)==set(value_type) and all(n==1 for n in use_count.values()),"incomplete exact original local CFG/SSA/place source custody")
    return {"checked":True,"status":"local_ir_checked","root":ORIGINAL_ID,"blocks":local["blocks"],"instructions":local["instructions"],
            "values":local["values"],"places":local["places"],"endian_read":proof,"startup_expanded":False,"emission_authority":False}

def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and admission.get("typecheck_started") is False and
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
                                                  "status": row["status"],"go_signature":row["go_signature"]}
        observed["focused_source_calls"] = verified_focus(checked, receipt)
        if observed["focused_source_calls"]["complete"]:
            observed["focused_local_ir"] = verified_local_body(checked, receipt)
    return observed

def verified_no_ordinary_authority(typed,admission):
    need(isinstance(typed,dict) and isinstance(admission,dict) and typed.get("graph_state")=="not_built" and
         typed.get("functions")==[] and typed.get("override_candidates")==[] and admission.get("typecheck_started") is False,
         "contradictory ordinary startup/graph/override authority")
    return True

def verified_fragment(checked,local_proof,selection,go_root):
    local=checked["focused_source_calls"]["local_body"]
    obs=local.get("fragment")
    need(isinstance(obs,dict) and obs.get("status")=="fragment_rendered" and not obs.get("failure") and
         obs.get("receipt") is None and obs.get("method_receipt") is None and obs.get("search_method_receipt") is None and obs.get("endian_append_receipt") is None,
         "different exact private endian read fragment observation")
    receipt=obs.get("endian_read_receipt")
    need(isinstance(receipt,dict) and receipt.get("declaration")==local["declaration"] and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("endian_read")==local_proof["endian_read"],"different actual checked read/error/descriptor source and fragment receipt")
    symbol,record=receipt.get("rust_symbol"),receipt.get("stock_receiver_rust_record")
    rust,types_rust=receipt.get("rust_fragment"),receipt.get("rust_types")
    need(isinstance(symbol,str) and re.fullmatch(r"s_[0-9]+_g_[A-Za-z0-9_]+",symbol) and
         isinstance(record,str) and re.fullmatch(r"Record_[0-9]+",record) and
         isinstance(rust,str) and 0<len(rust.encode())<=128*1024 and sha(rust.encode())==receipt.get("rust_sha256") and
         isinstance(types_rust,str) and 0<len(types_rust.encode())<=16*1024 and sha(types_rust.encode())==receipt.get("rust_types_sha256"),
         "different exact bounded actual emitted source digests")
    slice_type="crate::go_memory::Slice<u8>"
    error_type="crate::go_interface::InterfaceValue"
    params,results=receipt.get("params"),receipt.get("results")
    need(isinstance(params,list) and len(params)==2 and params[0].get("go_type") in ("[]byte","[]uint8") and params[0].get("rust_type")==slice_type and
         params[1].get("go_type") in ("byte","uint8") and params[1].get("rust_type")=="u8" and isinstance(results,list) and len(results)==3 and
         all(r.get("go_type") in ("[]byte","[]uint8") and r.get("rust_type")==slice_type for r in results[:2]) and
         results[2]=={"go_type":"error","rust_type":error_type} and receipt.get("caller_error_abi")==results[2] and
         receipt.get("caller_error_parameter")=="_g_focused_caller_error","different actual original ABI and explicit caller-error operand")
    result_type="("+slice_type+", "+slice_type+", "+error_type+")"
    first=rust.splitlines()[0]
    pattern=(r"pub fn "+re.escape(symbol)+r"\(mut ([A-Za-z_][A-Za-z0-9_]*): "+re.escape(slice_type)+r", mut ([A-Za-z_][A-Za-z0-9_]*): u8, "+
             re.escape(receipt["caller_error_parameter"])+r": "+re.escape(error_type)+r"\) -> "+re.escape(result_type)+r" \{")
    match=re.fullmatch(pattern,first)
    need(match is not None and len(set(match.groups()))==2 and rust.count("_g_focused_caller_error.clone()")==3 and
         rust.count("u32::from_le_bytes(")==1 and ".get(3)" in rust and rust.count(".view(")==3 and
         "crate::go_memory_types::"+record in rust,"different actual complete emitted ABI, checked stock read, caller-error and descriptor views")
    expected_types="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record+" {\n}\n"
    need(types_rust==expected_types,"different exact actual stateless nominal stock record")
    metadata=receipt.get("metadata_only_types")
    need(isinstance(metadata,list) and len(metadata)==1 and len(metadata[0].get("canonical_len_symbols") or [])==1 and
         metadata[0].get("canonical_len_uses")==5,"different actual canonical len-only metadata")
    expected_stock={"binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
                    "native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
                    "native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
                    "varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726"}
    binary_dir=go_root/"src/encoding/binary"
    need({p.name for p in binary_dir.iterdir() if p.name.endswith(".go") and not p.name.endswith("_test.go")}==set(expected_stock) and
         all(sha(physical(binary_dir/name).read_bytes())==digest for name,digest in expected_stock.items()) and
         receipt.get("stock_source_sha256")==expected_stock,"different exact independently pinned canonical SDK binary sources")
    selected=one([row for row in selection["roster"] if row["import"]=="encoding/binary"],"missing actual selected canonical SDK package")
    expected=["binary.go","native_endian_little.go","varint.go"]
    need(selected.get("standard") is True and sorted(selected["go_files"])==sorted(expected) and
         receipt.get("stock_selected_go_files")==selected["go_files"] and sorted(receipt.get("stock_compiled_go_files") or [])==sorted(expected),
         "different actual selected/compiled canonical endian source roster")
    compiler_root=Path(__file__).resolve(strict=True).parents[2]
    def tracked(path):
        data=physical(compiler_root/path).read_bytes()
        blob=git(compiler_root,"rev-parse","HEAD:"+path).strip().decode()
        need(git_blob(data)==blob,"different exact compiler runtime source blob")
        return data,blob
    assets=receipt.get("runtime_assets")
    sources=receipt.get("runtime_sources")
    paths=["go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"]
    if "crate::typed_ir_runtime::" in rust+types_rust:paths.append("typed_ir_runtime.rs")
    need(isinstance(assets,list) and isinstance(sources,list) and [row.get("path") for row in assets]==paths and
         [row.get("path") for row in sources]==paths,"different exact endian read runtime asset/source inventory")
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
    files={"method.rs":rust.encode(),"go_memory_types.rs":types_rust.encode(),
           "endian-read-fragment.json":(json.dumps(receipt,indent=2,sort_keys=True)+"\n").encode(),**asset_bytes}
    summary={"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":receipt["rust_sha256"],
             "rust_types_sha256":receipt["rust_types_sha256"],"params":params,"results":results,"caller_error_abi":receipt["caller_error_abi"],
             "caller_error_parameter":receipt["caller_error_parameter"],"runtime_assets":assets,
             "runtime_source_custody":statuses,"file_hashes":{path:sha(data) for path,data in files.items()},
             "stock_source_sha256":expected_stock,"startup_authority":False,"application_authority":False}
    return summary,files

def verified_compiler_refusal(diagnostics,reject,selection,receipt,report,go_root):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest
    report["compiler_stage"]=typed.get("stage")
    need(typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and
         typed.get("scope")=="selected" and typed.get("normal_failure")==reject and typed.get("stage")=="source" and typed.get("graph_state")=="not_built" and
         typed.get("functions")==[] and typed.get("override_candidates")==[] and
         reject.get("code")=="typed-ir-source" and typed.get("archived_source_input") is None and
         isinstance(typed.get("archive_source_admission"),dict),"nonqualifying source refusal stage")
    need(verified_no_ordinary_authority(typed,typed["archive_source_admission"]),"missing exact no ordinary authority gate")
    report["archive_admission"]=verified_admission_counts(typed["archive_source_admission"],selection,receipt,reject)
    admission=report["archive_admission"]
    need(admission.get("preflight_refused") is True and admission.get("diagnostic_roster_complete") is True and
         admission.get("focused_source_calls",{}).get("complete") is True and admission.get("focused_local_ir",{}).get("checked") is True,
         "different complete original local IR stage")
    checked=typed["archive_source_admission"]["diagnostic_checked_source"]
    local_proof=admission["focused_local_ir"]
    controls=verify_actual_receipt_controls(checked,receipt,local_proof,selection,go_root)
    summary,files=verified_fragment(checked,local_proof,selection,go_root)
    stage=diagnostics.parent.parent/(diagnostics.parent.name+"-read-assets-staging")
    dest=diagnostics.parent/"fragment-proof"
    need(not stage.exists() and not stage.is_symlink() and not dest.exists() and not dest.is_symlink(),"different fresh complete fragment asset publication")
    try:
        stage.mkdir(mode=0o700)
        for name,data in files.items():
            with (stage/name).open("xb") as handle:handle.write(data)
        need(sorted(p.name for p in stage.iterdir())==sorted(files) and all((stage/name).read_bytes()==data for name,data in files.items()),
             "different exact staged emitted source asset bytes")
        os.replace(stage,dest)
    except BaseException:
        if stage.exists():shutil.rmtree(stage)
        raise
    summary["asset_directory"]="fragment-proof"
    admission["actual_receipt_controls"]=controls
    admission["focused_endian_read_fragment"]=summary
    return "original_summary_trailer_strip_fragment_rendered_no_execution"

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


def verify_receipt_controls():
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
            "wrong_parser_size":must_refuse(lambda:verify_local_parser_inventory([dict(row,sources=[{"go_file":"main.go","sha256":"good","bytes":8}])],selection),"wrong actual local parser size"),
            "blocked_parser_inventory":must_refuse(lambda:verify_local_parser_inventory([dict(row,status="blocked_by_dependency",sources=[])],selection),"missing post-parse blocked file"),
            "refused_parser_digest":must_refuse(lambda:verify_local_parser_inventory([dict(row,status="source_typecheck_refused",sources=[{"go_file":"main.go","sha256":"foreign","bytes":7}])],selection),"wrong post-parse refused digest")}

def verify_actual_receipt_controls(checked,receipt,local_proof,selection,go_root):
    def mutate(fn,label):
        value=copy.deepcopy(checked)
        fn(value["focused_source_calls"]["local_body"])
        return must_refuse(lambda:verified_local_body(value,receipt),label)
    def wrong_call(local):
        q=local["endian_read"]["stock_call"]
        row=one([r for r in local["instruction_rows"] if q["value"] in r["results"]],"missing stock call control")
        row["type"]="uint32"
    def swap(local):
        local["branches"][0]["targets"].reverse()
    def bound(local):
        row=one([r for r in local["instruction_rows"] if r["op"]=="slice_view" and r["span"]["go_start"]==4305],"missing actual final view control")
        row["bound_mask"]=1
    def cut(local):
        proof=local["endian_read"];v=proof["caller_error_loads"][0]["value"]
        row=one([r for r in local["instruction_rows"] if v in r["results"]],"missing actual caller error control")
        row["places"]=[proof["stock_receiver"]["place"]]
    def result_slot(local):
        local["endian_read"]["returns"][-1]["result_slots"].reverse()
    def missing_parser():
        value=copy.deepcopy(checked)
        row=one([r for r in value["packages"] if r["package"]==OWNER],"missing selected original parser row")
        row["sources"].pop()
        return must_refuse(lambda:verify_local_parser_inventory(value["packages"],selection),"missing original parser file")
    def wrong_digest():
        value=copy.deepcopy(checked)
        row=one([r for r in value["packages"] if r["package"]==OWNER],"missing selected original parser row")
        file=one([r for r in row["sources"] if r["go_file"]==ORIGINAL],"missing exact original parser row")
        file["sha256"]="0"*64
        return must_refuse(lambda:verify_local_parser_inventory(value["packages"],selection),"wrong original parser digest")
    wrong=copy.deepcopy(checked)
    fragment=wrong["focused_source_calls"]["local_body"]["fragment"]["endian_read_receipt"]
    raw=fragment["rust_fragment"];first,sep,tail=raw.partition("\n")
    need(sep and ": u8, " in first,"missing actual scalar ABI control source")
    fragment["rust_fragment"]=first.replace(": u8, ",": u16, ",1)+sep+tail
    fragment["rust_sha256"]=sha(fragment["rust_fragment"].encode())
    return {"call_signature_not_result":mutate(wrong_call,"wrong actual bound call signature"),
            "ordered_guard_targets":mutate(swap,"swapped original guard targets"),
            "final_view_bounds":mutate(bound,"different original final descriptor bounds"),
            "caller_error_place":mutate(cut,"different actual caller error source place"),
            "named_result_slot_order":mutate(result_slot,"different original named result slot order"),
            "missing_actual_parser_row":missing_parser(),"wrong_actual_parser_digest":wrong_digest(),
            "emitted_scalar_abi":must_refuse(lambda:verified_fragment(wrong,local_proof,selection,go_root),"different emitted original scalar ABI")}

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
    report = {"schema": "rg-fresh-original-valuelog-summary-trailer-strip-focus/v1",
              "compiler_parent": COMPILER_PARENT, "qualified_local_source_parent":QUALIFIED_LOCAL_SOURCE_PARENT,"compiler_sha256": sha(compiler.read_bytes()),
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-summary-trailer-strip-fragment-source-probe",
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
            report["outcome"] = verified_compiler_refusal(diagnostics,reject,report["selection"],receipt,report,physical(go.parent.parent,directory=True))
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
                          "located_original_emission": (admission.get("focused_endian_read_fragment") or {}).get("status")=="fragment_rendered",
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


def export_retained_public_source_bundle(output):
    # Executed only after the successful dedicated proof artifact upload.
    # Re-read only the exact emitted public source asset set, not compiler
    # internals, build cache, credentials, source checkout, or any app.
    output=physical(Path(output),directory=True)
    result_path=physical(output/"RESULT.json")
    need(result_path.stat().st_size<=8<<20,"oversized validated source result")
    result=json.loads(result_path.read_bytes())
    need(result.get("outcome")=="original_summary_trailer_strip_fragment_rendered_no_execution" and
         result.get("native_original_executed") is False and result.get("rust_application_built_or_executed") is False,
         "source bundle export requires actual successful source-only proof")
    summary=(result.get("archive_admission") or {}).get("focused_endian_read_fragment") or {}
    need(summary.get("status")=="fragment_rendered" and summary.get("asset_directory")=="fragment-proof" and
         summary.get("startup_authority") is False and summary.get("application_authority") is False,
         "different validated source-only retained fragment scope")
    expected=summary.get("file_hashes")
    required={"method.rs","go_memory_types.rs","endian-read-fragment.json","go_memory.rs","go_callable.rs",
              "go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}
    allowed=required|{"typed_ir_runtime.rs"}
    need(isinstance(expected,dict) and required<=set(expected)<=allowed and all(
        isinstance(h,str) and re.fullmatch(r"[0-9a-f]{64}",h) for h in expected.values()),"different bounded public emitted source roster")
    proof=physical(output/"fragment-proof",directory=True)
    need({p.name for p in proof.iterdir()}==set(expected),"different exact validated fragment asset roster")
    raw_files={}
    total=0
    for name in sorted(expected):
        path=physical(proof/name)
        size=path.stat().st_size
        limit=(1<<20) if name=="endian-read-fragment.json" else (512<<10)
        need(0<size<=limit and total+size<=2<<20,"bounded public retained source asset size")
        data=path.read_bytes();total+=size
        need(len(data)==size and sha(data)==expected[name],"different exact validated source asset digest")
        raw_files[name]=data
    # The exact receipt contains the method/type text and runtime source
    # text, so publish this one bounded byte bundle instead of duplicating
    # every runtime asset in the logs. All reconstructed files must match
    # their individually authenticated raw byte digests.
    manifest=raw_files["endian-read-fragment.json"]
    receipt=json.loads(manifest)
    need(receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt["rust_fragment"].encode()==raw_files["method.rs"] and receipt["rust_types"].encode()==raw_files["go_memory_types.rs"],
         "different validated public source manifest reconstruction")
    runtime={}
    for item in receipt["runtime_sources"]:
        name=item["path"];data=item["source"].encode()
        need(name not in runtime and name in raw_files and sha(data)==item["sha256"] and raw_files[name]==data,
             "different exact reconstructed public runtime source")
        runtime[name]=data
    need(set(runtime)==set(raw_files)-{"method.rs","go_memory_types.rs","endian-read-fragment.json"},
         "incomplete public runtime source reconstruction")
    chunk_bytes=3072
    header={"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64","manifest_bytes":len(manifest),
            "manifest_sha256":sha(manifest),"chunk_bytes":chunk_bytes,"chunks":(len(manifest)+chunk_bytes-1)//chunk_bytes,
            "files":{name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in raw_files.items()}}
    print(json.dumps({"retained_public_source_bundle":header},sort_keys=True),flush=True)
    for offset in range(0,len(manifest),chunk_bytes):
        data=manifest[offset:offset+chunk_bytes]
        print(json.dumps({"retained_public_source_chunk":{"offset":offset,"bytes":len(data),"sha256":sha(data),
                          "base64":base64.b64encode(data).decode("ascii")}},sort_keys=True),flush=True)

if __name__ == "__main__":
    if len(sys.argv)==3 and sys.argv[1]=="--export-retained-public-source-bundle":
        export_retained_public_source_bundle(sys.argv[2])
        sys.exit(0)
    sys.exit(main())
