"""Bind only the root-reviewed exact actual RootPage no-grant observer census.

Pure final policy seam. No translation, Go/Rust/native command, file
acquisition or source/ABI/startup authority. The current raw no-grant
census and current actual compiler/source/native/selection/candidate
identity must match the exact reviewed proof, not a broader ceiling.
"""
import hashlib
import json
from pathlib import Path
import stat

APPROVED_SCOPE_SHA = "6c252bc0304a9e8d9694ceab840d5903257cb0b6132b29793429628ff81e3dfd"
APPROVED_SCOPE_BYTES = 13488
PROPOSAL_SHA = "851f69bd7b42bcde646170240a0a6d8d649d837d341a5f563b657c325209fdfd"
CENSUS_SHA = "fbbc65ee4bb854b464974a6d715203bf170b4d5fbea51f40ba30aa0bb8d92108"
CENSUS_BYTES = 2894
PRIOR_CENSUS_SHA = "8d5ec0350be65abc36a4c4f65531cbcafd95f5b4f5cb4e4a76623afa7a6a2ca2"
PRIOR_CENSUS_BYTES = 2820
COMPILER_SHA = "442484502b09085aa5a6922edc85a52d7fab0561ac2e874d5b5790f9305689d1"
NATIVE_BINARY_SHA = "ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
SOURCE_SHA = "a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
SOURCE_BYTES = 1227501
CANDIDATE_SHA = "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
CANDIDATE_BYTES = 15224232
LIST_SHA = "4de0c5ad509b3c64df9501ce3f75406589251b80ab2a23fc9ee4fc92dcf4b001"
LIST_BYTES = 440620
LINKED_SHA = "be91241acb4cab3b632e2680fb6b9d03bbcd1ec825363f99d391935839f75b1f"
LINKED_BYTES = 31860
PREFLIGHT_SHA = "bc2d2d98026d2629d6734b37184f741617b1046ed7d4a2d2f6d4134602c43096"
PREFLIGHT_BYTES = 6683448
BOUND_OBSERVER_ARRAY_SHA = "2fbf35d1557a14d23eef0966a13c9dbd362a890659085568561bc12c813fca36"
BOUND_OBSERVER_ARRAY_BYTES = 7307
BOUND_MANIFEST_BYTES = 6690753
EXPECTED_STOCK_INTERFACE = ["bytes","encoding/binary","errors","fmt"]


