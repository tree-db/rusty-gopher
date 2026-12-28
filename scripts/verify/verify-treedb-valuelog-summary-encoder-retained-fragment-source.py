#!/usr/bin/env python3
"""Reauthenticate the already rendered original encoder receipt only.

The exact prior source observation reached emitted-source verification but
its harness compared a composed formatter against the raw embed alone.
This distinct verifier consumes only the finalized retained diagnostics
and exact public Git source bytes. No Go compiler, native, Rust, application,
cache setup, Go list or original source observation is replayed.
"""
import argparse
import copy
import hashlib
import io
import json
from pathlib import Path
import stat
import sys
import zipfile

HERE=Path(__file__).resolve(strict=True).parent
WITNESS=HERE/"qualify-treedb-valuelog-summary-encoder-broad-callback-fragment.py"
WITNESS_BLOB="344ff4438630b2cbc98e667f58843ed0a00abff3"
BASE=HERE/"qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
BASE_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"
ARTIFACT=18010355388
ZIP_SIZE=1514899
ZIP_SHA="5a3aa954ad645ad8405890a758717754a93e050e302f589d562d7eecb024f067"
RESULT_SHA="cb24639d1284c1ff96d5f2b83938adcb79ff4cf3a70dedc0e85020d6700bfb9f"
DIAG_SIZE=10317144
DIAG_SHA="00e4fb499bea6afb9d452bc932644baeb0e1da48644af0638dcbd635706c8715"
SOURCE_HEAD="1d192ffdb27398a894dd1d5b0a62cc15746b32fa"
FORMAT_HEAD="6f8a2ddef653b5923f474cffc67757ad07bc3a37"
FORMAT_TREE="de28e8a9fe49a6b51c318db0df6589f9f8a6c6c2"
FORMAT_REL="docs/evidence/treedb-valuelog-summary-decoder-2026-12-27/decoder/go_fmt_scalar.rs"
FORMAT_BLOB="aab5f29a7e08f4bcfd2824632f51aba789e54b7f"
FORMAT_SIZE=77657
FORMAT_SHA="4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
COMPOSER_PINS={"internal/compiler/typed_ir_fmt_assets.go":"ddee20eab379e323fdad118483e83c61e267b732",
 "internal/compiler/runtime/go_fmt_scalar.rs":"5409b8939565a69a8082a9e17c1c7608a60911fe",
 "internal/compiler/go_shortest_float.go":"65300711efb8124f2d4c796db43b27caff64a56b"}
OUTCOME="retained_original_summary_encoder_fragment_source_reauthenticated_no_execution"
MEMBERS={"RESULT.json","diagnostics.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr",
         "go-list.stdout","go-list.stderr","translate.stdout","translate.stderr"}

def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def need(ok,why):
    if not ok:raise RuntimeError(why)

def definitions(path,want,rewrites,extra=None):
    raw=path.read_bytes();need(blob(raw)==want,"different exact retained verifier definitions")
    text=raw.decode("utf-8")
    for old,new,count in rewrites:
        need(text.count(old)==count,"different exact retained definition seam")
        text=text.replace(old,new)
    ns={"__file__":str(path),"__name__":"authenticated_retained_encoder_definitions"}
    if extra:ns.update(extra)
    exec(compile(text,str(path),"exec"),ns,ns)
    return ns

def authenticated_archive(path):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.stat().st_size==ZIP_SIZE,"different exact finalized original diagnostics artifact path/extent")
    raw=path.read_bytes();need(len(raw)==ZIP_SIZE and sha(raw)==ZIP_SHA,"different exact finalized original diagnostics archive bytes")
    out={};total=0
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        infos=archive.infolist()
        need(len(infos)==len(MEMBERS) and {i.filename for i in infos}==MEMBERS,"different complete retained diagnostic archive roster")
        for info in infos:
            mode=info.external_attr>>16
            need(not info.is_dir() and info.filename not in out and (stat.S_IFMT(mode) in (0,stat.S_IFREG)) and
                 0<=info.file_size<=16<<20 and total+info.file_size<=32<<20,"different regular bounded retained diagnostic archive member")
            data=archive.read(info);need(len(data)==info.file_size,"different retained member extent")
            total+=len(data);out[info.filename]=data
    need(sha(out["RESULT.json"])==RESULT_SHA and len(out["diagnostics.json"])==DIAG_SIZE and sha(out["diagnostics.json"])==DIAG_SHA,
         "different exact prior failed-verifier RESULT and diagnostic bytes")
    return out

