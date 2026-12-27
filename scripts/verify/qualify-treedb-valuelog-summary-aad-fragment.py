#!/usr/bin/env python3
"""Fresh pinned original two-owner structural local typed-IR observation; no emission or native execution."""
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
CHILD = "internal/crypto/frame_cipher.go"
CHILD_FILE_BLOB = "e2f74f13cd65bb92eea0a5f385a4a7f9ae6b98f1"
CONST_START, CONST_END = 273, 318
CONST_BLOB = "ada5e3bfd41e8ee5a1e87b74c7c555c7501e20c0"
CONST_BYTES = b'valuePtrSummaryAADTag     = "vptr-summary-v1"'
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
DECL_START, DECL_END = 3265, 3456
DECL_BLOB = "f569432788cbdda69cb5c05d27d35b662d92d7ea"
CHILD_START, CHILD_END = 8527, 8958
CHILD_BLOB = "f6e4f4699ecd835f3d246b8b37b0e93ac7412bcf"
ORIGINAL_ID = "go.func/v1:treedb.dev/internal/valuelog#appendValueLogSummaryAAD"
CHILD_ID = "go.func/v1:treedb.dev/internal/crypto#AppendValueLogAAD"
OWNER = "treedb.dev/internal/valuelog"
CHILD_OWNER = "treedb.dev/internal/crypto"
SITES = [
    (ORIGINAL_ID,ORIGINAL,3358,3408,b"crypto.AppendValueLogAAD(dst, fileID, frameOffset)",CHILD_OWNER,"AppendValueLogAAD","direct_function",CHILD_ID,""),
    (ORIGINAL_ID,ORIGINAL,3417,3454,b"append(dst, valuePtrSummaryAADTag...)","","append","builtin","",""),
    (CHILD_ID,CHILD,8615,8623,b"len(dst)","","len","builtin","",""),
    (CHILD_ID,CHILD,8628,8636,b"cap(dst)","","cap","builtin","",""),
    (CHILD_ID,CHILD,8660,8687,b"make([]byte, base, base+16)","","make","builtin","",""),
    (CHILD_ID,CHILD,8690,8706,b"copy(grown, dst)","","copy","builtin","",""),
    (CHILD_ID,CHILD,8822,8879,b"binary.LittleEndian.PutUint32(dst[base+4:base+8], fileID)","encoding/binary","PutUint32","opaque_callable","","opaque_package"),
    (CHILD_ID,CHILD,8881,8944,b"binary.LittleEndian.PutUint64(dst[base+8:base+16], frameOffset)","encoding/binary","PutUint64","opaque_callable","","opaque_package"),
]
COMMAND = "cmd/rg-valuelog-summary-aad-source-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    _ = valuelog.RGSummaryAADSourceProbe(nil, 0, 0)
}
"""
WRAPPER = "internal/valuelog/rg_summary_aad_source_probe.go"
WRAPPER_BYTES = b"""package valuelog

func RGSummaryAADSourceProbe(dst []byte, fileID uint32, frameOffset uint64) []byte {
    return appendValueLogSummaryAAD(dst, fileID, frameOffset)
}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES, WRAPPER: WRAPPER_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n?? "+WRAPPER.encode()+b"\n"
COMPILER_PARENT = "ef6f941842c1e9471236bfb581fd10ec83fa3873"
HEAP_MODE = "go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG = "-gcflags=all=-d=variablemakethreshold=0"
STOCK_SHA = {
    "binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
    "native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
    "native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
    "varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726",
}
HEAP_SHA = {
    "runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
    "runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
    "runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
    "internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
    "internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
    "cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
    "cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
}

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
    child=physical(source/CHILD).read_bytes()
    mod=physical(source/"go.mod").read_bytes()
    summ=physical(source/"go.sum").read_bytes()
    need(len(data)==17624 and git_blob(data)==ORIGINAL_BLOB and len(child)==13247 and git_blob(child)==CHILD_FILE_BLOB and
         git_blob(mod)==MOD_BLOB and git_blob(summ)==SUM_BLOB,"different exact original source/module bytes")
    need(git_blob(data[DECL_START:DECL_END])==DECL_BLOB and git_blob(child[CHILD_START:CHILD_END])==CHILD_BLOB and
         data[CONST_START:CONST_END]==CONST_BYTES and git_blob(CONST_BYTES)==CONST_BLOB,
         "different exact pinned original root/child or physical string constant")
    raw={ORIGINAL:data,CHILD:child}
    need(all(raw[path][start:end]==body for _,path,start,end,body,*_ in SITES),"different exact pinned root/child call bytes")
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    def row(path,start,end,file_blob,decl_blob,id):
        src=raw[path];decl=src[start:end]
        return {"id":id,"go_file":path,"go_blob":file_blob,"go_sha256":sha(src),"go_start":start,"go_end":end,
                "declaration_git_blob":decl_blob,"declaration_sha256":sha(decl),"body_sha256":sha(decl[decl.index(b"{"):]),
                "declaration_source":decl.decode()}
    result=row(ORIGINAL,DECL_START,DECL_END,ORIGINAL_BLOB,DECL_BLOB,ORIGINAL_ID)
    result.update(commit=PIN,tree=TREE,go_mod_sha256=sha(mod),go_sum_sha256=sha(summ),
        child=row(CHILD,CHILD_START,CHILD_END,CHILD_FILE_BLOB,CHILD_BLOB,CHILD_ID),
        physical_package_const_source={"name":"valuePtrSummaryAADTag","start":CONST_START,"end":CONST_END,
               "git_blob":CONST_BLOB,"sha256":sha(CONST_BYTES),"typed_const_identity_proven":False})
    return result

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
    entry = by.get("treedb.dev/cmd/rg-valuelog-summary-aad-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-summary-aad-source-probe")):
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
                local_source_sizes[relative_file] = size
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
            "external_pins": pins, "local_source_pins": local_source_pins, "local_source_sizes": local_source_sizes,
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

def verify_prepared_local_parser_inventory(rows,selection):
    local={row["import"]:row for row in selection["roster"] if row["main_module"]}
    pins,sizes=selection["local_source_pins"],selection["local_source_sizes"]
    prepared=("source_typechecked","source_typechecked_declaration_census_refused","blocked_by_dependency","source_typecheck_refused")
    for row in rows:
        name=row.get("package")
        if name not in local or row.get("status") not in prepared:continue
        prefix=name.removeprefix("treedb.dev").lstrip("/")
        need(name=="treedb.dev" or name.startswith("treedb.dev/"),"different actual local selected parser owner")
        expected={}
        for leaf in local[name]["go_files"]:
            path=str(Path(prefix)/leaf)
            need(path not in expected and path in pins and path in sizes,"different selected local parser pin")
            expected[path]={"go_file":path,"sha256":pins[path],"bytes":sizes[path]}
        actual={}
        for item in row.get("sources") or []:
            path=item.get("go_file")
            need(path not in actual and path in expected and item==expected[path],"different actual prepared local parser file path/digest/size")
            actual[path]=item
        need(actual==expected,"incomplete actual prepared local parser file inventory")
    return True

def checked_declaration(rows, receipt):
    package=OWNER if receipt["id"]==ORIGINAL_ID else CHILD_OWNER
    owner=one([row for row in rows if row.get("package")==package],"missing exact selected root/child checked owner")
    need(owner.get("status")=="source_typechecked","original root/child checked source owner unavailable")
    row=one([d for d in owner.get("declarations") or [] if d.get("id")==receipt["id"]],"missing exact root/child stable declaration")
    need(all(row.get(key)==receipt[key] for key in ("id","go_file","go_start","go_end","go_sha256","declaration_sha256","body_sha256")) and
         row.get("status")=="source_checked_unprobed" and row.get("role")=="function" and row.get("generic") is False and
         isinstance(row.get("go_signature"),str) and row["go_signature"],"different exact original root/child checked declaration")
    return row

