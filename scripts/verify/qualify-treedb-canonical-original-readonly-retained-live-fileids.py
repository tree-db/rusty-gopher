#!/usr/bin/env python3
"""One fresh canonical-profile original native reachability API call only.
Prior exact native Set controls and initial Open refusal are retained, not repeated.
"""
import argparse, hashlib, io, json, stat, tempfile, zipfile
from pathlib import Path
PARENT="55cc69db7c4001b7dcb9124504aa326478ab8b9a"
PARENT_TREE="607dfe24a2b1612d9a1f803910623a2916b39e24"
PRIOR="scripts/verify/qualify-treedb-original-readonly-retained-live-fileids.py"
PRIOR_BLOB="0c6738483a656a07c848805e3750eb200f628b82"
INSPECTION=(18005254075,2058,"f696699781887d3be3946f7d11faf9784f7ce54e7c8c377a71ec9500797125af")
COMMAND="cmd/rg-original-readonly-reachability-probe/main.go"
GO_SOURCE="package main\n\nimport (\n    \"context\"\n    \"encoding/json\"\n    \"errors\"\n    \"os\"\n    \"sort\"\n    \"time\"\n\n    engine \"treedb.dev/engine/db\"\n)\n\ntype reachRow struct {\n    Mode string\n    Opened, Closed bool\n    IDs []uint32\n    Stats engine.RetainedValueLogLiveIDScanStats\n    Error string\n}\nfunc main() {\n    if len(os.Args)!=2 { panic(\"need exact one immutable input directory\") }\n    enc:=json.NewEncoder(os.Stdout);enc.SetEscapeHTML(false)\n    row:=reachRow{Mode:\"canonical-no-wal-fast-verify\",IDs:[]uint32{}}\n    // The persisted no_wal_fast profile explicitly requires these canonical\n    // low-level options even for ReadOnly. No alternate checksum mode,\n    // no bypass of the persisted profile, and no Set control is repeated.\n    db,err:=engine.Open(engine.Options{Dir:os.Args[1],ReadOnly:true,VerifyOnRead:true,\n        ResolvedProfile:engine.ProfileNoWALFast,Durability:engine.DurabilityWALOffRelaxed,CommandWAL:false,\n        ValueLog:engine.ValueLogOptions{ReadIntegrity:engine.IntegrityVerify}})\n    if err!=nil {row.Error=err.Error();_ = enc.Encode(row);panic(err)}\n    row.Opened=true\n    ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)\n    ids,stats,scanErr:=db.CollectRetainedValueLogLiveIDs(ctx,nil)\n    cancel()\n    closeErr:=db.Close()\n    row.Closed=closeErr==nil\n    row.Stats=stats\n    if scanErr!=nil||closeErr!=nil {row.Error=errors.Join(scanErr,closeErr).Error();_ = enc.Encode(row);panic(row.Error)}\n    for id:=range ids {row.IDs=append(row.IDs,id)}\n    sort.Slice(row.IDs,func(i,j int)bool{return row.IDs[i]<row.IDs[j]})\n    if e:=enc.Encode(row);e!=nil {panic(e)}\n}\n".encode()
PROFILE_PINS={"engine/db/format_config.go":"bbae2853d19c93d537264f220213de1168d6f6ef","engine/db/durability_profile.go":"12d8f4b4ddab961fa7825846edf379a96131ed6c"}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def regular(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical regular path")
    return p.read_bytes()
def write(p,b):
    with p.open("xb") as f:f.write(b)
def prior_defs(repo):
    raw=regular(repo/PRIOR);need(git_blob(raw)==PRIOR_BLOB,"different exact prior native definitions source")
    ns={"__name__":"prior_immutable_fixture_native_build_definitions_only","__file__":str(repo/PRIOR)}
    exec(compile(raw,str(repo/PRIOR),"exec"),ns,ns)
    return ns
def previous_inspection(path):
    raw=regular(path);need((len(raw),sha(raw))==INSPECTION[1:],"different exact first actual native inspection artifact")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==1 and rows[0].filename==rows[0].orig_filename=="RESULT.json" and not rows[0].is_dir() and not rows[0].flag_bits&1 and stat.S_IFMT(rows[0].external_attr>>16) in (0,stat.S_IFREG) and 0<rows[0].file_size<32768,"different exact inspection result member")
        b=z.read(rows[0]);need(len(b)==rows[0].file_size,"different retained inspection result extent")
    r=json.loads(b)
    need(r["schema"]=="rg-original-readonly-reachability-first-actual-refusal-inspection/v1" and r["native_reexecuted"] is False and r["actual_input_unchanged"] is True and r["prior_head"]=="8154cfb2afe57593bc8f6393ea03386fa06f1553" and r["prior_artifact"]["id"]==18004569260 and r["processes"]["native"]["status"]["status"]==2,"different exact first actual native inspection")
    rows=r["actual_native_rows"];need(len(rows)==4 and [x["Role"] for x in rows[:3]]==["nil-set","missing-key","present-nil-file"],"different retained prior Set control rows")
    expected=[(True,False,False),(False,True,True),(False,False,True)]
    for x,(corrupt,missing,fresh) in zip(rows[:3],expected):
        need(x["Found"] is False and x["CorruptIdentity"] is corrupt and x["FileNotFoundMatch"] is missing and x["DistinctFresh"] is fresh and x["FileNotFoundIdentity"] is False,"different actual retained map/error identities")
    failed=rows[3]
    need(failed["Mode"]=="verify" and failed["Opened"] is False and failed["Closed"] is False and failed["IDs"]==[]
        and failed["Error"]=='legacy TreeDB meta requires rebuild: format.json requires explicit canonical durability profile "no_wal_fast"',"different actual explicit canonical profile refusal")
    need(r["actual_independent_prediction"]["empty_system_root"] is True and r["actual_independent_prediction"]["nested_value_pointer_rows"]==298 and r["actual_independent_prediction"]["expected_ordinary_file_ids"]==[0x80000001],"different exact previous independent physical expectation")
    return {"artifact":{"id":INSPECTION[0],"bytes":INSPECTION[1],"sha256":INSPECTION[2]},"result":pin(b),"prior_native_status":r["processes"]["native"]["status"],"retained_actual_set_rows":rows[:3],"prior_open_refusal":failed}
