#!/usr/bin/env python3
"""Fresh pinned original nativewire source-only reachability observation."""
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
COMPILER_PARENT = "ef6929e0616d4ae0bbbb7181464dd4502baf2530"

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
    values, places, instructions, returns, calls = (local.get(k) for k in
        ("value_rows", "place_rows", "instruction_rows", "returns", "calls"))
    need(all(isinstance(x, list) for x in (values, places, instructions, returns, calls)) and
         0 < len(values) == local.get("values") <= 8192 and 0 < len(places) == local.get("places") <= 8192 and
         0 < len(instructions) == local.get("instructions") <= 8192 and 0 < local.get("blocks", 0) <= 256 and
         len(returns) == 1 and len(calls) == 1 and len(focus.get("sites") or []) == 1,
         "invalid complete verified local IR extent")
    value_by_id = {row["id"]: row for row in values}
    place_by_id = {row["id"]: row for row in places}
    need(set(value_by_id) == set(range(1, len(values)+1)) and set(place_by_id) == set(range(1, len(places)+1)),
         "different exact verified local IR value or place IDs")
    def source_span(row, start, end):
        span = row.get("span") or {}
        return span.get("known") is True and span.get("go_start") == start and span.get("go_end") == end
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
    sequence = (declare, zero_op, store, view_op, call_op)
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
            "startup_expanded": False, "emission_authority": False}

