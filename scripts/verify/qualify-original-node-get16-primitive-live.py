#!/usr/bin/env python3
"""First original Node.getUint16At on the exact readonly first leaf.
All raw observations and the page stay private; only compact evidence leaves
the fresh work directory. Retained emitted Rust, no old writer/search/compiler replay.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,stat,subprocess,types,zipfile
from pathlib import Path,PurePosixPath
FIXTURE="testdata/typed_ir/treedb_original_node_get16_primitive_live/"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
FIFTH="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
FIFTH_TREE="6327f05b42f24346b4259d484b9b0639a1324cf3"
LOWER="1ad26b859737c90b58f2a090293f5f10331e87cb"
LOWER_TREE="6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"
MODULE="treedb.dev/node-get16-selected-witness"
PAGE_SHA="6eca34cf9bea342f3a1dff5c30fb96e4c90a164be8a7b493236b6816f7d21e86"
SOURCE_ZIP=(285105,"1b586bf9b7a61b116bd06b84fd8d2ab3b6b7b06f076dd58f11777a14bd140f4c")
SOURCE_RESULT="92aba71180d30ae4f513f87efe5b93437449917fdd0c8fca580704db6bc91b98"
SOURCE_DIAG="e67bc6da7d4770bb1a906e35359a486e5202769e108b132b7489d96803d12f3c"
ROOT_SHA="33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f"
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
SYMBOL="s_1_g_getUint16At"
ROWS=4095+4+12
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
        "witness":(repo,"scripts/verify/qualify-treedb-original-node-get16-primitive.py","c242c1ff1172168aba65b20cfc1807cd49ef4910"),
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
    definitions(snapshots["witness"],ns,("independent_root","verified_read_ir","verify_primitive_fragment"),("ORIGINAL","FILE_SHA","PINS","ORIGINAL_ID","SITES","SOURCE_READS"))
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

def checked_source(h,repo,original,archive):
    files=read_zip(archive,SOURCE_ZIP,6)
    require(set(files)=={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr","root.rs","fragment-pins.json"} and
         sha(files["RESULT.json"])==SOURCE_RESULT and sha(files["diagnostics.json"])==SOURCE_DIAG,"different exact actual original source receipt")
    result=json.loads(files["RESULT.json"]);diag=json.loads(files["diagnostics.json"])
    command=result["compiler"]
    require(result["outcome"]=="original_node_get16_private_fragment_rendered" and result["local_status"]=="local_ir_checked" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and result["diagnostics_sha256"]==SOURCE_DIAG and
        command["status"]==2 and all(command[k+"_bytes"]==len(files["translate."+k]) and command[k+"_sha256"]==sha(files["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(files["translate.stderr"])==result["first_reject"]==diag["normal_failure"],"different measured source-only primitive compiler scope")
    checked=diag["archive_source_admission"]["diagnostic_checked_source"];focus=checked["focused_source_calls"];local=focus["local_body"]
    root=result["checked_source"]["root"];raw=physical(original/"internal/node/node.go")
    require(h.independent_root(raw,{root["id"]:root},result["selection"])==root and
        result["checked_source"]["complete"] is True and local["declaration"]==root and local["status"]=="local_ir_checked" and
        (local["blocks"],local["instructions"],local["values"],local["places"])==(1,18,18,9) and
        focus["root"]==root["id"] and not local["calls"],"different exact actual checked primitive source and IR")
    physical_rows=h.verified_read_ir(local,raw)
    require(physical_rows==result["physical_read_receipts"],"different exact actual original typed read proof")
    outer=local["fragment"];frag=outer["primitive_read_receipt"]
    require(outer["status"]=="fragment_rendered" and not outer.get("failure") and
        [k for k,v in outer.items() if k.endswith("receipt") and isinstance(v,dict)]==["primitive_read_receipt"] and
        h.verify_primitive_fragment(local,root,physical_rows)==result["fragment"]==json.loads(files["fragment-pins.json"]) and
        frag["rust_symbol"]==SYMBOL and len(files["root.rs"])==1713 and frag["rust_sha256"]==ROOT_SHA==sha(files["root.rs"]) and
        pin(files["fragment-pins.json"])==(1314,"8d8ab3f7cb1b24ed2ec6b951ce27f8dda42e892a34c1e1354e0dad1ac5b584da") and
        frag["rust_fragment"].encode()==files["root.rs"] and frag["compiler_memory_runtime_sha256"]==MEMORY_SHA and
        frag["startup_authority"] is False and frag["application_authority"] is False and frag["panic_identity_authority"] is False,
        "different actual positive-only primitive emitted source/ABI")
    memory=tracked(repo,"internal/compiler/runtime/go_memory.rs")
    require(sha(memory)==MEMORY_SHA,"different actual selected ordinary memory runtime")
    return {"root.rs":files["root.rs"],"go_memory.rs":memory},pin(files["root.rs"])

def expected_rows(page):
    require(pin(page)==(4096,PAGE_SHA),"different actual immutable selected first leaf page")
    out=bytearray()
    # Python byte arithmetic, independently of either original generated
    # function; each private row independently binds signed offset and
    # exact initial descriptor length/capacity/nilness as well as value.
    def record(off,length,capacity,is_nil,value,trap):
        out.extend(bytes((int(trap),))+value.to_bytes(2,"little")+b"\x01"+off.to_bytes(8,"little",signed=True)+
                   length.to_bytes(4,"little")+capacity.to_bytes(4,"little")+bytes((int(is_nil),)))
    def legal(start,off,length,capacity):
        idx=start+off;value=page[idx]+256*page[idx+1]
        record(off,length,capacity,False,value,False)
    for off in range(4095):legal(0,off,4096,4096)
    for args in ((17,0,16,4079),(17,14,16,4079),(17,6,16,47),(4094,0,2,2)):legal(*args)
    for off in (-1,4095,4096,2**63-1,-2**63):record(off,4096,4096,False,0,True)
    for off in (15,16,-1):record(off,16,4079,False,0,True)
    record(15,16,47,False,0,True)
    record(0,0,0,True,0,True)
    record(0,0,4096,False,0,True)
    record(0,1,4096,False,0,True)
    require(len(out)==ROWS*21,"different independent private primitive oracle census")
    return bytes(out)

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
    observers={"treedb.dev/internal/node":"internal/node/zz_rusty_gopher_node_get16_witness.go","treedb.dev/internal/tree":"internal/tree/zz_rusty_gopher_next_witness.go"}
    for name,raw in ((observers["treedb.dev/internal/node"],observer),(observers["treedb.dev/internal/tree"],tree_observer)):
        require(name not in entries and name not in manifest,"different exact additive native observer path")
        dest=snapshot/h.safe_path(name);write(dest,raw);dest.chmod(0o400)
        manifest[name]={"git":blob(raw),"pin":pin(raw),"mode":0o400}
    h.verify_snapshot(snapshot,manifest)
    native=private/"native";h.native_module(native,mod,summ,snapshot,source,MODULE);before=census(native)
    require(h.local_selection(h.selected_list(native,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_paths=observers)==
            (selected,mandatory,dirs),"different exact actual original immutable selected source roster")
    h.verify_snapshot(snapshot,manifest);require(census(native)==before,"changed actual native probe input")
    binary=private/"native-node-get16"
    run(proof,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."],native,env,timeout=900)
    bp=pin(physical(binary));h.verify_snapshot(snapshot,manifest);require(census(native)==before,"changed actual native build input")
    page=private/"private-leaf";observations=private/"native-private-values"
    outcome["native_original_attempted"]=True;h.check_db(db)
    run(proof,"native-original",[binary,db,page,observations],native,env,timeout=120,expect=(b"",b""))
    h.check_db(db);h.verify_snapshot(snapshot,manifest);source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(census(native)==before and pin(physical(binary))==bp,"changed actual native source/binary")
    raw=physical(page);expected=expected_rows(raw)
    require(physical(observations)==expected,"different actual private original primitive observations")
    outcome["native_original_executed"]=True
    return page,expected,{"binary":bp,"observations":pin(expected),"selected_original_file_count":len(manifest),
        "selected_original_manifest":pin(json.dumps(manifest,sort_keys=True,separators=(",",":")).encode()),
        "source_probe":pin(source),"observer":pin(observer),"read_only_fixture_acquisition":True}

def rust_modes(repo,private,proof,inputs,page,expected,rustc,outcome):
    src=private/"rust-src";src.mkdir();build=private/"rust-build";build.mkdir()
    driver=tracked(repo,FIXTURE+"rust_probe.rs").decode()
    require(driver.count("@METHOD@")==2,"different exact generated primitive direct target sites")
    driver=driver.replace("@METHOD@",SYMBOL);require("@" not in driver,"different exact resolved primitive caller")
    exact={**inputs,"main.rs":driver.encode()};require(set(exact)=={"root.rs","go_memory.rs","main.rs"},"different exact linked primitive module roster")
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact};before=census(src)
    home=private/"rust-home";home.mkdir();tmp=private/"rust-tmp";tmp.mkdir();tools=private/"rust-tools";tools.mkdir()
    tool_rows={}
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        require(chosen,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);raw=physical(target);require(os.access(target,os.X_OK),"different executable Rust tool")
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(raw)}
    require(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust path")
    require(tuple(tool_rows["rustc"]["pin"])==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),"different pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=run(proof,"rustc-version",[rustc,"--version","--verbose"],src,env)
    require(b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version,"different exact Rust toolchain")
    results={};page_pin=pin(physical(page))
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate="original_node_get16_"+mode;binary=build/crate;dep=build/(crate+".d")
        run(proof,"rust-"+mode+"-build",[rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","main.rs"],src,env,timeout=240)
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
        require(len(linked)==len(set(linked))==3 and set(linked)==paths and census(src)==before,"different exact actual three primitive source assets")
        result_path=private/("rust-"+mode+"-private-values")
        require(pin(physical(page))==page_pin,"changed private actual leaf before Rust")
        run(proof,"rust-"+mode+"-primitive",[binary,page,result_path],src,env,timeout=120,expect=(b"",b""))
        require(physical(result_path)==expected and pin(physical(binary))==bp and physical(dep)==dr and census(src)==before and
                pin(physical(page))==page_pin,"different exact original private observations/linked Rust input")
        for name,row in tool_rows.items():
            require((tools/name).resolve(strict=True)==Path(row["path"]) and pin(physical(Path(row["path"])))==row["pin"],"different selected Rust tool")
        require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present after Rust run")
        outcome["rust_modes_executed"].append(mode)
        results[mode]={"observations":pin(expected),"binary":bp,"dependency":pin(dr),"linked_source_prerequisites":3}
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
    for name in ("repo","original","fifth-repo","lower-repo","writer","source-proof","work","rustc","go-tool"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.fifth_repo,a.lower_repo,a.writer,a.source_proof,a.rustc,a.go_tool):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical runtime input")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different exclusive primitive work")
    work.mkdir();private=work/"private";private.mkdir();proof=work/"proof";proof.mkdir();private_proof=private/"operation-receipts";private_proof.mkdir()
    outcome={"status":"failed","native_original_attempted":False,"native_original_executed":False,"rust_modes_executed":[],
        "historical_writer_search_compiler_replayed":False,"panic_identity_authority":False,"general_application_authority":False}
    stage="helper-custody"
    try:
        h,helper_pins=helpers(a.repo,a.fifth_repo,a.lower_repo,a.original)
        stage="retained-source";assets,root_pin=checked_source(h,a.repo,a.original,a.source_proof)
        stage="readonly-fixture";db=private/"db";h.restore_db(a.writer,db,private_proof)
        stage="native";page,expected,native=fresh_native(h,a.repo,a.fifth_repo,a.original,private,private_proof,db,a.go_tool,outcome)
        stage="rust";rust,linked=rust_modes(a.repo,private,private_proof,assets,page,expected,a.rustc,outcome)
        stage="final-custody"
        h.check_db(db);source_pin(a.original,ORIGINAL,ORIGINAL_TREE);source_pin(a.fifth_repo,FIFTH,FIFTH_TREE);source_pin(a.lower_repo,LOWER,LOWER_TREE)
        require(pin(physical(a.source_proof))==SOURCE_ZIP and pin(physical(a.writer))==h.WRITER and outcome["rust_modes_executed"]==["debug","release"] and
             len(expected)==ROWS*21,"different exact final retained evidence")
        for name,raw in assets.items():write(proof/name,raw)
        jsonfile(proof/"source-custody.json",{"original_commit":ORIGINAL,"original_tree":ORIGINAL_TREE,"retained_source_artifact":SOURCE_ZIP,
            "helper_snapshots":helper_pins,"root":root_pin,"linked_sources":linked})
        outcome.update({"status":"PASS","legal_actual_leaf_offsets":4095,"additional_legal_subviews":4,"bounded_invalid_offsets":12,
            "native_rust_observations":pin(expected),"source_root":root_pin,"actual_page_sha256":PAGE_SHA,"native":native,"rust":rust,
            "independent_raw_le_oracle":True,"exact_private_offset_and_descriptor_ordinals":True,"descriptor_and_backing_unchanged":True,"invalid_catch_only":True,"no_raw_page_or_observation_export":True})
    except Exception as error:
        outcome["failure_stage"]=stage;outcome["failure_type"]=type(error).__name__
        message=str(error).encode(errors="replace");outcome["failure_message_pin"]=pin(message)
        if isinstance(error,ProbeError) and len(message)<=240 and all(32<=b<127 for b in message):outcome["failure_reason"]=message.decode()
        raise ProbeError("actual private primitive qualification failed at "+stage) from None
    finally:
        cleanup(private)
        outcome["private_work_removed"]=True
        jsonfile(proof/"RESULT.json",outcome)
        print("RG_ORIGINAL_NODE_GET16_PARITY "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
