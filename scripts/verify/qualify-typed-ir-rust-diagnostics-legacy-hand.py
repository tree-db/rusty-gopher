#!/usr/bin/env python3
"""Independent actual Cargo-only diagnostic check of the disclosed #862 crate.

Restore only the exact previously emitted failed crate and its four actual
prior build receipt members. No other blind input/case content, old Go source,
original translator, native executable, or application replay. The earlier
failed original pair stays failed; this separate check measures attribution.
"""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import stat
import subprocess
import zipfile

ARTIFACT = (37000987, "b2e003fb02fe5dc439c55b9e95c45930d5182cc2ed6fcd6ad118a4f66c1186c3")
PREFIX = "independent-maintenance-proof/case-2/generated-manualEdit/"
PINS = {
    "Cargo.toml": {
        "bytes": 85,
        "sha256": "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"
    },
    "Cargo.lock": {
        "bytes": 91,
        "sha256": "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"
    },
    "LICENSE-Go": {
        "bytes": 1453,
        "sha256": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
    },
    "PATENTS-Go": {
        "bytes": 1303,
        "sha256": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
    },
    "go2rust-generated-ownership.json": {
        "bytes": 6367,
        "sha256": "baf03caf2c60db88d023a06853e72bc0a442ea3908098f4f4a11b18a471b4e51"
    },
    "go2rust-manifest.json": {
        "bytes": 821,
        "sha256": "371f13312d37d2db6b063a53a8b42800cddac638e452f22fe8904c0ac5a87ac3"
    },
    "go2rust-manual-adapters.json": {
        "bytes": 1502,
        "sha256": "18d09a5226c3ddfe29753abfdd1ffb6917253991a06f7fd5e1836d559bd3caee"
    },
    "go2rust-manual-maintenance.json": {
        "bytes": 2325,
        "sha256": "6824a145d73690b95e8946601b7332b85a342cbd1cf8ff1cbdd13f3fbd8cbcbf"
    },
    "go2rust-typed-ir.json": {
        "bytes": 309,
        "sha256": "d322bfa7777f9b957e43a61cb3a154498b6939b1c3ddd8e7353673ec940adbeb"
    },
    "src/go/bias.rs": {
        "bytes": 458,
        "sha256": "e44ac443ba28778fc34305480191823c83258546a6fd0ba0deff3de8e1ec7547"
    },
    "src/go/main.rs": {
        "bytes": 4415,
        "sha256": "614a242d9512effa953380fc762c83671d6f65e0cf0fc8b2ee45f5d1d60006b0"
    },
    "src/go/tally.rs": {
        "bytes": 711,
        "sha256": "33cdf15b3df90719a9e72ca14aa6e468a5a34b826a2a800fb91d99e2d4b12abb"
    },
    "src/go_callable.rs": {
        "bytes": 4108,
        "sha256": "a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"
    },
    "src/go_exit.rs": {
        "bytes": 4859,
        "sha256": "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"
    },
    "src/go_fmt_scalar.rs": {
        "bytes": 77656,
        "sha256": "bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"
    },
    "src/go_interface.rs": {
        "bytes": 21738,
        "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
    },
    "src/go_interface_std.rs": {
        "bytes": 10778,
        "sha256": "64a8315fe4d6850f184882cf0598347e5d034f26306fa3e5b9a2de8d16922b76"
    },
    "src/go_manual_readonly.rs": {
        "bytes": 1205,
        "sha256": "f9945ba29ed87976f5c772871eefbb68bd3b916cb2cb12f998baf58bf7381204"
    },
    "src/go_map.rs": {
        "bytes": 6971,
        "sha256": "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"
    },
    "src/go_memory.rs": {
        "bytes": 23139,
        "sha256": "99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"
    },
    "src/go_memory_types.rs": {
        "bytes": 0,
        "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    },
    "src/go_string_range.rs": {
        "bytes": 2044,
        "sha256": "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"
    },
    "src/ir_pkg_1_g_main.rs": {
        "bytes": 260,
        "sha256": "696475cbe43cd557e13569ff7bc96a63b061a44c3b7f19e89b4a0983441d9694"
    },
    "src/main.rs": {
        "bytes": 467,
        "sha256": "3f492dd54befe6e92195f7b83fbd37e031d3ffdf6c44334eaa463e89926497b7"
    },
    "src/manual_adapter_1.rs": {
        "bytes": 504,
        "sha256": "2efc73d45e8ba9bca5b0e1924ff5633b22784a07959ce4e93ead6549dfa9cb23"
    },
    "src/manual_adapter_1_source.rs": {
        "bytes": 417,
        "sha256": "01bb4429f7577814e3b55e7c9dce4397f10e6e7342b76a03d8d0526e92d50c23"
    },
    "src/typed_ir_runtime.rs": {
        "bytes": 279,
        "sha256": "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"
    }
}
PRIOR_PROCESS = {
    "independent-maintenance-proof/case-2/manualEdit-debug-build.request.json": {
        "bytes": 916,
        "sha256": "e1ec34b9b68f20f5665cb946433f7a13f22e0d94ff35a3f1cdf6274b73d5b4ce"
    },
    "independent-maintenance-proof/case-2/manualEdit-debug-build.status.json": {
        "bytes": 192,
        "sha256": "da658fb57ffd7b18f978dd281f4492fd3eaa364c07c5c1f546489f1577bfb645"
    },
    "independent-maintenance-proof/case-2/manualEdit-debug-build.stderr": {
        "bytes": 5708,
        "sha256": "d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5"
    },
    "independent-maintenance-proof/case-2/manualEdit-debug-build.stdout": {
        "bytes": 0,
        "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    }
}
DECLARATION_ID = "go.func/v1:example.invalid/independent/ridgestamps#Tally"
GO_FILE = "tally.go"
GO_SHA = "afb88a3701d69acf52060827798ef53a010e05e95a81c4458b870f8868a44a6c"
GO_START, GO_END = 14, 206
HAND = "src/manual_adapter_1_source.rs"
BRIDGE = "src/manual_adapter_1.rs"
HAND_SHA = PINS[HAND]["sha256"]
EXPECTED_COORDS = [(6,15),(7,34)]
_PHASE, _PROOF = "prerequisite", None


def req(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(path, directory=False):
    req(path.is_absolute() and path.resolve(strict=True)==path,"noncanonical actual diagnostic input")
    mode=path.lstat().st_mode
    req(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),"different regular actual input")
    return path


def rel(name):
    p=PurePosixPath(name)
    req(name and not p.is_absolute() and p.as_posix()==name and all(part not in ("",".","..") for part in p.parts)
        and not any(ch in name for ch in ("\\","\x00","\r","\n")),"noncanonical actual selected artifact path")
    return Path(*p.parts)


def raw(path):
    p=canonical(path)
    before=p.stat()
    body=p.read_bytes()
    after=p.stat()
    req(len(body)==before.st_size==after.st_size and
        (before.st_ino,before.st_mtime_ns)==(after.st_ino,after.st_mtime_ns),"actual input changed during read")
    return body


def emit(path,body):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:
        f.write(body)
    req(raw(path)==body,"different retained physical source")


def doc(body):
    def pairs(items):
        out={}
        for k,v in items:
            req(k not in out,"duplicate diagnostic JSON key")
            out[k]=v
        return out
    result=json.loads(body,object_pairs_hook=pairs)
    req(isinstance(result,dict),"different diagnostic JSON object")
    return result


def rec(body):
    return {"bytes":len(body),"sha256":sha(body)}


def census(root):
    out={}
    for p in sorted(canonical(root,True).rglob("*")):
        mode=p.lstat().st_mode
        req(not stat.S_ISLNK(mode),"unexpected symlink in exact generated crate")
        if stat.S_ISDIR(mode):
            canonical(p,True)
            continue
        out[p.relative_to(root).as_posix()]=rec(raw(p))
    return out


def take(z,entry,pin):
    req(entry is not None and not entry.is_dir() and not entry.flag_bits & 1
        and stat.S_IFMT(entry.external_attr>>16) in (0,stat.S_IFREG) and entry.file_size==pin["bytes"],
        "different exact disclosed prior member kind/length")
    body=z.read(entry)
    req(rec(body)==pin,"different exact disclosed prior member bytes")
    return body


def restore(artifact,proof,generated):
    body=raw(artifact)
    req((len(body),sha(body))==ARTIFACT,"different exact historical failed outer artifact")
    with zipfile.ZipFile(io.BytesIO(body)) as z:
        roster=z.infolist()
        req(len(roster)==707,"different exact actual prior outer member count")
        # Only disclosed crate and four prior process members are read.
        # Other blind case/source contents remain uninspected.
        selected={}
        process={}
        for entry in roster:
            name=entry.filename
            if name.startswith(PREFIX):
                relative=name[len(PREFIX):]
                rel(relative)
                req(relative not in selected,"duplicate disclosed crate path")
                selected[relative]=entry
            elif name in PRIOR_PROCESS:
                req(name not in process,"duplicate disclosed prior process path")
                process[name]=entry
        req(set(selected)==set(PINS) and len(selected)==27 and set(process)==set(PRIOR_PROCESS),
            "different exact disclosed historical crate/receipt roster")
        for name,pin in PINS.items():
            emit(generated/rel(name),take(z,selected[name],pin))
        for name,pin in PRIOR_PROCESS.items():
            emit(proof/"prior-failure"/Path(name).name,take(z,process[name],pin))
    req(census(generated)==PINS and not (generated/"go2rust-rust-source-map.json").exists(),
        "different exact historical source or invented emitted source map")
    old=doc(raw(proof/"prior-failure/manualEdit-debug-build.status.json"))
    req(old["exit"]==101 and old["stdout_sha256"]==sha(b"")
        and old["stderr_sha256"]=="d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5",
        "different exact original historical process failure")
    old_err=raw(proof/"prior-failure/manualEdit-debug-build.stderr")
    req(old_err.count(b"error[E0308]: mismatched types")==2
        and b"src/manual_adapter_1_source.rs:6:15" in old_err
        and b"src/manual_adapter_1_source.rs:7:34" in old_err
        and b"expected `usize`, found `i64`" in old_err
        and b"expected `i64`, found `usize`" in old_err,
        "different actual original historical hand ABI errors")
    return old


def range_for(name,role):
    return {"rust_start":0,"rust_end":PINS[name]["bytes"],"declaration_id":DECLARATION_ID,
            "ownership":role,"go_file":GO_FILE,"go_start":GO_START,"go_end":GO_END,"go_sha256":GO_SHA}


def verify_report(report_path,generated,proof,require_staged=False):
    report=doc(raw(report_path))
    req(report["schema"]=="go2rust-rust-check-diagnostics/v1" and report["status"]=="failed"
        and report["phase"]=="cargo_check" and report["map_scope"]=="legacy_manual_only"
        and report["generated_project"]==str(generated) and report["source_intact"] is True,
        "different actual failed legacy Rust check/source custody")
    source_map=report["source_map"]
    req(source_map["schema"]=="go2rust-rust-source-map/v1" and source_map["scope"]=="legacy_manual_only"
        and source_map["emitted_functions"]==0
        and source_map["ownership"]==doc(raw(generated/"go2rust-generated-ownership.json")),
        "legacy case must not claim original generated body ranges")
    by_path={x["path"]:x for x in source_map["files"]}
    counterparts={"src/go/bias.rs","src/go/main.rs","src/go/tally.rs"}
    req(len(by_path)==len(source_map["files"])==5 and set(by_path)=={HAND,BRIDGE}|counterparts,
        "different exact older source map file roster")
    for name in counterparts:
        req(by_path[name]["sha256"]==PINS[name]["sha256"] and by_path[name]["ranges"]==[],
            "legacy original counterpart must retain physical bytes without invented body ranges")
    for name,role in ((HAND,"handwritten_adapter"),(BRIDGE,"generated_abi_bridge")):
        row=by_path[name]
        req(row["sha256"]==PINS[name]["sha256"] and row["ranges"]==[range_for(name,role)],
            "different exact prior manual source/bridge role and original declaration span")
    snap=sha(json.dumps({k:PINS[k]["sha256"] for k in sorted(PINS)},separators=(",",":")).encode())
    req(report["project_snapshot_sha256"]==snap,"different actual generated project snapshot")
    checked=generated
    if require_staged:
        checked=Path(report["checked_project"])
        req(checked.is_absolute() and checked!=generated and checked.name=="project"
            and checked.parent.parent==proof/"check-tmp" and checked.parent.name.startswith("go2rust-rust-diagnostics-")
            and report["checked_snapshot_sha256"]==snap and report["checked_source_intact"] is True,
            "different exact private checked project/source snapshot")
    metadata=report["cargo_metadata"]
    req(metadata["status"]["exited"] is True and metadata["status"]["exit_code"]==0,
        "actual locked offline legacy metadata did not succeed")
    actual_metadata=doc(base64.b64decode(metadata["stdout"],validate=True))
    req(len(actual_metadata["packages"])==1 and actual_metadata["packages"][0]["id"]==report["package_id"]
        and actual_metadata["packages"][0]["manifest_path"]==str(checked/"Cargo.toml"),
        "different actual Cargo package/root identity")
    if require_staged:
        def manifest_arg(argv):
            return argv[argv.index("--manifest-path")+1] if argv.count("--manifest-path")==1 else None
        req(actual_metadata["workspace_root"]==str(checked)
            and actual_metadata["target_directory"]==str(checked.parent/"target")
            and metadata["cwd"]==str(checked.parent) and report["check_cwd"]==str(checked.parent)
            and manifest_arg(metadata["argv"])==manifest_arg(report["check_argv"])==str(checked/"Cargo.toml"),
            "actual Cargo did not use the exact independent private project")
    cargo=report["cargo_check"]
    req(cargo["schema"]=="go2rust-cargo-diagnostics/v1" and cargo["succeeded"] is False
        and cargo["process"]["exited"] is True and cargo["process"]["exit_code"]==101
        and cargo["build_finished"] is False and cargo["source_map_issues"]==[] and cargo["stream_issues"]==[],
        "different actual complete nonzero Cargo check diagnostics")
    stdout=base64.b64decode(cargo["stdout"],validate=True)
    stderr=base64.b64decode(cargo["stderr"],validate=True)
    emit(proof/"actual-cargo.stdout",stdout)
    emit(proof/"actual-cargo.stderr",stderr)
    events={i:doc(line) for i,line in enumerate(stdout.splitlines(),1) if line.strip()}
    req(cargo["events"]==[{"record":i,"reason":row["reason"]} for i,row in events.items()],
        "different retained actual Cargo event census")
    messages={i:row for i,row in events.items() if row["reason"]=="compiler-message"}
    req(set(messages)=={row["record"] for row in cargo["diagnostics"]},
        "missing actual structured Cargo compiler message")
    positions=[]
    for row in cargo["diagnostics"]:
        event=messages[row["record"]]
        req(row["compiler_message"]==event and row["package_id"]==event["package_id"],
            "different actual raw Cargo compiler message")
        message=event["message"]
        if (message.get("code") or {}).get("code")!="E0308":
            # No legacy mapping to generated-body ranges was asserted.
            req(all(owner["ownership"]!="generated_body" for owner in row["primary_owners"]),
                "invented legacy generated-body ownership")
            continue
        req(row["level"]=="error" and row["message"]=="mismatched types"
            and row["primary_status"]=="mapped" and row["primary_declarations"]==[DECLARATION_ID]
            and row["primary_owners"]==[{"declaration_id":DECLARATION_ID,"ownership":"handwritten_adapter"}],
            "actual hand error misattributed to generated body/bridge")
        originals=message["spans"]
        primary=[span for span in row["span_mappings"] if span["children"]==[] and span["primary"] is True]
        req(primary,"actual hand error lacks top primary span")
        for item in primary:
            orig=originals[item["span_index"]]
            name,lo,hi=orig["file_name"],orig["byte_start"],orig["byte_end"]
            req(name in (HAND,str(checked/HAND)) and item["status"]=="mapped" and item["rust_path"]==HAND
                and item["rust_sha256"]==HAND_SHA and item["range"]==range_for(HAND,"handwritten_adapter")
                and item["byte_start"]==lo and item["byte_end"]==hi and 0<=lo<hi<=PINS[HAND]["bytes"],
                "different actual primary physical hand source range")
        coords=[(originals[item["span_index"]]["line_start"],originals[item["span_index"]]["column_start"]) for item in primary]
        req(len(positions)<2 and EXPECTED_COORDS[len(positions)] in coords,
            "actual error no longer matches disclosed original hand ABI source coordinate")
        positions.append(EXPECTED_COORDS[len(positions)])
    req(positions==EXPECTED_COORDS,"did not actually observe both disclosed handwritten E0308 errors")
    return {"actual_cargo_process_exit":101,"actual_primary_hand_error_coordinates":positions,
            "actual_declaration_id":DECLARATION_ID,"legacy_generated_body_map":False,
            "raw_stdout":rec(stdout),"raw_stderr":rec(stderr),"report_sha256":sha(raw(report_path))}


def main():
    global _PHASE,_PROOF
    p=argparse.ArgumentParser(description=__doc__)
    for k in ("compiler","prior-artifact","out"):
        p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args()
    compiler=canonical(a.compiler)
    out=a.out
    req(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not os.path.lexists(out)
        and not compiler.is_relative_to(out),"different fresh disjoint legacy evidence root")
    out.mkdir(mode=0o700)
    _PROOF=out
    generated=out/"generated-manualEdit"
    _PHASE="restore_disclosed_exact_historical_failed_crate_only"
    prior=restore(a.prior_artifact,out,generated)
    before=census(generated)
    compiler_sha=sha(raw(compiler))
    scratch=out/"check-tmp"
    scratch.mkdir()
    report=out/"legacy-rust-check.json"
    env={k:os.environ[k] for k in ("PATH","HOME","RUSTUP_HOME") if k in os.environ}
    env.update(TMPDIR=str(scratch),LC_ALL="C",TZ="UTC",RUSTUP_TOOLCHAIN="1.93.1")
    argv=[str(compiler),"diagnose-rust","--generated",str(generated),"--report",str(report)]
    emit(out/"diagnose-rust.request.json",(json.dumps({"argv":argv,"cwd":str(out),"env":env},sort_keys=True,indent=2)+"\n").encode())
    _PHASE="one_actual_cargo_check_only_historical_emitted_crate"
    try:
        proc=subprocess.run(argv,cwd=out,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE,timeout=420,check=False)
    except subprocess.TimeoutExpired as exc:
        emit(out/"diagnose-rust.stdout",exc.stdout or b"")
        emit(out/"diagnose-rust.stderr",exc.stderr or b"")
        raise
    emit(out/"diagnose-rust.stdout",proc.stdout)
    emit(out/"diagnose-rust.stderr",proc.stderr)
    emit(out/"diagnose-rust.status.json",(json.dumps({"exit":proc.returncode},sort_keys=True)+"\n").encode())
    req(proc.returncode==2 and report.is_file(),"diagnostic-only command did not retain expected failed process report")
    _PHASE="independent_actual_hand_error_diagnostic_attribution"
    result=verify_report(report,generated,out,require_staged=True)
    req(census(generated)==before==PINS and sha(raw(compiler))==compiler_sha,
        "actual historical generated source or current diagnostic compiler changed")
    emit(out/"RESULT.json",(json.dumps({"schema":"typed-ir-disclosed-legacy-hand-cargo-diagnostics/v1","status":"PASS",
        "historical_original_pair_status":"FAILED","historical_original_build_exit":prior["exit"],
        "actual_diagnostic_cli_exit":proc.returncode,"generated_source_intact":True,"compiler_sha256":compiler_sha,
        "actual_cargo_check":result,"old_go_translation":False,"native_execution":False,
        "application_execution":False,"new_source_acquisition":False},sort_keys=True,indent=2)+"\n").encode())


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        if _PROOF is not None:
            emit(_PROOF/"STOP.json",(json.dumps({"schema":"typed-ir-disclosed-legacy-hand-cargo-diagnostics/stop-v1",
                "phase":_PHASE,"reason":str(exc),"old_go_translation":False,"native_execution":False,
                "application_execution":False},sort_keys=True)+"\n").encode())
        raise
