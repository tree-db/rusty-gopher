#!/usr/bin/env python3
"""First Rust-only real lower+metadata+compare+get16+Count composition.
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
GET16_DURABLE="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
GET16_DURABLE_TREE="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0"
DIR="evidence/treedb-original-lower-leaf-search-composed-get16/"
PRIOR=(31255,"d39e48040254c9664c3e6d25da2a8e37c6707a950642cd070b1699bd4ad883d1")
COUNT=(11170,"2f5ff424172237ac3f78de40fec0683b94a4750aa1df2ea7f37c048ccb9504ca")
COUNT_RESULT=(2640,"4f0d4a90688ea7b40ab0b8346bc35affae1394abf88a02ef5f4aadf924ac1868")
COUNT_CUSTODY=(2040,"e484bfbd0c0ce0f339ef1e42edf38ed6446d5473d9e3676f94c9a1ad660e8535")
NATIVE=(110537,"24bb21f20f23c4b50a349277d8017a5bb556442fdfd6120ff1b2480613005db8")
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
COUNT_OBS=(45,"05e4bd4db7d3e836d38005af1ede062cd719558327ec8124942e5abd2afd67f2")
COUNT_ROOT=(641,"533989b4be1f3cbb66f61fe68d7b81d12c4651dce63ff79c6f586ac5859c5132")
COUNT_TYPES=(3434,"8840a8f0a6d06f1884e1cb8fb9423a33b7eeacf0af3ace11cda4c532610e363d")
SOURCES=("root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs","leaf_compare_root.rs","leaf_compare_types.rs","node_get16_root.rs","go_memory.rs","go_callable.rs")
METHODS=["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey","getUint16At","Node.Count"]
CUTS=["leafEntryRevisions (hand rawFlags/read16)","selected final BlockWithMeta (hand read16)","ErrCorruptedNode nilness"]
OLD_META=b"add(5);require_live(&receiver);receiver.deref_place().load().f_1_g_count"
OLD_LOWER=b"add(1);require_live(&receiver);receiver.deref_place().load().f_1_g_count"
NEW_META=b"add(5);require_live(&receiver);crate::node_count_root::s_1_g_Count(receiver)"
NEW_LOWER=b"add(1);require_live(&receiver);crate::node_count_root::s_1_g_Count(receiver)"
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
def helpers(repo,fifth,lower,durable,get16_durable,original,minlz):
    for root,commit,tree in ((fifth,FIFTH_COMMIT,FIFTH_TREE),(lower,LOWER,LOWER_TREE),(durable,DURABLE,DURABLE_TREE),
                             (get16_durable,GET16_DURABLE,GET16_DURABLE_TREE),(original,ORIGINAL,ORIGINAL_TREE),(minlz,MINLZ,MINLZ_TREE)):source_pin(root,commit,tree)
    paths={
        "shared":(fifth,"scripts/verify/owned-observer-component-custody.py","39a9eb0f809cf06d3275fd9841fd7a9e649e5080"),
        "deps":(fifth,"scripts/verify/qualify-owned-observer-dependency-custody.py","02cdfc3251cb6ae36ac77ddadb0339265c625f79"),
        "parser":(fifth,"scripts/verify/owned-next-dependency-parsers.py","9880f1269d9fcbcbe62ec5fa1086f443fe6b3112"),
        "old":(fifth,"scripts/verify/owned-observer-native-input.py","9c9c7d42d7ca1ee1a3edaf3e800f2a79877a2129"),
        "fifth":(fifth,"scripts/verify/qualify-original-iterator-ensure-scratch-composed.py","46c1f6f82ae383a5cc2dd41754ab97584d5fcb82"),
        "lower":(lower,"scripts/verify/qualify-original-node-lower-search-live.py","4841b3b9e45d30c3a9d81988c77e93ee621a1b50"),
        "durable":(get16_durable,"scripts/verify/verify-original-lower-composed-get16-durable-source.py","952948c596748beae2995e08f9b9dab5f5b14d81"),
        "cleanup":(repo,"scripts/verify/qualify-original-node-count-scalar-getter-live.py","42c35da990da6a31f48216d6b7f5d29bf0b1a461"),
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
    old_bound="len(paths)==16";new_bound="len(paths)==20"
    require(original_definition.count(old_bound)==1 and new_bound not in original_definition,"different exact prior linked source bound")
    adapted=original_definition.replace(old_bound,new_bound,1)
    require(adapted.replace(new_bound,old_bound,1)==original_definition,"different exact single definition inverse")
    parsed=ast.parse(adapted)
    require(len(parsed.body)==1 and isinstance(parsed.body[0],ast.FunctionDef) and parsed.body[0].name=="build_and_run","different exact adapted build definition")
    ns=dict(globals());ns.update({"shared":shared,"deps":deps,"parser":parser,"old":types.SimpleNamespace(**old_ns),
        "fifth":types.SimpleNamespace(**fifth_ns),"fifth_repo":fifth,"run":private_run,"print":lambda *a,**k:None})
    selected_defs(snapshots["lower"],ns,(),("ROOT_NAME",))
    exec(compile(parsed,"<authenticated lower build exact twenty-source census>","exec"),ns)
    selected_defs(snapshots["cleanup"],ns,("cleanup",))
    return ns["build_and_run"],ns["old"],verifier,ns["cleanup"],{"source_snapshots":{name:{"git_blob":blob(raw),"pin":pin(raw)} for name,raw in snapshots.items()},
        "prior_build_definition":pin(original_definition.encode()),"adapted_build_definition":pin(adapted.encode()),
        "only_source_count_changed":[16,20],"exact_definition_inverse":True,"safe_private_stream_capture_only":True}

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

def original_native(archive):
    files=read_zip(archive,NATIVE,22)
    result=json.loads(files["RESULT.json"]);stdout=files["native-original.stdout"];stderr=files["native-original.stderr"]
    require(result["status"]=="native_diagnostic_measured" and result["native_original_attempted"] is True and result["native_original_executed"] is True and
        result["rust_executed"] is False and result["old_writer_replayed"] is False and result["old_assertion_stop_not_relabelled"] is True and
        tuple(result["native_observations"])==pin(stderr)==OBS and stdout==b"" and stderr.count(b"\n")==31 and
        stderr.endswith(b"summary rows=14 prior_mismatch=2 decoded_mismatch=0 data_mismatch=0 errors=0\n"),"different exact retained actual native reference")
    measured=result["actual_lower_native_diagnostic"]
    require(len(measured["actual_rows"])==14 and measured["prior_mismatches"]==2 and measured["decoded_mismatches"]==measured["data_mismatches"]==measured["errors"]==0,
        "different actual native decoded/reference scope")
    return stderr

def named_records(raw):
    # The ordinary record grammar is finite here. Verify complete
    # declarations rather than matching a field name or layout prefix.
    pattern=rb"(?m)^#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct (Record_[0-9]+) \{\n(?:    pub f_[0-9]+_g_[A-Za-z0-9_]+: [^\n]+,\n)*\}\n\n"
    rows=list(re.finditer(pattern,raw))
    require(rows and b"".join(m.group(0) for m in rows)==raw and len({m.group(1) for m in rows})==len(rows),"different exact complete generated record declarations")
    return {m.group(1):m.group(0) for m in rows}
def normalized_count_root(root,types,prior_types):
    require(pin(root)==COUNT_ROOT and pin(types)==COUNT_TYPES,"different actual original Count root/types")
    mapping={b"Record_4":b"Record_9",b"Record_10":b"Record_12",b"Record_15":b"Record_17"}
    prior=named_records(prior_types);new=named_records(types)
    require(set(prior)==set(mapping.values()) and set(new)==set(mapping)|{b"Record_5",b"Record_11",b"Record_16"},"different exact named/underlying complete Node type roster")
    def translate(raw):
        return re.sub(rb"\bRecord_[0-9]+\b",lambda m:mapping.get(m.group(0),m.group(0)),raw)
    for before,after in mapping.items():
        require(translate(new[before])==prior[after],"different exact normalized full named Node/nested type source")
    for named,underlying in ((b"Record_4",b"Record_5"),(b"Record_10",b"Record_11"),(b"Record_15",b"Record_16")):
        require(new[underlying].replace(b"pub struct "+underlying,b"pub struct "+named,1)==new[named],"different exact underlying generated record roster")
    token=b"crate::go_memory_types::Record_4";replacement=b"crate::go_memory_types::Record_9"
    require(root.startswith(b"pub fn s_1_g_Count(") and set(re.findall(rb"crate::go_memory_types::(Record_[0-9]+)",root))=={b"Record_4"} and
        root.count(token)==3 and replacement not in root,"different exact nominal Count receiver source")
    relocated=root.replace(token,replacement)
    require(relocated.count(replacement)==3 and relocated.replace(replacement,token)==root and token not in relocated,"different exact original Count receiver namespace inverse")
    return relocated,{"original_root":pin(root),"linked_root":pin(relocated),"complete_named_record_normalization":{k.decode():v.decode() for k,v in mapping.items()},
        "record_source_equal_after_rename":True,"original_types":pin(types),"linked_types":pin(prior_types),"root_namespace_inverse_exact":True}

def retained_sources(verifier,durable,get16_durable,prior_archive,count_archive,native_archive):
    files,result,cust=verifier.archive_source(prior_archive)
    refs=verifier.previous_refs(durable,files,cust);expected_manifest=verifier.manifest_for(files,result,cust,refs)
    changed={name:tracked(get16_durable,DIR+name) for name in verifier.CHANGED}
    manifest_raw=tracked(get16_durable,DIR+"manifest.json")
    verifier.verify(files,expected_manifest,manifest_raw,changed)
    require(set(files)==set(SOURCES)|{"RESULT.json","composition-source-custody.json"} and
        result["generated_methods"]==METHODS[:4] and tuple(result["retained_native_observations"])==OBS and
        result["existing_alias_and_counter_assertions_retained"] is True and len(cust["linked_source_pins"])==19,
        "different exact actual prior get16 composed source/alias custody")
    expected=original_native(native_archive)
    count=read_zip(count_archive,COUNT,5)
    require(set(count)=={"RESULT.json","source-custody.json","root.rs","go_memory_types.rs","go_memory.rs"} and
        pin(count["RESULT.json"])==COUNT_RESULT and pin(count["source-custody.json"])==COUNT_CUSTODY and
        pin(count["root.rs"])==COUNT_ROOT and pin(count["go_memory_types.rs"])==COUNT_TYPES and
        count["go_memory.rs"]==files["go_memory.rs"],"different exact qualified original Count private runtime source")
    result=json.loads(count["RESULT.json"]);source=json.loads(count["source-custody.json"])
    require(result["status"]=="PASS" and result["native_original_attempted"] is True and result["native_original_executed"] is True and
        result["rust_modes_executed"]==["debug","release"] and result["count_observations"]==15 and result["authentic_initial_count"]==160 and
        result["cached_field_distinct_from_raw_header"] is True and result["distinct_receiver_alias_and_copy_controls"] is True and
        result["getter_descriptor_values_and_visible_bytes_unchanged"] is True and result["private_scratch_header_change_only"] is True and
        result["independent_cached_count_oracle"] is True and result["exact_ordered_count_dispatch"] is True and result["copied_rehashed_overwrite_refused"] is True and result["nil_catch_only"] is True and
        result["private_work_removed"] is True and result["no_raw_page_or_observation_export"] is True and
        result["panic_identity_authority"] is False and result["general_application_authority"] is False and
        tuple(result["native_rust_observations"])==COUNT_OBS and tuple(result["native"]["observations"])==COUNT_OBS and
        all(tuple(result["rust"][mode]["observations"])==COUNT_OBS and result["rust"][mode]["linked_source_prerequisites"]==4 for mode in ("debug","release")) and
        all(tuple(source["linked_sources"][name])==pin(count[name]) for name in ("root.rs","go_memory_types.rs","go_memory.rs")),
        "different actual qualified original Count private observation scope")
    relocated,type_custody=normalized_count_root(count["root.rs"],count["go_memory_types.rs"],files["go_memory_types.rs"])
    return {**{name:files[name] for name in SOURCES},"node_count_root.rs":relocated},cust,expected,type_custody

def compose(generated):
    old=generated["lower_adapter.rs"]
    require(old.count(OLD_META)==old.count(OLD_LOWER)==1 and
        b"fn cut_5(receiver:Ptr<Node>)->u16{\n        "+OLD_META+b"\n    }" in old and
        b"fn cut_11(receiver:Ptr<Node>)->u16{\n        "+OLD_LOWER+b"\n    }" in old and
        NEW_META not in old and NEW_LOWER not in old and
        b"assert_eq!((v[0],v[1],v[4],v[5],v[8],v[9]),(1,1,1,1,0,0));" in old and
        b"assert_eq!(v[2],3*v[3]);" in old and
        b"assert_eq!((v[6],v[7]),if i==0{(1,1)}else{(0,0)});" in old,
        "different exact two old Count cut ABIs and actual counter guards")
    new=old.replace(OLD_META,NEW_META,1).replace(OLD_LOWER,NEW_LOWER,1)
    def inverse(candidate):
        require(candidate.count(NEW_META)==candidate.count(NEW_LOWER)==1 and OLD_META not in candidate and OLD_LOWER not in candidate and
            candidate.replace(NEW_META,OLD_META,1).replace(NEW_LOWER,OLD_LOWER,1)==old,
            "different exact two direct Count adapter substitutions/inverse")
    inverse(new)
    fake=new.replace(b"add(4);require_live",b"add(5);require_live",1)
    require(fake!=new,"different adjacent adapter negative control")
    try:inverse(fake)
    except ProbeError:pass
    else:raise ProbeError("copied unrelated adapter change accepted")
    generated["lower_adapter.rs"]=new
    return old,{"prior_adapter":pin(old),"linked_adapter":pin(new),"adapter_inverse_exact":True,"copied_unrelated_change_refused":True,
        "direct_Count_symbol":"s_1_g_Count","metadata_cut":"cut_5","lower_cut":"cut_11",
        "other_hand_read16_sites_unchanged":True,"counter_guards_unchanged":True}

def linked_sources(private,generated,manifest,old_adapter):
    src=private/"rust-live/src";prior=manifest["linked_source_pins"]
    require({p.name for p in src.iterdir()}==set(prior)|{"node_count_root.rs"} and len(prior)==19,"different exact twenty linked local source roster")
    for name,want in prior.items():
        raw=physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and raw.replace(NEW_META,OLD_META,1).replace(NEW_LOWER,OLD_LOWER,1)==old_adapter and
                tuple(want)==pin(old_adapter),"different exact linked adapter inverse")
        elif name=="main.rs":
            module=b"mod node_count_root;\n"
            require(raw.count(module)==1 and pin(raw.replace(module,b"",1))==tuple(want),"different exact single linked module declaration inverse")
        else:require(pin(raw)==tuple(want),"changed exact previously linked source "+name)
    require(physical(src/"node_count_root.rs")==generated["node_count_root.rs"],"different actual linked original Count source")
    return {p.name:pin(physical(p)) for p in sorted(src.iterdir())}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","fifth-repo","lower-repo","durable","get16-durable","minlz","writer","prior-runtime","count-runtime","native-diagnostic","work"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.fifth_repo,a.lower_repo,a.durable,a.get16_durable,a.minlz,a.writer,a.prior_runtime,a.count_runtime,a.native_diagnostic):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical composition input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive Rust-only composition work")
    os.umask(0o077)
    work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"proof";private_proof.mkdir(mode=0o700)
    require(all(stat.S_IMODE(path.lstat().st_mode)==0o700 for path in (work,private,proof,private_proof)),"different exact owner-only private work mode")
    require(all(stat.S_IMODE(path.lstat().st_mode)&0o077==0 for path in (a.writer,a.prior_runtime,a.count_runtime,a.native_diagnostic)),"different owner-only retained archive input mode")
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"rust_modes_executed":[],
        "general_application_authority":False,"other_hand_read16_sites_unchanged":True,"hand_storage_and_selected_final_block_remain":True,"hand_initialization_read16_unchanged":True}
    stage="helper-custody"
    cleanup=None
    try:
        build,old,verifier,cleanup,helper_custody=helpers(a.repo,a.fifth_repo,a.lower_repo,a.durable,a.get16_durable,a.original,a.minlz)
        stage="retained-source";generated,manifest,expected,type_custody=retained_sources(verifier,a.durable,a.get16_durable,a.prior_runtime,a.count_runtime,a.native_diagnostic)
        old_adapter,adapter_custody=compose(generated)
        require(len(generated)==12,"different exact generated/runtime source set")
        stage="readonly-db";db=private/"db";old.restore_db(a.writer,db,private_proof)
        stage="rust-composition";results=build(a.repo,a.original,a.minlz,private,db,private_proof,generated,expected)
        stage="final-custody";linked=linked_sources(private,generated,manifest,old_adapter)
        require(set(results)=={"debug","release"} and all(results[m]["source_prerequisites"]==20 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different actual linked lower plus Count dependency count")
        for mode in ("debug","release"):
            require(physical(private_proof/("rust-"+mode+"-lower-search.stderr"))==expected and
                physical(private_proof/("rust-"+mode+"-lower-search.stdout"))==b"","different actual retained native query parity")
        old.check_db(db)
        for root,commit,tree in ((a.original,ORIGINAL,ORIGINAL_TREE),(a.fifth_repo,FIFTH_COMMIT,FIFTH_TREE),(a.lower_repo,LOWER,LOWER_TREE),
            (a.durable,DURABLE,DURABLE_TREE),(a.get16_durable,GET16_DURABLE,GET16_DURABLE_TREE),(a.minlz,MINLZ,MINLZ_TREE)):source_pin(root,commit,tree)
        require(pin(physical(a.writer))==old.WRITER and pin(physical(a.prior_runtime))==PRIOR and
            pin(physical(a.count_runtime))==COUNT and pin(physical(a.native_diagnostic))==NATIVE,
            "changed exact actual retained archive")
        lock=physical(private_proof/"fresh-Cargo.lock");require(lock==physical(private/"rust-live/Cargo.lock"),"different actual retained fresh Cargo lock")
        dependency_custody=json.loads(physical(private_proof/"rust-source-dependency-custody.json"))
        require(tuple(dependency_custody["lock"])==pin(lock),"different actual build lock custody pin")
        write(proof/"Cargo.lock",lock)
        for name,raw in generated.items():write(proof/name,raw)
        jsonfile(proof/"composition-source-custody.json",{"helpers":helper_custody,"adapter":adapter_custody,"count_type_custody":type_custody,"fresh_cargo_lock":pin(lock),"linked_source_pins":linked,
            "prior_composed_runtime":PRIOR,"count_runtime":COUNT,"retained_native":NATIVE,"generated_source_pins":{name:pin(raw) for name,raw in generated.items()}})
        outcome.update({"status":"PASS","rust_modes_executed":["debug","release"],"retained_native_observations":pin(expected),"native_rows":14,
            "generated_methods":METHODS,"explicit_hand_cuts":CUTS,"same_live_complete_Node":True,"error_read_unentered":True,
            "generated_get16_cuts":["MetaCuts::cut_16","LowerCuts::cut_28"],"generated_Count_cuts":["MetaCuts::cut_5","LowerCuts::cut_11"],"Count_calls":28,"fresh_cargo_lock":pin(lock),"existing_alias_and_counter_assertions_retained":True,
            "lower_get16_counter_per_query":"3 × 3-4 generated comparator calls","metadata_get16_counter":"one first query, zero subsequent",
            "native_reference_prior_mismatch_count":2,"private_observation_export":False,"rust":results})
    except Exception as error:
        outcome["failure_stage"]=stage;outcome["failure_type"]=type(error).__name__
        msg=str(error).encode(errors="replace");outcome["failure_message_pin"]=pin(msg)
        if isinstance(error,ProbeError) and len(msg)<=220 and all(32<=b<127 for b in msg):outcome["failure_reason"]=msg.decode()
        raise ProbeError("actual private composed Count qualification failed at "+stage) from None
    finally:
        if cleanup is None:
            # Before any helper can fail, private has only its exclusive
            # empty proof directory. No source/DB or raw result exists.
            require(set(private.iterdir())=={private_proof} and not any(private_proof.iterdir()),"unexpected private preflight content")
            private_proof.rmdir();private.rmdir()
        else:cleanup(private)
        outcome["private_work_removed"]=True
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_GENERATED_COUNT "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
