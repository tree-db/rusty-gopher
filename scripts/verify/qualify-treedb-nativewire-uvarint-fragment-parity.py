#!/usr/bin/env python3
"""Fresh pinned original nativewire private fragment and isolated declaration parity."""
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
ORIGINAL = "protocol/nativewire/read.go"
ORIGINAL_BLOB = "a83e49b03cb8150f682fe7637d3095ef34467882"
MOD_BLOB = "01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB = "fe7fef4db2959524b6e3cd89c721a31c540924ea"
DECL_START, DECL_END = 16771, 16885
DECL_BLOB = "e96d46a681480debd0e6fba6c7b68a6e727ed78e"
ORIGINAL_ID = "go.func/v1:treedb.dev/protocol/nativewire#uvarintEncodedLen"
ORIGINAL_CALL_START, ORIGINAL_CALL_END = 16855, 16883
ORIGINAL_CALL_BYTES = b"binary.PutUvarint(buf[:], v)"
ORIGINAL_VIEW_START, ORIGINAL_VIEW_END = 16873, 16879
ORIGINAL_VIEW_BYTES = b"buf[:]"
WRAPPER = "protocol/nativewire/zz_rg_nativewire_source_probe.go"
COMMAND = "cmd/rg-nativewire-source-probe/main.go"
WRAPPER_BYTES = b"""package nativewire

// RustyGopherSourceProbeUvarintLen is an isolated source-reachability
// wrapper for the pinned original declaration; it is not a product API.
func RustyGopherSourceProbeUvarintLen(v uint64) int {
    return uvarintEncodedLen(v)
}
"""
COMMAND_BYTES = b"""package main

import "treedb.dev/protocol/nativewire"

func main() {
    println(nativewire.RustyGopherSourceProbeUvarintLen(300))
}
"""
COMPILER_PARENT = "caf5a5547e78b0f27095f3190465a0b2773ab301"
MEMORY_RUNTIME_BLOB = "9a2453b43cde07f10468294e8a01f75e20b13665"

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
    # Fixed argv; no shell, no original application or Cargo invocations.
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
    need(len(data) == 21573 and git_blob(data) == ORIGINAL_BLOB, "different original read.go bytes")
    need(git_blob(mod) == MOD_BLOB and git_blob(summ) == SUM_BLOB, "different pinned Go module manifests")
    need(git_blob(data[DECL_START:DECL_END]) == DECL_BLOB, "different original declaration bytes")
    need(data[ORIGINAL_CALL_START:ORIGINAL_CALL_END] == ORIGINAL_CALL_BYTES and
         data[ORIGINAL_VIEW_START:ORIGINAL_VIEW_END] == ORIGINAL_VIEW_BYTES, "different exact original call/view bytes")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") in (
        b"", b"?? cmd/rg-nativewire-source-probe/main.go\n?? protocol/nativewire/zz_rg_nativewire_source_probe.go\n"
    ), "unexpected original checkout changes")
    return {"commit": PIN, "tree": TREE, "go_file": ORIGINAL, "go_blob": ORIGINAL_BLOB,
            "go_sha256": sha(data), "go_start": DECL_START, "go_end": DECL_END,
            "declaration_sha256": sha(data[DECL_START:DECL_END]),
            "go_mod_sha256": sha(mod), "go_sum_sha256": sha(summ)}