def req(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def exact_bytes(raw, count, digest, detail):
    req(type(raw) is bytes and len(raw)==count and sha(raw)==digest,
        "different exact "+detail+" raw bytes")
    return raw


def decode(raw):
    def unique(items):
        result={}
        for key,value in items:
            req(key not in result,"duplicate exact reviewed policy JSON key")
            result[key]=value
        return result
    def invalid(_):
        raise ValueError("invalid exact reviewed policy JSON numeric constant")
    return json.loads(raw.decode("utf-8"),object_pairs_hook=unique,parse_constant=invalid)


def keys(value, expected, detail):
    req(type(value) is dict and set(value)==set(expected.split()),
        "different exact "+detail+" JSON fields")


def canonical(value):
    # Same physically pinned original policy materializer serialization.
    return json.dumps(value,ensure_ascii=False,separators=(",",":"),allow_nan=False).encode("utf-8")


def reviewed_scope_bytes(path):
    path=Path(path).absolute()
    req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact canonical reviewed current observer scope path")
    return exact_bytes(path.read_bytes(),APPROVED_SCOPE_BYTES,APPROVED_SCOPE_SHA,
                       "root-approved measured observer policy")


def bind_root_page_observers(census_raw, reviewed_scope_path, preflight_manifest, *,
                             compiler_sha256, native_source, native_candidates,
                             native_listed, native_linked, native_binary_sha256):
    """Return only final actual role rows after exact root-reviewed custody.

    All actual retained raw input bytes were obtained and rejoined by the
    enclosing original-source/native custody workflow. The caller also
    independently verifies actual retained compiler and native binary
    file custody. No recompiled binary, other source, other corpus or
    different pre-emission observer census is covered by these rows.
    """
    req(compiler_sha256==COMPILER_SHA and native_binary_sha256==NATIVE_BINARY_SHA,
        "different actual reviewed pre-emission compiler or original native binary")
    exact_bytes(native_source,SOURCE_BYTES,SOURCE_SHA,"current original native source snapshot")
    exact_bytes(native_candidates,CANDIDATE_BYTES,CANDIDATE_SHA,"current original source candidates")
    exact_bytes(native_listed,LIST_BYTES,LIST_SHA,"current original native selection listing")
    exact_bytes(native_linked,LINKED_BYTES,LINKED_SHA,"current original linked native initializer metadata")
    preflight=decode(exact_bytes(preflight_manifest,PREFLIGHT_BYTES,PREFLIGHT_SHA,
                                  "current original no-grant source policy"))
    req(type(preflight) is dict and preflight.get("schema")=="go2rust-dependency-capsules/v4"
        and preflight.get("provider_observers")==[] and canonical(preflight)==preflight_manifest,
        "different exact empty current pre-emission observer policy")
    actual=decode(exact_bytes(census_raw,CENSUS_BYTES,CENSUS_SHA,"current actual no-grant observer census"))
    keys(actual,"schema program_scope source_sha256 native_binary_sha256 manifest_sha256 roles",
         "actual stopped no-grant observer census")
    req(actual["schema"]=="typed-ir-dependency-capsule-observer-census/v1"
        and actual["program_scope"]=="fixed_command_pre_emission_no_grant"
        and actual["source_sha256"]==SOURCE_SHA and actual["native_binary_sha256"]==NATIVE_BINARY_SHA
        and actual["manifest_sha256"]==PREFLIGHT_SHA,
        "different actual current measured no-grant observer authority")

    approved=decode(reviewed_scope_bytes(reviewed_scope_path))
    keys(approved,"schema scope reviewed_proposal_sha256 approval current_census prior_census "
         "actual_current_no_grant source_scope roles forbidden_roles contract","root-approved measured current scope")
    req(approved["schema"]=="treedb-root-page-v4-reviewed-provider-observer-policy/v1"
        and approved["reviewed_proposal_sha256"]==PROPOSAL_SHA
        and approved["approval"]=={
            "decision":"root-approved-exact-current-measured-observer-rows",
            "proposal_sha256":PROPOSAL_SHA,"census_sha256":CENSUS_SHA,"role_count":25},
        "different exact root-approved current measured role review")
    req(approved["current_census"]=={"sha256":CENSUS_SHA,"bytes":CENSUS_BYTES,"roles":25,
             "program_scope":"fixed_command_pre_emission_no_grant","actual_no_grant_exit":2,
             "actual_stdout_bytes":0,"actual_output_crate":False}
        and approved["prior_census"]=={"sha256":PRIOR_CENSUS_SHA,"bytes":PRIOR_CENSUS_BYTES,
             "roles":24,"unchanged_roles":24,"changed_roles":0,"removed_roles":0,
             "added_roles":[{"role":"manual.init.2","observed_packages":[]}]},
        "different actual measured prior/current exact observer delta")
    custody=approved["actual_current_no_grant"]
    req(custody["compiler_sha256"]==COMPILER_SHA and custody["compiler_bytes"]==40061634
        and custody["proof_sha256"]=="96c38511af4479b1e2d44f627c6e5ce17e7fa78aef0e09eab0937b225ba57d09"
        and custody["head"]=="2984b27e981ec1775670ff8f8c7e69e851754ef6" and custody["compiler_tree"]=="d8b3533b99c7914bb79422b2c13867dd9603d6b4"
        and custody["artifact_id"]==17810466763
        and custody["artifact_sha256"]=="27fae77d8c8398555d2f0c35490052110b0b1da39b6695b2a537e137c0ef56a2",
        "different actual retained reviewed no-grant process/compiler proof")
    scope=approved["source_scope"]
    req(scope["source_sha256"]==SOURCE_SHA and scope["source_bytes"]==SOURCE_BYTES
        and scope["native_binary_sha256"]==NATIVE_BINARY_SHA and scope["native_binary_bytes"]==3434953
        and scope["candidate_sha256"]==CANDIDATE_SHA and scope["candidate_bytes"]==CANDIDATE_BYTES
        and scope["native_listed_sha256"]==LIST_SHA and scope["native_listed_bytes"]==LIST_BYTES
        and scope["native_linked_sha256"]==LINKED_SHA and scope["native_linked_bytes"]==LINKED_BYTES
        and scope["preflight_manifest_sha256"]==PREFLIGHT_SHA and scope["preflight_manifest_bytes"]==PREFLIGHT_BYTES,
        "different actual reviewed original current native/source policy authority")

    rows,rules=actual["roles"],approved["roles"]
    req(type(rows) is list and type(rules) is list and len(rows)==len(rules)==25,
        "different exact complete measured/approved observer role count")
    result=[];seen={}
    for measured,rule in zip(rows,rules,strict=True):
        keys(measured,"role observed_packages","actual observer role")
        keys(rule,"role required match observed_packages reason","root-approved exact observer role")
        role,names=measured["role"],measured["observed_packages"]
        req(type(role) is str and role and role not in seen and role not in approved["forbidden_roles"]
            and rule["role"]==role and rule["required"] is True and rule["match"]=="exact"
            and type(names) is list and all(type(name) is str and name for name in names)
            and names==sorted(set(names)) and names==rule["observed_packages"]
            and type(rule["reason"]) is str and bool(rule["reason"]),
            "different exact root-approved current observer role: "+str(role))
        seen[role]=names
        result.append({"role":role,"observed_packages":list(names),"reason":rule["reason"]})
    req(list(seen)==sorted(seen) and seen.get("stock")==seen.get("interface")==EXPECTED_STOCK_INTERFACE
        and all(seen.get(role)==[] for role in ("manual.body.1","manual.init.1","manual.init.2","manual.plan")),
        "different exact measured stock/interface or hand observer boundary")
    role_raw=exact_bytes(canonical(result),BOUND_OBSERVER_ARRAY_BYTES,BOUND_OBSERVER_ARRAY_SHA,
                         "root-approved final provider observer array")
    # Derive the canonical final manifest only by replacing the one
    # original empty provider_observers member; every other source,
    # native task and explicit member/effect policy byte stays exact.
    needle=b'"provider_observers":[]'
    req(preflight_manifest.count(needle)==1,
        "different exact unique current original empty observer member")
    raw_final=preflight_manifest.replace(needle,b'"provider_observers":'+role_raw,1)
    projected=dict(preflight)
    projected["provider_observers"]=result
    req(len(raw_final)==BOUND_MANIFEST_BYTES and canonical(projected)==raw_final,
        "different exact canonical single-member observer policy materialization")
    return result
