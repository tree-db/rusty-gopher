#!/usr/bin/env python3
"""Reverify the actual retained original root-record Rust positive proof.

This path is only a report/custody rejoin for the exact compiler source tree
and exact actual first successful Rust qualification. It does not extract or
run the historical compiler or either native/Rust executable, a compiler
toolchain, Cargo, or any Go application. The separate fresh and retained
translation-to-Rust qualification scripts remain available.
"""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import stat
import types
import zipfile

P="treedb-root-record-rust-proof/"
N="tree-db-root-record-native-proof/"
ARTIFACT=(12450438,"63aeec44d1badc4c3d6c0c4138d403590108542804285cbee13dfb6d3bcef6c4")
LEDGER_SHA="28812380ceb985a947e9263df52ee52126ce7cc1192f1216380c474e4bfc617e"
PRIOR_LEDGER_SHA="1539a284e5c03236282caf4be6a97e2df9d793ca303a134e92f205a74057fd0c"
ACTUAL_HEAD="62a151ae9ba0fe836b079dc6e499f906865525aa"
ACTUAL_TREE="c5978484bf9003f7f3bc74e8925baf78ce162f1e"
COMPILER_TREE="60e263bff839779ee470a78f07ae14bb3ce6ea8a"
ACTUAL_COUNT=261
ACTUAL_EXPANDED=92924801
NATIVE_STDERR="b1d47d38a585bab7502b36dccbc65605dc451138b3c8c42f9df80c586d6614bc"
NATIVE_BINARY="a4fb66834613e3075dbff3cd3a7ea4066c81b92906967003b71605f550e01fc7"
SOURCE_SNAPSHOT="7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
FINAL_MANIFEST="da3717fa88f7f69f72984bea55e1bd07399252af03b5c3cede5ea025de31b30e"
CAPSULE_RECEIPT="4301b8a68621250869f7b0db4f434cf56cddfb8356984ef7aec8a8f1e489034c"
AUTHOR_SHA="c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
CHECKER_SHA="ed92e2956483c12f120a25ca758a56f63cd7a8237bf76ec96d8dbddd00e4ed81"
HISTORICAL_ROOT=Path("/home/runner/work/_temp/treedb-root-record-rust-proof")
TARGET="x86_64-unknown-linux-gnu"

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def canonical_pairs(pairs):
    out={}
    for key,value in pairs:
        req(key not in out,"duplicate JSON key in retained evidence")
        out[key]=value
    return out

def doc(raw):
    return json.loads(raw,object_pairs_hook=canonical_pairs)

def raw_file(path,size=None,digest=None):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "noncanonical retained source proof input")
    data=path.read_bytes()
    req((size is None or len(data)==size) and (digest is None or sha(data)==digest),"different exact retained input bytes")
    return data

def pure_module(path,digest,name):
    raw=raw_file(path,digest=digest)
    result=types.ModuleType(name);result.__file__=str(path)
    exec(compile(raw,str(path),"exec"),result.__dict__)
    return result

def safe_rel(name):
    req(isinstance(name,str) and name and not name.startswith("/") and "\\" not in name
        and all(x not in ("",".","..") for x in name.split("/")),"noncanonical retained path")
    return name

def read_pins(rows):
    out={}
    for name,size,digest,mode in rows:
        req(name==safe_rel(name) and name not in out and (name.startswith(P) or name.startswith(N))
            and type(size) is int and 0<=size<=128*1024*1024 and isinstance(digest,str) and len(digest)==64
            and all(ch in "0123456789abcdef" for ch in digest)
            and mode in ("0o100444","0o100644","0o100755"),"different exact historical member pin")
        out[name]=(size,digest,mode)
    return out

