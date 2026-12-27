#!/usr/bin/env python3
"""Fresh actual original ensureScratch checked no-cut receiver descriptor IR, diagnostic only.
Use the earlier exact immutable selected-source setup/roster helpers,
but independently pin this different root and its complete source sites.
Only private ordinary Rust source emission; no startup, native application or Rust execution.
"""
import argparse
from collections import Counter
import importlib.util
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import zipfile

parent=Path(__file__).resolve(strict=True).parent
common_path=parent/"qualify-treedb-iterator-next-private-root-fragment.py"
common_bytes=common_path.read_bytes()
common_blob=hashlib.sha1(b"blob "+str(len(common_bytes)).encode()+b"\x00"+common_bytes).hexdigest()
if common_path.is_symlink() or common_blob!="e51245839cad8312baebcb104738ce9f920e5a03":raise ValueError("different exact previous selected-source helper bytes")
spec=importlib.util.spec_from_file_location("previous_exact_selected_source_helpers",common_path)
if spec is None or spec.loader is None:raise ValueError("missing exact selected source setup helper")
common=importlib.util.module_from_spec(spec);spec.loader.exec_module(common)
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census=(
    getattr(common,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census"))
ProbeError=common.ProbeError
COMMAND,ADDITIONS=common.COMMAND,common.ADDITIONS
ORIGINAL="internal/tree/iterator.go"
FILE_SHA="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"
PIN_ROWS=[["ensureScratch","go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.ensureScratch",
           5295,5564,"dadf5125f90a509e32f7f0f585a987ece0e19fc5c6b21cf661d8428212458857",
           "6a7e79b6c6b42ca6b629b28108ba8662050904c800400e14cadc7057d9eec4b9","func(size int) []byte"]]
PINS={row[0]:row[1:] for row in PIN_ROWS}
ORIGINAL_ID=PINS["ensureScratch"][0]
SITE_TEXT=[["cap(s.keyScratch)","builtin","cap",1],["make([]byte, size)","builtin","make",1]]

def independent_source(raw,decls):
    need(len(raw)==53600 and sha(raw)==FILE_SHA,"different actual original iterator source")
    checked={}
    for name,(ident,start,end,decl_sha,body_sha,sig) in PINS.items():
        data=raw[start:end]
        row=decls.get(ident)
        need(sha(data)==decl_sha and sha(data[data.index(b"{"):])==body_sha and row is not None and
            row["id"]==ident and row["go_file"]==ORIGINAL and row["go_sha256"]==FILE_SHA and
            row["go_start"]==start and row["go_end"]==end and row["declaration_sha256"]==decl_sha and
            row["body_sha256"]==body_sha and row["go_signature"]==sig and row["function"]==name and
            row["role"]=="method" and
            row["status"]=="source_checked_unprobed" and not row["generic"],
            "different independently pinned actual source declaration/body/signature "+name)
        checked[name]=row
    return checked

def expected_sites(raw,root):
    spans={}
    for text,kind,name,count in SITE_TEXT:
        word=text.encode();start=root["go_start"];end=root["go_end"];positions=[]
        while True:
            at=raw.find(word,start,end)
            if at<0:break
            positions.append(at);start=at+1
        need(len(positions)==count,"different actual independent source site text census "+text)
        for at in positions:
            need(at not in spans,"ambiguous independent source site")
            spans[at]=(at+len(word),sha(word),kind,name)
    need(len(spans)==2,"different exact independent original call site count")
    return dict(sorted(spans.items()))

def verify_descriptor_fragment(local,descriptor,places,values):
    frag=local["fragment"]
    need(frag["status"]=="fragment_rendered" and frag["root"]==ORIGINAL_ID and frag["full_root_control"] is True and
         frag["full_go_layout"] is False and frag["application_authority"] is False and frag["cut_implementation_authority"] is False and
         not frag.get("cuts") and not frag.get("cut_trait_rust") and not frag.get("cut_trait_sha256") and not frag.get("error_read_cuts") and
         frag["explicit_unsupported_panic_edges"]==0 and frag["error_nilness_only"] is False and
         frag["receiver"]["go_type"]=="*treedb.dev/internal/tree.combinedLeafKeyState" and
         frag["params"]==[{"go_type":"int","rust_type":"i64"}] and len(frag["results"])==1 and
         frag["results"][0]["go_type"] in ("[]byte","[]uint8") and frag["results"][0]["rust_type"]=="crate::go_memory::Slice<u8>",
         "different actual private ordinary descriptor source/ABI scope")
    rust=frag["rust_fragment"];types=frag["rust_types"]
    need(sha(rust.encode())==frag["rust_sha256"] and sha(types.encode())==frag["rust_types_sha256"] and
         len(frag["records"])==1 and frag["records"][0]["go_type"]=="treedb.dev/internal/tree.combinedLeafKeyState" and
         {row["path"] for row in frag["runtime_assets"]}=={"go_memory.rs"} and
         set(re.findall(r"crate::([A-Za-z0-9_]+)::",rust+types))=={"go_memory","go_memory_types"},
         "different actual ordinary descriptor source/record/runtime asset roster")
    field_by_place={r["place"]:r for r in local["fields"]}
    expected=[]
    def mark(value,text):expected.append(f"t_{value} = "+text+";")
    def index(value):return f"i64::try_from(t_{value}.clone()).unwrap_or(-1)"
    for op in local["instruction_rows"]:
        kind=op["op"];inputs=op["inputs"];results=op["results"]
        if kind=="cap":mark(results[0],f"(t_{inputs[0]}).cap()")
        if kind=="make":
            need(len(inputs)==1,"different actual source length-only make")
            n=index(inputs[0]);mark(results[0],f"crate::go_memory::Slice::make({n}, {n})")
        if kind=="slice_view":
            need(len(inputs)==2 and op["bound_mask"]==2,"different actual high-only descriptor view")
            mark(results[0],f"(t_{inputs[0]}).view(None, Some({index(inputs[1])}), None)")
        if kind=="store":
            field=field_by_place[op["places"][0]]
            parent=places[places[field["place"]]["parent"]]
            name=f"f_{field['ordinal']}_g_{field['name']}"
            projection=f"((t_{parent['base']}).deref_place()).field({field['ordinal']}, |v| &v.{name}, |v| &mut v.{name})"
            expected.append(f"({projection}).store((t_{inputs[0]}).clone());")
        if kind=="binary":
            need(op["token"] in ("==","<"),"different actual original scalar comparison")
            mark(results[0],f"(t_{inputs[0]} {op['token']} t_{inputs[1]})")
    for row in local["returns"]:
        expected.append(f"return t_{row['inputs'][0]}.clone();")
    need(len(expected)==10 and len(frag["writes"])==2,"different complete actual significant descriptor emitted source roster")
    for role,write in zip(sorted((r for r in descriptor["rows"] if r["role"]=="field_write"),key=lambda r:(r["block"],r["instruction"])),
                          sorted(frag["writes"],key=lambda r:(r["block"],r["instruction"]))):
        need(write["block"]==role["block"] and write["instruction"]==role["instruction"] and write["value"]==role["value"] and
             write["field"]==field_by_place[role["place"]],"different actual emitted descriptor write source and physical binding")
    def check(raw,digest):
        need(sha(raw.encode())==digest and raw.startswith("pub fn "+frag["rust_symbol"]+"(") and "RootCuts" not in raw,"different exact ordinary emitted descriptor text")
        lines=[line.strip() for line in raw.splitlines() if line.strip()]
        need(all(lines.count(line)==1 for line in expected) and
             raw.count(".store(")==2 and raw.count(".view(")==1 and raw.count(".cap()")==1 and
             raw.count("return t_")==3 and raw.count("crate::go_memory::Slice::make(")==2,
             "different actual complete emitted descriptor operation and return census")
    check(rust,frag["rust_sha256"])
    store=next(line for line in expected if ".store(" in line)
    mutated=rust.replace(store,"",1)
    need(mutated!=rust,"missing actual emitted copied descriptor store oracle")
    try:check(mutated,sha(mutated.encode()))
    except ProbeError:pass
    else:raise ProbeError("accepted omitted descriptor store with recomputed emitted digest")
    check(rust,frag["rust_sha256"])
    return {"rust_symbol":frag["rust_symbol"],"rust_sha256":frag["rust_sha256"],"rust_types_sha256":frag["rust_types_sha256"],
            "writes":frag["writes"],"records":frag["records"],"runtime_assets":frag["runtime_assets"],
            "full_root_control":True,"cut_trait":False,"copied_omitted_store_refused":True}

def observe_private_root(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed.get("archived_source_input") is None and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual source-only private-root observation")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==ORIGINAL_ID and
        not admission.get("diagnostic_local_body") and not admission.get("diagnostic_local_fragment") and
        not admission.get("diagnostic_focus_cuts_only") and admission["diagnostic_focus_cut_local_ir"] is True and
        admission["diagnostic_focus_cut_fragment"] is True and admission["typecheck_started"] is False and
        admission["selected_package_rows"]==selection["package_count"] and admission["external_module_pins"]==selection["external_module_count"] and
        admission["external_package_rows"]==selection["external_package_rows"],"different actual selected source preflight profile")
    verify_external_pins(admission["selected_source_input"],selection,receipt,diagnostic=True)
    modules,packages=admission["modules"],admission["packages"]
    verify_admission_package_files(packages,selection)
    need([r["package"] for r in packages]==sorted(r["import"] for r in selection["roster"] if not r["standard"]) and
        [(r["path"],r["version"],r["language"]) for r in modules]==[(p["Path"],p["Version"],p["Language"]) for p in selection["external_pins"]],
        "different actual source preflight owner roster")
    for row in modules:
        need(row["status"] in ("refused","manifest_authenticated"),"unknown actual module admission status")
        if row["status"]=="manifest_authenticated":
            pin=next(x for x in selection["external_pins"] if x["Path"]==row["path"]);manifest=row.get("manifest") or {}
            need(row.get("archive_h1")==pin["Sum"] and row.get("go_mod_sha256") and manifest.get("sha256")==row["go_mod_sha256"] and manifest.get("language")==pin["Language"],"different actual authenticated module receipt")
    need(all(r["status"] in ("blocked_by_module","refused","source_preflight_checked") for r in packages),"different actual package admission status")
    verified_refusal_census(modules,packages)
    first=next((r for r in modules if r["status"]=="refused"),None)
    if first is None:first=next((r for r in packages if r["status"]=="refused"),None)
    if admission.get("diagnostic_focus_cuts_only_stop"):
        need(first is None and reject["detail"]=="explicit root cuts-only checked source report stop" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
    else:need(first is not None and first["failure"]==reject["detail"],"different actual first ordered preflight refusal")
    checked=admission["diagnostic_checked_source"]
    rows=verify_compact_checked_census(checked,selection)
    if not checked["diagnostic_roster_complete"]:
        need(isinstance(checked.get("failure"),str) and checked["failure"] and not checked.get("focused_source_calls") and not rows,
             "incomplete compact checked source invented focus payload")
        report["checked_source"]={"complete":False,"failure":checked["failure"]}
        return "original_ensure_scratch_checked_source_refused"
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual checked declaration")
            decls[row["id"]]=row
    raw=physical(source/ORIGINAL).read_bytes()
    need(selection["local_source_pins"][ORIGINAL]==sha(raw),"different selected actual local original file")
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus["root_cut_fragment_requested"] is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact root-only IR route")
    sites,cuts=focus["sites"],focus.get("cut_declarations",[])
    report["checked_source"]={"packages":checked["typechecked_packages"],"declarations":checked["checked_declarations"]}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and focus["failure"] and
            focus["bodies"]==[] and sites==[] and cuts==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        report["focus"]={"status":focus["status"],"failure":focus["failure"],"complete":False}
        return "original_ensure_scratch_root_focus_refused"
    exact=independent_source(raw,decls);root=exact["ensureScratch"];report["checked_source"]["root"]=root
    expected=expected_sites(raw,root)
    need(focus["status"]=="complete_root_cut_census" and not focus.get("failure") and focus["bodies"]==[root] and
        len(sites)==len(expected) and cuts==[],
        "different exact complete root and zero checked cuts")
    actual_starts=[]
    cut_counts=Counter()
    for edge in sites:
        site=edge["site"];start,end=site["go_start"],site["go_end"]
        need(start in expected and start not in actual_starts and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and
            site["go_sha256"]==FILE_SHA and site["invocation"]=="call" and not site.get("generic") and not site.get("closure_depth"),
            "different actual original root call geometry")
        end_pin,site_sha,kind,name=expected[start]
        need(end==end_pin and sha(raw[start:end])==site_sha==site["call_sha256"] and site["kind"]==kind,
            "different actual checked source call bytes/type")
        actual_starts.append(start)
        need(kind=="builtin" and site["target_name"]==name and not site.get("target") and not edge.get("boundary") and
             not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different actual checked builtin boundary")
    need(actual_starts==list(expected) and not cut_counts,"different complete actual direct root call census/order")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False,
        "different actual private IR scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":len(sites),"cut_declarations":cuts,
        "root_calls":sites,"cut_counts":dict(cut_counts),"transitive_graph_complete":False}
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
            all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias","read_indexes","error_reads","receiver_descriptor")),
            "refused private IR presented phantom physical rows")
        return "original_ensure_scratch_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("type_rows","blocks","instructions","values","places")) and
        len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        Counter(r["op"] for r in local["instruction_rows"])==local["operations"] and len(local["calls"])==sum(cut_counts.values()),
        "different actual independently bounded structural IR receipt")
    need(local["calls"]==[],
        "different actual structural IR checked cut target census")
    descriptor=local["receiver_descriptor"]
    need(descriptor["emission_authority"] is False and descriptor["source_operations"]==18 and descriptor["descriptor_stores"]==2 and
         descriptor["conditions"]==3 and descriptor["returns"]==3 and len(descriptor["rows"])==24,
         "different actual bounded receiver descriptor source operation census")
    roles={"size_formal":b"size","integer_constant":b"0","integer_comparison":None,"field_read":None,"field_write":b"s.keyScratch",
           "allocated_empty_descriptor":b"[]byte{}","nil_descriptor":b"nil","descriptor_capacity":b"cap(s.keyScratch)",
           "allocate_descriptor":b"make([]byte, size)","resize_descriptor":b"s.keyScratch[:size]","conditional_branch":None,"return_descriptor":None}
    counts=Counter(row["role"] for row in descriptor["rows"])
    need(counts=={"size_formal":4,"integer_constant":1,"integer_comparison":2,"field_read":4,"field_write":2,
                   "allocated_empty_descriptor":1,"nil_descriptor":1,"descriptor_capacity":1,"allocate_descriptor":1,"resize_descriptor":1,
                   "conditional_branch":3,"return_descriptor":3},"different exact source descriptor role roster")
    instruction={(r["block"],r["index"]):r for r in local["instruction_rows"]}
    values={r["id"]:r for r in local["value_rows"]}
    places={r["id"]:r for r in local["place_rows"]}
    returns={r["block"]:r for r in local["returns"]}
    seen=set()
    for row in descriptor["rows"]:
        span=row["source"];a,b=span["go_start"],span["go_end"];key=(a,b,row["role"])
        need(span["known"] is True and root["go_start"]<=a<b<=root["go_end"] and key not in seen and row.get("value") in values,
             "different actual independently selected descriptor extent and value")
        seen.add(key);text=raw[a:b]
        if roles[row["role"]] is not None:need(text==roles[row["role"]],"different independently pinned descriptor expression bytes")
        if row["role"]=="integer_comparison":need(text in (b"size == 0",b"cap(s.keyScratch) < size"),"different actual checked original comparison")
        if row["role"]=="field_read":need(text in (b"s.keyScratch",b"s.fixedScratch"),"different actual checked original direct field read")
        if row["role"]=="conditional_branch":
            need(text.startswith(b"if ") and (row["block"],row["instruction"]) not in instruction,"different actual checked original branch")
        elif row["role"]=="return_descriptor":
            need(text in (b"return []byte{}",b"return nil",b"return s.keyScratch") and returns[row["block"]]["inputs"]==[row["value"]] and
                 returns[row["block"]]["use_result_slots"] is False,"different actual original sampled descriptor return")
        else:
            op=instruction[(row["block"],row["instruction"])]
            if row["role"]=="field_write":
                need(op["op"]=="store" and op["inputs"]==[row["value"]] and op["places"]==[row["place"]] and
                     places[row["place"]]["span"]==span,"different actual original descriptor store")
            else:
                need(op["results"]==[row["value"]] and values[row["value"]]["span"]==span,"different actual sampled descriptor producer")
    need(local["operations"].get("make")==1 and local["operations"].get("slice_view")==1 and local["operations"].get("cap")==1 and
         local["operations"].get("store")==2 and local["operations"].get("composite")==1,"different independent physical descriptor operation census")
    report["descriptor_proof"]=descriptor
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["local_ir"]["formal_rows"]=local["formal_rows"]
    report["local_ir"]["returns"]=local["returns"]
    report["local_ir"]["slice_and_store_rows"]=[r for r in local["instruction_rows"] if r["op"] in ("store","slice_view","make","cap")]
    report["local_ir"]["fields"]=local["fields"]
    report["fragment"]=verify_descriptor_fragment(local,descriptor,places,values)
    return "original_ensure_scratch_private_fragment_rendered"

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
    report = {"schema": "rg-fresh-original-ensure-scratch-private-fragment/v1",
              "compiler_sha256": sha(compiler.read_bytes()),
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
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-next-source-probe"],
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
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-iterator-next-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-cut-local-ir", "--archive-admission-focus-cut-fragment", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_private_root(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"]!="original_ensure_scratch_private_fragment_rendered")
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","descriptor_proof","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
