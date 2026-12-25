#!/usr/bin/env python3
"""Retain the exact first successful ordinary baseline translation.

The prior source/hand/native data and historical guarded-native provenance
are revalidated independently. The actual prior translation status is
present, not fabricated. Only the original compiler bytes are hash-checked;
the prior compiler and native application are never executed here.
The new ordinary normal must independently verify the retained emitted
crate before its first Go-free Rust debug/release runs, and must build/run
native Go and translate the separate revised source once.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import zipfile

FIXTURE="testdata/typed_ir/dual_local_resource_neutral/verify"
LEDGER_NAME="historical-pr897-fifth-baseline-generated-member-ledger.json"
LEDGER_PIN=(31178,"13ea6356c60725f62d274791dc202f9f366632eceb677392574107d3ba89c676")
ARCHIVE_PIN=(24182178,"6083b31da96c51fcd81d4c32ba724947a09720e4f3f6e5b7d5e9fda71bebd3f5")
ARCHIVE_ID=17820140109
H_PROOF="34000391cec525f9cb5548f9308326ef1a44ecb265d46f8f6351646a205944f2"
COMPILER_PIN=(41775388,"9bc28161c6d79ff74f69cb13fb2e58d32eec0745944f2d06d063e9447bb0f074")
ROOT="ordinary-local-resources-proof/"
BASE=ROOT+"baseline/"
HISTORY="historical-translation"
REFERENCE="HISTORICAL-TRANSLATION-REFERENCE.json"
NATIVE_REFERENCE="HISTORICAL-NATIVE-REFERENCE.json"
OLD_PHASE="actual_independent_typed_receipt_and_physical_owner_binding"
TRANSLATE_STDOUT=b"typed-ir: generated 3 Go source counterparts\n"
TRANSLATE_FILES=("translate.status","translate.stdout","translate.stderr")
NATIVE_FILES=("native","native-build.stdout","native-build.stderr","native-run.stdout","native-run.stderr")
PAST={
    "prior-STOP.json":ROOT+"STOP.json",
    "prior-root-PHASE.txt":ROOT+"PHASE.txt",
    "prior-baseline-PHASE.txt":BASE+"PHASE.txt",
    "prior-STAGED-INPUT.json":BASE+"STAGED-INPUT.json",
    "prior-TOOL-CUSTODY.json":ROOT+"TOOL-CUSTODY.json",
    "prior-go-profile.status":BASE+"go-profile.status",
    "prior-go-profile.stdout":BASE+"go-profile.stdout",
    "prior-go-profile.stderr":BASE+"go-profile.stderr",
    "prior-go-version.status":BASE+"go-version.status",
    "prior-go-version.stdout":BASE+"go-version.stdout",
    "prior-go-version.stderr":BASE+"go-version.stderr",
    "prior-structure.stdout":"ordinary-local-resources-structure.stdout",
    "prior-structure.stderr":"ordinary-local-resources-structure.stderr",
}


def require(ok,reason):
    if not ok:
        raise RuntimeError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pin(raw,pair):
    require((len(raw),sha(raw))==tuple(pair),"different exact retained historical translation bytes")
    return raw


def member(expected,name):
    return expected[name][:2]


def ledger(repository,custody):
    raw=pin(custody.raw(repository/FIXTURE/LEDGER_NAME),LEDGER_PIN)
    row=custody.checked_json(raw)
    require(row["schema"]=="go2rust-ordinary-retained-baseline-actual-translation-member-ledger/v1"
        and row["actual_proof"]==H_PROOF and row["artifact"]=={"id":ARCHIVE_ID,"bytes":ARCHIVE_PIN[0],"sha256":ARCHIVE_PIN[1]}
        and row["compiler"]=={"bytes":COMPILER_PIN[0],"sha256":COMPILER_PIN[1]}
        and row["actual_stop"]=={"schema":"go2rust-neutral-ordinary-dual-resource-process-stop/v1",
             "phase":"actual_neutral_baseline","reason":"list index out of range","variant_phase":OLD_PHASE}
        and row["actual_translation"]=={"exit":0,"status":"0\n","stdout":TRANSLATE_STDOUT.decode("ascii"),
             "stderr":"","generated_members":48,"go_counterparts":3}
        and all(row[k] is False for k in ("actual_complete_physical_qualification","actual_rust_launched","actual_revised_launched")),
        "different exact prior actual translation-only qualification scope")
    expected={}
    for name,size,digest,mode in row["members"]:
        require(name not in expected and custody.relative(name).as_posix()==name
            and type(size) is int and 0<=size<=64*1024*1024 and len(digest)==64
            and all(c in "0123456789abcdef" for c in digest)
            and mode in ("0o100444","0o100644","0o100755"),"different actual retained member pin")
        expected[name]=(size,digest,int(mode,8))
    generated=[x for x in row["members"] if x[0].startswith(BASE+"generated/")]
    require(len(expected)==len(row["members"])==100 and row["expanded_bytes"]==44568494
        and sum(x[0] for x in expected.values())==44568494
        and len(generated)==48 and generated==row["actual_generated_inventory"]
        and expected["ordinary-local-resources-compiler"]==(*COMPILER_PIN,0o100755)
        and expected[BASE+"native"][2]==0o100444
        and all(BASE+name not in expected for name in ("native-build.status","native-run.status"))
        and member(expected,BASE+NATIVE_REFERENCE)[1]==row["historical_native_reference_sha256"],
        "different complete exact prior translation/member custody")
    return row,expected


def inventory(expected,prefix,custody):
    files={}
    dirs=set()
    for name,(size,digest,_) in expected.items():
        if not name.startswith(prefix):
            continue
        rel=name[len(prefix):]
        path=custody.relative(rel)
        files[rel]={"bytes":size,"sha256":digest}
        dirs.update(p.as_posix() for p in path.parents if p.as_posix()!=".")
    return {"files":files,"directories":sorted(dirs)}


def exact_input(repository,work,custody,expected):
    source=custody.inventory(work/"source")
    data=custody.inventory(work/"native-input")
    require(source==inventory(expected,BASE+"source/",custody)
        and data==inventory(expected,BASE+"native-input/",custody)
        and len(source["files"])==14 and len(data["files"])==4,
        "different exact actual retained/current original baseline source/hand/data")
    for name in data["files"]:
        require((work/"native-input"/custody.relative(name)).lstat().st_mode==0o100444,
            "different exact immutable native input mode")
    custody.recheck_original(repository)
    custody.verify_process_input(repository,work/"native-input")
    return source,data


def actual_translation_result(work,custody,retained):
    status=custody.raw(work/"translate.status")
    out=custody.raw(work/"translate.stdout")
    err=custody.raw(work/"translate.stderr")
    require(status==b"0\n" and out==TRANSLATE_STDOUT and err==b"",
            "different actual baseline/revised explicit translation result")
    return {"exit":0,"stdout_sha256":sha(out),"stdout_bytes":len(out),"stderr_sha256":sha(err),
            "stderr_bytes":len(err),"raw_status_sha256":sha(status),"raw_status_available":True,
            "status_evidence":"historical_actual_raw_translation_status" if retained else "actual_current_raw_translation_status"}


def reference(repository,work,custody,compiler_sha,retained_native):
    row,expected=ledger(repository,custody)
    require(compiler_sha==COMPILER_PIN[1],"different actual retained/current compiler binary")
    source,data=exact_input(repository,work,custody,expected)
    previous=work/HISTORY
    wanted={name:{"bytes":member(expected,old)[0],"sha256":member(expected,old)[1]} for name,old in PAST.items()}
    require(custody.inventory(previous)=={"directories":[],"files":wanted},
            "different exact historical successful translation phase/tool/source proof")
    def old(name):
        return pin(custody.raw(previous/name),member(expected,PAST[name]))
    require(custody.checked_json(old("prior-STOP.json"))==row["actual_stop"]
        and old("prior-root-PHASE.txt")==b"actual_neutral_baseline\n"
        and old("prior-baseline-PHASE.txt")==OLD_PHASE.encode("ascii")+b"\n"
        and custody.checked_json(old("prior-STAGED-INPUT.json"))
            ==custody.checked_json(custody.raw(work/"STAGED-INPUT.json"))
            =={"variant":"baseline","source_snapshot":source},
        "different exact prior actual translation success/downstream checker stop")
    require(old("prior-go-profile.status")==old("prior-go-version.status")==b"0\n"
        and old("prior-go-version.stdout")==custody.raw(work/"go-version.stdout")
            ==b"go version go1.26.3 linux/amd64\n"
        and old("prior-go-version.stderr")==old("prior-go-profile.stderr")==old("prior-structure.stderr")==b""
        and old("prior-structure.stdout").startswith(b"ok  \texample.invalid/go2rust/internal/compiler\t"),
        "different prior actual pinned source/toolchain/structural success")
    prior_tools=custody.checked_json(old("prior-TOOL-CUSTODY.json"))
    now_tools=custody.checked_json(custody.raw(work.parent/"TOOL-CUSTODY.json"))
    prior_profile=custody.checked_json(old("prior-go-profile.stdout"))
    now_profile=custody.checked_json(custody.raw(work/"go-profile.stdout"))
    caches={"GOCACHE":"build","GOPATH":"path","GOMODCACHE":"mod"}
    require(prior_tools["go"]["sha256"]==now_tools["go"]["sha256"]
        and prior_tools["go_profile"]["GOENV"]==now_tools["go_profile"]["GOENV"]=="off"
        and prior_profile["GOENV"]==now_profile["GOENV"]==""
        and set(prior_profile)==set(now_profile)
        and all(prior_profile[k]==now_profile[k] for k in prior_profile if k not in caches)
        and all(now_profile[k]==str(work/"go-cache"/rel) for k,rel in caches.items()),
        "different exact historical/current actual Go source profile")
    for name in TRANSLATE_FILES:
        pin(custody.raw(work/name),member(expected,BASE+name))
    translation=actual_translation_result(work,custody,True)
    generated=custody.inventory(work/"generated")
    require(generated==inventory(expected,BASE+"generated/",custody)
        and len(generated["files"])==48,"different exact retained prior successful emitted crate")
    raw_native=pin(custody.raw(work/NATIVE_REFERENCE),member(expected,BASE+NATIVE_REFERENCE))
    native_reference=custody.checked_json(raw_native)
    require(native_reference==retained_native.historical_receipt(repository,work,custody),
        "different archived real original guarded-native provenance or current staged baseline")
    return {"schema":"go2rust-ordinary-baseline-historical-actual-translation-success/v1",
        "artifact":row["artifact"],"actual_proof":H_PROOF,
        "historical_member_ledger":{"bytes":LEDGER_PIN[0],"sha256":LEDGER_PIN[1],"members":100},
        "historical_compiler_tree":row["actual_compiler_tree"],"compiler_sha256":compiler_sha,
        "historical_compiler_binary":row["compiler"],"matched_baseline_source":source,
        "matched_baseline_native_input":data,"matched_generated":generated,
        "historical_native_reference_sha256":sha(raw_native),"historical_translation_result":translation,
        "prior_actual_downstream_checker_stop":row["actual_stop"],"raw_prior_translation_evidence":wanted,
        "archive_rejoined_once":True,"historical_raw_translation_status_available":True,
        "baseline_native_reexecuted":False,"baseline_retranslated":False,
        "prior_physical_qualification_complete":False,"new_physical_qualification_required":True,
        "prior_rust_executed":False,"prior_revised_launched":False}


def restore_retained_translated(repository,archive,work,custody,compiler_sha,retained_native):
    row,expected=ledger(repository,custody)
    require(compiler_sha==COMPILER_PIN[1],"different actual retained/current compiler binary")
    exact_input(repository,work,custody,expected)
    outer=pin(custody.raw(archive),ARCHIVE_PIN)
    require(all(not os.path.lexists(work/name) for name in
        (HISTORY,REFERENCE,"generated","historical-native",NATIVE_REFERENCE,
         *TRANSLATE_FILES,*NATIVE_FILES,"native-build.status","native-run.status")),
        "different fresh historical translated baseline paths")
    history=work/HISTORY
    history.mkdir(mode=0o700)
    hist_native=work/"historical-native"
    hist_native.mkdir(mode=0o700)
    generated=work/"generated"
    generated.mkdir()
    reverse={old:name for name,old in PAST.items()}
    seen=set()
    expanded=0
    def emit(path,body,mode):
        path.parent.mkdir(parents=True,exist_ok=True)
        require(not os.path.lexists(path),"different fresh actual retained member")
        with path.open("xb") as handle:
            handle.write(body)
        path.chmod(stat.S_IMODE(mode))
        require(custody.raw(path)==body,"different retained member readback")
    with zipfile.ZipFile(io.BytesIO(outer)) as z:
        require(len(z.infolist())==len(expected),"different exact previously verified raw archive roster")
        for info in z.infolist():
            name=info.filename
            require(name in expected and name not in seen and not info.is_dir()
                and info.orig_filename==name and not info.flag_bits&1,"different exact regular retained raw member")
            size,digest,mode=expected[name]
            require(info.file_size==size and info.external_attr>>16==mode and stat.S_IFMT(mode)==stat.S_IFREG,
                "different exact retained raw mode/extent")
            body=pin(z.read(info),(size,digest))
            expanded+=len(body)
            require(expanded<=64*1024*1024,"oversized actual prior raw archive")
            seen.add(name)
            if name in reverse:
                emit(history/reverse[name],body,mode)
            elif name.startswith(BASE+"source/"):
                require(body==custody.raw(work/"source"/custody.relative(name[len(BASE+"source/"):])),
                    "different actual retained/current baseline source bytes")
            elif name.startswith(BASE+"native-input/"):
                require(body==custody.raw(work/"native-input"/custody.relative(name[len(BASE+"native-input/"):])),
                    "different actual retained/current baseline process bytes")
            elif name.startswith(BASE+"generated/"):
                require(mode==0o100644,"different actual ordinary generated member mode")
                emit(generated/custody.relative(name[len(BASE+"generated/"):]),body,mode)
            elif name.startswith(BASE+"historical-native/"):
                emit(hist_native/custody.relative(name[len(BASE+"historical-native/"):]),body,mode)
            elif name in {BASE+x for x in (*TRANSLATE_FILES,*NATIVE_FILES,NATIVE_REFERENCE)}:
                dst=work/name[len(BASE):]
                emit(dst,body,mode)
            # Old compiler is measured by full raw digest only.
    require(seen==set(expected) and expanded==row["expanded_bytes"]
        and pin(custody.raw(archive),ARCHIVE_PIN)==outer and not os.access(work/"native",os.X_OK),
        "different complete exact previous successful translation archive")
    got=reference(repository,work,custody,compiler_sha,retained_native)
    with (work/REFERENCE).open("x",encoding="utf-8") as f:
        json.dump(got,f,ensure_ascii=False,indent=2)
        f.write("\n")
    require(custody.checked_json(custody.raw(work/REFERENCE))==got,
        "different actual retained translated baseline reference")
    return got


def verify_retained_translation(repository,work,custody,compiler_sha,reference_row,retained_native):
    actual=reference(repository,work,custody,compiler_sha,retained_native)
    require(actual==reference_row==custody.checked_json(custody.raw(work/REFERENCE)),
        "different complete revalidated historical actual baseline translation evidence")
    return actual["historical_translation_result"]
