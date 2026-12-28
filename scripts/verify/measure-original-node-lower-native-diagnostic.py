#!/usr/bin/env python3
"""Distinct native-only diagnostic of the actual original lower search.
Observe every actual row with independent raw physical key oracle before
any mismatch; preserve the historical failed assertion, no Rust or writer.
"""
import argparse,hashlib,importlib.util,io,json,os,re,shutil,stat,zipfile
from pathlib import Path,PurePosixPath
ROOT_NAME="original-node-lower-native-diagnostic"
MODULE="treedb.dev/lower-search-native-diagnostic"
FIXTURE="testdata/typed_ir/treedb_original_node_lower_native_diagnostic/"
FIFTH_COMMIT="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
FIFTH_TREE="6327f05b42f24346b4259d484b9b0639a1324cf3"
def exact_module(path,name,digest):
    raw=path.read_bytes()
    if path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact helper "+str(path))
    spec=importlib.util.spec_from_file_location(name,path)
    if spec is None or spec.loader is None:raise ValueError("unavailable exact helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    if path.read_bytes()!=raw:raise ValueError("changed exact helper "+str(path))
    return module
fifth_repo=Path(os.environ["RG_LOWER_FIFTH_HELPERS"]).resolve(strict=True)
fifth=exact_module(fifth_repo/"scripts/verify/qualify-original-iterator-ensure-scratch-composed.py","exact_lower_storage_helpers","46c1f6f82ae383a5cc2dd41754ab97584d5fcb82")
shared,native,deps,parser,old=fifth.shared,fifth.native,fifth.deps,fifth.parser,fifth.old
require,sha,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run=(getattr(shared,k) for k in ("require","sha","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run"))

def local_selection(rows,source_root,probe_module,*,observer_paths=None):
    require(probe_module in rows and "treedb.dev/internal/node" in rows,
        "different actual native original package graph")
    result={}
    mandatory={"go.mod","go.sum"}
    dirs=set()
    for name,row in rows.items():
        dir_=row.get("Dir")
        local_name=name!=probe_module and (name=="treedb.dev" or name.startswith("treedb.dev/"))
        if not dir_:
            require(not local_name,"missing actual original selected package directory")
            continue
        directory=Path(dir_)
        if not directory.is_relative_to(source_root):
            require(not local_name,"original selected package is outside actual native module")
            continue
        require(local_name and directory.resolve(strict=True)==directory and directory.is_dir(),
            "different canonical original selected package")
        rel=directory.relative_to(source_root).as_posix()
        if rel!=".":native.safe_path(rel)
        require(rel not in dirs,"different actual selected original package directory roster")
        dirs.add(rel)
        module=row.get("Module") or {};replacement=module.get("Replace") or {}
        require(module.get("Path")=="treedb.dev" and replacement.get("Dir")==str(source_root) and
            replacement.get("GoMod")==str(source_root/"go.mod"),"different actual original selected module identity")
        require(not any(row.get(k) for k in native.UNSUPPORTED_CATEGORIES),"unsupported native local compiled input category")
        files={}
        for category in native.FILE_CATEGORIES:
            values=[]
            for entry in row.get(category,[]):
                p=Path(entry)
                if p.is_absolute():
                    require(category=="CompiledGoFiles" and p.is_relative_to(directory),"different actual selected generated or external source")
                else:p=directory/p
                require(p.is_relative_to(directory),"selected native source path escaped own package")
                local=p.relative_to(directory).as_posix();native.safe_path(local)
                require(category in native.NESTED_FILE_CATEGORIES or p.parent==directory,"unexpected nested non-embed compiler source")
                path=p.relative_to(source_root).as_posix();native.safe_path(path)
                values.append(path)
                mandatory.add(path)
            require(len(values)==len(set(values)),"duplicate actual selected source input")
            files[category]=values
        require(files["GoFiles"] and files["GoFiles"]==files["CompiledGoFiles"],
            "different actual original local compiled Go source roster")
        observer_path=(observer_paths or {}).get(name)
        if observer_path is not None:
            require(all(files[category].count(observer_path)==(1 if category in ("GoFiles","CompiledGoFiles") else 0) for category in native.FILE_CATEGORIES),"different exact selected diagnostic observer source")
            for category in ("GoFiles","CompiledGoFiles"):files[category].remove(observer_path)
            mandatory.remove(observer_path)
        result[name]={"dir":rel,"files":files,"imports":row.get("Imports",[]),
            "import_map":row.get("ImportMap",{}),"deps":row.get("Deps",[]),
            "embed_patterns":row.get("EmbedPatterns",[]),"test_embed_patterns":row.get("TestEmbedPatterns",[]),
            "xtest_embed_patterns":row.get("XTestEmbedPatterns",[]),
            "module":{"path":module["Path"],"version":module.get("Version"),"go_version":module.get("GoVersion")}}
    require("treedb.dev/internal/node" in result,
        "missing actual original selected local graph")
    return result,mandatory,dirs


def fresh_native(repo,original,work,db,proof,go,outcome):
    native.check_snapshot_inputs();shared.check_dependency_and_tool_paths()
    env=fifth.native_environment(original,work,proof,go)
    entries=native.pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries[name]==("100644","blob",want),"different original native manifest")
    mod=native.git_bytes(original,"cat-file","blob",entries["go.mod"][2]);summ=native.git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(blob(mod)==entries["go.mod"][2] and blob(summ)==entries["go.sum"][2],"different actual native original manifest bytes")
    source=tracked(repo,FIXTURE+"native_probe.go");observer=tracked(repo,FIXTURE+"native_observer.go.txt")
    tree_observer=tracked(fifth_repo,fifth.FIXTURE+"native_next_observer.go.txt","d893e3b6dfb8b111581a92d3fe83ee06273bcb50")
    discover=work/"native-discovery";native.native_module(discover,mod,summ,original,source,MODULE);before=census(discover)
    rows=native.selected_list(discover,proof,"native-discovery-source",env,go)
    selected,mandatory,dirs=local_selection(rows,original,MODULE)
    require(census(discover)==before,"changed native discovery source")
    paths=set(mandatory);paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    snapshot=work/"native-snapshot";manifest=native.stage_pinned_files(original,snapshot,entries,paths)
    observer_paths={"treedb.dev/internal/node":"internal/node/zz_rusty_gopher_lower_search_diagnostic.go","treedb.dev/internal/tree":"internal/tree/zz_rusty_gopher_next_witness.go"}
    for name,raw in ((observer_paths["treedb.dev/internal/node"],observer),(observer_paths["treedb.dev/internal/tree"],tree_observer)):
        require(name not in entries and name not in manifest,"different exclusive actual native observer path")
        dest=snapshot/native.safe_path(name);write(dest,raw);dest.chmod(0o400)
        manifest[name]={"git":blob(raw),"pin":pin(raw),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,MODULE);before=census(root)
    selected2,required2,dirs2=local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_paths=observer_paths)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable original selected source roster")
    native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed native observer command source")
    binary=work/"native-lower-diagnostic"
    run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=pin(physical(binary));native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed actual native build input")
    outcome["native_original_attempted"]=True
    old.check_db(db)
    run(proof,"native-original",[binary,db],root,env,timeout=60)
    old.check_db(db)
    outcome["native_original_executed"]=True
    native.verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(census(root)==before and pin(physical(binary))==bp,"changed actual native compiled source or executable")
    return bp