def prior_result(files):
    r=json.loads(files["RESULT.json"])
    need(r["schema"]=="rg-fresh-original-valuelog-summary-encoder-broad-callback-fragment/v1" and
         r["compiler_parent"]=="bf7b6633aedb6d97fe9e5393a102370066ca4ee3" and
         r["outcome"]=="probe_integrity_or_operation_failure" and r["first_reason"]=="different tracked actual runtime source bytes" and
         r["compiler_stage"]=="source" and r["diagnostics_bytes"]==DIAG_SIZE and r["diagnostics_sha256"]==DIAG_SHA and
         r["native_original_executed"] is False and r["rust_application_built_or_executed"] is False,
         "different exact prior post-emission verifier failure receipt")
    for label,key,status in (("profile","profile_command",0),("cache","cache_setup",0),("go-list","go_list",0),("translate","compiler",2)):
        row=r[key];need(row["status"]==status,"different retained prior source/setup stage")
        for stream in ("stdout","stderr"):
            data=files[label+"."+stream]
            need(row[stream+"_bytes"]==len(data) and row[stream+"_sha256"]==sha(data),"different retained prior source stage bytes")
    need(json.loads(files["profile.stdout"])==r["profile"]==r["profile_expected"] and
         r["profile"]["GOVERSION"]=="go1.26.3" and r["profile"]["GOOS"]=="linux" and r["profile"]["GOARCH"]=="amd64" and
         r["profile"]["GOAMD64"]=="v1" and r["profile"]["CGO_ENABLED"]=="0" and r["profile_unexpected_key_count"]==0 and
         json.loads(files["translate.stderr"])==r["first_reject"],"different exact retained original pinned profile/rejection")
    return r

def checked_formatter(repo,prior):
    import subprocess
    def git(root,*args):
        p=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=120)
        need(p.returncode==0 and not p.stderr,"different checked exact formatter Git source")
        return p.stdout
    need(git(prior,"rev-parse","HEAD").strip().decode()==FORMAT_HEAD and git(prior,"rev-parse","HEAD^{tree}").strip().decode()==FORMAT_TREE and
         not git(prior,"status","--porcelain=v1","--untracked-files=all"),"different pinned earlier public generated formatter tree")
    for name,want in COMPOSER_PINS.items():
        a=(repo/name).read_bytes();b=(prior/name).read_bytes()
        need(a==b and blob(a)==want and git(prior,"rev-parse","HEAD:"+name).strip().decode()==want and
             git(repo,"rev-parse","HEAD:"+name).strip().decode()==want,"different exact current and earlier formatter composer inputs")
    raw=(prior/FORMAT_REL).read_bytes()
    need(len(raw)==FORMAT_SIZE and blob(raw)==FORMAT_BLOB and sha(raw)==FORMAT_SHA and
         git(prior,"rev-parse","HEAD:"+FORMAT_REL).strip().decode()==FORMAT_BLOB and git(prior,"cat-file","blob",FORMAT_BLOB)==raw,
         "different earlier independently qualified public generated formatter bytes")
    return raw

def source_definitions(w):
    prior=w["PRIOR"]
    token="rg-valuelog-summary-encoder-broad-fragment-probe"
    command=prior["COMMAND"].replace("rg-valuelog-summary-encoder-root-cut-probe",token)
    wrapper="internal/valuelog/rg_value_ptr_summary_encoder_broad_fragment_probe.go"
    old_name=b"RGValuePtrSummaryEncoderRootCutProbe";new_name=b"RGValuePtrSummaryEncoderBroadFragmentProbe"
    additions={command:prior["COMMAND_BYTES"].replace(old_name,new_name),wrapper:prior["WRAPPER_BYTES"].replace(old_name,new_name)}
    flags='not admission.get("diagnostic_local_body") and not admission.get("diagnostic_focus_cuts_only") and admission.get("diagnostic_focus_root_observation") is True and not admission.get("diagnostic_focus_cut_local_ir") and admission.get("diagnostic_focus_cut_fragment") is True and admission.get("diagnostic_local_fragment_append_profile")=="go1.26.3-linux-amd64-v1-heap" and admission.get("typecheck_started") is False'
    ns=definitions(BASE,BASE_BLOB,[
         ("rg-valuelog-summary-decode-root-cut-probe",token,5),
         ("f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5",prior["DECL_BLOB"],1),
         ('not admission.get("diagnostic_local_body") and admission.get("diagnostic_focus_cuts_only") is True and admission.get("typecheck_started") is False',flags,1)])
    ns.update({"ORIGINAL_ID":prior["ROOT"],"ORIGINAL_SIGNATURE":prior["ROOT_SIGNATURE"],"DECL_START":prior["DECL_START"],
       "DECL_END":prior["DECL_END"],"DECL_SHA":prior["DECL_SHA"],"BODY_SHA":prior["BODY_SHA"],"COMMAND":command,"WRAPPER":wrapper,
       "COMMAND_BYTES":additions[command],"WRAPPER_BYTES":additions[wrapper],"ADDITIONS":additions,
       "STATUS":b"".join(b"?? "+p.encode()+b"\n" for p in sorted(additions)),"SITES":[row[:3] for row in prior["EXPECTED"]],"CUTS":prior["CUTS"]})
    return ns,additions