def verify_reachability(raw,prediction):
    rows=[json.loads(x) for x in raw.splitlines()]
    need(len(rows)==1,"different single actual canonical read-only reachability row")
    r=rows[0]
    need(r["Mode"]=="canonical-no-wal-fast-verify" and r["Opened"] is True and r["Closed"] is True and r["Error"]=="" and r["IDs"]==prediction["expected_ordinary_file_ids"],"different actual canonical read-only reachability result")
    st=r["Stats"]
    need(prediction["empty_system_root"] is True and prediction["expected_summary_records_if_empty_system"]==298 and st=={"FromTracker":False,"NestedValuePointers":298,"OuterLeafBytes":16384,"OuterLeafRecords":4,"Records":298,"ValuePointerRecords":298},"different actual independently expected summary-only live-ID projection statistics")
    return r
def retained_failure(stage):
    # No process replay to inspect a failure; prior execute() retains every
    # status/stream before propagating failure. Bounded synthetic rows only.
    out={}
    for tag in ("profile","cache","native-build","native"):
        q=stage/(tag+".status.json")
        if q.is_file():out[tag]=json.loads(regular(q))
    q=stage/"native.stdout"
    if q.is_file():
        raw=regular(q)
        if len(raw)<=65536:
            try:
                rows=[json.loads(x) for x in raw.splitlines()]
                if len(rows)<=1 and all(isinstance(x,dict) and set(x)=={"Mode","Opened","Closed","IDs","Stats","Error"} for x in rows):out["native_rows"]=rows
            except (ValueError,UnicodeError):pass
    q=stage/"native.stderr"
    if q.is_file():
        raw=regular(q)
        if len(raw)<=32768:out["native_stderr_first_24_lines"]=raw.decode("utf-8","replace").splitlines()[:24]
    return out
