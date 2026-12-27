#!/usr/bin/env python3
"""Fresh actual original setKey source and private formal receiver mutation."""
import argparse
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

PIN="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL="internal/tree/iterator.go"
ORIGINAL_BLOB="0daf56a8bc0835e5df32a244012a0c8a42bc054b"
DECL_START,DECL_END=5566,5823
DECL_SHA="bd031243989992901ef177fe4201a470c96aed1325b899366414d98b0e7824e4"
BODY_SHA="f3fb02f4d247568f4939edd98dcd7ae3217748c4bfc5b89051d55ab1220d9fb0"
MOD_BLOB="01d10380cb96f256d108836a4a5dce102752068d"
SUM_BLOB="fe7fef4db2959524b6e3cd89c721a31c540924ea"
ORIGINAL_ID="go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.setKey"
OWNER="treedb.dev/internal/tree"
RECEIVER=OWNER+".combinedLeafKeyState"
SIGNATURE="func(index uint16, key []byte, flags byte, keyStart int, keyEnd int, inScratch bool)"
COMMAND="cmd/rg-iterator-setkey-source-probe/main.go"
COMMAND_BYTES=b"""package main

import "treedb.dev/internal/tree"

var _ = (*tree.Iterator).Next

func main() {}
"""
ADDITIONS={COMMAND:COMMAND_BYTES}
STATUS=b"?? "+COMMAND.encode()+b"\n"
SITES=[]
FORMALS=[("index","uint16"),("key","[]byte"),("flags","byte"),("keyStart","int"),("keyEnd","int"),("inScratch","bool")]
# Actual assignment, selector and RHS byte intervals from the pinned source.
WRITES=[
    ("index",15,"uint16",0,(5687,5702),(5687,5694),(5697,5702),b"s.index = index"),
    ("key",13,"[]byte",1,(5704,5715),(5704,5709),(5712,5715),b"s.key = key"),
    ("flags",14,"byte",2,(5717,5732),(5717,5724),(5727,5732),b"s.flags = flags"),
    ("keyValid",16,"bool",None,(5734,5751),(5734,5744),(5747,5751),b"s.keyValid = true"),
    ("keyStart",17,"int",3,(5753,5774),(5753,5763),(5766,5774),b"s.keyStart = keyStart"),
    ("keyEnd",18,"int",4,(5776,5793),(5776,5784),(5787,5793),b"s.keyEnd = keyEnd"),
    ("keyInScratch",10,"bool",5,(5795,5821),(5795,5809),(5812,5821),b"s.keyInScratch = inScratch"),
]
RECORD_PINS={
    "treedb.dev/internal/tree.combinedLeafKeyState":("internal/tree/iterator.go","0daf56a8bc0835e5df32a244012a0c8a42bc054b",2532,2931),
    "treedb.dev/engine/page.ChildRef":("engine/page/child_ref.go","b67896ef0819271935013d5bd0bf0ca0c1935eeb",1278,1348),
    "treedb.dev/engine/page.LogRecordRef":("engine/page/child_ref.go","b67896ef0819271935013d5bd0bf0ca0c1935eeb",781,1035),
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
    mod=physical(source/"go.mod").read_bytes()
    summ=physical(source/"go.sum").read_bytes()
    need(len(data)==53600 and git_blob(data)==ORIGINAL_BLOB and git_blob(mod)==MOD_BLOB and git_blob(summ)==SUM_BLOB,
         "different exact original source/module bytes")
    decl=data[DECL_START:DECL_END]
    need(sha(decl)==DECL_SHA and sha(decl[decl.index(b"{"):])==BODY_SHA,"different exact pinned original method body")
    need(all(data[start:end]==body for start,end,body in SITES),"different exact original call bytes")
    need(git(source,"status","--porcelain=v1","--untracked-files=all") in (b"",STATUS),"unexpected original checkout changes")
    return {"commit":PIN,"tree":TREE,"go_file":ORIGINAL,"go_blob":ORIGINAL_BLOB,"go_sha256":sha(data),
            "go_start":DECL_START,"go_end":DECL_END,"declaration_sha256":sha(data[DECL_START:DECL_END]),
            "body_sha256":BODY_SHA,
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
    native = by.get("treedb.dev/internal/tree")
    entry = by.get("treedb.dev/cmd/rg-iterator-setkey-source-probe")
    need(native is not None and entry is not None, "missing actual original/selector package")
    for row, directory in ((native, "internal/tree"), (entry, "cmd/rg-iterator-setkey-source-probe")):
        need(physical(Path(row["Dir"]), directory=True) == source / directory, "wrong selected source directory")
        module = row.get("Module") or {}
        need(module.get("Main") is True and module.get("Path") == "treedb.dev" and
             physical(Path(module["Dir"]), directory=True) == source, "wrong selected main module")
    tree_go_files = native.get("GoFiles") or []
    need("iterator.go" in tree_go_files, "actual original declaration file not selected")
    node=by.get("treedb.dev/internal/node")
    need(node is not None and "leaf.go" in node.get("GoFiles",[]) and tree_go_files==sorted(tree_go_files) and
         node["GoFiles"]==sorted(node["GoFiles"]),"different selected checked named-method file order")
    need(entry.get("Name") == "main" and entry.get("GoFiles") == ["main.go"], "different selected command source")
    need("treedb.dev/internal/tree" in (entry.get("Imports") or []), "missing actual wrapper import")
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
            "tree_go_files": tree_go_files, "roster": roster}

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


def expected_record(source,name):
    need(name in RECORD_PINS,"unexpected actual complete nominal record")
    path,blob,start,end=RECORD_PINS[name]
    raw=under(source,path).read_bytes()
    need(git_blob(raw)==blob and raw[start-6:start]==b"\ntype " and
         raw[start:end].startswith(name.rsplit(".",1)[1].encode()+b" struct {") and raw[end-1:end+1]==b"}\n",
         "different pinned original TypeSpec identity")
    owner=name.rsplit(".",1)[0]
    aliases={"page":"treedb.dev/engine/page"}
    def qualify(m):
        value=m.group()
        if value in ("bool","byte","int","uint16","uint32","uint64"):return value
        if "." in value:
            pkg,local=value.split(".",1);need(pkg in aliases,"unexpected exact source type qualifier")
            return aliases[pkg]+"."+local
        return owner+"."+value
    fields=[]
    for line in raw[start:end].decode().splitlines()[1:-1]:
        line=line.split("//",1)[0].strip()
        if not line:continue
        a,b=line.split(None,1)
        need(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",a) and re.fullmatch(r"[\[\]*A-Za-z_0-9.]+",b),
             "different exact direct source field syntax")
        fields.append((a,re.sub(r"[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)?",qualify,b)))
    return fields,{"go_type":name,"go_file":path,"go_sha256":sha(raw),"go_start":start,"go_end":end,"declaration_sha256":sha(raw[start:end])}

def verify_original_declaration(rows,receipt):
    owners=[r for r in rows if r["package"]==OWNER and r["status"]=="source_typechecked"]
    need(len(owners)==1,"missing actual checked source owner")
    found=[r for r in owners[0]["declarations"] if r["id"]==ORIGINAL_ID]
    need(len(found)==1,"missing unique original setKey declaration")
    row=found[0]
    need(row["go_file"]==ORIGINAL and row["go_start"]==DECL_START and row["go_end"]==DECL_END and
        row["go_sha256"]==receipt["go_sha256"] and row["declaration_sha256"]==DECL_SHA and row["body_sha256"]==BODY_SHA and
        row["go_signature"]==SIGNATURE and row["role"]=="method" and row["generic"] is False and row["status"]=="source_checked_unprobed",
        "different actual pinned original setKey declaration/body/signature")
    return row

def span(a):
    return {"known":True,"go_start":a[0],"go_end":a[1]}

def verify_formal_fragment(source,local,root):
    need(local["status"]=="local_ir_checked" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
         local["startup_expanded"] is False and local["emission_authority"] is False and local["calls"]==[] and
         not local.get("method_mutation") and not local.get("method_closure") and not local.get("endian_append") and
         not local.get("returned_receiver_descriptors") and not local.get("branches") and not local.get("jumps") and
         local["blocks"]==1 and local["receiver"]["type"]=="*"+RECEIVER,
         "different actual whole checked private formal receiver method frame")
    formals=local["formal_rows"]
    need([(r["name"],r["type"]) for r in formals]==FORMALS and [r["index"] for r in formals]==list(range(6)) and
         len({r["symbol"] for r in formals})==6,"different actual checked sampled method formals")
    ir=local["instruction_rows"];values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    ins={(r["block"],r["index"]):r for r in ir}
    need(len(ins)==local["instructions"]==len(ir) and len(values)==local["values"] and len(places)==local["places"] and
         len(ir)<=32 and all(r["block"]==1 for r in ir),"different actual complete private method physical rows")
    ops={}
    for row in ir:ops[row["op"]]=ops.get(row["op"],0)+1
    need(ops==local["operations"] and set(ops)<={"load","store","const","convert"} and
        ops.get("load")==13 and ops.get("store")==7 and ops.get("const")==1 and ops.get("convert",0)<=1,
        "different actual sampled formal mutation operation roster")
    need(len(local["returns"])==1 and local["returns"][0]["block"]==1 and local["returns"][0]["inputs"]==[] and
         local["returns"][0]["use_result_slots"] is False,"different actual implicit void terminal")
    report=local["formal_receiver_mutation"]
    need(report["schema"]=="go2rust-archive-diagnostic-focused-formal-receiver-mutation/v1" and
        report["nonnil_receiver_required"] is True and report["final_return_block"]==1 and
        report["startup_authority"] is False and report["ownership_authority"] is False and report["emission_authority"] is False and
        len(report["writes"])==7,"different exact bounded formal mutation report")
    producers={}
    for row in ir:
        for v in row["results"]:
            need(v not in producers and v in values,"different actual unique value producer")
            producers[v]=row
    all_field_places={i for i,p in places.items() if p["kind"]=="field"}
    seen=set();prior=-1
    for actual,(name,ordinal,typ,formal,assignment,destination,rhs,_) in zip(report["writes"],WRITES):
        op=ins[(actual["store_block"],actual["store_index"])]
        place=places[actual["destination_place"]];receiver=producers[actual["receiver_value"]]
        parent=places[place["parent"]]
        need(actual["field"]==name and actual["field_ordinal"]==ordinal and actual["go_type"]==typ and
            actual["source"]==span(assignment) and actual["destination"]==span(destination) and actual["rhs"]==span(rhs) and
            place["kind"]=="field" and place["field_path"]==[ordinal] and place["type"]==typ and place["span"]==actual["destination"] and
            parent["kind"]=="deref" and parent["base"]==actual["receiver_value"] and receiver["op"]=="load" and
            len(receiver["places"])==1 and places[receiver["places"][0]]["symbol"]==local["receiver"]["symbol"] and
            op["op"]=="store" and op["span"]==actual["source"] and op["inputs"]==[actual["stored_value"]] and
            op["places"]==[actual["destination_place"]] and receiver["index"]>prior and
            actual["destination_place"] not in seen and values[actual["stored_value"]]["type"]==typ,
            "different actual checked source field receiver/destination/order")
        sampled=producers[actual["sampled_value"]]
        need(receiver["index"]<sampled["index"]<op["index"] and sampled["span"]==actual["rhs"],
            "different actual sampled RHS operand order")
        if formal is not None:
            formal_place=places[actual["formal_place"]]
            need(actual["kind"]=="sampled_formal" and actual["formal_index"]==formal and
                actual["formal_symbol"]==formals[formal]["symbol"] and formal_place["kind"]=="symbol" and
                formal_place["symbol"]==formals[formal]["symbol"] and formal_place["span"]==actual["rhs"] and
                formal_place["type"]==typ and sampled["op"]=="load" and sampled["places"]==[actual["formal_place"]] and
                sampled["results"]==[actual["stored_value"]] and actual["sampled_value"]==actual["stored_value"] and
                actual["retains_sampled_slice_descriptor"]==(formal==1),"different exact original sampled formal or retained descriptor")
        else:
            need(actual["kind"]=="canonical_boolean_constant" and actual["boolean"] is True and actual.get("formal_index") is None and
                not actual["retains_sampled_slice_descriptor"] and sampled["op"]=="const" and sampled["scalar_constant"]=="true",
                "different exact original canonical true source")
            if actual["sampled_value"]!=actual["stored_value"]:
                converted=producers[actual["stored_value"]]
                need(converted["op"]=="convert" and converted["inputs"]==[actual["sampled_value"]] and
                    converted["span"]==actual["source"] and sampled["index"]<converted["index"]<op["index"],"different sampled canonical bool conversion")
        seen.add(actual["destination_place"]);prior=op["index"]
    need(seen==all_field_places,"incomplete exact physical receiver field write roster")
    observation=local["fragment"];receipt=observation.get("formal_mutation_method_receipt")
    need(observation["status"]=="fragment_rendered" and not observation.get("failure") and
        not observation.get("receipt") and not observation.get("method_receipt") and not observation.get("search_method_receipt") and
        not observation.get("mutation_method_receipt") and isinstance(receipt,dict) and receipt["declaration"]==root and
        receipt["formal_receiver_mutation"]==report and receipt["startup_authority"] is False and receipt["application_authority"] is False,
        "different actual reverified private generated formal mutation fragment")
    rust,types_rust=receipt["rust_fragment"],receipt["rust_types"];symbol=receipt["rust_symbol"]
    need(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",symbol) and rust.startswith("pub fn "+symbol+"(") and
        0<len(rust.encode())<=64*1024 and 0<len(types_rust.encode())<=64*1024 and sha(rust.encode())==receipt["rust_sha256"] and
        sha(types_rust.encode())==receipt["rust_types_sha256"] and not receipt.get("metadata_only_types"),
        "different exact actual generated formal receiver source bytes")
    compact={};rebuilt=[];complete_records=[];rust_names=set()
    expected={name:expected_record(source,name) for name in RECORD_PINS}
    for record in receipt["records"]:
        name=record["go_type"]
        need(record["rust_name"]=="Record_"+str(record["type_id"]) and record["rust_name"] not in rust_names,
             "different actual unique complete generated data record identity")
        rust_names.add(record["rust_name"])
        roster=[(f["go_name"],f["go_type"]) for f in record["fields"]]
        if record.get("go_owner"):
            need(name in expected and name not in compact and record["go_owner"]==name.rsplit(".",1)[0] and roster==expected[name][0],
                 "different independent original complete named source record")
            compact[name]=(record,expected[name][1])
        else:
            matched=[key for key,(fields,_) in expected.items() if fields==roster and
                name=="struct{"+"; ".join(a+" "+b for a,b in fields)+"}"]
            need(len(matched)==1,"different independently rejoined anonymous checked record layout")
        need([f["ordinal"] for f in record["fields"]]==list(range(len(roster))),"different exact independent record field ordinal")
        complete="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record["rust_name"]+" {\n"
        complete+="".join("    pub "+field["rust_name"]+": "+field["rust_type"]+",\n" for field in record["fields"])+"}\n"
        need(sha(complete.encode())==record["rust_sha256"],"different exact generated data record field module")
        complete_records.append(record);rebuilt.append(complete+"\n")
    need(set(compact)==set(RECORD_PINS) and "".join(rebuilt)==types_rust and
        receipt["receiver_type_declaration"]==compact[RECEIVER][1],"different complete stable checked receiver TypeSpec identity")
    def rust_type(go):
        if go in compact:return "crate::go_memory_types::"+compact[go][0]["rust_name"]
        if go.startswith("[]"):return "crate::go_memory::Slice<"+rust_type(go[2:])+">"
        return {"bool":"bool","byte":"u8","int":"i64","uint16":"u16","uint32":"u32","uint64":"u64",
                "treedb.dev/engine/page.ChildRefKind":"u8"}[go]
    for row in complete_records:
        for field in row["fields"]:
            need(field["rust_type"]==rust_type(field["go_type"]) and field["rust_name"].startswith("f_"+str(field["ordinal"])+"_"),
                "different complete actual typed generated record field ABI")
    need(receipt["receiver"]=={"go_type":"*"+RECEIVER,"rust_type":"crate::go_memory::Ptr<"+rust_type(RECEIVER)+">"} and
        receipt["params"]==[{"go_type":typ,"rust_type":rust_type(typ)} for _,typ in FORMALS] and receipt["results"]==[],
        "different exact generated sampled method ABI")
    need(receipt["runtime_assets"]==[{"path":"go_memory.rs","sha256":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"}],
        "different actual expected private memory runtime source asset")
    return receipt

def verify_actual_source(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual checked-source refusal stage")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==ORIGINAL_ID and
        admission["diagnostic_local_body"] is True and admission["diagnostic_local_fragment"] is True and
        not admission.get("diagnostic_focus_cuts_only") and admission["typecheck_started"] is False and
        admission["selected_package_rows"]==selection["package_count"] and admission["external_module_pins"]==selection["external_module_count"] and
        admission["external_package_rows"]==selection["external_package_rows"],"different exact actual local method source/preflight profile")
    verify_external_pins(admission["selected_source_input"],selection,receipt,diagnostic=True)
    modules,packages=admission["modules"],admission["packages"]
    verify_admission_package_files(packages,selection)
    need([r["package"] for r in packages]==sorted(r["import"] for r in selection["roster"] if not r["standard"]) and
        [(r["path"],r["version"],r["language"]) for r in modules]==[(p["Path"],p["Version"],p["Language"]) for p in selection["external_pins"]],
        "different complete actual source preflight owner roster")
    first=next((r for r in modules if r["status"]=="refused"),None)
    if first is None:first=next((r for r in packages if r["status"]=="refused"),None)
    need(first is not None and first["failure"]==reject["detail"],"different exact first actual original preflight refusal")
    checked=admission["diagnostic_checked_source"];rows=verify_compact_checked_census(checked,selection)
    need(checked["diagnostic_roster_complete"] is True,"different actual complete checked source roster")
    root=verify_original_declaration(rows,receipt)
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["status"]=="complete_static_census" and
        focus["complete_direct_static_census"] is True and focus["local_body_requested"] is True and focus["local_fragment_requested"] is True and
        focus["bodies"]==[root] and focus["sites"]==[] and focus["indexed_owners"]==1 and 0<focus["visited_nodes"]<=4096,
        "different complete no-call actual original source focus")
    local=focus["local_body"];report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]!="local_ir_checked":raise ProbeError("actual private local method refused: "+str(local.get("failure")))
    report["fragment_status"]=local.get("fragment",{}).get("status")
    verified=verify_formal_fragment(source,local,root)
    # Exact receipt plus source modules are published only after all
    # original/local source and physical proof checks.
    report["fragment"]={"rust_symbol":verified["rust_symbol"],"rust_sha256":verified["rust_sha256"],
        "rust_types_sha256":verified["rust_types_sha256"],"receiver_type_declaration":verified["receiver_type_declaration"],
        "writes":len(local["formal_receiver_mutation"]["writes"]),"params":len(verified["params"]),"records":len(verified["records"]),
        "nonnil_receiver_required":True,"slice_descriptor_retained":True,"ordinary_graph_or_startup":False}
    report["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    report["checked_source"]={"packages":checked["typechecked_packages"],"declarations":checked["checked_declarations"],"root":root}
    return verified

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
    report = {"schema": "rg-fresh-original-tree-setkey-formal-mutation/v1",
              "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        receipt = original_receipt(source)
        raw=under(source,ORIGINAL).read_bytes()
        need(all(raw[a[0]:a[1]]==body for _,_,_,_,a,_,_,body in WRITES),"different exact independently pinned original assignments")
        for name in RECORD_PINS:expected_record(source,name)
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-setkey-source-probe"],
                      source, env, 900)
        report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            report["outcome"] = "go_list_blocked"
            report["first_reason"] = listed.stderr.decode(errors="replace")
            return exit_code
        report["selection"] = selected_package(stream_json(listed.stdout), source)
        report["selected_local_tree"] = verify_selected_local_tree(source, report["selection"]["local_source_pins"])
        project,diagnostics=out/"generated",out/"diagnostics.json"
        translated=call([compiler,"translate","--source",source,"--package","./cmd/rg-iterator-setkey-source-probe",
            "--backend","typed-ir","--tests","omit","--postprocess","none","--out",project,"--diagnostics",diagnostics,
            "--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",ORIGINAL_ID,"--archive-admission-local-body","--archive-admission-local-fragment","--rust-source-map"],source,env,1200)
        report["compiler"]=save(translated,out,"translate")
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
             "selected original source changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
             "unexpected original source observation stage or ordinary output")
        fragment=verify_actual_source(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "selected original source changed during final fragment custody")
        rendered=out/"rendered-source";rendered.mkdir(mode=0o700)
        write_rows={"setkey.rs":fragment["rust_fragment"].encode(),"go_memory_types.rs":fragment["rust_types"].encode(),
            "formal-receiver-receipt.json":(json.dumps(fragment,sort_keys=True,indent=2)+"\n").encode()}
        for name,data in write_rows.items():
            with (rendered/name).open("xb") as f:f.write(data)
            need(physical(rendered/name).read_bytes()==data,"different exact published source fragment bytes")
        report["published_source"]={name:sha(data) for name,data in write_rows.items()}
        report["outcome"]="original_setkey_private_formal_receiver_fragment_rendered"
        exit_code=0
        return exit_code
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure"
        report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","local_status","local_failure",
            "fragment_status","diagnostics_sha256","fragment","local_ir","checked_source","published_source","selected_local_tree",
            "native_original_executed","rust_application_built_or_executed")}|{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