def checked_original_declaration(rows,receipt):
    return checked_declaration(rows,receipt)

def one(rows, reason):
    need(len(rows)==1,reason)
    return rows[0]

def verified_source_focus_only(checked,receipt,selection):
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ORIGINAL_ID and focus.get("complete_direct_static_census") is True and
         not focus.get("local_body_requested") and not focus.get("local_fragment_requested") and focus.get("local_body") is None and
         focus.get("status")=="complete_static_census" and not focus.get("failure") and
         len(focus.get("bodies") or [])==2 and len(focus.get("sites") or [])==len(SITES) and
         focus.get("indexed_owners")==2 and 0<focus.get("indexed_declarations",0)<=4096 and 0<focus.get("visited_nodes",0)<=4096,
         "missing exact complete two-body checked source focus")
    root=checked_declaration(checked["packages"],receipt)
    child=checked_declaration(checked["packages"],receipt["child"])
    bodies={b["id"]:b for b in focus["bodies"]}
    need(bodies=={ORIGINAL_ID:root,CHILD_ID:child},"different exact root/child full checked declaration census")
    source_by_path={ORIGINAL:receipt,CHILD:receipt["child"]}
    need(all(selection["local_source_pins"].get(path)==row["go_sha256"] for path,row in source_by_path.items()),
         "different selected pinned root/child parser file")
    edges=[]
    for owner,path,start,end,raw,package,name,kind,target,boundary in SITES:
        edge=one([x for x in focus["sites"] if x.get("site",{}).get("owner")==owner and x.get("site",{}).get("go_start")==start],
                 "different exact root/child call source")
        site=edge["site"]
        need(edge.get("boundary","")==boundary and site.get("owner")==owner and site.get("kind")==kind and
             site.get("invocation")=="call" and site.get("target","")==target and site.get("target_package","")==package and
             site.get("target_name","")==name and not site.get("generic") and not site.get("closure_depth") and
             site.get("go_file")==path and site.get("go_sha256")==source_by_path[path]["go_sha256"] and
             site.get("go_end")==end and site.get("call_sha256")==sha(raw),
             "different exact root/child source call edge")
        if kind=="opaque_callable":
            need(site.get("receiver")=="encoding/binary.littleEndian" and isinstance(site.get("selection"),list) and
                 site["selection"]==[{"PutUint32":4,"PutUint64":7}[name]] and
                 site.get("selection_indirect",False) is False,"different actual checked canonical stock method receiver")
        else:
            need(not site.get("receiver") and not site.get("selection") and site.get("selection_indirect",False) is False,
                 "unexpected selected receiver outside exact stock method")
        edges.append({"owner":owner,"go_file":path,"go_start":start,"go_end":end,"call_sha256":site["call_sha256"],
                      "kind":kind,"target":target,"target_package":package,"target_name":name,"boundary":boundary,
                      "receiver":site.get("receiver",""),"selection":site.get("selection",[]),
                      "selection_indirect":site.get("selection_indirect",False)})
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":2,"sites":len(SITES),
            "root_checked_declaration":root,"child_checked_declaration":child,"exact_root_child_edges":edges,
            "local_body_attempted":False,"emission_authority":False}

