#!/usr/bin/env python3
"""Fresh pinned original decoder ordinary verified private CFG observation with explicit unexpanded source cuts; no emission."""
import argparse
import copy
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
ORIGINAL = "internal/valuelog/vptr_summary.go"
ORIGINAL_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
DECL_START, DECL_END = 8318, 11410
DECL_SHA = "2b2ba5d4387d901d728f51c73a145cba18739077777694d936e1bf12fce57422"
BODY_SHA = "71889aae4fa85246e7d695065ebfdaee255ea101ca5dfc7fbdb624bcf1e32b19"
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
ORIGINAL_ID = "go.func/v1:treedb.dev/internal/valuelog#decodeLeafValuePtrSummary"
ORIGINAL_SIGNATURE = "func(k uint8, plain []byte, dst *treedb.dev/internal/valuelog.LeafFrameValuePtrSummary) error"
OWNER = "treedb.dev/internal/valuelog"
COMMAND = "cmd/rg-valuelog-summary-decode-root-cut-probe/main.go"
COMMAND_BYTES = b"""package main

import "treedb.dev/internal/valuelog"

func main() {
    var dst valuelog.LeafFrameValuePtrSummary
    _ = valuelog.RGValuePtrSummaryDecodeRootCutProbe(1, nil, &dst)
}
"""
WRAPPER = "internal/valuelog/rg_value_ptr_summary_decode_root_cut_probe.go"
WRAPPER_BYTES = b"""package valuelog

func RGValuePtrSummaryDecodeRootCutProbe(k uint8, plain []byte, dst *LeafFrameValuePtrSummary) error {
    return decodeLeafValuePtrSummary(k, plain, dst)
}
"""
ADDITIONS = {COMMAND: COMMAND_BYTES, WRAPPER: WRAPPER_BYTES}
STATUS = b"?? "+COMMAND.encode()+b"\n?? "+WRAPPER.encode()+b"\n"
SITES = [
    (8437, 8476, b"errors.New(\"valuelog: nil summary dst\")"),
    (8484, 8494, b"len(plain)"),
    (8583, 8593, b"len(plain)"),
    (8631, 8674, b"binary.LittleEndian.Uint32(plain[bodyLen:])"),
    (8679, 8708, b"crc.Checksum(plain[:bodyLen])"),
    (8824, 8837, b"int(plain[1])"),
    (8856, 8899, b"int(binary.LittleEndian.Uint16(plain[2:4]))"),
    (8860, 8898, b"binary.LittleEndian.Uint16(plain[2:4])"),
    (8936, 8942, b"int(k)"),
    (9085, 9096, b"dst.Reset()"),
    (9112, 9136, b"cap(dst.DistinctFileIDs)"),
    (9179, 9208, b"make([]uint32, distinctCount)"),
    (9351, 9397, b"binary.LittleEndian.Uint32(plain[off : off+4])"),
    (9404, 9429, b"page.IsValueLogFileID(id)"),
    (9466, 9477, b"dst.Reset()"),
    (9570, 9586, b"cap(dst.Entries)"),
    (9618, 9660, b"make([]LeafFrameValuePtrEntry, entryCount)"),
    (9998, 10009, b"dst.Reset()"),
    (10044, 10063, b"int(plain[scanOff])"),
    (10073, 10134, b"int(binary.LittleEndian.Uint16(plain[scanOff+1 : scanOff+3]))"),
    (10077, 10133, b"binary.LittleEndian.Uint16(plain[scanOff+1 : scanOff+3])"),
    (10165, 10171, b"int(k)"),
    (10189, 10200, b"dst.Reset()"),
    (10365, 10376, b"dst.Reset()"),
    (10476, 10487, b"dst.Reset()"),
    (10516, 10533, b"cap(dst.ptrArena)"),
    (10565, 10597, b"make([]page.ValuePtr, totalPtrs)"),
    (10732, 10785, b"int(binary.LittleEndian.Uint16(plain[off+1 : off+3]))"),
    (10736, 10784, b"binary.LittleEndian.Uint16(plain[off+1 : off+3])"),
    (10925, 10976, b"int(binary.LittleEndian.Uint16(plain[off : off+2]))"),
    (10929, 10975, b"binary.LittleEndian.Uint16(plain[off : off+2])"),
    (11014, 11025, b"dst.Reset()"),
    (11135, 11184, b"binary.LittleEndian.Uint64(plain[off+2 : off+10])"),
    (11198, 11248, b"binary.LittleEndian.Uint32(plain[off+10 : off+14])"),
]
CUTS = {
  "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset": {
    "go_file": "internal/valuelog/vptr_summary.go",
    "go_file_blob": "0b2720966b72bc39300b9f573d246348a455c1a4",
    "go_sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
    "go_start": 1399,
    "go_end": 1580,
    "declaration_sha256": "6c0fe8ae001aa7be28ef85024e7f71f9caf6020a52b5c56d6e3cff7c209c98ef",
    "body_sha256": "83b9d3d72440dfb7912828b0b13cf950ca0de49c425e7f117f8fb0639cb420cf",
    "go_signature": "func()",
    "role": "method"
  },
  "go.func/v1:treedb.dev/internal/crc#Checksum": {
    "go_file": "internal/crc/crc.go",
    "go_file_blob": "4f8d062a4b6744524306d250d1af62c15fe0eae6",
    "go_sha256": "77d1807753b55aaa2cee24f77d68b2a04b8763908762c03aea3e3ea80bfde8e2",
    "go_start": 1580,
    "go_end": 1768,
    "declaration_sha256": "4595eb669c87f3478089865b44ded461c8b8dee52e92c9b2fcae970ab0cac899",
    "body_sha256": "253bb65f3f9885bca53a7144756dc76ed97ad88a388966ef8aa21d991c4f34ad",
    "go_signature": "func(data []byte) uint32",
    "role": "function"
  },
  "go.func/v1:treedb.dev/engine/page#IsValueLogFileID": {
    "go_file": "engine/page/value_log.go",
    "go_file_blob": "ab4b274c28c386ede931f045b0a6dafb9d8bd70c",
    "go_sha256": "5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03",
    "go_start": 139,
    "go_end": 215,
    "declaration_sha256": "4d241aea81b5f6e05e86dc8e2f6d38a92f3ed825d4f15bc96600ccfbddccb242",
    "body_sha256": "f12643e3f2168f31079a69f41168d423701e58fea08e2147c36299b462388059",
    "go_signature": "func(id uint32) bool",
    "role": "function"
  }
}
COMPILER_PARENT = "b8de56b29b49f46d4ca1b38e1ed422d2e383745e"
STOCK_SOURCE_PINS={"errors/errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
                   "encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df"}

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
    decl=data[DECL_START:DECL_END]
    need(sha(decl)==DECL_SHA and sha(decl[decl.index(b"{"):])==BODY_SHA and git_blob(decl)=="f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5",
         "different exact pinned original decoder declaration/body")
    need(all(data[start:end]==body for start,end,body in SITES),"different exact original call bytes")
    for ident,cut in CUTS.items():
        raw=physical(source/cut["go_file"]).read_bytes();start,end=cut["go_start"],cut["go_end"];body=raw[start:end]
        need(git_blob(raw)==cut["go_file_blob"] and sha(raw)==cut["go_sha256"] and sha(body)==cut["declaration_sha256"] and
             sha(body[body.index(b"{"):])==cut["body_sha256"],"different independently pinned original direct cut source: "+ident)
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    return {"commit":PIN,"tree":TREE,"go_file":ORIGINAL,"go_blob":ORIGINAL_BLOB,"go_sha256":sha(data),
            "go_start":DECL_START,"go_end":DECL_END,"declaration_sha256":sha(data[DECL_START:DECL_END]),
            "body_sha256":BODY_SHA,"physical_direct_cut_sources":CUTS,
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
    entry = by.get("treedb.dev/cmd/rg-valuelog-summary-decode-root-cut-probe")
    need(native is not None and entry is not None, "missing actual original/selector package")
    for row, directory in ((native, "internal/valuelog"), (entry, "cmd/rg-valuelog-summary-decode-root-cut-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    valuelog_go_files = native.get("GoFiles") or []
    need("vptr_summary.go" in valuelog_go_files and Path(WRAPPER).name in valuelog_go_files and valuelog_go_files==sorted(valuelog_go_files),
         "actual original declaration and exact wrapper not selected in checked file order")
    for owner,file in (("treedb.dev/engine/page","value_log.go"),("treedb.dev/internal/crc","crc.go")):
        row=by.get(owner)
        need(row is not None and file in row.get("GoFiles",[]) and row["GoFiles"]==sorted(row["GoFiles"]),
             "different exact original direct cut selected owner/file order")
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
    for stock,file in (("errors","errors.go"),("encoding/binary","binary.go")):
        row=by.get(stock)
        need(row is not None and row.get("Standard") is True and file in row.get("GoFiles",[]),"missing actual selected canonical stock source owner/file")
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
    need(verify_local_parser_inventory(rows,selection),"different actual complete local parser receipts")
    return rows

def checked_original_declaration(rows, receipt):
    owner=next((row for row in rows if row.get("package")==OWNER),None)
    if owner is None or owner.get("status")!="source_typechecked":
        return None
    matches=[row for row in owner.get("declarations",[]) if row.get("id")==ORIGINAL_ID]
    need(len(matches)==1,"source-typechecked owner lacks unique exact original summary decoder")
    row=matches[0]
    need(row.get("go_file")==ORIGINAL and row.get("go_start")==DECL_START and row.get("go_end")==DECL_END and
         row.get("go_sha256")==receipt["go_sha256"] and row.get("declaration_sha256")==DECL_SHA and
         row.get("body_sha256")==BODY_SHA and row.get("status")=="source_checked_unprobed" and
         row.get("role")=="function" and row.get("generic") is False and row.get("go_signature")==ORIGINAL_SIGNATURE,
         "different pinned checked original decoder and exact mutable pointer formal signature")
    return row

def checked_focus(checked, receipt, source, local_pins):
    rows=checked["packages"]
    root=checked_original_declaration(rows,receipt)
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root")==ORIGINAL_ID and not focus.get("local_body_requested") and not focus.get("local_body") and
         focus.get("root_cuts_only") is True and focus.get("root_observation_requested") is True and not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and focus.get("root_observation_fragment_requested") is True and not focus.get("root_cut_local_ir") and focus.get("complete_direct_static_census") is False and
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
        expected=CUTS.get(cut["id"])
        need(expected is not None and all(cut.get(key)==value for key,value in expected.items() if key!="go_file_blob") and
             cut.get("generic") is False,"different exact independently pinned checked decoder direct cut declaration/signature")
        need(cut["id"] not in cutmap and decls.get(cut["id"])==cut and cut.get("go_signature") and
             cut.get("declaration_sha256") and cut.get("status") in ("source_checked_unprobed","bodyless_source_checked_unprobed"),
             "different exact checked direct cut declaration")
        verify_local_body(cut)
        cutmap[cut["id"]]=cut
    need(list(cutmap)==sorted(cutmap),"unstable checked direct cut declaration roster")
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
    need(list(observed_root)==[start for start,_,_ in SITES],"different exact original decoder checked call traversal order")

    # Independently pinned selected Go method order. The stateless
    # littleEndian value receiver's Uint16/32/64 declarations occupy
    # ordinals0/3/6; the actual named pointer Reset is first ordinal0.
    methods={"Reset":("*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary",0,True),
             "Uint16":("encoding/binary.littleEndian",0,False),
             "Uint32":("encoding/binary.littleEndian",3,False),
             "Uint64":("encoding/binary.littleEndian",6,False)}
    targets={"Reset":"go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset",
             "Checksum":"go.func/v1:treedb.dev/internal/crc#Checksum",
             "IsValueLogFileID":"go.func/v1:treedb.dev/engine/page#IsValueLogFileID"}
    owners={"Reset":"treedb.dev/internal/valuelog","Checksum":"treedb.dev/internal/crc","IsValueLogFileID":"treedb.dev/engine/page"}
    direct_counts={};opaque_counts={};builtin_counts={};conversion_count=0; unavailable={}
    owner_status={r["package"]:r for r in rows}
    for start,end,raw in SITES:
        item=observed_root[start];site=item["site"]
        need(site["go_end"]==end and site["call_sha256"]==sha(raw),"different actual original decoder call extent/hash")
        name=raw.split(b"(",1)[0].rsplit(b".",1)[-1].decode()
        kind=site.get("kind");boundary=item.get("boundary","");target=site.get("target","")
        if name in ("len","cap","make"):
            need(kind=="builtin" and site.get("target_name")==name and not site.get("target_package") and
                 not target and not boundary and not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),
                 "different original decoder builtin call")
            builtin_counts[name]=builtin_counts.get(name,0)+1
        elif name=="int":
            need(kind=="conversion" and not target and not boundary and not site.get("target_package") and not site.get("target_name") and
                 not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),"different original decoder scalar conversion")
            conversion_count+=1
        elif name in targets:
            need(kind==("direct_method" if name=="Reset" else "direct_function") and site.get("target_name")==name and
                 site.get("target_package")==owners[name] and ((target==targets[name] and boundary=="explicit_root_cut") or (not target and boundary=="selected_owner_unavailable")),
                 "different actual original decoder direct checked cut")
            if boundary=="selected_owner_unavailable":
                owner_row=owner_status.get(owners[name])
                need(isinstance(owner_row,dict) and owner_row.get("status") in ("blocked_by_module","source_refused","blocked_by_dependency","source_typecheck_refused","source_typechecked_declaration_census_refused") and owner_row.get("declarations")==[] and targets[name] not in decls and targets[name] not in cutmap,
                     "targetless selected source boundary lacks independently unavailable owner declaration census")
                unavailable[name]=unavailable.get(name,0)+1
            direct_counts[name]=direct_counts.get(name,0)+1
        else:
            package="errors" if name=="New" else "encoding/binary"
            need(name in ("New","Uint16","Uint32","Uint64") and kind=="opaque_callable" and site.get("target_name")==name and
                 site.get("target_package")==package and not target and boundary=="opaque_package","different actual original decoder opaque stock call")
            opaque_counts[name]=opaque_counts.get(name,0)+1
        if name in methods:
            recv,ordinal,indirect=methods[name]
            selection=site.get("selection")
            need(isinstance(selection,list) and selection==[ordinal] and type(selection[0]) is int and
                 site.get("receiver")==recv and site.get("selection_indirect",False) is indirect,
                 "different exact original decoder checked method selection geometry")
        else:
            need(not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect"),
                 "unexpected original decoder non-method selection")
    need(direct_counts=={"Reset":7,"Checksum":1,"IsValueLogFileID":1} and
         opaque_counts=={"New":1,"Uint16":4,"Uint32":3,"Uint64":1} and builtin_counts=={"len":2,"cap":3,"make":3} and
         conversion_count==8 and used_cuts==set(cutmap)==set(targets.values())-{targets[name] for name in unavailable} and
         boundaries==dict((k,v) for k,v in {"explicit_root_cut":9-sum(unavailable.values()),"selected_owner_unavailable":sum(unavailable.values()),"opaque_package":9}.items() if v),
         "different complete original decoder immediate checked cut/builtin/stock roster")
    if unavailable:
        return {"complete":False,"status":"selected_owner_unavailable","reason":"exact selected direct owner declaration census unavailable","unavailable_direct_counts":unavailable,"root_independently_source_checked":True,"source_sites":len(sites),"boundaries":boundaries}
    return {"complete":True,"status":focus["status"],"root":ORIGINAL_ID,"bodies":1,"sites":len(sites),
            "boundaries":boundaries,"direct_counts":direct_counts,"opaque_counts":opaque_counts,
            "builtin_counts":builtin_counts,"conversion_count":conversion_count,"mutable_formal_signature":root["go_signature"],
            "root_calls":list(observed_root.values()),"cut_declarations":cuts,
            "root_independently_source_checked":True,"transitive_graph_complete":False,"local_ir_authority":False,
            "emission_authority":False,"startup_authority":False}


# Independent fixed source pins for actual root's lexical source globals.
OBS_GLOBALS = {
    "ErrCorrupt": [
        "internal/valuelog/valuelog.go",
        639,
        698,
        "e07afae4b09db3749b093cdb1cf0fec78c9da7f8c8b5885b41e552a5b5d031ec",
        "caller_owned_error_source_cut",
        "error"
    ],
    "valuePtrSummaryVersion": [
        "internal/valuelog/vptr_summary.go",
        236,
        271,
        "3e19c3290e1551f4a607032db43b880f3882f4d9ff5ebe418105127ddf907e94",
        "checked_constant",
        "byte"
    ],
    "valuePtrSummaryHeaderSize": [
        "internal/valuelog/vptr_summary.go",
        320,
        349,
        "afe70ab051f7365d50b23b0d566894fa5e344d1fd3789c3bc3993205731719cc",
        "checked_constant",
        "untyped int"
    ],
    "valuePtrSummaryCRCSize": [
        "internal/valuelog/vptr_summary.go",
        404,
        433,
        "20e3791518088413cc1836929f7a1bf15b9c0c342fe3cce291e3cfb1bca56cc9",
        "checked_constant",
        "untyped int"
    ],
    "valuePtrSummaryEntryHdr": [
        "internal/valuelog/vptr_summary.go",
        466,
        495,
        "3bafd4ac0b2216a42fd76f1c69b5eec339bf8a227fcc2bf2dff3defb22fc2a9c",
        "checked_constant",
        "untyped int"
    ],
    "valuePtrSummaryPtrSize": [
        "internal/valuelog/vptr_summary.go",
        527,
        557,
        "5ad35f5bb00fbdfe960d55cdc0892edf6cd08b6ead80cbf37593d044e5ff8b9e",
        "checked_constant",
        "untyped int"
    ]
}

def checked_root_observation(checked, focus, root, source, local_pins):
    ir=focus.get("root_observation")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and ir.get("root")==ORIGINAL_ID and
         ir.get("declaration")==root and all(ir.get(k) is False for k in ("startup_expanded","emission_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different exact report-only private root observation scope")
    if ir.get("status")=="refused":
        need(isinstance(ir.get("failure"),str) and ir["failure"] and not ir.get("instruction_rows") and not ir.get("calls"),"refused observation presented as verified CFG")
        return {"status":"refused","failure":ir["failure"],"verified_cfg":False}
    need(ir.get("status")=="local_ir_observed" and not ir.get("failure"),"different actual local observation status")
    def positive(x): return type(x) is int and x>0
    for key,maxval in (("type_rows",4096),("blocks",256),("instructions",8192),("values",8192),("places",8192)):
        need(positive(ir.get(key)) and ir[key]<=maxval,"different bounded physical observation extent")
    formals=ir.get("formal_rows")
    need(isinstance(formals,list) and len(formals)==3 and [(f.get("index"),f.get("name")) for f in formals]==[(0,"k"),(1,"plain"),(2,"dst")] and
         formals[0].get("type") in ("uint8","byte") and formals[1].get("type") in ("[]byte","[]uint8") and
         formals[2].get("type")=="*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and
         len({f.get("symbol") for f in formals})==3 and all(positive(f.get("symbol")) for f in formals) and
         ir.get("mutable_formal")==formals[2]["symbol"],"different exact actual mutable formal/ABI roster")
    # The exact source signature above is pinned independently; the physical
    # TypeID interner may use the equivalent byte/uint8 alias spelling only.
    def at(span):
        need(isinstance(span,dict),"invalid observed physical source span")
        if not span.get("known",False):return None
        a,b=span.get("go_start"),span.get("go_end")
        need(type(a) is int and type(b) is int and DECL_START<=a<=b<=DECL_END,"different actual observed source span")
        return a,b
    raw=under(source,ORIGINAL).read_bytes()
    for f in formals:need(at(f["span"]) is not None,"missing original checked formal source extent")
    values=ir.get("value_rows");places=ir.get("place_rows");ops=ir.get("instruction_rows");terms=ir.get("terminators")
    need(isinstance(values,list) and len(values)==ir["values"] and [x.get("id") for x in values]==list(range(1,ir["values"]+1)) and
         isinstance(places,list) and len(places)==ir["places"] and [x.get("id") for x in places]==list(range(1,ir["places"]+1)) and
         isinstance(ops,list) and len(ops)==ir["instructions"] and isinstance(terms,list) and len(terms)==ir["blocks"] and
         [x.get("block") for x in terms]==list(range(1,ir["blocks"]+1)),"different complete physical value/place/instruction/terminator roster")
    vals={r["id"]:r for r in values};pls={r["id"]:r for r in places};ts={r["block"]:r for r in terms}
    for row in values+places:
        need(isinstance(row.get("type"),str) and row["type"],"missing checked physical value/place type")
        at(row["span"])
    for row in places:
        need(row.get("kind") in ("symbol","field","deref","index","blank"),"different actual physical storage kind")
        if row.get("parent"):need(row["parent"] in pls,"missing actual parent place")
        for key in ("base","index"):
            if row.get(key):need(row[key] in vals,"missing actual physical sampled place operand")
    producers={};byop={};counts={};indexes={b:0 for b in ts}
    for op in ops:
        b,i=op.get("block"),op.get("index")
        need(b in ts and i==indexes[b] and all(isinstance(op.get(k),list) for k in ("inputs","results","places")) and
             all(v in vals for v in op["inputs"]+op["results"]) and all(p in pls for p in op["places"]),"different ordered physical SSA instruction roster")
        indexes[b]+=1;byop[b,i]=op;counts[op["op"]]=counts.get(op["op"],0)+1
        at(op["span"])
        for v in op["results"]:
            need(v not in producers,"duplicate actual physical value producer");producers[v]=op
    need(counts==ir.get("operations") and set(producers)==set(vals),"different actual operation/SSA producer census")
    entry=ir.get("entry")
    need(entry in ts,"missing physical root CFG entry")
    successors={};branches=returns=jumps=0
    for row in terms:
        kind=row.get("kind");ins=row.get("inputs");targets=row.get("targets")
        need(type(kind) is int and kind in (1,2,3,4) and isinstance(ins,list) and all(v in vals for v in ins) and isinstance(targets,list) and all(b in ts for b in targets),"different actual bounded physical terminator")
        at(row["span"])
        if kind==1:
            need(len(ins)==0 and len(targets)==1 and not row.get("use_result_slots"),"different actual jump geometry");jumps+=1
        elif kind==2:
            need(len(ins)==1 and vals[ins[0]]["type"] in ("bool","untyped bool") and len(targets)==2 and targets[0]!=targets[1] and not row.get("use_result_slots"),"different actual ordered branch geometry");branches+=1
        elif kind==3:
            need(len(ins)==1 and vals[ins[0]]["type"]=="error" and len(targets)==0 and not row.get("use_result_slots"),"different actual error return geometry");returns+=1
        else:need(not ins and not targets and not row.get("use_result_slots"),"different unreachable terminator geometry")
        successors[row["block"]]=targets
    need(branches>=8 and returns>=8 and jumps>=4,"different observed decoder branch/return/loop extent")
    # No inference that the dataflow implements the Go body: record the
    # verified CFG topology and independently determine cyclic SCC edges.
    def reachable(start):
        seen=set();todo=[start]
        while todo:
            b=todo.pop()
            if b not in seen:seen.add(b);todo.extend(successors[b])
        return seen
    live=reachable(entry)
    cycle_edges=[(a,b) for a in sorted(live) for b in successors[a] if a in reachable(b)]
    need(len(cycle_edges)>=4,"missing actual observed loop CFG")
    source_calls={ (x["site"]["go_start"],x["site"]["go_end"]):x for x in focus["sites"] if x["site"]["kind"] in ("direct_function","direct_method","opaque_callable") }
    actual_calls=ir.get("calls")
    need(isinstance(actual_calls,list) and len(actual_calls)==18 and len(source_calls)==18,"different actual direct/opaque call count")
    cuts={x["id"]:x for x in focus["cut_declarations"]}
    seen_calls=set();seen_method=set()
    for row in actual_calls:
        site=row.get("source");key=(site.get("go_start"),site.get("go_end")) if isinstance(site,dict) else None
        need(key in source_calls and key not in seen_calls and site==source_calls[key]["site"] and positive(row.get("instance")) and positive(row.get("symbol")),"different actual source-bound physical call")
        seen_calls.add(key)
        op=byop.get((row.get("block"),row.get("instruction")))
        need(op is not None and op.get("op")=="call" and at(op["span"])==key and op["inputs"]==row.get("inputs") and op["results"]==row.get("results"),"different physical call instruction/result linkage")
        boundary=source_calls[key]["boundary"];name=site.get("target_name")
        if boundary=="explicit_root_cut":
            need(row.get("cut")==cuts.get(site.get("target")),"different exact selected direct cut receipt")
        else:need(row.get("cut") is None and boundary=="opaque_package","opaque callable acquired selected source body")
        if name=="Reset" or name in ("Uint16","Uint32","Uint64"):
            mv,rv=row.get("method_value"),row.get("receiver_value")
            method=producers.get(mv);receiver=producers.get(rv)
            need(mv not in seen_method and method is not None and receiver is not None and
                 method["op"]=="method_ref" and method.get("symbol")==row["symbol"] and method.get("instance")==row["instance"] and
                 method["inputs"]==[rv] and method["results"]==[mv] and op.get("callee")==mv and
                 method["block"]==op["block"]==receiver["block"] and receiver["index"]<method["index"]<op["index"] and
                 receiver["op"]=="load" and len(receiver["places"])==1 and pls[receiver["places"][0]]["kind"]=="symbol",
                 "different exact observed bound-call receiver linkage")
            seen_method.add(mv)
            slot=pls[receiver["places"][0]]
            if name=="Reset":
                need(slot.get("symbol")==ir["mutable_formal"] and method.get("receiver")==2 and row["inputs"]==[] and row["results"]==[],"different exact Reset receiver formal and void ABI")
            else:
                need(slot.get("name")=="LittleEndian" and len(op["inputs"])==1 and len(op["results"])==1 and vals[op["results"][0]]["type"]==name.lower() and method.get("receiver")==1,"different exact opaque endian checked result")
        else:
            need(not row.get("method_value") and not row.get("receiver_value") and not op.get("callee") and op.get("instance")==row["instance"] and op.get("symbol")==row["symbol"],"different exact direct call physical symbol")
    need(seen_calls==set(source_calls) and counts.get("method_ref")==len(seen_method)==15,"different actual bound/direct physical call roster")
    globals_=ir.get("source_globals")
    need(isinstance(globals_,list) and [g.get("name") for g in globals_]==sorted(OBS_GLOBALS),"different actual lexical source global roster")
    for g in globals_:
        file,a,b,digest,kind,ty=OBS_GLOBALS[g["name"]]
        need((g.get("go_file"),g.get("start"),g.get("end"),g.get("sha256"),g.get("kind"))==(file,a,b,digest,kind) and (g.get("type")==ty or ty=="byte" and g.get("type")=="uint8") and file in local_pins,"different independently pinned lexical source global")
        content=under(source,file).read_bytes();need(sha(content)==local_pins[file] and sha(content[a:b])==digest,"different actual pinned source global bytes")
    actual_fields=[];indexed_writes=[]
    for op in ops:
        if op["op"]!="store":continue
        for place_id in op["places"]:
            place=pls[place_id];span=at(place["span"])
            if span is None:continue
            name=raw[span[0]:span[1]]
            if place["kind"]=="field" and name in (b"dst.K",b"dst.DistinctFileIDs",b"dst.Entries",b"dst.ptrArena"):
                ordinal={b"dst.K":0,b"dst.DistinctFileIDs":1,b"dst.Entries":2,b"dst.ptrArena":3}[name]
                parent=pls.get(place.get("parent"));base=producers.get(parent.get("base")) if parent else None
                expected_types={0:("uint8","byte"),1:("[]uint32",),2:("[]treedb.dev/internal/valuelog.LeafFrameValuePtrEntry",),3:("[]treedb.dev/engine/page.ValuePtr",)}
                need(place.get("field_path")==[ordinal] and place.get("type") in expected_types[ordinal] and parent is not None and parent.get("kind")=="deref" and parent.get("type")=="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and base is not None and base.get("op")=="load" and len(base["places"])==1 and pls[base["places"][0]].get("symbol")==ir["mutable_formal"] and vals[parent["base"]].get("type")=="*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary","different observed direct formal field storage identity")
                actual_fields.append(name.decode())
            if place["kind"]=="index" and name in (b"dst.DistinctFileIDs[i]",b"ptrs[j]",b"dst.Entries[i]"):
                indexed_writes.append(name.decode())
    need(sorted(actual_fields)==sorted(["dst.K","dst.DistinctFileIDs","dst.DistinctFileIDs","dst.Entries","dst.Entries","dst.ptrArena","dst.ptrArena"]) and
         sorted(indexed_writes)==sorted(["dst.DistinctFileIDs[i]","ptrs[j]","dst.Entries[i]"]),"different actual physical destination census")
    triple=[op for op in ops if op["op"]=="slice_view" and op.get("bound_mask")==7]
    need(len(triple)==1 and raw[slice(*at(triple[0]["span"]))]==b"dst.ptrArena[arenaPos : arenaPos+cnt : arenaPos+cnt]","different actual triple-index descriptor metadata")
    compounds=[op for op in ops if op["op"]=="composite"]
    need(len(compounds)==2 and sorted(tuple(tuple(k) for k in op["composite_keys"]) for op in compounds)==sorted([((2,),(0,),(1,)),((0,),(1,))]),"different actual checked keyed composite metadata")
    make_sites={(x["site"]["go_start"],x["site"]["go_end"]) for x in focus["sites"] if x["site"].get("target_name")=="make"}
    need(counts.get("make")==3 and {at(op["span"]) for op in ops if op["op"]=="make"}==make_sites,"different actual source-observed slice make count")
    return {"status":"local_ir_observed","verified_cfg":True,"entry":entry,"mutable_formal":ir["mutable_formal"],"type_rows":ir["type_rows"],
            "blocks":ir["blocks"],"instructions":ir["instructions"],"values":ir["values"],"places":ir["places"],"branches":branches,"jumps":jumps,"returns":returns,
            "cycle_edges":cycle_edges,"direct_or_opaque_calls":len(actual_calls),"bound_methods":len(seen_method),"source_globals":globals_,"field_destinations":actual_fields,
            "indexed_destinations":indexed_writes,"triple_view":triple[0],"composite_keys":[op["composite_keys"] for op in compounds],
            "startup_authority":False,"emission_authority":False,"provider_authority":False,"cut_implementation_authority":False,"execution_authority":False}


def verified_focus(checked,receipt,source,local_pins,selection):
    actual=checked_focus(checked,receipt,source,local_pins)
    if not actual["complete"]:return actual
    base=checked["focused_source_calls"]
    def refused(label,mutate,why):
        focus=copy.deepcopy(base);mutate(focus)
        try:checked_focus(dict(checked,focused_source_calls=focus),receipt,source,local_pins)
        except ProbeError as exc:
            need(str(exc)==why,"different actual decoder receipt control boundary: "+label+" "+str(exc));return True
        raise ProbeError("incorrect decoder source receipt accepted: "+label)
    def swap(f):f["sites"][0],f["sites"][1]=f["sites"][1],f["sites"][0]
    def reset_ordinal(f):
        site=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="Reset");site["selection"]=[1]
    def stock_ordinal(f):
        site=next(x["site"] for x in f["sites"] if x["site"].get("target_name")=="Uint64");site["selection"]=[5]
    def cut_sig(f):f["cut_declarations"][0]["go_signature"]="func(id uint64) bool"
    def local(f):f["local_body_requested"]=True
    actual["receipt_controls"]={
        "ordered_sites":refused("ordered sites",swap,"different exact original decoder checked call traversal order"),
        "reset_ordinal":refused("Reset ordinal",reset_ordinal,"different exact original decoder checked method selection geometry"),
        "opaque_uint64_ordinal":refused("Uint64 ordinal",stock_ordinal,"different exact original decoder checked method selection geometry"),
        "direct_cut_signature":refused("different checked cut signature",cut_sig,"different exact independently pinned checked decoder direct cut declaration/signature"),
        "no_local_ir":refused("unexpected local IR authority",local,"different exact source-only immediate root focus"),
    }
    targetless=copy.deepcopy(checked)
    targetless_focus=targetless["focused_source_calls"]
    targetless_owner=next(r for r in targetless["packages"] if r["package"]=="treedb.dev/internal/crc")
    discarded=targetless_owner["declarations"]
    targetless["checked_declarations"]-=len(discarded)
    targetless["bodyless_declarations"]-=sum(d["status"]=="bodyless_source_checked_unprobed" for d in discarded)
    targetless_owner["declarations"]=[]
    targetless_owner["status"]="source_typechecked_declaration_census_refused"
    targetless_owner["failure"]="synthetic copied receipt: declaration census refused"
    targetless_focus["cut_declarations"]=[c for c in targetless_focus["cut_declarations"] if c["id"]!="go.func/v1:treedb.dev/internal/crc#Checksum"]
    checksum=next(x for x in targetless_focus["sites"] if x["site"].get("target_name")=="Checksum")
    checksum["site"].pop("target")
    checksum["boundary"]="selected_owner_unavailable"
    verify_compact_checked_census(targetless,selection)
    partial=checked_focus(targetless,receipt,source,local_pins)
    need(partial.get("complete") is False and partial.get("status")=="selected_owner_unavailable" and partial.get("unavailable_direct_counts")=={"Checksum":1},"different exact copied unavailable-owner nonqualifying boundary")
    actual["receipt_controls"]["unavailable_owner_partial"]=True
    targetless_owner["status"]="source_typechecked"
    verify_compact_checked_census(targetless,selection)
    try:checked_focus(targetless,receipt,source,local_pins)
    except ProbeError as exc:
        need(str(exc)=="targetless selected source boundary lacks independently unavailable owner declaration census","different unavailable-owner counterfeit boundary")
        actual["receipt_controls"]["unavailable_owner_wrong_status"]=True
    else:raise ProbeError("counterfeit targetless boundary accepted")
    observed=checked_root_observation(checked,base,base["bodies"][0],source,local_pins)
    actual["root_observation"]=observed
    if observed["verified_cfg"]:
        def physical_refused(label,mutate,why):
            f=copy.deepcopy(base);mutate(f["root_observation"])
            try:checked_root_observation(checked,f,f["bodies"][0],source,local_pins)
            except ProbeError as exc:
                need(str(exc)==why,"different actual observation receipt control boundary: "+label+" "+str(exc));return True
            raise ProbeError("incorrect root observation receipt accepted: "+label)
        def old_span_keys(ir):
            span=ir["formal_rows"][0]["span"];span["start"]=span.pop("go_start");span["end"]=span.pop("go_end")
        def authority(ir):ir["emission_authority"]=True
        def formal(ir):ir["mutable_formal"]=ir["formal_rows"][1]["symbol"]
        def remove_op(ir):ir["instruction_rows"].pop()
        def missing_call(ir):ir["calls"].pop()
        def reset_receiver(ir):
            row=next(x for x in ir["calls"] if x["source"].get("target_name")=="Reset")
            row["receiver_value"]=row["method_value"]
        def triple(ir):
            next(x for x in ir["instruction_rows"] if x["op"]=="slice_view" and x["bound_mask"]==7)["bound_mask"]=3
        def compound(ir):
            next(x for x in ir["instruction_rows"] if x["op"]=="composite")["composite_keys"]=[[0]]
        def global_hash(ir):ir["source_globals"][0]["sha256"]="0"*64
        actual["observation_controls"]={
            "no_emission":physical_refused("no emission",authority,"different exact report-only private root observation scope"),
            "actual_span_json_keys":physical_refused("old span keys",old_span_keys,"different actual observed source span"),
            "formal_identity":physical_refused("mutable formal",formal,"different exact actual mutable formal/ABI roster"),
            "complete_ops":physical_refused("missing physical op",remove_op,"different complete physical value/place/instruction/terminator roster"),
            "complete_calls":physical_refused("missing physical call",missing_call,"different actual direct/opaque call count"),
            "sampled_reset_receiver":physical_refused("different reset receiver",reset_receiver,"different exact observed bound-call receiver linkage"),
            "triple_view":physical_refused("lost triple index",triple,"different actual triple-index descriptor metadata"),
            "composite_keys":physical_refused("wrong composite keys",compound,"different actual checked keyed composite metadata"),
            "source_global_hash":physical_refused("different source global hash",global_hash,"different independently pinned lexical source global"),
        }
    return actual


def verified_admission_counts(admission, selection, receipt, reject,source):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         not admission.get("diagnostic_local_fragment") and not admission.get("diagnostic_fragment_only_stop") and
         not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and not admission.get("diagnostic_focus_cut_local_ir") and admission.get("diagnostic_focus_cut_fragment") is True and admission.get("diagnostic_focus_root_observation") is True and admission.get("typecheck_started") is False and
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
        if checked["diagnostic_roster_complete"]:
            local_names={row["import"] for row in selection["roster"] if row["main_module"]}
            probe=next((row for row in rows if row["package"] in local_names and row["status"]=="source_typechecked" and row.get("sources")),None)
            need(probe is not None,"missing actual local parser receipt control input")
            def parser_control(status,drop):
                mutant=copy.deepcopy(probe);mutant["status"]=status
                if drop:mutant["sources"].pop()
                else:mutant["sources"][0]["sha256"]="0"*64
                try:verify_local_parser_inventory([mutant],selection)
                except ProbeError as exc:
                    need(str(exc)==("incomplete actual checked local parser file inventory" if drop else "different actual checked local parser file path/digest/size"),
                         "different copied postparse parser control boundary");return True
                raise ProbeError("invalid postparse local parser inventory accepted")
            observed["parser_controls"]={"blocked_missing_file":parser_control("blocked_by_dependency",True),
                                         "refused_wrong_digest":parser_control("source_typecheck_refused",False)}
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
            observed["focused_source_calls"]=verified_focus(checked,receipt,source,selection["local_source_pins"],selection)
        else:
            need(not checked.get("focused_source_calls"),"incomplete checked roster reported focus")
    return observed

def checked_decoder_fragment(ir,focus,selection,stock_root):
    fragment=ir.get("fragment")
    need(isinstance(fragment,dict),"missing exact private root observation emitted fragment")
    if fragment.get("status")=="refused":
        need(isinstance(fragment.get("failure"),str) and fragment["failure"] and not fragment.get("receipt"),"refused fragment presented as emitted source")
        return {"status":"refused","failure":fragment["failure"]},{}
    r=fragment.get("receipt")
    need(fragment.get("status")=="fragment_rendered" and not fragment.get("failure") and isinstance(r,dict) and
         r.get("schema")=="go2rust-focused-root-observation-fragment/v1" and r.get("declaration")==focus["bodies"][0] and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),"different exact private root emitted source scope")
    symbol=r.get("rust_symbol");rust=r.get("rust_fragment");types_rust=r.get("rust_types");trait=r.get("cut_trait_rust")
    need(isinstance(symbol,str) and re.fullmatch(r"s_[1-9][0-9]*_g_decodeLeafValuePtrSummary",symbol) and
         all(isinstance(x,str) and 0<len(x.encode())<=cap and sha(x.encode())==r.get(key) for x,cap,key in
             ((rust,128*1024,"rust_sha256"),(types_rust,64*1024,"rust_types_sha256"),(trait,16*1024,"cut_trait_sha256"))),"different exact complete generated root/type/cut source digest")
    recv_name="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry_name="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    value_name="treedb.dev/engine/page.ValuePtr"
    stock_name="encoding/binary.littleEndian"
    expected={recv_name:("treedb.dev/internal/valuelog",[("K","uint8"),("DistinctFileIDs","[]uint32"),("Entries","[]"+entry_name),("ptrArena","[]"+value_name)]),
              entry_name:("treedb.dev/internal/valuelog",[("SubIndex","uint8"),("Ptrs","[]"+value_name)]),
              value_name:("treedb.dev/engine/page",[("Offset","uint64"),("Length","uint32"),("FileID","uint32")]),
              stock_name:("encoding/binary",[])}
    records=r.get("records")
    need(isinstance(records,list) and 7<=len(records)<=8,"different bounded exact source record roster")
    named={row["go_type"]:row for row in records if row.get("go_owner")}
    need(set(named)==set(expected) and sum(bool(row.get("go_owner")) for row in records)==4,"different exact nominal source record ownership")
    def record(name):return "crate::go_memory_types::"+named[name]["rust_name"]
    def rust_type(gt):
        if gt.startswith("[]"):return "crate::go_memory::Slice<"+rust_type(gt[2:])+">"
        if gt.startswith("*"):return "crate::go_memory::Ptr<"+rust_type(gt[1:])+">"
        if gt in named:return record(gt)
        return {"uint8":"u8","byte":"u8","uint32":"u32","uint64":"u64","string":"Vec<u8>","bool":"bool","error":"crate::go_interface::InterfaceValue"}[gt]
    complete=[];ids=set();shapes={key:0 for key in expected}
    for row in records:
        typ,name,fields=row["type_id"],row["rust_name"],row["fields"]
        need(type(typ) is int and typ>0 and typ not in ids and name=="Record_"+str(typ) and isinstance(fields,list),"different exact generated source record identity")
        ids.add(typ);shape=[(field["go_name"],field["go_type"]) for field in fields]
        matches=[key for key,(_,want) in expected.items() if shape==want]
        need(len(matches)==1,"different exact actual original record field shape")
        matched=matches[0];shapes[matched]+=1
        if row.get("go_owner"):need(row["go_type"]==matched and row["go_owner"]==expected[matched][0],"different nominal record owner")
        else:need(row["go_type"].startswith("struct{"),"different anonymous underlying record")
        decl="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"
        for ordinal,f in enumerate(fields):
            gn,gt=shape[ordinal]
            need(f["ordinal"]==ordinal and f["rust_name"]=="f_"+str(ordinal)+"_g_"+gn and f["rust_type"]==rust_type(gt),"different exact original field ABI")
            decl+="    pub "+f["rust_name"]+": "+f["rust_type"]+",\n"
        decl+="}\n"
        need(sha(decl.encode())==row.get("rust_sha256"),"different exact reconstructed rendered record digest")
        complete.append(decl+"\n")
    need(all(shapes[key]==2 for key in (recv_name,entry_name,value_name)) and shapes[stock_name] in (1,2) and "".join(complete)==types_rust,"different complete named/underlying generated record module")
    err={"go_type":"error","rust_type":"crate::go_interface::InterfaceValue"}
    def abi(row,go_types):
        need(isinstance(row,dict) and row.get("go_type") in go_types and row.get("rust_type")==rust_type(row["go_type"]),"different exact checked fragment ABI")
        return row["rust_type"]
    params=r.get("params");results=r.get("results")
    need(isinstance(params,list) and len(params)==3 and results==[err] and r.get("mutable_formal_index")==2 and
         r.get("caller_error_abi")==err and r.get("caller_error_parameter")=="_g_observed_caller_error" and r.get("caller_error_source")=="ErrCorrupt","different exact mutable formal/caller-owned error ABI")
    root_types=[abi(params[0],("uint8","byte")),abi(params[1],("[]uint8","[]byte")),abi(params[2],("*"+recv_name,))]
    first=rust.splitlines()[0]
    pattern=r"pub fn "+re.escape(symbol)+r"<Cut: crate::go_root_observation_abi::RootCuts>\("+", ".join(r"mut ([A-Za-z_][A-Za-z0-9_]*): "+re.escape(t) for t in root_types)+r", _g_observed_caller_error: "+re.escape(err["rust_type"])+r"\) -> "+re.escape(err["rust_type"])+r" \{"
    m=re.fullmatch(pattern,first)
    need(m is not None and len(set(m.groups()))==3,"different complete actual generated root first-line ABI")
    places={x["id"]:x for x in ir["place_rows"]}
    error_loads=[o for o in ir["instruction_rows"] if o["op"]=="load" and len(o["places"])==1 and places[o["places"][0]].get("name")=="ErrCorrupt"]
    need(r.get("caller_error_loads")==len(error_loads)>0 and rust.count("_g_observed_caller_error.clone()")==len(error_loads),"different exact emitted caller-owned error source load census")
    expected_cuts={
      "Reset":("go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset",7,("*"+recv_name,),[],[]),
      "Checksum":("go.func/v1:treedb.dev/internal/crc#Checksum",1,None,[("[]byte","[]uint8")],[("uint32",)]),
      "IsValueLogFileID":("go.func/v1:treedb.dev/engine/page#IsValueLogFileID",1,None,[("uint32",)],[("bool",)]),
      "New":("go.func/v1:errors#New",1,None,[("string",)],[("error",)])}
    by_name={}
    for call in ir["calls"]:by_name.setdefault(call["source"]["target_name"],[]).append(call)
    cuts=r.get("cuts")
    need(isinstance(cuts,list) and len(cuts)==4 and [c["stable_cut_key"] for c in cuts]==sorted(k[0] for k in expected_cuts.values()),"different exact stable cut roster")
    trait_rows=["pub trait RootCuts: 'static {"];seen=set()
    for cut in cuts:
        name=cut["source"]["target_name"];need(name in expected_cuts and name not in seen,"different cut identity");seen.add(name)
        key,count,receiver,ps,rs=expected_cuts[name]
        calls=by_name[name]
        need(cut["stable_cut_key"]==key and cut.get("needs_independent_implementation") is True and cut.get("calls")==count==len(calls) and
             all(c.get("instance")==cut.get("instance") and c.get("symbol")==cut.get("symbol") for c in calls) and any(c["source"]==cut["source"] for c in calls) and
             (cut.get("declaration") is None if name=="New" else cut.get("declaration") in focus["cut_declarations"] and cut["declaration"]["id"]==key),"different exact physically observed cut credential")
        rn=cut["rust_name"]
        need(re.fullmatch(r"cut_(?:g_)?"+re.escape(name)+"_"+sha(key.encode())[:16],rn) and rust.count("Cut::"+rn+"(")==count,"different exact generated typed cut invocation roster")
        args=[]
        if receiver:args.append("receiver: "+abi(cut["receiver"],receiver))
        else:need(cut.get("receiver") is None,"different receiverless cut ABI")
        need(len(cut["params"])==len(ps) and len(cut["results"])==len(rs),"different cut ABI arity")
        args.extend("arg"+str(i)+": "+abi(row,gt) for i,(row,gt) in enumerate(zip(cut["params"],ps)))
        rets=[abi(row,gt) for row,gt in zip(cut["results"],rs)]
        trait_rows.append("    fn "+rn+"("+", ".join(args)+") -> "+(rets[0] if rets else "()")+";")
    need(seen==set(expected_cuts) and "\n".join(trait_rows+["}",""])==trait,"different complete exact emitted typed caller-cut trait")
    endian=r.get("endian_sites");all_sites=[]
    for suffix,width,count in (("16",2,4),("32",4,3),("64",8,1)):
        calls=by_name["Uint"+suffix];rows=[e for e in endian if e.get("width")==width]
        need(len(calls)==len(rows)==count and all(e.get("little_endian") is True and e.get("call") in calls for e in rows) and
             len({(e["call"]["block"],e["call"]["instruction"]) for e in rows})==count and rust.count("u"+suffix+"::from_le_bytes(")==count,"different exact canonical endian source/physical/emitted site roster")
        all_sites+=rows
    need(len(endian)==len(all_sites)==8,"unexpected extra endian site")
    metadata=r.get("metadata_only_types")
    need(isinstance(metadata,list) and len(metadata)==1 and metadata[0].get("canonical_builtin_use_counts")=={"len":2,"cap":3,"make":3} and
         len(metadata[0].get("canonical_builtin_symbols") or [])==3 and len(set(metadata[0]["canonical_builtin_symbols"]))==3,"different exact canonical builtin metadata census")
    expected_stock={"encoding/binary/binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
        "encoding/binary/native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
        "encoding/binary/native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
        "encoding/binary/varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726",
        "errors/errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"}
    binary_dir=stock_root/"src/encoding/binary"
    need({p.name for p in binary_dir.iterdir() if p.name.endswith(".go") and not p.name.endswith("_test.go")}=={Path(k).name for k in expected_stock if k.startswith("encoding/binary/")} and
         all(sha(physical(stock_root/"src"/name).read_bytes())==digest for name,digest in expected_stock.items()) and
         r.get("stock_source_sha256")==expected_stock,"different exact independently pinned canonical public SDK source bytes")
    selected=[row for row in selection["roster"] if row["import"]=="encoding/binary"]
    expected=["binary.go","native_endian_little.go","varint.go"]
    need(len(selected)==1 and selected[0].get("standard") is True and sorted(selected[0]["go_files"])==sorted(expected) and
         r.get("stock_selected_go_files")==selected[0]["go_files"] and sorted(r.get("stock_compiled_go_files") or [])==sorted(expected),"different selected/compiled actual canonical SDK source roster")
    compiler_root=Path(__file__).resolve(strict=True).parents[2]
    def tracked(path):
        data=physical(compiler_root/path).read_bytes()
        blob=git(compiler_root,"rev-parse","HEAD:"+path).strip().decode()
        need(git_blob(data)==blob,"different exact compiler runtime source blob")
        return data,blob
    sources=r.get("runtime_sources")
    paths=["go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"]
    if "crate::typed_ir_runtime::" in rust+types_rust+trait:paths.append("typed_ir_runtime.rs")
    need(isinstance(sources,list) and [row.get("path") for row in sources]==paths,"different exact endian read runtime asset/source inventory")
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
    for row in sources:
        path=row["path"];data=row["source"].encode()
        need(0<len(data)<=512*1024 and row.get("sha256")==sha(data),"different exact runtime source digest")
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
                stock=physical(stock_root/"src"/rel).read_bytes()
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
    files={"decoder.rs":rust.encode(),"go_memory_types.rs":types_rust.encode(),"go_root_observation_abi.rs":trait.encode(),
           "decoder-fragment.json":(json.dumps(r,indent=2,sort_keys=True)+"\n").encode(),**asset_bytes}
    summary={"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":r["rust_sha256"],"rust_types_sha256":r["rust_types_sha256"],
             "cut_trait_sha256":r["cut_trait_sha256"],"params":params,"results":results,"caller_error_loads":len(error_loads),
             "cuts":[{k:v for k,v in row.items() if k!="source" and k!="declaration"} for row in cuts],"endian_sites":len(endian),
             "stock_source_sha256":expected_stock,"runtime_source_custody":statuses,"file_hashes":{path:sha(data) for path,data in files.items()},
             "startup_authority":False,"application_authority":False,"provider_authority":False,"cut_implementation_authority":False,"execution_authority":False}
    return summary,files


def verified_compiler_refusal(diagnostics,reject,selection,receipt,report,source,stock_root,out):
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
    if not (focus and focus["complete"] and focus.get("root_observation",{}).get("verified_cfg") is True):
        return "original_summary_decoder_private_ordinary_cfg_not_observed"
    raw_focus=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    raw_ir=raw_focus["root_observation"]
    observed,files=checked_decoder_fragment(raw_ir,raw_focus,selection,stock_root)
    report["root_fragment"]=observed
    if observed["status"]!="fragment_rendered":
        return "original_summary_decoder_private_ordinary_cfg_observed_fragment_refused"
    def refused_fragment(label,mutate,why):
        copied=copy.deepcopy(raw_ir);mutate(copied["fragment"]["receipt"])
        try:checked_decoder_fragment(copied,raw_focus,selection,stock_root)
        except ProbeError as exc:
            need(str(exc)==why,"different actual generated decoder receipt control boundary: "+label+" "+str(exc));return True
        raise ProbeError("incorrect emitted decoder receipt accepted: "+label)
    def root_width(r):
        first,sep,tail=r["rust_fragment"].partition("\n")
        need(": u8, " in first,"missing actual first-line width control")
        r["rust_fragment"]=first.replace(": u8, ",": u16, ",1)+sep+tail
        r["rust_sha256"]=sha(r["rust_fragment"].encode())
    def caller_count(r):r["caller_error_loads"]+=1
    def cut_symbol(r):r["cuts"][0]["symbol"]+=10000
    def endian_order(r):r["endian_sites"][0]["little_endian"]=False
    report["root_fragment_controls"]={
        "root_width":refused_fragment("self-consistent changed root width",root_width,"different complete actual generated root first-line ABI"),
        "caller_error_count":refused_fragment("additional caller error load",caller_count,"different exact emitted caller-owned error source load census"),
        "cut_symbol":refused_fragment("wrong physical cut symbol",cut_symbol,"different exact physically observed cut credential"),
        "endian_order":refused_fragment("wrong canonical endian order",endian_order,"different exact canonical endian source/physical/emitted site roster")}
    # Stage outside the final directory and publish atomically only once
    # all exact source, type, cut, runtime and copied receipt guards pass.
    stage=out/"fragment-assets.staging";dest=out/"fragment-assets"
    need(not stage.exists() and not stage.is_symlink() and not dest.exists() and not dest.is_symlink(),"unexpected prior generated fragment directory")
    stage.mkdir()
    try:
        for name,data in files.items():
            need(re.fullmatch(r"[a-z0-9_-]+\.(rs|json)",name) and isinstance(data,bytes),"invalid generated fragment asset name")
            with (stage/name).open("xb") as f:f.write(data)
        need({p.name for p in stage.iterdir()}==set(files) and all(sha((stage/name).read_bytes())==sha(data) for name,data in files.items()),"different complete staged generated source asset roster")
        stage.rename(dest)
    except:
        shutil.rmtree(stage,ignore_errors=True)
        raise
    return "original_summary_decoder_private_root_fragment_rendered_no_execution"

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
    report = {"schema": "rg-fresh-original-valuelog-summary-decoder-root-observation/v1",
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
        for name,want in STOCK_SOURCE_PINS.items():
            raw=physical(stock_root/"src"/name).read_bytes()
            need(sha(raw)==want,"different exact selected public stock source file: "+name)
        report["stock_source_pins"]=STOCK_SOURCE_PINS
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-valuelog-summary-decode-root-cut-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-valuelog-summary-decode-root-cut-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-root-observation", "--archive-admission-focus-cut-fragment", "--rust-source-map"], source, env, 1200)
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
            report["outcome"] = verified_compiler_refusal(diagnostics,reject,report["selection"],receipt,report,source,stock_root,out)
            exit_code = 0 if report["outcome"]=="original_summary_decoder_private_root_fragment_rendered_no_execution" else 1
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
                          "root_fragment":report.get("root_fragment"),"root_fragment_controls":report.get("root_fragment_controls"),
                          "located_original_emission": report.get("generated_original") is not None,
                          "selected_local_tree": report.get("selected_local_tree"),"stock_source_pins":report.get("stock_source_pins"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