PREVIOUS=(111969,"4babf6e87258d1efc32b5127730303d27771309ed80e68c3fa46d8cfdfaaf21f")
LABELS=["nil","empty","before","first","pre-restart","restart","interior","binary-miss","restart-2","near-end","last","after","other-prefix","high-byte"]
def previous_failure(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size==PREVIOUS[0],"different actual prior failed native archive extent")
    with path.open("rb") as f:raw=f.read(PREVIOUS[0]+1)
    require(tuple(pin(raw))==PREVIOUS,"different exact actual prior failed native-only artifact")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==25 and len({r.filename for r in rows})==len(rows) and
             all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and
                 0<=r.file_size<=8<<20 and r.filename==PurePosixPath(r.filename).as_posix() and not PurePosixPath(r.filename).is_absolute() and
                 ".." not in PurePosixPath(r.filename).parts for r in rows) and sum(r.file_size for r in rows)<=32<<20,
                 "different exact bounded prior actual failure member roster")
        names={r.filename for r in rows}
        require("proof/RESULT.json" in names and "proof/native-original.stderr" in names and "proof/native-original.stdout" in names and
             not any(name.startswith("rust-live/") or "/rust-" in name for name in names),"different prior actual native-only failure boundary")
        outcome=json.loads(z.read("proof/RESULT.json"));stderr=z.read("proof/native-original.stderr");stdout=z.read("proof/native-original.stdout")
    require(outcome=={"status":"failed","native_original_attempted":True,"native_original_executed":False} and stdout==b"" and
        stderr.startswith(b"ref=1/0/2139095041/4/1073745410/0\n") and b"panic: different actual lower leaf search observation\n" in stderr,
        "different actual historical native observer combined assertion stop")
    return {"archive":PREVIOUS,"actual_native_stderr":pin(stderr),"historical_failed":True}