def main():
    ap=argparse.ArgumentParser()
    for n in ("writer","selected-root","inspection","source","go","out"):ap.add_argument("--"+n,required=True)
    a=ap.parse_args();repo=Path(__file__).resolve(strict=True).parents[2];source=Path(a.source);go=Path(a.go);out=Path(a.out)
    need(source.is_absolute() and source.resolve(strict=True)==source and source.is_dir() and go.is_absolute() and go.resolve(strict=True)==go and out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different exact disjoint fresh native scope")
    ns=prior_defs(repo);permissions=ns["checked_permissions"]();prior=previous_inspection(Path(a.inspection))
    stage=Path(tempfile.mkdtemp(prefix=".reachability-canonical-proof-",dir=out.parent));private=Path(tempfile.mkdtemp(prefix=".reachability-canonical-private-",dir=out.parent))
    root=None;before=None;db_pins=None;dirs=None;native_started=False
    scope={"original_writer_reexecuted":False,"old_set_controls_reexecuted":False,"old_source_compiler_reexecuted":False,"rust_built_or_executed":False,"encrypted_or_remote_branches":False,"compaction_or_write_api_called":False,"noncanonical_checksum_profile_attempted":False,"production_database_accessed":False}
    try:
        control=ns["scratch_write_refusal"](private)
        root,before,db_pins,dirs=ns["restore_fixture"](repo,Path(a.writer),private)
        fmt_raw=regular(root/"format.json");fmt=json.loads(fmt_raw)
        need(pin(fmt_raw)=={"bytes":552,"sha256":"18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e"} and fmt.get("durability_profile")=="no_wal_fast","different exact authenticated persisted canonical durability profile")
        selected=ns["retained_selected_root"](Path(a.selected_root));prediction=ns["predict_native"](repo,root,Path(a.writer),selected)
        need(prediction["empty_system_root"] is True and prediction["expected_summary_records_if_empty_system"]==298 and prediction["expected_ordinary_file_ids"]==[0x80000001],"different exact prior authenticated selected fixture")
        receipt={"permissions":permissions,"scratch_permission_control":control,"before":before,"prior_inspection":prior,"persisted_profile":{"format_json":pin(fmt_raw),"canonical":"no_wal_fast","read_integrity":"IntegrityVerify","durability":"DurabilityWALOffRelaxed","command_wal":False,"read_only":True},"actual_prior_selected_root":selected,"independent_prediction":prediction}
        write(stage/"INPUT-RECEIPT.json",(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode())
        old=ns["definitions"](repo,ns["NATIVE_SCRIPT"],ns["NATIVE_BLOB"])["source_definitions"](repo)
        old["STATUS"]=b"?? "+COMMAND.encode()+b"\n";old["ADDITIONS"]={COMMAND:GO_SOURCE}
        orig=old["original_receipt"](source)
        need(old["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"","original source not initially clean")
        source_controls={}
        for n,expected in {**ns["SOURCE_PINS"],**PROFILE_PINS}.items():
            b=regular(source/n);need(git_blob(b)==expected,"different exact original API/profile source")
            source_controls[n]={"git_blob":expected,**pin(b)}
        cmd=source/COMMAND;need(not cmd.parent.exists(),"different fresh canonical command source path")
        cmd.parent.mkdir();write(cmd,GO_SOURCE);old["full_custody"](source,orig)
        exe,env,toolchain=ns["build_native"](stage,private,source,go,old,orig)
        need(ns["exact_physical_census"](root,db_pins,dirs)==before,"different exact immutable fixture before execution")
        native_started=True
        r=ns["execute"](stage,"native",[exe,root],private,env,120)
        after=ns["exact_physical_census"](root,db_pins,dirs)
        need(after==before,"different exact immutable physical fixture after canonical native execution")
        need(r.returncode==0 and not r.stderr and len(r.stdout)<=65536,"actual canonical native reachability API refused")
        actual=verify_reachability(r.stdout,prediction)
        old["full_custody"](source,orig)
        need(all(git_blob(regular(source/n))==x["git_blob"] for n,x in source_controls.items()),"different exact original native source after process")
        report={"schema":"rg-canonical-original-readonly-retained-live-fileids-native/v1","outcome":"actual_canonical_original_readonly_reachability_native_reference","prior_inspection":prior,"input_receipt":pin(regular(stage/"INPUT-RECEIPT.json")),"after":after,"source":orig,"exact_actual_api_source":source_controls,"authored_command":pin(GO_SOURCE),"toolchain":toolchain,"native_transcript":pin(r.stdout),"actual":actual,"one_native_process":True,"original_public_collect_calls":1,"original_set_control_calls":0,"summary_only_statistics_match":True,"persisted_database_bytes_or_modes_modified":False,**scope}
        expected={"INPUT-RECEIPT.json",*{tag+"."+ext for tag in ("profile","cache","native-build","native") for ext in ("request.json","stdout","stderr","status.json")}}
        need({p.name for p in stage.iterdir()}==expected and all(stat.S_ISREG(p.lstat().st_mode) for p in stage.iterdir()),"different compact public receipt roster")
        write(stage/"RESULT.json",(json.dumps(report,sort_keys=True,indent=2)+"\n").encode())
        digest=sha(regular(stage/"RESULT.json"));stage.rename(out);print(json.dumps({"result_sha256":digest,**report},sort_keys=True))
    except Exception as e:
        unchanged=None
        if root is not None and before is not None:
            try:unchanged=ns["exact_physical_census"](root,db_pins,dirs)==before
            except Exception:unchanged=False
        refused={"outcome":"actual_canonical_original_readonly_reachability_refused","first_reason":str(e),"one_native_process_started":native_started,"immutable_input_unchanged":unchanged,"bounded_actual_process_failure":retained_failure(stage),**scope}
        if not (stage/"RESULT.json").exists():write(stage/"RESULT.json",(json.dumps(refused,sort_keys=True)+"\n").encode())
        if not out.exists() and not out.is_symlink():stage.rename(out)
        print(json.dumps(refused,sort_keys=True));raise
if __name__=="__main__":main()
