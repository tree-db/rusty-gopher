#!/usr/bin/env python3
"""Runtime-only continuation of the authenticated original MayReferenceAny method fragment.
No source compiler invocation or original TreeDB package/startup replay.
"""
import argparse
import copy
import re
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import sys
import zipfile

# Exact values substituted only once actual frozen source proof finishes.
ARTIFACT_ID = 17980305643
RUN_ID = 52119170165
ARTIFACT_BYTES = 1458223
ARTIFACT_SHA = "98bacad415c4b5cd047caa07306a5ffdbc40b7fa5005a2583ec7a49ccfd7e403"
SOURCE_PROOF_HEAD = "680b22df942cccce82823c594c4ad752a66682ee"
SOURCE_COMPILER_PARENT = "cf5f76de10cfe4418283fdd2d47bc8ebaf644c5f"
METHOD_SHA = "c2ac713352e2413df316460b874836f865f8cbca0eb78f6f7da41274fb952029"
TYPES_SHA = "d1bdaf043ac35a9b9fd5da508c43647f3b958ccfb9f2d8ebc2d22dd50798363e"
RECEIPT_SHA = "d71a32d042618db8f92c9987f34b5d61a2478c908baab5fc724b46411498d942"
RESULT_SHA = "fe9e84a8a3e0db97b7d2ae961e9a18ab5ef3ab642647dca75d36ee0897fbb998"
RUNTIME_RUST_SOURCE_BLOB = "d990e38d2ac9a667dda3d2b69ec4cd046fbb600b"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
ROOT_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.MayReferenceAny"
ORIGINAL_FILE_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
PAGE_FILE_BLOB = "fa4c8cffe1867a3d27013114be62233a4c87cce7"
NATIVE_FILES = {
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "engine/page/ptr.go": "package page\ntype ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}\n",
  "internal/valuelog/isolated.go": "package valuelog\nimport (\n \"fmt\"\n \"slices\"\n \"treedb.dev/engine/page\"\n)\ntype LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}\ntype LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}\nfunc (s *LeafFrameValuePtrSummary) MayReferenceAny(singleID uint32, ids map[uint32]struct{}) bool {\n\tif s == nil || len(s.DistinctFileIDs) == 0 {\n\t\treturn false\n\t}\n\tif ids == nil {\n\t\tif singleID == 0 {\n\t\t\treturn true\n\t\t}\n\t\t_, found := slices.BinarySearch(s.DistinctFileIDs, singleID)\n\t\treturn found\n\t}\n\tif len(ids) == 0 {\n\t\treturn false\n\t}\n\tfor _, id := range s.DistinctFileIDs {\n\t\tif _, ok := ids[id]; ok {\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}\n\nfunc sliceState[T any](v []T) string {return fmt.Sprintf(\"%t:%d:%d:%v\",v==nil,len(v),cap(v),v)}\nfunc snapshot(s *LeafFrameValuePtrSummary,ids map[uint32]struct{}) string {\n var out string\n if s==nil {out=\"nil\"} else {\n   out=fmt.Sprintf(\"%d|%s|%t:%d:%d\",s.K,sliceState(s.DistinctFileIDs),s.Entries==nil,len(s.Entries),cap(s.Entries))\n   for _,e:=range s.Entries {out+=fmt.Sprintf(\"|%d:%s\",e.SubIndex,sliceState(e.Ptrs))}\n   out+=\"|\"+sliceState(s.ptrArena)\n }\n out+=fmt.Sprintf(\"|%t:%d\",ids==nil,len(ids))\n for _,k:=range []uint32{0,1,2,3,4,2147483648,2147483649,4294967295}{_,exists:=ids[k];out+=fmt.Sprintf(\":%t\",exists)}\n return out\n}\nfunc Run(){\n cases:=[]struct{label string;mode int;single uint32;keys []uint32}{\n {\"nil-wildcard\",-1,0,nil},\n {\"nil-map\",-1,3,[]uint32{3}},\n {\"ids-nil\",0,0,nil},\n {\"ids-allocated-empty\",1,0,nil},\n {\"nil-ids-map\",0,1,[]uint32{1}},\n {\"empty-ids-map\",1,1,[]uint32{1}},\n {\"wildcard\",2,0,nil},\n {\"first\",2,1,nil},\n {\"middle\",2,3,nil},\n {\"last\",2,4294967295,nil},\n {\"miss\",2,2,nil},\n {\"high\",2,2147483648,nil},\n {\"high-miss\",2,2147483649,nil},\n {\"empty-map-wildcard\",2,0,[]uint32{}},\n {\"empty-map-single-hit\",2,3,[]uint32{}},\n {\"map-zero-hit\",2,4,[]uint32{0}},\n {\"map-last-hit\",2,1,[]uint32{4294967295}},\n {\"map-miss\",2,0,[]uint32{2,4}},\n {\"map-single-ignored\",2,3,[]uint32{2,4}},\n {\"map-multiple-hit\",2,2,[]uint32{2,3,4294967295}},\n {\"map-high-hit\",2,0,[]uint32{2147483648}},\n {\"map-multiple-miss\",2,4294967295,[]uint32{2,4,2147483649}},\n {\"wildcard-zero-absent\",3,0,nil},\n {\"map-zero-absent\",3,1,[]uint32{0}},\n }\n for _,c:=range cases {\n   var s *LeafFrameValuePtrSummary\n   if c.mode>=0 {\n     arena:=[]page.ValuePtr{{10,2,103},{20,3,104}}\n     s=&LeafFrameValuePtrSummary{K:7,Entries:[]LeafFrameValuePtrEntry{{1,arena[:1:2]}},ptrArena:arena}\n     switch c.mode {case 1:s.DistinctFileIDs=[]uint32{};case 2:s.DistinctFileIDs=[]uint32{0,1,3,2147483648,4294967295};case 3:s.DistinctFileIDs=[]uint32{1,3,2147483648,4294967295}}\n   }\n   var ids map[uint32]struct{}\n   if c.keys!=nil {ids=make(map[uint32]struct{});for _,k:=range c.keys {ids[k]=struct{}{}}}\n   before:=snapshot(s,ids)\n   found:=s.MayReferenceAny(c.single,ids)\n   fmt.Printf(\"%s %t %t\\n\",c.label,found,before==snapshot(s,ids))\n }\n}\n",
  "cmd/fragment/main.go": "package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.Run()}\n"
}
EXPECTED = "nil-wildcard false true\nnil-map false true\nids-nil false true\nids-allocated-empty false true\nnil-ids-map false true\nempty-ids-map false true\nwildcard true true\nfirst true true\nmiddle true true\nlast true true\nmiss false true\nhigh true true\nhigh-miss false true\nempty-map-wildcard false true\nempty-map-single-hit false true\nmap-zero-hit true true\nmap-last-hit true true\nmap-miss false true\nmap-single-ignored false true\nmap-multiple-hit true true\nmap-high-hit true true\nmap-multiple-miss false true\nwildcard-zero-absent true true\nmap-zero-absent false true\n".encode()
DECLARATIONS = {
  "type LeafFrameValuePtrEntry struct": {
    "source": "type LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}",
    "blob": "8052f697b71ff58a422497527a1e60db8aa74880",
    "start": 746,
    "end": 826
  },
  "type LeafFrameValuePtrSummary struct": {
    "source": "type LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}",
    "blob": "08fc43bfc4add77487b13c62608d814ef02ce4f4",
    "start": 1233,
    "end": 1397
  },
  "type ValuePtr struct": {
    "source": "type ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}",
    "blob": "739a273e382ebf5999e964f7f2e0895255a6af1b",
    "start": 2137,
    "end": 2206
  },
  "func (s *LeafFrameValuePtrSummary) MayReferenceAny": {
    "source": "func (s *LeafFrameValuePtrSummary) MayReferenceAny(singleID uint32, ids map[uint32]struct{}) bool {\n\tif s == nil || len(s.DistinctFileIDs) == 0 {\n\t\treturn false\n\t}\n\tif ids == nil {\n\t\tif singleID == 0 {\n\t\t\treturn true\n\t\t}\n\t\t_, found := slices.BinarySearch(s.DistinctFileIDs, singleID)\n\t\treturn found\n\t}\n\tif len(ids) == 0 {\n\t\treturn false\n\t}\n\tfor _, id := range s.DistinctFileIDs {\n\t\tif _, ok := ids[id]; ok {\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}",
    "blob": "e573bddc76578a896f745b75b2283ee35f5ffa3e",
    "start": 1730,
    "end": 2175
  }
}


