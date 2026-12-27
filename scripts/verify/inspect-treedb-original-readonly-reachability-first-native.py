#!/usr/bin/env python3
"""Inspect the exact first actual native read-only reachability refusal artifact.
Do not start Go, a source compiler, a native executable, Rust or the writer.
Only bounded existing synthetic-fixture status and diagnostic rows are exposed.
"""
import argparse, hashlib, io, json, stat, zipfile
from pathlib import Path, PurePosixPath
PIN=(18004569260,10281,"790a95e704cd816f33dc79786e24148fef9de1d4d24a7bbb38954da4bddfd0cf")
PARENT="8154cfb2afe57593bc8f6393ea03386fa06f1553"
PARENT_TREE="2555ac4a07c563882b9ea135ad6d66b7c7a00605"
PHASES=("profile","cache","native-build","native")
MEMBERS={"RESULT.json","INPUT-RECEIPT.json",*[tag+"."+ext for tag in PHASES for ext in ("request.json","stdout","stderr","status.json")]}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def unique(pairs):
    out={}
    for k,v in pairs:
        need(k not in out,"different unique retained JSON object keys")
        out[k]=v
    return out
def doc(b):
    return json.loads(b,object_pairs_hook=unique)
def file(path):
    need(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different physical retained artifact")
    return path.read_bytes()
def inspect(path):
    raw=file(path);need((len(raw),sha(raw))==PIN[1:],"different exact first actual native refusal ZIP")
    out={}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==len(MEMBERS)==18 and {i.filename for i in rows}==MEMBERS,"different exact refusal artifact roster")
        for i in rows:
            need(i.filename==i.orig_filename and not i.is_dir() and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG) and not i.flag_bits&1 and i.file_size<=1<<20,"different retained regular member")
            out[i.filename]=z.read(i);need(len(out[i.filename])==i.file_size,"different actual member extent")
    result=doc(out["RESULT.json"])
    need(result["outcome"]=="actual_original_readonly_reachability_refused" and result["first_reason"]=="actual original native reachability API run refused"
         and result["one_native_process_started"] is True and result["immutable_input_unchanged"] is True,"different first actual native process refusal")
    for k in ("original_writer_reexecuted","old_original_native_reader_reexecuted","old_source_compiler_reexecuted","rust_built_or_executed","encrypted_or_remote_branches","compaction_or_write_api_called","full_original_application_execution_claim","production_database_accessed"):
        need(result[k] is False,"different exact no replay/write authority")
    receipt=doc(out["INPUT-RECEIPT.json"])
    need(receipt["permissions"]["uid"]>0 and receipt["permissions"]["euid"]==receipt["permissions"]["uid"] and receipt["permissions"]["dac_override"] is False and receipt["permissions"]["dac_read_search"] is False
         and receipt["scratch_permission_control"]=={"existing_file_write_rejected":True,"new_file_create_rejected":True},"different actual readonly permission controls")
    before=receipt["before"]
    need(len(before["files"])==11 and before["directories"]==["column_assets","leaf_vlog","value_vlog","wal"] and before["root_mode"]==0o500
         and all(x["mode"] in (0o400,0o444) for x in before["files"].values()),"different actual immutable complete fixture")
    pred=receipt["independent_prediction"]
    need(pred["expected_ordinary_file_ids"]==[0x80000001] and pred["nested_value_pointer_rows"]==298 and pred["physical_summary_pointers"]==[79,80,79,60]
        and pred["index_page_crc_controls"]=={"actual_selected_page_valid":True,"copied_corrupted_page_refused":True,"copied_wrong_lane_refused":True},"different exact corrected actual retained independent physical controls")
    process={}
    for tag in PHASES:
        ask=doc(out[tag+".request.json"]);status=doc(out[tag+".status.json"])
        need("status" in status and type(status["status"]) is int and status["stdout"]==pin(out[tag+".stdout"]) and status["stderr"]==pin(out[tag+".stderr"]),"different actual process status and full streams")
        argv=ask["argv"];cwd=PurePosixPath(ask["cwd"])
        need(argv and all(isinstance(x,str) and x for x in argv) and cwd.is_absolute() and type(ask["timeout"]) is int and ask["timeout"]>0,"different actual bounded process request")
        if tag=="native":
            need(len(argv)==2 and PurePosixPath(argv[0])==cwd/"work/native-original-readonly-reachability" and PurePosixPath(argv[1])==cwd/"database","different actual first native private executable and same owned input path")
        else:
            need(status["status"]==0,"different successful earlier native profile/cache/build stage")
            if tag=="native-build":
                need(argv[1:6]==["build","-mod=readonly","-trimpath","-buildvcs=false","-o"] and argv[-1]=="./cmd/rg-original-readonly-reachability-probe" and cwd.name=="original-readonly-reachability-native-source" and PurePosixPath(argv[6]).name=="native-original-readonly-reachability","different actual checked original source build request")
        process[tag]={"request":pin(out[tag+".request.json"]),"status":status}
    profile=doc(out["profile.stdout"])
    need(profile=={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""},"different actual pinned native profile")
    native=process["native"]["status"]
    a,b=out["native.stdout"],out["native.stderr"]
    need(native["status"]!=0 or bool(b) or len(a)>65536,"different actual stated native refusal predicate")
    need(len(a)<=65536 and len(b)<=32768,"different bounded native failure diagnostics")
    parsed=[]
    for line in a.splitlines():
        row=doc(line);need(isinstance(row,dict),"different actual native row")
        if "Role" in row:
            need(set(row)=={"Role","Found","ErrorType","ErrorText","CorruptIdentity","FileNotFoundIdentity","FileNotFoundMatch","DistinctFresh"} and row["Role"] in ("nil-set","missing-key","present-nil-file"),"different actual bounded Set control row")
        else:
            need(set(row)=={"Mode","Opened","Closed","IDs","Stats","Error"} and row["Mode"] in ("verify","skip-value-log-checksums"),"different actual bounded public API row")
        parsed.append(row)
    need(len(parsed)<=5,"different actual bounded native partial row count")
    # Native output can contain only authored control rows or original
    # panic/status diagnostics from this synthetic immutable fixture.
    # Retain full raw stream digests; show at most 24 existing stderr lines.
    lines=b.decode("utf-8","strict").splitlines()
    return {"schema":"rg-original-readonly-reachability-first-actual-refusal-inspection/v1","outcome":"authenticated_first_actual_native_status_and_bounded_diagnostics","prior_head":PARENT,"prior_tree":PARENT_TREE,"prior_artifact":{"id":PIN[0],"bytes":PIN[1],"sha256":PIN[2]},"prior_RESULT":pin(out["RESULT.json"]),"input_receipt":pin(out["INPUT-RECEIPT.json"]),"actual_input_unchanged":True,"actual_permission_controls":receipt["scratch_permission_control"],"actual_corrected_crc_controls":pred["index_page_crc_controls"],"actual_prior_selected_root":receipt["actual_prior_selected_root"]["root"],"actual_independent_prediction":{"expected_ordinary_file_ids":pred["expected_ordinary_file_ids"],"nested_value_pointer_rows":pred["nested_value_pointer_rows"],"empty_system_root":pred["empty_system_root"],"system_root_page":pred["system_root_page"]},"processes":process,"actual_go_profile":profile,"actual_native_rows":parsed,"actual_native_stderr_first_24_lines":lines[:24],"actual_native_stderr_lines":len(lines),"native_reexecuted":False,"source_compiler_reexecuted":False,"writer_reexecuted":False,"rust_executed":False,"production_database_accessed":False}
def main():
    ap=argparse.ArgumentParser();ap.add_argument("--artifact",required=True,type=Path);ap.add_argument("--out",required=True,type=Path);a=ap.parse_args()
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),"different fresh output")
    r=inspect(a.artifact)
    a.out.mkdir(mode=0o700)
    with (a.out/"RESULT.json").open("x") as f:json.dump(r,f,sort_keys=True,indent=2);f.write("\n")
    print(json.dumps(r,sort_keys=True))
if __name__=="__main__":main()