def verified_local_function_closure(local,focus,receipt):
    need(isinstance(local,dict) and local.get("schema")=="go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root")==ORIGINAL_ID and local.get("status")=="local_function_closure_checked" and not local.get("failure") and
         local.get("declaration")==focus["bodies"][0] and local.get("startup_expanded") is False and local.get("emission_authority") is False and
         not local.get("fragment"),"different verified private two-owner body stage")
    closure=local.get("function_closure")
    need(isinstance(closure,dict) and closure.get("schema")=="go2rust-archive-diagnostic-focused-two-owner-functions/v1" and
         closure.get("startup_authority") is False and closure.get("emission_authority") is False and len(closure.get("bodies") or [])==2 and
         len(closure.get("stock_calls") or [])==2 and len(closure.get("constants") or [])==1,"missing complete private two-owner structural receipt")
    source_rows=[receipt,receipt["child"]]
    def one_span(source,raw,within=None):
        whole=source["declaration_source"].encode()
        offset=0
        if within is not None:
            offset=whole.index(within)
            need(whole.count(within)==1,"ambiguous original checked outer source span")
            whole=within
        need(whole.count(raw)==1,"ambiguous original checked source operand span")
        start=source["go_start"]+offset+whole.index(raw)
        return (start,start+len(raw))
    def span(s):
        need(isinstance(s,dict),"missing physical span")
        if not s.get("known"):return None
        return (s.get("go_start"),s.get("go_end"))
    def byte_slice(t):return t in ("[]byte","[]uint8")
    def frame(k):
        body=closure["bodies"][k];source=source_rows[k]
        need(body.get("declaration")==focus["bodies"][k] and type(body.get("instance")) is int and body["instance"]>0 and
             type(body.get("symbol")) is int and body["symbol"]>0 and type(body.get("blocks")) is int and 0<body["blocks"]<=256,
             "different actual verified root/child frame identity")
        values=body.get("value_rows") or [];places=body.get("place_rows") or [];ops=body.get("instruction_rows") or []
        need(len(values)==body.get("values") and len(places)==body.get("places") and len(ops)==body.get("instructions") and
             0<len(values)<=8192 and 0<len(places)<=8192 and 0<len(ops)<=8192,"different complete physical row extents")
        byvalue={r["id"]:r for r in values};byplace={r["id"]:r for r in places}
        need(set(byvalue)==set(range(1,len(values)+1)) and set(byplace)==set(range(1,len(places)+1)),"different complete value/place ID census")
        entries={};producers={};hist={}
        def extent(row):
            s=span(row["span"])
            need(s is None or source["go_start"]<=s[0]<=s[1]<=source["go_end"],"out-of-body physical receipt span")
        for row in values+places:extent(row)
        for op in ops:
            extent(op);key=(op["block"],op["index"])
            need(1<=key[0]<=body["blocks"] and key[1]>=0 and key not in entries and set(op["inputs"])<=set(byvalue) and
                 set(op["places"])<=set(byplace),"invalid physical operation slot/operand census")
            entries[key]=op;hist[op["op"]]=hist.get(op["op"],0)+1
            for v in op["results"]:
                need(v in byvalue and v not in producers,"duplicate or missing actual SSA producer")
                producers[v]=op
        need(hist==body.get("operations") and set(producers)==set(byvalue),"different complete physical operation/value producer census")
        for bid in range(1,body["blocks"]+1):
            rowids=sorted(i for b,i in entries if b==bid)
            need(rowids==list(range(len(rowids))),"nonconsecutive operation indices")
        formals=body["formal_rows"]
        names=["dst","fileID","frameOffset"]
        types=[("[]byte","[]uint8"),("uint32",),("uint64",)]
        header=source["declaration_source"].encode().split(b"{",1)[0]
        need(len(formals)==3 and len({r["symbol"] for r in formals})==3,"different checked source formal roster")
        slots={}
        for i,(r,name,ty) in enumerate(zip(formals,names,types)):
            need(r["index"]==i and r["name"]==name and r["type"] in ty and r["symbol"]>0 and
                 span(r["span"])==one_span(source,name.encode(),header),"different exact checked formal object/source type")
            slots[name]=r["symbol"]
        termrows=(body.get("returns") or [])+(body.get("branches") or [])+(body.get("jumps") or [])
        termblocks=[r["block"] for r in termrows]
        need(len(set(termblocks))==len(termblocks) and all(1<=b<=body["blocks"] for b in termblocks) and
             1<=body.get("entry",0)<=body["blocks"],"different actual terminator partition")
        for r in termrows:
            extent(r);need(set(r.get("inputs",[]))<=set(byvalue),"different terminator input ID")
            need(all(1<=b<=body["blocks"] for b in r.get("targets",[])+([r["target"]] if "target" in r else [])),"different terminator target")
        def find(kind,raw,within=None):
            s=one_span(source,raw,within)
            return one([o for o in ops if o["op"]==kind and span(o["span"])==s],"different exact source operation extent")
        def slot_load(operand,symbol,raw,within):
            o=producers.get(operand)
            need(o is not None and o["op"]=="load" and o["results"]==[operand] and len(o["places"])==1 and
                 span(o["span"])==one_span(source,raw,within),"different exact checked source argument producer")
            p=byplace[o["places"][0]]
            need(p["kind"]=="symbol" and p.get("symbol")==symbol and not p.get("parent") and not p.get("base") and not p.get("index"),
                 "different exact formal/local load slot")
            return o
        def point(o):return o["block"],o["index"]
        def before(a,b):return a["block"]==b["block"] and a["index"]<b["index"]
        return dict(body=body,source=source,slots=slots,byvalue=byvalue,byplace=byplace,ops=ops,
                    producers=producers,find=find,slot_load=slot_load,point=point,before=before)
    root,child=frame(0),frame(1)
    need(root["body"]["instance"]!=child["body"]["instance"] and root["body"]["symbol"]!=child["body"]["symbol"],"different cross-owner function shell IDs")
    direct=closure["direct_call"];rsrc=SITES[0][4];call=root["find"]("call",rsrc)
    need(direct.get("target_instance")==child["body"]["instance"] and direct.get("target_symbol")==child["body"]["symbol"] and
         direct.get("dynamic") is False and not direct.get("callee") and
         (direct["block"],direct["index"])==root["point"](call) and
         direct["inputs"]==call["inputs"] and direct["result"] in call["results"] and call["results"]==[direct["result"]] and
         call.get("symbol")==child["body"]["symbol"] and call.get("instance")==child["body"]["instance"] and not call.get("callee") and
         len(call["inputs"])==3,"different exact private direct function call")
    for arg,name in zip(call["inputs"],("dst","fileID","frameOffset")):
        root["slot_load"](arg,root["slots"][name],name.encode(),rsrc)
    root_stores=[o for o in root["ops"] if o["op"]=="store" and o["inputs"]==[direct["result"]] and len(o["places"])==1 and
                 root["byplace"][o["places"][0]].get("symbol")==root["slots"]["dst"]]
    dst_store=one(root_stores,"different actual returned child descriptor store")
    append_src=SITES[1][4];app=root["find"]("append",append_src)
    need(len(app["inputs"])==2 and len(app["results"])==1 and app.get("spread") is True and root["before"](call,dst_store),
         "different actual returned descriptor variadic append")
    dst_load=root["slot_load"](app["inputs"][0],root["slots"]["dst"],b"dst",append_src)
    need(root["before"](dst_store,dst_load) and root["before"](dst_load,app),"different actual child-result-to-append descriptor chronology")
    const=closure["constants"][0];constant=root["producers"].get(app["inputs"][1])
    need(constant is not None and constant["op"]=="const" and constant.get("scalar_constant")=='"vptr-summary-v1"' and
         const.get("Owner")==ORIGINAL_ID and const.get("Name")=="valuePtrSummaryAADTag" and const.get("SHA256")==sha(CONST_BYTES) and
         (const.get("Start"),const.get("End"))==(CONST_START,CONST_END) and const.get("Value")=='"vptr-summary-v1"' and
         span(const.get("Use"))==span(constant["span"])==one_span(receipt,b"valuePtrSummaryAADTag",append_src) and
         root["before"](constant,app),"different exact checked immutable package tag append producer")
    ret=one(root["body"]["returns"],"different exact original root return")
    need(ret["inputs"]==app["results"] and not ret.get("use_result_slots"),"different exact final root descriptor return")
    # The checked original child computes its base from the actual
    # incoming descriptor; all later bounds and source slice views use
    # loads of that same lexical slot. The two mutable same-type views
    # cannot exchange their operands merely because both are []byte.
    original_child=receipt["child"]["declaration_source"].encode()
    length=child["find"]("len",b"len(dst)")
    need(len(length["inputs"])==1 and len(length["results"])==1,"different actual original base length")
    child["slot_load"](length["inputs"][0],child["slots"]["dst"],b"dst",b"len(dst)")
    base_store=one([o for o in child["ops"] if o["op"]=="store" and o["inputs"]==length["results"] and len(o["places"])==1],
                   "different actual original length-to-base store")
    base_place=child["byplace"][base_store["places"][0]]
    need(base_place.get("kind")=="symbol" and base_place.get("name")=="base" and base_place.get("symbol",0)>0,
         "different exact checked base local symbol")
    base_symbol=base_place["symbol"]
    def child_bound(value,expr,within,number):
        op=child["producers"].get(value)
        need(op is not None and op["op"]=="binary" and op.get("token")=="+" and len(op["inputs"])==2 and op["results"]==[value] and
             span(op["span"])==one_span(receipt["child"],expr,within),"different exact original byte view bound producer")
        offset=op["inputs"][1]
        extent=one_span(receipt["child"],expr,within)
        base=child["producers"].get(op["inputs"][0])
        need(base is not None and base["op"]=="load" and len(base["places"])==1 and
             span(base["span"])==(extent[0],extent[0]+4) and child["byplace"][base["places"][0]].get("symbol")==base_symbol,
             "different exact original bound base load slot")
        c=child["producers"].get(offset)
        # Contextual checked integer conversions may wrap the literal.
        if c is not None and c["op"]=="convert" and len(c["inputs"])==1:c=child["producers"].get(c["inputs"][0])
        need(c is not None and c["op"]=="const" and c.get("scalar_constant")==str(number),
             "different exact checked byte view bound constant")
    cap=child["find"]("cap",b"cap(dst)")
    guard_src=b"cap(dst) < base+16"
    guard=child["find"]("binary",guard_src)
    need(len(cap["inputs"])==1 and len(cap["results"])==1 and guard.get("token")=="<" and len(guard["inputs"])==2 and
         guard["inputs"][0]==cap["results"][0] and len(guard["results"])==1,"different actual original descriptor capacity guard")
    child["slot_load"](cap["inputs"][0],child["slots"]["dst"],b"dst",b"cap(dst)")
    child_bound(guard["inputs"][1],b"base+16",guard_src,16)
    branch=one(child["body"]["branches"],"different exact original growth branch")
    need(branch["inputs"]==guard["results"] and len(branch["targets"])==2 and branch["targets"][0]!=branch["targets"][1],
         "different exact checked growth branch condition")
    make_src=SITES[4][4];make=child["find"]("make",make_src)
    need(len(make["inputs"])==2 and len(make["results"])==1,"different actual original allocation descriptor")
    # 'base' occurs twice in make; use the exact first argument source
    # span independently from the high bound's lexical symbol.
    firstbase=one_span(receipt["child"],b"base,",make_src)
    p=child["producers"].get(make["inputs"][0])
    need(p is not None and p["op"]=="load" and len(p["places"])==1 and span(p["span"])==(firstbase[0],firstbase[0]+4) and
         child["byplace"][p["places"][0]].get("symbol")==base_symbol,"different exact allocation length/base slot")
    child_bound(make["inputs"][1],b"base+16",make_src,16)
    grown_store=one([o for o in child["ops"] if o["op"]=="store" and o["inputs"]==make["results"] and len(o["places"])==1],
                    "different original allocation-to-grown store")
    grown_place=child["byplace"][grown_store["places"][0]]
    need(grown_place.get("name")=="grown" and grown_place.get("symbol",0)>0,"different actual original grown descriptor slot")
    cp_src=SITES[5][4];cp=child["find"]("copy",cp_src)
    need(len(cp["inputs"])==2 and make["block"]==branch["targets"][0] and cp["block"]==make["block"],"different actual short-capacity copy path")
    child["slot_load"](cp["inputs"][0],grown_place["symbol"],b"grown",cp_src)
    child["slot_load"](cp["inputs"][1],child["slots"]["dst"],b"dst",cp_src)
    replace_src=b"dst = grown"
    replacement=one([o for o in child["ops"] if o["op"]=="store" and len(o["places"])==1 and len(o["inputs"])==1 and
                     child["byplace"][o["places"][0]].get("symbol")==child["slots"]["dst"] and
                     span(o["span"])==one_span(receipt["child"],replace_src)],
                    "different original growth-path descriptor replacement")
    grown_load=child["slot_load"](replacement["inputs"][0],grown_place["symbol"],b"grown",replace_src)
    need(child["before"](cp,grown_load) and child["before"](grown_load,replacement),
         "different original copy-before-descriptor-replacement chronology")
    reslice_src=b"dst[:base+16]";reslice=child["find"]("slice_view",reslice_src)
    need(len(reslice["inputs"])==2 and not reslice["places"] and reslice["bound_mask"]==2 and len(reslice["results"])==1,
         "different actual original child descriptor extension")
    child["slot_load"](reslice["inputs"][0],child["slots"]["dst"],b"dst",reslice_src)
    child_bound(reslice["inputs"][1],b"base+16",reslice_src,16)
    retained=one([o for o in child["ops"] if o["op"]=="store" and o["inputs"]==reslice["results"] and len(o["places"])==1 and
                  child["byplace"][o["places"][0]].get("symbol")==child["slots"]["dst"]],"different original reslice-to-dst store")
    need(child["before"](reslice,retained),"different original reslice chronology")
    jumps={r["block"]:r["target"] for r in child["body"]["jumps"]}
    def jump_only(start,target):
        seen=set()
        while start!=target:
            if start in seen or start not in jumps or any(o["block"]==start for o in child["ops"]):return False
            seen.add(start);start=jumps[start]
        return True
    need(replacement["block"]==make["block"] and replacement["block"] in jumps and
         jump_only(jumps[replacement["block"]],reslice["block"]) and jump_only(branch["targets"][1],reslice["block"]),
         "different exact original true-growth/false-no-growth common reslice path")
    byte_writes=[]
    for i,n in enumerate(b"vlog"):
        index_text=("dst[base+"+str(i)+"]").encode()
        assignment=index_text+b" = '"+bytes([n])+b"'"
        place=one([p for p in child["byplace"].values() if p.get("kind")=="index" and span(p["span"])==one_span(receipt["child"],index_text,assignment)],
                  "different actual original checked byte index place")
        child["slot_load"](place["base"],child["slots"]["dst"],b"dst",index_text)
        child_bound(place["index"],("base+"+str(i)).encode(),index_text,i)
        store=one([o for o in child["ops"] if o["op"]=="store" and o["places"]==[place["id"]] and len(o["inputs"])==1],
                  "different actual original byte index store")
        producer=child["producers"].get(store["inputs"][0])
        if producer is not None and producer["op"]=="convert" and len(producer["inputs"])==1:
            producer=child["producers"].get(producer["inputs"][0])
        need(producer is not None and producer["op"]=="const" and producer.get("scalar_constant")==str(n) and child["before"](retained,store),
             "different actual checked byte literal/index store producer")
        byte_writes.append(store)
    need(all(child["before"](a,b) for a,b in zip(byte_writes,byte_writes[1:])),"different actual byte effect order")
    def verify_stock(item,index,width,scalar_name,view_text):
        row=SITES[index];src=row[4];o=child["find"]("call",src)
        expected=one([edge["site"] for edge in focus["sites"] if edge["site"].get("owner")==CHILD_ID and edge["site"].get("go_start")==row[2]],"different exact stock source receipt")
        need(item["site"]==expected and item["frame"]==child["body"]["instance"] and item["width"]==width and item["little"] is True and
             (item["block"],item["index"])==child["point"](o) and item["inputs"]==o["inputs"] and len(o["inputs"])==2 and not o["results"] and
             o.get("callee")==item["callable"] and not o.get("symbol") and not o.get("instance"),"different exact private stock call receipt")
        view=child["find"]("slice_view",view_text,src)
        need(view["results"]==[o["inputs"][0]] and len(view["inputs"])==3 and not view["places"] and view["bound_mask"]==3,
             "different exact sampled byte descriptor stock operand")
        child["slot_load"](view["inputs"][0],child["slots"]["dst"],b"dst",view_text)
        low,high=(4,8) if width==4 else (8,16)
        child_bound(view["inputs"][1],("base+"+str(low)).encode(),view_text,low)
        child_bound(view["inputs"][2],("base+"+str(high)).encode(),view_text,high)
        need(child["before"](byte_writes[-1],view),"different actual byte writes before stock view")
        child["slot_load"](o["inputs"][1],child["slots"][scalar_name],scalar_name.encode(),src)
        method=child["producers"].get(item["callable"]);load=child["producers"].get(item["receiver_value"])
        need(method is not None and load is not None and method["op"]=="method_ref" and method["inputs"]==[item["receiver_value"]] and
             method.get("symbol")==item["symbol"] and method.get("instance")==item["instance"] and load["op"]=="load" and
             load["places"]==[item["receiver_place"]] and child["byplace"][item["receiver_place"]].get("symbol")==item["receiver_symbol"] and
             child["before"](load,method) and child["before"](method,o) and child["before"](view,o),
             "different exact canonical stock value/method producer")
        return {"width":width,"view":view["results"][0],"scalar":o["inputs"][1],"instance":item["instance"],"callable":item["callable"]}
    stock=[verify_stock(closure["stock_calls"][0],6,4,"fileID",b"dst[base+4:base+8]"),
           verify_stock(closure["stock_calls"][1],7,8,"frameOffset",b"dst[base+8:base+16]")]
    need(stock[0]["instance"]!=stock[1]["instance"] and stock[0]["view"]!=stock[1]["view"],"different stock method/view identity")
    child_return=one(child["body"]["returns"],"different exact original child return")
    need(len(child_return["inputs"])==1 and not child_return.get("use_result_slots"),"different actual child return descriptor")
    return_load=child["slot_load"](child_return["inputs"][0],child["slots"]["dst"],b"dst",b"return dst")
    last_call=child["find"]("call",SITES[7][4])
    need(child["before"](last_call,return_load) and child_return["block"]==return_load["block"],
         "different exact child final returned descriptor after stock effects")
    return {"schema":closure["schema"],"root_frame":{k:root["body"][k] for k in ("instance","symbol","blocks","instructions","values","places","operations")},
            "child_frame":{k:child["body"][k] for k in ("instance","symbol","blocks","instructions","values","places","operations")},
            "direct_call":direct,"stock_calls":stock,"constant":const,"startup_authority":False,"emission_authority":False}

