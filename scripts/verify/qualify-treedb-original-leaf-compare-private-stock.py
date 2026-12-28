#!/usr/bin/env python3
"""Fresh actual original compareLeafKey private checked stock source attempt, diagnostic only.
Use exact immutable prior selected-source setup helpers; independently pin this different original root and complete nineteen source sites, including checked BigEndian Uint64/Uint32 and bytes.Compare.
No ordinary startup, native application, Rust compilation or execution. Explicit private generated source only.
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
common_path=Path(os.environ["RG_EXACT_COMPARE_SOURCE_HELPERS"]).resolve(strict=True)/"scripts/verify/qualify-treedb-iterator-next-private-root-fragment.py"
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
ORIGINAL="internal/node/leaf.go"
FILE_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
ORIGINAL_ID="go.func/v1:treedb.dev/internal/node#compareLeafKey"
DECL_START,DECL_END=939,3132
DECL_SHA="33c1c5cb3935771fa9059318b70a7554847783f14fc832f1f40c9d9159b34c7f"
BODY_SHA="1d105f4d848e55486e48b4aff703e3f9eaec428d845acc19aba94887f2128b69"
SITES=[
    (989,995,b"len(a)","builtin","","len"),
    (997,1003,b"len(b)","builtin","","len"),
    (1080,1110,b"binary.BigEndian.Uint64(a[:8])","opaque_callable","encoding/binary","Uint64"),
    (1120,1150,b"binary.BigEndian.Uint64(b[:8])","opaque_callable","encoding/binary","Uint64"),
    (1272,1317,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1329,1374,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1557,1589,b"binary.BigEndian.Uint64(a[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1599,1631,b"binary.BigEndian.Uint64(b[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1733,1778,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1789,1834,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2027,2060,b"binary.BigEndian.Uint64(a[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2071,2104,b"binary.BigEndian.Uint64(b[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2192,2237,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2248,2293,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2465,2494,b"bytes.Compare(a[16:], b[16:])","opaque_callable","bytes","Compare"),
    (2525,2555,b"binary.BigEndian.Uint32(a[:4])","opaque_callable","encoding/binary","Uint32"),
    (2565,2595,b"binary.BigEndian.Uint32(b[:4])","opaque_callable","encoding/binary","Uint32"),
    (2695,2740,b"binary.BigEndian.Uint32(a[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
    (2751,2796,b"binary.BigEndian.Uint32(b[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
]

def independent_root(raw,decls,selection):
    need(len(raw)==82913 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
         common.git_blob(raw)=="913593ff4c8dfe486f62f51879f3d9b9e090bce6","different actual selected original tree source")
    body=raw[DECL_START:DECL_END];row=decls.get(ORIGINAL_ID)
    need(sha(body)==DECL_SHA and sha(body[body.index(b"{"):])==BODY_SHA and row is not None and
         row["id"]==ORIGINAL_ID and row["go_file"]==ORIGINAL and row["go_sha256"]==FILE_SHA and row["go_start"]==DECL_START and row["go_end"]==DECL_END and
         row["declaration_sha256"]==DECL_SHA and row["body_sha256"]==BODY_SHA and row["go_signature"]=="func(a []byte, b []byte) int" and
         row["function"]=="compareLeafKey" and row["role"]=="function" and row["status"]=="source_checked_unprobed" and not row["generic"],
         "different independently pinned checked original compare declaration")
    need(all(raw[a:b]==part for a,b,part,_,_,_ in SITES),"different exact original complete stock/builtin call text")
    return row

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented actual local body")
        return "original_leaf_compare_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_direct_static_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and not focus.get("local_body"),
            "incomplete focus invented checked original local IR")
        return "original_leaf_compare_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False}

def verify_graph_free_controls():
    checked={"diagnostic_roster_complete":False,"failure":"checked source refused"}
    outcome,row=graph_free_boundary(checked,None,None)
    need(outcome=="original_leaf_compare_checked_source_refused" and row["complete"] is False,"different graph-free checked refusal classification")
    checked={"diagnostic_roster_complete":True}
    focus={"complete_direct_static_census":False,"status":"root_unavailable","failure":"root unavailable","bodies":[],"sites":[]}
    outcome,row=graph_free_boundary(checked,focus,None)
    need(outcome=="original_leaf_compare_focus_refused" and row["complete"] is False,"different graph-free focus refusal classification")
    for bad_checked,bad_focus in (
        ({"diagnostic_roster_complete":False,"failure":"checked source refused","focused_source_calls":{}},focus),
        (checked,{**focus,"bodies":[{"forged":True}]}),
        (checked,{**focus,"sites":[{"forged":True}]}),
        (checked,{**focus,"local_body":{"forged":True}}),
    ):
        try:
            graph_free_boundary(bad_checked,bad_focus,None)
        except (ProbeError,ValueError):
            continue
        raise ValueError("graph-free refusal accepted phantom checked source authority")

def observe_compare(diagnostics,reject,selection,receipt,report,source):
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
        admission["diagnostic_local_body"] is True and admission["diagnostic_local_fragment"] is True and
        not admission.get("diagnostic_focus_cuts_only") and not admission.get("diagnostic_focus_cut_local_ir") and
        not admission.get("diagnostic_focus_cut_fragment") and admission["typecheck_started"] is False and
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
    if first is None:
        need(reject["detail"]=="explicit focused local fragment report-only observation; normal source preflight complete" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
    else:need(first is not None and first["failure"]==reject["detail"],"different actual first ordered preflight refusal")
    checked=admission["diagnostic_checked_source"]
    rows=verify_compact_checked_census(checked,selection)
    report["checked_source"]={"packages":checked.get("typechecked_packages",0),"declarations":checked.get("checked_declarations",0),
        "complete":checked["diagnostic_roster_complete"],"root":None}
    if not checked["diagnostic_roster_complete"]:
        outcome,report["focus"]=graph_free_boundary(checked,None,None)
        return outcome
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual checked declaration")
            decls[row["id"]]=row
    raw=physical(source/ORIGINAL).read_bytes()
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["local_body_requested"] is True and focus["local_fragment_requested"] is True and not focus.get("root_cuts_only") and not focus.get("root_cut_local_ir_requested") and
         not focus.get("root_cut_fragment_requested"),"different exact actual receiverless local body source route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_root(raw,decls,selection)
        report["checked_source"]["root"]=root
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    need(root is not None and focus["status"]=="complete_static_census" and focus["bodies"]==[root] and len(focus["sites"])==len(SITES)==19 and
         not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,
         "different complete actual direct checked receiverless source census")
    endian=[]
    for row,(a,b,part,kind,pkg,name) in zip(focus["sites"],SITES):
        site=row["site"]
        need(site["owner"]==ORIGINAL_ID and site["kind"]==kind and site["invocation"]=="call" and site["go_file"]==ORIGINAL and
             site["go_start"]==a and site["go_end"]==b and site["go_sha256"]==FILE_SHA and site["call_sha256"]==sha(part) and
             site["target_name"]==name and site.get("target_package","")==pkg and not site.get("target") and not site.get("generic") and not site.get("closure_depth"),
             "different complete actual checked compare source call identity")
        if kind=="builtin":
            need(not row.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different ordinary len source boundary")
        else:
            need(row["boundary"]=="opaque_package","different explicit opaque stock boundary")
            if pkg=="encoding/binary":
                need(site["receiver"]=="encoding/binary.bigEndian" and site["selection"]==[6 if name=="Uint64" else 5] and not site.get("selection_indirect"),
                     "different checked canonical endian selection source")
                endian.append(name)
            else:need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different direct bytes.Compare source")
    need(Counter(endian)=={"Uint64":12,"Uint32":4},"different actual same checked endian method selection")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":focus["sites"]}
    local=focus["local_body"]
    need(local["schema"]=="go2rust-archive-diagnostic-focused-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
         local["startup_expanded"] is False and local["emission_authority"] is False and isinstance(local.get("fragment"),dict),
         "different actual receiverless local structural authority")
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
             all(local.get(k,0)==0 for k in ("blocks","instructions","values","places")) and
             all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns")) and local["fragment"]["status"]=="blocked_by_local_ir",
             "refused local root invented physical rows")
        return "original_leaf_compare_local_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("blocks","instructions","values","places")) and
         len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
         Counter(r["op"] for r in local["instruction_rows"])==local["operations"] ,
         "different complete actual verified receiverless local structural receipt")
    report["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    # A positive structure is a measured local root, not independent
    # emitted semantics. This fresh attempt records precise first
    # compiler boundary or retained actual source; any new stock
    # admission must be qualified before runtime or authority claims.
    calls=local["calls"];opaque=[r["site"] for r in focus["sites"] if r.get("boundary")=="opaque_package"]
    need(len(calls)==len(opaque)==17 and all(row["site"]==site and row.get("instance",0)>0 and not row.get("type_args") for row,site in zip(calls,opaque)),
         "different independently retained stock physical call site roster")
    for row in calls:
        inputs=row["input_types"];results=row["result_types"]
        need((len(inputs)==1 and all(x in ("[]byte","[]uint8") for x in inputs) and results==[{"Uint64":"uint64","Uint32":"uint32"}[row["site"]["target_name"]]]) if row["site"]["target_name"] in ("Uint64","Uint32") else
             (len(inputs)==2 and all(x in ("[]byte","[]uint8") for x in inputs) and results==["int"]),
             "different actual checked compare stock call input/result shape")
    report["local_ir"]["calls"]=calls
    fragment=local["fragment"];report["fragment"]={"status":fragment["status"],"failure":fragment.get("failure")}
    if fragment["status"]=="refused":
        need(isinstance(fragment.get("failure"),str) and fragment["failure"],"different exact measured private fragment refusal")
        return "original_leaf_compare_private_fragment_refused"
    need(fragment["status"]=="fragment_rendered" and not fragment.get("failure"),"different actual retained emitted fragment state")
    receipts=[(name,row) for name,row in fragment.items() if name.endswith("receipt") and isinstance(row,dict)]
    need(len(receipts)==1,"different actual single private source receipt")
    name,row=receipts[0];rust=row.get("rust_fragment")
    need(isinstance(rust,str) and 0<len(rust.encode())<=128<<10 and sha(rust.encode())==row.get("rust_sha256"),"different actual emitted private source digest")
    report["fragment"].update({"receipt_kind":name,"rust_sha256":row["rust_sha256"],"rust_symbol":row.get("rust_symbol"),"source_receipt_present":True})
    return "original_leaf_compare_private_fragment_observed"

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
    report = {"schema": "rg-fresh-original-leaf-compare-private-stock/v1",
              "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        verify_graph_free_controls()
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
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--archive-admission-local-fragment", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_compare(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"] not in ("original_leaf_compare_private_fragment_observed","original_leaf_compare_local_ir_refused","original_leaf_compare_private_fragment_refused"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
