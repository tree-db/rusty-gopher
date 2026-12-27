#!/usr/bin/env python3
"""Fresh actual selected fourth prefix restart with five generated original
methods on one live checked receiver. All generated source is retained from
independent qualified source gates; no source translation or old native
workload replay. Native runs first; Rust independently seeds actual leaf bytes.
"""
import argparse
import hashlib
import importlib.util
import io
import stat
import subprocess
import zipfile
from pathlib import PurePosixPath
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
FIXTURE="testdata/typed_ir/treedb_original_iterator_ensure_scratch_composed/"
ROOT_NAME="original-iterator-ensure-scratch-composed"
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
PRIOR_COMPOSE_HEAD="a6ee3fbd9f8e4f7adf544b8a30dfce3a5ef791da"
PRIOR_COMPOSE_TREE="d9805bb04d573a91c6614bb7a7876f1b1a0dde47"
PRIOR_COMPOSE_SCRIPT="scripts/verify/qualify-original-iterator-setkey-live.py"
PRIOR_COMPOSE_BLOB="b90f60d203520672c87fa1fd106951f4798dc552"
PRIOR_ARCHIVE_BYTES=900031
PRIOR_ARCHIVE_SHA="85dd4e2bd8f51c1b2b66ef17a7b4a0ecf3811aea46328985a03c332822c16543"
NEXT_RESULT_SHA="9e9ed286da8e739a5ac10a117d07f9deb1c684ea47280790fd026b40609e03b1"
NEXT_DIAGNOSTICS_SHA="c104320bfdd18555ff81c6760fc3d569ff144508e377c7afdb782869ebe4e5e1"
SETKEY_RESULT_SHA="6dfe193a83e6b0f6e22f9b0044ad29c4addc047b7bccc7d14b30054f3cbbdf1a"
SETKEY_DIAGNOSTICS_SHA="14a8acd77b37964386e924b84fc87ec1c7f6b19937a4c415b840b00ca68655bb"
ADVANCE_SOURCE_PINS={"rust_sha256":"c2db66f465334e941f49bf791623e43b12131547ac44df0c96e7c7e9bd40c454",
    "rust_types_sha256":"99c5690374084d30224a049141fd8f14642b19980323e82e535c1a2007c5ee03",
    "cut_trait_sha256":"cb6c48c47e2c3a7cc92993b19d598c73db3aa32b808b8021fa1a21e71da025c6"}
ADVANCE_COMPILE_ARTIFACT=17995489469
ADVANCE_COMPILE_ARCHIVE_BYTES=20284
ADVANCE_COMPILE_ARCHIVE_SHA="b67ad0d0a0ad03afa525a4653703765b5abcdb4ac9b65ad2022845fdc39779f8"
ADVANCE_COMPILE_RESULT_SHA="9dcd8efc095ed68652fb3f5f9e5603fcb55efd911d48749cc8a57dcd5ba7706e"

def import_exact(path,name,expected):
    raw=physical(path);require(hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()==expected,
                                "different exact prior source verifier bytes")
    spec=importlib.util.spec_from_file_location(name,path)
    require(spec is not None and spec.loader is not None,"missing exact prior verifier")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    require(physical(path)==raw,"changed prior verifier bytes")
    return module

def selected_archive(archive,size,digest,required):
    require(archive.stat().st_size==size and size>0,"different exact prior artifact extent")
    with archive.open("rb") as stream:raw=stream.read(size+1)
    require(len(raw)==size and sha(raw)==digest,"different exact previously qualified artifact bytes")
    with zipfile.ZipFile(io.BytesIO(raw),"r") as z:
        rows=z.infolist();names={r.filename for r in rows}
        require(len(rows)==len(names) and 0<len(rows)<=128 and set(required)<=names and sum(r.file_size for r in rows)<=64<<20,
                "different bounded retained artifact member census")
        for r in rows:
            path=PurePosixPath(r.filename)
            require(not path.is_absolute() and str(path)==r.filename and all(part not in ("",".","..") for part in path.parts) and
                    not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and 0<=r.file_size<=32<<20,
                    "different regular bounded retained archive member")
        out={}
        for name in required:
            data=z.read(name);require(len(data)==z.getinfo(name).file_size,"different actual retained archive member extent");out[name]=data
    return out