def verified_focus(checked,receipt,selection):
    actual=checked.get("focused_source_calls")
    need(isinstance(actual,dict) and actual.get("local_body_requested") is True and actual.get("local_fragment_requested") is True and
         isinstance(actual.get("local_body"),dict),"missing explicit actual focused local body request")
    # Source census still gets its exact independent previously measured
    # validation: copy only the report-mode fields, never source rows.
    base=dict(checked,focused_source_calls=dict(actual,local_body_requested=False,local_fragment_requested=False,local_body=None))
    source=verified_source_focus_only(base,receipt,selection)
    local=dict(actual["local_body"]);local.pop("fragment",None)
    proof=verified_local_function_closure(local,actual,receipt)
    def must_refuse(candidate,reason):
        try:verified_local_function_closure(candidate,actual,receipt)
        except ProbeError as e:
            need(reason in str(e),"copied local receipt refused for an unrelated reason")
            return True
        raise ProbeError("copied invalid original local receipt accepted")
    swapped=copy.deepcopy(local)
    rr=swapped["function_closure"];direct=rr["direct_call"]
    direct["inputs"][0],direct["inputs"][1]=direct["inputs"][1],direct["inputs"][0]
    op=one([o for o in rr["bodies"][0]["instruction_rows"] if (o["block"],o["index"])==(direct["block"],direct["index"])],"missing actual copied root call")
    op["inputs"]=list(direct["inputs"])
    wrong_view=copy.deepcopy(local)
    c=wrong_view["function_closure"];first,second=c["stock_calls"]
    first["inputs"][0],second["inputs"][0]=second["inputs"][0],first["inputs"][0]
    for row in (first,second):
        op=one([o for o in c["bodies"][1]["instruction_rows"] if (o["block"],o["index"])==(row["block"],row["index"])],"missing actual copied stock call")
        op["inputs"]=list(row["inputs"])
    wrong_const=copy.deepcopy(local);wrong_const["function_closure"]["constants"][0]["Value"]='"another-tag"'
    wrong_return=copy.deepcopy(local);child=wrong_return["function_closure"]["bodies"][1]
    reslice=one([o for o in child["instruction_rows"] if o["op"]=="slice_view" and o["bound_mask"]==2],"missing actual copied descriptor extension")
    child["returns"][0]["inputs"]=list(reslice["results"])
    source.update(local_body_attempted=True,verified_local_function_closure=proof,
                  actual_receipt_controls={"direct_formal_swap":must_refuse(swapped,"different exact checked source argument producer"),
                    "same_type_stock_view_swap":must_refuse(wrong_view,"different exact sampled byte descriptor stock operand"),
                    "immutable_tag":must_refuse(wrong_const,"different exact checked immutable package tag append producer"),
                    "child_same_type_nonfinal_return":must_refuse(wrong_return,"different exact checked source argument producer")})
    return source


