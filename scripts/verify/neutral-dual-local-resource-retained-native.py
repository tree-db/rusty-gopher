#!/usr/bin/env python3
"""Exact prior #897 baseline only: historical guarded native success.

The old workflow retained the actual executable, source/input, raw stdout
and stderr, and later translation-stop records, but did NOT upload raw
native .status files. This helper never fabricates one. It authenticates
the exact old archive and the exact previously executed immutable driver
whose native success guard precedes the actual reached translation phase.
The copied native executable is hash-only and non-executable. New Rust
processes and the revised native variant still use their real raw status.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import zipfile

FIXTURE = "testdata/typed_ir/dual_local_resource_neutral/verify"
LEDGER = "historical-pr897-baseline-member-ledger.json"
LEDGER_PIN = (9630,"0b2c528e915390432cc96b3490a51e0e8ca8400431c8e0239a73f243979fdb69")
ARCHIVE_PIN = (24038848,"13aba8264f77b425ad2a4fe0d6cf1c83093249858d89efc82f463b24e7f70eb0")
HISTORICAL_DRIVER_PIN = (21919,"d896a88d4c29e45d944950e5cc5588285ee7a803e0055664b16d202e14a2cff8")
HISTORICAL_GUARD_PIN = (875,"e24b39e749a453a022fc640caccc00fb9fde561d31db65ae42b91b3728a665e2")
HISTORICAL_LOG_PIN = (57192,"0f33deedfcded39548630e14ce1125c72f29151fa57973cb3e49af22c83d4c6a")
ROOT = "ordinary-local-resources-proof/"
BASE = ROOT+"baseline/"
EVIDENCE = "historical-native"
RECEIPT = "HISTORICAL-NATIVE-REFERENCE.json"
HISTORY = {
    "prior-STOP.json":ROOT+"STOP.json",
    "prior-root-PHASE.txt":ROOT+"PHASE.txt",
    "prior-baseline-PHASE.txt":BASE+"PHASE.txt",
    "prior-STAGED-INPUT.json":BASE+"STAGED-INPUT.json",
    "prior-TOOL-CUSTODY.json":ROOT+"TOOL-CUSTODY.json",
    "prior-go-profile.stdout":BASE+"go-profile.stdout",
    "prior-go-profile.stderr":BASE+"go-profile.stderr",
    "prior-go-version.stdout":BASE+"go-version.stdout",
    "prior-go-version.stderr":BASE+"go-version.stderr",
    "prior-translate.stdout":BASE+"translate.stdout",
    "prior-translate.stderr":BASE+"translate.stderr",
}
NATIVE_FILES = ("native","native-build.stdout","native-build.stderr","native-run.stdout","native-run.stderr")
ABSENT_NATIVE_STATUS = ("native-build.status","native-run.status")


def require(ok,reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pin(raw,expected):
    require((len(raw),sha(raw))==expected,"different exact retained historical native member")
    return raw


def physical(path):
    require(path.is_absolute() and path.resolve(strict=True)==path
        and stat.S_ISREG(path.lstat().st_mode),"different canonical retained historical native source")
    return path


def ledger_read(repository,custody):
    root=repository/FIXTURE
    l=custody.checked_json(pin(custody.raw(root/LEDGER),LEDGER_PIN))
    require(l["schema"]=="rustygopher-pr897-historical-native-guarded-success-member-ledger/v1"
        and l["actual_h_proof"]=="2295cfc0"
        and (l["artifact"]["bytes"],l["artifact"]["sha256"])==ARCHIVE_PIN
        and (l["artifact"]["id"],l["artifact"]["run"],l["artifact"]["job"])==(17817694985,51708325460,159846127559)
        and l["source_count"]==14 and l["native_input_count"]==4
        and len(l["members"])==37 and l["actual_native"]["raw_status_available"] is False,
        "different exact measured prior native baseline custody")
    expected={}
    for name,size,digest,mode in l["members"]:
        require(name not in expected and custody.relative(name).as_posix()==name
            and type(size) is int and size>=0 and stat.S_ISREG(int(mode,8)),
            "different exact historical ZIP member ledger")
        expected[name]=(size,digest,int(mode,8))
    require(all(BASE+name not in expected for name in ABSENT_NATIVE_STATUS),
        "historical raw native status cannot be assumed")
    driver=l["source_driver"]
    require((driver["bytes"],driver["sha256"])==HISTORICAL_DRIVER_PIN,
        "different actual prior source driver")
    # Raw bytes of the actual previous process source are custody data;
    # never import or execute it.
    old=pin(custody.raw(root/driver["file"]),HISTORICAL_DRIVER_PIN)
    lines=old.splitlines(keepends=True)
    guard=pin(b"".join(lines[208:221]),HISTORICAL_GUARD_PIN)
    require(b'require((n.returncode,n.stdout,n.stderr)==(0,b"",expect),' in guard
        and b'custody.verify_process_input(repository,native_data)' in guard
        and b'source_unchanged()' in guard
        and guard.index(b'n=helper.run("native-run"')<guard.index(b'require((n.returncode')
        <guard.index(b'phase(work,"actual_ordinary_explicit_local_resource_translation")')
        <guard.index(b'helper.successful("translate"'),
        "different actual historical guarded native success control flow")
    log=l["actual_log"]
    require((log["full_bytes"],log["full_sha256"])==HISTORICAL_LOG_PIN
        and len(log["excerpts"])==3,"different actual prior bounded workflow log custody")
    excerpts=[]
    for r in log["excerpts"]:
        require(r["end"]-r["start"]==r["bytes"] and 0<=r["start"]<r["end"]<=HISTORICAL_LOG_PIN[0],
            "different exact prior log interval")
        excerpts.append(pin(custody.raw(root/r["file"]),(r["bytes"],r["sha256"])))
    require(HISTORICAL_DRIVER_PIN[1].encode("ascii") in excerpts[0]
        and b"scripts/verify/neutral-dual-local-resource-process.py: OK" in excerpts[1]
        and b"line 221, in qualify_variant" in excerpts[2]
        and b'helper.successful("translate"' in excerpts[2]
        and b"RuntimeError: translate: exit 2; see captured stderr" in excerpts[2],
        "different exact actual prior workflow guarded failure position")
    return l,expected


def member_pin(expected,name):
    size,digest,_=expected[name]
    return size,digest


def same_baseline_source_and_input(repository,work,custody,l,expected):
    source=work/"source"
    data=work/"native-input"
    source_prefix=BASE+"source/"
    data_prefix=BASE+"native-input/"
    source_rows={name[len(source_prefix):]:{"bytes":size,"sha256":digest}
                 for name,(size,digest,_) in expected.items() if name.startswith(source_prefix)}
    data_rows={name[len(data_prefix):]:{"bytes":size,"sha256":digest}
               for name,(size,digest,_) in expected.items() if name.startswith(data_prefix)}
    ss=custody.inventory(source)
    ds=custody.inventory(data)
    require(len(source_rows)==14 and len(data_rows)==4
        and ss["files"]==source_rows and ds["files"]==data_rows,
        "different exact historical baseline source/hand/input bytes")
    for name in data_rows:
        old_mode=expected[data_prefix+name][2]
        require(old_mode==0o100444 and (data/custody.relative(name)).lstat().st_mode==old_mode,
            "different actual retained immutable historical native input mode")
    custody.recheck_original(repository)
    custody.verify_process_input(repository,data)
    return ss,ds


def historical_receipt(repository,work,custody):
    """Pure revalidate current staged exact baseline and copied historical proof.

    No archive re-download and no old binary execution. The separately
    authenticated initial archive/member check is recorded as historical
    provenance, while all copied source, input and raw stream evidence
    is revalidated again here.
    """
    l,expected=ledger_read(repository,custody)
    ss,ds=same_baseline_source_and_input(repository,work,custody,l,expected)
    hp=work/EVIDENCE
    hist=custody.inventory(hp)
    wanted={name:{"bytes":expected[original][0],"sha256":expected[original][1]}
            for name,original in HISTORY.items()}
    require(hist=={"directories":[],"files":wanted},
        "different exact retained historical phase/STOP/source/tool/diagnostic evidence")
    def old(name):
        return pin(custody.raw(hp/name),member_pin(expected,HISTORY[name]))
    require(custody.checked_json(old("prior-STOP.json"))==l["actual_stop"]
        and old("prior-root-PHASE.txt")==b"actual_neutral_baseline\n"
        and old("prior-baseline-PHASE.txt")==b"actual_ordinary_explicit_local_resource_translation\n"
        and l["actual_stop"]["variant_phase"]=="actual_ordinary_explicit_local_resource_translation"
        and l["actual_stop"]["reason"]=="translate: exit 2; see captured stderr",
        "different exact previously reached baseline translation phase")
    old_stage=custody.checked_json(old("prior-STAGED-INPUT.json"))
    current_stage=custody.checked_json(custody.raw(work/"STAGED-INPUT.json"))
    require(old_stage==current_stage=={"variant":"baseline","source_snapshot":ss},
        "different exact prior/current baseline staged source snapshot")
    require(old("prior-translate.stdout")==l["actual_translation"]["stdout"].encode("utf-8")
        and old("prior-translate.stderr")==l["actual_translation"]["stderr"].encode("utf-8")
        and l["actual_translation"]["exit"]==2 and not l["actual_translation"]["emitted_crate"],
        "different actual prior baseline compiler refusal provenance")
    before_profile=custody.checked_json(old("prior-go-profile.stdout"))
    now_profile=custody.checked_json(custody.raw(work/"go-profile.stdout"))
    before_tools=custody.checked_json(old("prior-TOOL-CUSTODY.json"))
    now_tools=custody.checked_json(custody.raw(work.parent/"TOOL-CUSTODY.json"))
    require(old("prior-go-profile.stderr")==old("prior-go-version.stderr")==b""
        and old("prior-go-version.stdout")==custody.raw(work/"go-version.stdout")
            ==b"go version go1.26.3 linux/amd64\n"
        and before_tools["go"]["sha256"]==now_tools["go"]["sha256"]
        and before_tools["go_profile"]["GOENV"]==now_tools["go_profile"]["GOENV"]=="off"
        and before_profile["GOENV"]==now_profile["GOENV"]=="",
        "different exact actual prior/current isolated native Go target")
    caches={"GOCACHE":"build","GOPATH":"path","GOMODCACHE":"mod"}
    require(set(before_profile)==set(now_profile)
        and all(before_profile[k]==now_profile[k] for k in before_profile if k not in caches)
        and all(now_profile[k]==str(work/"go-cache"/rel) for k,rel in caches.items()),
        "different effective retained/current native Go profile")
    require(all(not os.path.lexists(work/name) for name in ABSENT_NATIVE_STATUS),
        "never fabricate historically absent native status files")
    for name in NATIVE_FILES:
        pin(custody.raw(work/name),member_pin(expected,BASE+name))
    exe=physical(work/"native")
    require(exe.lstat().st_mode==0o100444 and not os.access(exe,os.X_OK),
        "historical native executable materialized executable or modified")
    expect=custody.EXPECT["baseline"]["stderr"].encode("ascii")
    require(custody.raw(work/"native-run.stdout")==b""
        and custody.raw(work/"native-run.stderr")==expect
        and sha(expect)==l["actual_native"]["stderr_sha256"]
        and l["actual_native"]["prior_guarded_exit"]==0
        and l["actual_native"]["raw_status_available"] is False,
        "different actual prior native guarded-success transcript")
    binary={"path":"native","bytes":expected[BASE+"native"][0],"sha256":expected[BASE+"native"][1]}
    native_result={"exit":0,"stdout_sha256":sha(b""),"stderr_sha256":sha(expect),"stderr_bytes":len(expect),
                   "status_evidence":"historical_guarded_native_success","raw_status_available":False}
    return {"schema":"go2rust-ordinary-baseline-historical-guarded-native-success/v1",
            "artifact":l["artifact"],"member_ledger":{"bytes":LEDGER_PIN[0],"sha256":LEDGER_PIN[1],"members":37},
            "actual_prior_source_driver":l["source_driver"],
            "actual_prior_native_guard":{"start_line":209,"end_line":221,"bytes":HISTORICAL_GUARD_PIN[0],
                "sha256":HISTORICAL_GUARD_PIN[1],"actual_subsequent_translation_phase_reached":True},
            "actual_prior_workflow_log":l["actual_log"],"raw_prior_phase_stop_evidence":wanted,
            "matched_baseline_source":ss,"matched_baseline_native_input":ds,
            "native_binary":binary,"native_result":native_result,
            "historical_original_binary_mode":"0o100755","materialized_hash_only_mode":"0o100444",
            "archive_rejoined_once":True,"raw_native_status_available":False,
            "native_reexecuted":False,"native_rebuilt":False}


def restore_retained_native(repository,archive,work,custody):
    l,expected=ledger_read(repository,custody)
    same_baseline_source_and_input(repository,work,custody,l,expected)
    archive=physical(Path(archive))
    outer=pin(archive.read_bytes(),ARCHIVE_PIN)
    require(not os.path.lexists(work/EVIDENCE) and not os.path.lexists(work/RECEIPT)
        and all(not os.path.lexists(work/name) for name in (*NATIVE_FILES,*ABSENT_NATIVE_STATUS)),
        "different fresh retained native baseline staging")
    history=work/EVIDENCE
    history.mkdir(mode=0o700)
    reverse={v:k for k,v in HISTORY.items()}
    seen=set()
    expanded=0
    with zipfile.ZipFile(io.BytesIO(outer)) as z:
        require(len(z.infolist())==len(expected),"different exact prior raw archive member roster")
        for member in z.infolist():
            name=member.filename
            require(name in expected and name not in seen and not member.is_dir() and not member.flag_bits&1,
                "different actual prior regular archive member")
            size,digest,mode=expected[name]
            require(member.file_size==size and member.external_attr>>16==mode,
                "different actual prior raw archive mode/extent")
            raw=pin(z.read(member),(size,digest))
            expanded+=len(raw)
            require(expanded<=64*1024*1024,"oversized retained prior raw archive")
            seen.add(name)
            if name in reverse:
                (history/reverse[name]).write_bytes(raw)
            elif name.startswith(BASE+"source/"):
                rel=name[len(BASE+"source/"):]
                require(raw==custody.raw(work/"source"/custody.relative(rel)),
                    "different actual retained and current baseline source bytes")
            elif name.startswith(BASE+"native-input/"):
                rel=name[len(BASE+"native-input/"):]
                require(raw==custody.raw(work/"native-input"/custody.relative(rel)),
                    "different actual retained and current baseline native input bytes")
            elif name in {BASE+x for x in NATIVE_FILES}:
                dst=work/name[len(BASE):]
                dst.write_bytes(raw)
                dst.chmod(0o444)
            # All other original members, notably historical compiler,
            # are digest-checked only and never materialized.
    require(seen==set(expected) and pin(archive.read_bytes(),ARCHIVE_PIN)==outer,
        "different complete immutable prior raw archive")
    got=historical_receipt(repository,work,custody)
    path=work/RECEIPT
    with path.open("x",encoding="utf-8") as out:
        json.dump(got,out,ensure_ascii=False,indent=2)
        out.write("\n")
    require(custody.checked_json(custody.raw(path))==got,
        "different retained historical native reference receipt")
    return got


def verify_retained_native_transcript(repository,work,custody,reference):
    actual=historical_receipt(repository,work,custody)
    require(reference==actual==custody.checked_json(custody.raw(work/RECEIPT)),
        "different revalidated retained historical guarded-native success receipt")
    result={"native-run":actual["native_result"]}
    expected=custody.EXPECT["baseline"]
    for label in ("debug-run","release-run"):
        status=custody.raw(work/(label+".status"))
        stdout=custody.raw(work/(label+".stdout"))
        stderr=custody.raw(work/(label+".stderr"))
        require(status==b"0\n" and stdout==b"" and stderr==expected["stderr"].encode("ascii"),
            "different actual current native-free Rust "+label+" result")
        result[label]={"exit":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),"stderr_bytes":len(stderr)}
    return result