def stage_additions(original,additions):
    require(source.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","nonclean pinned original checkout")
    for name,raw in additions.items():
        dest=original/name;require(not dest.exists() and not dest.parent.exists(),"different fresh checked reachability path")
        dest.parent.mkdir(parents=True);write(dest,raw)

def verify_retained_setkey_body(local,receipt,rust,digest):
    # Independently check the actual selected legacy ordinary signature
    # and every ordered receiver sample, checked formal/bool producer,
    # field destination and stored SSA in the emitted straight-line body.
    # No source retranspilation or arbitrary Rust parsing.
    require(sha(rust.encode())==digest and local["blocks"]==1 and receipt["formal_receiver_mutation"]==local["formal_receiver_mutation"],
            "different actual retained SetKey rendered body custody")
    formals=[local["receiver"]]+local["formal_rows"]
    require([r["name"] for r in formals]==["s","index","key","flags","keyStart","keyEnd","inScratch"] and
            len(receipt["params"])==6 and not receipt["results"] and receipt["rust_symbol"]=="s_1_g_setKey",
            "different exact actual checked original SetKey signature")
    def slot(row):return f"v_{row['symbol']}_g_{row['name']}"
    abis=[receipt["receiver"]]+receipt["params"]
    header="pub fn "+receipt["rust_symbol"]+"("+", ".join("mut "+slot(r)+": "+abi["rust_type"] for r,abi in zip(formals,abis))+") -> () {\n"
    require(rust.startswith(header),"different exact actual emitted checked SetKey signature")
    records=[r for r in receipt["records"] if r["go_type"]=="treedb.dev/internal/tree.combinedLeafKeyState"]
    require(len(records)==1,"different actual retained SetKey nominal source record")
    fields=records[0]["fields"];rows=local["formal_receiver_mutation"]["writes"]
    require(len(rows)==7 and [r["field"] for r in rows]==["index","key","flags","keyValid","keyStart","keyEnd","keyInScratch"],"different exact ordered original SetKey source write roster")
    expected=[];prior=-1
    for r in rows:
        ordinal=r["field_ordinal"];field=fields[ordinal]
        require(r["store_block"]==1 and r["store_index"]>prior and field["go_name"]==r["field"] and
                field["rust_name"]=="f_"+str(ordinal)+"_g_"+r["field"],"different exact actual projected SetKey field ordinal/name")
        prior=r["store_index"];recv=r["receiver_value"];sample=r["sampled_value"];stored=r["stored_value"];name=field["rust_name"]
        expected.append(f"t_{recv} = ({slot(formals[0])}).load();\n")
        if r["kind"]=="sampled_formal":
            formal=formals[r["formal_index"]+1]
            require(formal["symbol"]==r["formal_symbol"] and sample==stored,"different exact actual retained sampled formal")
            expected.append(f"t_{sample} = ({slot(formal)}).load();\n")
        else:
            require(r["kind"]=="canonical_boolean_constant" and r["boolean"] is True,"different actual canonical SetKey bool producer")
            expected.append(f"t_{sample} = true;\n")
            if sample!=stored:expected.append(f"t_{stored} = t_{sample}.clone();\n")
        expected.append(f"(((t_{recv}).deref_place()).field({ordinal}, |v| &v.{name}, |v| &mut v.{name})).store((t_{stored}).clone());\n")
    marker="let mut pc: u32 = 1;\nloop {\nmatch pc {\n1 => {\n"
    tail="return ();\n}\n_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n}\n"
    nonblank=lambda text:"\n".join(line for line in text.split("\n") if line.strip())
    require(rust.count(marker)==1 and nonblank(rust.split(marker,1)[1])==nonblank("".join(expected)+tail) and rust.count(".store(")==7,
            "different complete actual retained SetKey ordered emitted samples/store/return")

def retained_next_setkey(prior_repo,original,setkey_repo,setkey_original,archive,work,proof):
    source_pin(prior_repo,PRIOR_COMPOSE_HEAD,PRIOR_COMPOSE_TREE)
    previous=import_exact(prior_repo/PRIOR_COMPOSE_SCRIPT,"qualified_prior_next_setkey",PRIOR_COMPOSE_BLOB)
    source_pin(setkey_repo,SETKEY_HEAD,SETKEY_TREE)
    setkey_verifier=import_exact(setkey_repo/SETKEY_SCRIPT,"qualified_prior_setkey",SETKEY_SCRIPT_BLOB)
    next_prefix="iterator-setkey-live-source/"
    setkey_prefix="setkey-restart-source/"
    next_names=["RESULT.json","diagnostics.json","translate.stdout","translate.stderr"]
    setkey_names=["RESULT.json","diagnostics.json","rendered-source/setkey.rs","rendered-source/go_memory_types.rs","rendered-source/formal-receiver-receipt.json"]
    members=[next_prefix+n for n in next_names]+[setkey_prefix+n for n in setkey_names]
    retained=selected_archive(archive,PRIOR_ARCHIVE_BYTES,PRIOR_ARCHIVE_SHA,members)
    next_dir=work/"retained-next-source";setkey_dir=work/"retained-setkey-source";next_dir.mkdir();setkey_dir.mkdir();(setkey_dir/"rendered-source").mkdir()
    for base,prefix,names in ((next_dir,next_prefix,next_names),(setkey_dir,setkey_prefix,setkey_names)):
        for name in names:write(base/name,retained[prefix+name])
    require(sha(physical(next_dir/"RESULT.json"))==NEXT_RESULT_SHA and sha(physical(next_dir/"diagnostics.json"))==NEXT_DIAGNOSTICS_SHA and
            sha(physical(setkey_dir/"RESULT.json"))==SETKEY_RESULT_SHA and sha(physical(setkey_dir/"diagnostics.json"))==SETKEY_DIAGNOSTICS_SHA,
            "different independently observed old Next/SetKey source receipt pins")
    stage_additions(original,source.ADDITIONS);stage_additions(setkey_original,setkey_verifier.ADDITIONS)
    nr=json.loads(physical(next_dir/"RESULT.json"));typed=json.loads(physical(next_dir/"diagnostics.json"))
    ir=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    cutmap={r["declaration"]["id"]:r["declaration"] for r in ir["calls"]}
    require(source.verify_root_fragment(ir,cutmap,original,nr["selection"]["local_source_pins"])["status"]=="fragment_rendered",
            "different independently verified retained original Next fragment")
    streams=nr["compiler"]
    require(sha(physical(next_dir/"translate.stdout"))==streams["stdout_sha256"] and sha(physical(next_dir/"translate.stderr"))==streams["stderr_sha256"],
            "different exact retained Next translator streams")
    next_frag=previous.source_fragment(prior_repo,original,next_dir,proof)
    joined=previous.setkey_source_join(setkey_repo,setkey_original,setkey_dir,original,next_frag,proof)
    form_receipt=json.loads(physical(setkey_dir/"rendered-source/formal-receiver-receipt.json"))
    form_typed=json.loads(physical(setkey_dir/"diagnostics.json"))
    flocal=form_typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    rendered=physical(setkey_dir/"rendered-source/setkey.rs").decode()
    verify_retained_setkey_body(flocal,form_receipt,rendered,SETKEY_SOURCE_SHA)
    controls=[]
    nop=rendered.split("\n",1)[0]+"\n}\n"
    left,right=flocal["formal_receiver_mutation"]["writes"][4:6]
    x,y=f".store((t_{left['stored_value']}).clone());",f".store((t_{right['stored_value']}).clone());"
    require(left["go_type"]==right["go_type"]=="int" and x!=y and rendered.count(x)==rendered.count(y)==1,"missing actual same-type retained SetKey store control")
    swapped=rendered.replace(x,".store(__swap_control__);",1).replace(y,x,1).replace(".store(__swap_control__);",y,1)
    for label,raw in (("same_signature_noop",nop),("same_typed_store_swap",swapped)):
        try:verify_retained_setkey_body(flocal,form_receipt,raw,sha(raw.encode()))
        except ValueError:controls.append(label)
        else:raise ValueError("accepted altered retained SetKey rendered body: "+label)
    verify_retained_setkey_body(flocal,form_receipt,rendered,SETKEY_SOURCE_SHA)
    jsonfile(proof/"retained-setkey-rendered-store-custody.json",{"source_sha256":SETKEY_SOURCE_SHA,"ordered_stores":7,"controls":controls})
    jsonfile(proof/"retained-next-setkey-source-members.json",{"archive":PRIOR_ARCHIVE_SHA,"member_pins":{k:pin(v) for k,v in retained.items()},"source_replayed":False})
    return next_frag,joined

def retained_advance(repo,advance_original,archive,compile_archive,work,proof,next_frag):
    import_advance=FOLDER/"qualify-retained-treedb-iterator-advance-one-fragment.py"
    # Qualified helper itself must be an actual retained tracked blob;
    # exact source verifier and source artifact pins are checked within.
    require(physical(import_advance)==tracked(repo,"scripts/verify/"+import_advance.name),"untracked retained advanceOne verifier")
    spec=importlib.util.spec_from_file_location("actual_retained_advance_one",import_advance)
    require(spec is not None and spec.loader is not None,"missing exact retained advanceOne verifier")
    read=importlib.util.module_from_spec(spec);spec.loader.exec_module(read)
    where=work/"advance-one-reauth";where.mkdir();observed={}
    frag,receipt,selection,pins=read.reauthenticate(archive,advance_original,where,observed)
    require(all(frag[k]==v for k,v in ADVANCE_SOURCE_PINS.items()) and observed["retained_source"]["fragment"]["named_error_returns"]==8,
            "different actual qualified retained advanceOne generated source")
    compiled=selected_archive(compile_archive,ADVANCE_COMPILE_ARCHIVE_BYTES,ADVANCE_COMPILE_ARCHIVE_SHA,
        ["RESULT.json","private-rust-src/root.rs","private-rust-src/go_memory_types.rs","private-rust-src/go_root_cut_abi.rs"])
    require(sha(compiled["RESULT.json"])==ADVANCE_COMPILE_RESULT_SHA,"different independently observed actual Go-free advanceOne compile receipt")
    report=json.loads(compiled["RESULT.json"]);pc=report["private_compile"]
    require(report["outcome"]=="retained_original_advance_one_private_root_fragment_compiled" and report["original_source_translation_replayed"] is False and
        report["native_original_executed"] is False and report["rust_root_executed"] is False and report["cut_implementation_authority"] is False and
        report["retained_source"]==observed["retained_source"] and pc["status"]=="compiled_generic_root_with_refusal_carrier" and pc["executed"] is False and
        [r["mode"] for r in pc["modes"]]==["debug","release"] and all(r["status"]==0 and r["executed"] is False for r in pc["modes"]),
        "different actual qualified retained source compile-only result")
    for path,key in (("root.rs","rust_fragment"),("go_memory_types.rs","rust_types"),("go_root_cut_abi.rs","cut_trait_rust")):
        data=compiled["private-rust-src/"+path]
        require(data==frag[key].encode() and sha(data)==pc["source_pins"][path],"different actual independently compiled advanceOne source bytes")
    write(proof/"retained-advance-compile-result.json",compiled["RESULT.json"])
    jsonfile(proof/"retained-advance-compile-members.json",{"artifact":ADVANCE_COMPILE_ARTIFACT,"archive":ADVANCE_COMPILE_ARCHIVE_SHA,"members":{k:pin(v) for k,v in compiled.items()}})
    leaf="treedb.dev/internal/tree.combinedLeafKeyState"
    actual={r["go_type"]:r for r in frag["records"]};next_records={r["go_type"]:r for r in next_frag["records"]}
    require(set(actual)=={"treedb.dev/internal/tree.combinedLeafKeyState","treedb.dev/engine/page.ChildRef","treedb.dev/engine/page.LogRecordRef"} and set(actual)<=set(next_records),
            "different complete selected shared record roster")
    names={r["rust_name"]:next_records[name]["rust_name"] for name,r in actual.items()}
    reverse={v:k for k,v in names.items()};require(len(names)==len(reverse)==3,"different unique shared generated nominal aliases")
    token=r"crate::go_memory_types::(Record_[0-9]+)\b"
    def to_next(text):
        def sub(m):
            require(m.group(1) in names,"unjoined actual shared record ABI")
            return "crate::go_memory_types::"+names[m.group(1)]
        return re.sub(token,sub,text)
    def verify_pair(left,right):
        source.verify_independent_record_type(advance_original,left);source.verify_independent_record_type(advance_original,right)
        require(all(left[k]==right[k] for k in ("go_type","go_file","go_sha256","go_start","go_end","declaration_sha256")) and
                left["disposition"]==right["disposition"]=="complete_checked_data_record" and len(left["fields"])==len(right["fields"]),
                "different actual complete original record identity")
        for lf,rf in zip(left["fields"],right["fields"]):
            require(lf["disposition"]==rf["disposition"]=="complete_checked_data" and
                    all(lf[k]==rf[k] for k in ("ordinal","go_name","go_type","rust_name")) and to_next(lf["rust_type"])==rf["rust_type"],
                    "different actual normalized shared record field ABI")
    for name,r in actual.items():
        nr=next_records[name];verify_pair(r,nr)
        for mutation in ("abi","omit","source"):
            forged=json.loads(json.dumps(nr))
            if mutation=="abi":forged["fields"][0]["rust_type"]="forged_type"
            elif mutation=="omit":forged["fields"][0]["disposition"]="omitted_nonobserved"
            else:forged["declaration_sha256"]="0"*64
            try:verify_pair(r,forged)
            except (ValueError,source.ProbeError):pass
            else:raise ValueError("unproved shared original record accepted: "+mutation)
    next_cut=next(r for r in next_frag["cuts"] if r["declaration"]["id"]=="go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne")
    require(next_cut["declaration"]==json.loads(physical(where/"retained/diagnostics.json"))["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]["declaration"] and
        next_cut["receiver"]["go_type"]==frag["receiver"]["go_type"]=="*"+leaf and
        next_cut["receiver"]["rust_type"]==to_next(frag["receiver"]["rust_type"]) and
        next_cut["params"]==frag["params"] and next_cut["results"]==frag["results"] and
        frag["runtime_assets"]==next_frag["runtime_assets"],"different actual original root and same live checked cut ABI/runtime")
    body=frag["rust_fragment"];trait=frag["cut_trait_rust"]
    carrier="#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n"
    require(trait.startswith(carrier) and next_frag["cut_trait_rust"].startswith(carrier) and
        trait.count(carrier)==1 and next_frag["cut_trait_rust"].count(carrier)==1,
        "different independently emitted private nilness-only carrier")
    def relocate(text):
        refs=re.findall(token,text);require(set(refs)<=set(names) and text.count("crate::go_memory_types::")==len(refs) and
            "crate::go_advance_types::" not in text and "crate::go_advance_cut_abi::" not in text,"different exact private generated module references")
        moved=text.replace("crate::go_memory_types::","crate::go_advance_types::").replace("crate::go_root_cut_abi::","crate::go_advance_cut_abi::")
        require(moved.replace("crate::go_advance_types::","crate::go_memory_types::").replace("crate::go_advance_cut_abi::","crate::go_root_cut_abi::")==text,
                "different actual private namespace inverse")
        return moved
    root=relocate(body);rest=trait[len(carrier):];moved=relocate(rest)
    alias="".join("pub use crate::go_memory_types::"+names[k]+" as "+k+";\n" for k in sorted(names))
    shared_trait="pub use crate::go_root_cut_abi::RootCutError;\n"+moved
    require(carrier+shared_trait.split("\n",1)[1].replace("crate::go_advance_types::","crate::go_memory_types::").replace("crate::go_advance_cut_abi::","crate::go_root_cut_abi::")==trait,
            "different exact identical-carrier trait inverse")
    for filename,raw in (("original-advance-root.rs",body),("original-advance-trait.rs",trait),("relocated-advance-root.rs",root),("relocated-advance-trait.rs",shared_trait),("checked-advance-record-aliases.rs",alias)):
        write(proof/filename,raw.encode())
    jsonfile(proof/"advance-shared-record-abi.json",{"records":actual,"next_records":{k:next_records[k] for k in actual},"aliases":names,
        "same_live_receiver":True,"private_nilness_carrier_reexport":True,"exact_namespace_inverse":True,"controls":["abi","omit","source"],
        "general_layout_authority":False,"error_identity_authority":False})
    def recheck():
        read.full_custody(advance_original,receipt)
        require(read.verify_selected_local_tree(advance_original,selection["local_source_pins"])==pins and
                sha(physical(archive))==read.ARCHIVE_SHA and sha(physical(compile_archive))==ADVANCE_COMPILE_ARCHIVE_SHA,
                "changed independently authenticated advanceOne source or compile evidence")
    return frag,root.encode(),shared_trait.encode(),alias.encode(),recheck

def verify_retained_ensure_operands(diagnostics,proof):
    # Independent exact original selected source role and ordered SSA
    # join, in addition to the checked Go proof and generated text.
    local=json.loads(physical(diagnostics))["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    expected={
        ("integer_comparison",5363,5372):("binary","==",[("size_formal",5363,5367),("integer_constant",5371,5372)]),
        ("descriptor_capacity",5400,5417):("cap",None,[("field_read",5404,5416)]),
        ("integer_comparison",5400,5424):("binary","<",[("descriptor_capacity",5400,5417),("size_formal",5420,5424)]),
        ("allocate_descriptor",5484,5502):("make",None,[("size_formal",5497,5501)]),
        ("resize_descriptor",5522,5541):("slice_view",None,[("field_read",5522,5534),("size_formal",5536,5540)])
    }
    def verify(actual):
        descriptor=actual["receiver_descriptor"]
        roles={(r["role"],r["source"]["go_start"],r["source"]["go_end"]):r for r in descriptor["rows"]}
        require(len(roles)==len(descriptor["rows"])==24,"different exact retained descriptor source roles")
        operations={(r["block"],r["index"]):r for r in actual["instruction_rows"]}
        require(len(operations)==len(actual["instruction_rows"])==24,"different complete actual descriptor physical operation census")
        for key,(opcode,token,args) in expected.items():
            row=roles[key];op=operations[(row["block"],row["instruction"])]
            wanted=[roles[a]["value"] for a in args]
            require(op["op"]==opcode and (token is None or op.get("token")==token) and op["inputs"]==wanted and op["results"]==[row["value"]],
                "different independently pinned original descriptor token and ordered source operands")
            for ref in args:
                previous=roles[ref]
                require(previous["block"]==row["block"] and previous["instruction"]<row["instruction"],"different actual ordered descriptor source operand producer")
            if opcode=="slice_view":require(op["bound_mask"]==2 and not op["places"],"different exact high-only descriptor slice operation")
        constant=roles[("integer_constant",5371,5372)]
        const=operations[(constant["block"],constant["instruction"])]
        require(const["op"]=="const" and const.get("scalar_constant")=="0" and const["results"]==[constant["value"]],"different independently pinned descriptor scalar zero")
    verify(local)
    for change in ("token","comparison_inputs","make_input","slice_inputs"):
        mutated=json.loads(json.dumps(local))
        rows=mutated["instruction_rows"]
        if change=="token":
            op=next(r for r in rows if r["op"]=="binary" and r.get("token")=="<");op["token"]=">"
        elif change=="comparison_inputs":
            op=next(r for r in rows if r["op"]=="binary" and r.get("token")=="<");op["inputs"].reverse()
        elif change=="make_input":
            op=next(r for r in rows if r["op"]=="make");op["inputs"]=[8]
        else:
            op=next(r for r in rows if r["op"]=="slice_view");op["inputs"].reverse()
        try:verify(mutated)
        except ValueError:pass
        else:raise ValueError("accepted same-typed copied descriptor token/operand receipt")
    verify(local)
    jsonfile(proof/"independent-ensure-descriptor-operands.json",{"actual_source_roles":len(local["receiver_descriptor"]["rows"]),
        "exact_compared_sites":len(expected),"copied_token_and_operand_controls_refused":4})

def retained_ensure_source(repo,original,archive,proof,next_frag):
    # Actual qualified standalone ensureScratch source verifier and its
    # separately pinned original source archive. No source translation.
    verifier=import_exact(repo/"scripts/verify/qualify-original-ensure-scratch-live.py","retained_ensure_source","7aba039331e470961f4d88105eba6851a000896d")
    root,types=verifier.retained_source(archive,original,proof)
    verify_retained_ensure_operands(proof/"retained-diagnostics.json",proof)
    receipt=json.loads(physical(proof/"retained-source.json"))["fragment"]
    require(sha(root)==verifier.RUST_SHA and sha(types)==verifier.TYPES_SHA and receipt["cut_trait"] is False and len(receipt["records"])==1,
            "different exact actual retained ensureScratch source and projection")
    memory=[asset for asset in next_frag["runtime_assets"] if asset["path"]=="go_memory.rs"]
    require(len(memory)==1 and memory[0]["sha256"]==verifier.MEMORY_SHA,"different exact shared ordinary Go memory runtime")
    row=receipt["records"][0]
    matches=[r for r in next_frag["records"] if r["go_type"]==row["go_type"]]
    require(len(matches)==1 and row["go_type"]=="treedb.dev/internal/tree.combinedLeafKeyState","different checked actual shared receiver nominal identity")
    actual=matches[0]
    for field in ("go_file","go_start","go_end","go_sha256","declaration_sha256","go_type"):
        require(actual[field]==row[field],"different exact same original shared receiver TypeSpec "+field)
    source.verify_independent_record_type(original,row)
    source.verify_independent_record_type(original,actual)
    roster=lambda x:[(r["ordinal"],r["go_name"],r["go_type"]) for r in x["fields"]]
    require(len(row["fields"])==19 and roster(row)==roster(actual),"different exact same original checked receiver field roster")
    projected=[r for r in row["fields"] if r["disposition"]!="omitted_nonobserved"]
    require([r["ordinal"] for r in projected]==[11,12] and all(actual["fields"][r["ordinal"]].get("rust_name")==r["rust_name"] and
            actual["fields"][r["ordinal"]].get("rust_type")==r["rust_type"] and actual["fields"][r["ordinal"]]["disposition"]!="omitted_nonobserved" for r in projected),
            "different actual shared projected scratch fields")
    old=("crate::go_memory_types::"+row["rust_name"]).encode()
    new=("crate::go_ensure_types::"+row["rust_name"]).encode()
    require(root.count(old)>0 and new not in root,"different actual original ensureScratch record references")
    relocated=root.replace(old,new)
    require(relocated.replace(new,old)==root and old not in relocated,"different exact inverse original ensureScratch relocation")
    alias=("pub type "+row["rust_name"]+" = crate::go_memory_types::"+actual["rust_name"]+";\n").encode()
    def recheck():
        require(sha(physical(archive))==verifier.ARCHIVE_SHA,"changed actual retained ensureScratch source archive")
        source_pin(original,old_source_commit,old_source_tree)
    old_source_commit,old_source_tree=verifier.old.ORIGINAL,verifier.old.ORIGINAL_TREE
    recheck()
    jsonfile(proof/"same-live-ensure-ABI.json",{"nominal_type":row["go_type"],"declaration_sha256":row["declaration_sha256"],"original_fields":roster(row),
        "projected_ordinals":[11,12],"same_live_record":actual["rust_name"],"original_rust_sha256":sha(root),"relocated_rust_sha256":sha(relocated),"alias_sha256":sha(alias)})
    return relocated,alias,recheck,verifier

def prepare_private_adapter(repo,original,frag,proof,setkey_symbol,advance_fragment):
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
        body="count(&NEXT_ADVANCES); let value=crate::advance_generated::"+advance_fragment["rust_symbol"]+"::<AdvanceCuts>(receiver,arg_0); assert!(value.2.is_nil()); value" if row is advance[0] else 'panic!("unsupported unentered private Next cut")'
        lines.append("    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret+" { "+body+" }")
    lines.append("}");values["CUT_IMPL"]="\n".join(lines)
    next_names={r["go_type"]:r["rust_name"] for r in frag["records"]}
    advance_aliases={r["rust_name"]:next_names[r["go_type"]] for r in advance_fragment["records"]}
    # Each implementation uses the actual generated trait's relocated
    # types, not a handwritten assumed receiver representation.
    def relocated(text):
        require(all(x in advance_aliases for x in re.findall(r"crate::go_memory_types::(Record_[0-9]+)\b",text)),"different actual cut alias")
        return text.replace("crate::go_memory_types::","crate::go_advance_types::").replace("crate::go_root_cut_abi::","crate::go_advance_cut_abi::")
    def ret(items):
        types=[relocated(x["rust_type"]) for x in items]
        return "()" if not types else types[0] if len(types)==1 else "("+", ".join(types)+")"
    lower={r["declaration"]["function"]:r for r in advance_fragment["cuts"]}
    require(set(lower)=={"getUint16LEAt","ensureScratch","setKey"} and [lower[x]["calls"] for x in ("getUint16LEAt","ensureScratch","setKey")]==[2,1,4],
            "different actual generated original advanceOne cut roster")
    signatures={"getUint16LEAt":(["[]byte","int"],["uint16"]), "ensureScratch":(["int"],["[]byte"]),
                "setKey":(["uint16","[]byte","byte","int","int","bool"],[])}
    bodies={"getUint16LEAt":"count(&GET16_CALLS); crate::get16_generated::s_1_g_getUint16LEAt(arg_0,arg_1)",
            "ensureScratch":"count(&ENSURE_CALLS); crate::ensure_generated::s_1_g_ensureScratch(receiver,arg_0)",
            "setKey":"count(&SETKEY_CALLS); crate::setkey_generated::"+setkey_symbol+"(receiver,arg_0,arg_1,arg_2,arg_3,arg_4,arg_5)"}
    out=["impl crate::go_advance_cut_abi::RootCuts for AdvanceCuts {"]
    for name,row in lower.items():
        a,b=signatures[name]
        if name=="getUint16LEAt":
            require([r["rust_type"] for r in row["params"]]==["crate::go_memory::Slice<u8>","i64"] and [r["rust_type"] for r in row["results"]]==["u16"],"different actual generated Get16 Rust cut ABI")
        require([x["go_type"] for x in row["params"]]==a and [x["go_type"] for x in row["results"]]==b and
                (not row.get("receiver") if name=="getUint16LEAt" else row["receiver"]["go_type"]=="*treedb.dev/internal/tree.combinedLeafKeyState"),
                "different actual selected typed advanceOne primitive/setKey ABI")
        args=(["receiver: "+relocated(row["receiver"]["rust_type"])] if row.get("receiver") else [])+[f"arg_{i}: "+relocated(x["rust_type"]) for i,x in enumerate(row["params"])]
        out.append("    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret(row["results"])+" { "+bodies[name]+" }")
    err=advance_fragment["error_read_cuts"]
    require(len(err)==1 and err[0]["calls"]==4 and err[0]["result"]["go_type"]=="error","different exact unentered independent error-read cut")
    out.append("    fn "+err[0]["rust_name"]+"() -> "+relocated(err[0]["result"]["rust_type"])+" { panic!(\"unsupported unentered private advanceOne error read\") }")
    out.append("}");values["ADVANCE_CUT_IMPL"]="\n".join(out)
    template=tracked(repo,FIXTURE+"rust_next_adapter.template.rs").decode()
    def substitute(match):
        token=match.group(1)
        require(token in values,"actual source projection lacks hand adapter field "+token)
        return values[token]
    adapter=re.sub(r"@([A-Z][A-Za-z0-9_]*)@",substitute,template).encode()
    require(b"@" not in adapter and b"::<AdvanceCuts>(receiver,arg_0)" in adapter and adapter.count(b"unsupported unentered private Next cut")==3,
        "different exact bounded hand adapter selection")
    # The script has one intentionally explicit independent successful
    # cut; other selected source ABI methods remain unentered/refused.
    write(proof/"materialized-hand-adapter.rs",adapter)
    jsonfile(proof/"hand-adapter-authority.json",{"source_template":pin(template.encode()),"actual_materialized":pin(adapter),
        "generated_successful_next_cut":advance[0]["declaration"],"generated_setkey":setkey_symbol,"generated_get16":"s_1_g_getUint16LEAt","generated_ensureScratch":"s_1_g_ensureScratch","hand_advance_primitives":[],"error_read_unentered":True,"unsupported_cuts":[r["declaration"]["id"] for r in cuts if r is not advance[0]],
        "root_control_generated":True,"full_go_layout":False,"source_error_identity":False})
    return adapter

def build_and_run(repo,original,minlz,work,db,proof,frag,native_stderr,joined_setkey,joined_advance,get16_body,joined_ensure):
    setkey_symbol,setkey_body,setkey_alias,setkey_recheck=joined_setkey
    advance_fragment,advance_body,advance_trait,advance_alias,advance_recheck=joined_advance
    ensure_body,ensure_alias,ensure_recheck,ensure_verifier=joined_ensure
    setkey_recheck();advance_recheck();ensure_recheck()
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
    require(sha(get16_body)=="22ae852b9286679565ecc60874900595ff447fe6ac2d4d16e993df2bee223064","different actual retained original Get16 bytes")
    exact["get16_generated.rs"]=get16_body
    exact["ensure_generated.rs"]=ensure_body
    exact["go_ensure_types.rs"]=ensure_alias
    exact["advance_generated.rs"]=advance_body
    exact["go_advance_cut_abi.rs"]=advance_trait
    exact["go_advance_types.rs"]=advance_alias
    exact["next_adapter.rs"]=prepare_private_adapter(repo,original,frag,proof,setkey_symbol,advance_fragment)
    main=b'#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\n'
    for filename in sorted(exact):main+=("mod "+Path(filename).stem+";\n").encode()
    main+=b'fn main(){let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);let reader=reader::Reader::open(std::path::Path::new(&args[1]),reader::OpenOptions::default()).expect("checked root");next_adapter::run(&reader);}\n'
    exact["main.rs"]=main
    for name,raw in exact.items():write(src/name,raw)
    paths={src/name for name in exact}
    require(len(paths)==22 and all(p.resolve(strict=True)==p and p.is_file() for p in paths),"different actual new original root linked source roster")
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
        all_linked=parser.bound_dependency_sources(dep,dependency,binary,crate)
        require(paths=={path for path in all_linked if path.is_relative_to(src)},"different exact linked root generated/hand/runtime source roster")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual linked Rust source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE);setkey_recheck();advance_recheck();ensure_recheck()
        run(proof,"rust-"+mode+"-next",[binary,db],crate,env,timeout=60,expect=(b"",native_stderr))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE);setkey_recheck();advance_recheck();ensure_recheck()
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
    require(len(lines)>=17 and len(lines)<=29 and (len(lines)-1)%4==0,"different actual selected restart observation census")
    start_match=re.fullmatch(rb"index (\d+) key=([0-9a-f]+) leafkey=([0-9a-f]+) root=9 stack=2/16/\d+ ref=.*",lines[0])
    require(start_match is not None,"different actual native selected initial restart snapshot")
    start=int(start_match.group(1))
    require(60<=start<=63 and (len(lines)-1)//4==67-start,"different measured actual restart corridor")
    keys=[]
    for n,index in enumerate(range(start,67)):
        row=lines[n*4];match=re.match(rb"index (\d+) key=([0-9a-f]+) leafkey=([0-9a-f]+) root=9 stack=2/16/(\d+) ref=",row)
        require(match is not None and int(match.group(1))==index==int(match.group(4)) and match.group(2)==match.group(3),
            "different actual native live current/leaf key and stack position")
        k=bytes.fromhex(match.group(2).decode())
        require(len(k)==10 and (k==b"alpha/0062" if n==0 else k>keys[-1]),"different actual ordered selected key")
        keys.append(k)
        leaf=lines[n*4+1]
        require(leaf.startswith(b"leaf "+str(index).encode()+b"/160 layout=") and
            (index!=64 or b" state=true/true/true/false/false flags=" in leaf) and
            (index!=65 or b" state=true/true/true/true/false flags=" in leaf) and
            lines[n*4+2].startswith(b"iterator true/"+(b"false" if n==0 else b"true")+b"/false/false/true/true ptr=") and
            re.fullmatch(rb"alias true/true/true len=10 caps=([0-9]+)/([0-9]+)/([0-9]+)",lines[n*4+3]) is not None,"different actual native restart or live alias observation")
        caps=tuple(int(x) for x in lines[n*4+3].split(b"caps=",1)[1].split(b"/"))
        require(len(caps)==3 and all(x>=10 for x in caps) and caps[0]==caps[2],"different actual numeric native live descriptor/backing capacities")
    require(lines[-1]==b"saved "+b" ".join(k.hex().encode() for k in keys),"different actual independently saved owned keys")
    return stderr

def native_environment(original,work,proof,go):
    private=work/"native-profile";private.mkdir()
    for name in ("home","gopath","gocache","gomodcache","tmp"):(private/name).mkdir()
    env={"PATH":os.environ["PATH"],"HOME":str(private/"home"),"GOPATH":str(private/"gopath"),
         "GOCACHE":str(private/"gocache"),"GOMODCACHE":str(private/"gomodcache"),"TMPDIR":str(private/"tmp"),"GOTMPDIR":str(private/"tmp"),
         "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0",
         "GOTOOLCHAIN":"local","GOTELEMETRY":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"",
         "GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    keys=["GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOWORK","GOENV"]
    raw=run(proof,"fresh-native-profile",shared.verified_tool_command(go,"env","-json",*keys),original,env)
    profile=json.loads(raw)
    require(profile=={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local",
        "GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""},"different actual native cache-only toolchain profile")
    setup=dict(env,GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
    downloaded=run(proof,"fresh-native-module-cache",shared.verified_tool_command(go,"mod","download","-json"),original,setup,timeout=900)
    allowed={tuple(line.split()) for line in physical(original/"go.sum").decode().splitlines()}
    receipts=[]
    for row in source.stream_json(downloaded):
        path,version=row.get("Path"),row.get("Version")
        require(isinstance(path,str) and isinstance(version,str) and not row.get("Error"),"different actual fresh native module receipt")
        for what,field,ver in (("Zip","Sum",version),("GoMod","GoModSum",version+"/go.mod")):
            if row.get(what) or row.get(field):require((path,ver,row.get(field)) in allowed,"different fresh native pinned module checksum")
        receipts.append({"path":path,"version":version,"sum":row.get("Sum",""),"go_mod_sum":row.get("GoModSum","")})
    require(receipts,"missing fresh native module cache rows")
    jsonfile(proof/"fresh-native-module-custody.json",receipts);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    return env

def verify_retained_get16_operands(body,diagnostics,proof):
    typed=json.loads(physical(diagnostics))
    local=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    frag=local["fragment"]["primitive_read_receipt"]
    rows=frag["primitive_read_proof"]["reads"]
    instructions=local["instruction_rows"]
    points={value:op for op in instructions for value in op["results"]}
    require(len(points)==sum(len(op["results"]) for op in instructions),"different independent Get16 SSA producer census")
    values={row["id"]:row for row in local["value_rows"]}
    shifts=[op for op in instructions if op["op"]=="binary" and op.get("token")=="<<"]
    require(len(shifts)==1 and len(shifts[0]["inputs"])==2,"different actual Get16 source shift")
    count=shifts[0]["inputs"][1]
    def const_line(value,want):
        op=points[value]
        require(op["op"]=="const" and op.get("scalar_constant")==str(want) and values[value]["type"] in ("int","untyped int"),"different actual typed Get16 integer constant")
        return f"t_{value} = ({want}i64);"
    count_line=const_line(count,8)
    additions=[]
    for row in (rows[0],rows[2]):
        value=row["index"];op=points[value]
        require(op["op"]=="binary" and op.get("token")=="+" and len(op["inputs"])==2 and values[value]["type"]=="int","different actual source index addition")
        left,right=op["inputs"];constant=const_line(right,1)
        additions.append((value,left,right,constant,f"t_{value} = t_{left}.wrapping_add(t_{right});",row["value"]))
    require(len({x[0] for x in additions})==2,"different complete Get16 addition roster")
    def verify(raw,digest):
        require(sha(raw)==digest,"different exact Get16 emitted raw source digest")
        lines=[line.strip() for line in raw.decode().splitlines() if line.strip()]
        def definition(value,line):
            matches=[j for j,x in enumerate(lines) if x.startswith(f"t_{value} = ")]
            require(len(matches)==1 and lines[matches[0]]==line,"different unique actual Get16 emitted operand definition")
            return matches[0]
        count_at=definition(count,count_line)
        shifted=shifts[0]["results"][0]
        shift_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{shifted} = ")]
        require(len(shift_at)==1 and count_at<shift_at[0],"different actual shift operand definition/use order")
        for value,left,right,constant,addition,result in additions:
            left_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{left} = ")]
            read_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{result} = ")]
            require(len(left_at)==len(read_at)==1 and left_at[0]<definition(right,constant)<definition(value,addition)<read_at[0],
                "different actual index operand definition/use order")
    require(body==frag["rust_fragment"].encode(),"different retained Get16 fragment for independent operand proof")
    verify(body,frag["rust_sha256"])
    mutations=[(count_line,count_line.replace("8i64","7i64"))]+[(row[4],row[4].replace(".wrapping_add(",".wrapping_sub(")) for row in additions]
    for original,changed in mutations:
        require(body.count(original.encode())==1 and original!=changed,"different exact copied Get16 operand mutation oracle")
        mutated=body.replace(original.encode(),changed.encode(),1)
        try:verify(mutated,sha(mutated))
        except ValueError:pass
        else:raise ValueError("accepted recomputed emitted Get16 wrong arithmetic operand")
    verify(body,frag["rust_sha256"])
    jsonfile(proof/"independent-get16-emitted-operands.json",{"source_sha256":frag["rust_sha256"],"shift_count":count,"index_additions":[row[0] for row in additions],"recomputed_mutations_refused":3})

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("repo","original","minlz","writer","work","go-tool","prior-compose","prior-source-archive","setkey-repo","setkey-original","advance-original","advance-source-archive","advance-compile-archive","get16-original","get16-source-archive","ensure-repo","ensure-original","ensure-source-archive"):
        ap.add_argument("--"+n,type=Path,required=True)
    a=ap.parse_args();repo,original,minlz=a.repo,a.original,a.minlz
    for path in (repo,original,minlz,a.prior_compose,a.setkey_repo,a.setkey_original,a.advance_original,a.get16_original,a.ensure_repo,a.ensure_original):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different exact source directory")
    for path in (a.prior_source_archive,a.advance_source_archive,a.advance_compile_archive,a.get16_source_archive,a.ensure_source_archive,a.writer,a.go_tool):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different actual selected physical file")
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh private runtime path")
    work.mkdir();proof=work/"proof";proof.mkdir()
    frag,joined_setkey=retained_next_setkey(a.prior_compose,original,a.setkey_repo,a.setkey_original,a.prior_source_archive,work,proof)
    joined_advance=retained_advance(repo,a.advance_original,a.advance_source_archive,a.advance_compile_archive,work,proof,frag)
    require(sha(physical(a.prior_source_archive))==PRIOR_ARCHIVE_SHA,"changed exact retained Next and SetKey archive")
    get16=import_exact(repo/"scripts/verify/qualify-original-get16-live.py","retained_new_get16_source","a6092b50ab134650eb1baab78401f57602c3f3a6")
    get16_proof=proof/"get16-source";get16_proof.mkdir()
    get16_body=get16.retained_source(a.get16_source_archive,a.get16_original,get16_proof)
    verify_retained_get16_operands(get16_body,get16_proof/"retained-diagnostics.json",get16_proof)
    ensure_proof=proof/"ensure-source";ensure_proof.mkdir()
    joined_ensure=retained_ensure_source(a.ensure_repo,a.ensure_original,a.ensure_source_archive,ensure_proof,frag)
    db=work/"db";old.restore_db(a.writer,db,proof)
    go=a.go_tool;native.check_snapshot_inputs();shared.check_dependency_and_tool_paths()
    env=native_environment(original,work,proof,go)
    observer=tracked(repo,FIXTURE+"native_next_observer.go.txt")
    prior_observer=tracked(a.prior_compose,"testdata/typed_ir/treedb_original_iterator_setkey_live/native_next_observer.go.txt","8d827b2b641eb4cedf3dfebafefcaaef0c4c3c9c")
    expected_observer=prior_observer.replace(b"(bool,bool,bool,int)",b"(bool,bool,bool,int,int,int,int)",1)
    expected_observer=expected_observer.replace(b"return false,false,false,len(s.key)",b"return false,false,false,len(s.key),cap(s.key),cap(it.currKey),cap(backing)",1)
    expected_observer=expected_observer.replace(b"cap(s.key)==cap(backing),len(s.key)",b"cap(s.key)==cap(backing),len(s.key),cap(s.key),cap(it.currKey),cap(backing)",1)
    require(observer==expected_observer,"different exact independently selected numeric live descriptor observer extension")
    native_pin=native.native_snapshot_probe(repo,original,work,db,proof,env,go,fixture=FIXTURE,native="native_next_probe.go",module="treedb.dev/advance-one-restart-witness",
         binary_name="native-original-next",expected=None,tag="native-original-next",observer=("internal/tree/zz_rusty_gopher_next_witness.go",observer))
    expected=verify_native_output(physical(proof/"native-original-next.stdout"),physical(proof/"native-original-next.stderr"))
    print("ACTUAL NATIVE ORIGINAL FOURTH RESTART:\n"+expected.decode(),end="",flush=True)
    results=build_and_run(repo,original,minlz,work,db,proof,frag,expected,joined_setkey,joined_advance,get16_body,joined_ensure)
    require(sha(physical(a.prior_source_archive))==PRIOR_ARCHIVE_SHA and sha(physical(a.get16_source_archive))==get16.ARCHIVE_SHA,"changed actual prior Next/SetKey/Get16 source archives")
    for mode in ("debug","release"):
        print("ACTUAL "+mode+" ORIGINAL FOURTH RESTART:\n"+physical(proof/("rust-"+mode+"-next.stderr")).decode(),end="",flush=True)
    moves=(len(expected.splitlines())-1)//4-1
    result={"status":"PASS","native_binary":native_pin,"rust":results,"next_source_pins":SOURCE_PINS,"advance_source_pins":ADVANCE_SOURCE_PINS,
         "observations":expected.decode(),"actual_generated_methods":["Iterator.Next","combinedLeafKeyState.advanceOne","combinedLeafKeyState.setKey","getUint16LEAt","combinedLeafKeyState.ensureScratch"],
         "same_live_checked_record_and_memory":True,"numeric_leaf_current_backing_capacity_compared":True,"get16_source_sha256":get16.RUST_SHA,"ensure_source_sha256":joined_ensure[3].RUST_SHA,"selected_fourth_restart_crossing":64,"native_source_immutable_git_snapshot":True,"source_observer_read_only":True,
         "selected_storage_root_precondition":[9,0x9083],"generated_root_traversal":False,
         "rust_asserted_cut_counts":{"generated_advanceOne":moves,"generated_setKey":moves,"generated_getUint16LEAt":2*moves,"generated_ensureScratch":1},
         "native_cut_counts_observed":False,"independent_error_read_cut_unentered":True,"other_three_next_cuts_unentered":True,
         "prior_source_translation_replayed":False,"old_writer_or_application_executed":False,
         "full_go_layout":False,"general_next_authority":False,"source_error_identity":False,"no_borrow_or_after_close_claim":True}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL GENERATED NEXT ADVANCEONE SETKEY FOURTH RESTART "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
