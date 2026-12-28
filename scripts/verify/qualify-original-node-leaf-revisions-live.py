#!/usr/bin/env python3
"""First original Node.leafEntryRevisions with generated rawFlags/get16 on the readonly first leaf and private header controls.
All raw observations and the page stay private; only compact evidence leaves
the fresh work directory. Retained emitted Rust, no old writer/search/compiler replay.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
from collections import Counter
FIXTURE="testdata/typed_ir/treedb_original_node_leaf_revisions_live/"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
FIFTH="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
FIFTH_TREE="6327f05b42f24346b4259d484b9b0639a1324cf3"
LOWER="1ad26b859737c90b58f2a090293f5f10331e87cb"
LOWER_TREE="6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"
MODULE="treedb.dev/node-leaf-revisions-selected-witness"
SOURCE_ZIP=(289438,"63a1d46a10fad2e67267097d0a1dd314f301e8d6d43a2c390a9045889078b828")
SOURCE_RESULT="7ac850cef6da47c196927b0dce18567bdcbdad1d68c2053efeb27feb3d78e500"
SOURCE_DIAG="6c450065360b0644fc7f20855dc72ca61524e8ecb9fecede1a77a0011b9122a7"
ROOT_PIN=(1555,"13b2ea25083bdc34db045712e3ffe527c84a5f7e1a157418344bd92a7a9421ab")
TYPES_PIN=(1717,"a2ceb728f37cf022d65ee709ccd28acfbc1eef8372e5c709f79a7f8c88e10cfd")
TRAIT_PIN=(281,"67a12d9a9f0e07be559e56d952a88346b08a12226bf4836cabae7edf1fd7a53f")
PINS_PIN=(1315,"60f87c2099c10b013e78b5adb1863bffa9f69bc8fd967623b97d5ae7f46744df")
MEMORY_PIN=(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523")
CALLABLE_PIN=(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90")
RAWFLAGS="c8ac23b9ed2c90fde23d197b39a6c209b59ccc11"
RAWFLAGS_TREE="f1a4bb67629398ca3a6a559244eb2b26428411a4"
RAWFLAGS_DIR="evidence/treedb-original-node-rawflags-sanitized/"
RAWFLAGS_ROOT=(848,"628e4d31d071c43261856de15cd4d090cc06eebee9a657671cd3ee96aef1c6c2")
RAWFLAGS_TRAIT=(262,"435421778bb08f17a42497574dd24292bdd9489e28c1418ea0240d01fa99c1ee")
RAWFLAGS_RECEIPT=(2319,"f700ffeed22858aa6c7c837462dac3dd37dd8c2d9adcb18ad146fb9d612bde56")
GET16="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
GET16_TREE="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0"
GET16_PATH="evidence/treedb-original-lower-leaf-search-composed-get16/node_get16_root.rs"
GET16_PIN=(1713,"33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f")
SYMBOL="s_1_g_leafEntryRevisions"
RECORD="Record_4"
CUT="cut_4"
ROWS=24
ENTERED_CUTS=17
class ProbeError(ValueError):pass
def require(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return len(raw),sha(raw)
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()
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
        (want is None or blob(raw)==want),"different exact tracked source: "+name)
    return raw
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"different physical source census")
        if not p.is_dir():result[p.relative_to(root).as_posix()]=pin(physical(p))
    return result
def run(proof,label,args,cwd,env,timeout=300,expect=None):
    # Never export any raw stream; actual result values are stored only
    # in private exclusive files and never printed by either probe.
    result=subprocess.run([str(x) for x in args],cwd=cwd,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=timeout)
    jsonfile(proof/(label+".status.json"),{"status":result.returncode,"stdout":pin(result.stdout),"stderr":pin(result.stderr)})
    require(result.returncode==0,"different actual process status: "+label)
    if expect is not None:require((result.stdout,result.stderr)==expect,"different private process stream scope: "+label)
    return result.stdout
def stream_json(data):
    text=data.decode();decoder=json.JSONDecoder();rows=[]
    while text.strip():
        item,end=decoder.raw_decode(text.lstrip());text=text.lstrip()[end:]
        require(isinstance(item,dict),"different exact module receipt shape");rows.append(item)
    return rows
def definitions(raw,namespace,functions,constants=()):
    # Authenticate every file first, then select only explicit exact definitions.
    # No module loader, bytecode cache, source reread, top-level application
    # execution, or transitive helper import is performed.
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
    exec(compile(selected,"<authenticated selected definitions>","exec"),namespace)
def helpers(repo,fifth,lower,original):
    source_pin(fifth,FIFTH,FIFTH_TREE);source_pin(lower,LOWER,LOWER_TREE);source_pin(original,ORIGINAL,ORIGINAL_TREE)
    paths={
        "shared":(fifth,"scripts/verify/owned-observer-component-custody.py","39a9eb0f809cf06d3275fd9841fd7a9e649e5080"),
        "input":(fifth,"scripts/verify/owned-observer-native-input.py","9c9c7d42d7ca1ee1a3edaf3e800f2a79877a2129"),
        "native":(fifth,"scripts/verify/owned-observer-native-snapshot.py","6057b93d4de8f89d92eb07061f9b7701ef706546"),
        "fifth":(fifth,"scripts/verify/qualify-original-iterator-ensure-scratch-composed.py","46c1f6f82ae383a5cc2dd41754ab97584d5fcb82"),
        "lower":(lower,"scripts/verify/qualify-original-node-lower-search-live.py","4841b3b9e45d30c3a9d81988c77e93ee621a1b50"),
        "witness":(repo,"scripts/verify/qualify-treedb-original-node-leaf-revisions-emitted.py","ab529e697eaaa50afeb9c00e3970ae58cad275e6"),
        "prior_fixture":(repo,"scripts/verify/qualify-original-node-rawflags-get16-live.py","6d0ad9e3665818f8ce6b9a9eceab696fb254bc39"),
    }
    # All exact snapshots are authenticated before any helper definition executes.
    snapshots={name:tracked(root,path,want) for name,(root,path,want) in paths.items()}
    ns=dict(globals());ns["print"]=lambda *args,**kwargs:None
    definitions(snapshots["shared"],ns,("go_module_string","verified_tool_command"))
    ns["shared"]=types.SimpleNamespace(go_module_string=ns["go_module_string"],verified_tool_command=ns["verified_tool_command"])
    definitions(snapshots["input"],ns,("restore_db","check_db"),("ORIGINAL","ORIGINAL_TREE","WRITER","FREEZE","REFERENCE","DB","DIRS"))
    ns["old"]=types.SimpleNamespace(ORIGINAL=ns["ORIGINAL"],ORIGINAL_TREE=ns["ORIGINAL_TREE"])
    definitions(snapshots["native"],ns,("safe_path","git_bytes","pinned_tree","verify_snapshot","stage_pinned_files","selected_list","native_module"),
        ("MAX_FILE","MAX_BYTES","MAX_PATHS","FILE_CATEGORIES","UNSUPPORTED_CATEGORIES","NESTED_FILE_CATEGORIES"))
    ns["native"]=types.SimpleNamespace(**{name:ns[name] for name in ("safe_path","FILE_CATEGORIES","UNSUPPORTED_CATEGORIES","NESTED_FILE_CATEGORIES")})
    ns["source"]=types.SimpleNamespace(stream_json=stream_json)
    definitions(snapshots["fifth"],ns,("native_environment",))
    definitions(snapshots["lower"],ns,("local_selection",))
    ns["common"]=types.SimpleNamespace(git_blob=blob);ns["need"]=require
    # The source-only witness's physical() returns a checked path, while
    # this runtime driver's physical() returns bytes. Keep the authenticated
    # witness definitions in their own exact namespace rather than alter
    # any existing historical helper definitions.
    witness_ns=dict(ns)
    def witness_path(path):
        require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact physical witness source file")
        return path
    witness_ns["physical"]=witness_path
    definitions(snapshots["witness"],witness_ns,("exactly_source","exact_guarded_bool_ir","qualify_leaf_revisions_fragment"),("ORIGINAL","FILE_SHA","ORIGINAL_ID","CUT_ID"))
    ns["witness"]=types.SimpleNamespace(**witness_ns)
    prior_ns={};definitions(snapshots["prior_fixture"],prior_ns,(),("PAGE_SHA",))
    ns["PAGE_SHA"]=prior_ns["PAGE_SHA"]
    # Witness ORIGINAL is the file path; old source constants are used by
    # restore_db and check_db. Give those functions a separate pinned
    # namespace below rather than changing their actual definitions.
    old_ns=dict(ns);old_ns["ORIGINAL"]=ORIGINAL;old_ns["ORIGINAL_TREE"]=ORIGINAL_TREE
    definitions(snapshots["input"],old_ns,("restore_db","check_db"),("ORIGINAL","ORIGINAL_TREE","WRITER","FREEZE","REFERENCE","DB","DIRS"))
    ns["restore_db"]=old_ns["restore_db"];ns["check_db"]=old_ns["check_db"]
    return types.SimpleNamespace(**ns),{name:{"git_blob":blob(raw),"pin":pin(raw)} for name,raw in snapshots.items()}

def read_zip(path,expected,count):
    raw=physical(path);require(pin(raw)==expected,"different immutable source-only archive bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==count and len({r.filename for r in rows})==count and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not r.flag_bits&1 and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and
                ".." not in PurePosixPath(r.filename).parts and PurePosixPath(r.filename).as_posix()==r.filename and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=16<<20,"different exact bounded source archive roster")
        return {r.filename:z.read(r) for r in rows}

def checked_source(h,repo,original,archive,rawflags_repo,get16_repo):
    # Exact actual source-only archive; no prior private runtime
    # archive or observation fingerprint is acquired or re-exported.
    files=read_zip(archive,SOURCE_ZIP,8)
    require(set(files)=={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr","root.rs","go_memory_types.rs","go_root_cut_abi.rs","fragment-pins.json"} and
         sha(files["RESULT.json"])==SOURCE_RESULT and sha(files["diagnostics.json"])==SOURCE_DIAG,"different exact actual original leaf revisions source receipt")
    result=json.loads(files["RESULT.json"]);diag=json.loads(files["diagnostics.json"])
    command=result["compiler"]
    require(result["outcome"]=="original_node_leaf_revisions_private_root_fragment_rendered" and result["local_status"]=="local_ir_checked" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and result["diagnostics_sha256"]==SOURCE_DIAG and
        command["status"]==2 and all(command[k+"_bytes"]==len(files["translate."+k]) and command[k+"_sha256"]==sha(files["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(files["translate.stderr"])==result["first_reject"]==diag["normal_failure"],"different measured source-only leaf revisions compiler scope")
    checked=diag["archive_source_admission"]["diagnostic_checked_source"];focus=checked["focused_source_calls"];local=focus["root_cut_local_ir"]
    root=result["checked_source"]["root"];cut=result["focus"]["cut"];site=result["focus"]["root_call"]
    raw=physical(original/"internal/node/node.go");page=physical(original/"engine/page/page.go")
    require(h.witness.exactly_source(raw,page,{root["id"]:root,cut["id"]:cut},result["selection"])=={root["id"]:root,cut["id"]:cut} and
        result["checked_source"]["complete"] is True and local["declaration"]==root and local["status"]=="local_ir_checked" and
        (local["blocks"],local["instructions"],local["values"],local["places"],local["type_rows"])==(4,12,12,4,18) and
        focus["root"]==root["id"] and focus["bodies"]==[root] and focus["cut_declarations"]==[cut] and
        len(focus["sites"])==1 and focus["sites"][0]["site"]==site and focus["sites"][0]["boundary"]=="explicit_root_cut",
        "different exact actual checked guarded leaf revisions source and IR")
    physical_rows=h.witness.exact_guarded_bool_ir(local,site,cut)
    require(physical_rows==result["physical_guarded_bool"],"different exact actual original guarded scalar producer proof")
    frag=local["fragment"]
    pins,root_rust,types_rust,trait=h.witness.qualify_leaf_revisions_fragment(frag,local,physical_rows,original,result["selection"])
    require(frag["status"]=="fragment_rendered" and not frag.get("failure") and pins==result["fragment"]["pins"]==json.loads(files["fragment-pins.json"]) and
        result["fragment"]["copied_render_controls"]==5 and result["fragment"]["copied_source_physical_controls"]==5 and
        pins["rust_symbol"]==SYMBOL and pins["cut_symbol"]==CUT and pins["named_records"]["Node"]["rust_name"]==RECORD and
        pins["complete_checked_guarded_dispatch"] is True and pins["historical_serialized_terminators_authority"] is False and
        pin(files["root.rs"])==ROOT_PIN and pin(files["go_memory_types.rs"])==TYPES_PIN and pin(files["go_root_cut_abi.rs"])==TRAIT_PIN and
        pin(files["fragment-pins.json"])==PINS_PIN and root_rust==files["root.rs"] and types_rust==files["go_memory_types.rs"] and trait==files["go_root_cut_abi.rs"],
        "different actual positive-only original guarded leaf revisions source/ABI")
    source_pin(rawflags_repo,RAWFLAGS,RAWFLAGS_TREE);source_pin(get16_repo,GET16,GET16_TREE)
    raw_root=tracked(rawflags_repo,RAWFLAGS_DIR+"root.rs","ab5dc36456f17da126408af18285ec864d226d6f")
    raw_types=tracked(rawflags_repo,RAWFLAGS_DIR+"go_memory_types.rs","1c2ad11c1c32783be3a149d9ea1ce68c2172dfa1")
    raw_trait=tracked(rawflags_repo,RAWFLAGS_DIR+"go_root_cut_abi.rs","fd332b59ca88d3a5a62a5fc37e0d1cdb36f9205a")
    receipt_raw=tracked(rawflags_repo,RAWFLAGS_DIR+"receipt.json","87385d1c204afcb0f254022753d9d355401c0bd2")
    require(pin(raw_root)==RAWFLAGS_ROOT and pin(raw_types)==TYPES_PIN and raw_types==types_rust and pin(raw_trait)==RAWFLAGS_TRAIT and
        pin(receipt_raw)==RAWFLAGS_RECEIPT,"different immutable exact generated rawFlags same complete Node sources/sanitized receipt")
    receipt=json.loads(receipt_raw);prior=receipt["prior_actual_runtime"]
    require(prior["status"]=="PASS" and prior["observation_rows"]==15 and prior["generated_get16_cut_calls_per_rust_mode"]==14 and
        prior["all_modes_match_independent_oracle"] is True and prior["historical_workload_replayed"] is False,
        "different actual prior sanitized rawFlags parity scope")
    # Isolate only the checked ABI namespace. Same complete Node type
    # bytes are shared with the generated leaf root, no conversion/copy.
    old=b"crate::go_root_cut_abi::";new=b"crate::rawflags_cut_abi::"
    require(raw_root.count(old)==1 and new not in raw_root and raw_root.count(b"Cut::cut_4(t_2.clone(), t_3.clone())")==1 and
        raw_trait.count(b"fn cut_4(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;")==1,"different exact rawFlags namespace/cut roster")
    relocated=raw_root.replace(old,new)
    require(relocated.count(new)==1 and relocated.replace(new,old)==raw_root,"different exact rawFlags namespace inverse")
    get16=tracked(get16_repo,GET16_PATH,"ce66abda3ffb027ea9d9ab94857c4f37fd67eb48")
    require(pin(get16)==GET16_PIN and get16.startswith(b"pub fn s_1_g_getUint16At(") and
        set(re.findall(rb"crate::([A-Za-z0-9_]+)::",get16))=={b"go_memory"},"different immutable qualified generated get16 source")
    memory=tracked(repo,"internal/compiler/runtime/go_memory.rs","9a2453b43cde07f10468294e8a01f75e20b13665")
    callable_runtime=tracked(repo,"internal/compiler/runtime/typed_ir_callable.rs","eb70fa53d8757686ca6398009ed34cc52bdaedf8")
    require(pin(memory)==MEMORY_PIN and pin(callable_runtime)==CALLABLE_PIN,"different exact shared ordinary runtime assets")
    return {"root.rs":root_rust,"go_memory_types.rs":types_rust,"go_root_cut_abi.rs":trait,"rawflags_root.rs":relocated,"rawflags_cut_abi.rs":raw_trait,
        "get16_root.rs":get16,"go_memory.rs":memory,"go_callable.rs":callable_runtime},pin(root_rust)

def expected_rows(h,page):
    # Exact prior fixture pin is used privately from an authenticated
    # historical literal, never echoed in this public evidence.
    require(pin(page)==(4096,h.PAGE_SHA),"different actual immutable selected first leaf page")
    flags=int.from_bytes(page[12:14],"little")
    require(flags&0x003f==4,"different independently decoded authentic leaf type")
    initial=bool(flags&0x0040)
    require(initial,"different authentic revision divergence control fixture")
    view=bool(int.from_bytes(page[19:21],"little")&0x0040)
    expected=((False,initial),)*5+((False,False),)*3+((False,True),)*4+((False,False),(False,initial),(False,False),(False,view),
        (False,False),(True,False),(False,True),(False,False),(True,False),(False,False),(True,False),(True,False))
    out=bytes(v for row in expected for v in row)
    require(len(out)==ROWS*2,"different independent guarded Boolean observation census")
    return out

def fresh_native(h,repo,fifth,original,private,proof,db,go,outcome):
    env=h.native_environment(original,private,proof,go)
    entries=h.pinned_tree(original,ORIGINAL,ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries[name]==("100644","blob",want),"different exact original native module manifest")
    mod=h.git_bytes(original,"cat-file","blob",entries["go.mod"][2]);summ=h.git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(blob(mod)==entries["go.mod"][2] and blob(summ)==entries["go.sum"][2],"different exact original native module bytes")
    source=tracked(repo,FIXTURE+"native_probe.go");observer=tracked(repo,FIXTURE+"native_observer.go.txt")
    tree_observer=tracked(fifth,"testdata/typed_ir/treedb_original_iterator_ensure_scratch_composed/native_next_observer.go.txt","d893e3b6dfb8b111581a92d3fe83ee06273bcb50")
    discovery=private/"native-discovery";h.native_module(discovery,mod,summ,original,source,MODULE)
    before=census(discovery)
    selected,mandatory,dirs=h.local_selection(h.selected_list(discovery,proof,"native-discovery-source",env,go),original,MODULE)
    require(census(discovery)==before,"changed actual native selection input")
    require("internal/node/node.go" in mandatory,"actual original Node declaration file not selected")
    paths=set(mandatory);paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    snapshot=private/"native-snapshot";manifest=h.stage_pinned_files(original,snapshot,entries,paths)
    observers={"treedb.dev/internal/node":"internal/node/zz_rusty_gopher_node_leaf_revisions_witness.go","treedb.dev/internal/tree":"internal/tree/zz_rusty_gopher_next_witness.go"}
    for name,raw in ((observers["treedb.dev/internal/node"],observer),(observers["treedb.dev/internal/tree"],tree_observer)):
        require(name not in entries and name not in manifest,"different exact additive native observer path")
        dest=snapshot/h.safe_path(name);write(dest,raw);dest.chmod(0o400)
        manifest[name]={"git":blob(raw),"pin":pin(raw),"mode":0o400}
    h.verify_snapshot(snapshot,manifest)
    native=private/"native";h.native_module(native,mod,summ,snapshot,source,MODULE);before=census(native)
    require(h.local_selection(h.selected_list(native,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_paths=observers)==
            (selected,mandatory,dirs),"different exact actual original immutable selected source roster")
    h.verify_snapshot(snapshot,manifest);require(census(native)==before,"changed actual native probe input")
    binary=private/"native-node-leaf-revisions"
    run(proof,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."],native,env,timeout=900)
    bp=pin(physical(binary));h.verify_snapshot(snapshot,manifest);require(census(native)==before,"changed actual native build input")
    page=private/"private-leaf";observations=private/"native-private-values"
    outcome["native_original_attempted"]=True;h.check_db(db)
    run(proof,"native-original",[binary,db,page,observations],native,env,timeout=120,expect=(b"",b""))
    h.check_db(db);h.verify_snapshot(snapshot,manifest);source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(census(native)==before and pin(physical(binary))==bp,"changed actual native source/binary")
    raw=physical(page);expected=expected_rows(h,raw)
    require(stat.S_IMODE(observations.stat().st_mode)==0o600 and stat.S_IMODE(page.stat().st_mode)==0o600 and physical(observations)==expected,"different actual private original guarded-leaf-revisions observations")
    outcome["native_original_executed"]=True
    return page,expected,{"observation_rows":ROWS,"selected_original_file_count":len(manifest),"source_probe":pin(source),"observer":pin(observer),"read_only_fixture_acquisition":True}

def rust_modes(repo,private,proof,inputs,page,expected,rustc,outcome):
    outcome["rust_substage"]="public-driver-roster"
    src=private/"rust-src";src.mkdir();build=private/"rust-build";build.mkdir()
    driver=tracked(repo,FIXTURE+"rust_probe.rs")
    require(driver.count(b"root::s_1_g_leafEntryRevisions::<Cuts>")==2 and driver.count(b"rawflags_root::s_1_g_rawFlags::<FlagsCuts>")==1 and
        driver.count(b"get16_root::s_1_g_getUint16At")==1,"different exact generated three-root caller sites")
    exact={**inputs,"main.rs":driver};require(set(exact)=={"root.rs","go_memory_types.rs","go_root_cut_abi.rs","rawflags_root.rs","rawflags_cut_abi.rs","get16_root.rs","go_memory.rs","go_callable.rs","main.rs"},"different exact linked guarded method module roster")
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact};before=census(src)
    home=private/"rust-home";home.mkdir();tmp=private/"rust-tmp";tmp.mkdir();tools=private/"rust-tools";tools.mkdir()
    outcome["rust_substage"]="tool-custody"
    tool_rows={}
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        require(chosen,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);raw=physical(target);require(os.access(target,os.X_OK),"different executable Rust tool")
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(raw)}
    require(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust path")
    require(tuple(tool_rows["rustc"]["pin"])==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),"different pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    outcome["rust_substage"]="rustc-version"
    version=run(proof,"rustc-version",[rustc,"--version","--verbose"],src,env)
    require(b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version,"different exact Rust toolchain")
    results={};page_pin=pin(physical(page))
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate="original_node_leaf_revisions_"+mode;binary=build/crate;dep=build/(crate+".d")
        outcome["rust_substage"]="rust-"+mode+"-build"
        run(proof,"rust-"+mode+"-build",[rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","main.rs"],src,env,timeout=240)
        outcome["rust_substage"]="rust-"+mode+"-dependency-custody"
        bp=pin(physical(binary));dr=physical(dep);rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                require(lhs not in rules,"duplicate actual Rust dep output rule");rules[lhs]=rhs.split(" ")
        require(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different actual exact Rust output dep rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            require(path.resolve(strict=True)==path and path.is_file(),"different actual linked source");linked.append(path)
        require(len(linked)==len(set(linked))==9 and set(linked)==paths and census(src)==before,"different exact actual nine guarded leaf revision source assets")
        result_path=private/("rust-"+mode+"-private-values")
        require(pin(physical(page))==page_pin,"changed private actual leaf before Rust")
        outcome["rust_substage"]="rust-"+mode+"-guarded-leaf-revisions"
        run(proof,"rust-"+mode+"-guarded-leaf-revisions",[binary,page,result_path],src,env,timeout=120,expect=(b"",b""))
        outcome["rust_substage"]="rust-"+mode+"-private-equality"
        require(stat.S_IMODE(result_path.stat().st_mode)==0o600 and physical(result_path)==expected and pin(physical(binary))==bp and physical(dep)==dr and census(src)==before and
                pin(physical(page))==page_pin,"different exact original private observations/linked Rust input")
        for name,row in tool_rows.items():
            require((tools/name).resolve(strict=True)==Path(row["path"]) and pin(physical(Path(row["path"])))==row["pin"],"different selected Rust tool")
        require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present after Rust run")
        outcome["rust_modes_executed"].append(mode)
        results[mode]={"observation_rows":ROWS,"all_private_rows_match":True,"linked_source_prerequisites":9,"rawflags_entries":ENTERED_CUTS,"get16_entries":ENTERED_CUTS}
    outcome["rust_substage"]="complete"
    return results,{name:pin(raw) for name,raw in exact.items()}

def cleanup(private):
    # Only the exclusively created fresh private child, never an input
    # checkout or artifact. Make owned readonly DB/source directories
    # removable without following any symlink.
    require(private.is_absolute() and private.resolve(strict=True)==private and private.name=="private" and private.is_dir(),"different exact private cleanup root")
    for root,dirs,files in os.walk(private,topdown=True,followlinks=False):
        p=Path(root);require(p.is_relative_to(private) and not p.is_symlink(),"different private cleanup directory")
        p.chmod(0o700)
    shutil.rmtree(private)
    require(not private.exists(),"private observations not removed")

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","fifth-repo","lower-repo","rawflags-repo","get16-repo","writer","source-proof","work","rustc","go-tool"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.fifth_repo,a.lower_repo,a.writer,a.source_proof,a.rawflags_repo,a.get16_repo,a.rustc,a.go_tool):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical runtime input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive guarded-leaf-revisions work")
    os.umask(0o077);work.mkdir(mode=0o700);private=work/"private";private.mkdir(mode=0o700);proof=work/"proof";proof.mkdir(mode=0o700);private_proof=private/"operation-receipts";private_proof.mkdir(mode=0o700)
    outcome={"status":"failed","native_original_attempted":False,"native_original_executed":False,"rust_modes_executed":[],
        "historical_writer_search_compiler_replayed":False,"panic_identity_authority":False,"general_application_authority":False}
    stage="helper-custody"
    try:
        h,helper_pins=helpers(a.repo,a.fifth_repo,a.lower_repo,a.original)
        stage="retained-source";assets,root_pin=checked_source(h,a.repo,a.original,a.source_proof,a.rawflags_repo,a.get16_repo)
        stage="readonly-fixture";db=private/"db";h.restore_db(a.writer,db,private_proof)
        stage="native";page,expected,native=fresh_native(h,a.repo,a.fifth_repo,a.original,private,private_proof,db,a.go_tool,outcome)
        stage="rust";rust,linked=rust_modes(a.repo,private,private_proof,assets,page,expected,a.rustc,outcome)
        stage="final-custody"
        h.check_db(db);source_pin(a.original,ORIGINAL,ORIGINAL_TREE);source_pin(a.fifth_repo,FIFTH,FIFTH_TREE);source_pin(a.lower_repo,LOWER,LOWER_TREE)
        source_pin(a.rawflags_repo,RAWFLAGS,RAWFLAGS_TREE);source_pin(a.get16_repo,GET16,GET16_TREE)
        require(pin(physical(a.source_proof))==SOURCE_ZIP and pin(physical(a.writer))==h.WRITER and outcome["rust_modes_executed"]==["debug","release"] and
             len(expected)==ROWS*2,"different exact final retained evidence")
        for name,raw in assets.items():write(proof/name,raw)
        jsonfile(proof/"source-custody.json",{"original_commit":ORIGINAL,"original_tree":ORIGINAL_TREE,"retained_public_source_artifact":SOURCE_ZIP,
            "rawflags_public_source_commit":RAWFLAGS,"get16_public_source_commit":GET16,
            "helper_snapshots":helper_pins,"root":root_pin,"linked_public_sources":linked,"rawflags_namespace_inverse":True})
        outcome.update({"status":"PASS","observation_rows":ROWS,"all_private_rows_match_independent_oracle":True,
            "generated_rawflags_calls_per_rust_mode":ENTERED_CUTS,"generated_get16_calls_per_rust_mode":ENTERED_CUTS,
            "source_root":root_pin,"native":native,"rust":rust,
            "exact_ordered_guarded_dispatch":True,"same_complete_node_receiver":True,"cache_vs_raw_header_distinguished":True,
            "revision_mask_unrelated_bits_control":True,"nonleaf_short_and_nil_data_skip_cut":True,
            "distinct_receiver_alias_and_copy_controls":True,"getter_nilness_length_capacity_cached_fields_and_visible_bytes_unchanged":True,"independent_receiver_revision_divergence_control":True,
            "private_scratch_header_change_only":True,"nil_short_catch_only":True,"no_raw_page_or_observation_export":True,
            "no_private_scalar_or_observation_fingerprint_export":True})
    except Exception as error:
        outcome["failure_stage"]=stage
        outcome["failure_type"]="qualification_failure"
        # A fixed process stage/status is safe; never copy private stdout,
        # stderr, observation values, paths or any of their fingerprints.
        substage=outcome.get("rust_substage")
        if substage in {"rustc-version","rust-debug-build","rust-release-build","rust-debug-guarded-leaf-revisions","rust-release-guarded-leaf-revisions"}:
            status_path=private_proof/(substage+".status.json")
            if status_path.is_file() and not status_path.is_symlink():
                status=json.loads(physical(status_path)).get("status")
                if type(status) is int and -255<=status<=255:outcome["rust_process_status"]=status
        raise ProbeError("actual private guarded leaf revisions qualification failed at "+stage) from None
    finally:
        cleanup(private)
        outcome["private_work_removed"]=True
        jsonfile(proof/"RESULT.json",outcome)
        print("RG_ORIGINAL_NODE_LEAF_REVISIONS_PARITY "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
