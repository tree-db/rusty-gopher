#!/usr/bin/env python3
"""Fresh real bounded-end Iterator.Next through the same whole generated root.

Native original first, with exact independent frozen input/observer. Rust
independently reconstructs selected leaf bytes, advances the verified original
root, and exercises bounded SearchLeaf and compareTreeKey in addition to the
prior consecutive-leaf cut. Dynamic loadCurrent remains unsupported. No
old application, unbounded fixture or writer is executed.
"""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import re
import shutil

FOLDER=Path(__file__).resolve(strict=True).parent
def sibling(name,file):
    spec=importlib.util.spec_from_file_location(name,FOLDER/file)
    if spec is None or spec.loader is None:raise ValueError("missing maintained private Next helper "+file)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module
native=sibling("next_native_snapshot","owned-observer-native-snapshot.py")
deps=sibling("next_dependency_custody","qualify-owned-observer-dependency-custody.py")
parser=sibling("next_exact_dependency_dialects","owned-next-dependency-parsers.py")
source=sibling("next_fresh_source","qualify-treedb-iterator-next-private-root-fragment.py")
shared=native.shared;old=native.old
require,sha,pin,physical,write,jsonfile,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","write","jsonfile","source_pin","tracked","census","run"))
PREVIOUS_FIXTURE="testdata/typed_ir/treedb_original_iterator_next_component/"
FIXTURE="testdata/typed_ir/treedb_original_iterator_next_bounded_end/"
ROOT_NAME="original-iterator-next-bounded-end"
SOURCE_PINS={"rust_sha256":"6a2fd7d47cbd7020e23c61b3396beb370bb7db038459e4eef28e93174b3c448f",
             "rust_types_sha256":"c71eda8331b1d5404de9a44e2e74e9033a35820a083280a81ac957b3ab095113",
             "cut_trait_sha256":"c78159f53638f4838487ec35cd47529c784996f320a30388f77d85062ab3b993"}
ASSETS={
    "testdata/typed_ir/treedb_readonly_original_projected_get/reader.rs":"fdf53771ca5a69c3f7d2ac75a0ef184e368fe842",
    "testdata/typed_ir/treedb_readonly_original_projected_get/vlog_read.rs":"a82e47e99b2bcd911486d1127670474aa315b22e",
    "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs":"418a8df96469e234db2bfe23b37543a5f3fda1fc",
    "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs":"89c48e4ba49a15585b28dcea38e7dc54ab3d59ca",
    "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs":"045823a3a3d3f9a0b22b8dda33c185ac2210a46d",
    "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs":"ae30bc74665d1173b7837215332e0405edca80d4",
    "internal/compiler/runtime/go_native_local_inventory.rs":"20cb02ab5f11d27518f82e910011be854871c818",
    "internal/compiler/runtime/go_native_local_inventory_read.rs":"b0c552acf3d445263cd81dc90884a6593b436673",
}
def source_fragment(repo,original,source_dir,proof):
    diagnostics=physical(source_dir/"diagnostics.json")
    result=json.loads(physical(source_dir/"RESULT.json"))
    require(result["outcome"]=="original_next_private_root_fragment_rendered" and result["private_rust_fragment_compiled"] is False and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and
        sha(diagnostics)==result["diagnostics_sha256"],"different fresh independently verified source-only Next receipt")
    typed=json.loads(diagnostics)
    ir=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    frag=ir["fragment"]
    require(frag["status"]=="fragment_rendered" and frag["full_root_control"] is True and not frag["full_go_layout"] and
        not frag["application_authority"] and not frag["cut_implementation_authority"] and
        all(frag[k]==digest for k,digest in SOURCE_PINS.items()) and
        [ir[k] for k in ("blocks","instructions","values","places")]==[61,234,175,169] and len(ir["calls"])==6 and len(frag["writes"])==17,
        "different actual previously authenticated generated original source and private cut boundary")
    require(sha(frag["rust_fragment"].encode())==SOURCE_PINS["rust_sha256"] and sha(frag["rust_types"].encode())==SOURCE_PINS["rust_types_sha256"] and
        sha(frag["cut_trait_rust"].encode())==SOURCE_PINS["cut_trait_sha256"],"different fresh actual generated physical source bytes")
    source.full_custody(original,result["original"])
    require(source.verify_selected_local_tree(original,result["selection"]["local_source_pins"])==result["selected_local_tree"],
        "changed actual selected private source inputs after fresh compiler")
    # Remove exclusively our authenticated throwaway source reachability
    # selector, not one byte of original tracked source.
    staged=original/source.COMMAND
    require(physical(staged)==source.COMMAND_BYTES and source.git(original,"status","--porcelain=v1","--untracked-files=all")==source.STATUS,
        "different actual source reachability addition")
    staged.unlink();staged.parent.rmdir();source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    write(proof/"fresh-source-fragment-receipt.json",physical(source_dir/"RESULT.json"))
    jsonfile(proof/"fresh-actual-private-root-ir.json",ir)
    return frag

