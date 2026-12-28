#!/usr/bin/env python3
"""Restore and independently rejoin the exact completed ordinary positive.

The separate private ABI test stopped after both original ordinary variants
were fully qualified. Preserve their actual native/Rust/translation streams,
raw statuses, generated/hand/source bytes, typed/physical receipts and four
Cargo dependency records. Never run a historical compiler, native command,
generated Rust app, or source translation. Only the future separately
authorized ABI-only test may execute, using these exact authenticated inputs.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import sys
import types
import zipfile

ROOT="ordinary-local-resources-proof/"
PROOF_ROOT=Path("/home/runner/work/_temp/ordinary-local-resources-proof")
ARTIFACT_ID=17820775881
ARTIFACT_PIN=(30637759,"c1d56ac65a4c1a0c57dfd218e135611c11877c2041ef88b081c4dcb706d0884c")
LEDGER_PATH="testdata/typed_ir/dual_local_resource_neutral/verify/historical-pr897-sixth-ordinary-positive-member-ledger.json"
LEDGER_PIN=(67091,"e97631de915ea21ecf05801c2ee01d59818ba3e3479019a434266e0519e182e6")
H_PROOF="353aef88aa5f3563313c0bafe3f0a92ce3fe8bcbfb53d94b269c3630a692afd2"
MEMBER_INDEX_SHA="6f75a4542385b78033172be1814894a4d732a0c1b4f19600de1d13b154145242"
PROCESS_PIN=(338485,"b10748eeef3a08aa3b42bb92e352076baf75d1aa735c994ba505eb248660ab02")
COMPILER_PIN=(41775388,"9bc28161c6d79ff74f69cb13fb2e58d32eec0745944f2d06d063e9447bb0f074")
PROCESS_SHA="3e0b2b7f5acadbfc4fc6352583183d6eb7eed65c8642087fdf6aa5e892ceee80"
CUSTODY_SHA="778468a4603aee37ee323f07225fa4731a9b744f1177a623769cb89969e4b16a"
TYPED_SHA="946f342cca7bd8754904d7cea7381c2f92687323bea5fe546ab767a81edd30f0"
PHYSICAL_SHA="a8ca84c431831cf34666a6a350240fd1cd465a9d6c59e2688c10137a4b3852d5"
AUTHOR_SHA="c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
NORMAL_SHA="6740c34e0850ed4f9256b782775a9f575e9284b1105106a6b06fe895dbd7143a"
VARIANTS=("baseline","revised")
MODES=("debug","release")
OLD_BINARIES={x+"/"+name for x in VARIANTS for name in ("native","rust-debug","rust-release")}
OUTSIDE={"ordinary-local-resources-compiler","ordinary-local-resources-structure.stdout",
         "ordinary-local-resources-structure.stderr"}


def require(ok,why):
    if not ok:
        raise RuntimeError(why)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def physical(path):
    require(type(path) is type(Path()) and path.is_absolute() and path.resolve(strict=True)==path
            and stat.S_ISREG(path.lstat().st_mode),"different exact physical retained evidence: "+str(path))
    return path


def pin(raw,identity):
    require((len(raw),sha(raw))==tuple(identity),"different exact retained positive bytes")
    return raw


def load_exact(path,digest,name):
    data=physical(path).read_bytes()
    require(len(data)<=2*1024*1024 and sha(data)==digest,"different exact retained positive verifier: "+name)
    module=types.ModuleType(name)
    module.__file__=str(path)
    exec(compile(data,str(path),"exec"),module.__dict__)
    return module


def write_json(path,row):
    with path.open("x",encoding="utf-8") as f:
        json.dump(row,f,ensure_ascii=False,indent=2)
        f.write("\n")


def row_pin(data):
    return {"bytes":len(data),"sha256":sha(data)}


def ledger(repository,custody):
    row=custody.checked_json(pin(custody.raw(repository/LEDGER_PATH),LEDGER_PIN))
    require(row["schema"]=="go2rust-ordinary-dual-resource-completed-positive-original-artifact-members/v1"
        and row["actual_proof"]==H_PROOF and row["member_index_sha256"]==MEMBER_INDEX_SHA
        and row["artifact"]=={"id":ARTIFACT_ID,"bytes":ARTIFACT_PIN[0],"sha256":ARTIFACT_PIN[1]}
        and row["head"]=="e6b5b1926279ce383706233378fb92e0793defea"
        and row["compiler_tree"]=="7d741280098f398da55dcd928c447d93ce346b5f"
        and row["proof_root"]==str(PROOF_ROOT)
        and row["completed_process"]=={"bytes":PROCESS_PIN[0],"sha256":PROCESS_PIN[1]}
        and row["compiler"]=={"bytes":COMPILER_PIN[0],"sha256":COMPILER_PIN[1]}
        and row["ordinary_step"]=="success" and row["private_abi_step"]=="failure"
        and row["ordinary_complete_positive"] is True and row["actual_revised_native_translation_fresh"] is True
        and row["prior_baseline_native_reexecution"] is False
        and row["prior_baseline_translation_reexecution"] is False
        and row["prior_baseline_native_raw_status_absent"] is True,
        "different exact actual completed ordinary positive/private ABI stop")
    expected={}
    for r in row["members"]:
        require(type(r) is dict and set(r)=={"path","bytes","sha256","mode","dir"} and r["dir"] is False,
                "different exact actual archived regular member")
        name,size,digest,mode=(r[k] for k in ("path","bytes","sha256","mode"))
        require(name not in expected and custody.relative(name).as_posix()==name
            and type(size) is int and 0<=size<=64*1024*1024 and len(digest)==64
            and all(c in "0123456789abcdef" for c in digest)
            and mode in ("0o100444","0o100644","0o100755"),
            "different exact actual complete member pin")
        expected[name]=(size,digest,int(mode,8))
    proof_names={n[len(ROOT):] for n in expected if n.startswith(ROOT)}
    require(len(expected)==len(row["members"])==250 and len(proof_names)==row["proof_members"]==247
        and {n for n in expected if not n.startswith(ROOT)}==OUTSIDE
        and sum(x[0] for x in expected.values())==row["expanded_bytes"]==64816620
        and expected["ordinary-local-resources-compiler"]==(*COMPILER_PIN,0o100755)
        and expected[ROOT+"PROCESS-PROOF.json"][:2]==PROCESS_PIN
        and {n[len(ROOT):] for n,v in expected.items() if n.startswith(ROOT) and v[2]==0o100755}==
            OLD_BINARIES-{"baseline/native"}
        and expected[ROOT+"baseline/native"][2]==0o100444
        and all(ROOT+"baseline/"+n not in expected for n in ("native-run.status","native-build.status"))
        and ROOT+"STOP.json" not in expected,
        "different exact completed ordinary archive/member/mode roster")
    require(len(row["raw_streams"])==12 and len(row["raw_statuses"])==18
        and all(expected[name][:2]==(len(value.encode("utf-8")),sha(value.encode("utf-8")))
                for name,value in {**row["raw_streams"],**row["raw_statuses"]}.items())
        and all(value=="0\n" for value in row["raw_statuses"].values()),
        "different actual retained recorded positive raw stream/status ledger")
    return row,expected


def inventory_for(expected,custody):
    files={}
    dirs=set()
    for name,(size,digest,_) in expected.items():
        if not name.startswith(ROOT):
            continue
        rel=name[len(ROOT):]
        path=custody.relative(rel)
        files[rel]={"bytes":size,"sha256":digest}
        dirs.update(p.as_posix() for p in path.parents if p.as_posix()!=".")
    return {"directories":sorted(dirs),"files":files}


def verify_archive(artifact,expected,custody):
    outer=pin(custody.raw(physical(artifact)),ARTIFACT_PIN)
    raw_files={}
    seen=set()
    expanded=0
    with zipfile.ZipFile(io.BytesIO(outer)) as z:
        require(len(z.infolist())==len(expected),"different exact prior positive ZIP member roster")
        for info in z.infolist():
            name=info.filename
            require(name in expected and name not in seen and info.orig_filename==name
                and not info.is_dir() and not info.flag_bits&1,
                "different exact actual regular prior member")
            size,digest,mode=expected[name]
            require(info.file_size==size and info.external_attr>>16==mode and stat.S_IFMT(mode)==stat.S_IFREG,
                "different actual original member extent/mode")
            raw=pin(z.read(info),(size,digest))
            expanded+=len(raw)
            require(expanded<=64*1024*1024,"oversized actual prior retained ordinary archive")
            if name.startswith(ROOT):
                raw_files[name[len(ROOT):]]=raw
            # Old compiler and structural stdout/stderr are verified
            # against the retained ledger, never materialized.
            seen.add(name)
    require(seen==set(expected) and len(raw_files)==247 and expanded==64816620
        and pin(custody.raw(artifact),ARTIFACT_PIN)==outer,
        "different complete retained positive actual archive")
    return raw_files


def restore_proof(proof,raw_files,expected,custody):
    require(proof==PROOF_ROOT and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof),"expected fresh exact original ordinary proof root")
    proof.mkdir(mode=0o700)
    bins={}
    for rel,body in raw_files.items():
        path=proof/custody.relative(rel)
        path.parent.mkdir(parents=True,exist_ok=True)
        with path.open("xb") as f:
            f.write(body)
        original_mode=expected[ROOT+rel][2]
        restored_mode=0o100444 if rel in OLD_BINARIES else original_mode
        path.chmod(stat.S_IMODE(restored_mode))
        require(custody.raw(path)==body and path.lstat().st_mode==restored_mode,
                "different exact restored raw retained artifact member")
        if rel in OLD_BINARIES:
            require(not os.access(path,os.X_OK),"unexpected executable historical artifact")
            bins[rel]={**row_pin(body),"original_mode":oct(original_mode),
                       "restored_hash_only_mode":oct(restored_mode),"executed":False}
    # Upload retains file members only. Reconstruct the immutable
    # directory mode required by the exact original fixture verifier.
    # This is not an invented raw ZIP directory-mode receipt.
    for variant in VARIANTS:
        for label in ("native","debug","release"):
            cwd=proof/variant/(label+"-input")
            for rel in custody.CASE_DIRS:
                (cwd/custody.relative(rel)).chmod(0o555)
            cwd.chmod(0o555)
    require(set(bins)==OLD_BINARIES and custody.inventory(proof)==inventory_for(expected,custody),
        "different complete prior ordinary restored evidence bytes")
    return bins


def source_scope(repository,work,variant,custody,core,saved):
    expected={}
    source=work/"source"
    for name,pin_row in {**custody.SOURCE,**custody.HAND,core.MANIFEST_NAME:custody.MANIFESTS[variant]}.items():
        row=custody.REVISED_CATALOG if variant=="revised" and name=="catalog/inventory.go" else pin_row
        actual=custody.raw(source/custody.relative(name))
        require(actual==custody.regular_pin(repository,row),"different original source/hand/manifest bytes: "+name)
        expected[name]=row_pin(actual)
    dirs=sorted({p.as_posix() for name in expected for p in custody.relative(name).parents
                 if p.as_posix()!="."})
    snapshot={"directories":dirs,"files":expected}
    require(len(expected)==14 and custody.inventory(source)==snapshot==saved["source_snapshot"]
        and custody.checked_json(custody.raw(work/"STAGED-INPUT.json"))
             =={"variant":variant,"source_snapshot":snapshot},
        "different exact archived source/hand/manifest snapshot and saved ordinary proof")
    for label in ("native","debug","release"):
        custody.verify_process_input(repository,work/(label+"-input"))
    return source,snapshot,custody.checked_json(custody.raw(source/core.MANIFEST_NAME))


def raw_variant_profile(work,custody,saved,tools):
    for label in ("go-version","go-profile"):
        require(custody.raw(work/(label+".status"))==b"0\n"
            and custody.raw(work/(label+".stderr"))==b"","different actual original Go profile process result")
    require(custody.raw(work/"go-version.stdout")==b"go version go1.26.3 linux/amd64\n",
        "different exact prior actual Go version")
    profile=custody.checked_json(custody.raw(work/"go-profile.stdout"))
    fixed=("GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOENV","GOFLAGS","GOEXPERIMENT",
           "GODEBUG","GOCACHEPROG","GOFIPS140","GOWORK","GOPROXY","GOSUMDB","GONOPROXY","GOVCS")
    caches={"GOCACHE":"build","GOPATH":"path","GOMODCACHE":"mod"}
    require(profile==saved["isolated_go_profile"] and set(profile)==set(fixed)|set(caches)
        and tools["go_profile"]["GOENV"]=="off" and profile["GOENV"]==""
        and all(profile[k]==tools["go_profile"][k] for k in fixed if k!="GOENV")
        and all(profile[k]==str(work/"go-cache"/rel) for k,rel in caches.items())
        and not os.path.lexists(work/"go-cache") and not os.path.lexists(work/"detached-go"),
        "different actual prior isolated source/Go cache detachment proof")


def variant_evidence(repository,proof,variant,root_result,custody,core,typed,physical_checker,author,tools):
    work=proof/variant
    saved=custody.checked_json(custody.raw(work/"VARIANT-RESULT.json"))
    require(saved==root_result["variants"][variant] and saved["variant"]==variant
        and saved["staged_go_source_and_cache_detached_during_rust"] is True
        and saved["go_on_rust_path"] is False
        and custody.raw(work/"PHASE.txt")==b"complete_actual_variant\n",
        "different actual complete source variant proof")
    source,snapshot,manifest=source_scope(repository,work,variant,custody,core,saved)
    raw_variant_profile(work,custody,saved,tools)
    historical_native=saved.get("historical_native_reference")
    historical_translation=saved.get("historical_translation_reference")
    if variant=="baseline":
        require(type(historical_native) is dict and type(historical_translation) is dict
            and not os.path.lexists(work/"native-build.status") and not os.path.lexists(work/"native-run.status"),
            "different original retained native/translation pedigree")
    else:
        require(historical_native is None and historical_translation is None
            and "historical_native_reference" not in saved and "historical_translation_reference" not in saved
            and custody.raw(work/"native-build.status")==b"0\n",
            "different actual newly measured revised native/translation pedigree")
    compiler_sha=root_result["compiler_sha256"]
    translation=core.verify_variant_translation(repository,work,variant,custody,compiler_sha,historical_translation)
    transcript=core.verify_variant_transcript(repository,work,variant,custody,historical_native)
    require(translation==saved["translation_result"] and transcript==saved["process_results"],
            "different rejoined actual archived original translation/native/Rust status streams")
    native=saved["native_binary"]
    native_raw=custody.raw(work/"native")
    require(native=={"path":"native",**row_pin(native_raw)} and (work/"native").lstat().st_mode==0o100444
        and not os.access(work/"native",os.X_OK),"different old native hash-only binary")
    generated=work/"generated"
    original=core.ordinary_physical_project(source,generated,custody,{"source_snapshot":snapshot})
    require(original["inventory"]==saved["generated"] and original["counterparts"]==saved["counterparts"]
        and len(original["inventory"]["files"])==48 and len(original["counterparts"])==3,
            "different exact prior ordinary generated source inventory")
    verified=physical_checker.verify_generated(source,generated,variant,manifest,original,typed)
    require(verified==saved["verified_physical_resource"]
        ==custody.checked_json(custody.raw(work/"VERIFIED-PHYSICAL-RESOURCE.json")),
        "different independently revalidated full actual typed/physical variant receipt")
    # This restore path admits only the independently authenticated
    # immutable original artifact; the previous current runtime is not
    # required to equal the live compiler in a later checkout.
    std_pin=row_pin(custody.raw(generated/"src/go_interface_std.rs"))
    require(std_pin=={"bytes":12871,"sha256":"eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"}
        and original["inventory"]["files"]["src/go_interface_std.rs"]==std_pin
        and verified["std_error_runtime_sha256"]==std_pin["sha256"],
        "different exact immutable original canonical error runtime bytes")
    required=verified["required_linked_sources"]
    require(type(required) is list and len(required)==len(set(required))==28
        and len(verified["physical_sites"])==77 and len(verified["body_ranges"])==15
        and len(verified["root_ranges"])==3 and len(verified["assets"])==22
        and set(required)<=set(original["inventory"]["files"])
        and not os.path.lexists(work/"rust-target"),
        "different exact actual linked-source requirements or old build target still present")
    links={}
    for mode in MODES:
        require(custody.raw(work/(mode+"-build.status"))==b"0\n"
            and custody.raw(work/(mode+"-run.status"))==b"0\n",
            "different actual original Rust build/run result")
        link=saved["linked"][mode]
        binary=work/("rust-"+mode)
        require(link["binary"]=={"path":binary.name,**row_pin(custody.raw(binary))}
            and binary.lstat().st_mode==0o100444 and not os.access(binary,os.X_OK),
            "different old Rust hash-only executable evidence")
        dep=work/(mode+"-sources.d")
        raw_dep=custody.raw(dep)
        require(sha(raw_dep)==link["dependency_sha256"],"different exact original Cargo dependency bytes")
        historical_target=work/"rust-target"/mode/"go2rust-output"
        # Only lexical target binding, as in the exact protected parser.
        # The historical target directory/executable is deliberately absent.
        linked=author.bound_dependency_sources(raw_dep,historical_target.with_suffix(".d"),
                                               historical_target,generated)
        require(all(p.is_relative_to(generated) and physical(p) for p in linked),
                "different actual original generated Cargo dependency path")
        paths=sorted(p.relative_to(generated).as_posix() for p in linked)
        require(paths==link["linked_sources"] and len(paths)==40
            and set(required)<=set(paths)<=set(original["inventory"]["files"]),
                "different actual original Cargo source linkage/required hand and runtime modules")
        links[mode]={"dependency":row_pin(raw_dep),"historical_target":str(historical_target),
                     "linked_source_count":len(paths),"linked_sources":paths,
                     "required_source_count":len(required),"binary":link["binary"],
                     "binary_restored_hash_only":True}
    return saved,{"source_files":len(snapshot["files"]),"generated_files":len(original["inventory"]["files"]),
        "translation":translation,"transcripts":transcript,"historical_native_reference":historical_native is not None,
        "historical_translation_reference":historical_translation is not None,
        "physical_receipt":row_pin(custody.raw(work/"VERIFIED-PHYSICAL-RESOURCE.json")),
        "variant_result":row_pin(custody.raw(work/"VARIANT-RESULT.json")),"linked":links}


def verify_complete(repository,proof,custody,core,typed,physical_checker,author,expected):
    raw=pin(custody.raw(proof/"PROCESS-PROOF.json"),PROCESS_PIN)
    result=custody.checked_json(raw)
    require(result["schema"]=="go2rust-neutral-ordinary-dual-resource-process-proof/v1"
        and result["compiler_sha256"]==COMPILER_PIN[1]
        and set(result["variants"])==set(VARIANTS) and result["ordinary_explicit_local_resources"] is True
        and all(result[k] is False for k in ("source_only_capsule","original_TreeDB_workload","owner_registry_inferred",
            "provider_grant_inferred","previous_generated_output_adopted","automatic_promotion"))
        and result["historical_baseline_native_reused"] is True
        and result["native_variant_counts"]=={"historical_guarded":1,"actual_current":1}
        and result["historical_baseline_translation_reused"] is True
        and result["translation_variant_counts"]=={"historical_actual":1,"actual_current":1}
        and custody.raw(proof/"PHASE.txt")==b"complete_two_actual_explicit_source_variants\n"
        and not os.path.lexists(proof/"STOP.json"),
        "different actual successfully completed prior ordinary process proof")
    custody.recheck_original(repository)
    tools=custody.checked_json(custody.raw(proof/"TOOL-CUSTODY.json"))
    saved={}
    variants={}
    for variant in VARIANTS:
        saved[variant],variants[variant]=variant_evidence(repository,proof,variant,result,custody,core,
                                                        typed,physical_checker,author,tools)
    before=saved["baseline"]["source_snapshot"]["files"]
    after=saved["revised"]["source_snapshot"]["files"]
    require(set(before)==set(after)
        and {name for name in before if before[name]!=after[name]}=={"catalog/inventory.go",core.MANIFEST_NAME}
        and all(before[name]==after[name] for name in custody.HAND)
        and saved["baseline"]["source_snapshot"]["directories"]==saved["revised"]["source_snapshot"]["directories"],
        "different original compiler acceptance revision beyond actual parser+manifest pin")
    for mode in ("native-run","debug-run","release-run"):
        require(saved["baseline"]["process_results"][mode]["stderr_sha256"]!=
                saved["revised"]["process_results"][mode]["stderr_sha256"],
                "different actual parser-only regenerated outcome")
    regeneration=physical_checker.verify_regeneration(saved["baseline"],saved["revised"],
                                                      proof/"baseline",proof/"revised")
    require(regeneration==result["regeneration"],
        "different revalidated actual original generated-callback/hand/ABI regeneration")
    require(custody.inventory(proof)==inventory_for(expected,custody)
        and pin(custody.raw(proof/"PROCESS-PROOF.json"),PROCESS_PIN)==raw,
        "different restored exact positive proof after independent pure revalidation")
    return variants,row_pin(raw),regeneration


def run(repository,artifact,proof,evidence):
    require(repository.is_absolute() and repository.resolve(strict=True)==repository
        and proof==PROOF_ROOT and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof) and evidence.is_absolute()
        and evidence.parent.resolve(strict=True)==evidence.parent and not os.path.lexists(evidence)
        and evidence!=proof and proof not in evidence.parents and evidence not in proof.parents
        and repository not in evidence.parents and repository not in proof.parents,
        "different fresh separated actual prior-proof and new pure-reference roots")
    tools=repository/"scripts/verify"
    custody=load_exact(tools/"neutral-dual-local-resource-custody.py",CUSTODY_SHA,"old_original_source_custody")
    core=load_exact(tools/"neutral-dual-local-resource-process.py",PROCESS_SHA,"old_actual_ordinary_process")
    typed=load_exact(tools/"neutral-dual-local-resource-typed-use.py",TYPED_SHA,"old_exact_typed_use")
    physical_checker=load_exact(tools/"neutral-dual-local-resource-physical.py",PHYSICAL_SHA,"old_exact_physical_proof")
    author=load_exact(tools/"verify-typed-ir.py",AUTHOR_SHA,"old_cargo_dependency_parser")
    require(sha(custody.raw(tools/"qualify-typed-ir-ordinary-dual-local-resources.py"))==NORMAL_SHA,
        "different previously qualified exact ordinary launcher")
    row,expected=ledger(repository,custody)
    raw_files=verify_archive(artifact,expected,custody)
    bins=restore_proof(proof,raw_files,expected,custody)
    variants,process,regeneration=verify_complete(repository,proof,custody,core,typed,physical_checker,author,expected)
    require(custody.inventory(proof)==inventory_for(expected,custody),
        "different exact immutable prior positive restored paths")
    for rel,(size,digest,mode) in ((n[len(ROOT):],pin) for n,pin in expected.items() if n.startswith(ROOT)):
        desired=0o100444 if rel in OLD_BINARIES else mode
        require((proof/custody.relative(rel)).lstat().st_mode==desired,
                "different final exact original input or hash-only binary mode")
    evidence.mkdir(mode=0o700)
    result={"schema":"go2rust-ordinary-dual-resource-completed-positive-retained-reverification/v1",
        "status":"PASS","actual_prior_successful_ordinary_artifact":row["artifact"],
        "retained_member_ledger":{"bytes":LEDGER_PIN[0],"sha256":LEDGER_PIN[1],"members":250},
        "original_independent_actual_proof":H_PROOF,"actual_prior_head":row["head"],
        "original_proof_path":str(proof),"actual_process_proof":process,
        "retained_raw_proof_members":247,"old_compiler_hash_only":{"bytes":COMPILER_PIN[0],"sha256":COMPILER_PIN[1],
            "materialized":False,"executed":False},"old_native_rust_hash_only":bins,
        "baseline_and_revised":variants,"regeneration":regeneration,
        "actual_prior_baseline_native_status_evidence":"historical_guarded_native_success",
        "actual_prior_baseline_native_raw_status_available":False,
        "actual_prior_baseline_translation_raw_status_available":True,
        "all_four_raw_cargo_dependency_receipts_rejoined":True,
        "old_compiler_executed":False,"old_native_executed":False,"old_rust_app_executed":False,
        "original_app_retranslated":False,"private_abi_executed_by_restore":False,
        "new_source_acquisition":False,"provider_grant":False}
    write_json(evidence/"RETAINED-POSITIVE-REFERENCE.json",result)
    return result


def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","artifact","proof","evidence"):
        p.add_argument("--"+name,required=True,type=Path)
    a=p.parse_args()
    try:
        run(a.repository,a.artifact,a.proof,a.evidence)
    except (OSError,ValueError,TypeError,KeyError,IndexError,RuntimeError,zipfile.BadZipFile) as exc:
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)

if __name__=="__main__":
    main()
