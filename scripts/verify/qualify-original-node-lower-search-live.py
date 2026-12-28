#!/usr/bin/env python3
"""First fresh actual original lower leaf binary search using generated metadata.
Already qualified exact lower and metadata source only, explicit selected
caller-owned final block/search primitives, native actual database first.
No original writer, old compiler or native workload replay.
"""
import argparse,hashlib,importlib.util,io,json,os,re,shutil,stat,zipfile
from pathlib import Path,PurePosixPath
ROOT_NAME="original-node-lower-search-live"
MODULE="treedb.dev/lower-search-selected-witness"
FIXTURE="testdata/typed_ir/treedb_original_node_lower_search_live/"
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
LOWER_HELPER="2d01c4a6bbbe792b35cc0704eaaa160858fb7bf6"
LOWER_HEAD="cf61170f62c36058b206649939fce7bc5951bd0b"
LOWER_TREE="f96ec83b51fe1c524eaec5e622a5e77cb06534d7"
COMPARE_HEAD="6a7ca30d844c16b0f26f26939c876f06e2eb4821"
COMPARE_TREE="e802dae44a0fee9ed417913bcc33562a07fb6316"
COMPARE_HELPER="fd1d8df346b8254eb3871f31b7aea838ef96cdf7"
compare_repo=Path(os.environ["RG_LOWER_COMPARE_HELPERS"]).resolve(strict=True)
METADATA_RUNTIME_ARTIFACT=(85907,"28933f9e40f5224105fbfd12beaeb6e2ec8844021552bbe47b24a334b306a69a")
METADATA_SOURCE_ARTIFACT=(297801,"e04cbdcf22ef2a7d37ced31a4e783633d8d583c05d8b3c32753da4fd9a6153f5")
METADATA_RESULT="e6c8d962ba999aa988a2a66e145a6256daec6414c4fd88eaafca6e0879846c37"
METADATA_DIAG="0da89eb6a2d02281b1b8d27829c1a9f3cf829a8178a2ebffbd5b49bd2485ac0b"
METADATA_OBS=(1794,"63670ca7c06d11fe3b70048b23cba30fd32e2b259e0547efc8f7aa3386f7dc39")
LOWER_SOURCE_PINS={"rust_sha256":"3dac51c53128a5604ab63ac6b9a2fd8432834cf3b137aa53187ca81eaf0e67f9",
 "rust_types_sha256":"0c8f326754568eff741a602bd0741645a597afa5799da2df7c86758edefb9ba9",
 "cut_trait_sha256":"3f229cf1f5dfa2a0aa128b077dfaedf0e4214369a99ce7cfce92e26a2e3ec0d5"}
META_SOURCE_PINS={"rust_sha256":"ba2c5205724691bdd8d736c54446aaa81db6f19dafaa5fe17bec47b39f9780cd",
 "rust_types_sha256":"cf1fdf336f6efc351571e1629dddbffbd11ad5a6ab0a6c1a2d16332d415f30c4",
 "cut_trait_sha256":"b519f9b5e6b8a067c4795e79bcbe9d40c30000fd9f1d918e91230a7888187e0b"}
RUNTIME_PINS={"go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
 "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"}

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
    observer_paths={"treedb.dev/internal/node":"internal/node/zz_rusty_gopher_lower_search_witness.go","treedb.dev/internal/tree":"internal/tree/zz_rusty_gopher_next_witness.go"}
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
    binary=work/"native-lower-search"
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

