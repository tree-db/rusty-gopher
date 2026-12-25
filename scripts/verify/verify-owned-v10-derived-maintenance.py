#!/usr/bin/env python3
"""Actual V10 derived caller-only ownership regeneration.
The exact prior actual 16-line native and D/R reference is retained; no old
native or old generated build is replayed when all physical executable
inputs rejoin. The revised ordinary caller adds only a discarded scalar.
"""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,types,zipfile
from pathlib import Path,PurePosixPath

V7_PATH="scripts/verify/verify-owned-v7-maintenance.py"
V7_SHA="4d39fd4c21fa9f239acdead7786089c6d89dc126bd9ab99e058aa706d4972f37"
V10_PATH="scripts/verify/verify-owned-v10-derived-ordinary-caller.py"
V10_SHA="3244f4bf66e20ab7cb01ae4758c9a510e71e1cf7935e8add1bb70d74eb9077e0"
REVISED_PATH="testdata/typed_ir/neutral_owned_resource/derived_maintenance_revision/main.go"
PRIOR_ZIP=(2548082,"d42700ddbf818079bfe923a6ac432d53900e34bd84d5acdff50db34dd725d962")
PRIOR_MANIFEST=(8889,"6b74828ebcece19ee81f6a7c38c6a760a3f18b37b46eb9230d4bea98b761be11")
PRIOR_CENSUS=(5381,"718824bc78b32ed991df681385121ba1dd9488f76bb05e5a2dde1864be5f2a80")
PRIOR_RESULT=(12816,"f61fa04a263c2e799fc15975f7ffe26b40b222b5594eaae76ea4e6b0cba138f3")
REPORT="go2rust-manual-maintenance.json"
MARKER="go2rust-generated-ownership.json"
RECEIPT="go2rust-manual-adapters.json"
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def helper(path,digest):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"noncanonical exact helper")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact helper bytes")
    m=types.ModuleType(path.stem);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m