def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         admission.get("diagnostic_local_fragment") is True and admission.get("diagnostic_local_fragment_append_profile")==HEAP_MODE and not admission.get("diagnostic_fragment_only_stop") and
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
        if checked.get("diagnostic_roster_complete"):verify_prepared_local_parser_inventory(rows,selection)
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
        observed["focused_source_calls"] = verified_focus(checked, receipt,selection)
    return observed

def verified_two_owner_fragment(fragment,local,selection,stock_root,compiler_repo,out,source,receipt):
    need(isinstance(fragment,dict) and fragment.get("schema")=="go2rust-focused-private-two-owner-byte-fragment/v1" and
         fragment.get("startup_authority") is False and fragment.get("application_authority") is False and
         fragment.get("heap_profile")==HEAP_MODE and fragment.get("stock_source_sha256")==STOCK_SHA,
         "different exact private two-owner emitted-source authority or pinned stock receipt")
    heap_text=fragment.get("heap_receipt")
    need(isinstance(heap_text,str) and 0<len(heap_text.encode())<=16384 and sha(heap_text.encode())==fragment.get("heap_receipt_sha256") and
         json.loads(heap_text)=={"profile":HEAP_MODE,"oracle_go_flag":HEAP_FLAG,"go_source_sha256":HEAP_SHA},
         "different independently expected exact heap profile receipt")
    actual_stock={};actual_heap={}
    for role,rows,prefix,destination in (("stock",STOCK_SHA,stock_root/"src/encoding/binary",actual_stock),
                                         ("heap",HEAP_SHA,stock_root/"src",actual_heap)):
        for name,digest in rows.items():
            p=physical(prefix/name)
            need(p.stat().st_size<=8*1024*1024,f"oversized pinned {role} source")
            raw=p.read_bytes()
            need(len(raw)<=8*1024*1024 and sha(raw)==digest,f"different physical pinned {role} source")
            destination[name]=sha(raw)
    selected=one([r for r in selection["roster"] if r["import"]=="encoding/binary"],"missing actual selected stock package")
    expected=["binary.go","native_endian_little.go","varint.go"]
    need(selected.get("standard") is True and sorted(selected["go_files"])==sorted(expected) and
         fragment.get("stock_selected_go_files")==selected["go_files"] and sorted(fragment.get("stock_compiled_go_files") or [])==sorted(expected),
         "different independent selected/compiled pinned stock source roster")
    closure=local["function_closure"]
    need(fragment.get("stock_calls")==closure["stock_calls"] and len(fragment["stock_calls"])==2 and
         all(row["little"] is True for row in fragment["stock_calls"]) and [row["width"] for row in fragment["stock_calls"]]==[4,8],
         "different exact actual original stock two-method physical receipt")
    # Independently bind the compiler's new generic source-operand rows
    # to the already verified original physical calls and exact source
    # argument locations; this does not replace the prior SSA checks.
    args=closure.get("argument_sources") or []
    call_rows=[closure["direct_call"],*closure["stock_calls"]]
    expected_args=[(0,[b"dst",b"fileID",b"frameOffset"]),(6,[b"dst[base+4:base+8]",b"fileID"]),(7,[b"dst[base+8:base+16]",b"frameOffset"])]
    need(len(args)==len(call_rows)==3,"missing exact actual generic argument-source receipt roster")
    for i,(arg,call_row,(site_index,raw_args)) in enumerate(zip(args,call_rows,expected_args)):
        site=SITES[site_index]
        body=site[4];frame=closure["bodies"][0 if i==0 else 1]["instance"]
        spans=[]
        for raw in raw_args:
            need(body.count(raw)==1,"ambiguous original checked call argument")
            start=site[2]+body.index(raw);spans.append({"known":True,"go_start":start,"go_end":start+len(raw)})
        need(arg=={"frame":frame,"block":call_row["block"],"index":call_row["index"],"values":call_row["inputs"],"sources":spans},
             "different exact new generic original argument-source receipt")
    bodies=fragment.get("bodies") or []
    need(len(bodies)==2 and len(closure["bodies"])==2,"missing actual two-owner emitted body roster")
    abi="crate::go_memory::Slice<u8>"
    expected_rust_types=[abi,"u32","u64"]
    go_types=[("[]byte","[]uint8"),("uint32",),("uint64",)]
    expected_go_names=["dst","fileID","frameOffset"]
    def validate_abi(candidate,symbol):
        if not isinstance(candidate,str) or not candidate:return False
        signature=re.fullmatch(r"pub fn "+re.escape(symbol)+r"\(([^\n]*)\) -> "+re.escape(abi)+r" \{",candidate.splitlines()[0])
        if signature is None:return False
        params=signature.group(1).split(", ")
        return len(params)==3 and all(re.fullmatch(r"mut [A-Za-z_][A-Za-z0-9_]*: "+re.escape(t),p) for p,t in zip(params,expected_rust_types))
    rust_rows=[]
    for i,row in enumerate(bodies):
        checked=closure["bodies"][i];decl=checked["declaration"]
        symbol="s_"+str(checked["symbol"])+"_g_"+decl["function"]
        module=("ir_pkg_2_g_valuelog","ir_pkg_1_g_crypto")[i]
        raw=row.get("rust_fragment")
        need(row.get("declaration")==decl and row.get("package_module")==module and row.get("rust_symbol")==symbol and
             isinstance(raw,str) and 0<len(raw.encode())<=128*1024 and sha(raw.encode())==row.get("rust_sha256") and validate_abi(raw,symbol),
             "different exact emitted original owner/function signature or source text")
        params=row.get("params") or []
        need(len(params)==3 and all(a.get("go_name")==name and a.get("go_type") in gt and a.get("rust_type")==rt
                                  for a,name,gt,rt in zip(params,expected_go_names,go_types,expected_rust_types)) and
             (row.get("result") or {}).get("go_name")=="" and (row.get("result") or {}).get("go_type") in go_types[0] and
             (row.get("result") or {}).get("rust_type")==abi,"different independent exact emitted checked function ABI")
        rust_rows.append({"module":module,"symbol":symbol,"raw":raw,"sha256":sha(raw.encode())})
    root,child=rust_rows
    types=fragment.get("rust_types");records=fragment.get("records") or []
    need(isinstance(types,str) and 0<len(types.encode())<=32768 and sha(types.encode())==fragment.get("rust_types_sha256") and len(records)==1,
         "different actual canonical stock record module extent")
    record=records[0];record_name=record.get("rust_name")
    need(isinstance(record_name,str) and re.fullmatch(r"Record_[0-9]+",record_name) and record.get("go_owner")=="encoding/binary" and
         record.get("go_type")=="encoding/binary.littleEndian","different exact actual nominal little-endian record identity")
    expected_types="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record_name+" {\n}\n"
    need(types==expected_types and record.get("rust_sha256")==sha(expected_types.encode()),
         "different independently expected complete nominal empty record")
    target="crate::"+child["module"]+"::"+child["symbol"]+"("
    cls=one(re.findall(rb"var SizeClassToSize = [^{]+\{([0-9, ]+)\}",physical(stock_root/"src/internal/runtime/gc/sizeclasses.go").read_bytes()),
            "different independently pinned actual heap size class source")
    def validate_root(raw):
        tables=re.findall(r"qualified_heap_capacity\(old, new_len, 1, false, &\[([0-9, ]+)\]\)",raw)
        return raw.count(target)==1 and raw.count(".append_values(")==1 and raw.count("crate::go_memory::qualified_heap_capacity")==1 and len(tables)==1 and tables[0].encode()==cls
    def validate_child(raw):
        return (raw.count(".to_le_bytes()")==2 and ".to_be_bytes()" not in raw and ".get(3)" in raw and ".get(7)" in raw and
                raw.count("args.0.set(i as i64, byte)")==2 and "crate::go_memory_types::"+record_name in raw and "qualified_heap_capacity" not in raw)
    need(validate_root(root["raw"]) and validate_child(child["raw"]),
         "different exact existing live cross-owner byte/string append or stock method renderer text")
    root_modules=set(re.findall(r"crate::([a-zA-Z_][a-zA-Z0-9_]*)::",root["raw"]))
    child_modules=set(re.findall(r"crate::([a-zA-Z_][a-zA-Z0-9_]*)::",child["raw"]))
    runtime_modules={"go_memory","go_memory_types","go_callable","typed_ir_runtime"}
    need({"go_memory",child["module"]}<=root_modules<=runtime_modules|{child["module"]} and
         {"go_memory","go_memory_types","go_callable"}<=child_modules<=runtime_modules,
         "different exact ordinary per-package emitted module dependency census")
    paths={"go_memory.rs":"internal/compiler/runtime/go_memory.rs","go_callable.rs":"internal/compiler/runtime/typed_ir_callable.rs"}
    expected_assets=set(paths)
    if "typed_ir_runtime" in root_modules|child_modules:expected_assets.add("typed_ir_runtime.rs")
    assets=fragment.get("runtime_assets")
    need(isinstance(assets,list) and len(assets)==len(expected_assets) and {x.get("path") for x in assets}==expected_assets,
         "different exact actual emitted runtime asset roster")
    asset_bytes={}
    for row in assets:
        name=row["path"];path=paths.get(name,"internal/compiler/typed_ir_rust.go")
        p=physical(compiler_repo/path)
        need(p.stat().st_size<=1024*1024,"oversized compiler runtime source")
        raw=p.read_bytes()
        need(len(raw)<=1024*1024 and git(compiler_repo,"cat-file","blob","HEAD:"+path)==raw,
             "different exact compiler runtime asset source")
        if name=="typed_ir_runtime.rs":
            raw=one(re.findall(rb"const typedIRRustRuntime = "+b"\x60"+rb"([^\x60]*)"+b"\x60",raw),"different actual compiler typed runtime literal")
        need(len(raw)<=128*1024 and sha(raw)==row.get("sha256"),"different exact compiler-emitted runtime custody")
        asset_bytes[name]=raw
    # Independent copied source-text controls; signatures and source
    # marker checks are not a Rust compile or runtime semantics claim.
    changed=root["raw"].replace(": u32",": u64",1)
    wrong_target=root["raw"].replace(target,"crate::"+child["module"]+"::different_checked_target(",1)
    wrong_endian=child["raw"].replace(".to_le_bytes()",".to_be_bytes()",1)
    wrong_table=root["raw"].replace(cls.decode(),("1"+cls.decode()[1:]),1)
    wrong_type=types.replace(" {\n}"," {\n    pub counterfeit: u8,\n}",1)
    need(changed!=root["raw"] and not validate_abi(changed,root["symbol"]) and
         wrong_target!=root["raw"] and not validate_root(wrong_target) and
         wrong_endian!=child["raw"] and not validate_child(wrong_endian) and
         wrong_table!=root["raw"] and not validate_root(wrong_table) and
         wrong_type!=types and wrong_type!=expected_types,
         "different independent emitted signature/target/stock/heap/record negative controls")
    original_sources={}
    for name,decl in (("original-root-declaration.go",receipt),("original-child-declaration.go",receipt["child"])):
        raw=physical(source/decl["go_file"]).read_bytes()
        need(git(source,"cat-file","blob",PIN+":"+decl["go_file"])==raw and git_blob(raw)==decl["go_blob"] and sha(raw)==decl["go_sha256"] and
             raw[decl["go_start"]:decl["go_end"]]==decl["declaration_source"].encode(),
             "different exact original selected source declaration custody")
        original_sources[name]=decl["declaration_source"].encode()
    files={"root.rs":root["raw"].encode(),"child.rs":child["raw"].encode(),"go_memory_types.rs":types.encode(),
           "heap-profile.json":heap_text.encode(),"fragment.json":(json.dumps(fragment,indent=2,sort_keys=True)+"\n").encode(),
           "original-package-constant.go":CONST_BYTES,**original_sources,**asset_bytes}
    # This extra artifact manifest is only a public source-byte bundle,
    # not a replacement compiler receipt or a raw Actions ZIP. The
    # exact fragment.json remains unchanged. Reconstruct the generated
    # functions/type/heap text and raw runtime assets without duplicating
    # the generated Rust in the durable log.
    public_manifest={"schema":"rg-public-two-owner-byte-source-manifest/v1","startup_authority":False,"application_authority":False,
                     "fragment_receipt":files["fragment.json"].decode("utf-8"),
                     "runtime_sources":[{"path":name,"sha256":sha(raw),"source":raw.decode("utf-8")}
                                        for name,raw in sorted(asset_bytes.items())]}
    public_raw=(json.dumps(public_manifest,indent=2,sort_keys=True)+"\n").encode()
    need(0<len(public_raw)<=1<<20,"oversized public generated source manifest")
    files["public-source-bundle.json"]=public_raw
    stage=out/"fragment-private.tmp";published=out/"fragment"
    need(not stage.exists() and not published.exists(),"different fresh fragment source staging")
    stage.mkdir(mode=0o700)
    for name,raw in files.items():
        need(Path(name).name==name and len(raw)<=1024*1024,"different bounded fragment artifact leaf")
        with (stage/name).open("xb") as handle:handle.write(raw)
    need({p.name for p in stage.iterdir()}==set(files) and all(physical(stage/name).read_bytes()==raw for name,raw in files.items()),
         "different exact staged verified fragment source roster")
    stage.rename(published)
    return {"root":{"rust_symbol":root["symbol"],"package_module":root["module"],"rust_sha256":root["sha256"]},
            "child":{"rust_symbol":child["symbol"],"package_module":child["module"],"rust_sha256":child["sha256"]},
            "rust_types_sha256":sha(types.encode()),"stock_record":record_name,"heap_profile":HEAP_MODE,
            "heap_receipt_sha256":sha(heap_text.encode()),"stock_source_sha256":actual_stock,"heap_source_sha256":actual_heap,
            "artifact_files":{name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in files.items()},
            "abi_controls":{"formal_width":True,"cross_owner_target":True,"stock_direction":True,"heap_table":True,"empty_nominal_record":True},
            "startup_authority":False,"application_authority":False}

