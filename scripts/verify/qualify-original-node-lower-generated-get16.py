#!/usr/bin/env python3
"""First Rust-only real lower+metadata+compare+get16 composition.
Retained actual native reference, no native/compiler/writer replay. Two
exact direct adapter substitutions; all other hand cuts remain explicit.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
FIFTH_COMMIT="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
FIFTH_TREE="6327f05b42f24346b4259d484b9b0639a1324cf3"
LOWER="1ad26b859737c90b58f2a090293f5f10331e87cb"
LOWER_TREE="6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"
DURABLE="25fbe3b8c8c320cc9812f0297e6510e6c9308751"
DURABLE_TREE="f41b16c3d468610ee49e0436993f564e5c69e150"
MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
DIR="evidence/treedb-original-lower-leaf-search-composed/"
PRIOR=(171813,"d68aec942eb64a255a3f83203eb1efe20064843a636e94db348874fdd653d1c5")
PRIMITIVE=(10677,"71c1c0075850669263a14ec38d4632a77b582f06754bb9a2dc835d205ac27b94")
NATIVE=(110537,"24bb21f20f23c4b50a349277d8017a5bb556442fdfd6120ff1b2480613005db8")
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
PRIMITIVE_OBS=(86331,"b90fe34de4a3ac89317d5723f09f4be4f443471b8bd66ef0cd92f9f5e42c2ae0")
SOURCES=("root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs","leaf_compare_root.rs","leaf_compare_types.rs")
METHODS=["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey","getUint16At"]
CUTS=["Count","leafEntryRevisions (hand rawFlags/read16)","selected final BlockWithMeta (hand read16)","ErrCorruptedNode nilness"]
OLD_META=b"add(7);require_data(&data);read16(&data,offset)"
OLD_LOWER=b"add(2);require_data(&data);read16(&data,offset)"
NEW_META=b"add(7);require_data(&data);crate::node_get16_root::s_1_g_getUint16At(data,offset)"
NEW_LOWER=b"add(2);require_data(&data);crate::node_get16_root::s_1_g_getUint16At(data,offset)"
class ProbeError(ValueError):pass
def require(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return len(raw),sha(raw)
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different physical regular input")
    return path.read_bytes()
def write(path,raw):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:f.write(raw)
def jsonfile(path,obj):write(path,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def git(root,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(root),*args],capture_output=True,timeout=120)
    require(result.returncode==0,"different exact Git source custody")
    return result.stdout.decode().strip()
def source_pin(root,commit,tree):
    require(root.is_absolute() and root.resolve(strict=True)==root and git(root,"rev-parse","HEAD")==commit and git(root,"rev-parse","HEAD^{tree}")==tree and
        not git(root,"status","--porcelain","--untracked-files=normal"),"different pinned source checkout")
def tracked(repo,name,want=None):
    raw=physical(repo/name)
    require(git(repo,"ls-files","--error-unmatch","--",name)==name and git(repo,"rev-parse","HEAD:"+name)==blob(raw) and
        (want is None or blob(raw)==want),"different exact tracked source "+name)
    return raw
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"different exact physical source census")
        if not p.is_dir():result[p.relative_to(root).as_posix()]=pin(physical(p))
    return result
def private_run(proof,tag,argv,cwd,env,timeout=300,expect=None):
    # Exact subprocess status and byte comparison, retaining actual raw
    # streams in the isolated private proof only, never printing them.
    try:
        command=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as error:
        write(proof/(tag+".stdout"),error.stdout or b"");write(proof/(tag+".stderr"),error.stderr or b"")
        require(all(stat.S_IMODE((proof/(tag+"."+kind)).lstat().st_mode)==0o600 for kind in ("stdout","stderr")),"different exact owner-only private observation mode")
        jsonfile(proof/(tag+".status.json"),{"timed_out":True})
        raise ProbeError("actual timed out private phase "+tag) from None
    write(proof/(tag+".stdout"),command.stdout);write(proof/(tag+".stderr"),command.stderr)
    require(all(stat.S_IMODE((proof/(tag+"."+kind)).lstat().st_mode)==0o600 for kind in ("stdout","stderr")),"different exact owner-only private observation mode")
    jsonfile(proof/(tag+".status.json"),{"exit":command.returncode,"stdout":pin(command.stdout),"stderr":pin(command.stderr)})
    require(command.returncode==0 and (expect is None or (command.stdout,command.stderr)==expect),"actual failed private phase "+tag)
    return command.stdout
def selected_defs(raw,ns,functions,constants=()):
    tree=ast.parse(raw);rows={};wanted=set(functions)|set(constants)
    for row in tree.body:
        name=None
        if isinstance(row,ast.FunctionDef) and not row.decorator_list:name=row.name
        elif isinstance(row,ast.Assign) and len(row.targets)==1 and isinstance(row.targets[0],ast.Name):name=row.targets[0].id
        if name in wanted:
            require(name not in rows,"duplicate exact helper declaration");rows[name]=row
    require(set(rows)==wanted and all(isinstance(rows[n],ast.FunctionDef) for n in functions) and
        all(isinstance(rows[n],ast.Assign) for n in constants),"different exact selected helper declarations")
    selected=ast.Module(body=[rows[n] for n in constants]+[rows[n] for n in functions],type_ignores=[])
    exec(compile(selected,"<authenticated selected definitions>","exec"),ns)
def sealed_module(raw,name):
    # All actual files have been authenticated first. These three
    # dependency modules and the durable verifier are stdlib-only,
    # with definitions/literal assignments and optional main guard.
    tree=ast.parse(raw);allowed_imports={"argparse","hashlib","io","json","os","pathlib","shutil","stat","subprocess","tomllib","tempfile","types","zipfile"}
    body=[]
    for row in tree.body:
        if isinstance(row,ast.Import):
            require(all(a.name in allowed_imports and a.asname is None for a in row.names),"different exact stdlib helper import")
            body.append(row)
        elif isinstance(row,ast.ImportFrom):
            require(row.level==0 and row.module in allowed_imports and all(a.name!="*" and a.asname is None for a in row.names),"different exact stdlib helper import")
            body.append(row)
        elif isinstance(row,ast.Assign):
            require(len(row.targets)==1 and isinstance(row.targets[0],ast.Name),"different bounded helper constant")
            ast.literal_eval(row.value);body.append(row)
        elif isinstance(row,ast.FunctionDef):
            require(not row.decorator_list,"unexpected helper decorator");body.append(row)
        elif isinstance(row,ast.Expr) and isinstance(row.value,ast.Constant) and isinstance(row.value.value,str):continue
        elif isinstance(row,ast.If):
            require(ast.dump(row.test,include_attributes=False)=="Compare(left=Name(id='__name__', ctx=Load()), ops=[Eq()], comparators=[Constant(value='__main__')])",
                "unexpected executable helper branch")
        else:raise ProbeError("different bounded helper module statement")
    module=types.ModuleType(name)
    exec(compile(ast.Module(body=body,type_ignores=[]),"<authenticated helper declarations>","exec"),vars(module))
    return module
def helpers(repo,fifth,lower,durable,original,minlz):
    for root,commit,tree in ((fifth,FIFTH_COMMIT,FIFTH_TREE),(lower,LOWER,LOWER_TREE),(durable,DURABLE,DURABLE_TREE),
                             (original,ORIGINAL,ORIGINAL_TREE),(minlz,MINLZ,MINLZ_TREE)):source_pin(root,commit,tree)
    paths={
        "shared":(fifth,"scripts/verify/owned-observer-component-custody.py","39a9eb0f809cf06d3275fd9841fd7a9e649e5080"),
        "deps":(fifth,"scripts/verify/qualify-owned-observer-dependency-custody.py","02cdfc3251cb6ae36ac77ddadb0339265c625f79"),
        "parser":(fifth,"scripts/verify/owned-next-dependency-parsers.py","9880f1269d9fcbcbe62ec5fa1086f443fe6b3112"),
        "old":(fifth,"scripts/verify/owned-observer-native-input.py","9c9c7d42d7ca1ee1a3edaf3e800f2a79877a2129"),
        "fifth":(fifth,"scripts/verify/qualify-original-iterator-ensure-scratch-composed.py","46c1f6f82ae383a5cc2dd41754ab97584d5fcb82"),
        "lower":(lower,"scripts/verify/qualify-original-node-lower-search-live.py","4841b3b9e45d30c3a9d81988c77e93ee621a1b50"),
        "durable":(durable,"scripts/verify/verify-original-lower-composed-durable-source.py","f9505eb287045ef308ebb6853ee8fb07a87393ce"),
        "cleanup":(repo,"scripts/verify/qualify-original-node-get16-primitive-live.py","a2710b9d69545c8224d0cc231c9227feaa7460a4"),
    }
    snapshots={name:tracked(root,path,want) for name,(root,path,want) in paths.items()}
    # No helper executes before the full exact transitive roster is read
    # and authenticated. No historical top-level sibling-loader or main
    # is called. Every actual build definition comes from this snapshot.
    shared=sealed_module(snapshots["shared"],"exact_shared_cargo_custody")
    deps=sealed_module(snapshots["deps"],"exact_minlz_dependency_custody")
    parser=sealed_module(snapshots["parser"],"exact_dependency_parser")
    verifier=sealed_module(snapshots["durable"],"exact_durable_source_verifier")
    shared.run=private_run
    old_ns=dict(globals());old_ns["print"]=lambda *a,**k:None
    selected_defs(snapshots["old"],old_ns,("restore_db","check_db"),("ORIGINAL","ORIGINAL_TREE","WRITER","FREEZE","REFERENCE","DB","DIRS"))
    fifth_ns={};selected_defs(snapshots["fifth"],fifth_ns,(),("ASSETS","PREVIOUS_FIXTURE"))
    base=ast.parse(snapshots["lower"]);nodes=[x for x in base.body if isinstance(x,ast.FunctionDef) and x.name=="build_and_run"]
    require(len(nodes)==1 and not nodes[0].decorator_list,"different exact prior lower build definition")
    original_definition=ast.get_source_segment(snapshots["lower"].decode(),nodes[0])
    old_bound="len(paths)==16";new_bound="len(paths)==19"
    require(original_definition.count(old_bound)==1 and new_bound not in original_definition,"different exact prior linked source bound")
    adapted=original_definition.replace(old_bound,new_bound,1)
    require(adapted.replace(new_bound,old_bound,1)==original_definition,"different exact single definition inverse")
    parsed=ast.parse(adapted)
    require(len(parsed.body)==1 and isinstance(parsed.body[0],ast.FunctionDef) and parsed.body[0].name=="build_and_run","different exact adapted build definition")
    ns=dict(globals());ns.update({"shared":shared,"deps":deps,"parser":parser,"old":types.SimpleNamespace(**old_ns),
        "fifth":types.SimpleNamespace(**fifth_ns),"fifth_repo":fifth,"run":private_run,"print":lambda *a,**k:None})
    selected_defs(snapshots["lower"],ns,(),("ROOT_NAME",))
    exec(compile(parsed,"<authenticated lower build exact nineteen-source census>","exec"),ns)
    selected_defs(snapshots["cleanup"],ns,("cleanup",))
    return ns["build_and_run"],ns["old"],verifier,ns["cleanup"],{"source_snapshots":{name:{"git_blob":blob(raw),"pin":pin(raw)} for name,raw in snapshots.items()},
        "prior_build_definition":pin(original_definition.encode()),"adapted_build_definition":pin(adapted.encode()),
        "only_source_count_changed":[16,19],"exact_definition_inverse":True,"safe_private_stream_capture_only":True}

def read_zip(path,expected,count):
    raw=physical(path);require(pin(raw)==expected,"different exact immutable retained archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==count and len({r.filename for r in rows})==count and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not r.flag_bits&1 and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and
                ".." not in PurePosixPath(r.filename).parts and PurePosixPath(r.filename).as_posix()==r.filename and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=32<<20,"different exact bounded retained archive roster")
        return {r.filename:z.read(r) for r in rows}

def original_native(archive,prior):
    files=read_zip(archive,NATIVE,22)
    result=json.loads(files["RESULT.json"]);stdout=files["native-original.stdout"];stderr=files["native-original.stderr"]
    require(result["status"]=="native_diagnostic_measured" and result["native_original_attempted"] is True and result["native_original_executed"] is True and
        result["rust_executed"] is False and result["old_writer_replayed"] is False and result["old_assertion_stop_not_relabelled"] is True and
        tuple(result["native_observations"])==pin(stderr)==OBS and stdout==b"" and stderr.count(b"\n")==31 and
        stderr.endswith(b"summary rows=14 prior_mismatch=2 decoded_mismatch=0 data_mismatch=0 errors=0\n"),"different exact retained actual native reference")
    measured=result["actual_lower_native_diagnostic"]
    require(len(measured["actual_rows"])==14 and measured["prior_mismatches"]==2 and measured["decoded_mismatches"]==measured["data_mismatches"]==measured["errors"]==0,
        "different actual native decoded/reference scope")
    for mode in ("debug","release"):
        require(prior["rust-"+mode+"-lower-search.stdout"]==b"" and prior["rust-"+mode+"-lower-search.stderr"]==stderr,
            "different exact prior generated lower/native reference bytes")
    return stderr

def retained_sources(verifier,durable,prior_archive,primitive_archive,native_archive):
    prior=read_zip(prior_archive,PRIOR,49)
    canonical=verifier.archive_source(prior_archive)
    source={name:tracked(durable,DIR+name) for name in SOURCES}
    manifest_raw=tracked(durable,DIR+"manifest.json");manifest=verifier.verify_candidate(canonical,manifest_raw,source)
    require(len(manifest["linked_source_pins"])==18 and manifest["generated_methods"]==METHODS[:3] and
        manifest["same_live_complete_Node"] is True and manifest["adapter_inverse_exact"] is True and manifest["comparator_namespace_inverse"] is True and
        manifest["error_read_unentered"] is True and manifest["general_application_authority"] is False,
        "different prior actual composed source scope")
    expected=original_native(native_archive,prior)
    primitive=read_zip(primitive_archive,PRIMITIVE,4)
    require(set(primitive)=={"RESULT.json","source-custody.json","root.rs","go_memory.rs"} and
        pin(primitive["RESULT.json"])==(2496,"3f39883305ff13a26561253350f50a9e55bfd921654e98eedb71a8a18972eca3") and
        pin(primitive["source-custody.json"])==(1922,"06c9cdf2ec89877795d10ab21fc779750425687026141dd5f7473dbc1c9c6c15") and
        pin(primitive["root.rs"])==(1713,"33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f"),
        "different exact qualified original get16 private runtime source")
    result=json.loads(primitive["RESULT.json"])
    require(result["status"]=="PASS" and result["native_original_attempted"] is True and result["native_original_executed"] is True and
        result["rust_modes_executed"]==["debug","release"] and result["legal_actual_leaf_offsets"]==4095 and result["additional_legal_subviews"]==4 and
        result["bounded_invalid_offsets"]==12 and result["descriptor_and_backing_unchanged"] is True and
        result["exact_private_offset_and_descriptor_ordinals"] is True and result["independent_raw_le_oracle"] is True and
        result["private_work_removed"] is True and result["no_raw_page_or_observation_export"] is True and
        result["panic_identity_authority"] is False and result["general_application_authority"] is False and
        tuple(result["native_rust_observations"])==PRIMITIVE_OBS and
        tuple(result["native"]["observations"])==PRIMITIVE_OBS and
        all(tuple(result["rust"][mode]["observations"])==PRIMITIVE_OBS and result["rust"][mode]["linked_source_prerequisites"]==3 for mode in ("debug","release")),
        "different actual qualified get16 native/Rust private observation scope")
    memory=prior["go_memory.rs"];callable=prior["go_callable.rs"]
    require(memory==primitive["go_memory.rs"] and tuple(manifest["linked_source_pins"]["go_memory.rs"])==pin(memory) and
        tuple(manifest["linked_source_pins"]["go_callable.rs"])==pin(callable) and
        primitive["root.rs"].startswith(b"pub fn s_1_g_getUint16At(") and
        set(re.findall(rb"crate::([A-Za-z0-9_]+)::",primitive["root.rs"]))=={b"go_memory"},
        "different exact shared runtime/receiverless primitive source ABI")
    return {**source,"go_memory.rs":memory,"go_callable.rs":callable,"node_get16_root.rs":primitive["root.rs"]},manifest,expected

def compose(generated):
    old=generated["lower_adapter.rs"]
    require(old.count(OLD_META)==old.count(OLD_LOWER)==1 and
        b"fn cut_16(data:Slice<u8>,offset:i64)->u16{\n        "+OLD_META+b"\n    }" in old and
        b"fn cut_28(data:Slice<u8>,offset:i64)->u16{\n        "+OLD_LOWER+b"\n    }" in old and
        NEW_META not in old and NEW_LOWER not in old and
        b"assert_eq!(v[2],3*v[3]);" in old and
        b"assert_eq!((v[6],v[7]),if i==0{(1,1)}else{(0,0)});" in old,
        "different exact two old read16 cut ABIs and counter guards")
    new=old.replace(OLD_META,NEW_META,1).replace(OLD_LOWER,NEW_LOWER,1)
    def inverse(candidate):
        require(candidate.count(NEW_META)==candidate.count(NEW_LOWER)==1 and OLD_META not in candidate and OLD_LOWER not in candidate and
            candidate.replace(NEW_META,OLD_META,1).replace(NEW_LOWER,OLD_LOWER,1)==old,
            "different exact two direct primitive adapter substitutions/inverse")
    inverse(new)
    fake=new.replace(b"add(4);require_live",b"add(5);require_live",1)
    require(fake!=new,"different adjacent adapter negative control")
    try:inverse(fake)
    except ProbeError:pass
    else:raise ProbeError("copied unrelated adapter change accepted")
    generated["lower_adapter.rs"]=new
    return old,{"prior_adapter":pin(old),"linked_adapter":pin(new),"adapter_inverse_exact":True,"copied_unrelated_change_refused":True,
        "direct_primitive_symbol":"s_1_g_getUint16At","metadata_cut":"cut_16","lower_cut":"cut_28",
        "other_hand_read16_sites_unchanged":True}

def linked_sources(private,generated,manifest,old_adapter):
    src=private/"rust-live/src";prior=manifest["linked_source_pins"]
    require({p.name for p in src.iterdir()}==set(prior)|{"node_get16_root.rs"} and len(prior)==18,"different exact nineteen linked local source roster")
    for name,want in prior.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and raw.replace(NEW_META,OLD_META,1).replace(NEW_LOWER,OLD_LOWER,1)==old_adapter and
                tuple(want)==pin(old_adapter),"different exact linked adapter inverse")
        elif name=="main.rs":
            module=b"mod node_get16_root;\n"
            require(raw.count(module)==1 and pin(raw.replace(module,b"",1))==tuple(want),"different exact single linked module declaration inverse")
        else:require(pin(raw)==tuple(want),"changed exact previously linked source "+name)
    require(physical(src/"node_get16_root.rs")==generated["node_get16_root.rs"],"different actual linked original primitive source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","fifth-repo","lower-repo","durable","minlz","writer","prior-runtime","primitive-runtime","native-diagnostic","work"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.fifth_repo,a.lower_repo,a.durable,a.minlz,a.writer,a.prior_runtime,a.primitive_runtime,a.native_diagnostic):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical composition input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive Rust-only composition work")
    os.umask(0o077)
    work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"proof";private_proof.mkdir(mode=0o700)
    require(all(stat.S_IMODE(path.lstat().st_mode)==0o700 for path in (work,private,proof,private_proof)),"different exact owner-only private work mode")
    require(all(stat.S_IMODE(path.lstat().st_mode)&0o077==0 for path in (a.writer,a.prior_runtime,a.primitive_runtime,a.native_diagnostic)),"different owner-only retained archive input mode")
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"rust_modes_executed":[],
        "general_application_authority":False,"other_hand_read16_sites_unchanged":True,"hand_storage_and_selected_final_block_remain":True,"hand_initialization_read16_unchanged":True}
    stage="helper-custody"
    cleanup=None
    try:
        build,old,verifier,cleanup,helper_custody=helpers(a.repo,a.fifth_repo,a.lower_repo,a.durable,a.original,a.minlz)
        stage="retained-source";generated,manifest,expected=retained_sources(verifier,a.durable,a.prior_runtime,a.primitive_runtime,a.native_diagnostic)
        old_adapter,adapter_custody=compose(generated)
        require(len(generated)==11,"different exact generated/runtime source set")
        stage="readonly-db";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="rust-composition";results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-custody";linked=linked_sources(private,generated,manifest,old_adapter)
        require(set(results)=={"debug","release"} and all(results[m]["source_prerequisites"]==19 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different actual linked lower plus get16 dependency count")
        for mode in ("debug","release"):
            require(physical(private_proof/("rust-"+mode+"-lower-search.stderr"))==expected and
                physical(private_proof/("rust-"+mode+"-lower-search.stdout"))==b"","different actual retained native query parity")
        old.check_db(db)
        for root,commit,tree in ((a.original,ORIGINAL,ORIGINAL_TREE),(a.fifth_repo,FIFTH_COMMIT,FIFTH_TREE),(a.lower_repo,LOWER,LOWER_TREE),
            (a.durable,DURABLE,DURABLE_TREE),(a.minlz,MINLZ,MINLZ_TREE)):source_pin(root,commit,tree)
        require(pin(physical(a.writer))==old.WRITER and pin(physical(a.prior_runtime))==PRIOR and
            pin(physical(a.primitive_runtime))==PRIMITIVE and pin(physical(a.native_diagnostic))==NATIVE,
            "changed exact actual retained archive")
        for name,raw in generated.items():write(proof/name,raw)
        jsonfile(proof/"composition-source-custody.json",{"helpers":helper_custody,"adapter":adapter_custody,"linked_source_pins":linked,
            "prior_composed_runtime":PRIOR,"primitive_runtime":PRIMITIVE,"retained_native":NATIVE,"generated_source_pins":{name:pin(raw) for name,raw in generated.items()}})
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"retained_native_observations":pin(expected),"native_rows":14,
            "generated_methods":METHODS,"explicit_hand_cuts":CUTS,"same_live_complete_Node":True,"error_read_unentered":True,
            "generated_get16_cuts":["MetaCuts::cut_16","LowerCuts::cut_28"],"existing_alias_and_counter_assertions_retained":True,
            "lower_get16_counter_per_query":"3 × 3-4 generated comparator calls","metadata_get16_counter":"one first query, zero subsequent",
            "native_reference_prior_mismatch_count":2,"private_observation_export":False,"rust":results})
    except Exception as error:
        outcome["failure_stage"]=stage;outcome["failure_type"]=type(error).__name__
        msg=str(error).encode(errors="replace");outcome["failure_message_pin"]=pin(msg)
        if isinstance(error,ProbeError) and len(msg)<=220 and all(32<=b<127 for b in msg):outcome["failure_reason"]=msg.decode()
        raise ProbeError("actual private composed get16 qualification failed at "+stage) from None
    finally:
        if cleanup is None:
            # Before any helper can fail, private has only its exclusive
            # empty proof directory. No source/DB or raw result exists.
            require(set(private.iterdir())=={private_proof} and not any(private_proof.iterdir()),"unexpected private preflight content")
            private_proof.rmdir();private.rmdir()
        else:cleanup(private)
        outcome["private_work_removed"]=True
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_GENERATED_GET16 "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
