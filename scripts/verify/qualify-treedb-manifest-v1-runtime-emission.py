#!/usr/bin/env python3
"""One explicit V1 runtime binding attempt after independently checked exact source.

Restore the original frozen source and native reference through the existing
custody path; do not invoke the historical native application or repeat the
no-grant compiler preflight. The exact observed role roster is a request, not
an assertion that any provider, source effect or runtime behavior is valid.
Retain the first actual refusal or emitted crate and bound receipt.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import time
import types
import zipfile

HELPER_SHA = "adf92864291bd091aeba33d85f7b25ed39c2d67c993ec95cf448344b6b8e6e53"
EMPTY_QUALIFIER_SHA = "f5b5e206add04cb2ac01a38c9e921cfc3e1e6b34a1d5627dfeafe0aee548d3de"
CENSUS_ARCHIVE_BYTES = 26124057
CENSUS_ARCHIVE_SHA = "097cfb2244a6861dcf6bd6ab2079a42de23328ad5f071392f6156fbcda9e1bc8"
CENSUS_MEMBER = "v1-manifest-no-grant-proof/ACTUAL-V1-NO-GRANT-OBSERVER-CENSUS.json"
CENSUS_MEMBER_BYTES = 127570
CENSUS_MEMBER_SHA = "5b4ffc54d208a409129b8863fd15496d921f28ba3ed6b5df3a6573a6b8992951"
ROLE_SHA = "5d5ad01c40436b142e56e091894c076de290e2125dc73b31e452012ce81462df"
SOURCE_SHA = "5dfc52f45cf79f8c7d50b3105c238ed7566a0d66b02c059dac3701e7895bff1c"
NATIVE_SHA = "2b506c05fb0832bae172677b2493f28b102b33b800ba2694ced7c30b3fbcb0c1"
EMPTY_BYTES = 6696850
EMPTY_SHA = "e83af0112b648454e99c6c62adfc9433571d1539a2139b2376fb31e2d213f930"
RUNTIME_BYTES = 6702230
RUNTIME_SHA = "9a6468416e811b7f4401797b1fea2cc85e498575cb24e0e48a1c2ddbeb5bc076"
OLD_PATH_ROLE = "stock_filepath_base_dir_fromslash_checked"
RUNTIME_PATH_ROLE = "stock_filepath_base_dir_fromslash_runtime_checked"
NESTED_PINS = {
    "actual_dual_use_sha256": "e9161a739ed908787910c53cdcb09dc59cbc4a8b7a4342f96b3a56aaf25111bd",
    "actual_local_use_sha256": "8c162c3e37530981122aa38e0c5dd99d335ea812f0de0d7a94bf28157bb6f870",
    "bounded_spread_append_sha256": "4129c522e4506c7592f3bc9708a1cd39b757a13adb8f3ffa4ff0b9e74b548a91",
    "copyout_receipt_sha256": "a0024d0e327fe083653e1bab43dedbd9fef4eb4549980468d3c82ecdf577ba9d",
    "guarded_resource_wrap_sha256": "18f24a4d48ca1bc2f04791abd50e5d7808f3c6ff5cc820e923451600e2966ff7",
    "lexical_source_sha256": "e353a53006999453f7d5ce060a3de4ab024ea062243c39143a7b38400bf870b6",
    "local_owned_types_sha256": "db23c139adc9d8464f51e4e49b4e69f22a67f972b2e56b7179880dfc88370761",
    "parse_uint_source_sha256": "c0235501dc23d3543ffe8eb223749576488b7494974f5d4a2785e8d5ca1bf773"
}
TIMEOUT = 3600
PHASE = "authenticate_runtime_request"
PROOF = None
LAUNCHED = False

def req(ok, reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def record(path):
    req(path.is_absolute() and path.resolve(strict=True) == path
        and stat.S_ISREG(path.lstat().st_mode), "different actual physical input")
    raw = path.read_bytes()
    return {"path":str(path), "bytes":len(raw), "sha256":sha(raw)}

def exact_module(path, pin, name):
    req(record(path)["sha256"] == pin, "different exact helper: " + str(path))
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(path.read_bytes(), str(path), "exec"), module.__dict__)
    return module

def no_duplicate(pairs):
    out = {}
    for key, value in pairs:
        req(key not in out, "duplicate exact JSON key")
        out[key] = value
    return out

def doc(raw):
    return json.loads(raw, object_pairs_hook=no_duplicate,
                      parse_constant=lambda x: (_ for _ in ()).throw(ValueError(x)))

def canonical(value):
    return json.dumps(value, ensure_ascii=False, allow_nan=False,
        separators=(",", ":"), sort_keys=False).encode("utf-8")

def read_census(path):
    pin = record(path)
    req((pin["bytes"],pin["sha256"]) == (CENSUS_ARCHIVE_BYTES,CENSUS_ARCHIVE_SHA),
        "different independently authenticated current #898 no-grant raw archive")
    with zipfile.ZipFile(path) as archive:
        matches = [x for x in archive.infolist() if x.filename == CENSUS_MEMBER]
        req(len(matches) == 1 and matches[0].file_size == CENSUS_MEMBER_BYTES
            and stat.S_IFMT(matches[0].external_attr >> 16) == stat.S_IFREG
            and not (matches[0].flag_bits & 1), "different exact census member extent or type")
        raw = archive.read(matches[0])
    req((len(raw),sha(raw)) == (CENSUS_MEMBER_BYTES,CENSUS_MEMBER_SHA),
        "different exact current actual checked-source census")
    census = doc(raw)
    req(set(census)=={"schema","program_scope","manifest_sha256","source_sha256",
                     "native_binary_sha256","roles","v5_source_evidence"}
        and census["schema"]=="typed-ir-dependency-capsule-observer-census/v1"
        and census["program_scope"]=="fixed_command_pre_emission_no_grant"
        and census["source_sha256"]==SOURCE_SHA and census["native_binary_sha256"]==NATIVE_SHA
        and census["manifest_sha256"]==EMPTY_SHA,
        "different actual no-grant identity")
    observed = census["roles"]
    req(type(observed) is list and len(observed)==28
        and all(type(x) is dict and set(x)=={"role","observed_packages"}
                and type(x["role"]) is str and x["role"]
                and type(x["observed_packages"]) is list
                and all(type(p) is str and p for p in x["observed_packages"])
                and x["observed_packages"]==sorted(set(x["observed_packages"])) for x in observed)
        and len({x["role"] for x in observed})==28, "different exact complete observed role roster")
    rows = [{"role":x["role"],"observed_packages":x["observed_packages"]} for x in observed]
    req(sha(canonical(rows))==ROLE_SHA and
        [x for x in rows if x["role"]=="capsule.lexical"]==
        [{"role":"capsule.lexical","observed_packages":["path/filepath","strings"]}],
        "different exact current measured compact provider role and lexical package scope")
    nested = census["v5_source_evidence"]
    req(nested["schema"]=="go2rust-v5-checked-source-preflight/v1"
        and all(nested[k] is False for k in ("provider_grant","source_effect_authority","rust_emitted"))
        and all(nested.get(k)==v for k,v in NESTED_PINS.items())
        and nested["lexical_source"]["operations"]==
        ["filepath-base","filepath-dir","filepath-from-slash","strings-has-prefix",
         "strings-has-suffix","strings-index-byte","strings-trim-prefix","strings-trim-space","strings-trim-suffix"],
        "different eight exact prior/current nested source and lexical proof digests")
    return raw, rows

def make_runtime_request(empty_raw, observed):
    req((len(empty_raw),sha(empty_raw)) == (EMPTY_BYTES,EMPTY_SHA),
        "different exact first actual empty-observer manifest")
    actual = doc(empty_raw)
    req(canonical(actual)==empty_raw and actual["schema"]=="go2rust-dependency-capsules/v5"
        and actual["provider_observers"]==[] and len(actual["packages"])==150
        and len(actual["local_packages"])==18 and len(actual["native_task_group_omissions"])==56,
        "different complete original explicit source policy")
    matches = [(i,x) for i,x in enumerate(actual["packages"]) if x["path"]=="path/filepath"]
    req(len(matches)==1, "different sole measured filepath owner")
    i, row = matches[0]
    req(row["provider"]==OLD_PATH_ROLE and row["role"]=="stock_checked"
        and [(x["name"],x["kind"]) for x in row["supported"]]==
        [(n,"function") for n in ("Base","Dir","FromSlash")],
        "different exact measured extended filepath source request")
    target = doc(empty_raw)
    target["packages"][i]["provider"] = RUNTIME_PATH_ROLE
    reason = "Exact actual #898 checked-source role scope; require current complete final observer, source and effect verification."
    specs = [dict(x,reason=reason) for x in observed]
    target["provider_observers"] = specs
    raw = canonical(target)
    req((len(raw),sha(raw))==(RUNTIME_BYTES,RUNTIME_SHA),
        "different independently reconstructed exact runtime-only manifest")
    inverse = doc(raw)
    inverse["packages"][i]["provider"] = OLD_PATH_ROLE
    inverse["provider_observers"] = []
    req(canonical(inverse)==empty_raw and target["provider_observers"]==specs
        and len(target["provider_observers"])==28,
        "runtime request inverse must reproduce every old canonical manifest byte")
    receipt = {"schema":"treedb-v1-exact-measured-runtime-request-delta/v1",
        "empty":{"bytes":len(empty_raw),"sha256":sha(empty_raw)},
        "runtime":{"bytes":len(raw),"sha256":sha(raw)},
        "role_sha256":ROLE_SHA,"actual_no_grant_census_sha256":CENSUS_MEMBER_SHA,
        "observed_role_count":len(specs),"filepath_package_index":i,
        "old_role":OLD_PATH_ROLE,"runtime_role":RUNTIME_PATH_ROLE,
        "only_changed_fields":["provider_observers","packages["+str(i)+"].provider"],
        "inverse_exact":True,"native_task_group_omissions_unchanged":56,
        "provider_request_only":True,"unverified_source_effect_authority":False}
    return raw, receipt

def run():
    global PHASE,PROOF,LAUNCHED
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("repository","compiler","compiler-toolchain-custody","evidence","native-artifact",
                 "manifest-artifact","latest-artifact","eight-artifact","preseed-artifact",
                 "candidate-artifact","no-grant-artifact"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64", "different pinned V1 runtime host")
    repo=a.repository.resolve(strict=True)
    proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof) and repo not in proof.parents
        and repo not in a.compiler.parents and os.access(a.compiler,os.X_OK),
        "different fresh runtime evidence context")
    compiler=record(a.compiler)
    tool_pin=record(a.compiler_toolchain_custody)
    tool=doc(a.compiler_toolchain_custody.read_bytes())
    req(tool["schema"]=="go2rust-v1-current-compiler-retained-go-toolchain/v1"
        and tool["actual_go_bytes"]==15434598
        and tool["actual_go_sha256"]=="d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"
        and tool["toolchain_acquired"] is False and tool["executable_invoked_by_restore"] is False,
        "different current retained compiler toolchain custody")
    go_pin=record(Path(tool["actual_go_binary"]))
    req(go_pin["bytes"]==tool["actual_go_bytes"] and go_pin["sha256"]==tool["actual_go_sha256"],
        "different exact current compiler toolchain executable")
    census_raw, rows=read_census(a.no_grant_artifact)
    proof.mkdir(mode=0o700)
    PROOF=proof
    helper=exact_module(repo/"scripts/verify/restore-treedb-manifest-v1-capsule-source-custody.py",
                        HELPER_SHA,"current_runtime_source_custody")
    old=exact_module(repo/"scripts/verify/qualify-treedb-manifest-v1-no-grant-source.py",
                     EMPTY_QUALIFIER_SHA,"prior_no_grant_delta_verifier")
    delta_receipt=[]
    def runtime_manifest_builder(empty_raw):
        raw,receipt=make_runtime_request(empty_raw,rows)
        req(not delta_receipt,"different sole exact runtime request")
        delta_receipt.append(receipt)
        return raw
    PHASE="restore_exact_original_source_cache_and_runtime_request"
    prepared=helper.prepare_manifest_v1_inputs(repo,proof,native_artifact=a.native_artifact,
        manifest_artifact=a.manifest_artifact,latest_artifact=a.latest_artifact,
        eight_artifact=a.eight_artifact,preseed_artifact=a.preseed_artifact,
        candidate_artifact=a.candidate_artifact,runtime_manifest_builder=runtime_manifest_builder)
    nd=prepared["nd"]
    req(len(delta_receipt)==1 and prepared["recheck"]() is True
        and prepared["go_pin"]["bytes"]==go_pin["bytes"] and prepared["go_pin"]["sha256"]==go_pin["sha256"]
        and prepared["source_sha256"]==SOURCE_SHA and prepared["native_binary_sha256"]==NATIVE_SHA
        and not os.access(prepared["native_binary"],os.X_OK),
        "different original source/native/toolchain runtime custody")
    old_raw=nd.raw(prepared["manifest"])
    old.verify_measured_filepath_delta(proof,prepared,old_raw,prepared["policy_receipt"]["manifest"])
    runtime_raw=nd.raw(prepared["runtime_manifest"])
    reconstructed,receipt=make_runtime_request(old_raw,rows)
    req(runtime_raw==prepared["runtime_manifest_bytes"]==reconstructed and receipt==delta_receipt[0],
        "different exact runtime-only manifest request")
    nd.emit(proof/"RETAINED-ACTUAL-NO-GRANT-CENSUS.json",census_raw)
    nd.emit_json(proof/"RUNTIME-REQUEST-DELTA.json",receipt)
    output=proof/"generated"
    argv=[str(x) for x in (a.compiler,"translate","--backend","typed-ir","--source",
        prepared["root"],"--package",prepared["selector"],"--tests","omit","--postprocess","none",
        "--out",output,"--manual-adapters",prepared["local_manifest"],
        "--manual-dependency-capsules",prepared["runtime_manifest"],"--native-init-evidence",prepared["native_manifest"])]
    env=dict(prepared["env"],GO2RUST_TYPED_IR_CAPSULE_PROGRESS="1")
    req(not os.path.lexists(output) and env["GOPROXY"]==env["GOSUMDB"]=="off"
        and env["GOVCS"]=="*:off" and env["GOENV"]=="off" and env["GOTOOLCHAIN"]=="local",
        "different cache-only current runtime request")
    nd.emit_json(proof/"runtime-translate.request.json",{"argv":argv,"cwd":str(prepared["root"]),
        "environment":env,"compiler":compiler,"compiler_toolchain_custody":tool_pin,
        "timeout_seconds":TIMEOUT,"runtime_request":receipt})
    PHASE="sole_actual_current_final_runtime_translation"
    start=time.monotonic_ns()
    LAUNCHED=True
    try:
        try:
            result=subprocess.run(argv,cwd=prepared["root"],env=env,stdin=subprocess.DEVNULL,
                                  stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=TIMEOUT,check=False)
            stdout,stderr,status=result.stdout,result.stderr,{"exit":result.returncode}
        except subprocess.TimeoutExpired as exc:
            stdout,stderr,status=exc.stdout or b"",exc.stderr or b"",{"timed_out":True}
        status.update({"elapsed_ns":time.monotonic_ns()-start,"timeout_seconds":TIMEOUT,
                       "stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr)})
        nd.emit(proof/"runtime-translate.stdout",stdout)
        nd.emit(proof/"runtime-translate.stderr",stderr)
        nd.emit_json(proof/"runtime-translate.status.json",status)
        sys.stderr.buffer.write(stderr)
        sys.stderr.flush()
    finally:
        req(prepared["recheck"]() is True and record(a.compiler)==compiler
            and record(a.compiler_toolchain_custody)==tool_pin
            and record(Path(tool["actual_go_binary"]))==go_pin,
            "different exact current runtime request or immutable source/tool custody")
    req("exit" in status,"actual final runtime translation timed out; raw phase/profile evidence retained")
    req(status["exit"]==0,"actual final runtime translation refused; raw result retained")
    PHASE="actual_emission_receipt"
    req(output.is_dir() and not output.is_symlink(),"actual successful current compiler did not emit crate")
    sidecar_raw=nd.raw(output/"go2rust-dependency-capsules.json")
    sidecar=doc(sidecar_raw)
    req(sidecar["manifest_sha256"]==sha(runtime_raw)
        and sidecar["native_receipt_sha256"]==sha(nd.raw(prepared["native_manifest"]))
        and type(sidecar["observer_scope_sha256"]) is str and len(sidecar["observer_scope_sha256"])==64,
        "different current actual emitted manifest/native/observer receipt")
    nd.emit_json(proof/"GENERATED-SNAPSHOT.json",nd.census(output))
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original597-v1-runtime-emission-attempt/v1",
        "status":"EMITTED_PENDING_INDEPENDENT_LINK_AND_RUST_EXECUTION",
        "compiler":compiler,"runtime_request":receipt,"capsule_receipt":nd.record(output/"go2rust-dependency-capsules.json"),
        "generated_snapshot":nd.record(proof/"GENERATED-SNAPSHOT.json"),
        "native_reference_stdout":nd.record(prepared["native_proof"]/"native-reference.stdout"),
        "native_reference_stderr":nd.record(prepared["native_proof"]/"native-reference.stderr"),
        "actual_translation_processes":1,"new_native_execution":False,
        "new_rust_execution":False,"new_source_acquisition":False,
        "database_open":False,"reader_597_claim":False})

if __name__=="__main__":
    try:
        run()
    except (OSError,ValueError,TypeError,KeyError,IndexError,AttributeError,RuntimeError,zipfile.BadZipFile) as exc:
        if PROOF is not None:
            with (PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"schema":"treedb-original597-v1-runtime-emission-stop/v1","phase":PHASE,
                    "reason":str(exc),"actual_final_translation_launched":LAUNCHED,
                    "runtime_request_is_not_provider_or_effect_proof":True,
                    "new_native_execution":False,"new_rust_execution":False,"new_source_acquisition":False},
                    out,sort_keys=True)
                out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