def retained_archive(artifact,pins):
    raw_file(artifact,*ARTIFACT)
    files={};expanded=0
    with zipfile.ZipFile(artifact) as z:
        infos=z.infolist()
        req(len(infos)==ACTUAL_COUNT,"different exact positive archive member count")
        for info in infos:
            name=safe_rel(info.filename)
            req(info.orig_filename==name and name in pins and name not in files and not info.is_dir()
                and not (info.flag_bits&1) and stat.S_IFMT(info.external_attr>>16)==stat.S_IFREG,
                "different exact regular retained positive member")
            size,digest,mode=pins[name]
            req(info.file_size==size and oct(info.external_attr>>16)==mode,
                "different historical retained positive size/mode")
            expanded+=size
            req(expanded<=ACTUAL_EXPANDED,"different retained positive expanded bound")
            data=z.read(info)
            req(len(data)==size and sha(data)==digest,"different retained physical positive member: "+name)
            files[name]=data
    req(set(files)==set(pins) and expanded==ACTUAL_EXPANDED,"different complete retained positive archive roster")
    return files

def strip_group(files,prefix):
    return {name[len(prefix):]:[len(raw),sha(raw)] for name,raw in files.items() if name.startswith(prefix)}

def rejoin_depinfo(author,files,mode,result,emission,generated,locked):
    raw=files[P+mode+"-sources.d"]
    record=doc(files[P+mode+"-actual-source-prerequisites.json"])
    build=files[P+mode+"-build.stdout"]
    exe=Path(result["rust"][mode]["binary"]["path"])
    expected_exe=HISTORICAL_ROOT/"target"/TARGET/mode/"go2rust-output"
    req(exe==expected_exe and record["dependency_sha256"]==sha(raw) and record["actual_build_json_sha256"]==sha(build),
        "different actual prior Cargo executable and source prerequisites receipt")
    base=HISTORICAL_ROOT/"generated"
    paths=author.bound_dependency_sources(raw,exe.with_suffix(".d"),exe,base)
    lhs,sep,rhs=raw.decode("utf-8")[:-1].partition(": ")
    tokens=author.cargo_dependency_words(rhs)
    rows=record["files"]
    req(sep and len(paths)==len(tokens)==len(rows)==51
        and [row["token"] for row in rows]==tokens
        and len(set(tokens))==len(tokens),"different complete ordered historical Cargo depinfo tokens")
    observed=set();generated_paths=set()
    for row in rows:
        rel=safe_rel(row["path"]);kind=row["kind"];token=Path(row["token"])
        physical=token if token.is_absolute() else base/token
        req(physical in paths and physical not in observed,"different historical physical Cargo source path")
        observed.add(physical)
        pin=[row["bytes"],row["sha256"]]
        if kind=="generated":
            req(row["owner"]=="go2rust-output" and physical==base/rel and generated[rel]==pin,
                "different historical generated Rust prerequisite")
            generated_paths.add(rel)
        elif kind=="locked_vendor":
            source=locked["vendor"][rel]
            req(physical==HISTORICAL_ROOT/"locked-sha-source/vendor"/rel
                and [source["bytes"],source["sha256"]]==pin,
                "different historical locked vendor prerequisite receipt")
        elif kind=="actual_build_script_output":
            raw_output=files[P+mode+"-build-script-content/"+row["sha256"]]
            req(physical==HISTORICAL_ROOT/"target"/rel and [len(raw_output),sha(raw_output)]==pin,
                "different retained actual build-script output source")
        else:raise ValueError("unknown actual historical Rust source prerequisite kind")
    req(observed==paths and set(emission["required_linked_rust_sources"]).issubset(generated_paths),
        "different actual generated/manual Rust source closure")
    return len(paths),len(generated_paths)

