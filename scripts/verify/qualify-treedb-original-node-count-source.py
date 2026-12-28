#!/usr/bin/env python3
"""Fresh actual original Node.Count private scalar receiver source/local IR diagnostic.
Use exact immutable selected-source setup and the original direct field return.
Record the first actual source/local/fragment boundary; no native/Rust execution.
"""
import argparse
from collections import Counter
import types
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import zipfile

helper_root=Path(os.environ["RG_EXACT_NODE_COUNT_SOURCE_HELPERS"]).resolve(strict=True)
common_path=helper_root/"scripts/verify/qualify-treedb-iterator-next-private-root-fragment.py"
common_bytes=common_path.read_bytes()
common_blob=hashlib.sha1(b"blob "+str(len(common_bytes)).encode()+b"\x00"+common_bytes).hexdigest()
if common_path.is_symlink() or common_path.resolve(strict=True)!=common_path or common_blob!="e51245839cad8312baebcb104738ce9f920e5a03":raise ValueError("different exact previous selected-source helper bytes")
# The pinned source-only helper has only standard Python imports. Execute
# the authenticated snapshot directly rather than a loader/cache reread.
common=types.ModuleType("previous_exact_selected_source_helpers")
common.__file__=str(common_path)
exec(compile(common_bytes,str(common_path),"exec"),vars(common))
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census=(
    getattr(common,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census"))
ProbeError=common.ProbeError
COMMAND,ADDITIONS=common.COMMAND,common.ADDITIONS
ORIGINAL="internal/node/node.go"
FILE_SHA="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"
ORIGINAL_ID="go.method/v1:treedb.dev/internal/node#Node.Count"
START,END=12255,12304
DECL_SHA="e60712e46b58c7c33270c032b2b76a89bbba1d473c86271b614fcbd7f3a0bca7"
BODY_SHA="230cd1a7e53e9177c41fc91c99dbdf167e2bdca0db0b711d949c235c643ed46e"
NODE_START,NODE_END=3441,4190
NODE_SHA="d19f86129cfa7eb1431e84bc56de32a20ac008c4698f9dde6879efac37508cf6"
def independent_root(raw,decls,selection):
    need(len(raw)==17532 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
         common.git_blob(raw)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1","different actual selected original Node source")
    body=raw[START:END];node=raw[NODE_START:NODE_END];decl=decls.get(ORIGINAL_ID)
    need(sha(body)==DECL_SHA and sha(body[body.index(b"{"):])==BODY_SHA and sha(node)==NODE_SHA and
         raw[12261:12262]==b"n" and raw[12295:12296]==b"n" and raw[12295:12302]==b"n.count" and
         raw[12288:12302]==b"return n.count" and node.splitlines()[1].lstrip().startswith(b"data ") and
         node.splitlines()[2].lstrip().startswith(b"count ") and node.splitlines()[2].split()[1]==b"uint16",
         "different exact original Node direct field/type/return source")
    need(decl is not None and decl["id"]==ORIGINAL_ID and decl["go_file"]==ORIGINAL and decl["go_sha256"]==FILE_SHA and
         decl["go_start"]==START and decl["go_end"]==END and decl["declaration_sha256"]==DECL_SHA and decl["body_sha256"]==BODY_SHA and
         decl["go_signature"]=="func() uint16" and decl["function"]=="Count" and decl["role"]=="method" and
         decl["status"]=="source_checked_unprobed" and not decl["generic"],"different actual direct original Count declaration")
    return decl

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need("focused_source_calls" not in checked and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented actual local body")
        return "original_node_count_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_direct_static_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and "local_body" not in focus,
            "incomplete focus invented checked original local IR")
        return "original_node_count_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False,"root_independently_source_checked":root is not None}
    return None

def verify_graph_free_controls():
    incomplete={"diagnostic_roster_complete":False,"failure":"measured fixture refusal"}
    complete={"diagnostic_roster_complete":True}
    unavailable={"status":"root_unavailable","failure":"measured root missing","bodies":[],"sites":[]}
    need(graph_free_boundary(incomplete,None,None)[0]=="original_node_count_checked_source_refused" and
         graph_free_boundary(complete,unavailable,None)[0]=="original_node_count_focus_refused","different graph-free source reporting control")
    try:graph_free_boundary(complete,{**unavailable,"local_body":{"status":"local_ir_checked"}},None)
    except ProbeError:pass
    else:raise ProbeError("accepted invented local body on actual graph-free refusal")

def verified_count_ir(local):
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    receiver=local["receiver"]
    need(receiver["name"]=="n" and receiver["type"]=="*treedb.dev/internal/node.Node" and receiver["symbol"]>0 and
        receiver["span"]==span(12261,12262) and not local.get("formal_rows") and not local.get("calls") and
        not local.get("branches") and not local.get("jumps") and not local.get("returned_receiver_descriptors"),
        "different actual checked direct receiver/formal/call boundary")
    need((local["blocks"],local["instructions"],local["values"],local["places"])==(1,2,2,3) and local["operations"]=={"load":2},
        "different exact ordinary direct receiver read frame")
    places={r["id"]:r for r in local["place_rows"]};values={r["id"]:r for r in local["value_rows"]}
    need(len(places)==3 and len(values)==2,"different exact unique physical source rows")
    rec,field=local["instruction_rows"]
    need((rec["block"],rec["index"],rec["op"],rec["span"])==(1,0,"load",span(12295,12296)) and
         (field["block"],field["index"],field["op"],field["span"])==(1,1,"load",span(12295,12302)) and
        all(not r["inputs"] and len(r["results"])==len(r["places"])==1 for r in (rec,field)),
        "different actual ordered source receiver and scalar field samples")
    rec_value,field_value=rec["results"][0],field["results"][0]
    need(values[rec_value]["type"]==receiver["type"] and values[rec_value]["span"]==span(12295,12296) and
        values[field_value]["type"]=="uint16" and values[field_value]["span"]==span(12295,12302),"different exact typed receiver/field SSA")
    slot=places[rec["places"][0]];f=places[field["places"][0]];d=places[f["parent"]]
    need(slot["kind"]=="symbol" and slot["symbol"]==receiver["symbol"] and slot["type"]==receiver["type"] and slot["span"]==span(12295,12296) and
        d["kind"]=="deref" and d["type"]=="treedb.dev/internal/node.Node" and d["base"]==rec_value and d["span"]==span(12295,12302) and
        not d.get("parent") and not d.get("index") and not d.get("symbol") and
        f["kind"]=="field" and f["type"]=="uint16" and f["field_path"]==[1] and f["span"]==span(12295,12302) and
        not f.get("base") and not f.get("index") and not f.get("symbol") and len({slot["id"],d["id"],f["id"]})==3,
        "different exact checked receiver dereference to scalar field storage")
    need(len(local["returns"])==1 and local["returns"][0]=={"block":1,"inputs":[field_value],"use_result_slots":False,"span":span(12288,12302)},
        "different actual direct returned scalar source/SSA")
    return {"receiver_symbol":receiver["symbol"],"receiver_value":rec_value,"receiver_place":slot["id"],
        "deref_place":d["id"],"field_place":f["id"],"field_ordinal":1,"field_value":field_value,
        "return_value":field_value,"field_type":"uint16","direct_read_only":True,"no_general_layout_or_application_authority":True}
def observe_count(diagnostics,reject,selection,receipt,report,source):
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
    if admission.get("diagnostic_fragment_only_stop"):
        need(first is None and reject["detail"]=="explicit focused local fragment report-only observation; normal source preflight complete" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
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
         not focus.get("root_cut_fragment_requested"),"different exact actual pointer-receiver local body source route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_root(raw,decls,selection)
        report["checked_source"]["root"]=root
        report["source_field"]={"go_start":12295,"go_end":12302,"field_name":"count","field_ordinal":1,"field_type":"uint16",
            "node_type_start":NODE_START,"node_type_end":NODE_END,"node_type_sha256":NODE_SHA}
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    need(root is not None and focus["status"]=="complete_static_census" and focus["bodies"]==[root] and focus["sites"]==[] and
        not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,"different actual complete no-call direct receiver source census")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":[]}
    local=focus["local_body"]
    need(local["schema"]=="go2rust-archive-diagnostic-focused-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and isinstance(local.get("fragment"),dict),
        "different actual checked direct receiver structural source scope")
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and all(local.get(k,0)==0 for k in ("blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns")) and
            local["fragment"]["status"]=="blocked_by_local_ir" and not any(k.endswith("receipt") for k in local["fragment"]),
            "refused local Count root invented physical rows or fragment")
        report["fragment"]={"status":"blocked_by_local_ir"}
        return "original_node_count_local_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and
        len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        Counter(r["op"] for r in local["instruction_rows"])==local["operations"],"different complete verified local scalar read receipt")
    report["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    report["physical_scalar_read"]=verified_count_ir(local)
    for broken in ("field_path","receiver_symbol"):
        altered=json.loads(json.dumps(local))
        if broken=="field_path":next(r for r in altered["place_rows"] if r["kind"]=="field")["field_path"]=[0]
        else:altered["receiver"]["symbol"]+=1
        try:verified_count_ir(altered)
        except (ProbeError,KeyError):pass
        else:raise ProbeError("accepted copied scalar field/receiver source alteration")
    fragment=local["fragment"]
    need(fragment["status"]=="refused" and isinstance(fragment.get("failure"),str) and fragment["failure"] and not any(k.endswith("receipt") for k in fragment),
        "unexpected source-only renderer result; no independent scalar emission grant")
    report["fragment"]={"status":"refused","failure":fragment["failure"],"copied_source_physical_controls":2}
    return "original_node_count_private_fragment_refused"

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
    report = {"schema": "rg-fresh-original-node-count-private-fragment/v1",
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
        report["outcome"]=observe_count(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"] not in ("original_node_count_local_ir_refused","original_node_count_private_fragment_refused","original_node_count_checked_source_refused","original_node_count_focus_refused"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","source_field","physical_scalar_read","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