def verified_admission_counts(admission, selection, receipt, reject):
    need(admission.get("schema") == "go2rust-archive-source-admission/v1" and
         admission.get("source_preflight_complete") is True and
         admission.get("normal_failure") == reject.get("detail") and
         admission.get("archive_module_limit") == 24 and
         admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus") == ORIGINAL_ID and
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
        row = checked_original_declaration(rows, receipt)
        if row is not None:
            observed["original_checked_only"] = {"id": row["id"], "go_file": row["go_file"],
                                                  "go_start": row["go_start"], "go_end": row["go_end"],
                                                  "status": row["status"]}
        observed["focused_source_calls"] = verified_focus(checked, receipt)
        if observed["focused_source_calls"]["complete"]:
            observed["focused_local_ir"] = verified_local_body(checked, receipt)
    return observed

def exact_early_count_refusal(reject, selection):
    if reject.get("code") != "typed-ir-source" or reject.get("path") != "" or reject.get("line") != 0 or reject.get("column") != 0:
        return False
    rows, modules, packages = (selection["package_count"], selection["external_module_count"],
                               selection["external_package_rows"])
    detail = reject.get("detail")
    if rows > 512:
        return detail == "archived ordinary Go package inventory exceeds bound"
    if rows < 1 or modules < 1:
        return False
    if modules > 24:
        return detail == (f"archived source checker selected graph outside fixed admission limits "
                          f"(profile accepted=true; selected package rows={rows}, allowed 1..512; external module pins={modules}, allowed 1..24)")
    for pin in sorted(selection["external_pins"], key=lambda row: row["Path"]):
        count = len(pin["Packages"])
        if not 1 <= count <= 40:
            return detail == (f"expanded archived source module {pin['Path']} selected package rows={count}, allowed 1..40 "
                              f"(selected package rows={rows}; external module pins={modules})")
    return packages > 192 and detail == (f"expanded archived source selected external package rows={packages}, allowed 1..192 "
                                          f"(selected package rows={rows}; external module pins={modules})")

def verified_compiler_refusal(diagnostics, reject, selection, receipt, report):
    # Never classify an operational/publication failure as a source refusal.
    if reject.get("code") == "typed-ir-rust-source-map":
        report["compiler_stage"] = "unknown"
        if diagnostics.exists():
            typed, _ = bounded_json(diagnostics, extent_report=report)
            need(typed.get("schema") == "go2rust-typed-ir-diagnostics/v1" and typed.get("status") == "failed" and
                 typed.get("scope") == "selected" and typed.get("normal_failure") == reject and
                 isinstance(typed.get("stage"), str) and typed["stage"],
                 "source-map operational diagnostic does not bind actual rejection stage")
            report["compiler_stage"] = typed["stage"]
        raise ProbeError("compiler source-map operational failure is not a checked-source or IR refusal")
    if reject.get("code") == "typed-ir-publication":
        report["compiler_stage"] = "publication"
        if diagnostics.exists():
            typed, digest = bounded_json(diagnostics, extent_report=report)
            report["diagnostics_sha256"] = digest
            need(typed.get("schema") == "go2rust-typed-ir-diagnostics/v1" and typed.get("status") == "failed" and
                 typed.get("scope") == "selected" and typed.get("normal_failure") == reject and typed.get("stage") == "publication",
                 "publication diagnostic does not bind its actual rejection")
        raise ProbeError("compiler publication failure is not a checked-source refusal")
    if not diagnostics.exists():
        need(not diagnostics.is_symlink() and exact_early_count_refusal(reject, selection),
             "compiler rejection has no authenticated stage receipt")
        report["compiler_stage"] = "archive_admission_count"
        report["archive_admission"] = {"state": "count_refused_before_census"}
        return "ordinary_source_blocked"
    typed, digest = bounded_json(diagnostics, extent_report=report)
    report["diagnostics_sha256"] = digest
    need(typed.get("schema") == "go2rust-typed-ir-diagnostics/v1" and typed.get("status") == "failed" and
         typed.get("scope") == "selected" and typed.get("normal_failure") == reject,
         "compiler diagnostic stage does not bind the exact original rejection")
    stage = typed.get("stage")
    report["compiler_stage"] = stage
    need(stage in ("source", "graph", "lower", "interface", "stock", "providers", "verify", "emit"),
         "compiler diagnostic stage is outside checked-source/IR/emission refusal")
    admission = typed.get("archive_source_admission")
    checked_pin = typed.get("archived_source_input")
    if admission is not None:
        need(stage == "source" and reject.get("code") == "typed-ir-source" and checked_pin is None,
             "archive preflight census mixed with later compiler stage")
        report["archive_admission"] = verified_admission_counts(admission, selection, receipt, reject)
        focused = report["archive_admission"].get("focused_source_calls")
        if report["archive_admission"]["preflight_refused"]:
            need(focused is not None and focused["complete"],
                 "actual focused checked-source root census incomplete or unavailable")
            local = report["archive_admission"].get("focused_local_ir")
            need(local is not None and local["checked"], "actual original focused local typed IR was not verified")
        return "ordinary_source_blocked"
    if checked_pin is not None:
        verify_external_pins(checked_pin, selection, receipt, diagnostic=True)
        need(typed.get("archive_source_module_limit") == 24 and stage != "source",
             "checked graph receipt lacks the exact verified explicit profile or has an unexpected source-stage refusal")
        report["archive_admission"] = {"state": "independently_revalidated_checked_source", "archive_module_limit": 24}
        return "checked_source_then_compiler_refused"
    if stage == "source" and reject.get("code") == "typed-ir-source":
        need(exact_early_count_refusal(reject, selection),
             "non-count source-stage rejection lacks authenticated admission census or checked-source pins")
        report["archive_admission"] = {"state": "count_refused_before_census"}
        return "ordinary_source_blocked"
    raise ProbeError("later compiler rejection lacks an authenticated checked archive source receipt")

def external_source_inventory(selection):
    inventory = {}
    for row in selection["roster"]:
        if row["standard"] or row["main_module"]:
            continue
        module, version, package = row["module"], row["version"], row["import"]
        need(package == module or package.startswith(module + "/"), "selected external package outside its module")
        relative = package[len(module):].lstrip("/")
        need(not relative or all(part not in ("", ".", "..") for part in relative.split("/")),
             "noncanonical selected external package path")
        for name in row["go_files"]:
            need(Path(name).name == name and name.endswith(".go") and "\\" not in name,
                 "noncanonical selected external Go basename")
            member = "/".join(part for part in (relative, name) if part)
            logical = "@modules/" + module + "@" + version + "/" + member
            key = (package, logical)
            need(key not in inventory, "duplicate independently selected external source identity")
            inventory[key] = (module, version, member)
    need(bool(inventory), "empty independently selected external source inventory")
    return inventory

def verify_emitted_source_roster(rows, selection):
    expected = external_source_inventory(selection)
    need(isinstance(rows, list) and len(rows) == len(expected), "different emitted external source inventory length")
    actual = {}
    for row in rows:
        key = (row.get("Package"), row.get("Go"))
        digest = row.get("SHA256")
        need(key in expected and key not in actual and isinstance(digest, str) and re.fullmatch(r"[0-9a-f]{64}", digest),
             "different emitted external source identity or digest shape")
        actual[key] = digest
    need(set(actual) == set(expected), "incomplete emitted external source roster")
    return expected, actual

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
    # Pure local evidence controls, not original source or application runs.
    # Demonstrate the count-only exception and reject a lookalike envelope
    # or mismatched local source pin before accepting evidence.
    receipt = {"go_mod_sha256": "m", "go_sum_sha256": "s"}
    owner = {"Path": "example.test/owner", "Version": "v1.0.0", "Sum": "h1:x",
             "GoModSum": "h1:y", "Language": "1.26.3",
             "Packages": [f"example.test/owner/p{i}" for i in range(41)]}
    selection = {"package_count": 42, "external_module_count": 1, "external_package_rows": 41,
                 "external_pins": [owner], "local_source_pins": {"main.go": "good"}}
    pin = {"GoModSHA": "m", "GoSumSHA": "s", "Modules": [owner], "LocalSourceSHA": {"main.go": "good"}}
    verify_external_pins(pin, selection, receipt, diagnostic=True)
    file_selection = {"roster": [{"standard": False, "main_module": False, "import": "example.test/owner/p0",
                                  "module": "example.test/owner", "version": "v1.0.0", "go_files": ["value.go"]}],
                      "external_pins": [{"Path": "example.test/owner", "Version": "v1.0.0",
                                         "Sum": "h1:x", "GoModSum": "h1:y", "Language": "1.26.3",
                                         "Packages": ["example.test/owner/p0"]}]}
    file_row = {"package": "example.test/owner/p0", "module": "example.test/owner", "go_files": ["value.go"],
                "status": "source_preflight_checked"}
    compact_row = {"package": file_row["package"], "status": "source_typechecked", "declarations": [
        {"id": "checked", "status": "source_checked_unprobed"}]}
    compact_control = {"census_only": True, "diagnostic_roster_complete": True, "packages": [compact_row],
                       "typechecked_packages": 1, "checked_declarations": 1, "bodyless_declarations": 0}
    need(verify_compact_checked_census(compact_control, file_selection) == [compact_row], "compact receipt control not accepted")
    invalid_controls = ({ "packages": [] }, dict(compact_control, source_calls={}),
                        dict(compact_control, packages=[dict(compact_row, package="different")]),
                        dict(compact_control, checked_declarations=2))
    for invalid in invalid_controls:
        try:
            verify_compact_checked_census(invalid, file_selection)
        except ProbeError:
            pass
        else:
            raise ProbeError("invalid compact marker, graph, roster or total control was accepted")
    verify_admission_package_files([file_row], file_selection)
    try:
        verify_admission_package_files([dict(file_row, go_files=["different.go"])], file_selection)
    except ProbeError:
        pass
    else:
        raise ProbeError("altered external census GoFiles control was accepted")
    source_row = {"Package": "example.test/owner/p0", "Go": "@modules/example.test/owner@v1.0.0/p0/value.go",
                  "SHA256": "a" * 64}
    verify_emitted_source_roster([source_row], file_selection)
    try:
        verify_emitted_source_roster([dict(source_row, Go="@modules/example.test/owner@v1.0.0/p0/different.go")], file_selection)
    except ProbeError:
        pass
    else:
        raise ProbeError("altered emitted source roster control was accepted")
    try:
        verify_external_pins(dict(pin, LocalSourceSHA={"main.go": "different"}), selection, receipt, diagnostic=True)
    except ProbeError:
        pass
    else:
        raise ProbeError("local source pin mismatch control was accepted")
    # Exact count exceptions follow the actual decoder and canonical first
    # invalid owner ordering, not any later hypothetical count failure.
    decoder_count = {"code": "typed-ir-source", "path": "", "line": 0, "column": 0,
                     "detail": "archived ordinary Go package inventory exceeds bound"}
    need(exact_early_count_refusal(decoder_count, dict(selection, package_count=513)),
         "actual decoder row-bound control refused")
    ordered = []
    for owner_name, count_for_owner in (("a", 41), ("b", 41), ("c", 39), ("d", 39), ("e", 40)):
        module_path = "example.test/" + owner_name
        ordered.append({"Path": module_path, "Packages": [f"{module_path}/p{i}" for i in range(count_for_owner)]})
    multi_count = {"package_count": 201, "external_module_count": 5, "external_package_rows": 200,
                   "external_pins": list(reversed(ordered))}
    first_count = dict(decoder_count, detail="expanded archived source module example.test/a selected package rows=41, allowed 1..40 (selected package rows=201; external module pins=5)")
    later_count = dict(first_count, detail=first_count["detail"].replace("example.test/a", "example.test/b"))
    aggregate_count = dict(first_count, detail="expanded archived source selected external package rows=200, allowed 1..192 (selected package rows=201; external module pins=5)")
    need(exact_early_count_refusal(first_count, multi_count) and not exact_early_count_refusal(later_count, multi_count) and
         not exact_early_count_refusal(aggregate_count, multi_count), "different first canonical count-bound control")
    for missing in (None, {"diagnostic_roster_complete": False}):
        try:
            require_preflight_checked_census(missing, [], [{"status": "refused"}])
        except ProbeError:
            pass
        else:
            raise ProbeError("missing/incomplete preflight compact census accepted")
    original_control_receipt = {"go_sha256": "g", "declaration_sha256": "d"}
    original_control = {"id": ORIGINAL_ID, "go_file": ORIGINAL, "go_start": DECL_START, "go_end": DECL_END,
                        "go_sha256": "g", "declaration_sha256": "d", "status": "source_checked_unprobed", "generic": False}
    original_owner = {"package": "treedb.dev/protocol/nativewire", "status": "source_typechecked", "declarations": [original_control]}
    need(checked_original_declaration([original_owner], original_control_receipt) == original_control,
         "canonical checked original control refused")
    for altered_original in (dict(original_owner, declarations=[]),
                             dict(original_owner, declarations=[dict(original_control, id="different")])):
        try:
            checked_original_declaration([altered_original], original_control_receipt)
        except ProbeError:
            pass
        else:
            raise ProbeError("missing or wrong canonical checked original control accepted")
    focus_site = {"owner": ORIGINAL_ID, "kind": "opaque_callable", "invocation": "call", "target_package": "encoding/binary",
                  "target_name": "PutUvarint", "go_file": ORIGINAL, "go_sha256": "g",
                  "go_start": ORIGINAL_CALL_START, "go_end": ORIGINAL_CALL_END, "call_sha256": sha(ORIGINAL_CALL_BYTES)}
    focus_receipt = {"schema": "go2rust-archive-diagnostic-focused-source-calls/v1", "root": ORIGINAL_ID,
                     "complete_direct_static_census": True, "status": "complete_static_census", "local_body_requested": True,
                     "bodies": [original_control], "sites": [{"site": focus_site, "boundary": "opaque_package"}],
                     "indexed_owners": 1, "indexed_declarations": 1, "visited_nodes": 1}
    need(verified_focus({"focused_source_calls": focus_receipt, "packages": [original_owner]}, original_control_receipt)["complete"],
         "exact checked focused control refused")
    invalid_focus = dict(focus_receipt, sites=[{"site": dict(focus_site, target_name="Different"), "boundary": "opaque_package"}])
    try:
        verified_focus({"focused_source_calls": invalid_focus, "packages": [original_owner]}, original_control_receipt)
    except ProbeError:
        pass
    else:
        raise ProbeError("wrong focused stock identity accepted")
    try:
        verified_focus({"focused_source_calls": dict(focus_receipt, bodies=[dict(original_control, body_sha256="different")]),
                        "packages": [original_owner]}, original_control_receipt)
    except ProbeError:
        pass
    else:
        raise ProbeError("focused full checked body row mismatch accepted")
    # Neutral receipt-only local SSA witness. It exercises the evaluator
    # without executing the original or any generated application.
    view_span = {"known": True, "go_start": ORIGINAL_VIEW_START, "go_end": ORIGINAL_VIEW_END}
    call_span = {"known": True, "go_start": ORIGINAL_CALL_START, "go_end": ORIGINAL_CALL_END}
    def instruction(index, op, **kwargs):
        return dict({"block": 1, "index": index, "op": op, "inputs": [], "results": [], "places": []}, **kwargs)
    local_control = {"schema": "go2rust-archive-diagnostic-focused-local-ir/v1", "root": ORIGINAL_ID,
        "status": "local_ir_checked", "declaration": original_control, "startup_expanded": False, "emission_authority": False,
        "blocks": 1, "instructions": 6, "values": 4, "places": 1,
        "operations": {"declare": 1, "zero": 1, "store": 1, "slice_view": 1, "load": 1, "call": 1},
        "value_rows": [{"id": 1, "type": "[10]byte"}, {"id": 2, "type": "[]byte"},
                       {"id": 3, "type": "uint64"}, {"id": 4, "type": "int"}],
        "place_rows": [{"id": 1, "kind": "symbol", "type": "[10]byte", "name": "buf", "array_length": 10, "symbol": 2}],
        "instruction_rows": [instruction(0, "declare", symbol=2), instruction(1, "zero", type="[10]byte", results=[1]),
                             instruction(2, "store", inputs=[1], places=[1]),
                             instruction(3, "slice_view", places=[1], results=[2], bound_mask=0, span=view_span),
                             instruction(4, "load", results=[3]), instruction(5, "call", inputs=[2,3], results=[4], span=call_span)],
        "returns": [{"block": 1, "inputs": [4], "use_result_slots": False}],
        "calls": [{"site": focus_site, "signature": "func([]byte, uint64) int",
                   "input_types": ["[]byte", "uint64"], "result_types": ["int"]}]}
    local_focus = dict(focus_receipt, local_body=local_control)
    need(verified_local_body({"focused_source_calls": local_focus, "packages": [original_owner]}, original_control_receipt)["checked"],
         "exact neutral local SSA linkage control refused")
    altered_ins = list(local_control["instruction_rows"])
    altered_ins[5] = dict(altered_ins[5], inputs=[1,3])
    try:
        verified_local_body({"focused_source_calls": dict(local_focus, local_body=dict(local_control, instruction_rows=altered_ins)),
                              "packages": [original_owner]}, original_control_receipt)
    except ProbeError:
        pass
    else:
        raise ProbeError("wrong local array-to-stock call SSA linkage accepted")
    oversized = "x" * 2049
    summary_control = {"outcome": "ordinary_source_blocked", "first_reason": oversized,
                       "first_reject": dict(decoder_count, detail=oversized)}
    need(summary_reason(summary_control) == {"bytes": 2049, "sha256": sha(oversized.encode()), "omitted": True} and
         "detail" not in summary_rejection(summary_control), "unbounded duplicate rejection summary control")
    path = proof / "receipt-control.json"
    count = {"code": "typed-ir-source", "path": "", "line": 0, "column": 0,
             "detail": "expanded archived source module example.test/owner selected package rows=41, allowed 1..40 (selected package rows=42; external module pins=1)"}
    bad = dict(count, detail="unverified archive source failure")
    envelope = {"schema": "go2rust-typed-ir-diagnostics/v1", "status": "failed",
                "scope": "selected", "stage": "source", "normal_failure": count}
    try:
        path.write_text(json.dumps(envelope))
        result = {}
        need(verified_compiler_refusal(path, count, selection, receipt, result) == "ordinary_source_blocked" and
             result["archive_admission"]["state"] == "count_refused_before_census", "exact count control was not accepted")
        path.write_text(json.dumps(dict(envelope, normal_failure=bad)))
        try:
            verified_compiler_refusal(path, bad, selection, receipt, {})
        except ProbeError:
            pass
        else:
            raise ProbeError("non-count unverified source-stage control was accepted")
        path.write_text(json.dumps(dict(envelope, stage="lower", normal_failure=bad, archived_source_input=pin)))
        try:
            verified_compiler_refusal(path, bad, selection, receipt, {})
        except ProbeError:
            pass
        else:
            raise ProbeError("downstream missing verified profile control was accepted")
        source_map = dict(bad, code="typed-ir-rust-source-map")
        path.write_text(json.dumps(dict(envelope, stage="emit", normal_failure=source_map, archived_source_input=pin,
                                        archive_source_module_limit=24)))
        source_map_summary = {}
        try:
            verified_compiler_refusal(path, source_map, selection, receipt, source_map_summary)
        except ProbeError:
            need(source_map_summary.get("compiler_stage") == "emit", "actual source-map stage not preserved")
        else:
            raise ProbeError("source-map operational failure accepted as checked compiler refusal")
        path.unlink()
        source_map_summary = {}
        try:
            verified_compiler_refusal(path, source_map, selection, receipt, source_map_summary)
        except ProbeError:
            need(source_map_summary.get("compiler_stage") == "unknown", "missing source-map stage invented")
        else:
            raise ProbeError("unbound source-map failure accepted as checked compiler refusal")
    finally:
        path.unlink(missing_ok=True)
    # A separate tiny legitimate local ZIP proves the success-only
    # selected-member receipt check and a digest-only mismatch, without
    # downloading, extracting or executing any application input.
    control_cache = proof / "receipt-control-cache"
    need(not control_cache.exists() and not control_cache.is_symlink(), "receipt control cache is not fresh")
    archive_path = control_cache / "cache" / "download" / "example.test" / "owner" / "@v" / "v1.0.0.zip"
    archive_path.parent.mkdir(parents=True)
    member_bytes = b"package p0\n"
    member_row = dict(source_row, SHA256=sha(member_bytes))
    cache_receipts = [{"path": "example.test/owner", "version": "v1.0.0", "sum": "h1:x",
                       "go_mod_sum": "h1:y", "zip_relative": archive_path.relative_to(control_cache).as_posix()}]
    try:
        with zipfile.ZipFile(archive_path, "w", compression=zipfile.ZIP_STORED) as archive:
            archive.writestr("example.test/owner@v1.0.0/p0/value.go", member_bytes)
        need(verified_emitted_member_digests([member_row], file_selection, control_cache, cache_receipts) == 1,
             "exact selected member digest control was not accepted")
        try:
            verified_emitted_member_digests([dict(member_row, SHA256="a" * 64)], file_selection, control_cache, cache_receipts)
        except ProbeError:
            pass
        else:
            raise ProbeError("altered emitted selected member digest control was accepted")
    finally:
        shutil.rmtree(control_cache)
    # Independent local Git source custody witness on tiny authored files,
    # separate from the unchanged pinned original checkout and its wrapper.
    local_tree = proof / "receipt-local-tree"
    need(not local_tree.exists() and not local_tree.is_symlink(), "local Git receipt witness is not fresh")
    local_tree.mkdir()
    try:
        git(local_tree, "init", "-q")
        tracked_bytes = b"package p\n"
        ignored_bytes = b"package p // ignored\n"
        (local_tree / "value.go").write_bytes(tracked_bytes)
        (local_tree / ".gitignore").write_text("ignored.go\n")
        (local_tree / "ignored.go").write_bytes(ignored_bytes)
        git(local_tree, "add", "value.go", ".gitignore")
        git(local_tree, "-c", "user.name=Receipt witness", "-c", "user.email=receipt@example.test", "commit", "-qm", "authored neutral source")
        exact_tree = git(local_tree, "rev-parse", "HEAD").strip().decode("ascii")
        tracked = {"value.go": sha(tracked_bytes)}
        need(verify_selected_local_tree(local_tree, tracked, tree=exact_tree, additions={})["tracked_files"] == 1,
             "exact neutral pinned regular local blob control refused")
        try:
            verify_selected_local_tree(local_tree, dict(tracked, **{"ignored.go": sha(ignored_bytes)}), tree=exact_tree, additions={})
        except ProbeError:
            pass
        else:
            raise ProbeError("ignored selected local file outside pinned Git tree accepted")
        (local_tree / "value.go").write_bytes(b"package q\n")
        try:
            verify_selected_local_tree(local_tree, {"value.go": sha(b"package q\n")}, tree=exact_tree, additions={})
        except ProbeError:
            pass
        else:
            raise ProbeError("changed selected local file bytes accepted under pinned Git tree")
    finally:
        shutil.rmtree(local_tree)
    return {"exact_count_exception": True, "noncount_without_census_refused": True,
            "first_decoder_owner_aggregate_count_order": True, "missing_preflight_census_refused": True,
            "missing_wrong_canonical_original_refused": True, "wrong_focused_stock_identity_refused": True,
            "full_checked_focus_body_mismatch_refused": True, "wrong_local_ssa_linkage_refused": True,
            "bounded_rejection_summary": True, "source_map_setup_not_compiler_refusal": True,
            "ignored_changed_local_git_blob_refused": True,
            "invalid_compact_marker_graph_roster_total_refused": True,
            "local_source_pin_mismatch_refused": True, "downstream_missing_profile_refused": True,
            "altered_external_census_gofiles_refused": True, "altered_emitted_source_roster_refused": True,
            "emitted_member_digest_mismatch_refused": True}

def verified_emitted_member_digests(rows, selection, cache, cache_receipts):
    # Only a successful compiler emission reaches this independent evidence
    # check, and the exact module pins have already been compared. Read
    # selected members from the same private pinned archive cache, without
    # extracting anything or establishing a new source/provider route.
    expected, actual = verify_emitted_source_roster(rows, selection)
    by_module = {}
    for key, (module, version, member) in expected.items():
        by_module.setdefault((module, version), []).append((key, member))
    cache = physical(cache, directory=True)
    selected_pins = {(pin["Path"], pin["Version"]): pin for pin in selection["external_pins"]}
    downloaded = {}
    for row in cache_receipts:
        key = (row["path"], row["version"])
        if key not in selected_pins:
            continue
        pin = selected_pins[key]
        need(key not in downloaded and row.get("sum") == pin["Sum"] and row.get("go_mod_sum") == pin["GoModSum"] and
             isinstance(row.get("zip_relative"), str) and row["zip_relative"],
             "missing exact ordinarily downloaded pinned ZIP receipt")
        downloaded[key] = row["zip_relative"]
    zip_remaining = 8 * 500 * 1024 * 1024
    central_remaining = 8 * 32 * 1024 * 1024
    selected_compressed_remaining = 8 * 500 * 1024 * 1024
    selected_remaining = 64 * 1024 * 1024
    for (module, version), members in sorted(by_module.items()):
        need((module, version) in downloaded, "missing selected pinned cache ZIP receipt")
        # Use the actual Go download receipt, not a guessed filename:
        # Go's cache may escape module path/version case. The receipt is
        # scoped to this exact pinned owner and private physical cache.
        path = under(cache, downloaded[(module, version)])
        with path.open("rb") as handle:
            before = os.fstat(handle.fileno())
            need(stat.S_ISREG(before.st_mode) and 22 <= before.st_size <= 500 * 1024 * 1024 and
                 before.st_size <= zip_remaining, "pinned archive exceeds bounded source receipt extent")
            zip_remaining -= before.st_size
            # This is only the fixed EOCD/central size/count precheck needed
            # to bound Python's metadata allocation, not an independent
            # archive admission or replacement for compiler authentication.
            handle.seek(-22, os.SEEK_END)
            end = handle.read(22)
            need(len(end) == 22, "missing bounded pinned archive end record")
            sig, disk, start_disk, disk_count, total_count, central_size, central_offset, comment = struct.unpack("<4s4H2LH", end)
            need(sig == b"PK\x05\x06" and disk == 0 and start_disk == 0 and disk_count == total_count and
                 total_count <= 4096 and central_size <= 32 * 1024 * 1024 and comment == 0 and
                 central_offset + central_size == before.st_size - 22 and central_size <= central_remaining,
                 "different bounded pinned archive metadata")
            central_remaining -= central_size
            if before.st_size >= 42:
                handle.seek(-42, os.SEEK_END)
                need(handle.read(4) != b"PK\x06\x07", "unsupported ZIP64 metadata in pinned source receipt")
            # Verify only central record extents/count before zipfile's
            # index allocation. The compiler already authenticated ZIP H1,
            # package and cache custody; this does not replace that gate.
            handle.seek(central_offset)
            remaining = central_size
            for _ in range(total_count):
                header = handle.read(46)
                need(len(header) == 46 and header[:4] == b"PK\x01\x02", "different pinned central record")
                name_len, extra_len, comment_len = struct.unpack_from("<3H", header, 28)
                record = 46 + name_len + extra_len + comment_len
                need(0 < name_len <= 4096 and record <= remaining and
                     struct.unpack_from("<H", header, 34)[0] == 0 and
                     all(struct.unpack_from("<L", header, offset)[0] != 0xffffffff for offset in (20, 24, 42)),
                     "invalid bounded pinned central record")
                handle.seek(record - 46, os.SEEK_CUR)
                remaining -= record
            need(remaining == 0, "different pinned central record count")
            with zipfile.ZipFile(handle) as archive:
                infos = archive.infolist()
                need(len(infos) == total_count, "different pinned archive member count")
                by_name = {}
                for info in infos:
                    need(info.filename not in by_name, "duplicate pinned archive member identity")
                    by_name[info.filename] = info
                for key, member in members:
                    name = module + "@" + version + "/" + member
                    info = by_name.get(name)
                    need(info is not None and not info.is_dir() and stat.S_IFMT(info.external_attr >> 16) in (0, stat.S_IFREG) and
                         0 <= info.file_size <= 8 * 1024 * 1024 and info.file_size + 1 <= selected_remaining and
                         0 <= info.header_offset < central_offset and
                         0 <= info.compress_size <= min(before.st_size, selected_compressed_remaining),
                         "missing or oversized selected pinned archive Go member")
                    selected_remaining -= info.file_size + 1
                    selected_compressed_remaining -= info.compress_size
                    with archive.open(info) as source_file:
                        raw = source_file.read(info.file_size + 1)
                    need(len(raw) == info.file_size and sha(raw) == actual[key], "emitted source digest differs from selected pinned archive member")
            after = os.fstat(handle.fileno())
            named = path.stat(follow_symlinks=False)
            need(all(getattr(before, field) == getattr(after, field) == getattr(named, field)
                     for field in ("st_dev", "st_ino", "st_size", "st_mtime_ns")),
                 "pinned archive changed during emitted source receipt validation")
    return len(actual)

def verified_emitted_archive(project, selection, receipt, proof, cache, cache_receipts):
    path = under(project, "go2rust-ordinary-archive-source.json")
    row, digest = bounded_json(path)
    need(row.get("Schema") == "go2rust-ordinary-archive-source/v1" and
         row.get("ArchiveSourceModuleLimit") == 24, "emitted archive receipt has a different source profile")
    verify_external_pins(row, selection, receipt)
    sources = verified_emitted_member_digests(row.get("Sources"), selection, cache, cache_receipts)
    with path.open("rb") as handle:
        raw = handle.read(64 * 1024 * 1024 + 1)
    need(len(raw) <= 64 * 1024 * 1024 and sha(raw) == digest, "emitted archive receipt changed before custody copy")
    (proof / "archive-source-receipt.json").write_bytes(raw)
    return {"state": "checked_archive_source_receipt", "receipt_sha256": digest,
            "verified_selected_external_source_members": sources}

def matched_original_map(source, project, receipt, proof):
    map_file = under(project, "go2rust-rust-source-map.json")
    mapping = json.loads(map_file.read_bytes())
    need(mapping.get("schema") == "go2rust-rust-source-map/v1", "different ordinary source-map schema")
    original = physical(source / ORIGINAL)
    wrapper = physical(source / WRAPPER)
    matches = {"original": [], "wrapper": []}
    for file in mapping.get("files", []):
        data = None
        for row in file.get("ranges", []):
            raw_go = Path(row["go_file"])
            candidate = raw_go if raw_go.is_absolute() else source / raw_go
            if candidate not in (original, wrapper):
                continue
            go_path = physical(candidate)
            if data is None:
                path = under(project, file["path"])
                data = path.read_bytes()
                need(sha(data) == file["sha256"], "physical Rust source-map file digest mismatch")
            if row.get("ownership") != "generated_body":
                continue
            if go_path == original and (row.get("go_start"), row.get("go_end")) != (DECL_START, DECL_END):
                continue
            if go_path == original:
                need(row.get("go_sha256") == receipt["go_sha256"], "wrong original Go source-map digest")
                key = "original"
            else:
                need(row.get("go_sha256") == sha(WRAPPER_BYTES), "wrong wrapper Go source-map digest")
                key = "wrapper"
            a, b = row["rust_start"], row["rust_end"]
            need(isinstance(a, int) and isinstance(b, int) and 0 <= a < b <= len(data),
                 "invalid physical generated Rust function interval")
            need(isinstance(row.get("declaration_id"), str) and row["declaration_id"], "missing actual declaration ID")
            matches[key].append((row, file["path"], data[a:b]))
    need(len(matches["original"]) == 1 and len(matches["wrapper"]) == 1,
         "missing/nonunique actual original and wrapper emitted function ranges")
    row, path, body = matches["original"][0]
    wr, wp, wrapper_body = matches["wrapper"][0]
    symbol = re.findall(rb"\bpub fn (s_[0-9]+_g_uvarintEncodedLen)\(", body)
    need(len(symbol) == 1 and b"Slice::from_array(&(" in body and
         b"__rg_put_buf.set(__rg_put_i," in body and b"__rg_put_x >>= 7" in body,
         "missing actual original fixed-array Put Rust body")
    need(wrapper_body.count(symbol[0] + b"(") == 1, "missing actual wrapper-to-original generated call")
    (proof / "original-body.rs").write_bytes(body)
    (proof / "wrapper-body.rs").write_bytes(wrapper_body)
    (proof / "source-map.json").write_bytes(map_file.read_bytes())
    return {"original": row, "original_rust_path": path, "original_rust_sha256": sha(body),
            "wrapper": wr, "wrapper_rust_path": wp, "wrapper_rust_sha256": sha(wrapper_body)}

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
    report = {"schema": "rg-fresh-original-nativewire-source-probe/v1",
              "compiler_parent": COMPILER_PARENT, "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        report["receipt_controls"] = verify_receipt_controls(out)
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
            report["outcome"] = verified_compiler_refusal(diagnostics, reject, report["selection"], receipt, report)
            exit_code = 0
            return exit_code
        physical(project, directory=True)
        under(project, "Cargo.toml")
        report["archive_admission"] = verified_emitted_archive(project, report["selection"], receipt, out, Path(env["GOMODCACHE"]), report["cache_modules"])
        report["compiler_stage"] = "source_emission"
        report["generated_original"] = matched_original_map(source, project, receipt, out)
        report["outcome"] = "ordinary_generated_original_source"
        exit_code = 0
        return exit_code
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
        print(json.dumps({"outcome": report["outcome"], "native_original_executed": False,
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