def verify(repository,artifact,out):
    assets=repository/"testdata/typed_ir/treedb_page_root_record_native/proof"
    ledger=doc(raw_file(assets/"actual-877-first-rust-positive-members.json",digest=LEDGER_SHA))
    previous=doc(raw_file(assets/"actual-877-fourth-translation-members.json",digest=PRIOR_LEDGER_SHA))
    req(ledger["schema"]=="treedb-original597-root-record-retained-first-rust-positive-members/v1"
        and ledger["github_repository"]=="tree-db/rusty-gopher" and ledger["checkout"]==ACTUAL_HEAD
        and ledger["tree"]==ACTUAL_TREE and ledger["compiler_tree"]==COMPILER_TREE
        and ledger["workflow_run"]==51681062615 and ledger["job"]==159756352511
        and ledger["artifact"]==17806996685 and (ledger["artifact_bytes"],ledger["artifact_sha256"])==ARTIFACT
        and ledger["regular_members"]==ACTUAL_COUNT and ledger["expanded_bytes"]==ACTUAL_EXPANDED
        and ledger["generated_files"]==ledger["repeat_files"]==63 and ledger["native_members"]==30
        and ledger["all_generated_repeat_exact_previous"] is True and ledger["all_native_exact_previous"] is True,
        "different actual independently authenticated positive proof")
    pins=read_pins(ledger["members"])
    old_pins=read_pins(previous["members"])
    req(len(pins)==ACTUAL_COUNT and sum(p[0] for p in pins.values())==ACTUAL_EXPANDED
        and previous["compiler_tree"]==COMPILER_TREE and previous["checkout"]=="722c7a9f72f1c0d4cd65e577a02831b4950e3013",
        "different retained first positive and exact previous translation custody")
    files=retained_archive(artifact,pins)
    for name,pin in pins.items():
        if name.startswith((P+"generated/",P+"repeat/",N)):
            req(name in old_pins and old_pins[name][:2]==pin[:2],
                "changed actual prior translation or native evidence bytes")
    req(P+"STOP.json" not in files and P+"go2rust" not in files,
        "retained current positive must not contain a current failure or compiler executable")
    generated=strip_group(files,P+"generated/")
    repeat=strip_group(files,P+"repeat/")
    req(len(generated)==63 and generated==repeat and len(strip_group(files,N))==30
        and doc(files[P+"GENERATED-SNAPSHOT.json"])=={name:pin[1] for name,pin in generated.items()},
        "different deterministic actual generated source snapshot")
    result=doc(files[P+"RESULT.json"])
    req(result["schema"]=="treedb-original597-root-record-go-free-rust-positive/v1" and result["status"]=="PASS"
        and result["historical_compiler_tree"]==COMPILER_TREE and result["native_binary_sha256"]==NATIVE_BINARY
        and result["source_snapshot_sha256"]==SOURCE_SNAPSHOT and result["final_manifest_sha256"]==FINAL_MANIFEST
        and result["capsule_receipt_sha256"]==CAPSULE_RECEIPT and result["original_candidates_accepted"]==2
        and result["native_source_rows"]==168 and result["ordinary_native_expected_bytes_equal"] is True
        and result["repeated_generated_source_byte_identical"] is True and result["selected_go_source_hidden"] is True
        and all(result[k] is False for k in ("native_reader_reexecution","native_writer_reexecution",
            "historical_translation_reexecuted","compiler_executable_materialized","new_source_acquisition",
            "go_on_rust_path","database_open","root_closure_validation","node_traversal","selected_root_claim")),
        "different retained actual root-record Rust result scope")
    req(sha(files[N+"reader-proof/native.bin"])==NATIVE_BINARY and
        sha(files[N+"reader-proof/source.json"])==SOURCE_SNAPSHOT and
        sha(files[P+"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json"])==FINAL_MANIFEST and
        sha(files[P+"generated/go2rust-dependency-capsules.json"])==CAPSULE_RECEIPT,
        "different actual native/source/final generated manifest identity")
    source=doc(files[N+"reader-proof/source.json"])
    mapping=doc(files[P+"generated/go2rust-manifest.json"])
    common=doc(files[P+"generated/go2rust-typed-ir.json"])
    emission=doc(files[P+"INDEPENDENT-ROOT-RECORD-EMISSION.json"])
    capsule=doc(files[P+"generated/go2rust-dependency-capsules.json"])
    req(len(source["packages"])==168 and capsule["actual_linked_init_evidence"]==doc(files[N+"reader-proof/linked-native-init.stdout"])
        and emission["schema"]=="treedb-root-record-emitted-physical-receipt/v1" and emission["application_run"] is False
        and emission["native_replay"] is False and emission["typed_ir"]==common
        and common["backend"]=="typed-ir" and common["legacy_fallback"] is False
        and (common["files"],common["functions"],common["blocks"],common["operations"])==(14,27,297,1847)
        and emission["actual_linked_native_groups"]==61 and emission["actual_explicit_omitted_native_groups"]==56
        and len(capsule["actual_linked_task_order"])==61 and len(mapping["files"])==14
        and mapping["not_selected"]==emission["explicit_source_only_original_go_files"],
        "different actual retained original source and generic IR physical evidence")
    root=PurePosixPath(source["root"]);source_files={}
    for owner in source["packages"]:
        for file in owner["files"]:
            path=PurePosixPath(file["physical"])
            if file["role"]=="go" and path.is_relative_to(root):
                rel=path.relative_to(root).as_posix()
                req(rel not in source_files,"duplicate physical original source counterpart")
                source_files[rel]=(owner["path"],file["sha256"])
    for row in mapping["files"]:
        name=safe_rel(row["go"]);rust=safe_rel(row["rust"])
        req(source_files[name]==(row["package"],row["sha256"]) and rust=="src/go/"+name[:-3]+".rs"
            and rust in generated,"different retained physical original Go counterpart")
    startup=capsule["represented_startup_actions"]
    req(startup==emission["represented_startup_actions"] and len(startup)==13
        and capsule["root_rust"]=="src/main.rs","different actual retained startup representation")
    root_rust=files[P+"generated/src/main.rs"]
    end=None
    for action in startup:
        begin,finish=action["rust_start"],action["rust_end"]
        req(0<=begin<finish<=len(root_rust) and (end is None or begin==end)
            and sha(root_rust[begin:finish])==action["rust_sha256"],"different retained physical startup bytes")
        end=finish
    op_sites=capsule["emitted_operation_sites"]
    counts=Counter(row["role"] for row in op_sites)
    req(len(op_sites)==171 and dict(counts)==emission["actual_physical_operation_role_counts"],
        "different actual selected operation census")
    ends={}
    for row in sorted(op_sites,key=lambda x:(x["rust_file"],x["rust_start"])):
        path=safe_rel(row["rust_file"]);raw=files[P+"generated/"+path]
        begin,finish=row["rust_start"],row["rust_end"]
        req(ends.get(path,0)<=begin<finish<=len(raw) and sha(raw[begin:finish])==row["rust_sha256"],
            "different actual retained operation physical Rust bytes")
        ends[path]=finish
    resource=files[P+"generated/go2rust-manual-resources.json"]
    req(sha(resource)==capsule["resource_receipt_sha256"] and len(doc(resource)["operations"])==5
        and emission["manual_page_bodies"]==["DecodeHeader"] and emission["manual_page_initializers"]==["nativeLittleEndian"],
        "different bounded original handwritten resource/page ownership")
    for row in capsule["resource_assets"]+capsule["runtime_assets"]+capsule["cargo_assets"]:
        req(generated[row["path"]]==[row["bytes"],row["sha256"]],"different actual linked resource/runtime/Cargo bytes")
    helpers=repository/"scripts/verify"
    checker=pure_module(helpers/"verify-treedb-root-record-native-transcript.py",CHECKER_SHA,"retained_original_transcript_checker")
    author=pure_module(helpers/"verify-typed-ir.py",AUTHOR_SHA,"retained_pure_depinfo_parser")
    native_stdout=files[N+"reader-proof/native-reference.stdout"]
    native_stderr=files[N+"reader-proof/native-reference.stderr"]
    index=files[N+"oracle-input/index.db"]
    prior_meta=files[N+"freeze/prior-meta/reader-proof/native-reference.stderr"]
    req(native_stdout==files[N+"reader-proof/process.stdout"]==b"" and
        native_stderr==files[N+"reader-proof/process.stderr"] and len(native_stderr)==1816 and sha(native_stderr)==NATIVE_STDERR
        and len(index)==262144 and sha(index)=="d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931",
        "different exact prior native output and immutable frozen index")
    observed=checker.verify(index,prior_meta,native_stdout,native_stderr)
    custody=doc(files[P+"ACTUAL-PRIOR-ROOT-RECORD-CUSTODY.json"])
    req(observed==custody["actual_prior_candidate_observation"] and observed["accepted_record_candidates"]==2
        and observed["pager_closed"] is True and observed["selected_root_claim"] is False,
        "different actual original candidate record transcript proof")
    locked=doc(files[P+"locked-sha-source/SHA256-LOCKED-SOURCES.json"])
    resolution=doc(files[P+"GENERATED-LOCKED-TARGET.json"])
    tools=doc(files[P+"RUST-TOOL-CUSTODY.json"])
    req(sha(files[P+"locked-sha-source/SHA256-LOCKED-SOURCES.json"])==result["rust_source_sha256"]==resolution["source_sha256"]
        and sha(files[P+"locked-sha-source/SHA256-LOCKED-TARGET.json"])==result["rust_target_sha256"]==resolution["target_sha256"]
        and resolution["target"]==TARGET and tools["go_on_rust_path"] is False
        and tools["original_go_toolchain_and_source_available_at_original_path"] is False
        and tools["build_env"]["CARGO_NET_OFFLINE"]=="true",
        "different actual stable locked Go-free Rust tool/target custody")
    reports={}
    for mode in ("debug","release"):
        rust_result=result["rust"][mode];binary=files[P+mode+"-go2rust-output"]
        req([len(binary),sha(binary)]==[rust_result["binary"]["bytes"],rust_result["binary"]["sha256"]]
            and rust_result["status"]==0 and rust_result["original_candidates_accepted"]==2
            and rust_result["prerequisites"]==51,"different actual retained Rust executable")
        for phase in ("build","run"):
            name=mode+"-"+phase
            status=doc(files[P+name+".status.json"])
            req(status=={"exit":0,"stdout_sha256":sha(files[P+name+".stdout"]),"stderr_sha256":sha(files[P+name+".stderr"])},
                "different actual retained Rust "+phase+" process receipt")
        stdout,stderr=files[P+mode+"-run.stdout"],files[P+mode+"-run.stderr"]
        req((stdout,stderr)==(native_stdout,native_stderr) and checker.verify(index,prior_meta,stdout,stderr)==observed
            and rust_result["stdout_sha256"]==sha(stdout) and rust_result["stderr_sha256"]==sha(stderr),
            "different actual Go-free Rust candidate bytes")
        count,local_count=rejoin_depinfo(author,files,mode,result,emission,generated,locked)
        reports[mode]={"actual_status":0,"binary_sha256":sha(binary),"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
            "actual_observed_candidates":2,"rechecked_cargo_depinfo_tokens":count,"linked_generated_sources":local_count}
    raw_file(artifact,*ARTIFACT)
    req(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not os.path.lexists(out),
        "expected fresh retained-only qualification report")
    receipt={"schema":"treedb-original597-root-record-retained-positive-reverification/v1","status":"PASS",
        "actual_original_run":51681062615,"actual_original_head":ACTUAL_HEAD,"retained_artifact_sha256":ARTIFACT[1],
        "compiler_tree":COMPILER_TREE,"all_actual_physical_members":ACTUAL_COUNT,"generated_files_each":63,
        "actual_original_counterparts":14,"actual_original_startup_actions":13,"actual_emitted_operation_sites":171,
        "actual_prior_native_candidates_accepted":2,"actual_prior_byte_parity":True,"rust":reports,
        "new_translation":False,"new_native_execution":False,"new_rust_execution":False,"new_source_acquisition":False,
        "database_open":False,"selected_root_claim":False,"node_traversal":False,"root_closure_validation":False}
    with out.open("x",encoding="utf-8") as f:
        json.dump(receipt,f,indent=2,sort_keys=True);f.write("\n")

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","artifact","out"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    verify(a.repository.resolve(strict=True),a.artifact,a.out)

if __name__=="__main__":
    main()