def capture_append_ids(focus):
    b=focus["root_observation"]["root_callback_broad"]
    child=b["frames"][1]["symbol"]
    targets=((6562,6583),(6603,6636))
    need(len(b["captures"])==2,"different actual captured source roster")
    for capture,(start,end) in zip(b["captures"],targets):
        rows=[row for row in b["sites"] if row["frame"]==child and row["source"]["go_start"]==start and row["source"]["go_end"]==end]
        need(len(rows)==1 and rows[0]["source"].get("closure_depth")==1 and rows[0]["source"].get("target_name")=="append" and
             rows[0]["op"]=="append" and rows[0]["results"]==[capture["append_value"]],
             "different exact original captured append result identity")
    return [x["append_value"] for x in b["captures"]]

def verify_main(args):
    repo,source,prior,out=(Path(x) for x in (args.repository,args.original_source,args.formatter_repository,args.out))
    for d in (repo,source,prior):need(d.is_absolute() and d.resolve(strict=True)==d and d.is_dir(),"different actual original retained repository path")
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),
         "different fresh retained source proof output")
    out.mkdir(mode=0o700)
    report={"schema":"rg-retained-original-encoder-fragment-formatter-reauth/v1","outcome":"incomplete",
            "source_head":SOURCE_HEAD,"retained_artifact":ARTIFACT,"zip_sha256":ZIP_SHA,"compiler_executed":False,
            "go_list_executed":False,"native_original_executed":False,"rust_built_or_executed":False,"application_executed":False}
    try:
        files=authenticated_archive(Path(args.artifact))
        previous=prior_result(files)
        fmt=checked_formatter(repo,prior)
        w=definitions(WITNESS,WITNESS_BLOB,[
            ('        if name in RUNTIME:\n            expected=(repo/"internal/compiler/runtime"/RUNTIME[name]).read_bytes()',
             '        if name=="go_fmt_scalar.rs":\n            expected=AUTHENTIC_FORMATTER\n        elif name in RUNTIME:\n            expected=(repo/"internal/compiler/runtime"/RUNTIME[name]).read_bytes()',1),
            ('"original_summary_encoder_fragment_private_root_fragment_rendered_no_execution"',repr(OUTCOME),1)],
            {"AUTHENTIC_FORMATTER":fmt})
        need(previous["stock_source_pins"]==dict(w["STOCK_PINS"],**w["HEAP_PINS"]),
             "different retained independent SDK and heap source pins")
        ns,additions=source_definitions(w)
        source_receipt=ns["original_receipt"](source)
        need(source_receipt==previous["original"] and not ns["git"](source,"status","--porcelain=v1","--untracked-files=all") and
             previous["reachability_additions"]=={k:sha(v) for k,v in additions.items()},"different exact retained original source and declared additions")
        command=ns["COMMAND"]
        need(not (source/command).exists() and not (source/command).parent.exists(),"different retained reachability path")
        (source/command).parent.mkdir(mode=0o700)
        for path,raw in additions.items():
            with (source/path).open("xb") as handle:handle.write(raw)
        ns["full_custody"](source,source_receipt)
        # Only relocate the old absolute local checkout path. All actual
        # selected package names/order/module pins and every selected local
        # original Git blob remain independent exact custody.
        selected_rows=ns["stream_json"](files["go-list.stdout"])
        local=[row for row in selected_rows if (row.get("Module") or {}).get("Main") is True]
        roots={(row["Module"] or {})["Dir"] for row in local}
        need(len(roots)==1 and local,"different actual selected original main module root")
        old=Path(next(iter(roots)))
        need(old.is_absolute(),"different retained old physical source root")
        copied=copy.deepcopy(selected_rows)
        for row in copied:
            module=row.get("Module") or {}
            if module.get("Main") is not True:continue
            imp=row["ImportPath"]
            need(imp=="treedb.dev" or imp.startswith("treedb.dev/"),"different retained selected module package")
            relative=imp[len("treedb.dev"):].lstrip("/")
            need(module.get("Dir")==str(old) and Path(row["Dir"])==old/relative,
                 "different exact retained local package directory")
            module["Dir"]=str(source);row["Dir"]=str(source/relative)
        selection=ns["selected_package"](copied,source)
        need(selection==previous["selection"],"different exact independently reconstructed retained source selection")
        local_tree=ns["verify_selected_local_tree"](source,selection["local_source_pins"])
        need(local_tree==previous["selected_local_tree"]=={"selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205,
             "roster_sha256":"029e3714f2b69b9de40a64ce6e724576756bdb904d6b924a3e903c6859da58d1"},"different exact original selected physical Git source roster")
        typed=json.loads(files["diagnostics.json"])
        need(typed.get("schema")=="go2rust-typed-ir-diagnostics/v1" and typed.get("status")=="failed" and typed.get("scope")=="selected" and
             typed.get("normal_failure")==previous["first_reject"] and typed.get("stage")=="source" and typed.get("graph_state")=="not_built" and
             typed.get("archived_source_input") is None and typed.get("functions")==[] and typed.get("override_candidates")==[] and
             isinstance(typed.get("archive_source_admission"),dict),"different actual retained source-only compiler diagnostic boundary")
        admission=typed["archive_source_admission"]
        extra={}
        def matcher(checked,receipt,actual_source,pins):
            focus=checked["focused_source_calls"]
            actual=capture_append_ids(focus)
            swapped=copy.deepcopy(focus)
            a,b=swapped["root_observation"]["root_callback_broad"]["captures"]
            a["append_value"],b["append_value"]=b["append_value"],a["append_value"]
            need(w["BROAD"]["verify_broad"](ns,swapped,actual_source)["verified_cfg"] is True,
                 "different prior serialized copied capture swap acceptance")
            try:capture_append_ids(swapped)
            except RuntimeError as exc:need(str(exc)=="different exact original captured append result identity","different copied capture result refusal")
            else:raise RuntimeError("copied distinct capture append result swap accepted")
            result=w["matcher"](ns,checked,receipt,actual_source,pins)
            need(result.get("root_fragment",{}).get("status")=="fragment_rendered",
                 "retained compiler did not produce the exact original source fragment")
            emitted=focus["root_observation"]["fragment"]["broad_callback"]
            changed=copy.deepcopy(emitted)
            row=next(x for x in changed["runtime_sources"] if x["path"]=="go_fmt_scalar.rs")
            row["source"]=row["source"]+"\n";row["sha256"]=sha(row["source"].encode())
            try:w["verify_fragment"](ns,focus,changed)
            except ns["ProbeError"] as exc:need(str(exc)=="different tracked actual runtime source bytes","different copied composed formatter source refusal")
            else:raise RuntimeError("copied rehashed wrong formatter source accepted")
            extra.update({"actual_capture_append_values":actual,"copied_capture_append_swap_refused":True,"copied_rehashed_formatter_refused":True})
            return result
        ns["verified_focus"]=matcher
        measured=ns["verified_admission_counts"](admission,selection,source_receipt,previous["first_reject"],source)
        focused=measured["focused_source_calls"]
        need(focused["root_observation"]["verified_cfg"] is True and focused["root_fragment"]["status"]=="fragment_rendered",
             "missing actual retained original generated source")
        ns["full_custody"](source,source_receipt)
        report.update({"outcome":OUTCOME,"prior_result_sha256":RESULT_SHA,"diagnostics_sha256":DIAG_SHA,
          "prior_profile":previous["profile"],"selected_local_tree":local_tree,"prior_original_source":source_receipt,
          "formatter":{"prior_head":FORMAT_HEAD,"blob":FORMAT_BLOB,"bytes":FORMAT_SIZE,"sha256":FORMAT_SHA,"composer_pins":COMPOSER_PINS},
          "root_observation":focused["root_observation"],"root_fragment":focused["root_fragment"],"additional_receipt_controls":extra})
        (out/"RESULT.json").write_text(json.dumps(report,indent=2,sort_keys=True)+"\n")
        w["publish_exact_public_generated_source"](out)
        print(json.dumps({"outcome":OUTCOME,"result_sha256":sha((out/"RESULT.json").read_bytes()),"root_fragment":report["root_fragment"],
                          "root_observation":report["root_observation"],"additional_receipt_controls":extra,"execution":False},sort_keys=True))
    except Exception as exc:
        report["outcome"]="retained_source_reauth_failure";report["failure"]=str(exc)
        (out/"RESULT.json").write_text(json.dumps(report,indent=2,sort_keys=True)+"\n")
        print(json.dumps({"outcome":report["outcome"],"failure":str(exc)},sort_keys=True))
        return 1
    return 0
if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--artifact",required=True);parser.add_argument("--repository",required=True)
    parser.add_argument("--original-source",required=True);parser.add_argument("--formatter-repository",required=True);parser.add_argument("--out",required=True)
    sys.exit(verify_main(parser.parse_args()))
