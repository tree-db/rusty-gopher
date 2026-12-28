#!/usr/bin/env python3
"""Retained actual processRange checked source receipt vs independently
parsed lexical object use roster. No original compiler/native/Rust/DB."""
import argparse,copy,hashlib,io,json,os,stat,subprocess,zipfile
from pathlib import Path
OLD_ZIP_SHA="c87278ad2b7fda6f5530f14fcc1f80d54f4162cc3f65b957483fbf034e82bb5d"
OLD_RESULT_SHA="c1b61d3a6f4f61c36db8e363720663aeb209b7dd5f22996a1d7ecaef5b6fe54d"
OLD_DIAG_SHA="944bb09226a99648a0c56e2eeb0c05ac0183c3aece4ecf838185d257d0c73e8a"
OLD_LEX_SHA="ed3c6c60d3f02d93eeee8d48cd36d2af9dd34fe44735316700c5a8e45ba157eb"
ROOT_SHA="53b8c3980d74075abb3b5715df64af69244ccaa95e4a031d6617ca60b5cc2ef8"
TREE_SHA="ea6b6690eb6969d6dc8e35c9ef2229cafb3a520bdb84e02781983af6f4c0a097"
ROSTER={"RESULT.json","LEXICAL-CLOSURES.json","diagnostics.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr","translate.stdout","translate.stderr"}
def need(ok,why):
    if not ok:raise RuntimeError(why)
def sha(data):return hashlib.sha256(data).hexdigest()
def canon(value):return json.dumps(value,sort_keys=True,separators=(",",":")).encode()
def physical(path):
    p=Path(path)
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"different exact physical retained input")
    return p
def archive(path):
    raw=physical(path).read_bytes()
    need(len(raw)==2393438 and sha(raw)==OLD_ZIP_SHA,"different exact retained source diagnostic ZIP")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==len(ROSTER) and {r.filename for r in rows}==ROSTER and len({r.filename for r in rows})==len(rows),"different retained diagnostic ZIP roster")
        for row in rows:
            mode=(row.external_attr>>16)&0xffff
            need(not row.is_dir() and not stat.S_ISLNK(mode) and (stat.S_IFMT(mode) in (0,stat.S_IFREG)) and not row.flag_bits&1 and 0<=row.file_size<=64*1024*1024,"different exact retained ZIP member")
        need(sum(r.file_size for r in rows)<=96*1024*1024,"different bounded retained diagnostic archive")
        files={r.filename:z.read(r) for r in rows}
    need(sha(files["RESULT.json"])==OLD_RESULT_SHA and len(files["diagnostics.json"])==15805041 and sha(files["diagnostics.json"])==OLD_DIAG_SHA and len(files["LEXICAL-CLOSURES.json"])==68166 and sha(files["LEXICAL-CLOSURES.json"])==OLD_LEX_SHA,"different exact retained source/diagnostic receipts")
    return files
def capture_key(row):
    d=row["definition"]
    return (row["name"],row["owner_literal"],d["go_start"],d["go_end"],d["sha256"])
def use_key(row):
    src=row["source"]
    return (*capture_key(row),row["literal"],src["go_start"],src["go_end"],src["sha256"])
def compare(actual,expected):
    need(actual.get("complete_checked_capture_identities") is True and actual.get("storage_authority") is False and actual.get("emission_authority") is False and actual["selected_literal"]==expected["selected"]==14 and actual["selected_path"]==[11,14],"different actual selected capture source scope")
    need(len(actual["literals"])==len(expected["literals"])==21,"different independent lexical roster")
    for a,b in zip(actual["literals"],expected["literals"]):
        need(all(a[k]==b[k] for k in ("id","parent","source")),"different actual independent lexical closure identity")
    captures=actual["captured_variables"]
    expected_uses=expected["uses"]
    need(expected["captured"]==18 and len(expected_uses)==75 and len(captures)==18,"different exact independent capture roster extent")
    ids={x["id"]:x for x in captures}
    need(len(ids)==18 and len({capture_key(x) for x in captures})==18 and all(x["definition_kind"]=="identifier" and x["object_go_start"]==x["definition"]["go_start"] and x["go_type"] for x in captures),"different exact ordinary checked capture defining objects")
    need({capture_key(x) for x in captures}=={capture_key(x) for x in expected_uses},"different independent original captured defining objects")
    actual_uses=actual["captured_uses"]
    need(len(actual_uses)==75,"different independent complete original capture-use roster")
    observed=[]
    for u in actual_uses:
        v=ids[u["variable"]]
        observed.append(use_key({**v,"literal":u["literal"],"source":u["source"]}))
    wanted=[use_key(x) for x in expected_uses]
    need(len(set(wanted))==75 and observed==wanted,"different independent complete original capture-use roster")
    bykey={capture_key(x):x["id"] for x in captures}
    parent={x["id"]:x["parent"] for x in expected["literals"]}
    def under(i):
        while i:
            if i==14:return True
            i=parent[i]
        return False
    def demands_from(rows):
        demands={}
        for u in rows:
            var=bykey[capture_key(u)];at=u["literal"];owner=u["owner_literal"];i=at
            while i and i!=owner and under(i):
                row=demands.setdefault((i,var),{"literal":i,"variable":var,"direct":False,"transitive":False})
                row["direct" if i==at else "transitive"]=True;i=parent[i]
        return [demands[k] for k in sorted(demands)]
    want_demands=demands_from(expected_uses)
    need(len(want_demands)==31 and actual["capture_demands"]==want_demands,"different independently derived complete original capture demands")
    # Delete one observation with another same direct demand. All
    # demand flags stay valid, so only complete source roster catches it.
    pairs=[(x["literal"],capture_key(x)) for x in expected_uses]
    j=next(i for i,k in enumerate(pairs) if pairs.count(k)>1)
    smaller=expected_uses[:j]+expected_uses[j+1:]
    need(demands_from(smaller)==want_demands,"different copied redundant use control geometry")
    return {"captured_definitions":len(captures),"uses":len(wanted),"demands":len(want_demands),"normalized_uses_sha256":sha(canon(wanted)),"demands_sha256":sha(canon(want_demands)),"one_redundant_use_index":j}