class ProofError(RuntimeError):
    pass


def need(ok, reason):
    if not ok:
        raise ProofError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()


def physical(path, executable=False):
    path = Path(path)
    need(path.is_absolute() and path.resolve(strict=True) == path and path.is_file() and
         stat.S_ISREG(path.lstat().st_mode), "different physical proof file")
    if executable:
        need(os.access(path, os.X_OK), "missing actual executable tool")
    return path


def digest_file(path, limit=256 * 1024 * 1024):
    path = physical(path)
    size = path.stat().st_size
    need(0 < size <= limit, "unexpected proof file extent")
    h = hashlib.sha256()
    total = 0
    with path.open("rb") as handle:
        while True:
            chunk = handle.read(1 << 20)
            if not chunk:
                break
            total += len(chunk)
            need(total <= size, "proof file changed while reading")
            h.update(chunk)
    need(total == size and path.stat().st_size == size, "different exact proof file size")
    return {"sha256": h.hexdigest(), "bytes": size}


def run(argv, cwd, env, timeout):
    return subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                          capture_output=True, timeout=timeout, check=False)


def saved(result, root, label):
    (root / (label + ".stdout")).write_bytes(result.stdout)
    (root / (label + ".stderr")).write_bytes(result.stderr)
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout),
            "stderr_sha256": sha(result.stderr), "stdout_bytes": len(result.stdout),
            "stderr_bytes": len(result.stderr)}


def read_artifact(path):
    need(digest_file(path)=={"sha256":ARTIFACT_SHA,"bytes":ARTIFACT_BYTES},"different finalized prior source proof")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20,"verified-fragment/method-fragment.json":1<<20,"verified-fragment/method.rs":64<<10,"verified-fragment/go_memory_types.rs":64<<10,
            "verified-fragment/go_memory.rs":64<<10,"verified-fragment/go_map.rs":64<<10,"verified-fragment/typed_ir_runtime.rs":1<<20}
    with zipfile.ZipFile(path,"r") as archive:
        info=archive.infolist()
        need(0<len(info)<=128,"different bounded prior artifact inventory")
        names={}
        total=0
        for item in info:
            name=item.filename
            p=PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and
                 name not in names and not item.flag_bits&1 and item.file_size>=0,"invalid finalized artifact member")
            mode=item.external_attr>>16
            need(item.is_dir() or stat.S_IFMT(mode) in (0,stat.S_IFREG),"nonregular finalized proof member")
            total+=item.file_size
            need(total<=128*1024*1024,"finalized proof archive exceeds bound")
            names[name]=item
        out={}
        for name,limit in wanted.items():
            item=names.get(name)
            if item is None and name=="verified-fragment/typed_ir_runtime.rs":continue
            need(item is not None and not item.is_dir() and 0<item.file_size<=limit,"missing exact retained proof member: "+name)
            raw=archive.read(item)
            need(len(raw)==item.file_size,"different finalized proof member extent")
            out[PurePosixPath(name).name]=raw
    return out

