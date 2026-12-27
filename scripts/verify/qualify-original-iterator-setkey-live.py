#!/usr/bin/env python3
"""Fresh selected real Iterator.Next across a leaf restart, with actual
original generated setKey replacing its handwritten assignments inside
the explicit successful advanceOne cut. Both independent source compilers
are freshly authenticated; their same-record private ABI is proved before
composition. Native runs first; Rust does not take native state as input.
No old app/writer, other cuts or general traversal.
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
FIXTURE="testdata/typed_ir/treedb_original_iterator_setkey_live/"
ROOT_NAME="original-iterator-setkey-live"
SETKEY_HEAD="bc92e2f06b20312a2b13e720b09d49fb59bcaa35"
SETKEY_TREE="4da9818827805de16895702c0c93dfb3a4fe4afd"
SETKEY_SCRIPT="scripts/verify/qualify-treedb-iterator-setkey-source.py"
SETKEY_SCRIPT_BLOB="f27bfbc3ec22b702e68fc722ed983c90f3a61b05"
SETKEY_SOURCE_SHA="d9bfa2bca2e737628931457abf1aedddd5141ca56b4b8637fc2a7e1359953f18"
SETKEY_TYPES_SHA="d758eb874990a6f019d42dd29d42d0ea3319a533b0ee18b2ca4a3fdb05fdd57e"
SETKEY_RECEIPT_SHA="1e9eeb2184734567e5929f446b1c29733b1c6877e8e42f10d4094993e6ad5717"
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

def setkey_source_join(setkey_repo,setkey_original,setkey_dir,original,root,proof):
    source_pin(setkey_repo,SETKEY_HEAD,SETKEY_TREE)
    verifier_path=setkey_repo/SETKEY_SCRIPT
    verifier_bytes=tracked(setkey_repo,SETKEY_SCRIPT,SETKEY_SCRIPT_BLOB)
    require(physical(verifier_path)==verifier_bytes,"different actual exact SetKey verifier")
    spec=importlib.util.spec_from_file_location("actual_setkey_verifier",verifier_path)
    require(spec is not None and spec.loader is not None,"missing independently authenticated SetKey verifier")
    v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
    require(physical(verifier_path)==verifier_bytes,"changed actual exact SetKey verifier")
    result=json.loads(physical(setkey_dir/"RESULT.json"))
    require(result["outcome"]=="original_setkey_private_formal_receiver_fragment_rendered" and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False,
        "different exact fresh measured SetKey source-only outcome")
    diagnostics=setkey_dir/"diagnostics.json"
    require(sha(physical(diagnostics))==result["diagnostics_sha256"],"different actual fresh SetKey physical diagnostics")
    v.full_custody(setkey_original,result["original"])
    require(v.verify_selected_local_tree(setkey_original,result["selection"]["local_source_pins"])==result["selected_local_tree"],
        "different actual fresh source inputs for original SetKey")
    checked={}
    setkey=v.verify_actual_source(diagnostics,result["first_reject"],result["selection"],result["original"],checked,setkey_original)
    require(checked["fragment"]==result["fragment"] and checked["local_ir"]==result["local_ir"] and
        checked["checked_source"]==result["checked_source"] and checked["fragment_status"]=="fragment_rendered",
        "different independent actual SetKey reauthentication")
    rendered=setkey_dir/"rendered-source"
    setkey_bytes=physical(rendered/"setkey.rs");types_bytes=physical(rendered/"go_memory_types.rs");receipt_bytes=physical(rendered/"formal-receiver-receipt.json")
    require(sha(setkey_bytes)==SETKEY_SOURCE_SHA==checked["fragment"]["rust_sha256"]==setkey["rust_sha256"] and
        sha(types_bytes)==SETKEY_TYPES_SHA==checked["fragment"]["rust_types_sha256"]==setkey["rust_types_sha256"] and
        sha(receipt_bytes)==SETKEY_RECEIPT_SHA and json.loads(receipt_bytes)==setkey and
        setkey_bytes==setkey["rust_fragment"].encode() and types_bytes==setkey["rust_types"].encode() and
        result["published_source"]=={"setkey.rs":SETKEY_SOURCE_SHA,"go_memory_types.rs":SETKEY_TYPES_SHA,"formal-receiver-receipt.json":SETKEY_RECEIPT_SHA},
        "different exact original independently generated SetKey source/receipt bytes")
    # Join nominal source identity, recursively selected full fields,
    # exact rendered field ABI, and the same physical memory runtime.
    # Transient names alone confer no shared representation.
    next_records={r["go_type"]:r for r in root["records"]}
    formal={r["go_type"]:r for r in setkey["records"] if r.get("go_owner")}
    require(len(formal)==3 and set(formal)==set(v.RECORD_PINS) and set(formal)<=set(next_records),
        "different actual complete nominal SetKey record set")
    by_name={r["rust_name"]:next_records[name]["rust_name"] for name,r in formal.items()}
    def relocate_type(text):
        pattern=r"crate::go_memory_types::(Record_[0-9]+)\b"
        def substitute(match):
            require(match.group(1) in by_name,"unjoined actual generated SetKey record ABI")
            return "crate::go_memory_types::"+by_name[match.group(1)]
        return re.sub(pattern,substitute,text)
    def verify_record_pair(fr,nr,expected_fields,identity):
        source.verify_independent_record_type(original,nr)
        require(all(nr[k]==identity[k] for k in ("go_file","go_start","go_end","declaration_sha256")) and
            len(fr["fields"])==len(nr["fields"])==len(expected_fields) and
            [(f["go_name"],f["go_type"]) for f in fr["fields"]]==expected_fields,
            "different actual original source TypeSpec identity and exact complete field set")
        for left,right in zip(fr["fields"],nr["fields"]):
            require(right["disposition"]!="omitted_nonobserved" and
                all(left[k]==right[k] for k in ("ordinal","go_name","go_type","rust_name")) and
                relocate_type(left["rust_type"])==right["rust_type"],
                "different complete physical shared record field ABI")
    joined=[]
    for name in sorted(formal):
        fr,nr=formal[name],next_records[name]
        expected_fields,identity=v.expected_record(setkey_original,name)
        verify_record_pair(fr,nr,expected_fields,identity)
        # Different field ABI, omitted physical field, and different
        # source declaration must refuse despite matching nominal text.
        for mutation in ("field_abi","omitted","source_identity"):
            forged=json.loads(json.dumps(nr))
            if mutation=="field_abi":forged["fields"][0]["rust_type"]="forged_actual_field_abi"
            elif mutation=="omitted":forged["fields"][0]["disposition"]="omitted_nonobserved"
            else:forged["declaration_sha256"]="0"*64
            try:verify_record_pair(fr,forged,expected_fields,identity)
            except (ValueError,source.ProbeError):pass
            else:raise ValueError("unproved same-name generated record accepted: "+mutation)
        verify_record_pair(fr,nr,expected_fields,identity)
        joined.append({"source_identity":identity,"go_type":name,"original_fragment_record":fr["rust_name"],
            "next_fragment_record":nr["rust_name"],"fields":fr["fields"],"next_fields":nr["fields"]})
    leaf="treedb.dev/internal/tree.combinedLeafKeyState"
    advance=[r for r in root["cuts"] if r["declaration"]["id"]=="go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne"]
    require(len(advance)==1 and setkey["receiver_type_declaration"]==next(x["source_identity"] for x in joined if x["go_type"]==leaf) and
        relocate_type(setkey["receiver"]["rust_type"])==advance[0]["receiver"]["rust_type"] and
        setkey["receiver"]["go_type"]==advance[0]["receiver"]["go_type"]=="*"+leaf,
        "different actual same live receiver pointer ABI")
    memory=[r for r in root["runtime_assets"] if r["path"]=="go_memory.rs"]
    require(len(memory)==1 and setkey["runtime_assets"]==memory,
        "different independently emitted same physical memory runtime")
    token_pattern=r"crate::go_memory_types::(Record_[0-9]+)\b"
    body=setkey_bytes.decode()
    refs=re.findall(token_pattern,body)
    require(refs and set(refs)<=set(by_name) and
        body.count("crate::go_memory_types::")==len(refs) and "crate::go_setkey_types::" not in body,
        "unjoined or ambiguous actual generated private SetKey module references")
    # Mechanical namespace relocation of the exact pinned emitted body;
    # the original source bytes, mapping and byte-for-byte inverse are
    # retained. No generated operations or field accesses are rewritten.
    relocated=re.sub(token_pattern,lambda m:"crate::go_setkey_types::"+m.group(1),body)
    require(relocated.replace("crate::go_setkey_types::","crate::go_memory_types::")==body,
        "different exact inverse generated SetKey namespace relocation")
    alias="".join("pub use crate::go_memory_types::"+by_name[name]+" as "+name+";\n" for name in sorted(by_name)).encode()
    require(len(by_name)==3 and len(set(by_name.values()))==3,"different exact unique shared record aliases")
    write(proof/"original-generated-setkey.rs",setkey_bytes)
    write(proof/"relocated-generated-setkey.rs",relocated.encode())
    write(proof/"checked-setkey-record-aliases.rs",alias)
    write(proof/"original-setkey-source-receipt.json",receipt_bytes)
    jsonfile(proof/"setkey-shared-record-abi.json",{"joined":joined,"generated_original":pin(setkey_bytes),
        "relocated":pin(relocated.encode()),"aliases":pin(alias),"exact_namespace_inverse":True,
        "same_live_receiver":True,"controls":["different_field_abi","omitted_field","different_source_identity"],"shared_memory":memory[0],"general_layout_authority":False})
    v.full_custody(setkey_original,result["original"])
    def recheck():
        source_pin(setkey_repo,SETKEY_HEAD,SETKEY_TREE)
        v.full_custody(setkey_original,result["original"])
        require(v.verify_selected_local_tree(setkey_original,result["selection"]["local_source_pins"])==result["selected_local_tree"] and
            physical(rendered/"setkey.rs")==setkey_bytes and physical(rendered/"go_memory_types.rs")==types_bytes and
            physical(rendered/"formal-receiver-receipt.json")==receipt_bytes and sha(physical(diagnostics))==result["diagnostics_sha256"],
            "changed actual independent SetKey inputs during composed runtime")
    return setkey["rust_symbol"],relocated.encode(),alias,recheck

def prepare_private_adapter(repo,original,frag,proof,setkey_symbol):
    records={row["go_type"]:row for row in frag["records"]}
    targets={"ITER":("internal/tree","Iterator","I"),"ITEM":("internal/tree","CursorItem","C"),
             "LEAF":("internal/tree","combinedLeafKeyState","L"),"NODE":("internal/node","Node","N"),
             "LOG":("engine/page","LogRecordRef","R"),"REF":("engine/page","ChildRef","F"),
             "PTR":("engine/page","ValuePtr","P")}
    values={"ROOT":frag["rust_symbol"],"SETKEY":setkey_symbol}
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
    lines=["impl RootCuts for SelectedCuts {"]
    for row in cuts:
        args=(["receiver: "+row["receiver"]["rust_type"]] if row.get("receiver") else [])+[f"arg_{i}: "+a["rust_type"] for i,a in enumerate(row["params"])]
        types=[a["rust_type"] for a in row["results"]]
        ret="()" if not types else types[0] if len(types)==1 else "("+", ".join(types)+")"
        body="advance_checked(receiver,arg_0)" if row is advance[0] else 'panic!("unsupported unentered private Next cut")'
        lines.append("    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret+" { "+body+" }")
    lines.append("}");values["CUT_IMPL"]="\n".join(lines)
    template=tracked(repo,FIXTURE+"rust_next_adapter.template.rs").decode()
    def substitute(match):
        token=match.group(1)
        require(token in values,"actual source projection lacks hand adapter field "+token)
        return values[token]
    adapter=re.sub(r"@([A-Z][A-Za-z0-9_]*)@",substitute,template).encode()
    require(b"@" not in adapter and b"advance_checked(receiver,arg_0)" in adapter and adapter.count(b"unsupported unentered private Next cut")==3,
        "different exact bounded hand adapter selection")
    # The script has one intentionally explicit independent successful
    # cut; other selected source ABI methods remain unentered/refused.
    write(proof/"materialized-hand-adapter.rs",adapter)
    jsonfile(proof/"hand-adapter-authority.json",{"source_template":pin(template.encode()),"actual_materialized":pin(adapter),
        "successful_cut":advance[0]["declaration"],"unsupported_cuts":[r["declaration"]["id"] for r in cuts if r is not advance[0]],
        "root_control_generated":True,"full_go_layout":False,"source_error_identity":False})
    return adapter

def build_and_run(repo,original,minlz,work,db,proof,frag,native_stderr,joined_setkey):
    setkey_symbol,setkey_body,setkey_alias,setkey_recheck=joined_setkey
    setkey_recheck()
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
    exact["setkey_generated.rs"]=setkey_body
    exact["go_setkey_types.rs"]=setkey_alias
    exact["next_adapter.rs"]=prepare_private_adapter(repo,original,frag,proof,setkey_symbol)
    main=b'#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\n'
    for filename in sorted(exact):main+=("mod "+Path(filename).stem+";\n").encode()
    main+=b'fn main(){let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);let reader=reader::Reader::open(std::path::Path::new(&args[1]),reader::OpenOptions::default()).expect("checked root");next_adapter::run(&reader);}\n'
    exact["main.rs"]=main
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact}
    require(len(paths)==16 and all(p.resolve(strict=True)==p and p.is_file() for p in paths),"different actual new original root linked source roster")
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
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE);setkey_recheck()
        run(proof,"rust-"+mode+"-next",[binary,db],crate,env,timeout=60,expect=(b"",native_stderr))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE);setkey_recheck()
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
    require(len(lines)>=13 and len(lines)<=25 and (len(lines)-1)%4==0,"different actual selected restart observation census")
    start_match=re.fullmatch(rb"index (\d+) key=([0-9a-f]+) leafkey=([0-9a-f]+) root=9 stack=2/16/\d+ ref=.*",lines[0])
    require(start_match is not None,"different actual native selected initial restart snapshot")
    start=int(start_match.group(1))
    require(12<=start<=15 and (len(lines)-1)//4==18-start,"different measured actual restart corridor")
    keys=[]
    for n,index in enumerate(range(start,18)):
        row=lines[n*4];match=re.match(rb"index (\d+) key=([0-9a-f]+) leafkey=([0-9a-f]+) root=9 stack=2/16/(\d+) ref=",row)
        require(match is not None and int(match.group(1))==index==int(match.group(4)) and match.group(2)==match.group(3),
            "different actual native live current/leaf key and stack position")
        k=bytes.fromhex(match.group(2).decode())
        require(len(k)==10 and (k==b"alpha/0014" if n==0 else k>keys[-1]),"different actual ordered selected key")
        keys.append(k)
        leaf=lines[n*4+1]
        require(leaf.startswith(b"leaf "+str(index).encode()+b"/160 layout=") and
            (index!=16 or b" state=true/true/true/false/false flags=" in leaf) and
            (index!=17 or b" state=true/true/true/true/false flags=" in leaf) and
            lines[n*4+2].startswith(b"iterator true/"+(b"false" if n==0 else b"true")+b"/false/false/true/true ptr=") and
            lines[n*4+3]==b"alias true/true/true len=10","different actual native restart or live alias observation")
    require(lines[-1]==b"saved "+b" ".join(k.hex().encode() for k in keys),"different actual independently saved owned keys")
    return stderr

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","source-dir","minlz","writer","work","go-tool","setkey-repo","setkey-original","setkey-dir"):ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();repo,original,source_dir,minlz=a.repo,a.original,a.source_dir,a.minlz
    for p in (repo,original,source_dir,minlz,a.setkey_repo,a.setkey_original,a.setkey_dir):require(p.is_absolute() and p.resolve(strict=True)==p and p.is_dir(),"different exact source directory")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir()
    frag=source_fragment(repo,original,source_dir,proof)
    joined_setkey=setkey_source_join(a.setkey_repo,a.setkey_original,a.setkey_dir,original,frag,proof)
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
    observer=tracked(repo,FIXTURE+"native_next_observer.go.txt")
    observer_base=tracked(repo,PREVIOUS_FIXTURE+"native_next_observer.go.txt","54f7f324dc296ac249cdce84a134a0aa7335a667")
    require(observer.startswith(observer_base) and observer.count(b"func (it *Iterator) RustyGopherObserveSetKeyAlias()")==1,"different exact retained observer and explicit read-only alias extension")
    native_pin=native.native_snapshot_probe(repo,original,work,db,proof,env,go,fixture=FIXTURE,native="native_next_probe.go",module="treedb.dev/setkey-restart-witness",
         binary_name="native-original-next",expected=None,tag="native-original-next",observer=("internal/tree/zz_rusty_gopher_next_witness.go",observer))
    expected=verify_native_output(physical(proof/"native-original-next.stdout"),physical(proof/"native-original-next.stderr"))
    print("ACTUAL NATIVE ORIGINAL NEXT:\n"+expected.decode(),end="",flush=True)
    results=build_and_run(repo,original,minlz,work,db,proof,frag,expected,joined_setkey)
    for mode in ("debug","release"):
        print("ACTUAL "+mode+" ORIGINAL NEXT:\n"+physical(proof/("rust-"+mode+"-next.stderr")).decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_pin,"rust":results,"source_pins":SOURCE_PINS,"observations":expected.decode(),
         "actual_original_root_generated":True,"actual_original_setkey_generated":True,"same_live_checked_record_and_memory":True,"restart_crossing":True,"native_source_immutable_git_snapshot":True,"source_observer_read_only":True,
         "selected_storage_root_precondition":[9,0x9083],"generated_root_traversal":False,
         "successful_cut":"combinedLeafKeyState.advanceOne","other_three_cuts_unentered":True,"old_writer_or_application_executed":False,
         "full_go_layout":False,"general_next_authority":False,"source_error_identity":False,"no_borrow_or_after_close_claim":True}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL GENERATED NEXT AND SETKEY RESTART "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