def retained_active(v7,v10,a,proof):
    v7.raw(a,(126449,"e4e18241b771b4423be84253fb01147449b0fdb711a7a00b03efb09c9d4e5829"))
    active_pins={
    "active/Cargo.lock": (
        91,
        "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"
    ),
    "active/Cargo.toml": (
        85,
        "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"
    ),
    "active/LICENSE-Go": (
        1453,
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
    ),
    "active/PATENTS-Go": (
        1303,
        "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
    ),
    "active/go2rust-generated-ownership.json": (
        13670,
        "9f441b2809d524730bfaecd365cd32caa5af0682e8c9c7ae3c84988e3f1233bf"
    ),
    "active/go2rust-manifest.json": (
        851,
        "2dbb31a1cc425532794a2f3db25d7d346939c16c29ba0725ce0bfc79fcaf9aa5"
    ),
    "active/go2rust-manual-adapters.json": (
        39012,
        "29d272db7d9ac27aad651e9cf527842544b94dab5094ae826479051bf2ac5481"
    ),
    "active/go2rust-manual-maintenance.json": (
        24277,
        "02302d61bbc8753c323039c272111083e75e640aa2c4ff3263136ad4129e13ff"
    ),
    "active/go2rust-typed-ir.json": (
        313,
        "a388810ae5b6707ada16e7ca62c30689a7d69e904ec82521250fdc45cdf64dda"
    ),
    "active/src/generated_resource.rs": (
        175,
        "e1716363a36e477c4fc8bf27e2a8fbf777026c645276785022bc919bf3538c19"
    ),
    "active/src/go/cmd/probe/main.rs": (
        69930,
        "ca0a5eae92c3599dd1d553d0a6f6155a3af3fb7d30eb55705e8c794226952157"
    ),
    "active/src/go/roster/cursor.rs": (
        12815,
        "4e6ba17a786d2eb895b42c8254b9ac0d4b16f16e6468ae3fc16dcace4316c6fc"
    ),
    "active/src/go/roster/roster.rs": (
        7819,
        "f2460752b1b3b9b06bd3a819dc29bd6529bf759ecfb24f7a576bc180757dc263"
    ),
    "active/src/go_callable.rs": (
        4908,
        "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
    ),
    "active/src/go_exit.rs": (
        4859,
        "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"
    ),
    "active/src/go_fmt_scalar.rs": (
        77657,
        "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
    ),
    "active/src/go_interface.rs": (
        21738,
        "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
    ),
    "active/src/go_interface_std.rs": (
        12871,
        "eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"
    ),
    "active/src/go_map.rs": (
        6971,
        "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"
    ),
    "active/src/go_memory.rs": (
        26913,
        "996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79"
    ),
    "active/src/go_memory_types.rs": (
        134,
        "9d1f00a627784d5f0dc7c58fdcf5857cb52df17b77c6556674df4b865079a0d4"
    ),
    "active/src/go_native_derived_copy.rs": (
        3075,
        "aad5ea7869489d398005c25105fcf10d4ab6eca410a188adb0450850cc26fa87"
    ),
    "active/src/go_native_local_resource.rs": (
        6909,
        "47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc"
    ),
    "active/src/go_native_owned_resource_lifecycle.rs": (
        17102,
        "2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678"
    ),
    "active/src/go_native_readonly_snapshot.rs": (
        8816,
        "378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d"
    ),
    "active/src/go_string_range.rs": (
        2044,
        "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"
    ),
    "active/src/hand_operations.rs": (
        2386,
        "9821f46dcc1683fbf91633cb2716a3d90567f32a6bdf2a1196e439718f8353a6"
    ),
    "active/src/ir_pkg_1_g_main.rs": (
        83,
        "129735df8cc7532e66102805b6ccd7a4a83c366ac8e2ebe9e6050fa13d4b532f"
    ),
    "active/src/ir_pkg_2_g_roster.rs": (
        668,
        "3be72ad2c9d98061336ca5bcc569e1244613dc0cda46e6f83b77579ab702088b"
    ),
    "active/src/main.rs": (
        942,
        "9371922dbcf79c3c14519692e86e14fe4fddde06376762e85caa95898b085f89"
    ),
    "active/src/manual_adapter_1.rs": (
        1451,
        "fd26e268f4eb8ac851c27fba3fb437b4efe06ecb753cb46535547527afa4c232"
    ),
    "active/src/manual_adapter_10.rs": (
        6125,
        "557f5da96593533efb679747d296cba977dc63793c6a36e12b2fc5cecae165bb"
    ),
    "active/src/manual_adapter_11.rs": (
        932,
        "1b0561aeb85837063349df4fee7d0b4d5b0bbe74f59245983fcfb30070539162"
    ),
    "active/src/manual_adapter_2.rs": (
        1295,
        "4ccb83a025b21f50ea72ae83ddb168e62916aa6e9c55fe631b6f5a8e4ccfeffa"
    ),
    "active/src/manual_adapter_3.rs": (
        1265,
        "03b2a1fb828247c79b453c7b78ad46a739bab29505e258622ee3e841e83bc934"
    ),
    "active/src/manual_adapter_4.rs": (
        1278,
        "7844e93e9d9232a067d4ac3899ca479cceaeb0e43f85bcb811481fac9a70a108"
    ),
    "active/src/manual_adapter_5.rs": (
        1491,
        "631ce911fdcda4d23f99879917bc4844ea78227d85cecee1d8f1003f54af475e"
    ),
    "active/src/manual_adapter_6.rs": (
        1031,
        "8dd85e75a3b2a4c4215c187e47bbb9d91525efd26f617d5d6ce22340a0ea303d"
    ),
    "active/src/manual_adapter_7.rs": (
        1139,
        "5a077c535d64d37e04fa781b318334f8722a248643899592d5b38fae780ad531"
    ),
    "active/src/manual_adapter_9.rs": (
        1099,
        "42203c2286aa1de880602fd95a5fadd40ef1ba5fe399888c5faec4921a7489af"
    ),
    "active/src/manual_adapter_8.rs": (
        1255,
        "2d6efedc49b1f54c64c87e9e35780e927f86907242ffc5836e72f518a44c8b41"
    ),
    "active/src/typed_ir_runtime.rs": (
        279,
        "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"
    )
}
    retained_pins={
    "ACTIVE-INPUTS.json": (
        765,
        "4499c9ca2c8bb8760c1573872e5b0b0d397de8f95334913558b18b41355e874c"
    ),
    "REVISED-INPUTS.json": (
        765,
        "8af00931bc049de5207ef4d71c25d4759c01d9c787a3d8923dd5aef88f8dca22"
    ),
    "ACTUAL-COMPILER.json": (
        104,
        "839dc2edb8e860dcfea5c8fe116eec6a5af09e40e58804eed56893343b86b62b"
    ),
    "STOP.json": (
        135,
        "48623d2eb6fa428747ba26125a3b39cc7932fc6fbd33471d801d3f3e0956e122"
    ),
    "active-maintained-translate.request.json": (
        1866,
        "4570f47ab1387db51c8e243e384d31bbbc63564bfb988ad7ed3107c51d8f8ec2"
    ),
    "active-maintained-translate.status.json": (
        277,
        "856f0f0be185fa5eabfddc124cd38dd6af7d73cdb19b7486452942196770f8ff"
    ),
    "active-maintained-translate.stderr": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "active-maintained-translate.stdout": (
        854,
        "5f2c3f54e909ccbe44d5c629765f11a83536740e9417b11c2a7d197961b07b84"
    ),
    "actual-derived-maintenance-unit.request.json": (
        1318,
        "868fe880791716373c622ddedec51d2bf14a4151e6ead63465725e8a014f2acd"
    ),
    "actual-derived-maintenance-unit.status.json": (
        278,
        "3e4c4d0819882176b7e163cffe59e3eb4dee2d798ecc4ebc1355d1b56c4c8faf"
    ),
    "actual-derived-maintenance-unit.stderr": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "actual-derived-maintenance-unit.stdout": (
        54,
        "51cd2521cfa33793fe569a3806267fbb92ce8f2f82043f38ff6f4e78c535e12a"
    ),
    "compiler-build.request.json": (
        1340,
        "e5681a181154350e42aa635ab62a540d3c314eb84139afd841c9ed41d47790df"
    ),
    "compiler-build.status.json": (
        277,
        "c3abf0528c205d36b10b910c31977d6c215fba3ebcca55cb484df6cf7de67a8b"
    ),
    "compiler-build.stderr": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "compiler-build.stdout": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "retained/GENERATED-PHYSICAL-CENSUS.json": (
        5381,
        "718824bc78b32ed991df681385121ba1dd9488f76bb05e5a2dde1864be5f2a80"
    ),
    "retained/LINKED-RUST.json": (
        4485,
        "b80dbe8f51084373d28c3030ed81ccbf08f0ea6866e2afa7eeaeb495d1d00ab2"
    ),
    "retained/RESULT.json": (
        12816,
        "f61fa04a263c2e799fc15975f7ffe26b40b222b5594eaae76ea4e6b0cba138f3"
    ),
    "retained/adapters.json": (
        8889,
        "6b74828ebcece19ee81f6a7c38c6a760a3f18b37b46eb9230d4bea98b761be11"
    ),
    "retained/debug-application.status.json": (
        275,
        "50b37cf1a57ff9d069c55b3dea7f24bf2c255be20fae9345bdadcc6c68b3ff81"
    ),
    "retained/debug-application.stderr": (
        448,
        "33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255"
    ),
    "retained/debug-application.stdout": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "retained/release-application.status.json": (
        275,
        "b38ab75eb30f3280663134ce8f14540355814402a2df12067965ebc2f0e8b0f1"
    ),
    "retained/release-application.stderr": (
        448,
        "33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255"
    ),
    "retained/release-application.stdout": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ),
    "retained/retained-native-run.status.json": (
        275,
        "4d4774acce076fdcd7f94404c84592b9d4b08c9bb38ce0e1a1ec138964d8e1f6"
    ),
    "retained/retained-native-run.stderr": (
        448,
        "33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255"
    ),
    "retained/retained-native-run.stdout": (
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    )
}
    with zipfile.ZipFile(a) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==95 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG)
            and not PurePosixPath(i.filename).is_absolute() and PurePosixPath(i.filename).as_posix()==i.filename
            and all(x not in (".","..") for x in PurePosixPath(i.filename).parts) and "\\" not in i.filename for i in rows),
            "different exact previous active V10 archive scope")
        req({n for n in names if n.startswith("active/")}==set(active_pins),"different exact previous active 42-file export")
        for name,expected in active_pins.items():
            data=z.read(name);req((len(data),sha(data))==expected,"different actual prior active file "+name)
            v7.write(proof/name,data)
        for name,expected in retained_pins.items():
            data=z.read(name);req((len(data),sha(data))==expected,"different actual retained active process/member "+name)
            v7.write(proof/"retained-active"/name,data)
    old=proof/"retained-active"
    expected_stop=v7.strict_json(v7.raw(old/"STOP.json"))
    req(expected_stop=={"phase":"actual_active_derived_ownership","reason":"different exact derived stable source/hand/child/generated Copy report"},
        "different measured prior harness-only failure")
    for tag in ("actual-derived-maintenance-unit","compiler-build","active-maintained-translate"):
        status=v7.strict_json(v7.raw(old/(tag+".status.json")))
        out=v7.raw(old/(tag+".stdout"));err=v7.raw(old/(tag+".stderr"))
        req(status["exit"]==0 and status["stdout"]==pin(out) and status["stderr"]==pin(err),"different retained successful actual process "+tag)
    manifest=v7.raw(old/"retained/adapters.json",PRIOR_MANIFEST)
    prior=v7.strict_json(v7.raw(old/"retained/GENERATED-PHYSICAL-CENSUS.json",PRIOR_CENSUS))
    links=v7.strict_json(v7.raw(old/"retained/LINKED-RUST.json"))
    req(len(prior)==40 and len(links)==33 and all(prior[n]==r for n,r in links.items()),"different exact prior actual generated/linked custody")
    for tag in ("retained-native-run","debug-application","release-application"):
        status=v7.strict_json(v7.raw(old/"retained"/(tag+".status.json")))
        out=v7.raw(old/"retained"/(tag+".stdout"));err=v7.raw(old/"retained"/(tag+".stderr"))
        req(status["exit"]==0 and status["stdout"]==pin(out) and status["stderr"]==pin(err) and out==b"" and err==v10.EXPECTED,
            "different prior native/Rust exact reference")
    archived={n[7:]:{"bytes":pair[0],"sha256":pair[1]} for n,pair in active_pins.items()}
    req(v7.census(proof/"active")==archived and len(archived)==42,"different exact restored active output")
    compiler=v7.strict_json(v7.raw(old/"ACTUAL-COMPILER.json"))
    report=v7.strict_json(v7.raw(proof/"active"/REPORT))
    req(report["compiler_sha256"]==compiler["sha256"],"different actual prior compiler/report signature")
    return manifest,prior,links,archived,compiler,v7.strict_json(v7.raw(old/"ACTIVE-INPUTS.json")),v7.strict_json(v7.raw(old/"REVISED-INPUTS.json"))