def verify_retained_range_cfg(diagnostics):
    need(len(diagnostics)==9960156 and sha(diagnostics)=="710a832cabbd921cb4cbf7487d9a27d71180d6a35e4984c02a7d77ac4abe3b4d",
         "different exact retained actual raw local IR")
    data=json.loads(diagnostics)
    actual=data["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    def one(xs,reason):
        need(len(xs)==1,reason)
        return xs[0]
    def check(local):
        need(local.get("status")=="local_ir_checked" and local.get("root")==ROOT_ID and
             local.get("blocks")==22 and local.get("instructions")==46 and local.get("startup_expanded") is False and
             local.get("emission_authority") is False,"different exact retained method local scope")
        ir=local["instruction_rows"]
        places={r["id"]:r for r in local["place_rows"]}
        produced={}
        for row in ir:
            for vid in row["results"]:
                need(vid not in produced,"duplicate actual retained SSA definition")
                produced[vid]=row
        init=one([r for r in ir if r["op"]=="range_init"],"different unique actual range initialization")
        next_=one([r for r in ir if r["op"]=="range_next"],"different unique actual range header")
        lookup=one([r for r in ir if r["op"]=="map_lookup"],"different actual map membership")
        need(init["block"]!=next_["block"] and len(init["results"])==1 and next_["inputs"]==init["results"] and
             len(next_["results"])==3 and len(lookup["results"])==2,"different actual iterator SSA custody")
        def map_ok(branch):
            if len(branch.get("inputs") or [])!=1:return False
            value=branch["inputs"][0]
            if value==lookup["results"][1]:return True
            op=produced.get(value,{})
            if op.get("op")!="load" or len(op.get("places") or [])!=1 or op.get("block")!=branch["block"]:return False
            place=places[op["places"][0]]
            if place.get("kind")!="symbol" or place.get("name")!="ok":return False
            symbol=place.get("symbol")
            stores=[r for r in ir if r["op"]=="store" and any(places[p].get("kind")=="symbol" and
                      places[p].get("symbol")==symbol for p in r.get("places") or [])]
            return (len(stores)==1 and stores[0]["inputs"]==[lookup["results"][1]] and stores[0]["block"]==op["block"] and
                    stores[0]["index"]<op["index"])
        miss=one([b for b in local["branches"] if map_ok(b)],"different exact actual map membership branch")
        need(len(miss["targets"])==2,"different actual map branch targets")
        jumps=local["jumps"]
        by={j["block"]:j["target"] for j in jumps}
        need(len(by)==len(jumps),"duplicate actual jump terminator")
        def path(start,end):
            seen=[]
            while start not in seen:
                seen.append(start)
                if start==end:return seen
                need(start in by,"actual iterator continuation does not reach next header")
                start=by[start]
            raise ProofError("cyclic jump-only iterator continuation")
        initial_path=path(init["block"],next_["block"])
        miss_path=path(miss["targets"][1],next_["block"])
        need(init["block"] not in miss_path and next_["block"] not in initial_path[:-1],
             "actual map miss must not reenter range initializer")
        return {"initializer_block":init["block"],"header_block":next_["block"],"map_miss_branch_block":miss["block"],
                "initial_path":initial_path,"miss_path":miss_path},miss
    observed,miss=check(actual)
    altered=copy.deepcopy(actual)
    mutant=one([b for b in altered["branches"] if b["block"]==miss["block"]],"missing actual negative branch")
    mutant["targets"][1]=observed["initializer_block"]
    try:
        check(altered)
    except ProofError as e:
        need(str(e)=="actual map miss must not reenter range initializer","counterfeit rejected before exact iterator reinitialization guard")
        observed["reroute_initializer_refused"]=True
    else:
        raise ProofError("counterfeit backedge reinitialization accepted")
    return observed

def expected_sources(rows):
    need(sha(rows["RESULT.json"])==RESULT_SHA and sha(rows["method-fragment.json"])==RECEIPT_SHA,
         "different exact prior complete source or method receipt")
    prior=json.loads(rows["RESULT.json"])
    receipt=json.loads(rows["method-fragment.json"])
    need(prior.get("schema")=="rg-fresh-original-valuelog-mayreference-fragment/v1" and
         prior.get("compiler_parent")==SOURCE_COMPILER_PARENT and
         prior.get("outcome")=="original_method_search_fragment_rendered_no_execution" and
         prior.get("compiler_stage")=="source" and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False,
         "different actual original private source result")
    need(isinstance(prior.get("receipt_controls"),dict) and len(prior["receipt_controls"])==9 and
         all(v is True for v in prior["receipt_controls"].values()),"different actual independent source receipt controls")
    original=prior["original"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and
         original.get("go_file")=="internal/valuelog/vptr_summary.go" and original.get("go_blob")==ORIGINAL_FILE_BLOB,
         "different exact original source file")
    d=DECLARATIONS["func (s *LeafFrameValuePtrSummary) MayReferenceAny"]
    need(original.get("go_start")==d["start"] and original.get("go_end")==d["end"] and
         original.get("declaration_sha256")==sha(d["source"].encode()),"different original method source identity")
    expected_nominals=[]
    for name,row in DECLARATIONS.items():
        src=row["source"].encode()
        need(git_blob(src)==row["blob"],"different independent exact source declaration "+name)
        target="engine/page/ptr.go" if name=="type ValuePtr struct" else "internal/valuelog/isolated.go"
        need(NATIVE_FILES[target].encode().count(src)==1,"missing exact native original declaration")
        if name.startswith("type "):
            is_page=name=="type ValuePtr struct"
            go_name=name.split(" ")[1]
            expected_nominals.append({"go_type":("treedb.dev/engine/page." if is_page else "treedb.dev/internal/valuelog.")+go_name,
                "go_file":"engine/page/page.go" if is_page else "internal/valuelog/vptr_summary.go","go_start":row["start"],"go_end":row["end"],
                "declaration_git_blob":row["blob"],"declaration_sha256":sha(src),"file_git_blob":PAGE_FILE_BLOB if is_page else ORIGINAL_FILE_BLOB})
    need(original.get("nominal_type_sources")==expected_nominals,"different exact prior checked original nominal source declarations")
    selected=prior["selection"]["local_source_pins"]
    need(selected.get("internal/valuelog/vptr_summary.go")==original.get("go_sha256") and
         isinstance(selected.get("engine/page/page.go"),str) and len(selected["engine/page/page.go"])==64,
         "missing exact selected original source roster for native type and method")
    method,types=rows["method.rs"],rows["go_memory_types.rs"]
    need(receipt["declaration"]["id"]==ROOT_ID and receipt["declaration"]["declaration_sha256"]==original["declaration_sha256"] and
         receipt["rust_fragment"].encode()==method and receipt["rust_types"].encode()==types and
         receipt["rust_sha256"]==METHOD_SHA==sha(method) and receipt["rust_types_sha256"]==TYPES_SHA==sha(types) and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False,
         "different exact private emitted original search method")
    need(prior.get("diagnostics_sha256")=="710a832cabbd921cb4cbf7487d9a27d71180d6a35e4984c02a7d77ac4abe3b4d" and
         prior.get("diagnostics_bytes")==9960156 and 
         prior["selection"].get("package_count")==209 and prior["selection"].get("external_module_count")==11 and
         prior["selection"].get("external_package_rows")==48 and prior.get("selected_local_tree")=={
           "roster_sha256":"68c35f156f769116bbf5e8c41456e6d820c62601d29b3c5fff69538200cda86a",
           "selected_local_files":316,"tracked_files":315,"tracked_source_bytes":4334205},
         "different exact measured selected source roster")
    a=prior["archive_admission"]
    local=a["focused_local_ir"]
    need(a.get("diagnostic_roster_complete") is True and a.get("diagnostic_typechecked_packages")==74 and
         a.get("diagnostic_checked_declarations")==10538 and a.get("typecheck_started") is False and
         a.get("preflight_refused") is True and local.get("checked") is True and local.get("root")==ROOT_ID and
         local.get("blocks")==22 and local.get("instructions")==46 and local.get("values")==40 and local.get("places")==24 and
         local.get("branches")==7 and local.get("jumps")==9 and local.get("return_rows")==6 and
         local.get("short_circuit_slot_type")=="untyped bool" and local.get("found_return_value")==22 and
         local.get("map_lookup_results")==[36,37] and local.get("cfg_controls_complete") is True and
         a.get("package_status_counts")=={"refused":40,"source_preflight_checked":34} and
         a.get("module_status_counts")=={"manifest_authenticated":11} and
         local.get("stock_call")=="slices.BinarySearch" and local.get("type_args")==["[]uint32","uint32"] and
         local.get("startup_expanded") is False and local.get("emission_authority") is False and
         isinstance(a.get("actual_cfg_controls"),dict) and len(a["actual_cfg_controls"])==4 and
         all(value is True for value in a["actual_cfg_controls"].values()),
         "different exact measured source/compiler/IR proof")
    observed=a["focused_method_fragment"]
    need(observed.get("status")=="fragment_rendered" and observed.get("rust_sha256")==METHOD_SHA and
         observed.get("rust_types_sha256")==TYPES_SHA and observed.get("method_fragment_json_sha256")==RECEIPT_SHA and
         observed.get("stock_search")==receipt.get("stock_search") and
         observed.get("metadata_only_types")==receipt.get("metadata_only_types") and
         observed.get("receiver")==receipt.get("receiver") and observed.get("runtime_assets")==receipt.get("runtime_assets"),
         "different prior actual private method fragment receipt")
    stock=receipt["stock_search"]
    need(stock.get("function")=="slices.BinarySearch" and stock.get("signature")==local["stock_signature"] and
         stock.get("type_arguments")==["[]uint32","uint32"] and stock.get("instance")==local["stock_instance"]==2 and
         stock.get("block")==13 and stock.get("instruction")==3 and stock.get("symbol")==9 and
         stock.get("inputs")==[18,19] and stock.get("results")==[20,21] and
         stock.get("receiver_field")=="DistinctFileIDs" and stock.get("scalar_formal")=="singleID" and
         stock.get("source_call_sha256")==sha(b"slices.BinarySearch(s.DistinctFileIDs, singleID)") and
         stock.get("go_version")=="go1.26.3","different exact canonical stock search boundary")
    assets=receipt["runtime_assets"]
    need(assets==[{"path":"go_memory.rs","sha256":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"},
                  {"path":"go_map.rs","sha256":"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"}],
         "different exact measured method runtime asset roster")
    files={"original_fragment.rs":method,"go_memory_types.rs":types}
    found=set()
    for asset in assets:
        name=asset["path"]
        need(name in ("go_memory.rs","go_map.rs","typed_ir_runtime.rs") and name not in found and name in rows and
             sha(rows[name])==asset["sha256"],"different exact method runtime asset")
        files[name]=rows[name];found.add(name)
    need({"go_memory.rs","go_map.rs"}.issubset(found) and found==set(rows)&{"go_memory.rs","go_map.rs","typed_ir_runtime.rs"},
         "different retained method runtime files")
    runtime_sources=observed["runtime_sources"]
    need(isinstance(runtime_sources,list) and len(runtime_sources)==len(found),"different prior runtime asset source roster")
    seen=set()
    for row in runtime_sources:
        name=row.get("asset")
        need(name in found and name not in seen,"different prior runtime source asset")
        seen.add(name)
        if name in {"go_memory.rs","go_map.rs"}:
            blob={"go_memory.rs":"9a2453b43cde07f10468294e8a01f75e20b13665","go_map.rs":"594a520969a018c4d260cc7a6aff79ee7e2028d9"}[name]
            need(row.get("source_path")=="internal/compiler/runtime/"+name and row.get("source_git_blob")==blob and
                 git_blob(rows[name])==blob,"different exact retained runtime source")
        else:
            need(row.get("source_path")=="internal/compiler/typed_ir_rust.go" and
                 row.get("source_git_blob")==RUNTIME_RUST_SOURCE_BLOB and
                 row.get("go_end",0)-row.get("go_start",0)==len(rows[name]),"different exact retained primitive runtime source span")
    verify_method_abi(receipt,method.decode(),types.decode())
    controls=abi_controls(receipt,method.decode(),types.decode())
    controls["actual_retained_iterator_cfg"]=verify_retained_range_cfg(rows["diagnostics.json"])
    files["main.rs"]=mayreference_rust_driver(receipt)
    need(len(EXPECTED)==555 and EXPECTED.count(b"\n")==24,"different exact expected transcript")
    return files,controls

def record_text(record):
    name=record["rust_name"]
    return "#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"+"".join("    pub "+field["rust_name"]+": "+field["rust_type"]+",\n" for field in record["fields"])+"}\n"

def verify_method_abi(receipt,rust,types_rust):
    symbol=receipt.get("rust_symbol")
    need(isinstance(symbol,str) and re.fullmatch(r"s_[0-9]+_g_MayReferenceAny",symbol),"different actual generated method symbol")
    records=receipt.get("records")
    need(isinstance(records,list) and len(records)==7,"different complete actual generated nominal record roster")
    ids,names,named,anon=set(),set(),{},[]
    for row in records:
        ident,name,fields=row.get("type_id"),row.get("rust_name"),row.get("fields")
        need(type(ident) is int and ident>0 and ident not in ids and name=="Record_"+str(ident) and name not in names and
             isinstance(row.get("go_type"),str) and isinstance(fields,list) and len(fields)<=128,
             "different actual generated record identity")
        ids.add(ident);names.add(name)
        if row.get("go_owner"):
            need(row["go_type"] not in named and row["go_type"].startswith(row["go_owner"]+"."),"different actual nominal owner")
            named[row["go_type"]]=row
        else:
            need(row["go_type"].startswith("struct{"),"different anonymous concrete record type")
            anon.append(row)
    summary="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    ptr="treedb.dev/engine/page.ValuePtr"
    need(set(named)=={summary,entry,ptr},"different actual complete original named records")
    def record_type(name):
        return "crate::go_memory_types::"+named[name]["rust_name"]
    def slice_type(typ):
        return "crate::go_memory::Slice<"+typ+">"
    expected={
        summary:("treedb.dev/internal/valuelog",[("K","uint8","u8"),("DistinctFileIDs","[]uint32",slice_type("u32")),
            ("Entries","[]"+entry,slice_type(record_type(entry))),("ptrArena","[]"+ptr,slice_type(record_type(ptr)))]),
        entry:("treedb.dev/internal/valuelog",[("SubIndex","uint8","u8"),("Ptrs","[]"+ptr,slice_type(record_type(ptr)))]),
        ptr:("treedb.dev/engine/page",[("Offset","uint64","u64"),("Length","uint32","u32"),("FileID","uint32","u32")])}
    shapes={}
    for key,(owner,fields) in expected.items():
        row=named[key]
        need(row["go_owner"]==owner and [(f["go_name"],f["go_type"],f["rust_type"]) for f in row["fields"]]==fields,
             "different independently expected full nominal Rust field types")
        shapes[tuple(fields)]=0
    empty=[r for r in anon if r["go_type"] in ("struct{}","struct {}") and r["fields"]==[]]
    need(len(empty)==1,"different actual canonical empty map value record")
    empty_type="crate::go_memory_types::"+empty[0]["rust_name"]
    complete=[]
    for row in records:
        fields=row["fields"]
        actual=tuple((f["go_name"],f["go_type"],f["rust_type"]) for f in fields)
        if row not in empty:
            need(actual in shapes,"different independently expected complete record shape")
            shapes[actual]+=1
        names=set()
        rendered="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+row["rust_name"]+" {\n"
        for i,field in enumerate(fields):
            rn,rt=field.get("rust_name"),field.get("rust_type")
            need(field.get("ordinal")==i and isinstance(rn,str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",rn) and rn not in names and
                 isinstance(rt,str) and rt and "\n" not in rt,"different actual generated record field identity")
            names.add(rn);rendered+="    pub "+rn+": "+rt+",\n"
        rendered+="}\n"
        need(sha(rendered.encode())==row.get("rust_sha256"),"different reconstructed physical record bytes")
        complete.append(rendered+"\n")
    need(all(n==2 for n in shapes.values()) and "".join(complete)==types_rust,"different complete named/anonymous record module")
    recv="crate::go_memory::Ptr<"+record_type(summary)+">"
    map_type="crate::go_map::Map<u32, "+empty_type+">"
    need(receipt.get("receiver")=={"go_type":"*"+summary,"rust_type":recv} and
         receipt.get("params")==[{"go_type":"uint32","rust_type":"u32"},{"go_type":"map[uint32]struct{}","rust_type":map_type}] and
         receipt.get("results")==[{"go_type":"bool","rust_type":"bool"}],"different exact actual private method ABI manifest")
    ident=r"(?:mut )?([A-Za-z_][A-Za-z0-9_]*): "
    signature=re.fullmatch(r"pub fn "+re.escape(symbol)+r"\("+ident+re.escape(recv)+", "+ident+"u32, "+
                           ident+re.escape(map_type)+r"\) -> bool \{",rust.splitlines()[0])
    need(signature is not None and len(set(signature.groups()))==3,"different exact actual emitted method signature")
    for marker in ("let _g_search_slice =","let _g_search_target =","while _g_search_lo < _g_search_hi",".lookup("):
        need(marker in rust,"missing actual generated search/map operation marker")
    return recv,map_type

def abi_controls(receipt,rust,types_rust):
    receiver,map_type=verify_method_abi(receipt,rust,types_rust)
    wrong=copy.deepcopy(receipt)
    victim=next(r for r in wrong["records"] if r.get("go_type")=="treedb.dev/engine/page.ValuePtr")
    victim["fields"][0]["rust_type"]="u32"
    victim["rust_sha256"]=sha(record_text(victim).encode())
    bad_types="".join(record_text(r)+"\n" for r in wrong["records"])
    wrong["rust_types"]=bad_types
    wrong["rust_types_sha256"]=sha(bad_types.encode())
    def must_refuse(operation):
        try:
            operation()
        except ProofError:
            return True
        raise ProofError("counterfeit generated nominal or signature receipt accepted")
    field=must_refuse(lambda:verify_method_abi(wrong,rust,bad_types))
    bad=copy.deepcopy(receipt)
    lines=rust.splitlines(keepends=True)
    need(receiver in lines[0],"missing actual receiver signature control")
    lines[0]=lines[0].replace(receiver,"u64",1)
    bad_rust="".join(lines)
    bad["rust_fragment"]=bad_rust
    bad["rust_sha256"]=sha(bad_rust.encode())
    signature=must_refuse(lambda:verify_method_abi(bad,bad_rust,types_rust))
    bad_width=copy.deepcopy(receipt)
    width_lines=rust.splitlines(keepends=True)
    width_lines[0],count=re.subn(r": u32, ",": u64, ",width_lines[0],count=1)
    need(count==1,"missing actual second formal width control")
    width_rust="".join(width_lines)
    bad_width["rust_fragment"]=width_rust
    bad_width["rust_sha256"]=sha(width_rust.encode())
    width=must_refuse(lambda:verify_method_abi(bad_width,width_rust,types_rust))
    bad_map=copy.deepcopy(receipt)
    map_lines=rust.splitlines(keepends=True)
    need(map_type in map_lines[0],"missing actual third formal map control")
    map_lines[0]=map_lines[0].replace(map_type,"crate::go_map::Map<u64, "+map_type.split(", ",1)[1],1)
    map_rust="".join(map_lines)
    bad_map["rust_fragment"]=map_rust
    bad_map["rust_sha256"]=sha(map_rust.encode())
    map_key=must_refuse(lambda:verify_method_abi(bad_map,map_rust,types_rust))
    return {"independent_map_key_width":map_key,"independent_full_record_field_type":field,"independent_emitted_signature":signature,
            "independent_emitted_parameter_width":width}

def mayreference_rust_driver(receipt):
    import re
    def need(ok, reason):
        if not ok:
            raise ValueError(reason)
    def ident(value, pattern):
        need(isinstance(value,str) and re.fullmatch(pattern,value), "different generated Rust identifier")
        return value
    records=receipt["records"]
    need(isinstance(records,list) and 0<len(records)<=64,"bounded exact record manifest")
    def named(owner,name,fields):
        matches=[r for r in records if r.get("go_owner")==owner and r.get("go_type") in (owner+"."+name,name)]
        need(len(matches)==1,"different actual nominal record "+name)
        r=matches[0]
        rust=ident(r["rust_name"],r"Record_[0-9]+")
        actual=r["fields"]
        need(len(actual)==len(fields),"different complete actual nominal field roster")
        out={}
        for i,field in enumerate(fields):
            row=actual[i]
            need(row["ordinal"]==i and row["go_name"]==field,"different checked nominal field ordinal")
            out[field]=ident(row["rust_name"],r"[A-Za-z_][A-Za-z0-9_]*")
        need(len(set(out.values()))==len(out),"duplicate generated nominal field")
        return rust,out
    summary,sf=named("treedb.dev/internal/valuelog","LeafFrameValuePtrSummary",["K","DistinctFileIDs","Entries","ptrArena"])
    entry,ef=named("treedb.dev/internal/valuelog","LeafFrameValuePtrEntry",["SubIndex","Ptrs"])
    ptr,pf=named("treedb.dev/engine/page","ValuePtr",["Offset","Length","FileID"])
    empty=[r for r in records if not r.get("go_owner") and r.get("go_type") in ("struct{}","struct {}") and r.get("fields")==[]]
    need(len(empty)==1,"different exact anonymous Go map value record")
    empty=ident(empty[0]["rust_name"],r"Record_[0-9]+")
    symbol=ident(receipt["rust_symbol"],r"s_[0-9]+_g_MayReferenceAny")
    assets=receipt["runtime_assets"]
    need(any(x.get("path")=="go_map.rs" for x in assets),"missing actual Go map runtime asset")
    # Actual source/type digest and full ABI manifest are separately required.
    template=r'''mod go_memory;
mod go_map;
mod go_memory_types;
mod original_fragment;
@RUNTIME_MODULE@
use go_memory::{Ptr,Slice};
use go_map::{Map,concrete_key_ops};
use go_memory_types::{@SUMMARY@ as Summary,@ENTRY@ as Entry,@PTR@ as ValuePtr,@EMPTY@ as Empty};
type IDMap=Map<u32,Empty>;

fn val(offset:u64,length:u32,file_id:u32)->ValuePtr {
    ValuePtr{@OFFSET@:offset,@LENGTH@:length,@FILEID@:file_id}
}
fn ptr_state(out:&mut Vec<u64>,p:Slice<ValuePtr>){
    out.extend([p.is_nil() as u64,p.len() as u64,p.cap() as u64]);
    for i in 0..p.len(){let v=p.get(i);out.extend([v.@OFFSET@,v.@LENGTH@ as u64,v.@FILEID@ as u64]);}
}
fn snapshot(s:&Ptr<Summary>,ids:&IDMap)->Vec<u64>{
    let mut out=vec![s.is_nil() as u64];
    if !s.is_nil(){
        let val=s.deref_place().load();
        out.push(val.@K@ as u64);
        let list=val.@IDS@;
        out.extend([list.is_nil() as u64,list.len() as u64,list.cap() as u64]);
        for i in 0..list.len(){out.push(list.get(i) as u64);}
        let entries=val.@ENTRIES@;
        out.extend([entries.is_nil() as u64,entries.len() as u64,entries.cap() as u64]);
        for i in 0..entries.len(){let e=entries.get(i);out.push(e.@SUBINDEX@ as u64);ptr_state(&mut out,e.@PTRS@);}
        ptr_state(&mut out,val.@ARENA@);
    }
    out.extend([ids.is_nil() as u64,ids.len() as u64]);
    for k in [0u32,1,2,3,4,2147483648,2147483649,4294967295]{
        out.push(ids.lookup(&k,&concrete_key_ops::<u32>()).1 as u64);
    }
    out
}
fn main(){
    let cases:&[(&str,i32,u32,Option<&[u32]>)]=&[
    ("nil-wildcard",-1i32,0u32,None),
    ("nil-map",-1i32,3u32,Some(&[3u32])),
    ("ids-nil",0i32,0u32,None),
    ("ids-allocated-empty",1i32,0u32,None),
    ("nil-ids-map",0i32,1u32,Some(&[1u32])),
    ("empty-ids-map",1i32,1u32,Some(&[1u32])),
    ("wildcard",2i32,0u32,None),
    ("first",2i32,1u32,None),
    ("middle",2i32,3u32,None),
    ("last",2i32,4294967295u32,None),
    ("miss",2i32,2u32,None),
    ("high",2i32,2147483648u32,None),
    ("high-miss",2i32,2147483649u32,None),
    ("empty-map-wildcard",2i32,0u32,Some(&[])),
    ("empty-map-single-hit",2i32,3u32,Some(&[])),
    ("map-zero-hit",2i32,4u32,Some(&[0u32])),
    ("map-last-hit",2i32,1u32,Some(&[4294967295u32])),
    ("map-miss",2i32,0u32,Some(&[2u32,4u32])),
    ("map-single-ignored",2i32,3u32,Some(&[2u32,4u32])),
    ("map-multiple-hit",2i32,2u32,Some(&[2u32,3u32,4294967295u32])),
    ("map-high-hit",2i32,0u32,Some(&[2147483648u32])),
    ("map-multiple-miss",2i32,4294967295u32,Some(&[2u32,4u32,2147483649u32])),
    ("wildcard-zero-absent",3i32,0u32,None),
    ("map-zero-absent",3i32,1u32,Some(&[0u32])),
    ];
    for &(label,mode,single,keys) in cases{
        let mut s=Ptr::<Summary>::default();
        if mode>=0 {
            let arena=Slice::literal(vec![val(10,2,103),val(20,3,104)]);
            let entries=Slice::literal(vec![Entry{@SUBINDEX@:1u8,@PTRS@:arena.view(None,Some(1),Some(2))}]);
            let ids=match mode {
                0=>Slice::default(),1=>Slice::literal(vec![]),
                2=>Slice::literal(vec![0u32,1,3,2147483648,4294967295]),
                3=>Slice::literal(vec![1u32,3,2147483648,4294967295]),
                _=>unreachable!()
            };
            s=Ptr::new(Summary{@K@:7u8,@IDS@:ids,@ENTRIES@:entries,@ARENA@:arena});
        }
        let ids=match keys{
            None=>IDMap::default(),
            Some(ks)=>{let m=IDMap::make(0);for &k in ks{m.put(k,Empty::default(),&concrete_key_ops::<u32>());}m}
        };
        let before=snapshot(&s,&ids);
        let found=original_fragment::@SYMBOL@(s.clone(),single,ids.clone());
        println!("{} {} {}",label,found,before==snapshot(&s,&ids));
    }
}
'''
    names={"SUMMARY":summary,"ENTRY":entry,"PTR":ptr,"EMPTY":empty,"OFFSET":pf["Offset"],"LENGTH":pf["Length"],"FILEID":pf["FileID"],
           "K":sf["K"],"IDS":sf["DistinctFileIDs"],"ENTRIES":sf["Entries"],"ARENA":sf["ptrArena"],
           "SUBINDEX":ef["SubIndex"],"PTRS":ef["Ptrs"],"SYMBOL":symbol,
           "RUNTIME_MODULE":"mod typed_ir_runtime;" if any(x.get("path")=="typed_ir_runtime.rs" for x in assets) else ""}
    for key,value in names.items():
        template=template.replace("@"+key+"@",value)
    need("@" not in template,"unfilled bounded generated Rust harness field")
    return template.encode()


def linker_path(root):
    tools = {}
    private = root / "linker-tools"
    private.mkdir(mode=0o700)
    for name in ("cc", "ld", "as", "gcc", "ar", "nm", "ranlib", "strip", "objcopy"):
        found = shutil.which(name)
        if found is None and name not in ("cc", "ld", "as"):
            continue
        need(found is not None, "missing actual required linker tool: " + name)
        actual = physical(Path(found).resolve(strict=True), executable=True)
        (private / name).symlink_to(actual)
        tools[name] = {"path": str(actual), **digest_file(actual)}
    need(shutil.which("go", path=str(private)) is None and
         all(shutil.which(name, path=str(private)) == str(private / name) for name in ("cc", "ld", "as")),
         "private exact linker PATH is not Go-free")
    return private, tools


def main():
    need(ARTIFACT_ID > 0 and RUN_ID > 0 and ARTIFACT_BYTES > 0 and
         all(re.fullmatch(r"[0-9a-f]{64}",x) for x in (ARTIFACT_SHA,METHOD_SHA,TYPES_SHA,RECEIPT_SHA,RESULT_SHA)) and
         re.fullmatch(r"[0-9a-f]{40}",RUNTIME_RUST_SOURCE_BLOB),"unmeasured draft artifact pins")
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--rustc", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    artifact = physical(args.artifact)
    go = physical(args.go, executable=True)
    rustc = physical(args.rustc, executable=True)
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and not out.exists(), "proof output not fresh")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-original-mayreference-method-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        sources, controls=expected_sources(rows)
        report['abi_controls']=controls
        expected=EXPECTED
        native_root=out / 'native-source'
        native_root.mkdir(mode=0o700)
        for name,raw in NATIVE_FILES.items():
            target=native_root / name
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open('xb') as handle:handle.write(raw.encode())
        report["source_receipts"] = {name: {"sha256": sha(raw), "bytes": len(raw)} for name, raw in sources.items()}
        report["native_source_receipts"]={name:{"sha256":sha(raw.encode()),"bytes":len(raw.encode())} for name,raw in NATIVE_FILES.items()}
        report["prior_result_sha256"] = sha(rows["RESULT.json"])
        report["expected"] = {"rows": 24, "bytes": len(expected), "sha256": sha(expected)}
        for name, raw in sources.items():
            with (out / name).open("xb") as handle:
                handle.write(raw)
        private, linker = linker_path(out)
        report["linker_tools"] = linker
        rust_env = dict(os.environ, PATH=str(private), LC_ALL="C", TZ="UTC")
        need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust path unexpectedly contains Go")
        rust_version = run([rustc, "--version"], out, rust_env, 30)
        report["rust_profile"] = saved(rust_version, out, "rust-version")
        need(rust_version.returncode == 0 and rust_version.stdout.startswith(b"rustc 1.93.1 ") and not rust_version.stderr,
             "different actual pinned Rust toolchain")
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        go_env = {"PATH": os.environ["PATH"], "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
                  "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
                  "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
                  "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
                  "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                  "GOTOOLCHAIN": "local", "GOTELEMETRY": "off", "GOPROXY": "off", "GONOPROXY": "none",
                  "GOSUMDB": "off", "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none",
                  "GOINSECURE": "", "LC_ALL": "C", "TZ": "UTC"}
        go_version = run([go, "env", "GOVERSION"], out, go_env, 30)
        report["go_profile"] = saved(go_version, out, "go-version")
        need(go_version.returncode == 0 and go_version.stdout == b"go1.26.3\n" and not go_version.stderr,
             "different actual pinned Go toolchain")
        builds, bins, results = {}, {}, {}
        native_bin = out / "native"
        build = run([go, "build", "-trimpath", "-buildvcs=false", "-o", native_bin, "./cmd/fragment"], native_root, go_env, 180)
        builds["native"] = saved(build, out, "build-native")
        report["builds"] = builds
        need(build.returncode == 0, "isolated exact native method declaration build failed")
        bins["native"] = digest_file(native_bin)
        for label, opt in (("debug", "0"), ("release", "3")):
            binary = out / ("rust-" + label)
            build = run([rustc, "--edition=2021", "-C", "opt-level="+opt, "-C",
                         "linker="+linker["cc"]["path"], "-o", binary, out / "main.rs"], out, rust_env, 180)
            builds[label] = saved(build, out, "build-"+label)
            need(build.returncode == 0, "isolated generated original Rust fragment build failed: "+label)
            bins[label] = digest_file(binary)
        report["binaries"] = bins
        report["runs"] = results
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            result = run([binary], out, go_env if label == "native" else rust_env, 60)
            results[label] = saved(result, out, label)
            need(result.returncode == 0 and result.stdout == expected and not result.stderr,
                 "isolated exact original fragment parity differs: "+label)
        for name, raw in sources.items():
            need(physical(out / name).read_bytes() == raw, "isolated source custody changed")
        for name,raw in NATIVE_FILES.items():
            need(physical(native_root / name).read_bytes()==raw.encode(),"isolated native original source changed")
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            need(digest_file(binary) == bins[label], "isolated executable custody changed")
        for name, row in linker.items():
            actual = physical(Path(row["path"]), executable=True)
            need((private / name).resolve(strict=True) == actual and digest_file(actual) ==
                 {"sha256": row["sha256"], "bytes": row["bytes"]}, "exact linker custody changed")
        need(digest_file(artifact) == {"sha256": ARTIFACT_SHA, "bytes": ARTIFACT_BYTES},
             "prior finalized artifact custody changed")
        report["rust_build_and_run_go_free_path"] = True
        report["outcome"] = "actual_original_mayreference_fragment_isolated_native_rust_parity"
        return 0
    except (ProofError, OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired, zipfile.BadZipFile) as error:
        report["outcome"] = "runtime_only_proof_failure"
        report["reason"] = str(error)
        return 1
    finally:
        (out / "RESULT.json").write_text(json.dumps(report, sort_keys=True, indent=2)+"\n")
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