def verify_diagnostic(stdout,stderr):
    require(stdout==b"" and stderr.count(b"\n")==31,"different complete actual native diagnostic row count")
    rows=stderr.decode().splitlines()
    require(rows[0]=="ref=1/0/2139095041/4/1073745410/0" and re.fullmatch(
        r"page count=160 flags=f044 data=false/4096/4096/[0-9a-f]{64} key-roster=[0-9a-f]{64} first=[0-9a-f]+ last=[0-9a-f]+",rows[1]),
        "different actual independently selected native diagnostic leaf/decoded key roster")
    bools={"true":True,"false":False}
    begins=re.compile(r"begin (\S+) key=(true|false)/(\d+)/([0-9a-f]*) prior=(\d+)/(true|false) decoded=(\d+)/(true|false) neighbors=([0-9a-f]*)/([0-9a-f]*)")
    actuals=re.compile(r'actual (\S+) index=(\d+) found=(true|false) error_nil=(true|false) error=("(?:\\.|[^"\\])*") data_checks=((?:true|false)(?:/(?:true|false)){5}) prior_match=(true|false) decoded_match=(true|false) cache=((?:true|false)(?:/\d+){7})')
    classified=[];prior_bad=decoded_bad=data_bad=errors=0
    for i,label in enumerate(LABELS):
        begin=begins.fullmatch(rows[2+2*i]);actual=actuals.fullmatch(rows[3+2*i])
        require(begin is not None and actual is not None and begin[1]==actual[1]==label,"different complete actual paired native diagnostic label")
        require(len(bytes.fromhex(begin[4]))==int(begin[3]),"different actual query byte length")
        old_index,old_found=int(begin[5]),bools[begin[6]]
        want_index,want_found=int(begin[7]),bools[begin[8]]
        index,found,error_nil=int(actual[2]),bools[actual[3]],bools[actual[4]]
        data=all(bools[v] for v in actual[6].split("/"))
        prior_ok=(index,found,error_nil)==(old_index,old_found,True)
        decoded_ok=(index,found,error_nil)==(want_index,want_found,True)
        require(prior_ok==bools[actual[7]] and decoded_ok==bools[actual[8]],"different actual diagnostic independently recomputed expectation classification")
        prior_bad+=not prior_ok;decoded_bad+=not decoded_ok;data_bad+=not data;errors+=not error_nil
        classified.append({"label":label,"actual":[index,found,error_nil],"prior":[old_index,old_found],"decoded":[want_index,want_found],
            "decoded_match":decoded_ok,"prior_match":prior_ok,"data_unchanged":data,"neighbors":[begin[9],begin[10]],"actual_error":actual[5]})
    require(rows[-1]=="summary rows=14 prior_mismatch=%d decoded_mismatch=%d data_mismatch=%d errors=%d"%(prior_bad,decoded_bad,data_bad,errors),
         "different actual independently recomputed diagnostic totals")
    return {"actual_rows":classified,"prior_mismatches":prior_bad,"decoded_mismatches":decoded_bad,"data_mismatches":data_bad,"errors":errors}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","writer","previous","go-tool","work"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,fifth_repo):require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different exact native diagnostic source path")
    for path in (a.writer,a.previous,a.go_tool):require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different exact sealed native input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh native diagnostic private path")
    work.mkdir();proof=work/"proof";proof.mkdir();db=work/"db"
    outcome={"status":"failed","native_original_attempted":False,"native_original_executed":False,"rust_executed":False}
    try:
        source_pin(fifth_repo,FIFTH_COMMIT,FIFTH_TREE);source_pin(a.original,old.ORIGINAL,old.ORIGINAL_TREE)
        outcome["prior_failure"]=previous_failure(a.previous)
        old.restore_db(a.writer,db,proof)
        native_pin=fresh_native(a.repo,a.original,work,db,proof,a.go_tool,outcome)
        stdout,stderr=physical(proof/"native-original.stdout"),physical(proof/"native-original.stderr")
        result=verify_diagnostic(stdout,stderr)
        print("ACTUAL ORIGINAL LOWER NATIVE DIAGNOSTIC:\n"+stderr.decode(),end="",flush=True)
        outcome.update({"status":"native_diagnostic_measured","native_binary":native_pin,"native_observations":pin(stderr),
          "actual_lower_native_diagnostic":result,"old_writer_replayed":False,"old_assertion_stop_not_relabelled":True})
    finally:
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_NATIVE_DIAGNOSTIC "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