def check(v7,v10,out,manifest_bytes,source_data,compiler):
    actual=v7.census(out);manifest=v10.check_manifest(manifest_bytes)
    # Rejoin the actual current caller source and physical spans, rather than
    # treating the old caller's byte offsets/instance IDs as stable ABI.
    original_pin=v10.SOURCE_PINS["cmd/probe/main.go"]
    v10.SOURCE_PINS["cmd/probe/main.go"]=sha(source_data["cmd/probe/main.go"])
    try:v10.check_receipts(out,manifest,manifest_bytes,actual,source_data)
    finally:v10.SOURCE_PINS["cmd/probe/main.go"]=original_pin
    rr=v7.raw(out/RECEIPT);report=v7.strict_json(v7.raw(out/REPORT));ledger=v7.strict_json(v7.raw(out/MARKER));receipt=v7.strict_json(rr)
    g=report["derived_group"];owned=receipt["owned_resource"];child=owned["derived"]
    req(report["schema"]=="go2rust-manual-maintenance/owned-derived-v2" and report["manual_bodies"]==11 and report["generated_bodies"]>0
        and report["explicitly_promoted"]==[] and report["candidate_id"]==""
        and report["manual_manifest_sha256"]==sha(manifest_bytes) and report["compiler_sha256"]==compiler["sha256"]
        and report["actual_adapter_receipt_sha256"]==sha(rr),"different exact current derived maintenance report")
    req(g["manifest"]==manifest and g["owner_id"]==owned["id"]==v10.RESOURCE_ID and g["child_id"]==child["id"]==v10.CHILD_ID
        and g["interface"]==child["interface"] and g["derive_id"]==child["derive_declaration"] and g["parent_field"]==child["parent_field"]
        and g["hand_input"]=="hand_operations.rs" and g["hand_snapshot"]==owned["hand_path"]=="src/hand_operations.rs"
        and g["hand_sha256"]==owned["hand_sha256"]==v10.HAND_SHA==actual[g["hand_snapshot"]]["sha256"]
        and g["generated_method"]==dict(child["generated_method"],original_rust_sha256="")
        and report["generated_counterpart_sha256"]==child["generated_method"]["original_rust_sha256"]
        ==actual[child["generated_method"]["original_rust"]]["sha256"]
        and report["runtime_sha256"]==owned["runtime_sha256"]
        and set(g["error_roots"])=={x["id"] for x in owned["error_roots"]},
        "different exact derived stable source/hand/child/generated Copy report")
    rows=report["declarations"];by_id={x["declaration_id"]:x for x in receipt["adapters"]}
    specs={x["id"]:x for x in manifest["adapters"] if x["mode"]!="generated_method"}
    req(len(rows)==len(by_id)==len(specs)==11 and [r["id"] for r in rows]==sorted(specs)
        and set(by_id)==set(specs) and child["generated_method"]["declaration"] not in by_id,
        "different actual eleven manual operations vs original generated Copy")
    for row in rows:
        sp=specs[row["id"]];a=by_id[row["id"]]
        req(row["ownership"]=="manual" and row["signature_sha256"]==sp["abi_sha256"]==a["owned_abi_sha256"]
            and row["go_file"]==sp["go_file"] and row["go_sha256"]==sp["go_sha256"]==sha(source_data[sp["go_file"]])
            and row["declaration_sha256"]==sp["declaration_sha256"] and row["body_sha256"]==sp["body_sha256"]
            and row["rust_input"]==g["hand_input"] and row["rust_sha256"]==g["hand_sha256"]
            and row["snapshot_path"]==g["hand_snapshot"] and row["wrapper_path"]==a["wrapper_path"]
            and row["counterpart"]==a["original_rust"] and actual[a["wrapper_path"]]["sha256"]==a["wrapper_sha256"],
            "different actual per-function hand/counterpart ownership")
    req(ledger["schema"]=="go2rust-generated-ownership/owned-derived-v2" and ledger["child_id"]==g["child_id"]
        and ledger["generated_declaration"]==child["generated_method"]["declaration"]
        and ledger["generated_counterpart"]==child["generated_method"]["original_rust"]
        and ledger["actual_adapter_receipt_sha256"]==sha(rr),"different derived ownership role")
    physical={x["path"]:x for x in ledger["files"]}
    req(len(physical)==len(ledger["files"])==len(actual)-1 and set(physical)==set(actual)-{MARKER}
        and all({"bytes":x["bytes"],"sha256":x["sha256"]}==actual[n] for n,x in physical.items()),"different physical exact ownership ledger")
    req(ledger["group"]=={"id":g["owner_id"],"input":g["hand_input"],"snapshot":g["hand_snapshot"],"sha256":g["hand_sha256"],
        "members":[{"id":x["id"],"wrapper":x["wrapper_path"]} for x in rows]},"different exact shared group wrapper membership")
    req(physical[g["hand_snapshot"]]["role"]=="manual_resource_snapshot"
        and sum(x["role"]=="manual_resource_snapshot" for x in physical.values())==1
        and sum(x["role"]=="manual_resource_wrapper" for x in physical.values())==11
        and physical[ledger["generated_counterpart"]]["role"]=="go_counterpart",
        "different one shared hand snapshot and generated Copy counterpart roles")
    for row in rows:
        w=physical[row["wrapper_path"]];cp=physical[row["counterpart"]]
        req(w["role"]=="manual_resource_wrapper" and w["owner"]==row["id"] and w["input"]==g["hand_input"]
            and w["input_sha256"]==g["hand_sha256"] and cp["role"]=="go_counterpart" and cp["input"]==row["go_file"]
            and cp["input_sha256"]==row["go_sha256"],"different complete manual wrapper/counterpart ownership")
    main=physical["src/go/cmd/probe/main.rs"]
    req(main["role"]=="go_counterpart" and main["input"]=="cmd/probe/main.go" and main["input_sha256"]==sha(source_data["cmd/probe/main.go"]),
        "different actual generated ordinary caller ownership")
    return actual,report,ledger