def full_custody(source, receipt):
    need(original_receipt(source) == receipt, "original custody changed")
    need(git(source, "status", "--porcelain=v1", "--untracked-files=all") ==
         b"?? cmd/rg-nativewire-source-probe/main.go\n?? protocol/nativewire/zz_rg_nativewire_source_probe.go\n",
         "different declared reachability-only additions")
    for path, want in ((WRAPPER, WRAPPER_BYTES), (COMMAND, COMMAND_BYTES)):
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
    native = by.get("treedb.dev/protocol/nativewire")
    entry = by.get("treedb.dev/cmd/rg-nativewire-source-probe")
    need(native is not None and entry is not None, "missing actual original/wrapper selected package")
    for row, directory in ((native, "protocol/nativewire"), (entry, "cmd/rg-nativewire-source-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    nativewire_go_files = native.get("GoFiles") or []
    need("read.go" in nativewire_go_files and Path(WRAPPER).name in nativewire_go_files, "original declaration/wrapper not both selected")
    need(entry.get("Name") == "main" and entry.get("GoFiles") == ["main.go"], "different selected command source")
    need("treedb.dev/protocol/nativewire" in (entry.get("Imports") or []), "missing actual wrapper import")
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
    need(ORIGINAL in local_source_pins and local_source_pins.get(WRAPPER) == sha(WRAPPER_BYTES) and
         local_source_pins.get(COMMAND) == sha(COMMAND_BYTES), "missing exact original/wrapper selected local pins")
    return {"package_count": len(by), "external_module_count": len(pins),
            "external_package_rows": external_rows,
            "max_external_owner_package_rows": max((len(pin["Packages"]) for pin in pins), default=0),
            "external_pins": pins, "local_source_pins": local_source_pins,
            "nativewire_go_files": nativewire_go_files, "roster": roster}

def verify_selected_local_tree(source, pins, *, tree=PIN, additions=None):
    # Independently join every selected main-module Go file to its exact
    # tracked regular Git blob, except the two declared reachability files.
    # No ignored filesystem-only source can borrow the compiler's own hash.
    additions = {WRAPPER: WRAPPER_BYTES, COMMAND: COMMAND_BYTES} if additions is None else additions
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
    return rows

def require_preflight_checked_census(checked, modules, packages):
    preflight_refused = any(row.get("status") == "refused" for row in modules) or any(
        row.get("status") in ("refused", "blocked_by_module") for row in packages)
    if preflight_refused:
        need(isinstance(checked, dict) and checked.get("diagnostic_roster_complete") is True,
             "preflight refusal lacks complete independent compact checked-source census")
    return preflight_refused

def checked_original_declaration(rows, receipt):
    owner = next((row for row in rows if row.get("package") == "treedb.dev/protocol/nativewire"), None)
    if owner is None or owner.get("status") != "source_typechecked":
        return None
    matches = [decl for decl in owner.get("declarations") or [] if decl.get("go_file") == ORIGINAL and
               decl.get("go_start") == DECL_START and decl.get("go_end") == DECL_END]
    need(len(matches) == 1, "source-typechecked nativewire lacks exact one pinned original declaration")
    row = matches[0]
    need(row.get("id") == ORIGINAL_ID and row.get("go_sha256") == receipt["go_sha256"] and
         row.get("declaration_sha256") == receipt["declaration_sha256"] and
         row.get("status") == "source_checked_unprobed", "different exact pinned original declaration identity")
    return row

def verified_focus(checked, receipt):
    focus = checked.get("focused_source_calls")
    need(isinstance(focus, dict) and focus.get("schema") == "go2rust-archive-diagnostic-focused-source-calls/v1" and
         focus.get("root") == ORIGINAL_ID and isinstance(focus.get("complete_direct_static_census"), bool) and
         isinstance(focus.get("bodies"), list) and isinstance(focus.get("sites"), list),
         "missing exact focused checked-source receipt")
    need(focus.get("local_body_requested") is True, "focused receipt lacks explicit local body proof request")
    if not focus["complete_direct_static_census"]:
        need(focus.get("status") in ("incomplete", "root_unavailable") and isinstance(focus.get("failure"), str) and
             focus["failure"] and not focus["bodies"] and not focus["sites"],
             "different unavailable/incomplete focused receipt")
        return {"complete": False, "status": focus["status"], "failure": focus["failure"]}
    need(focus.get("status") == "complete_static_census" and not focus.get("failure") and
         len(focus["bodies"]) == 1 and len(focus["sites"]) == 1 and
         focus.get("indexed_owners") == 1 and 0 < focus.get("indexed_declarations", 0) <= 4096 and
         0 < focus.get("visited_nodes", 0) <= 100000,
         "different exact focused root/body/edge census")
    body = focus["bodies"][0]
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and body == checked_row,
         "complete focused original body differs from full canonical compact checked declaration")
    need(body.get("id") == ORIGINAL_ID and body.get("go_file") == ORIGINAL and
         body.get("go_start") == DECL_START and body.get("go_end") == DECL_END and
         body.get("go_sha256") == receipt["go_sha256"] and body.get("declaration_sha256") == receipt["declaration_sha256"] and
         body.get("status") == "source_checked_unprobed" and body.get("generic") is False,
         "different exact original focused root source/body")
    edge = focus["sites"][0]
    site = edge.get("site") or {}
    need(edge.get("boundary") == "opaque_package" and site.get("owner") == ORIGINAL_ID and
         site.get("kind") == "opaque_callable" and site.get("invocation") == "call" and not site.get("target") and
         site.get("target_package") == "encoding/binary" and site.get("target_name") == "PutUvarint" and
         not site.get("generic") and not site.get("closure_depth") and site.get("go_file") == ORIGINAL and
         site.get("go_sha256") == receipt["go_sha256"] and site.get("go_start") == ORIGINAL_CALL_START and
         site.get("go_end") == ORIGINAL_CALL_END and site.get("call_sha256") == sha(ORIGINAL_CALL_BYTES),
         "different actual focused original stock PutUvarint call edge")
    return {"complete": True, "status": focus["status"], "root": ORIGINAL_ID, "bodies": 1, "sites": 1,
            "opaque_boundary": "encoding/binary.PutUvarint", "go_start": ORIGINAL_CALL_START,
            "go_end": ORIGINAL_CALL_END, "call_sha256": site["call_sha256"]}

def verified_local_body(checked, receipt):
    focus = checked.get("focused_source_calls") or {}
    local = focus.get("local_body")
    need(isinstance(local, dict) and local.get("schema") == "go2rust-archive-diagnostic-focused-local-ir/v1" and
         local.get("root") == ORIGINAL_ID and local.get("startup_expanded") is False and local.get("emission_authority") is False,
         "missing exact disposable local typed IR receipt or unexpected authority")
    if local.get("status") != "local_ir_checked":
        need(local.get("status") == "refused" and isinstance(local.get("failure"), str) and local["failure"] and
             all(not local.get(name) for name in ("calls", "value_rows", "place_rows", "instruction_rows", "returns", "operations")),
             "different refused local body receipt or partial graph")
        return {"checked": False, "status": local["status"], "failure": local["failure"]}
    checked_row = checked_original_declaration(checked["packages"], receipt)
    need(checked_row is not None and len(focus.get("bodies") or []) == 1 and
         local.get("declaration") == checked_row == focus["bodies"][0] and not local.get("failure"),
         "verified local IR declaration differs from full canonical checked source")
    values, places, instructions, returns, calls, formals = (local.get(k) for k in
        ("value_rows", "place_rows", "instruction_rows", "returns", "calls", "formal_rows"))
    need(all(isinstance(x, list) for x in (values, places, instructions, returns, calls, formals)) and
         0 < len(values) == local.get("values") <= 8192 and 0 < len(places) == local.get("places") <= 8192 and
         0 < len(instructions) == local.get("instructions") <= 8192 and 0 < local.get("blocks", 0) <= 256 and
         len(returns) == 1 and len(calls) == 1 and len(formals) == 1 and len(focus.get("sites") or []) == 1,
         "invalid complete verified local IR extent")
    value_by_id = {row["id"]: row for row in values}
    place_by_id = {row["id"]: row for row in places}
    need(set(value_by_id) == set(range(1, len(values)+1)) and set(place_by_id) == set(range(1, len(places)+1)),
         "different exact verified local IR value or place IDs")
    def source_span(row, start, end):
        span = row.get("span") or {}
        return span.get("known") is True and span.get("go_start") == start and span.get("go_end") == end
    formal = formals[0]
    need(formal.get("index") == 0 and formal.get("name") == "v" and formal.get("type") == "uint64" and
         type(formal.get("symbol")) is int and formal["symbol"] > 0 and source_span(formal, 16794, 16795),
         "different exact checked original scalar formal")
    counts = {}
    by_block = {}
    for ins in instructions:
        op, block, index = ins.get("op"), ins.get("block"), ins.get("index")
        need(isinstance(op, str) and type(block) is int and 1 <= block <= local["blocks"] and
             type(index) is int and index == by_block.get(block, 0) and
             all(v in value_by_id for v in ins.get("inputs", []) + ins.get("results", [])) and
             all(p in place_by_id for p in ins.get("places", [])), "invalid verified local IR instruction IDs")
        by_block[block] = index + 1
        counts[op] = counts.get(op, 0) + 1
    need(counts == local.get("operations"), "verified local IR op totals differ")
    array_places = [row for row in places if row.get("kind") == "symbol" and row.get("name") == "buf" and
                    row.get("array_length") == 10 and row.get("type") in ("[10]byte", "[10]uint8")]
    symbols = {row.get("symbol") for row in array_places}
    need(len(symbols) == 1 and next(iter(symbols)) not in (None, 0), "missing exact original fixed local array storage")
    array_symbol = next(iter(symbols))
    same_place = {row["id"] for row in array_places if row["symbol"] == array_symbol}
    stock = calls[0]
    need(stock.get("site") == focus["sites"][0]["site"] and isinstance(stock.get("signature"), str) and stock["signature"] and
         stock.get("input_types") in (["[]byte", "uint64"], ["[]uint8", "uint64"]) and
         stock.get("result_types") == ["int"], "verified local IR stock call differs from actual focused type/source edge")
    def single(rows, reason):
        need(len(rows) == 1, reason)
        return rows[0]
    declare = single([ins for ins in instructions if ins["op"] == "declare" and ins.get("symbol") == array_symbol],
                     "different exact original local array declaration")
    zero_op = single([ins for ins in instructions if ins["op"] == "zero" and ins.get("type") in ("[10]byte", "[10]uint8") and
                      len(ins["results"]) == 1], "different exact original local array zero")
    zero = zero_op["results"][0]
    store = single([ins for ins in instructions if ins["op"] == "store" and ins["inputs"] == [zero] and
                    len(ins["places"]) == 1 and ins["places"][0] in same_place],
                   "different exact original local array zero store")
    view_op = single([ins for ins in instructions if ins["op"] == "slice_view" and len(ins["places"]) == 1 and
                      ins["places"][0] in same_place and ins.get("bound_mask") == 0 and len(ins["results"]) == 1 and
                      source_span(ins, ORIGINAL_VIEW_START, ORIGINAL_VIEW_END)], "different exact original local array view")
    view = view_op["results"][0]
    call_op = single([ins for ins in instructions if ins["op"] == "call" and len(ins["inputs"]) == 2 and ins["inputs"][0] == view and
                      len(ins["results"]) == 1 and source_span(ins, ORIGINAL_CALL_START, ORIGINAL_CALL_END)],
                     "different exact original local stock call SSA")
    call_result = call_op["results"][0]
    need(value_by_id[view]["type"] in ("[]byte", "[]uint8") and value_by_id[call_op["inputs"][1]]["type"] == "uint64" and
         value_by_id[call_result]["type"] == "int", "different actual local stock SSA operand/result type")
    scalar_load = single([ins for ins in instructions if ins["op"] == "load" and
                         ins["results"] == [call_op["inputs"][1]] and len(ins["places"]) == 1 and
                         source_span(ins, 16881, 16882)], "different original formal load")
    scalar_place = place_by_id[scalar_load["places"][0]]
    need(scalar_place.get("kind") == "symbol" and scalar_place.get("symbol") == formal["symbol"] and
         scalar_place.get("name") == "v" and counts == {"declare": 1, "zero": 1, "store": 1,
              "slice_view": 1, "load": 1, "call": 1}, "different actual formal identity or extra physical operation")
    sequence = (declare, zero_op, store, view_op, scalar_load, call_op)
    need(len({ins["block"] for ins in sequence}) == 1 and
         all(before["index"] < after["index"] for before, after in zip(sequence, sequence[1:])),
         "original local array/call instructions not in one exact ordered block")
    for value in (zero, view, call_result):
        need(sum(ins["results"].count(value) for ins in instructions) == 1,
             "different unique original local SSA producer")
    returned = returns[0]
    need(returned.get("block") == call_op["block"] and returned.get("inputs") == [call_result] and
         returned.get("use_result_slots") is False and counts.get("call") == 1 and counts.get("slice_view") == 1,
         "verified original local array zero/store/view/call/return SSA linkage differs")
    return {"checked": True, "status": "local_ir_checked", "root": ORIGINAL_ID,
            "blocks": local["blocks"], "instructions": local["instructions"], "values": local["values"], "places": local["places"],
            "operations": counts, "stock_call": "encoding/binary.PutUvarint", "stock_signature": stock["signature"],
            "array_length": 10, "array_symbol": array_symbol, "zero_value": zero, "view_value": view,
            "call_return_value": call_result, "input_types": stock["input_types"], "result_types": stock["result_types"],
            "formal": formal, "startup_expanded": False, "emission_authority": False}

def verified_fragment(checked, receipt, memory):
    focus = checked.get("focused_source_calls") or {}
    local = focus.get("local_body") or {}
    observation = local.get("fragment")
    need(local.get("status") == "local_ir_checked" and focus.get("local_fragment_requested") is True and isinstance(observation, dict) and
         observation.get("status") == "fragment_rendered" and not observation.get("failure"),
         "actual focused original local fragment did not render")
    r = observation.get("receipt")
    need(isinstance(r, dict) and r.get("declaration") == local.get("declaration") ==
         checked_original_declaration(checked["packages"], receipt) and
         r.get("startup_authority") is False and r.get("application_authority") is False and
         r.get("stock_function") == "encoding/binary.PutUvarint" and
         isinstance(r.get("stock_signature"), str) and r["stock_signature"] and
         r.get("stock_call_span") == {"File": 1, "Start": ORIGINAL_CALL_START, "End": ORIGINAL_CALL_END} and
         r.get("source_call_sha256") == sha(ORIGINAL_CALL_BYTES) and
         r.get("compiler_memory_runtime_sha256") == sha(memory),
         "different actual checked source/stock/fragment/runtime identity")
    raw = r.get("rust_fragment")
    symbol = r.get("rust_symbol")
    need(isinstance(raw, str) and 0 < len(raw.encode()) <= 64 * 1024 and r.get("rust_sha256") == sha(raw.encode()) and
         isinstance(symbol, str) and re.fullmatch(r"s_[0-9]+_g_uvarintEncodedLen", symbol) is not None and
         raw.startswith("pub fn " + symbol + "(") and raw.count("pub fn ") == 1 and
         raw.count("Slice::from_array(&(") == 1 and raw.count("let mut __rg_put_x =") == 1 and
         raw.count("__rg_put_buf.set(__rg_put_i,") == 2 and "fn main(" not in raw,
         "different actual bounded ordinary-rendered original fragment")
    # This exact fragment has only the compiler's self-contained memory
    # runtime as an external Rust module dependency.
    need(set(re.findall(r"crate::([A-Za-z_][A-Za-z0-9_]*)", raw)) == {"go_memory"},
         "different actual original fragment module dependencies")
    return r


def compare_isolated_fragment(source, go, rustc, env, out, receipt, fragment, memory):
    # A native standalone reference contains the exact original source
    # declaration bytes, with an authored numeric boundary driver and
    # only its actual canonical binary import. This executes that body,
    # not the TreeDB package initializer or whole original application.
    raw = physical(source / ORIGINAL).read_bytes()
    decl = raw[DECL_START:DECL_END]
    need(sha(decl) == receipt["declaration_sha256"] and git_blob(decl) == DECL_BLOB,
         "different exact native reference declaration")
    values = {0, 1, (1 << 64) - 1}
    for bit in range(7, 64, 7):
        threshold = 1 << bit
        values.update((threshold-1, threshold, threshold+1))
    values = sorted(values)
    expected = "".join(f"{v} {max(1, (v.bit_length()+6)//7)}\n" for v in values).encode()
    root = out / "isolated-fragment"
    root.mkdir(mode=0o700)
    native = b'package main\nimport ("encoding/binary"; "fmt")\n' + decl + b"\n" + (
        "func main(){for _, v:=range []uint64{" + ",".join(str(v) for v in values) +
        '}{fmt.Printf("%d %d\\n",v,uvarintEncodedLen(v))}}\n').encode()
    (root / "native.go").write_bytes(native)
    rust = fragment["rust_fragment"].encode()
    (root / "original_fragment.rs").write_bytes(rust)
    (root / "go_memory.rs").write_bytes(memory)
    harness = ("mod go_memory;\nmod original_fragment;\nfn main(){for &v in &[" +
               ",".join(str(v)+"u64" for v in values) +
               "]{println!(\"{} {}\",v,original_fragment::"+fragment["rust_symbol"]+"(v));}}\n").encode()
    (root / "main.rs").write_bytes(harness)
    rust_env = dict(os.environ)
    rust_env["PATH"] = os.pathsep.join(path for path in os.environ["PATH"].split(os.pathsep)
                                        if path and shutil.which("go", path=path) is None)
    need(shutil.which("go", path=rust_env["PATH"]) is None and
         shutil.which("cc", path=rust_env["PATH"]) is not None and
         shutil.which("ld", path=rust_env["PATH"]) is not None,
         "isolated Rust compiler/runtime require a Go-free PATH with actual linker tools")
    rust_profile = call([rustc, "--version"], root, rust_env, 30)
    rust_profile_receipt = save(rust_profile, root, "rust-profile")
    need(rust_profile.returncode == 0 and rust_profile.stdout.startswith(b"rustc 1.93.1 ") and not rust_profile.stderr,
         "different actual pinned Rust compiler")
    builds = {}
    observations = {}
    binaries = {}
    native_bin = root / "native"
    build = call([go, "build", "-trimpath", "-buildvcs=false", "-o", native_bin, root / "native.go"], root, env, 180)
    builds["native"] = save(build, root, "build-native")
    need(build.returncode == 0, "isolated exact native declaration build failed")
    physical(native_bin)
    binaries["native"] = {"sha256": sha(native_bin.read_bytes()), "bytes": native_bin.stat().st_size}
    for label, opt in (("debug", "0"), ("release", "3")):
        binary = root / ("rust-" + label)
        build = call([rustc, "--edition=2021", "-C", "opt-level=" + opt, "-o", binary, root / "main.rs"], root, rust_env, 180)
        builds[label] = save(build, root, "build-" + label)
        need(build.returncode == 0, "isolated generated original fragment Rust build failed: " + label)
        physical(binary)
        binaries[label] = {"sha256": sha(binary.read_bytes()), "bytes": binary.stat().st_size}
    for label, binary in (("native", native_bin), ("debug", root / "rust-debug"), ("release", root / "rust-release")):
        result = call([binary], root, None if label == "native" else rust_env, 60)
        observations[label] = save(result, root, label)
        need(result.returncode == 0 and result.stdout == expected and not result.stderr,
             "isolated original fragment parity differs: " + label)
    need((root / "original_fragment.rs").read_bytes() == rust and (root / "go_memory.rs").read_bytes() == memory and
         (root / "native.go").read_bytes() == native and (root / "main.rs").read_bytes() == harness and
         physical(source / ORIGINAL).read_bytes() == raw, "isolated parity source custody changed")
    for label, binary in (("native", native_bin), ("debug", root / "rust-debug"), ("release", root / "rust-release")):
        actual = physical(binary)
        need(actual.stat().st_size == binaries[label]["bytes"] and sha(actual.read_bytes()) == binaries[label]["sha256"],
             "isolated parity executable custody changed: " + label)
    return {"rows": len(values), "bytes": len(expected), "sha256": sha(expected), "builds": builds,
            "runs": observations, "binaries": binaries, "rust_profile": rust_profile_receipt, "native_declaration_sha256": sha(decl),
            "generated_fragment_sha256": sha(rust), "memory_runtime_sha256": sha(memory),
            "native_source_sha256": sha(native), "rust_harness_sha256": sha(harness),
            "original_package_startup_executed": False, "original_application_executed": False,
            "rust_build_and_run_go_free_path": True}


def verified_admission_counts(admission, selection, receipt, reject, memory):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
         admission.get("diagnostic_local_body") is True and admission.get("diagnostic_local_fragment") is True and
         not admission.get("diagnostic_fragment_only_stop") and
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
        row = checked_original_declaration(rows, receipt)
        if row is not None:
            observed["original_checked_only"] = {"id": row["id"], "go_file": row["go_file"],
                                                  "go_start": row["go_start"], "go_end": row["go_end"],
                                                  "status": row["status"]}
        observed["focused_source_calls"] = verified_focus(checked, receipt)
        if observed["focused_source_calls"]["complete"]:
            observed["focused_local_ir"] = verified_local_body(checked, receipt)
            need(observed["focused_local_ir"]["checked"], "actual original local IR incomplete")
            observed["focused_local_fragment"] = verified_fragment(checked, receipt, memory)
    return observed

def verified_compiler_refusal(diagnostics, reject, selection, receipt, report, memory):
    typed, digest = bounded_json(diagnostics, extent_report=report)
    report["diagnostics_sha256"] = digest
    report["compiler_stage"] = typed.get("stage")
    need(typed.get("schema") == "go2rust-typed-ir-diagnostics/v1" and
         typed.get("status") == "failed" and typed.get("scope") == "selected" and
         typed.get("normal_failure") == reject and typed.get("stage") == "source" and
         reject.get("code") == "typed-ir-source" and typed.get("archived_source_input") is None and
         isinstance(typed.get("archive_source_admission"), dict),
         "nonqualifying compiler stage or missing authenticated actual source admission")
    report["archive_admission"] = verified_admission_counts(typed["archive_source_admission"], selection, receipt, reject, memory)
    a = report["archive_admission"]
    need(a.get("preflight_refused") is True and a.get("diagnostic_roster_complete") is True and
         a.get("focused_source_calls", {}).get("complete") is True and a.get("focused_local_ir", {}).get("checked") is True and
         isinstance(a.get("focused_local_fragment"), dict),
         "actual original source did not produce complete verified local IR and separately rendered fragment")
    return a["focused_local_fragment"]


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

def verify_receipt_controls(proof, memory):
    # Synthetic envelope only; the actual source/IR and generated
    # fragment checks are separately required by the dedicated run.
    receipt = {"go_sha256": "file", "declaration_sha256": "decl"}
    decl = {"id": ORIGINAL_ID, "go_file": ORIGINAL, "go_start": DECL_START, "go_end": DECL_END,
            "go_sha256": "file", "declaration_sha256": "decl", "status": "source_checked_unprobed"}
    body = "pub fn s_1_g_uvarintEncodedLen() {\n// crate::go_memory\n// Slice::from_array(&(\n// let mut __rg_put_x =\n// __rg_put_buf.set(__rg_put_i,\n// __rg_put_buf.set(__rg_put_i,\n}\n"
    r = {"declaration": decl, "startup_authority": False, "application_authority": False,
         "stock_function": "encoding/binary.PutUvarint", "stock_signature": "synthetic signature",
         "stock_call_span": {"File": 1, "Start": ORIGINAL_CALL_START, "End": ORIGINAL_CALL_END},
         "source_call_sha256": sha(ORIGINAL_CALL_BYTES), "compiler_memory_runtime_sha256": sha(memory),
         "rust_fragment": body, "rust_sha256": sha(body.encode()), "rust_symbol": "s_1_g_uvarintEncodedLen"}
    owner = {"package": "treedb.dev/protocol/nativewire", "status": "source_typechecked", "declarations": [decl]}
    local = {"status": "local_ir_checked", "declaration": decl, "fragment": {"status": "fragment_rendered", "receipt": r}}
    focus = {"local_fragment_requested": True, "local_body": local}
    checked = {"packages": [owner], "focused_source_calls": focus}
    need(verified_fragment(checked, receipt, memory) == r, "valid synthetic fragment envelope control rejected")
    def must_refuse(changed, reason):
        altered = dict(local, fragment={"status": "fragment_rendered", "receipt": changed})
        try:
            verified_fragment(dict(checked, focused_source_calls=dict(focus, local_body=altered)), receipt, memory)
        except ProbeError:
            return True
        raise ProbeError("different synthetic fragment envelope accepted: " + reason)
    return {"fragment_digest": must_refuse(dict(r, rust_sha256="bad"), "fragment digest"),
            "startup_authority": must_refuse(dict(r, startup_authority=True), "startup authority"),
            "stock_source_span": must_refuse(dict(r, stock_call_span={"File": 1, "Start": ORIGINAL_CALL_START+1,
                                                                     "End": ORIGINAL_CALL_END}), "stock source span"),
            "memory_runtime_identity": must_refuse(dict(r, compiler_memory_runtime_sha256="bad"), "memory runtime")}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--rustc", required=True)
    parser.add_argument("--compiler-source-root", required=True)
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    rustc = physical(Path(args.rustc))
    compiler_source = physical(Path(args.compiler_source_root), directory=True)
    memory = under(compiler_source, "internal/compiler/runtime/go_memory.rs").read_bytes()
    need(git_blob(memory) == MEMORY_RUNTIME_BLOB, "different exact compiler memory runtime source")
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-nativewire-fragment-parity/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_application_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        report["receipt_controls"] = verify_receipt_controls(out, memory)
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        report["original"] = receipt
        report["reachability_additions"] = {WRAPPER: sha(WRAPPER_BYTES), COMMAND: sha(COMMAND_BYTES)}
        need(not (source / WRAPPER).exists() and not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        for path, data in ((WRAPPER, WRAPPER_BYTES), (COMMAND, COMMAND_BYTES)):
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-nativewire-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-nativewire-source-probe",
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
            fragment = verified_compiler_refusal(diagnostics, reject, report["selection"], receipt, report, memory)
            report["isolated_fragment_runtime"] = compare_isolated_fragment(source, go, rustc, env, out, receipt, fragment, memory)
            full_custody(source, receipt)
            need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
                 "selected original source changed during isolated declaration reference")
            report["outcome"] = "actual_original_fragment_isolated_native_rust_parity"
            exit_code = 0
            return exit_code
        raise ProbeError("ordinary project emission is not authorized by explicit private fragment observation")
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
                             if key not in ("module_failures", "package_refusal_groups", "focused_local_fragment")}
        if isinstance(admission.get("focused_local_fragment"), dict):
            admission_summary["focused_local_fragment"] = {k:v for k,v in admission["focused_local_fragment"].items() if k!="rust_fragment"}
        if admission:
            admission_summary["module_failure_records"] = len(admission.get("module_failures", []))
            admission_summary["package_refusal_group_records"] = len(admission.get("package_refusal_groups", []))
        print(json.dumps({"outcome": report["outcome"], "native_original_application_executed": False,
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
                          "isolated_fragment_runtime": report.get("isolated_fragment_runtime"),
                          "ordinary_original_application_emitted": False,
                          "selected_local_tree": report.get("selected_local_tree"),
                          "first_reject": summary_rejection(report),
                          "first_reason": summary_reason(report)}, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