def verified_compiler_refusal(diagnostics,reject,selection,receipt,report,stock_root,compiler_repo,out,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest
    report["compiler_stage"]=typed.get("stage")
    need(typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and
         typed.get("scope")=="selected" and typed.get("normal_failure")==reject and typed.get("stage")=="source" and
         typed.get("graph_state")=="not_built" and typed.get("functions")==[] and typed.get("override_candidates")==[] and not typed.get("emission") and
         reject.get("code")=="typed-ir-source" and typed.get("archived_source_input") is None and
         isinstance(typed.get("archive_source_admission"),dict),"nonqualifying source refusal stage")
    raw_focus=(typed["archive_source_admission"].get("diagnostic_checked_source") or {}).get("focused_source_calls") or {}
    raw_local=raw_focus.get("local_body") or {}
    report["observed_private_local_state"]={"status":raw_local.get("status"),"failure":bounded_summary_text(raw_local.get("failure",""))}
    fragment_raw=raw_local.get("fragment") or {}
    report["observed_private_fragment_state"]={"status":bounded_summary_text(fragment_raw.get("status"),128),"failure":bounded_summary_text(fragment_raw.get("failure",""))}
    report["archive_admission"]=verified_admission_counts(typed["archive_source_admission"],selection,receipt,reject)
    admission=report["archive_admission"]
    need(admission.get("preflight_refused") is True and admission.get("diagnostic_roster_complete") is True and
         admission.get("focused_source_calls",{}).get("complete") is True and
         admission.get("typecheck_started") is False and admission["focused_source_calls"].get("local_body_attempted") is True and
         isinstance(admission["focused_source_calls"].get("verified_local_function_closure"),dict),"different complete source/local IR proof stage")
    need(fragment_raw.get("status")=="fragment_rendered" and not fragment_raw.get("failure") and isinstance(fragment_raw.get("function_closure_receipt"),dict) and
         not any(fragment_raw.get(k) for k in ("receipt","method_receipt","search_method_receipt","endian_append_receipt","closure_receipt")),
         "different exact actual private fragment observation")
    report["generated_original"]=verified_two_owner_fragment(fragment_raw["function_closure_receipt"],raw_local,selection,stock_root,compiler_repo,out,source,receipt)
    return "original_two_owner_byte_functions_fragment_rendered_no_execution"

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
    receipt={"id":ORIGINAL_ID,"go_file":ORIGINAL,"go_start":DECL_START,"go_end":DECL_END,"go_sha256":"root-file",
             "declaration_sha256":"root-decl","body_sha256":"root-body","go_mod_sha256":"m","go_sum_sha256":"s",
             "child":{"id":CHILD_ID,"go_file":CHILD,"go_start":CHILD_START,"go_end":CHILD_END,"go_sha256":"child-file",
                      "declaration_sha256":"child-decl","body_sha256":"child-body"}}
    selected={"external_pins":[],"local_source_pins":{ORIGINAL:"root-file",CHILD:"child-file"}}
    pin={"GoModSHA":"m","GoSumSHA":"s","Modules":[],"LocalSourceSHA":selected["local_source_pins"]}
    verify_external_pins(pin,selected,receipt,diagnostic=True)
    def must_refuse(fn):
        try:fn()
        except ProbeError:return True
        raise ProbeError("invalid synthetic two-body source receipt accepted")
    def decl(r):
        return {**{k:r[k] for k in ("id","go_file","go_start","go_end","go_sha256","declaration_sha256","body_sha256")},
                "status":"source_checked_unprobed","role":"function","generic":False,"go_signature":"func([]byte, uint32, uint64) []byte"}
    root,child=decl(receipt),decl(receipt["child"])
    packages=[{"package":OWNER,"status":"source_typechecked","declarations":[root]},
              {"package":CHILD_OWNER,"status":"source_typechecked","declarations":[child]}]
    sites=[]
    for owner,path,start,end,raw,package,name,kind,target,boundary in SITES:
        site={"owner":owner,"kind":kind,"invocation":"call","target_package":package,"target_name":name,
              "target":target,"go_file":path,"go_start":start,"go_end":end,
              "go_sha256":selected["local_source_pins"][path],"call_sha256":sha(raw)}
        if kind=="opaque_callable":site.update(receiver="encoding/binary.littleEndian",selection=[{"PutUint32":4,"PutUint64":7}[name]],selection_indirect=False)
        sites.append({"boundary":boundary,"site":site})
    focus={"schema":"go2rust-archive-diagnostic-focused-source-calls/v1","root":ORIGINAL_ID,"complete_direct_static_census":True,
           "status":"complete_static_census","bodies":[root,child],"sites":sites,"indexed_owners":2,"indexed_declarations":2,"visited_nodes":30}
    checked={"packages":packages,"focused_source_calls":focus}
    need(verified_source_focus_only(checked,receipt,selected)["complete"],"valid synthetic exact two-body source control rejected")
    wrong=copy.deepcopy(checked);wrong["focused_source_calls"]["sites"][0]["site"]["target"]=ORIGINAL_ID
    wrong_child=copy.deepcopy(checked);wrong_child["focused_source_calls"]["bodies"][1]=dict(wrong_child["focused_source_calls"]["bodies"][1],go_signature="different")
    wrong_stock=copy.deepcopy(checked);wrong_stock["focused_source_calls"]["sites"][7]["site"]["selection_indirect"]=True
    wrong_ordinal=copy.deepcopy(checked);wrong_ordinal["focused_source_calls"]["sites"][7]["site"]["selection"]=[4]
    wrong_local=copy.deepcopy(checked);wrong_local["focused_source_calls"]["local_body_requested"]=True
    wrong_pin=copy.deepcopy(selected);wrong_pin["local_source_pins"][CHILD]="foreign"
    return {"local_pin":must_refuse(lambda:verify_external_pins(dict(pin,LocalSourceSHA={ORIGINAL:"other"}),selected,receipt,diagnostic=True)),
            "exact_cross_package_target":must_refuse(lambda:verified_source_focus_only(wrong,receipt,selected)),
            "exact_child_full_checked_row":must_refuse(lambda:verified_source_focus_only(wrong_child,receipt,selected)),
            "direct_stock_selection":must_refuse(lambda:verified_source_focus_only(wrong_stock,receipt,selected)),
            "exact_stock_method_ordinal":must_refuse(lambda:verified_source_focus_only(wrong_ordinal,receipt,selected)),
            "no_local_body_authority":must_refuse(lambda:verified_source_focus_only(wrong_local,receipt,selected)),
            "exact_child_selected_parser_pin":must_refuse(lambda:verified_source_focus_only(checked,receipt,wrong_pin))}

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    compiler_repo=physical(Path(__file__).resolve(strict=True).parents[2],directory=True)
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-valuelog-summary-aad-two-owner-fragment/v1",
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-summary-aad-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-summary-aad-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--archive-admission-local-fragment", "--archive-admission-local-fragment-append-profile", HEAP_MODE, "--rust-source-map"], source, env, 1200)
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
            report["outcome"] = verified_compiler_refusal(diagnostics,reject,report["selection"],receipt,report,stock_root,compiler_repo,out,source)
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
                          "observed_private_local_state": report.get("observed_private_local_state"),
                          "observed_private_fragment_state": report.get("observed_private_fragment_state"),
                          "generated_original":report.get("generated_original"),
                          "diagnostics_bytes": report.get("diagnostics_bytes"),
                          "diagnostics_max_bytes": report.get("diagnostics_max_bytes"),
                          "diagnostics_sha256": report.get("diagnostics_sha256"),
                          "archive_admission": admission_summary or None,
                          "ordinary_project_emitted": False,
                          "local_ir_attempted": report.get("compiler") is not None,
                          "located_original_emission": report.get("generated_original") is not None,
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


def export_retained_public_source_bundle(output):
    # Exact existing chunk protocol, invoked only after the successful
    # proof artifact upload. Export verified generated public bytes,
    # never cache, credentials, checkout, application, or raw ZIP.
    output=physical(Path(output),directory=True)
    result_path=physical(output/"RESULT.json")
    need(result_path.stat().st_size<=8<<20,"oversized validated source result")
    result=json.loads(result_path.read_bytes())
    need(result.get("outcome")=="original_two_owner_byte_functions_fragment_rendered_no_execution" and
         result.get("native_original_executed") is False and result.get("rust_application_built_or_executed") is False,
         "source bundle export requires actual successful source-only proof")
    summary=result.get("generated_original") or {}
    need(summary.get("startup_authority") is False and summary.get("application_authority") is False,
         "different validated source-only public fragment authority")
    expected=summary.get("artifact_files")
    required={"root.rs","child.rs","go_memory_types.rs","heap-profile.json","fragment.json",
              "go_memory.rs","go_callable.rs","public-source-bundle.json"}
    originals={"original-root-declaration.go","original-child-declaration.go","original-package-constant.go"}
    allowed=required|originals|{"typed_ir_runtime.rs"}
    need(isinstance(expected,dict) and required|originals<=set(expected)<=allowed and all(
        isinstance(row,dict) and set(row)=={"bytes","sha256"} and type(row["bytes"]) is int and
        isinstance(row["sha256"],str) and re.fullmatch(r"[0-9a-f]{64}",row["sha256"])
        for row in expected.values()),"different bounded verified public asset roster")
    proof=physical(output/"fragment",directory=True)
    need({p.name for p in proof.iterdir()}==set(expected),"different exact validated artifact source roster")
    raw_files={};total=0
    for name in sorted(expected):
        path=physical(proof/name);size=path.stat().st_size
        limit=(1<<20) if name in ("public-source-bundle.json","fragment.json") else (512<<10)
        need(0<size<=limit and total+size<=2<<20 and size==expected[name]["bytes"],"bounded verified public source asset size")
        raw=path.read_bytes();total+=size
        need(len(raw)==size and sha(raw)==expected[name]["sha256"],"different exact validated public source asset digest")
        raw_files[name]=raw
    manifest=raw_files["public-source-bundle.json"]
    m=json.loads(manifest)
    need(m.get("schema")=="rg-public-two-owner-byte-source-manifest/v1" and m.get("startup_authority") is False and
         m.get("application_authority") is False and m["fragment_receipt"].encode()==raw_files["fragment.json"],
         "different exact public manifest/fragment receipt bytes")
    receipt=json.loads(raw_files["fragment.json"])
    need(receipt.get("startup_authority") is False and receipt.get("application_authority") is False and len(receipt.get("bodies") or [])==2 and
         receipt["bodies"][0]["rust_fragment"].encode()==raw_files["root.rs"] and receipt["bodies"][1]["rust_fragment"].encode()==raw_files["child.rs"] and
         receipt["bodies"][0]["rust_sha256"]==sha(raw_files["root.rs"]) and receipt["bodies"][1]["rust_sha256"]==sha(raw_files["child.rs"]) and
         receipt["rust_types"].encode()==raw_files["go_memory_types.rs"] and receipt["rust_types_sha256"]==sha(raw_files["go_memory_types.rs"]) and
         receipt["heap_receipt"].encode()==raw_files["heap-profile.json"] and receipt["heap_receipt_sha256"]==sha(raw_files["heap-profile.json"]),
         "different complete reconstructed public generated source/heap bytes")
    runtime={}
    for item in m["runtime_sources"]:
        name=item["path"];raw=item["source"].encode()
        need(name not in runtime and name in raw_files and sha(raw)==item["sha256"] and raw_files[name]==raw,
             "different exact public reconstructed runtime source")
        runtime[name]=raw
    generated=set(raw_files)-originals
    rows=receipt["runtime_assets"]
    need(len(rows)==len(runtime) and {r["path"]:r["sha256"] for r in rows}=={name:sha(raw) for name,raw in runtime.items()} and
         set(runtime)==generated-{"root.rs","child.rs","go_memory_types.rs","heap-profile.json","fragment.json","public-source-bundle.json"},
         "incomplete public runtime source reconstruction")
    # The original public declarations have separate Git source pins
    # and remain in the artifact, not duplicated in this generated-byte
    # log. All logged source files reconstruct exactly from this manifest.
    raw_files={name:raw_files[name] for name in sorted(generated)}
    chunk_bytes=3072
    header={"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64","manifest_bytes":len(manifest),
            "manifest_sha256":sha(manifest),"chunk_bytes":chunk_bytes,"chunks":(len(manifest)+chunk_bytes-1)//chunk_bytes,
            "files":{name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in raw_files.items()}}
    print(json.dumps({"retained_public_source_bundle":header},sort_keys=True),flush=True)
    for offset in range(0,len(manifest),chunk_bytes):
        raw=manifest[offset:offset+chunk_bytes]
        print(json.dumps({"retained_public_source_chunk":{"offset":offset,"bytes":len(raw),"sha256":sha(raw),
                          "base64":base64.b64encode(raw).decode("ascii")}},sort_keys=True),flush=True)

if __name__ == "__main__":
    if len(sys.argv)==3 and sys.argv[1]=="--export-retained-public-source-bundle":
        export_retained_public_source_bundle(sys.argv[2])
        sys.exit(0)
    sys.exit(main())