def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser()
    parser.add_argument("--repository",type=Path,required=True)
    parser.add_argument("--evidence",type=Path,required=True)
    parser.add_argument("--retained-active-proof",type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not proof.exists() and repo not in proof.parents,
        "different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    v7=helper(repo/V7_PATH,V7_SHA);v10=helper(repo/V10_PATH,V10_SHA)
    raw=v7.raw;run=v7.run;emit=v7.emit;write=v7.write;freeze=v7.freeze;census=v7.census
    GO_PIN=v10.GO_PIN;RUST_PIN=v10.RUST_PIN;CARGO_PIN=v10.CARGO_PIN
    PHASE="retained_actual_derived_and_exact_caller_source"
    manifest_bytes,prior,prior_linked,archived_active,previous_compiler,prior_source,prior_revised=retained_active(v7,v10,a.retained_active_proof,proof)
    source_data={n:raw(repo/v10.FIXTURE/n) for n in v10.SOURCE_PINS}
    req(all(sha(source_data[n])==digest for n,digest in v10.SOURCE_PINS.items()),"different exact original source bytes")
    hand=raw(repo/v10.HAND_SOURCE);req(sha(hand)==v10.HAND_SHA,"different exact shared hand source")
    revised=raw(repo/REVISED_PATH);orig=source_data["cmd/probe/main.go"]
    req(sha(revised)=="2eed9741cbdb1934ece0d1a10749399a43a772e634dbcf4efad74ae738d38461"
        and orig.count(b"func main() {\n")==1
        and revised==orig.replace(b"func main() {\n",b"func main() {\n\tregenerationMarker := int64(7)\n\t_ = regenerationMarker\n",1),
        "different exact discarded scalar caller-only change")
    changed_data=dict(source_data,**{"cmd/probe/main.go":revised})
    def stage(name,data):
        root=work/name;root.mkdir()
        for n,b in data.items():write(root/n,b)
        write(root/"hand_operations.rs",hand);write(root/"adapters.json",manifest_bytes);freeze(root);return root
    original=stage("source-active",source_data);changed=stage("source-revised",changed_data)
    src_before=census(original);new_src=census(changed)
    req(set(src_before)==set(new_src) and {n for n in src_before if src_before[n]!=new_src[n]}=={"cmd/probe/main.go"},
        "different true caller-only input ownership")
    req(src_before==prior_source and new_src==prior_revised,"different actual original/revised prior source census")
    emit(proof/"ACTIVE-INPUTS.json",src_before);emit(proof/"REVISED-INPUTS.json",new_src)
    PHASE="actual_tools_and_compiler"
    go=Path(shutil.which("go") or "").resolve(strict=True);raw(go,GO_PIN)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,launch)[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST_PIN);raw(cargo,CARGO_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir();gcache=work/"go-cache";gcache.mkdir();gopath=work/"go-path";gopath.mkdir()
    modcache=work/"module-cache";modcache.mkdir();cargo_home=work/"cargo-home";cargo_home.mkdir()
    target=work/"cargo-target";target.mkdir()
    for n in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip"):
        physical=rust.parent/n if n in ("cargo","rustc","rustdoc") else Path(shutil.which(n) or "").resolve(strict=True)
        req(physical.is_file() and os.access(physical,os.X_OK),"missing actual Rust build tool "+n)
        (tools/n).symlink_to(physical)
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=json.loads(run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different actual Go profile")
    rust_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1",
        "RUSTC":str(rust),"CARGO_HOME":str(cargo_home),"CARGO_TARGET_DIR":str(target),
        "CARGO_NET_OFFLINE":"true","LC_ALL":"C","TZ":"UTC"}
    run_env=dict(rust_env,PATH=str(empty))
    req(not shutil.which("go",path=rust_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go on Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,rust_env)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,rust_env)

    # Exact previous focused source unit and active emission already passed.
    # Rebuild only the unchanged compiler to run the newly needed revision.
    compiler=work/"go2rust";run(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,go_env,timeout=300)
    compiler_pin=pin(raw(compiler));req(compiler_pin==previous_compiler,"different exact previous successful compiler bytes");emit(proof/"ACTUAL-COMPILER.json",compiler_pin)
    compile_env=dict(go_env,PATH=str(go.parent)+":"+str(tools)+":/usr/bin:/bin")
    def translate(tag,src,out,previous=None,trusted=None,extra=(),want=0):
        args=[compiler,"translate","--backend","typed-ir","--source",src,"--package","./cmd/probe","--tests","omit","--postprocess","none",
            "--manual-adapters",src/"adapters.json","--manual-maintain","--out",out]
        if previous is not None:args+=["--manual-previous",previous]
        if trusted is not None:args+=["--manual-previous-ledger-sha256",trusted]
        args+=list(extra)
        return run(proof,tag,args,work,compile_env,timeout=300,want=want)
    PHASE="retained_actual_active_derived_ownership"
    active=proof/"active"
    active_physical,active_report,active_ledger=check(v7,v10,active,manifest_bytes,source_data,compiler_pin)
    req(active_physical==archived_active,"different exact previously emitted active output")
    freeze(active)
    exact_link_rejoin=(all(active_physical.get(n)==row for n,row in prior_linked.items())
        and all(active_physical.get(n)==prior[n] for n in ("Cargo.toml","Cargo.lock"))
        and {n for n in active_physical if n.endswith(".rs")}=={n for n in prior if n.endswith(".rs")}
        and all(active_physical.get(n)==row for n,row in prior.items() if n.endswith(".rs")))
    baseline=None
    req(exact_link_rejoin,"different previously actual active executable inputs; no active replay in resume")
    req(census(active)==active_physical and census(original)==src_before,"active source/output mutated")
    # External trusted active export anchor, separate from its own ledger.
    emit(proof/"ACTIVE-IMMUTABLE-EXPORT.json",active_physical)
    trusted_ledger=active_physical[MARKER]["sha256"]
    req(not active_report.get("previous_ledger_sha256") and sha(raw(active/MARKER))==trusted_ledger,
        "different exact explicit trusted active ledger anchor")
    PHASE="actual_caller_only_derived_regeneration"
    fresh=proof/"regenerated";translate("caller-only-regenerate",changed,fresh,active,trusted_ledger)
    fresh_physical,fresh_report,fresh_ledger=check(v7,v10,fresh,manifest_bytes,changed_data,compiler_pin)
    old_group=json.loads(json.dumps(active_report["derived_group"]));new_group=json.loads(json.dumps(fresh_report["derived_group"]))
    # Generated counterpart bytes can be re-rendered by a new compiler;
    # current caller/dispatch IR IDs are not stable hand source contracts.
    old_group["generated_method"].pop("original_rust_sha256");new_group["generated_method"].pop("original_rust_sha256")
    req(old_group==new_group and fresh_report["declarations"]==active_report["declarations"]
        and fresh_report["previous_ledger_sha256"]==trusted_ledger
        and fresh_report["source_sha256"]!=active_report["source_sha256"]
        and fresh_physical["src/go/cmd/probe/main.rs"]!=active_physical["src/go/cmd/probe/main.rs"]
        and fresh_physical["src/hand_operations.rs"]==active_physical["src/hand_operations.rs"]
        and census(active)==active_physical,"different true regenerated caller/manual ownership")
    freeze(fresh)
    PHASE="actual_adverse_derived_ownership_controls"
    def mutable_copy(src,name):
        dst=work/name;shutil.copytree(src,dst,symlinks=True)
        for p in [dst,*dst.rglob("*")]:
            if not p.is_symlink():p.chmod(stat.S_IMODE(p.stat().st_mode)|0o200)
        return dst
    def loose(root):
        return {p.relative_to(root).as_posix():("symlink",os.readlink(p)) if p.is_symlink() else pin(raw(p))
            for p in root.rglob("*") if p.is_symlink() or p.is_file()}
    controls=[]
    for label in ("edited-hand","missing-hand","unowned-prior","symlink-hand","retagged-v7-ledger","wrong-child-ledger",
        "fake-copy-manual-member","wrong-child-operation-owner","wrong-receipt-abi","duplicate-root-symbol","stale-generated-counterpart"):
        old=mutable_copy(active,label);handfile=old/"src/hand_operations.rs"
        if label=="edited-hand":handfile.write_bytes(raw(handfile)+b"\n// edit")
        elif label=="missing-hand":handfile.unlink()
        elif label=="unowned-prior":write(old/"unmanaged.rs",b"do not delete")
        elif label=="symlink-hand":handfile.unlink();handfile.symlink_to(active/"src/hand_operations.rs")
        else:
            marker=old/MARKER;ledger=v7.strict_json(raw(marker))
            if label=="retagged-v7-ledger":ledger["schema"]="go2rust-generated-ownership/owned-resource-v1"
            elif label=="wrong-child-ledger":ledger["child_id"]+=".wrong"
            elif label=="fake-copy-manual-member":
                ledger["group"]["members"].append({"id":ledger["generated_declaration"],"wrapper":ledger["generated_counterpart"]})
            else:
                receipt=v7.strict_json(raw(old/RECEIPT));report=v7.strict_json(raw(old/REPORT))
                if label=="wrong-child-operation-owner":
                    row=next(x for x in receipt["adapters"] if x["operation_owner"]=="child");row["operation_owner"]="owner"
                elif label=="wrong-receipt-abi":receipt["adapters"][0]["owned_abi_sha256"]="a"*64
                elif label=="duplicate-root-symbol":receipt["owned_resource"]["error_roots"][1]["symbol"]=receipt["owned_resource"]["error_roots"][0]["symbol"]
                elif label=="stale-generated-counterpart":
                    receipt["owned_resource"]["derived"]["generated_method"]["original_rust_sha256"]="b"*64
                    report["derived_group"]["generated_method"]["original_rust_sha256"]="b"*64
                    report["generated_counterpart_sha256"]="b"*64
                rb=v7.canonical(receipt);(old/RECEIPT).write_bytes(rb)
                report["actual_adapter_receipt_sha256"]=sha(rb);ledger["actual_adapter_receipt_sha256"]=sha(rb)
                pb=v7.canonical(report);(old/REPORT).write_bytes(pb)
                for r in ledger["files"]:
                    if r["path"]==RECEIPT:r.update(pin(rb))
                    if r["path"]==REPORT:r.update(pin(pb))
            marker.write_bytes(v7.canonical(ledger))
        before=loose(old);out=work/(label+"-out")
        # Deliberately supply the mutated ledger digest to independently test
        # the structural join controls, distinct from the genuine trusted
        # original ledger rejection below.
        _,err=translate(label,changed,out,old,sha(raw(old/MARKER)),want=2)
        reasons={
            "edited-hand":(b"different previous regular output file",b"edited previous generated output"),
            "missing-hand":(b"missing owned files in previous generated output",),
            "unowned-prior":(b"unowned file in previous generated output",),
            "symlink-hand":(b"symlink in previous generated output",),
            "retagged-v7-ledger":(b"different explicit derived ownership",),
            "wrong-child-ledger":(b"different explicit derived report/physical ownership",),
            "fake-copy-manual-member":(b"different explicit derived ownership",),
            "wrong-child-operation-owner":(b"different physical owned derived emission/report join",),
            "wrong-receipt-abi":(b"different physical owned derived emission/report join",),
            "duplicate-root-symbol":(b"different physical owned derived emission/report join",),
            "stale-generated-counterpart":(b"different physical owned derived emission/report join",b"different actual generated Copy counterpart bytes")
        }[label]
        req(any(r in err for r in reasons) and not out.exists() and loose(old)==before and census(active)==active_physical,
            "different measured intended derived prior refusal or prior mutation "+label)
        controls.append(label)
    for label,anchor in (("missing-trusted-ledger",None),("wrong-trusted-ledger","a"*64)):
        out=work/(label+"-out")
        _,err=translate(label,changed,out,active,anchor,want=2)
        expected=b"requires explicit trusted previous ownership ledger SHA256" if anchor is None else b"differs from explicit trusted SHA256"
        req(expected in err and not out.exists() and census(active)==active_physical,"different trusted prior anchor refusal "+label)
        controls.append(label)
    forged=work/"wrong-child-ledger";out=work/"forged-old-anchor-out"
    _,err=translate("coherent-forged-ledger-original-trust",changed,out,forged,trusted_ledger,want=2)
    req(b"differs from explicit trusted SHA256" in err and not out.exists() and census(active)==active_physical,
        "coherent modified prior accepted against independent trusted original ledger")
    controls.append("coherent-forged-ledger-original-trust")
    out=work/"candidate-out"
    _,err=translate("individual-promotion-refused",changed,out,active,trusted_ledger,extra=("--manual-candidate",fresh_report["declarations"][0]["id"]),want=2)
    req((b"owned resource maintenance" in err or b"owned resources require" in err) and not out.exists() and census(active)==active_physical,
        "individual opaque derived operation implicit promotion admitted")
    controls.append("individual-promotion-refused")
    PHASE="actual_regenerated_go_free_debug_release_against_retained_native"
    profiles=v7.build_run(proof,work,fresh,"regenerated",v10.EXPECTED,fresh_physical,cargo,rust_env,run_env)
    req(census(active)==active_physical and census(fresh)==fresh_physical and census(original)==src_before and census(changed)==new_src
        and pin(raw(compiler))==compiler_pin and raw(repo/v10.HAND_SOURCE)==hand and raw(repo/REVISED_PATH)==revised
        and all(raw(repo/v10.FIXTURE/n)==b for n,b in source_data.items()),"different immutable prior/source/hand/compiler after regeneration")
    emit(proof/"RESULT.json",{"schema":"actual-v10-derived-resource-maintenance/v1","status":"PASS",
        "active_manifest":pin(manifest_bytes),"compiler":compiler_pin,"active_prior_runtime_rejoined":exact_link_rejoin,
        "active_actual_profiles":baseline,"active_emission_replayed":False,"active_unit_replayed":False,"old_native_replayed":False,"old_debug_release_replayed":False,
        "revised_native_replayed":False,"revised_stderr":pin(v10.EXPECTED),"profiles":profiles,"regenerated_prior_immutable":True,
        "trusted_previous_ledger_sha256":trusted_ledger,"manual_function_ownership_count":11,"generated_copy_owned_counterpart":True,"shared_hand_snapshot_count":1,
        "controls":controls,"original_TreeDB_execution":False})
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