def main():
    p=argparse.ArgumentParser()
    for k in ("zip","root","tree","parser","go","work","out"):p.add_argument("--"+k,required=True)
    a=p.parse_args()
    files=archive(a.zip);diag=json.loads(files["diagnostics.json"]);prior=json.loads(files["RESULT.json"])
    def prior_scope(row):
        measured=row["archive_admission"]["focused_source_calls"]
        old=measured["selected_checked_capture_source"]
        need(row["outcome"]=="original_selected_process_range_sparse_literal_complete_immediate_checked_source_cuts_only" and row["diagnostics_sha256"]==OLD_DIAG_SHA and row["diagnostics_bytes"]==15805041 and row["native_original_executed"] is False and row["rust_application_built_or_executed"] is False and ("located_original_emission" not in row or row["located_original_emission"] is False) and measured["fragment_emission"] is False and measured["private_local_ir"] is False and measured["complete"] is True and measured["lexical_calls"]==116 and measured["checked_direct_cuts"]==27 and old["complete_checked_capture_identities"] is True and old["checked_capture_uses"]==75 and old["checked_captured_variables"]==18 and old["checked_capture_demands"]==31,"different exact measured prior original source scope")
        return "located_original_emission" in row
    top_emission_key_present=prior_scope(prior)
    scope_controls={}
    for key in ("located_original_emission","fragment_emission","private_local_ir"):
        bad=copy.deepcopy(prior)
        if key=="located_original_emission":bad[key]=True
        else:bad["archive_admission"]["focused_source_calls"][key]=True
        try:prior_scope(bad)
        except RuntimeError as e:need(str(e)=="different exact measured prior original source scope","different copied prior scope refusal");scope_controls[key]=True
        else:raise RuntimeError("copied prior emission/IR scope accepted")
    root=physical(a.root);tree=physical(a.tree);parser=physical(a.parser);go=physical(a.go)
    need(sha(root.read_bytes())==ROOT_SHA and sha(tree.read_bytes())==TREE_SHA,"different pinned original source")
    reject=json.loads(files["translate.stderr"])
    def raw_checked_source(row):
        # Raw compiler diagnostics and the historical transformed
        # result summary have distinct authenticated key names.
        need(isinstance(reject,dict) and reject.get("code")=="typed-ir-source" and row.get("schema")=="go2rust-typed-ir-diagnostics/v1" and row.get("status")=="failed" and row.get("scope")=="selected" and row.get("stage")=="source" and row.get("normal_failure")==reject and row.get("archived_source_input") is None and row.get("emission") is None and row.get("graph_state")=="not_built" and row.get("functions")==[] and row.get("override_candidates")==[] and "archive_admission" not in row and isinstance(row.get("archive_source_admission"),dict),"different exact raw selected source diagnosis/schema")
        admission=row["archive_source_admission"]
        need(admission.get("diagnostic_census_only") is True and admission.get("diagnostic_focus_cuts_only") is True and admission.get("diagnostic_focus_closure")=="36061" and admission.get("diagnostic_focus_cut_local_ir",False) is False and admission.get("diagnostic_focus_cut_fragment",False) is False and admission.get("typecheck_started") is False and isinstance(admission.get("diagnostic_checked_source"),dict),"different exact raw selected source-only admission")
        checked=admission["diagnostic_checked_source"]
        need(checked.get("diagnostic_roster_complete") is True and checked.get("typechecked_packages")==94 and checked.get("checked_declarations")==16540 and isinstance(checked.get("focused_source_calls"),dict),"different exact raw selected checked source census")
        return checked
    acheck=raw_checked_source(diag)
    bad=dict(diag);bad["archive_admission"]=bad.pop("archive_source_admission")
    try:raw_checked_source(bad)
    except RuntimeError as e:need(str(e)=="different exact raw selected source diagnosis/schema","different copied raw transformed-key refusal")
    else:raise RuntimeError("copied transformed summary key accepted as raw compiler schema")
    focus=acheck["focused_source_calls"]
    need(focus.get("complete_selected_literal_cut_census") is True and focus.get("root_cut_local_ir_requested",False) is False and focus.get("root_cut_fragment_requested",False) is False and focus.get("root_cut_local_ir") is None and focus.get("selected_literal_local_ir") is None,"different prior original source-only authority")
    actual=focus["selected_literal"]
    need(actual["go_sha256"]==ROOT_SHA and actual["root"]=="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan","different exact prior original closure identity")
    work=Path(a.work);out=Path(a.out)
    need(work.is_absolute() and not work.exists() and out.is_absolute() and out.parent.is_dir() and not out.exists(),"different fresh bounded proof staging")
    work.mkdir(mode=0o700)
    env=dict(os.environ,GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GO111MODULE="off",GOFLAGS="",GOPROXY="off",GOSUMDB="off",GONOPROXY="none",GOVCS="*:off",CGO_ENABLED="0",LC_ALL="C",TZ="UTC")
    version=subprocess.run([str(go),"version"],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=15)
    need(version.returncode==0 and version.stdout==b"go version go1.26.3 linux/amd64\n" and not version.stderr,"different pinned independent source parser SDK")
    binary=work/"parser"
    build=subprocess.run([str(go),"build","-trimpath","-buildvcs=false","-o",str(binary),str(parser)],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
    need(build.returncode==0 and not build.stdout and not build.stderr,"different independent source parser build")
    pin=sha(binary.read_bytes())
    run=subprocess.run([str(binary),str(root),str(tree)],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=30)
    need(run.returncode==0 and not run.stderr and 0<len(run.stdout)<=256*1024,"independent source-derived capture parser refused: "+run.stderr.decode(errors="replace")[:1000])
    need(sha(binary.read_bytes())==pin and sha(root.read_bytes())==ROOT_SHA and sha(tree.read_bytes())==TREE_SHA,"different independent source input custody")
    expected=json.loads(run.stdout)
    lexical=json.loads(files["LEXICAL-CLOSURES.json"])
    need(len(lexical["closures"])==21 and len(lexical["calls"])==353 and all(all(x[k]==y[k] for k in ("id","parent","source")) for x,y in zip(lexical["closures"],expected["literals"])),"different independent original retained lexical source identity")
    proof=compare(actual,expected)
    bad=copy.deepcopy(actual);removed=bad["captured_uses"].pop(proof["one_redundant_use_index"])
    need(any(u["literal"]==removed["literal"] and u["variable"]==removed["variable"] for u in bad["captured_uses"]) and bad["capture_demands"]==actual["capture_demands"],"different copied redundant source-use case")
    try:compare(bad,expected)
    except RuntimeError as e:need(str(e)=="different independent complete original capture-use roster","different copied one-use refusal")
    else:raise RuntimeError("copied single redundant original use accepted")
    result={"schema":"rg-retained-original-process-range-independent-capture-uses/v1","actual_prior_source_result_sha256":OLD_RESULT_SHA,"prior_diagnostic_sha256":OLD_DIAG_SHA,"prior_lexical_sha256":OLD_LEX_SHA,"prior_exact_zip_sha256":OLD_ZIP_SHA,"original_root_source_sha256":ROOT_SHA,"original_tree_type_source_sha256":TREE_SHA,"independent_source_parser_sha256":sha(parser.read_bytes()),"independent_parser_output_sha256":sha(run.stdout),"proof":proof,"copied_one_redundant_use_refused":True,"prior_top_emission_key_present":top_emission_key_present,"copied_prior_source_scope_controls":scope_controls,"copied_raw_transformed_key_refused":True,"original_compiler_reexecuted":False,"original_native_reexecuted":False,"rust_built_or_executed":False,"database_opened_or_written":False}
    raw=json.dumps(result,sort_keys=True,indent=2).encode()+b"\n"
    temp=out.with_name(out.name+".new")
    with temp.open("xb") as f:f.write(raw)
    temp.replace(out)
    print(json.dumps(dict(result,result_sha256=sha(raw)),sort_keys=True))
if __name__=="__main__":main()