def build_and_run(repo,original,minlz,work,db,proof,generated,native_stderr):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    crate=work/"rust-live";crate.mkdir();src=crate/"src";src.mkdir()
    exact={}
    for path,want in fifth.ASSETS.items():exact[Path(path).name]=tracked(fifth_repo,path,want)
    exact["go_native_local_inventory.rs"]+=exact.pop("go_native_local_inventory_read.rs")
    extension=tracked(fifth_repo,fifth.PREVIOUS_FIXTURE+"reader_next_storage.rs","903eb7bb6dac04ca1066129b2f1a9abdc946c600")
    original_reader=exact["reader.rs"]
    start=b"let checked=select_checked(&index,&owner,opts.require_latest).map_err(ReaderError::Root)?;\n"
    marker=b"    fn load_leaf(&self,i:usize)->R<Vec<Row>>{"
    guard=b'\n        if checked.selected.user!=9 || crate::root_read::u16at(crate::root_read::page(&index,checked.selected.user).map_err(ReaderError::Layout)?,12)!=0x9083 {\n            return Err(ReaderError::Unsupported("private Next witness requires actual selected root9 compact internal page"));\n        }\n'
    require(original_reader.count(start)==1 and original_reader.count(marker)==1 and
        extension.startswith(b"    // Private checked storage input.") and b"fn next_witness_first_leaf" in extension and
        b"next_witness_first_leaf" not in original_reader,"different exact bounded hand storage input extension")
    reader=original_reader.replace(start,start[:-1]+guard,1).replace(marker,extension+marker,1)
    require(reader.replace(start[:-1]+guard,start,1).replace(extension+marker,marker,1)==original_reader,
        "different exact hand storage input guard/extension inverse")
    exact["reader.rs"]=reader
    require(not set(exact)&set(generated),"unexpected generated/hand asset filename collision")
    exact.update(generated)
    main=b'#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\n'
    for filename in sorted(exact):main+=("mod "+Path(filename).stem+";\n").encode()
    main+=b'fn main(){let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);let reader=reader::Reader::open(std::path::Path::new(&args[1]),reader::OpenOptions::default()).expect("checked root");lower_adapter::run(&reader);}\n'
    exact["main.rs"]=main
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact}
    require(len(paths)==16 and all(p.resolve(strict=True)==p and p.is_file() for p in paths),"different exact actual lower-composition linked source roster")
    manifest=('[package]\nname = "'+ROOT_NAME+'"\nversion = "0.1.0"\nedition = "2021"\n'
              '[dependencies]\nminlz = { package = "minio-minlz", path = '+shared.toml_string(str(copied/"crates/minlz"))+' }\n'
              'zstd = { version = "=0.13.3", default-features = false }\nsha2 = "=0.10.9"\nserde_json = "=1.0.145"\n').encode()
    write(crate/"Cargo.toml",manifest);write(proof/"actual-Cargo.toml",manifest)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    cargo,env,target,vendor,registry,active,licenses,lock=shared.prepare_rust_build(crate,copied,work,proof,ROOT_NAME)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    require(shutil.which("go",path=env["PATH"]) is None,"Go must not be available in actual Rust build PATH")
    before=census(crate);vendor_before=census(vendor)
    jsonfile(proof/"rust-source-dependency-custody.json",{"source":before,"lock":pin(lock),"vendor":vendor_before,
        "registry":registry,"active_registry":sorted(active),"licenses":licenses,"minlz_tree":deps.MINLZ_TREE})
    write(proof/"fresh-Cargo.lock",lock)
    results={}
    for mode,flag in (("debug",[]),("release",["--release"])):
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        raw=run(proof,"rust-"+mode+"-build",[cargo,"build","--bin",ROOT_NAME,"--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,env,timeout=600)
        messages=[json.loads(x) for x in raw.splitlines()]
        linked=deps.minlz_dep_info(messages,crate,copied,target,mode,minlz_rows,proof,parser)
        bins=[x for x in messages if x.get("reason")=="compiler-artifact" and x.get("executable") and x.get("target",{}).get("kind")==["bin"] and x.get("manifest_path")==str(crate/"Cargo.toml")]
        require(len(bins)==1,"different actual fresh lower-composition root executable")
        binary=Path(bins[0]["executable"]);require(binary==target/mode/ROOT_NAME and os.access(binary,os.X_OK),"different actual exact selected root binary")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        all_linked=parser.bound_dependency_sources(dep,dependency,binary,crate)
        require(paths=={path for path in all_linked if path.is_relative_to(src)},"different exact linked generated/hand/runtime roster")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual linked Rust source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        source_pin(fifth_repo,FIFTH_COMMIT,FIFTH_TREE)
        run(proof,"rust-"+mode+"-lower-search",[binary,db],crate,env,timeout=60,expect=(b"",native_stderr))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        source_pin(fifth_repo,FIFTH_COMMIT,FIFTH_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked lower-composition source/dependency/binary custody")
        results[mode]={"binary":bp,"dep_info":pin(dep),"source_prerequisites":len(paths),"minlz_prerequisites":len(linked["prerequisites"])}
        print("ACTUAL "+mode+" ORIGINAL LOWER SEARCH COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return results

def read_zip(path,expected,*,max_members=256,limit=32<<20):
    require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size==expected[0],"different exact retained archive extent")
    with path.open("rb") as f:raw=f.read(expected[0]+1)
    require(tuple(pin(raw))==expected,"different exact immutable retained archive bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(0<len(rows)<=max_members and len({r.filename for r in rows})==len(rows) and
             all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and
                 0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and ".." not in PurePosixPath(r.filename).parts and
                 r.filename==PurePosixPath(r.filename).as_posix() for r in rows) and sum(r.file_size for r in rows)<=limit,
                 "different bounded exact retained regular archive members")
        out={r.filename:z.read(r) for r in rows}
        require(all(len(out[r.filename])==r.file_size for r in rows),"different exact retained member extents")
    return out
def retained_fragment(diag,expected,root):
    ir=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    f=ir["fragment"]
    require(ir["root"]==root and ir["status"]=="local_ir_checked" and not ir["startup_expanded"] and not ir["emission_authority"] and
        not ir["provider_authority"] and f["root"]==root and f["status"]=="fragment_rendered" and f["full_root_control"] and
        f["error_nilness_only"] and not f["full_go_layout"] and not f["cut_implementation_authority"] and not f["application_authority"],
        "different actual retained private generated fragment scope")
    for k,d in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        require(f[d]==expected[d] and sha(f[k].encode())==expected[d],"different exact retained generated source "+k)
    require({x["path"]:x["sha256"] for x in f["runtime_assets"]}==RUNTIME_PINS and len(f["runtime_assets"])==len(RUNTIME_PINS),
        "different exact shared lower/metadata runtime asset receipt")
    return ir,f
def lower_receipt(repo,original,archive_path):
    module=exact_module(repo/"scripts/verify/qualify-prior-lower-source-branches.py","actual_prior_lower_branch_helper",LOWER_HELPER)
    data=module.read_archive(archive_path)
    require(sha(data["RESULT.json"])==module.RESULT_SHA and sha(data["diagnostics.json"])==module.DIAG_SHA,"different exact actual lower report")
    result=json.loads(data["RESULT.json"]);command=result["compiler"]
    require(result["outcome"]=="original_node_prefix_search_loop_private_root_fragment_rendered" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and command["status"]==2 and
        all(command[k+"_sha256"]==sha(data["translate."+k]) and command[k+"_bytes"]==len(data["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(data["translate.stderr"])==result["first_reject"],"different exact actual lower source-only boundary and raw streams")
    source=tracked(original,"internal/node/leaf.go","913593ff4c8dfe486f62f51879f3d9b9e090bce6")
    require(tuple(pin(source))==module.SOURCE and result["selection"]["local_source_pins"]["internal/node/leaf.go"]==sha(source),"different exact original lower source")
    ir,fragment=retained_fragment(json.loads(data["diagnostics.json"]),LOWER_SOURCE_PINS,module.ROOT)
    branches,writes=module.prove(ir,source)
    # The latest generic review distinguished source control writes
    # before condition samples and post-If stores. The actual original
    # root has neither ambiguous shape: every body update belongs
    # directly to one exact source arm entry, and every control-store
    # block is disjoint from all verified condition sampling blocks.
    # Rejoin that fact from the actual retained fields before native.
    source_branches,source_writes=module.expected_source(source)
    require(len(source_branches)==len(branches)==5,"different actual original complete branch roster")
    def verify_original_roles(rows,updates):
        conditions={ir["loop_control"]["header"]}
        for branch in rows:
            conditions.add(branch["block"])
            for short in branch["short_circuit"]:
                conditions.update(short[k] for k in ("branch","skip","rhs","merge"))
        require(not conditions.intersection(r["block"] for r in updates),
            "actual original has an unqualified same-block condition/control-store overlap")
        for update in updates:
            extent=tuple(update["store"]);matches=[]
            if extent[1]<=ir["loop_control"]["span"]["go_start"]:
                require(update["block"]==ir["loop_control"]["entry"],"different actual original initial store path")
                continue
            for source_branch,branch in zip(source_branches,rows):
                for label in ("then","else"):
                    window=source_branch[label]
                    if window is not None and window[0]<=extent[0]<extent[1]<=window[1]:
                        matches.append(branch["true" if label=="then" else "false"])
            require(len(matches)==1 and update["block"]==matches[0],
                "different actual original direct source arm store path")
        return {"condition_blocks":sorted(conditions),"control_store_blocks":sorted({r["block"] for r in updates}),
                "actual_direct_arm_or_entry":True,"no_actual_same_block_condition_store_overlap":True}
    original_roles=verify_original_roles(branches,writes)
    # Independent copied role controls use the same actual validator.
    copied=[dict(r) for r in writes];copied[-1]["block"]=branches[-1]["block"]
    try:verify_original_roles(branches,copied)
    except ValueError as e:require("condition/control-store overlap" in str(e),"copied condition overlap refused at a different boundary")
    else:raise ValueError("copied condition overlap retained authority")
    copied=[dict(r) for r in writes];copied[-1]["block"]=branches[0]["true"]
    try:verify_original_roles(branches,copied)
    except ValueError as e:require("direct source arm store path" in str(e),"copied wrong arm refused at a different boundary")
    else:raise ValueError("copied wrong arm retained authority")
    require(len(branches)==5 and len(writes)==5 and sum(len(r["short_circuit"]) for r in branches)==2 and
         fragment["rust_symbol"]=="s_1_g_searchLeafColumnarPrefixV2","different actual lower branch/update/body witness")
    return fragment,{"branches":branches,"ordered_updates":writes,"archive":module.ARCHIVE,"original_source_control_roles":original_roles,"copied_original_role_controls_refused":2}
def metadata_receipt(source_path,runtime_path):
    source=read_zip(source_path,METADATA_SOURCE_ARTIFACT,max_members=4,limit=16<<20)
    require(set(source)=={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"} and sha(source["RESULT.json"])==METADATA_RESULT and
        sha(source["diagnostics.json"])==METADATA_DIAG,"different exact independently qualified metadata source artifact")
    old_result=json.loads(source["RESULT.json"]);command=old_result["compiler"]
    require(old_result["outcome"]=="probe_integrity_or_operation_failure" and old_result["first_reason"]=="different exact original Node projected record roster" and
        old_result["native_original_executed"] is False and old_result["rust_application_built_or_executed"] is False and command["status"]==2 and
        all(command[k+"_sha256"]==sha(source["translate."+k]) and command[k+"_bytes"]==len(source["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(source["translate.stderr"])==old_result["first_reject"],"different measured historic metadata source boundary")
    _,fragment=retained_fragment(json.loads(source["diagnostics.json"]),META_SOURCE_PINS,"go.method/v1:treedb.dev/internal/node#Node.leafColumnarPrefixV2EnsureMeta")
    runtime=read_zip(runtime_path,METADATA_RUNTIME_ARTIFACT)
    required={"rust-src/main.rs","rust-src/go_memory.rs","rust-src/go_callable.rs","rust-src/go_memory_types.rs","rust-src/go_root_cut_abi.rs","rust-src/root.rs"}
    require({k for k in runtime if k.endswith(".rs")}==required,"different exact prior compiled metadata source member roster")
    result=json.loads(runtime["proof/RESULT.json"])
    require(result["outcome"]=="original_node_meta_cache_native_debug_release_exact" and result["observations"]==12 and
        result["native_original_executed"] is True and result["rust_modes_executed"]==["debug","release"] and
        tuple(result["native_observations"])==METADATA_OBS and result["same_live_generated_receiver"] and
        result["retained_generated_source_qualified"] and not result["whole_application_layout_error_identity_authority"] and
        result["hand_explicit_cuts"]==["Count","leafEntryRevisions","getUint16At","ErrCorruptedNode nilness"],"different actual prior qualified metadata runtime witness")
    for label in ("native-original","rust-debug-meta_cache","rust-release-meta_cache"):
        require(runtime["proof/"+label+".stdout"]==b"" and tuple(pin(runtime["proof/"+label+".stderr"]))==METADATA_OBS,
            "different exact prior actual metadata native/Go-free Rust observations")
    require(all(result["rust"][mode]["source_prerequisites"]==6 and result["rust"][mode]["stderr_sha256"]==METADATA_OBS[1] for mode in ("debug","release")),
        "different prior actual metadata linked source roster")
    for file,key in (("root.rs","rust_fragment"),("go_memory_types.rs","rust_types"),("go_root_cut_abi.rs","cut_trait_rust")):
        require(runtime["rust-src/"+file]==fragment[key].encode(),"different prior actual compiled metadata source identity "+file)
    shared_sources={name:runtime["rust-src/"+name] for name in RUNTIME_PINS}
    require(all(sha(raw)==RUNTIME_PINS[name] for name,raw in shared_sources.items()),"different exact actual metadata shared runtime bytes")
    return fragment,shared_sources,result
def compare_receipt(original,archive_path):
    # The distinct actual original compareLeafKey source route refused
    # before local IR. It stays an explicitly caller-owned comparison
    # for this selected raw byte corridor, not a generated body.
    source_pin(compare_repo,COMPARE_HEAD,COMPARE_TREE)
    module=exact_module(compare_repo/"scripts/verify/measure-prior-leaf-compare-selection.py","exact_actual_leaf_compare_source_boundary",COMPARE_HELPER)
    source=tracked(original,"internal/node/leaf.go","913593ff4c8dfe486f62f51879f3d9b9e090bce6")
    require(tuple(pin(source))==module.SOURCE,"different exact actual original comparator source")
    data=module.archive(archive_path)
    require(sha(data["RESULT.json"])==module.RESULT_SHA and sha(data["diagnostics.json"])==module.DIAG_SHA,"different exact actual comparator source report")
    result=json.loads(data["RESULT.json"]);typed=json.loads(data["diagnostics.json"]);command=result["compiler"]
    require(result["outcome"]=="probe_integrity_or_operation_failure" and result["first_reason"]=="different checked canonical endian selection source" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and command["status"]==2 and
        all(command[k+"_sha256"]==sha(data["translate."+k]) and command[k+"_bytes"]==len(data["translate."+k]) for k in ("stdout","stderr")) and
        json.loads(data["translate.stderr"])==result["first_reject"]==typed["normal_failure"] and typed["graph_state"]=="not_built",
        "different exact measured original comparator source stop")
    focus=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    root=result["checked_source"]["root"]
    require(root["id"]==module.ROOT and root==focus["bodies"][0] and result["selection"]["local_source_pins"][module.FILE]==sha(source),
        "different exact original comparator declaration/source custody")
    sites=module.measure_sites(focus,source);local=module.measure_local(focus,root)
    require({(x["method"],tuple(x["selection"])) for x in sites}=={("Uint64",(6,)),("Uint32",(3,))} and
        all(x["receiver"]=="encoding/binary.bigEndian" and not x["indirect"] for x in sites) and
        local=={"status":"refused","failure":"focused scalar stock source: unproved scalar source operation, descriptor write or guarded stock call",
                "fragment_status":"blocked_by_local_ir","fragment_failure":None},
        "different actual retained original comparator local refusal")
    return {"actual_source_sites":19,"actual_endian_selection":sites,"actual_local_boundary":local,
         "hand_selected_lexical_cut":True,"generated_comparator":False,"archive":module.ARCHIVE}
ROOT_ERROR_ENUM=b"#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n"
REEXPORT=b"pub use crate::go_root_cut_abi::RootCutError;\n"
def materialize(repo,lower,meta,shared_sources,proof):
    # Complete nominal Node/leaf/internal records are independently
    # present in each actual source receipt. Rejoin every field row
    # and all TypeSpec coordinates, not just the cache prefix.
    def records(fragment):
        by={r["go_type"]:r for r in fragment["records"]}
        require(len(by)==len(fragment["records"])==3 and set(by)=={"treedb.dev/internal/node."+name for name in
            ("Node","leafEntryLayout","internalBaseDeltaMeta")},"different complete actual nominal Node ABI roster")
        return by
    lr,mr=records(lower),records(meta)
    for name,lo in lr.items():
        mo=mr[name]
        if name.endswith(".Node"):
            require((mo["type_id"],mo["rust_name"],lo["type_id"],lo["rust_name"],len(lo["fields"]))==(5,"Record_5",9,"Record_9",23),
                "different complete actual Node record relocation IDs")
            for k in ("go_type","go_file","go_sha256","go_start","go_end","declaration_sha256","disposition","fields"):
                require(mo[k]==lo[k],"different complete checked Node source/field ABI join "+k)
        else:require(lo==mo,"different exact unchanged nested checked original record "+name)
    lower_types=lower["rust_types"].encode();meta_types=meta["rust_types"].encode()
    require(b"Record_9" not in meta_types and b"Record_5" not in lower_types and
        meta_types.replace(b"Record_5",b"Record_9")==lower_types and lower_types.replace(b"Record_9",b"Record_5")==meta_types,
        "different exact complete Node type module relocation inverse")
    def move(raw):
        require(b"Record_5" in raw and b"Record_9" not in raw and b"crate::metadata_cut_abi" not in raw,
            "different exact old metadata namespace and type alias")
        new=raw.replace(b"Record_5",b"Record_9").replace(b"crate::go_root_cut_abi",b"crate::metadata_cut_abi")
        require(new.replace(b"Record_9",b"Record_5").replace(b"crate::metadata_cut_abi",b"crate::go_root_cut_abi")==raw,
            "different exact private metadata namespace inverse")
        return new
    root=lower["rust_fragment"].encode();trait=lower["cut_trait_rust"].encode()
    meta_root=move(meta["rust_fragment"].encode());mt=move(meta["cut_trait_rust"].encode())
    require(trait.count(ROOT_ERROR_ENUM)==mt.count(ROOT_ERROR_ENUM)==1 and REEXPORT not in mt,
        "different canonical private shared nilness-only error enum")
    mt_shared=mt.replace(ROOT_ERROR_ENUM,REEXPORT,1)
    require(mt_shared.replace(REEXPORT,ROOT_ERROR_ENUM,1)==mt,"different exact shared nilness carrier inverse")
    cuts={x["declaration"]["function"]:x["rust_name"] for x in meta["cuts"]}
    require(set(cuts)=={"Count","leafEntryRevisions","getUint16At"} and len(meta["error_read_cuts"])==1,
        "different actual retained metadata provider roster")
    require({x["declaration"]["function"]:x["rust_name"] for x in lower["cuts"]}==
        {"leafColumnarPrefixV2EnsureMeta":"cut_8","Count":"cut_11","searchLeafColumnarPrefixV2BlockWithMeta":"cut_19","getUint16At":"cut_28","compareLeafKey":"cut_34"} and
        [x["rust_name"] for x in lower["error_read_cuts"]]==["read_error_16"],"different actual retained lower provider roster")
    template=tracked(repo,FIXTURE+"rust_lower_adapter.template.rs")
    # This placeholder is specified only after the distinct actual
    # original compareLeafKey source boundary is measured and scoped.
    comparator=b"match left.to_vec().cmp(&right.to_vec()){std::cmp::Ordering::Less=>-1,std::cmp::Ordering::Equal=>0,std::cmp::Ordering::Greater=>1}"
    replacements={b"@META_COUNT@":cuts["Count"].encode(),b"@META_REVISIONS@":cuts["leafEntryRevisions"].encode(),
        b"@META_GET16@":cuts["getUint16At"].encode(),b"@META_ERROR@":meta["error_read_cuts"][0]["rust_name"].encode(),
        b"@META_ROOT@":meta["rust_symbol"].encode(),b"@COMPARE_BODY@":comparator}
    adapter=template
    for before,after in replacements.items():
        require(adapter.count(before)==1,"different unique actual adapter placeholder")
        adapter=adapter.replace(before,after,1)
    require(not re.search(rb"@[A-Z_]+@",adapter),"unresolved actual selected adapter scope")
    generated=dict(shared_sources,**{"go_memory_types.rs":lower_types,"go_root_cut_abi.rs":trait,"root.rs":root,
        "metadata_root.rs":meta_root,"metadata_cut_abi.rs":mt_shared,"lower_adapter.rs":adapter})
    jsonfile(proof/"generated-lower-metadata-custody.json",{"sources":{k:pin(v) for k,v in generated.items()},
        "same_live_complete_nominal_record":True,"node_type_alias":[5,9],"nested_record_identity":True,
        "metadata_module_inverse":True,"nilness_carrier_shared":True,"general_go_layout":False})
    return generated
def verify_native(stdout,stderr):
    require(stdout==b"" and stderr.count(b"\n")==16,"different actual original lower native row count")
    rows=stderr.decode().splitlines()
    require(rows[0].startswith("ref=1/0/") and rows[1].startswith("page count=160 flags=f044 data=false/"),"different actual selected native physical leaf")
    labels=["nil","empty","before","first","pre-restart","restart","interior","binary-miss","restart-2","near-end","last","after","other-prefix","high-byte"]
    require([r.split(" ",1)[0] for r in rows[2:]]==labels and all(r.endswith(" unchanged=true") for r in rows[2:]),
        "different actual original direct lower observations")
    return stderr
def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","minlz","writer","work","go-tool","lower-archive","metadata-source-archive","metadata-runtime-archive","compare-archive"):
        ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args()
    for path in (a.repo,a.original,a.minlz,fifth_repo):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different exact source directory")
    for path in (a.writer,a.go_tool,a.lower_archive,a.metadata_source_archive,a.metadata_runtime_archive,a.compare_archive):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different actual selected physical file")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir();db=work/"db"
    outcome={"status":"failed","native_original_attempted":False,"native_original_executed":False}
    try:
        source_pin(fifth_repo,FIFTH_COMMIT,FIFTH_TREE);source_pin(a.original,old.ORIGINAL,old.ORIGINAL_TREE)
        lower,join=lower_receipt(a.repo,a.original,a.lower_archive)
        meta,shared_sources,prior_meta=metadata_receipt(a.metadata_source_archive,a.metadata_runtime_archive)
        compare_boundary=compare_receipt(a.original,a.compare_archive)
        jsonfile(proof/"retained-leaf-comparator-source-boundary.json",compare_boundary)
        generated=materialize(a.repo,lower,meta,shared_sources,proof)
        jsonfile(proof/"retained-lower-source-branch-custody.json",join)
        old.restore_db(a.writer,db,proof)
        native_pin=fresh_native(a.repo,a.original,work,db,proof,a.go_tool,outcome)
        expected=verify_native(physical(proof/"native-original.stdout"),physical(proof/"native-original.stderr"))
        print("ACTUAL NATIVE ORIGINAL LOWER SEARCH:\n"+expected.decode(),end="",flush=True)
        rust=build_and_run(a.repo,a.original,a.minlz,work,db,proof,generated,expected)
        for mode in ("debug","release"):
            print("ACTUAL "+mode+" ORIGINAL LOWER SEARCH:\n"+physical(proof/("rust-"+mode+"-lower-search.stderr")).decode(),end="",flush=True)
        source_pin(compare_repo,COMPARE_HEAD,COMPARE_TREE)
        outcome.update({"status":"PASS","native_binary":native_pin,"native_observations":pin(expected),"observations":14,
            "rust":rust,"actual_generated_methods":["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta"],
            "explicit_hand_storage_initialization":True,"explicit_hand_final_selected_block":True,
            "independent_actual_physical_sorted_key_oracle":True,"generated_selected_interval_checked":True,
            "same_live_complete_Node":True,"error_read_unentered":True,"no_full_go_layout_or_error_identity":True,
            "historical_compiler_native_writer_replayed":False,"actual_compareLeafKey_boundary":"selected explicit handwritten lexical comparator; actual original local source refused"})
    finally:
        jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_SEARCH_LIVE "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
