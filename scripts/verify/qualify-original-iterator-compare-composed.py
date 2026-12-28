#!/usr/bin/env python3
"""Fresh bounded original iterator restart with six actual generated methods.
Native original selected fixture runs first. Rust initializes independently
from the exact original leaf bytes, executes retained generated bodies and the
explicit selected SearchLeaf storage cut, and compares the complete observation
streams. No historical translator/native/Go writer or application replay.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re

FIXTURE="testdata/typed_ir/treedb_original_iterator_compare_composed/"
ROOT_NAME="original-iterator-compare-composed"
FIFTH_SCRIPT="qualify-original-iterator-ensure-scratch-composed.py"
FIFTH_SCRIPT_BLOB="46c1f6f82ae383a5cc2dd41754ab97584d5fcb82"
COMPARE_SCRIPT="qualify-original-compare-scalar-stock-live.py"
COMPARE_SCRIPT_BLOB="0d76f721c6aa5d0b5da56caf4bb8a683d26942f1"

def exact_module(repo,key,file,expected):
    path=repo/"scripts/verify"/file
    raw=path.read_bytes()
    if path.is_symlink() or path.resolve(strict=True)!=path or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=expected:
        raise ValueError("different exact selected definition-only helper "+file)
    spec=importlib.util.spec_from_file_location(key,path)
    if spec is None or spec.loader is None:raise ValueError("different exact selected helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    if path.read_bytes()!=raw:raise ValueError("changed exact selected helper")
    return module

fifth_repo=Path(os.environ["RG_EXACT_SIXTH_FIFTH_HELPERS"]).resolve(strict=True)
compare_repo=Path(os.environ["RG_EXACT_SIXTH_COMPARE_HELPERS"]).resolve(strict=True)
os.environ["RG_EXACT_COMPARE_SOURCE_HELPERS"]=str(fifth_repo)
fifth=exact_module(fifth_repo,"sixth_fifth_helpers",FIFTH_SCRIPT,FIFTH_SCRIPT_BLOB)
compare=exact_module(compare_repo,"sixth_comparator_helpers",COMPARE_SCRIPT,COMPARE_SCRIPT_BLOB)
shared,native,deps,parser,old=fifth.shared,fifth.native,fifth.deps,fifth.parser,fifth.old
require,sha,pin,physical,write,jsonfile,source_pin,tracked,census,run=(
    getattr(shared,n) for n in ("require","sha","pin","physical","write","jsonfile","source_pin","tracked","census","run"))

DURABLE_COMMIT="b59b8506c8259fcb0efba987f59bc0a6890129d5"
DURABLE_TREE="6908b4db6d4a6485d02b394aa0c036e0fe1949c4"
FIFTH_COMMIT="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
FIFTH_TREE="6327f05b42f24346b4259d484b9b0639a1324cf3"
DURABLE_SOURCE="evidence/treedb-iterator-fifth-movement/"
DURABLE_BLOBS={
    "advance_generated.rs":"b9e01fb2654eb6b48fb61d542da2a5292728bee3",
    "ensure_generated.rs":"0f19bd3ef54cad6b27ee63577ba33861b469163d",
    "get16_generated.rs":"42f63302fd9b0d3d08502607de257c5c56560962",
    "go_advance_cut_abi.rs":"05aec733910ff6e17a84116ec30700b803d570be",
    "go_advance_types.rs":"2e0d08f41126a3b4ca46cd1a8f6a9f5b0ed60a0e",
    "go_ensure_types.rs":"77f8239e1413078f67015ea33d7461acf90e5cc0",
    "go_memory_types.rs":"729663dc57aa18450b782996cd3a1879b88ddf2d",
    "go_root_cut_abi.rs":"daced036c0692c969f18ba13e4386b3a3c467111",
    "go_setkey_types.rs":"b11d7f015b6e7142aec63085cee6e9004f0a5635",
    "next_adapter.rs":"599a0750cc1d3ab7c0179a8c2db2a6d88a052657",
    "root.rs":"65fc36f8a06ab932234bb943d5d518faacfce519",
    "setkey_generated.rs":"933e0986daedf056a774e22533bea3fb6162821a",
}
def retained_durable_movement(durable,fifth,proof):
    source_pin(durable,DURABLE_COMMIT,DURABLE_TREE);source_pin(fifth,FIFTH_COMMIT,FIFTH_TREE)
    manifest_raw=tracked(durable,DURABLE_SOURCE+"manifest.json","24f36fb9ce68f35f85e3bdb4801b99bcae5470d7")
    manifest=json.loads(manifest_raw)
    require(manifest["schema"]=="rg-durable-public-generated-iterator-movement-source/v1" and
        manifest["qualified_witness_head"]==FIFTH_COMMIT and manifest["original_commit"]==old.ORIGINAL and manifest["original_tree"]==old.ORIGINAL_TREE and
        manifest["compiler_native_rust_executed"] is False and manifest["hand_initialization_storage"] is True and
        manifest["entered_hand_movement_cut"] is False and manifest["full_layout_or_traversal_authority"] is False,
        "different exact independently qualified durable five-movement source scope")
    pins=manifest["linked_public_source"]
    require(set(pins)==set(DURABLE_BLOBS),"different complete durable linked source roster")
    files={}
    for name,blob_sha in DURABLE_BLOBS.items():
        raw=tracked(durable,DURABLE_SOURCE+name,blob_sha)
        require(list(pin(raw))==pins[name],"different exact qualified linked public source "+name)
        files[name]=raw
    supplement=tracked(durable,"evidence/treedb-iterator-fifth-movement-provenance.json")
    require(sha(supplement)=="906c69b271cfb87ef3235357535895d9c58fe81cfe6b35262dfd1beb6af19f64","different actual separately qualified relocation supplement")
    require(manifest["qualified_source_artifact"]=={"bytes":872483,"id":18004185590,"sha256":"9c3604af2808cb9bcd44cfdb85945b374182ffe386db3f5e4bcc4cc7a3ed3159"},
        "different actual retained fifth provenance")
    runtime_paths={"go_memory.rs":"internal/compiler/runtime/go_memory.rs","go_callable.rs":"internal/compiler/runtime/typed_ir_callable.rs"}
    require(set(manifest["ordinary_runtime_asset_pins"])==set(runtime_paths),"different exact prior runtime roster")
    for name,path in runtime_paths.items():
        raw=tracked(fifth,path)
        require(list(pin(raw))==manifest["ordinary_runtime_asset_pins"][name],"different exact prior shared memory/callable runtime")
        files[name]=raw
    write(proof/"retained-fifth-manifest.json",manifest_raw)
    write(proof/"retained-fifth-provenance.json",supplement)
    return files,manifest

COMPARE_HEAD="bac8b41a1c3d4737cc166cf6f9d412701e783c63"
COMPARE_TREE="962406d0f11abdd8617d842fc64b49d9851826ce"
COMPARE_ARTIFACT=(706173,"a8f22e6849180153d89f4106ded78ae74f6c5c7026ed198a8e1aab74c6de3b56")
COMPARE_SOURCE_RESULT="2edcdb04b2adba469886e484c26951a8fec53a83a8ebc17f2f4872a3c4092408"
COMPARE_DIAGNOSTICS="e40f2a6ec626a6f4d5551a8c58b003e811cf273d63daab72825d4fba7ce9a39e"
COMPARE_BODY="f645d1abb435f47035c15be3c236469c2d12d6119813e64c3d538732dd5e13e8"
COMPARE_TYPES="58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d"
COMPARE_ORACLE="f2c3c69514370797776b3487a8e5c9b64237c47f434fefb12c93f8714ac994a0"
def retained_comparator(repo,original,archive,work,proof,shared_sources):
    src="compare-stock-source-proof/"
    live="compare-stock-live-work/"
    req=[src+"RESULT.json",src+"diagnostics.json",live+"proof/RESULT.json",
         live+"proof/source-result.json",live+"proof/source-diagnostics.json"]
    for label in ("native-original","rust-debug-compare","rust-release-compare"):
        req.extend(live+"proof/"+label+ext for ext in (".stdout",".stderr"))
    req.extend(live+"rust-src/"+name for name in ("root.rs","go_memory_types.rs","go_memory.rs","go_callable.rs"))
    retained=fifth.selected_archive(archive,*COMPARE_ARTIFACT,req)
    source_raw=retained[src+"RESULT.json"];diag=retained[src+"diagnostics.json"]
    require(sha(source_raw)==COMPARE_SOURCE_RESULT and sha(diag)==COMPARE_DIAGNOSTICS and
        source_raw==retained[live+"proof/source-result.json"] and diag==retained[live+"proof/source-diagnostics.json"],
        "different exact retained comparator source/physical receipt")
    source_work=work/"compare-retained-source";source_work.mkdir()
    write(source_work/"RESULT.json",source_raw);write(source_work/"diagnostics.json",diag)
    source_proof=proof/"compare-source";source_proof.mkdir()
    inputs,symbol,source=compare.checked_source(source_work,original,repo,source_proof)
    require(symbol=="s_1_g_compareTreeKey" and source["rust_sha256"]==COMPARE_BODY and source["types_sha256"]==COMPARE_TYPES and
        set(inputs)=={"root.rs","go_memory_types.rs","go_memory.rs","go_callable.rs"} and
        all(raw==retained[live+"rust-src/"+name] for name,raw in inputs.items()),
        "different exact actually linked comparator source/runtime")
    run_raw=retained[live+"proof/RESULT.json"];run_receipt=json.loads(run_raw)
    require(run_receipt["status"]=="PASS" and run_receipt["observations"]==14 and run_receipt["generated_source"]==source and
        run_receipt["native_original_replayed"] is False and run_receipt["source_translation_replayed"] is False and
        run_receipt["application_authority"] is False and run_receipt["general_iterator_authority"] is False and
        set(run_receipt["rust"])=={"debug","release"} and run_receipt["native"]["stderr_sha256"]==COMPARE_ORACLE and
        all(row["stderr_sha256"]==COMPARE_ORACLE and row["source_prerequisites"]==5 for row in run_receipt["rust"].values()),
        "different actual previously qualified original comparator parity receipt")
    expected=compare.expected_bytes()
    require(sha(expected)==COMPARE_ORACLE and all(retained[live+"proof/"+label+".stdout"]==b"" and
        retained[live+"proof/"+label+".stderr"]==expected for label in ("native-original","rust-debug-compare","rust-release-compare")),
        "different actual retained comparator native and Rust 14-row bytes")
    require(all(inputs[name]==shared_sources[name] for name in ("go_memory.rs","go_callable.rs")),
        "different exact comparator and fifth generated shared runtime")
    old_body=inputs["root.rs"];old_types=inputs["go_memory_types.rs"]
    name=re.fullmatch(rb"#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct (Record_[0-9]+) \{\n\}\n\n",old_types)
    require(name is not None and set(re.findall(rb"crate::go_memory_types::(Record_[0-9]+)\b",old_body))=={name.group(1)} and
        b"crate::go_compare_types::" not in old_body,
        "different exact private stateless canonical endian type/module references")
    relocated=old_body.replace(b"crate::go_memory_types::",b"crate::go_compare_types::")
    require(relocated!=old_body and relocated.replace(b"crate::go_compare_types::",b"crate::go_memory_types::")==old_body,
        "different exact comparator stateless namespace relocation inverse")
    write(source_proof/"prior-parity-result.json",run_raw)
    jsonfile(source_proof/"relocation.json",{"original_body":pin(old_body),"new_linked_body":pin(relocated),
        "private_stateless_type":name.group(1).decode(),"original_and_linked_type_body":pin(old_types),
        "module_inverse":True,"shared_runtime":{n:pin(inputs[n]) for n in ("go_memory.rs","go_callable.rs")},
        "prior_native_or_translation_executed":False})
    return {"compare_generated.rs":relocated,"go_compare_types.rs":old_types},symbol

def materialize_sixth_adapter(prior_template,prior_adapter,root_trait,new_template,compare_symbol):
    """Derive bounded fixture field spellings only from the unchanged, qualified fifth adapter.
    No transient Record_N compatibility assumption or generated source rewrite.
    """
    pattern=[];seen=set();last=0
    for m in re.finditer(r"@([A-Z][A-Za-z0-9_]*)@",prior_template):
        pattern.append(re.escape(prior_template[last:m.start()]))
        name=m.group(1)
        if name in seen:pattern.append("(?P="+name+")")
        else:
            seen.add(name)
            inner=r"[\s\S]+?" if name in ("CUT_IMPL","ADVANCE_CUT_IMPL") else r"[A-Za-z0-9_]+"
            pattern.append("(?P<"+name+">"+inner+")")
        last=m.end()
    pattern.append(re.escape(prior_template[last:]))
    hit=re.fullmatch("".join(pattern),prior_adapter)
    require(hit is not None and len(seen)==60,"different exact prior generated/hand adapter source pattern")
    values=hit.groupdict()
    def render(template,rows):
        def replace(m):
            name=m.group(1)
            require(name in rows,"different exact checked fixture projection field "+name)
            return rows[name]
        raw=re.sub(r"@([A-Z][A-Za-z0-9_]*)@",replace,template)
        require("@" not in raw,"unresolved selected adapter projection")
        return raw
    require(render(prior_template,values)==prior_adapter,"different exact prior adapter inverse")
    require(values["NODE"]=="Record_19" and values["ROOT"]=="s_1_g_Next" and
        re.fullmatch(r"s_[0-9]+_g_compareTreeKey",compare_symbol) is not None,
        "different prior actual checked selected root and new comparison symbol")
    cuts=values["CUT_IMPL"]
    refuse='{ panic!("unsupported unentered private Next cut") }'
    search='fn cut_13(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_19>, arg_0: crate::go_memory::Slice<u8>) -> (u16, bool, crate::go_root_cut_abi::RootCutError)'
    compare='fn cut_20(arg_0: crate::go_memory::Slice<u8>, arg_1: crate::go_memory::Slice<u8>) -> i64'
    require(root_trait.count(search+";")==1 and root_trait.count(compare+";")==1 and
        cuts.count(search+" "+refuse)==1 and cuts.count(compare+" "+refuse)==1,
        "different exact prior root checked SearchLeaf/compare function ABI")
    selected={
        search+' '+refuse:search+' { search_checked(receiver,arg_0) }',
        compare+' '+refuse:compare+' { count(&COMPARE_CALLS); crate::compare_generated::'+compare_symbol+'(arg_0,arg_1) }',
    }
    for before,after in selected.items():cuts=cuts.replace(before,after,1)
    check=cuts
    for before,after in reversed(list(selected.items())):check=check.replace(after,before,1)
    require(check==values["CUT_IMPL"] and cuts.count(refuse)==1,"different exact scoped cut-adapter body edit inverse")
    values["CUT_IMPL"]=cuts
    next_adapter=render(new_template,values)
    require(values["ADVANCE_CUT_IMPL"] in next_adapter and 'fn search_checked(' in next_adapter and
        'crate::compare_generated::'+compare_symbol+'(arg_0,arg_1)' in next_adapter,
        "different six generated bodies/one selected hand search adapter")
    return next_adapter.encode()

def verify_native_output(stdout,stderr):
    require(stdout==b"" and stderr.endswith(b"\n"),"different actual selected native observation streams")
    lines=stderr.splitlines();require(len(lines)==24,"different actual five-valid-plus-invalid native observation census")
    for step,index in enumerate(range(77,83)):
        begin=step*4
        key=("alpha/%04d"%(index+1 if index<82 else 82)).encode()
        hx=key.hex().encode()
        leaf_index=min(index,81);valid=index<82
        first,leaf,state=lines[begin:begin+3]
        require(first.startswith(b"index "+str(index).encode()+b" key="+hx+b" leafkey="+hx+b" root=9 stack=2/16/"+str(index).encode()+b" ref="),
            "different native independently observed selected stack/key")
        require(leaf.startswith(b"leaf "+str(leaf_index).encode()+b"/160 layout="),"different actual native leaf index/count")
        bound=-1 if step<4 else 82;same=min(step,4)
        require((b"iterator true/" if valid else b"iterator false/")==state[:(14 if valid else 15)] and
            (b" bound="+str(bound).encode()+b"/"+str(same).encode()+b" valueptr=0/0/0") in state,
            "different actual original bounded native transition")
        if valid:
            cap=re.fullmatch(rb"alias true/true/true len=10 caps=([0-9]+)/([0-9]+)/([0-9]+)",lines[begin+3])
            require(cap is not None and all(int(x)>=10 for x in cap.groups()),"different actual numeric three-capacity native observation")
    saved=b"saved"+b"".join(b" "+("alpha/%04d"%i).encode().hex().encode() for i in range(78,83))
    require(lines[-1]==saved,"different actual native owned key copies after invalidation")
    return stderr

def build_and_run(repo,durable,fifth_root,comparison_root,original,minlz,work,db,proof,generated,native_stderr):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    crate=work/"rust-live";crate.mkdir();src=crate/"src";src.mkdir()
    exact={}
    for path,want in fifth.ASSETS.items():exact[Path(path).name]=tracked(fifth_root,path,want)
    exact["go_native_local_inventory.rs"]+=exact.pop("go_native_local_inventory_read.rs")
    extension=tracked(fifth_root,fifth.PREVIOUS_FIXTURE+"reader_next_storage.rs","903eb7bb6dac04ca1066129b2f1a9abdc946c600")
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
    main+=b'fn main(){let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);let reader=reader::Reader::open(std::path::Path::new(&args[1]),reader::OpenOptions::default()).expect("checked root");next_adapter::run(&reader);}\n'
    exact["main.rs"]=main
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact}
    require(len(paths)==24 and all(p.resolve(strict=True)==p and p.is_file() for p in paths),"different exact actual six-body linked source roster")
    manifest=('[package]\nname = "'+ROOT_NAME+'"\nversion = "0.1.0"\nedition = "2021"\n'
              '[dependencies]\nminlz = { package = "minio-minlz", path = '+shared.toml_string(str(copied/"crates/minlz"))+' }\n'
              'zstd = { version = "=0.13.3", default-features = false }\nsha2 = "=0.10.9"\nserde_json = "=1.0.145"\n').encode()
    write(crate/"Cargo.toml",manifest);write(proof/"actual-Cargo.toml",manifest)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    cargo,env,target,vendor,registry,active,licenses,lock=shared.prepare_rust_build(crate,copied,work,proof,ROOT_NAME)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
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
        require(len(bins)==1,"different actual fresh six-body root executable")
        binary=Path(bins[0]["executable"]);require(binary==target/mode/ROOT_NAME and os.access(binary,os.X_OK),"different actual exact selected root binary")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        all_linked=parser.bound_dependency_sources(dep,dependency,binary,crate)
        require(paths=={path for path in all_linked if path.is_relative_to(src)},"different exact linked generated/hand/runtime roster")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual linked Rust source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        source_pin(durable,DURABLE_COMMIT,DURABLE_TREE);source_pin(fifth_root,FIFTH_COMMIT,FIFTH_TREE);source_pin(comparison_root,COMPARE_HEAD,COMPARE_TREE)
        run(proof,"rust-"+mode+"-next",[binary,db],crate,env,timeout=60,expect=(b"",native_stderr))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        source_pin(durable,DURABLE_COMMIT,DURABLE_TREE);source_pin(fifth_root,FIFTH_COMMIT,FIFTH_TREE);source_pin(comparison_root,COMPARE_HEAD,COMPARE_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked six-body source/dependency/binary custody")
        results[mode]={"binary":bp,"dep_info":pin(dep),"source_prerequisites":len(paths),"minlz_prerequisites":len(linked["prerequisites"])}
        print("ACTUAL "+mode+" ORIGINAL SIX-BODY COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return results

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","minlz","writer","work","go-tool","durable","compare-archive"):
        ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();repo,original,minlz,durable=a.repo,a.original,a.minlz,a.durable
    for path in (repo,original,minlz,durable,fifth_repo,compare_repo):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different exact source directory")
    for path in (a.writer,a.go_tool,a.compare_archive):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different actual selected physical file")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir()
    source_pin(compare_repo,COMPARE_HEAD,COMPARE_TREE);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    files,manifest=retained_durable_movement(durable,fifth_repo,proof)
    compare_source,symbol=retained_comparator(compare_repo,original,a.compare_archive,work,proof,files)

    previous=tracked(fifth_repo,fifth.FIXTURE+"rust_next_adapter.template.rs","4c5886b18971b27439cd68a156b6de23dcd568b9")
    new=tracked(repo,FIXTURE+"rust_next_adapter.template.rs")
    files["next_adapter.rs"]=materialize_sixth_adapter(previous.decode(),files["next_adapter.rs"].decode(),
        files["go_root_cut_abi.rs"].decode(),new.decode(),symbol)
    files.update(compare_source)
    write(proof/"materialized-hand-adapter.rs",files["next_adapter.rs"])
    jsonfile(proof/"hand-adapter-authority.json",{"prior":manifest["linked_public_source"]["next_adapter.rs"],"new_template":pin(new),
        "actual_materialized":pin(files["next_adapter.rs"]),"generated_compare":symbol,"selected_hand_searchLeaf":True,
        "hand_initial_physical_seed":True,"loadCurrent_and_error_cuts_unentered":True,"no_general_layout_authority":True})
    db=work/"db";old.restore_db(a.writer,db,proof)
    native.check_snapshot_inputs();shared.check_dependency_and_tool_paths()
    env=fifth.native_environment(original,work,proof,a.go_tool)
    observer=tracked(fifth_repo,fifth.FIXTURE+"native_next_observer.go.txt","d893e3b6dfb8b111581a92d3fe83ee06273bcb50")
    native_pin=native.native_snapshot_probe(repo,original,work,db,proof,env,a.go_tool,fixture=FIXTURE,
        native="native_next_probe.go",module="treedb.dev/six-generated-bounded-witness",binary_name="native-original-next",
        expected=None,tag="native-original-next",observer=("internal/tree/zz_rusty_gopher_next_witness.go",observer))
    expected=verify_native_output(physical(proof/"native-original-next.stdout"),physical(proof/"native-original-next.stderr"))
    print("ACTUAL NATIVE ORIGINAL BOUNDED RESTART:\n"+expected.decode(),end="",flush=True)
    results=build_and_run(repo,durable,fifth_repo,compare_repo,original,minlz,work,db,proof,files,expected)
    require(pin(physical(a.compare_archive))==COMPARE_ARTIFACT,"changed exact prior comparator archive")
    for mode in ("debug","release"):
        print("ACTUAL "+mode+" ORIGINAL BOUNDED RESTART:\n"+physical(proof/("rust-"+mode+"-next.stderr")).decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_pin,"rust":results,"observations":expected.decode(),
         "actual_generated_methods":["Iterator.Next","combinedLeafKeyState.advanceOne","combinedLeafKeyState.setKey",
             "getUint16LEAt","combinedLeafKeyState.ensureScratch","compareTreeKey"],
         "comparator_original_source_sha256":COMPARE_BODY,"comparator_linked_source":pin(files["compare_generated.rs"]),
         "same_live_checked_record_and_memory":True,"numeric_leaf_current_backing_capacity_compared":True,
         "selected_restart_index":80,"exclusive_end_before_leaf_advance":True,"native_source_immutable_git_snapshot":True,
         "selected_storage_root_precondition":[9,0x9083],"generated_root_traversal":False,
         "rust_asserted_cut_counts":{"generated_advanceOne":4,"generated_setKey":4,"generated_getUint16LEAt":8,
             "generated_ensureScratch":1,"generated_compareTreeKey":3,"hand_SearchLeaf":1},
         "native_cut_counts_observed":False,"hand_initialization_storage":True,"independent_error_read_cut_unentered":True,
         "loadCurrent_unentered":True,"prior_source_translation_replayed":False,"old_writer_or_application_executed":False,
         "full_go_layout":False,"general_next_authority":False,"source_error_identity_authority":False}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL SIX GENERATED BOUNDED PARITY "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