def prepare_private_adapter(repo,original,frag,proof):
    records={row["go_type"]:row for row in frag["records"]}
    targets={"ITER":("internal/tree","Iterator","I"),"ITEM":("internal/tree","CursorItem","C"),
             "LEAF":("internal/tree","combinedLeafKeyState","L"),"NODE":("internal/node","Node","N"),
             "LOG":("engine/page","LogRecordRef","R"),"REF":("engine/page","ChildRef","F"),
             "PTR":("engine/page","ValuePtr","P")}
    values={"ROOT":frag["rust_symbol"]}
    for token,(pkg,name,short) in targets.items():
        row=records["treedb.dev/"+pkg+"."+name]
        source.verify_independent_record_type(original,row)
        raw=physical(original/row["go_file"])[row["go_start"]:row["go_end"]].decode()
        # The seven exact pinned nongrouped original TypeSpecs contain
        # one direct named field per nonempty noncomment line.
        actual_fields=[line.strip().split()[0] for line in raw.splitlines()[1:-1] if line.strip() and not line.lstrip().startswith("//")]
        require(actual_fields==[f["go_name"] for f in row["fields"]],"different actual source field name/order in projected record")
        values[token]=row["rust_name"]
        for field in row["fields"]:
            if field["disposition"]!="omitted_nonobserved":
                require(field["rust_name"].startswith("f_"+str(field["ordinal"])+"_"),"different exact physically emitted field ordinal")
                values[short+"_"+field["go_name"]]=field["rust_name"]
    cuts=frag["cuts"]
    advance=[row for row in cuts if row["declaration"]["id"]=="go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne"]
    require(len(advance)==1 and advance[0]["calls"]==1 and [a["go_type"] for a in advance[0]["params"]]==["uint16"] and
         advance[0]["receiver"]["go_type"]=="*treedb.dev/internal/tree.combinedLeafKeyState" and
         [a["go_type"] for a in advance[0]["results"]][0]=="[]byte" and
         [a["go_type"] for a in advance[0]["results"]][-1]=="error","different selected actual successful advanceOne hand ABI")
    search=[row for row in cuts if row["declaration"]["id"]=="go.method/v1:treedb.dev/internal/node#Node.SearchLeaf"]
    compare=[row for row in cuts if row["declaration"]["id"]=="go.func/v1:treedb.dev/internal/tree#compareTreeKey"]
    require(len(search)==len(compare)==1 and search[0]["calls"]==1 and compare[0]["calls"]==1 and
        search[0]["receiver"]["go_type"]=="*treedb.dev/internal/node.Node" and
        [a["go_type"] for a in search[0]["params"]]==["[]byte"] and [a["go_type"] for a in search[0]["results"]]==["uint16","bool","error"] and
        not compare[0].get("receiver") and [a["go_type"] for a in compare[0]["params"]]==["[]byte","[]byte"] and
        [a["go_type"] for a in compare[0]["results"]]==["int"],"different actual independently selected bounded cut ABI")
    lines=["impl RootCuts for SelectedCuts {"]
    for row in cuts:
        args=(["receiver: "+row["receiver"]["rust_type"]] if row.get("receiver") else [])+[f"arg_{i}: "+a["rust_type"] for i,a in enumerate(row["params"])]
        types=[a["rust_type"] for a in row["results"]]
        ret="()" if not types else types[0] if len(types)==1 else "("+", ".join(types)+")"
        if row is advance[0]:body="advance_checked(receiver,arg_0)"
        elif row is search[0]:body="search_checked(receiver,arg_0)"
        elif row is compare[0]:body="compare_checked(arg_0,arg_1)"
        else:body='panic!("unsupported unentered private Next cut")'
        lines.append("    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret+" { "+body+" }")
    lines.append("}");values["CUT_IMPL"]="\n".join(lines)
    template=tracked(repo,FIXTURE+"rust_next_adapter.template.rs").decode()
    def substitute(match):
        token=match.group(1)
        require(token in values,"actual source projection lacks hand adapter field "+token)
        return values[token]
    adapter=re.sub(r"@([A-Z][A-Za-z0-9_]*)@",substitute,template).encode()
    require(b"@" not in adapter and b"advance_checked(receiver,arg_0)" in adapter and b"search_checked(receiver,arg_0)" in adapter and b"compare_checked(arg_0,arg_1)" in adapter and adapter.count(b"unsupported unentered private Next cut")==1,
        "different exact bounded hand adapter selection")
    # Only these independently authenticated selected source ABI cuts
    # are implemented. The remaining dynamic cut still refuses.
    write(proof/"materialized-hand-adapter.rs",adapter)
    jsonfile(proof/"hand-adapter-authority.json",{"source_template":pin(template.encode()),"actual_materialized":pin(adapter),
        "selected_cuts":[r[0]["declaration"] for r in (advance,compare,search)],"unsupported_cuts":[r["declaration"]["id"] for r in cuts if r not in (advance[0],compare[0],search[0])],
        "root_control_generated":True,"full_go_layout":False,"source_error_identity":False})
    return adapter

def build_and_run(repo,original,minlz,work,db,proof,frag,native_stderr):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    crate=work/"rust-live";crate.mkdir();src=crate/"src";src.mkdir()
    exact={}
    for path,want in ASSETS.items():exact[Path(path).name]=tracked(repo,path,want)
    exact["go_native_local_inventory.rs"]+=exact.pop("go_native_local_inventory_read.rs")
    # Reader is extended by an exact checked physical first-leaf read;
    # earlier flat CursorCore movement is not called by this program.
    extension=tracked(repo,PREVIOUS_FIXTURE+"reader_next_storage.rs","903eb7bb6dac04ca1066129b2f1a9abdc946c600")
    original_reader=exact["reader.rs"]
    start=b"let checked=select_checked(&index,&owner,opts.require_latest).map_err(ReaderError::Root)?;\n"
    marker=b"    fn load_leaf(&self,i:usize)->R<Vec<Row>>{"
    guard="\n        if checked.selected.user!=9 || crate::root_read::u16at(crate::root_read::page(&index,checked.selected.user).map_err(ReaderError::Layout)?,12)!=0x9083 {\n            return Err(ReaderError::Unsupported(\"private Next witness requires actual selected root9 compact internal page\"));\n        }\n".encode()
    require(original_reader.count(start)==1 and original_reader.count(marker)==1 and
        extension.startswith(b"    // Private checked storage input.") and
        b"fn next_witness_first_leaf" in extension and b"next_witness_first_leaf" not in original_reader,
        "different bounded storage input extension")
    reader=original_reader.replace(start,start[:-1]+guard,1).replace(marker,extension+marker,1)
    require(reader.replace(start[:-1]+guard,start,1).replace(extension+marker,marker,1)==original_reader,
        "different original storage input append/guard inverse")
    exact["reader.rs"]=reader
    exact["root.rs"]=frag["rust_fragment"].encode()
    exact["go_memory_types.rs"]=frag["rust_types"].encode()
    exact["go_root_cut_abi.rs"]=frag["cut_trait_rust"].encode()
    for row in frag["runtime_assets"]:
        name=row["path"]
        paths={"go_memory.rs":"internal/compiler/runtime/go_memory.rs","go_callable.rs":"internal/compiler/runtime/typed_ir_callable.rs"}
        require(name in paths,"different actual compiled runtime module scope")
        raw=source.tracked_compiler_asset(repo,paths[name])
        require(sha(raw)==row["sha256"],"different actual pinned ordinary runtime asset")
        exact[name]=raw
    exact["next_adapter.rs"]=prepare_private_adapter(repo,original,frag,proof)
    main=b'#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\n'
    for filename in sorted(exact):main+=("mod "+Path(filename).stem+";\n").encode()
    main+=b'fn main(){let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);let reader=reader::Reader::open(std::path::Path::new(&args[1]),reader::OpenOptions::default()).expect("checked root");next_adapter::run(&reader);}\n'
    exact["main.rs"]=main
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact}
    require(len(paths)==14 and all(p.resolve(strict=True)==p and p.is_file() for p in paths),"different actual new original root linked source roster")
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
        require(len(bins)==1,"different actual fresh root executable")
        binary=Path(bins[0]["executable"]);require(binary==target/mode/ROOT_NAME and os.access(binary,os.X_OK),"different actual exact selected root binary")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        require(paths<=parser.bound_dependency_sources(dep,dependency,binary,crate),"missing actual linked root generated/hand/runtime source")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual linked Rust source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        run(proof,"rust-"+mode+"-next",[binary,db],crate,env,timeout=60,expect=(b"",native_stderr))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked root source/dependency/binary custody")
        results[mode]={"binary":bp,"dep_info":pin(dep),"source_prerequisites":len(paths),"minlz_prerequisites":len(linked["prerequisites"])}
        print("ACTUAL "+mode+" ORIGINAL NEXT COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return results

def verify_native_output(stdout,stderr):
    require(stdout==b"" and stderr.endswith(b"\n"),"unexpected actual fresh native stdout/framing")
    lines=stderr.splitlines()
    require(len(lines)==16,"different actual bounded end state observation census")
    for step,key in enumerate((b"alpha/0000",b"alpha/0001",b"alpha/0002",b"alpha/0003",b"alpha/0003")):
        k=key.hex().encode();prefix=b"step "+str(step).encode()+b" key="+k+b" leafkey="+k+b" root=9 stack=2/16/"+str(step).encode()
        valid=b"true" if step<4 else b"false"
        leaf_index=min(step,3);bound=-1 if step<4 else 4
        require(lines[step*3].startswith(prefix+b" ref=") and lines[step*3+1].startswith(b"leaf "+str(leaf_index).encode()+b"/160 layout=") and
            lines[step*3+2].startswith(b"iterator "+valid+b"/"+(b"false" if step==0 else b"true")+b"/false/false/false/true ptr=") and
            (b" bound="+str(bound).encode()+b"/"+str(step).encode()+b" valueptr=") in lines[step*3+2],
            "different actual native bounded end transition")
    require(lines[-1]==b"saved 616c7068612f30303030/616c7068612f30303031/616c7068612f30303032/616c7068612f30303033","different actual native copied keys")
    return stderr

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","source-dir","minlz","writer","work","go-tool"):ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();repo,original,source_dir,minlz=a.repo,a.original,a.source_dir,a.minlz
    for p in (repo,original,source_dir,minlz):require(p.is_absolute() and p.resolve(strict=True)==p and p.is_dir(),"different exact source directory")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir()
    frag=source_fragment(repo,original,source_dir,proof)
    db=work/"db";old.restore_db(a.writer,db,proof)
    profile=json.loads(physical(source_dir/"RESULT.json"))["profile"]
    require(profile["GOVERSION"]=="go1.26.3" and profile["GOOS"]=="linux" and profile["GOARCH"]=="amd64","different actual fresh native profile")
    env={"PATH":os.environ["PATH"],"HOME":str(source_dir/"home"),"GOPATH":str(source_dir/"gopath"),
         "GOCACHE":str(source_dir/"gocache"),"GOMODCACHE":str(source_dir/"gomodcache"),"TMPDIR":str(source_dir/"tmp"),"GOTMPDIR":str(source_dir/"tmp"),
         "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0",
         "GOTOOLCHAIN":"local","GOTELEMETRY":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
         "GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    go=a.go_tool;native.check_snapshot_inputs()
    shared.check_dependency_and_tool_paths()
    observer=tracked(repo,PREVIOUS_FIXTURE+"native_next_observer.go.txt","54f7f324dc296ac249cdce84a134a0aa7335a667")
    native_pin=native.native_snapshot_probe(repo,original,work,db,proof,env,go,fixture=FIXTURE,native="native_next_probe.go",module="treedb.dev/next-bounded-end-witness",
         binary_name="native-original-next",expected=None,tag="native-original-next",observer=("internal/tree/zz_rusty_gopher_next_witness.go",observer))
    expected=verify_native_output(physical(proof/"native-original-next.stdout"),physical(proof/"native-original-next.stderr"))
    print("ACTUAL NATIVE ORIGINAL NEXT:\n"+expected.decode(),end="",flush=True)
    results=build_and_run(repo,original,minlz,work,db,proof,frag,expected)
    for mode in ("debug","release"):
        print("ACTUAL "+mode+" ORIGINAL NEXT:\n"+physical(proof/("rust-"+mode+"-next.stderr")).decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_pin,"rust":results,"source_pins":SOURCE_PINS,"observations":expected.decode(),
         "actual_original_root_generated":True,"native_source_immutable_git_snapshot":True,"source_observer_read_only":True,
         "selected_storage_root_precondition":[9,0x9083],"generated_root_traversal":False,
         "selected_successful_cuts":["combinedLeafKeyState.advanceOne","compareTreeKey","Node.SearchLeaf"],"loadCurrent_unentered":True,"exclusive_end_invalidated_before_leaf_advance":True,"private_cut_call_counts":{"advanceOne":3,"compareTreeKey":3,"SearchLeaf":1},"old_writer_or_application_executed":False,
         "full_go_layout":False,"general_next_authority":False,"source_error_identity":False,"no_borrow_or_after_close_claim":True}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL NEXT BOUNDED END "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
