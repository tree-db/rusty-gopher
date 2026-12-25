#!/usr/bin/env python3
"""One actual original archived owned-resource source/CLI attempt.\nPreserve the exact prior full native reference and original source/cache;\nno prior native replay, no Rust execution until actual emitted crate.\n"""
import argparse, hashlib, io, json, os, stat, subprocess, sys, time, types, zipfile
from pathlib import Path

FULL_NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
FULL_NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
PHASE="authenticate_prior_full_native_source"
PROOF=None
LAUNCHED=False
ASSET_SOURCES=[
  [
    "hand_operations.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/hand_operations.rs"
    ],
    "729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac"
  ],
  [
    "reader.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/reader.rs"
    ],
    "34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9"
  ],
  [
    "codec.rs",
    [
      "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"
    ],
    "15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"
  ],
  [
    "vlog_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"
    ],
    "56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71"
  ],
  [
    "leaf_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"
    ],
    "9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120"
  ],
  [
    "root_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"
    ],
    "4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e"
  ],
  [
    "root_v1.rs",
    [
      "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"
    ],
    "874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1"
  ],
  [
    "go_native_local_inventory.rs",
    [
      "internal/compiler/runtime/go_native_local_inventory.rs",
      "internal/compiler/runtime/go_native_local_inventory_read.rs"
    ],
    "ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"
  ]
]
INTENT_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/intent.json"
INTENT_SHA="b793e8d54d9d0a61a6616c9d947b20446ac0edbdf52c842d845da176ea62f946"
STARTUP_SUPPLEMENT_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/startup-adapters.json"
STARTUP_SUPPLEMENT_SHA="af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"
STARTUP_REGISTRATION_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/startup-registrations.json"
STARTUP_REGISTRATION_SHA="da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"
STARTUP_HAND_PATH="testdata/typed_ir/archived_startup_bmi_host/bmi_pair.rs"
STARTUP_HAND_SHA="b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"
STARTUP_LZ4_PATH="testdata/typed_ir/archived_startup_lz4_cpu_host/cpu_capabilities.rs"
STARTUP_LZ4_SHA="26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"

def req(ok,reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact helper physical path")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact retained helper:"+str(path))
    m=types.ModuleType(name)
    m.__file__=str(path)
    exec(compile(raw,str(path),"exec"),m.__dict__)
    return m


def retained(nd,a,proof):
    names={
        "RESULT.json": (3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"),
        "expected-reference.tsv":(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd"),
        "reader-proof/source.json":(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b"),
        "reader-proof/selection.stdout":(451632,"8aba354fae323cc064e5412209baa97b306155bad2fd2dbc2bd5c7b64562a5ef"),
        "reader-proof/build-receipt.json":(928766,"139e095c5a676b3eed7760a3d6c6174998aa013e93162070e1584ca5765e7543"),
        "reader-proof/go-env-before.stdout":(834,"f31ff352757fcdbd5d593a65529ba52faf7d25193cde74a855600a5cedcb9acc"),
        "reader-proof/native-reference.stderr":(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"),
        "reader-proof/native-reference.stdout":(0,sha(b""))}
    out={}
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.native_artifact,*FULL_NATIVE_ZIP))) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==4428,"different retained full native archive census")
        for name,pin in names.items():
            row=lookup[name]
            req(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and not row.flag_bits&1 and row.file_size<=128*1024*1024,"different retained member:"+name)
            data=z.read(row)
            req(len(data)==row.file_size and (pin is None or pin==(len(data),sha(data))),"different retained member bytes:"+name)
            nd.emit(proof/"retained"/name,data);out[name]=data
    result=nd.object_json(out["RESULT.json"])
    req(result["status"]=="PASS" and result["actual_native_full_reader_run_count"]==1
        and result["actual_database_open"] is True and result["rust_translation"] is False
        and result["actual_selected_packages"]==168 and result["actual_source_content_objects"]==3063,
        "different retained full native reference")
    return out

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact","reader-artifact","prior-attempt","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned native reader host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and repo not in proof.parents and not os.path.lexists(proof),"different fresh native full reader evidence")
    proof.mkdir(mode=0o700);PROOF=proof
    nd_full=load_exact(tools/"capture-treedb-original597-full-readonly-native.py",FULL_NATIVE_DRIVER_SHA,"full_source_custody")
    ROOT_DRIVER_SHA=nd_full.ROOT_DRIVER_SHA
    CHECKER_SHA=nd_full.CHECKER_SHA
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    checker=load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",CHECKER_SHA,"independent_full_reader_checker")

    old=retained(nd,a,proof)
    reference=old["expected-reference.tsv"]
    req(len(checker.reference_rows(reference))==597,"different actual writer reference")
    selected=nd.object_json(old["reader-proof/source.json"])
    prior=nd.object_json(old["reader-proof/build-receipt.json"])
    old_profile=nd.object_json(old["reader-proof/go-env-before.stdout"])
    req(selected["main"]==nd_full.MAIN and len(selected["packages"])==168
        and prior["source_snapshot"]["sha256"]==sha(old["reader-proof/source.json"])
        and prior["selection"]["sha256"]==sha(old["reader-proof/selection.stdout"])
        and prior["effective_go_profile"]==old_profile,"different retained source/profile joins")
    old_root=Path(selected["root"]);work=old_root.parent
    req(work.parent==proof.parent and work.name=="treedb-original597-full-readonly-native-proof-work"
        and work.resolve()==work,"different retained source location")
    PHASE="restore_exact_original_full_source_profile"
    root,go,go_pin,env,scope,expected,check_source=nd_full.source(nd,c,root_driver,replay,historical,writer,
        restore,eight,checker,repo,proof,work,a,reference)
    req(root==old_root and expected==prior["source_census"] and go_pin==prior["go"],
        "different actual prior source/SDK custody")
    profile=nd.effective(proof,"go-env-before",go,root,env)
    req(profile==old_profile,"different actual prior effective Go profile")
    count=0
    for package in selected["packages"]:
        for row in package["files"]:
            nd.raw(Path(row["physical"]),row["bytes"],row["sha256"]);count+=1
    nd.emit_json(proof/"RETAINED-SOURCE-REJOIN.json",{
        "selected_packages":168,"physical_source_rows":count,"effective_go_profile":profile,
        "source_snapshot":nd.record(proof/"retained/reader-proof/source.json"),
        "prior_native_result":nd.record(proof/"retained/RESULT.json"),"native_execution":False,"export_rebuilt":False})
    check_source()
    req(len(expected)==5704,"different actual original unchanged full source roster")
    PHASE="stage_explicit_original_owned_resource_candidate_inputs"
    # Candidate Rust assets are separate from the original Go files. Preserve
    # the actual previous original source census and only add named assets.
    cmd=root/"cmd/readonly_full_probe"
    stage=cmd/"owned-v11-inputs"
    previous=dict(expected)
    mode=stat.S_IMODE(cmd.lstat().st_mode);cmd.chmod(mode|stat.S_IWUSR)
    try:
        stage.mkdir(mode=0o700)
        staged={}
        for name,paths,pin in ASSET_SOURCES:
            data=b"".join(nd.raw(repo/path) for path in paths)
            req(sha(data)==pin,"different exact candidate hand asset "+name)
            target=stage/name
            req(not os.path.lexists(target),"hand asset path overlaps original source")
            nd.emit(target,data);target.chmod(0o444)
            rel=target.relative_to(root).as_posix()
            expected[rel]={"bytes":len(data),"sha256":sha(data)};staged[name]=expected[rel]
            nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact prior Rust dependency metadata only; no vendor/source extraction.
        with zipfile.ZipFile(io.BytesIO(nd.raw(a.reader_artifact,1487847,"3e9731bae0fa9198a678926a211fb06f22dc2640e602aba150f5bde379ad961c"))) as z:
            members=z.infolist();names={x.filename:x for x in members}
            req(len(members)==len(names)==152,"different prior exact bounded reader archive")
            for member,name,size,digest in (
                ("PUBLIC-Cargo.toml","Cargo.toml",358,"81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"),
                ("ACTUAL-COMBINED-Cargo.lock","Cargo.lock",7155,"c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"),
            ):
                zi=names[member];req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG) and zi.file_size==size,"different prior Cargo metadata member")
                data=z.read(zi);req((len(data),sha(data))==(size,digest),"different prior Cargo metadata bytes")
                target=stage/name;req(not os.path.lexists(target),"Cargo metadata overlaps candidate hand assets")
                nd.emit(target,data);target.chmod(0o444)
                expected[target.relative_to(root).as_posix()]={"bytes":size,"sha256":digest};staged[name]=expected[target.relative_to(root).as_posix()]
                nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact intent is declarations and requested modes only; checked
        # compiler author computes current real ABI, no host ABI invention.
        intent_data=nd.raw(repo/INTENT_PATH,digest=INTENT_SHA)
        intent=stage/"intent.json";nd.emit(intent,intent_data);intent.chmod(0o444)
        expected[intent.relative_to(root).as_posix()]={"bytes":len(intent_data),"sha256":sha(intent_data)}
    finally:
        stage.chmod(0o500);cmd.chmod(mode)
    req(all(expected[k]==v for k,v in previous.items()) and len(expected)==len(previous)+len(ASSET_SOURCES)+3
        and nd.census(root)==expected,"different original source and candidate asset inventory")
    check_source()
    nd.emit_json(proof/"EXACT-ORIGINAL-HAND-ASSETS.json",{"original_source":prior["source_census"],"added_candidate_inputs":staged,
        "intent_sha256":INTENT_SHA,"native_execution":False,"runtime_grant":False})

    PHASE="reuse_exact_actual_checked_archived_owned_cut_manifest"
    # Exact previous actual author success is retained as evidence only.
    # The new actual compiler independently checks the manifest/source ABI
    # and reaches/refuses the new material executable contract. Never replay
    # the old author, original native reader, or old compiler binary.
    prior_pins={
    "EXACT-ORIGINAL-HAND-ASSETS.json": [
        927433,
        "f67a758a1b1cf7959086c82f84cea1978c3af41d26fbeb0af8632b75cb133480"
    ],
    "RETAINED-SOURCE-REJOIN.json": [
        1539,
        "29912ee68a29981ef69b3b796ccfaae8b43c520a3d8749877a89d250a642bb47"
    ],
    "RESULT.json": [
        1278,
        "cb92550e0bb87f32e91fb4b82d7c82467e6947b01e2d7587a2a6fc3d058a83a6"
    ],
    "actual-v11-author-report.json": [
        47458,
        "11f47ae5c2e662a2702a02a73450ba5c84787642f86f1d7eacf2e69a957508f3"
    ],
    "actual-v11-manifest.json": [
        15121,
        "8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"
    ],
    "author.request.json": [
        2282,
        "2f4977274aac89e03dc475aafba9f002c46e846dbfb57ea35c5e7fc56a9849b6"
    ],
    "author.status.json": [
        219,
        "274a986f10e59f76e3e65a85a360778e32f41759ca540c8d12090c84abe75b7d"
    ],
    "author.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "author.stdout": [
        54,
        "5daf5fe6a7ef9c94e30e6f0e052fe6ca52cf4f927f08aa426e1d32a137edd90f"
    ],
    "translation.request.json": [
        2016,
        "cc925b6cd91defc3ce67bd4d8476f6346b83ac2c898ad466d8902337d4a9acf4"
    ],
    "translation.status.json": [
        218,
        "cbdec370f36793f03902d1ddaaf62e8e706aca64ce1339a02900fbdf374ce8ea"
    ],
    "translation.stderr": [
        57619,
        "0b67f71894587270e6f9e2c15f3c32d4ab3c8edff807c9983494d5f644a770da"
    ],
    "translation.stdout": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "ACTUAL-V11-BOUNDARY-REFUSAL.json": [
        70594,
        "f44d2ef899de5b2ddf00fabd8828e78672c8820658b85a2d5076e4b8bd2cc97a"
    ]
}
    # Latest exact graph attempt embeds all fourteen first-author raw
    # members. Authenticate that whole archive once, then retain both
    # generations of actual source evidence without executing either.
    graph_pins={
        "actual-v11-selected-diagnostics.json":(33489442,"9c762a690e2aac15116c74a3adc1fa8d6deff107b77ba1e15f1648d2971e0723"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(103131,"da04cc1c2ccdcf5ef6d3744523b43dfa4b768184c404faf3ecd7f4e3307d9cfa"),
        "translation.status.json":(219,"99cfbaa20488f9e107b13761fd30d840a43b4e20ad99898d7d6bb0e322dd1a74"),
        "translation.stderr":(80428,"19a6556bf640c0cce6948de0b5eea2bda92428395208dd39aaf20e27b83b2955"),
        "translation.stdout":(74134,"c447384b4b7df4e8e39734e79e465c3e1bfbc8066d82fd21782e142b97522fb9"),
        "translation.request.json":(2190,"6b10ee8e74601afc26e77d3613ff7696364ad0fd77ddd319499b3c5c531a9718"),
        "RESULT.json":(1582,"45615ab9b91a6fff907a17645317fef06c826c66734169dd72d73951bc2a7fa9"),
    }
    paired_pins={
        "actual-v11-selected-diagnostics.json":(33621553,"9f36e1d4b54676ea28e88d84cc81e02caa55e9bedbf126b61416bbd62b497629"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(161698,"05412bfb86803a77215d49f447e016dd219b4d416ac6af553afe4ccd80fd6667"),
        "translation.status.json":(219,"cf281832dcb2ea010084bf303c2d1c4de418f3cc53fec7253d9e0570fbe01494"),
        "translation.stderr":(124465,"1371c96e47f41dd74becf59b504339ce0c1980aa773564bbbb46899bda9f49b4"),
        "translation.stdout":(114835,"e5b693a6f057aa1a67a60b3cd4c5497bf19dd71725697b1d98bcdd1424bad057"),
        "translation.request.json":(2198,"4713cfdb64bba67dc1ad662e8da690e3244de11ea7bd12472622e079008bd4c1"),
        "RESULT.json":(1893,"7337f175b2b927c01540f9bfbd34934912c67c74abb47d603c4a91801834787c"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1172,"8e4501b64e111ed2ad196f4c2d051783becfa73ede1e1547805fe15065e43437"),
        "candidate-startup-assets/startup-adapters.json":(5859,"34615d4c897f5a46a21672034bae2daad77b8adf19d514aef1c20965c976d5e2"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,STARTUP_HAND_SHA)
    }
    four_pins={
        "actual-v11-selected-diagnostics.json":(33839695,"0ffa15e53e06cfbb302471f4a108a377086ff5ce631fffb9f9b002c0c3b89e09"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(271716,"a1c91af4727ebc8dbad2189b5f680a04cf53baf4295554fa220c305e4e6a16c8"),
        "translation.status.json":(219,"597ac1fb0492b689773dd632743275844f5f693b5671eb64982ac6a8d584328e"),
        "translation.stderr":(197179,"e6ae5cfc4c3374df015823ec311d08a9fd378fad650021966a0a4fd659e82114"),
        "translation.stdout":(181771,"508614d5dc51f7598f4001564cca9b3996170dbbca70fc6e9d1acad4e7db46be"),
        "translation.request.json":(2198,"4713cfdb64bba67dc1ad662e8da690e3244de11ea7bd12472622e079008bd4c1"),
        "RESULT.json":(1894,"46222eae5623a91f3383efd354cc9d6139192c24bd8dc5eb808ab48f5703dd42"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1628,"8547f1cd3ca864a57eac6fa8cf50043a0a5af6686dfdfb948bc654291a8b4bb4"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
    }
    v13_pins={
        "actual-v11-selected-diagnostics.json":(33887299,"0c621d29d3b62455d434533eba6e0d772b21b8e1a45fc2d0ed94b1171b1bff52"),
        "translation.status.json":(219,"2987b89dd22a21bead33d39031f52b6c7172d3da966224bc7ae10f689645a674"),
        "translation.stderr":(213047,"e69b1091adc41430f4e2d39e712a5e2254f4850223bbf0731438362ef108a693"),
        "translation.stdout":(196461,"c43c647af673b0e2ce279bdbb4ec0430b3e0d81b347651348dce306ed0e637c8"),
        "translation.request.json":(2203,"242e29c27969d625a56a3016c1b23dbcef5252b5c582fe5067c0474a1e146e31"),
        "STOP.json":(181,"71b98c15e7e3c2a9d8a91467c9aa9c366d26f76c1169941f2281a6e0f6e46210"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1940,"779e92c4d346b60d3759f2485b40c991152dc025715c4c642cb03a2629594e3c"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
        "candidate-startup-assets/startup-registrations.json":(3452,"da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"),
        "compiler-build.request.json":(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1"),
        "compiler-build.status.json":(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
        "compiler-build.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        "compiler-build.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    }
    dynamic_pins={
        "actual-v11-selected-diagnostics.json":(34006261,"34a74fbca5aaf9d9c84e14c2c62dbe1a9139659fad7dcc3544453a6e24e29d6b"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(354420,"1341d963596443126ec8bc68b281fc4340f5b9c75582f2c7b0d673863cc35383"),
        "translation.status.json":(219,"16013472511455e24c6ea6fbe14b037c8aa4025d60df5414397fb5d10e247ee5"),
        "translation.stderr":(252701,"2cc92de8961e71247781349a7138b4f90a485478131a38a36b7093d77aebb05d"),
        "translation.stdout":(232879,"10a8972dcb367663f0b62a52e98609ab5066bca601ae656e6e5660c88d2b3cce"),
        "translation.request.json":(2203,"242e29c27969d625a56a3016c1b23dbcef5252b5c582fe5067c0474a1e146e31"),
        "RESULT.json":(2212,"f02b596631d1262d7fbf125c3fe96053f68807ec451d039c2f963cda389be947"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1940,"779e92c4d346b60d3759f2485b40c991152dc025715c4c642cb03a2629594e3c"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
        "candidate-startup-assets/startup-registrations.json":(3452,"da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"),
    }
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.prior_attempt,40199540,"78660fc4cf96948b1f656b93bc925b12c6074fc861362d71a14a446161055bc6"))) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==112,"different exact previous original V13 dynamic archive census")
        for name,pin in dynamic_pins.items():
            item=lookup[name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different exact previous actual dynamic raw member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual dynamic raw member bytes")
            nd.emit(proof/"retained-v13-dynamic-attempt"/name,data)
        for name,pin in v13_pins.items():
            item=lookup["retained-v13-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different exact previous actual V13 raw member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V13 raw member bytes")
            nd.emit(proof/"retained-v13-attempt"/name,data)
        for name,pin in four_pins.items():
            item=lookup["retained-v12-four-entry-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V12 four-entry source/IR member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V12 four-entry source/IR member bytes")
            nd.emit(proof/"retained-v12-four-entry-attempt"/name,data)
        for name,pin in paired_pins.items():
            item=lookup["retained-v12-paired-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V12 paired graph member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V12 paired graph member bytes")
            nd.emit(proof/"retained-v12-paired-attempt"/name,data)
        for name,pin in graph_pins.items():
            item=lookup["retained-v11-graph-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V11 graph member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V11 graph member bytes")
            nd.emit(proof/"retained-v11-graph-attempt"/name,data)
        for name,pin in prior_pins.items():
            item=lookup["retained-v11-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V11 physical member")
            data=z.read(item);req((len(data),sha(data))==tuple(pin),"different previous actual V11 member bytes")
            nd.emit(proof/"retained-v11-attempt"/name,data)
    prior_dynamic=proof/"retained-v13-dynamic-attempt"
    req(nd.object_json(nd.raw(prior_dynamic/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different retained dynamic result")
    old_dynamic=nd.object_json(nd.raw(prior_dynamic/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(old_dynamic["entry_only_provisional_dynamic"]["status"]=="actual_provisional_dynamic_entry_cfg_bound_not_executable",
        "different retained actual entry dynamic proof")
    previous_graph=proof/"retained-v11-graph-attempt"
    graph_status=nd.object_json(nd.raw(previous_graph/"translation.status.json"))
    req(graph_status["exit"]==2 and graph_status["stdout_sha256"]==sha(nd.raw(previous_graph/"translation.stdout"))
        and graph_status["stderr_sha256"]==sha(nd.raw(previous_graph/"translation.stderr")),
        "different retained previous actual graph translation process")
    prior_graph=nd.object_json(nd.raw(previous_graph/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(prior_graph["schema"]=="go2rust-owned-archive-cut-refusal/v1" and prior_graph["stage"]=="instance_graph_observation"
        and prior_graph["instance_graph"]["status"]=="partial_source_graph_refused"
        and prior_graph["instance_graph"]["expanded_instances"]==0
        and len(prior_graph["instance_graph"]["observed_instances"])==44
        and "github.com/klauspost/compress/internal/cpuinfo#x86extensions" in prior_graph["instance_graph"]["failure"],
        "different retained previous actual startup/instance graph refusal")
    req(nd.object_json(nd.raw(previous_graph/"RESULT.json"))["status"]=="TRANSLATION_REFUSED","different retained actual graph result")
    previous_paired=proof/"retained-v12-paired-attempt"
    paired_status=nd.object_json(nd.raw(previous_paired/"translation.status.json"))
    req(paired_status["exit"]==2 and paired_status["stdout_sha256"]==sha(nd.raw(previous_paired/"translation.stdout"))
        and paired_status["stderr_sha256"]==sha(nd.raw(previous_paired/"translation.stderr")),
        "different exact previous actual V12 paired process")
    paired=nd.object_json(nd.raw(previous_paired/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(paired["schema"]=="go2rust-owned-archive-cut-refusal/v1" and paired["stage"]=="instance_graph_observation"
        and paired["instance_graph"]["status"]=="partial_source_graph_refused"
        and paired["instance_graph"]["expanded_instances"]==10 and len(paired["instance_graph"]["observed_instances"])==57
        and "github.com/pierrec/lz4/v4/internal/lz4block#cpuHasAVX2" in paired["instance_graph"]["failure"]
        and paired["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and paired["entry_only_graph"]["expanded_instances"]==11 and not paired["entry_only_graph"]["startup_roots_queued"]
        and not paired["entry_only_source_refusals"] and len(paired["entry_only_single_view_sources"]["observations"])==2,
        "different exact previous actual whole/entry source observation")
    req(nd.object_json(nd.raw(previous_paired/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different previous exact paired V12 result")
    previous_four=proof/"retained-v12-four-entry-attempt"
    four_status=nd.object_json(nd.raw(previous_four/"translation.status.json"))
    req(four_status["exit"]==2 and four_status["stdout_sha256"]==sha(nd.raw(previous_four/"translation.stdout"))
        and four_status["stderr_sha256"]==sha(nd.raw(previous_four/"translation.stderr")),
        "different exact previous actual V12 four-entry process")
    four=nd.object_json(nd.raw(previous_four/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(four["schema"]=="go2rust-owned-archive-cut-refusal/v1" and four["stage"]=="instance_graph_observation"
        and four["instance_graph"]["status"]=="partial_source_graph_refused"
        and four["instance_graph"]["expanded_instances"]==20 and len(four["instance_graph"]["observed_instances"])==68
        and "golang.org/x/sys/cpu#runtime_getAuxv" in four["instance_graph"]["failure"]
        and four["instance_graph"]["startup_adapters_selected"]==4
        and len(four["instance_graph"]["startup_adapter_source_operands_observed"])==4
        and len(four["instance_graph"]["startup_adapters_interned"])==4
        and not four["instance_graph"]["startup_adapters_observed"]
        and four["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and four["entry_only_graph"]["expanded_instances"]==11 and not four["entry_only_graph"]["startup_roots_queued"]
        and four["entry_only_ir"]["status"]=="complete_entry_cfg_observation_not_execution"
        and four["entry_only_ir"]["blocks"]==74 and four["entry_only_ir"]["operations"]==444
        and len(four["entry_only_ir"]["frames"])==4 and not four["entry_only_source_refusals"]
        and len(four["entry_only_readonly_consumer_ir"])==1 and four["entry_only_readonly_consumer_ir"][0]["status"]=="refused"
        and "actual checked readonly source/parameter rejoin" in four["entry_only_readonly_consumer_ir"][0]["detail"],
        "different previous exact four-entry source/IR and startup observation")
    req(nd.object_json(nd.raw(previous_four/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different previous exact four-entry result")
    previous_v13=proof/"retained-v13-attempt"
    v13_status=nd.object_json(nd.raw(previous_v13/"translation.status.json"))
    v13_stderr=nd.raw(previous_v13/"translation.stderr")
    req(v13_status["exit"]==2 and v13_status["stdout_sha256"]==sha(nd.raw(previous_v13/"translation.stdout"))
        and v13_status["stderr_sha256"]==sha(v13_stderr),"different exact previous actual V13 compiler process")
    v13_stop=nd.object_json(nd.raw(previous_v13/"STOP.json"))
    req(v13_stop=={"phase":"actual_original_archived_owned_cut_ordinary_translation",
        "reason":"entry-only handle IR without actual provisional source graph","translation_launched":True},
        "different actual previous V13 host-only validation stop")
    v13_outer=[]
    for line in v13_stderr.splitlines():
        try:row=nd.object_json(line)
        except (ValueError,TypeError):continue
        if isinstance(row,dict) and set(row)=={"code","path","line","column","detail"} and isinstance(row["detail"],str):
            v13_outer.append(row)
    req(len(v13_outer)==1,"missing exact previous actual structured CLI refusal")
    v13_boundary_raw=v13_outer[0]["detail"].encode("utf-8")
    v13=nd.object_json(v13_boundary_raw)
    req(v13["schema"]=="go2rust-owned-archive-cut-refusal/v1" and v13["stage"]=="instance_graph_observation"
        and v13["emission"]=="refused_before_terminal_or_ir_grant"
        and v13["instance_graph"]["status"]=="partial_source_graph_refused"
        and v13["instance_graph"]["expanded_instances"]==48 and len(v13["instance_graph"]["observed_instances"])==89
        and "Syscall6" in v13["instance_graph"]["failure"]
        and v13["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and v13["entry_only_graph"]["expanded_instances"]==11 and v13["entry_only_ir"]["blocks"]==74
        and v13["entry_only_ir"]["operations"]==444
        and v13["entry_only_handle_ir"]["status"]=="checked_disposable_entry_handle_ir_observer_only"
        and v13.get("entry_only_provisional_dynamic") is None
        and any("unexpected actual checked dynamic source call" in x for x in v13["entry_only_ir_refusals"])
        and len(v13["entry_only_readonly_consumer_ir"])==1 and v13["entry_only_readonly_consumer_ir"][0]["status"]=="refused"
        and "actual unsupported consumer projected load" in v13["entry_only_readonly_consumer_ir"][0]["detail"],
        "different measured exact previous V13 source/IR/registration frontier")
    selected_v13=nd.object_json(nd.raw(previous_v13/"actual-v11-selected-diagnostics.json"))
    req(selected_v13["normal_failure"]==selected_v13["global_failure"]==v13_outer[0],
        "different previous actual V13 selected diagnostic join")
    # Preserve exact original JSON detail bytes directly from the actual
    # retained CLI stderr, not a synthetic reserialized boundary.
    nd.emit(previous_v13/"ACTUAL-BOUNDARY-DETAIL-RAW.json",v13_boundary_raw)
    prev=proof/"retained-v11-attempt"
    req(nd.raw(prev/"EXACT-ORIGINAL-HAND-ASSETS.json")==nd.raw(proof/"EXACT-ORIGINAL-HAND-ASSETS.json")
        and nd.raw(prev/"RETAINED-SOURCE-REJOIN.json")==nd.raw(proof/"RETAINED-SOURCE-REJOIN.json"),
        "different exact prior original source/candidate hand/native custody")
    for tag,code in (("author",0),("translation",2)):
        status=nd.object_json(nd.raw(prev/(tag+".status.json")))
        req(status["exit"]==code and status["stdout_sha256"]==sha(nd.raw(prev/(tag+".stdout")))
            and status["stderr_sha256"]==sha(nd.raw(prev/(tag+".stderr"))),"different previous actual process status")
    req(nd.object_json(nd.raw(prev/"RESULT.json"))["status"]=="TRANSLATION_REFUSED","different previous actual boundary result")
    report=proof/"actual-v11-author-report.json";nd.emit(report,nd.raw(prev/"actual-v11-author-report.json"))
    manifest=stage/"adapters.json";data=nd.raw(prev/"actual-v11-manifest.json")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        req(not os.path.lexists(manifest),"candidate manifest already exists")
        nd.emit(manifest,data);manifest.chmod(0o444)
        expected[manifest.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
        nd.emit(proof/"actual-v11-manifest.json",data)
    finally:stage.chmod(old_stage_mode)
    check_source()
    result=types.SimpleNamespace(returncode=nd.object_json(nd.raw(prev/"author.status.json"))["exit"])
    req(nd.effective(proof,"go-env-after-retained-author",go,root,env)==profile,"different actual retained Go profile")
    authored=nd.object_json(nd.raw(report))
    req(authored["schema"]=="go2rust-owned-archive-cut-author-report/v1" and isinstance(authored["operations"],list)
        and isinstance(authored["startup"],list) and isinstance(authored["refusals"],list),"different actual checked archive author report")
    intent_doc=nd.object_json(intent_data)
    specs={x["id"]:x for x in intent_doc["adapters"]}
    rows=authored["operations"];seen=set()
    for row in rows:
        ident=row["id"];spec=specs.get(ident)
        req(spec is not None and ident not in seen and row["owner"]==spec["owner"] and row["function"]==spec["function"]
            and row["status"] in ("checked_source_abi_shape_only","refused","not_probed_source_acquisition_refused") and isinstance(row.get("detail",""),str),"different exact requested operation row")
        seen.add(ident)
        if row.get("source") is not None:
            actual_source=row["source"]
            req(all(actual_source[k]==spec[k] for k in ("id","function","go_file","go_sha256","declaration_sha256","body_sha256")),
                "different actual rejoined original declaration source row")
        if row["status"]=="checked_source_abi_shape_only":
            req(row.get("source") is not None and re.fullmatch(r"[0-9a-f]{64}",row.get("abi_sha256","")) is not None,
                "missing actual checked source/ABI receipt")
        elif row["status"]=="not_probed_source_acquisition_refused":
            req(row.get("source") is None and not row.get("abi_sha256"),"unprobed source row carries fake source/ABI")
    req(seen==set(specs),"missing independently requested operation in actual author report")
    startup=authored["startup"]
    if startup:
        checked=[x for x in startup if x["status"]=="checked_roster_not_execution_authority"]
        opaque=[x for x in startup if x["status"]=="opaque_export_startup_unprobed"]
        req(len(startup)==168 and len({x["package"] for x in startup})==168 and len(checked)==54 and len(opaque)==114
            and sum(x["checked_initializers"] for x in checked)==384 and sum(x["explicit_init_functions"] for x in checked)==8
            and all(x["checked_initializers"]==x["explicit_init_functions"]==0 for x in opaque),
            "different actual previously checked original startup roster; no execution authority")
    else:
        req(bool(authored["refusals"]) and all(x["status"]=="not_probed_source_acquisition_refused" for x in rows),
            "missing explicit global source acquisition refusal and unprobed roster")
    if not manifest.exists():
        # Exact measured source-stage refusal is valuable, but no IR,
        # generated output, startup authorization or caller parity follows.
        req(not authored.get("manifest_sha256") and bool(authored["refusals"]) and result.returncode==1,"different actual source-only refusal")
        nd.emit_json(proof/"RESULT.json",{"status":"AUTHOR_REFUSED","schema":"treedb-original-v11-owned-hybrid-attempt/v1",
            "actual_author_report":nd.record(report),"actual_requested_operations":len(specs),"rust_emitted":False,
            "native_reexecution":False,"original_source_rejoined":True,"provider_grant":False})
        return
    req(result.returncode==0 and not authored["refusals"] and all(x["status"]=="checked_source_abi_shape_only" for x in rows) and authored.get("manifest_sha256")==sha(nd.raw(manifest)),"different exact actual manifest author result")
    m=nd.object_json(nd.raw(manifest))
    actual={x["id"]:x for x in m["adapters"]}
    req(m["schema"]=="go2rust-manual-adapters/v11" and m["source_policy"]=="ordinary-archived-owned-cut-v1"
        and len(actual)==len(m["adapters"])==len(specs) and set(actual)==set(specs),"different actual V11 manifest operation roster")
    for ident,spec in specs.items():
        row=actual[ident]
        req(all(row[k]==spec[k] for k in spec if k!="abi_sha256") and re.fullmatch(r"[0-9a-f]{64}",row["abi_sha256"]) is not None,
            "different exact checked source/operation policy for "+ident)
    PHASE="stage_explicit_v12_startup_supplement_preserving_v11"
    startup_raw=nd.raw(repo/STARTUP_SUPPLEMENT_PATH,digest=STARTUP_SUPPLEMENT_SHA)
    startup_hand=nd.raw(repo/STARTUP_HAND_PATH,digest=STARTUP_HAND_SHA)
    lz4_hand=nd.raw(repo/STARTUP_LZ4_PATH,digest=STARTUP_LZ4_SHA)
    supplement=nd.object_json(startup_raw)
    req(supplement["schema"]=="go2rust-manual-adapters/v12"
        and supplement["source_policy"]=="ordinary-archived-owned-cut-with-startup-v1"
        and supplement["source_manifest_file"]=="adapters.json"
        and supplement["source_manifest_sha256"]==sha(nd.raw(manifest))
        and len(supplement["startup_adapters"])==4,"different exact explicit startup supplement")
    selected_startup={x["source"]["bodyless_id"]:x for x in supplement["startup_adapters"]}
    old_supplement=nd.object_json(nd.raw(previous_paired/"candidate-startup-assets/startup-adapters.json"))
    req(supplement["startup_adapters"][:2]==old_supplement["startup_adapters"] and len(selected_startup)==4
        and nd.raw(previous_paired/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand,
        "different retained exact two compressor startup rows/qualified hand bytes")
    req(all(x["source"]["root_kind"]=="explicit_init_function" and x["source"]["root_ordinal"]==0
        and x["source"]["bool_result_count"]==2
        and x["hand"]=={"rust_file":"startup-bmi-pair.rs","rust_sha256":STARTUP_HAND_SHA,"rust_symbol":"bmi_pair"}
        for x in supplement["startup_adapters"][:2]),"different exact prior startup source ABI/hand roster")
    req({x["source"]["root_ordinal"] for x in supplement["startup_adapters"][2:]}=={13,14}
        and {x["hand"]["rust_symbol"] for x in supplement["startup_adapters"][2:]}=={"avx2_available","prefetchw_available"}
        and all(x["source"]["root_kind"]=="variable_initializer" and x["source"]["bool_result_count"]==1
            and x["hand"]["rust_file"]=="startup-lz4-capabilities.rs" and x["hand"]["rust_sha256"]==STARTUP_LZ4_SHA
            for x in supplement["startup_adapters"][2:]),"different explicit new LZ4 startup source ABI/hand roster")
    registration_raw=nd.raw(repo/STARTUP_REGISTRATION_PATH,digest=STARTUP_REGISTRATION_SHA)
    registration=nd.object_json(registration_raw)
    req(registration["schema"]=="go2rust-manual-adapters/v13"
        and registration["source_policy"]=="ordinary-archived-owned-cut-with-startup-registrations-v1"
        and registration["startup_manifest_file"]=="startup-adapters.json"
        and registration["startup_manifest_sha256"]==sha(startup_raw)
        and len(registration["opaque_callable_registrations"])==1,"different explicit V13 opaque source registration")
    selected_registration=registration["opaque_callable_registrations"][0]
    req(selected_registration["package"]=="golang.org/x/sys/cpu"
        and selected_registration["bodyless_id"]=="go.func/v1:golang.org/x/sys/cpu#runtime_getAuxv"
        and selected_registration["global_id"]=="go.global/v1:golang.org/x/sys/cpu#getAuxvFn"
        and selected_registration["link_package"]=="runtime" and selected_registration["link_name"]=="getAuxv"
        and len(selected_registration["global_references"])==3,"different exact prior source-only opaque callable registration")
    req(nd.raw(previous_four/"candidate-startup-assets/startup-adapters.json")==startup_raw
        and nd.raw(previous_four/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand
        and nd.raw(previous_four/"candidate-startup-assets/startup-lz4-capabilities.rs")==lz4_hand,
        "different retained exact four startup rows and previously qualified hand bytes")
    req(nd.raw(previous_v13/"candidate-startup-assets/startup-adapters.json")==startup_raw
        and nd.raw(previous_v13/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand
        and nd.raw(previous_v13/"candidate-startup-assets/startup-lz4-capabilities.rs")==lz4_hand
        and nd.raw(previous_v13/"candidate-startup-assets/startup-registrations.json")==registration_raw,
        "different retained exact V13 registration and four qualified startup hand rows")
    unchanged=dict(expected)
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        for name,raw_bytes in (("startup-adapters.json",startup_raw),("startup-bmi-pair.rs",startup_hand),("startup-lz4-capabilities.rs",lz4_hand),("startup-registrations.json",registration_raw)):
            p=stage/name;req(not os.path.lexists(p),"startup supplement overlaps prior source/hand input")
            nd.emit(p,raw_bytes);p.chmod(0o444)
            expected[p.relative_to(root).as_posix()]={"bytes":len(raw_bytes),"sha256":sha(raw_bytes)}
            nd.emit(proof/"candidate-startup-assets"/name,raw_bytes)
    finally:stage.chmod(old_stage_mode)
    req(all(expected[n]==v for n,v in unchanged.items()) and len(expected)==len(unchanged)+4
        and sha(nd.raw(manifest))==supplement["source_manifest_sha256"],"V12 changed prior original/source/hand manifest custody")
    check_source()
    startup_manifest=stage/"startup-adapters.json"
    cli_manifest=stage/"startup-registrations.json"
    nd.emit_json(proof/"EXACT-V12-STARTUP-SUPPLEMENT.json",{
        "retained_v11_manifest":nd.record(manifest),"explicit_v12_supplement":nd.record(startup_manifest),"explicit_v13_registration":nd.record(cli_manifest),
        "startup_hand":nd.record(stage/"startup-bmi-pair.rs"),"startup_lz4_hand":nd.record(stage/"startup-lz4-capabilities.rs"),"selected_source_adapter_ids":sorted(selected_startup),
        "native_reexecution":False,"source_or_startup_execution_authority":False})
    PHASE="build_current_explicit_archive_owned_compiler"
    for name in ("compiler-cache","compiler-gopath","compiler-modcache"):(work/name).mkdir()
    build_env=dict(env,GOCACHE=str(work/"compiler-cache"),GOPATH=str(work/"compiler-gopath"),GOMODCACHE=str(work/"compiler-modcache"))
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,"."],repo,build_env,timeout=600)
    compiler_pin=nd.record(compiler);check_source()
    PHASE="actual_original_archived_owned_cut_ordinary_translation"
    diagnostic_path=proof/"actual-v11-selected-diagnostics.json"
    argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",root,"--package",nd_full.SELECTOR,
        "--tests","omit","--postprocess","none","--manual-adapters",cli_manifest,"--diagnostics",diagnostic_path,"--diagnostic-scope","selected","--out",proof/"generated")]
    nd.emit_json(proof/"translation.request.json",{"argv":argv,"cwd":str(root),"environment":env})
    started=time.monotonic_ns();LAUNCHED=True
    try:
        result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=2700,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/"translation.stdout",exc.stdout or b"");nd.emit(proof/"translation.stderr",exc.stderr or b"")
        nd.emit_json(proof/"translation.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    nd.emit(proof/"translation.stdout",result.stdout);nd.emit(proof/"translation.stderr",result.stderr)
    nd.emit_json(proof/"translation.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    check_source();req(nd.record(compiler)==compiler_pin and nd.effective(proof,"go-env-after",go,root,env)==profile,
        "different actual current compiler/original source profile")
    output=proof/"generated"
    if result.returncode==0:
        req(output.is_dir() and not output.is_symlink(),"different successful generated output")
        physical=nd.census(output);nd.emit_json(proof/"GENERATED-PHYSICAL-CENSUS.json",physical)
        status="EMITTED";details={"generated_files":len(physical),"generated_census":nd.record(proof/"GENERATED-PHYSICAL-CENSUS.json")}
    else:
        req(result.returncode==2 and not output.exists(),"actual compiler refused with partial or unexpected generated output")
        diagnostics=[]
        for line in result.stderr.splitlines():
            try:row=nd.object_json(line)
            except (ValueError,TypeError):continue
            if isinstance(row,dict) and set(row)=={"code","path","line","column","detail"} and isinstance(row["detail"],str):
                diagnostics.append(row)
        req(len(diagnostics)==1,"missing exact structured current CLI refusal")
        diag=diagnostics[0]
        nested=None
        try:nested=nd.object_json(diag["detail"].encode())
        except (ValueError,TypeError):pass
        if isinstance(nested,dict) and nested.get("schema")=="go2rust-owned-archive-cut-refusal/v1":
            req(nested["stage"] in ("source_prebind","instance_graph_observation") and nested["emission"]=="refused_before_terminal_or_ir_grant"
                and isinstance(nested["operation_boundaries"],list) and isinstance(nested["source"],dict),"different actual owned cut boundary refusal")
            current_source=nested["source"]
            req(current_source["schema"]==authored["schema"] and current_source["startup"]==authored["startup"],
                "different actual source-prebind startup roster")
            source_rows=current_source["operations"];source_by_id={x["id"]:x for x in source_rows};prior_by_id={x["id"]:x for x in rows}
            req(len(source_rows)==len(source_by_id)==len(specs) and set(source_by_id)==set(prior_by_id),
                "missing actual source-prebind operation roster")
            for ident,row in source_by_id.items():
                first=prior_by_id[ident]
                req(all(row.get(k)==first.get(k) for k in ("owner","id","function","source","abi_sha256","status"))
                    and row["status"]=="checked_source_abi_shape_only","different actual rejoined shape-only source prebind row")
            boundaries=nested["operation_boundaries"]
            req(len(boundaries)==len(specs) and {x["id"] for x in boundaries}==set(specs),
                "missing actual independently requested boundary rows")
            for row in boundaries:
                first=source_by_id[row["id"]]
                req(all(row.get(k)==first.get(k) for k in ("owner","id","function","source","abi_sha256"))
                    and row["status"] in ("refused_unimplemented_executable_contract","refused") and bool(row.get("detail")),
                    "different actual explicit refused executable boundary row")
            req(nested.get("startup_supplement_sha256")==sha(nd.raw(startup_manifest)) and nested.get("retained_resource_manifest_sha256")==sha(nd.raw(manifest)),
                "different explicit V12 supplement and retained V11 source manifest custody")
            req(nested.get("opaque_registration_supplement_sha256")==sha(nd.raw(cli_manifest)),
                "different actual V13 opaque registration wrapper custody")
            registration_receipts=nested.get("opaque_callable_registration_source_observations") or []
            req(isinstance(registration_receipts,list) and len(registration_receipts)<=1,
                "different actual opaque registration source observation roster")
            if registration_receipts:
                rr=registration_receipts[0]
                req(rr["source"]==selected_registration and rr["checked_signature"]=="func() []uintptr"
                    and rr["status"]=="exact_checked_source_registration_opaque_callable_storage_and_effect_unresolved_no_linkage_or_provider",
                    "different exact opaque registration source-only custody")
            else:
                req(nested["stage"]=="source_prebind" and bool(nested.get("source_proof_refusals")),
                    "missing opaque registration source observation without explicit refusal")
            startup_receipts=nested.get("startup_adapters_source_observations") or []
            req(isinstance(startup_receipts,list),"different actual startup source observation array")
            if startup_receipts:
                by_startup={x["source"]["bodyless_id"]:x for x in startup_receipts}
                req(len(startup_receipts)==len(by_startup)==4 and set(by_startup)==set(selected_startup),
                    "different exact current checked startup source/object/hand roster")
                for ident,row in by_startup.items():
                    req(row["status"]=="source_bound_startup_only_observation_no_provider_or_execution"
                        and all(row[k]==selected_startup[ident][k] for k in ("source","object","hand")),
                        "different actual explicit startup source/object/hand rejoin")
            else:
                req(nested["stage"]=="source_prebind" and bool(nested.get("source_proof_refusals")),
                    "unprobed startup adapter source without explicit refusal")
            graph=nested.get("instance_graph")
            if graph is not None:
                req(nested["stage"]=="instance_graph_observation" and graph["schema"]=="go2rust-owned-archive-instance-graph-observation/v1"
                    and graph["status"] in ("refused","partial_source_graph_refused","complete_source_graph_observation_not_execution")
                    and graph["actual_main"] and graph["checked_startup_packages"]==54
                    and graph["checked_variable_initializers"]==384 and graph["checked_explicit_init_functions"]==8,
                    "different actual startup/instance graph observation")
                proposed={x["id"] for x in m["adapters"] if x["mode"]!="generated_method"}
                generated={x["id"] for x in m["adapters"] if x["mode"]=="generated_method"}
                req(len(proposed)==13 and len(generated)==4 and len(graph["proposed_hand_cut"])==13
                    and set(graph["proposed_hand_cut"])==proposed and len(graph["selected_original_generated"])==4
                    and set(graph["selected_original_generated"])==generated,"different exact proposed source cut/retained generated source")
                observed=graph.get("observed_instances") or []
                req(isinstance(observed,list) and len({x["instance"] for x in observed})==len(observed)
                    and all(isinstance(x.get("package"),str) and x.get("status") and isinstance(x.get("checked_callable_references"),int) for x in observed)
                    and graph["expanded_instances"]>=0,"different actual unique instance observation")
                req(graph["status"]=="complete_source_graph_observation_not_execution" or bool(graph.get("failure")),
                    "noncomplete source graph missing actual refusal")
            else:
                req(nested["stage"]=="source_prebind" or bool(nested.get("source_proof_refusals")),
                    "instance observation stage missing physical report or explicit observation refusal")
            if graph is not None:
                req(graph.get("startup_roots_queued") is True and graph.get("root_scope")=="whole_program_source_graph_all_startup",
                    "whole original graph did not retain actual startup roots")
                req(graph.get("opaque_callable_registrations_selected")==1 and graph.get("opaque_callable_registration_pending",0)>=0
                    and isinstance(graph.get("opaque_callable_registration_observations_complete"),bool),
                    "different whole graph opaque callable registration selection/count")
                reg_id=selected_registration["bodyless_id"]
                operands=graph.get("opaque_callable_registration_operands_observed") or []
                interned=graph.get("opaque_callable_registrations_interned") or []
                observed_registration=graph.get("opaque_callable_registrations_observed") or []
                req(all(isinstance(x,list) and len(x)==len(set(x)) and set(x)<={reg_id} for x in (operands,interned,observed_registration))
                    and set(observed_registration)<=set(interned)<=set(operands),
                    "different actual opaque registration observation/terminal distinctions")
                if graph["opaque_callable_registration_observations_complete"]:
                    req(graph["status"]=="complete_source_graph_observation_not_execution" and observed_registration==[reg_id]
                        and graph["opaque_callable_registration_pending"]==0,
                        "incomplete opaque registration falsely reported complete")
                observed_startup=graph.get("startup_adapters_observed") or []
                operands=graph.get("startup_adapter_source_operands_observed") or []
                interned=graph.get("startup_adapters_interned") or []
                req(all(len(x)==len(set(x)) for x in (operands,interned,observed_startup))
                    and set(observed_startup)<=set(interned)<=set(operands)<=set(selected_startup),
                    "different actual source operand/interned/expanded startup observation distinction")
                req(graph.get("startup_adapters_selected")==4 and len(observed_startup)==len(set(observed_startup))
                    and set(observed_startup)<=set(selected_startup)
                    and type(graph.get("startup_adapter_pending_count")) is int and 0<=graph["startup_adapter_pending_count"]<=4-len(observed_startup)
                    and graph.get("startup_adapter_observations_complete") is (graph["status"]=="complete_source_graph_observation_not_execution" and len(observed_startup)==4 and graph["startup_adapter_pending_count"]==0),
                    "different explicit selected startup occurrence observations; no provider authority")
            entry=nested.get("entry_only_graph")
            if entry is not None:
                req(entry["schema"]=="go2rust-owned-archive-instance-graph-observation/v1"
                    and entry["status"] in ("refused","partial_source_graph_refused","complete_source_graph_observation_not_execution")
                    and entry["root_scope"]=="entry_only_diagnostic_without_startup_authority"
                    and entry["startup_roots_queued"] is False and entry["actual_main"]
                    and not (entry.get("startup_adapters_observed") or []) and not (entry.get("startup_adapter_source_operands_observed") or [])
                    and not (entry.get("startup_adapters_interned") or []) and not entry.get("startup_adapters_selected",0)
                    and not entry.get("opaque_callable_registrations_selected",0)
                    and not (entry.get("opaque_callable_registration_operands_observed") or [])
                    and not (entry.get("opaque_callable_registrations_interned") or [])
                    and not (entry.get("opaque_callable_registrations_observed") or [])
                    and not entry.get("opaque_callable_registration_pending",0)
                    and not entry.get("opaque_callable_registration_observations_complete",False)
                    and entry["checked_startup_packages"]==54 and entry["checked_variable_initializers"]==384
                    and entry["checked_explicit_init_functions"]==8,
                    "different explicitly diagnostic-only entry root scope")
                proposed={x["id"] for x in m["adapters"] if x["mode"]!="generated_method"}
                generated={x["id"] for x in m["adapters"] if x["mode"]=="generated_method"}
                req(len(entry["proposed_hand_cut"])==13 and set(entry["proposed_hand_cut"])==proposed
                    and len(entry["selected_original_generated"])==4 and set(entry["selected_original_generated"])==generated,
                    "different exact entry-only proposed source cut")
                observed=entry.get("observed_instances") or []
                req(isinstance(observed,list) and len({x["instance"] for x in observed})==len(observed)
                    and all(x["status"]!="actual_startup_references_expanded" for x in observed)
                    and entry["expanded_instances"]>=0,
                    "different actual entry-only instance observation")
                complete=entry["status"]=="complete_source_graph_observation_not_execution"
                req(complete or bool(entry.get("failure")),"missing actual entry-only refusal")
                if complete:
                    req(entry["expanded_instances"]==len(observed),"complete entry-only graph missing exact actual expanded census")
            else:
                complete=False
            view_sources=nested.get("entry_only_single_view_sources")
            get_sources=nested.get("entry_only_observed_byte_results") or []
            if view_sources is not None:
                req(complete and view_sources["schema"]=="go2rust-owned-archive-single-view-source-observation/v1"
                    and view_sources["status"]=="source_observations_only_no_execution_or_omission_authority"
                    and view_sources["expanded_entry_only_frames"]==entry["expanded_instances"],
                    "single-view source observation not joined to complete actual entry-only graph")
                vr=view_sources["observations"];view_specs={x["id"] for x in m["adapters"] if x["mode"]=="read_view_single"}
                req(len(vr)==len(view_specs) and {x["view"] for x in vr}==view_specs,
                    "different exact original view source observation roster")
                for item in vr:
                    req(item["status"] in ("checked_source_only","refused","unprobed_no_expanded_observer"),
                        "unsupported original view source observation result")
                    if item["status"]=="checked_source_only":
                        proof_source=item["source_proof"]
                        req(proof_source["view_declaration"]["id"]==item["view"]
                            and proof_source["generated_forward_declaration"]["id"]==item["forward"]
                            and proof_source["generated_copy_declaration"]["id"]==item["copy"]
                            and proof_source["calls"] and proof_source["observer_declarations"],
                            "different exact checked original view/copy source observation")
                    else:
                        req(bool(item.get("detail")) and not item.get("source_proof"),
                            "view refusal or unprobed site carries fake source grant")
            req(not get_sources or complete,"Get source observation without complete actual entry-only graph")
            input_source=nested.get("entry_only_byte_input_sources")
            if input_source is not None:
                req(complete and isinstance(input_source.get("sites"),list)
                    and isinstance(input_source.get("unobserved_selected_input_operations"),list),
                    "byte-input source observation without complete actual entry-only graph")
            lifecycle=nested.get("entry_only_lifecycle_sources")
            if lifecycle is not None:
                req(complete and lifecycle["schema"]=="go2rust-owned-archive-parent-lifecycle-source-observation/v1"
                    and lifecycle["status"]=="source_observations_only_no_execution_or_omission_authority"
                    and lifecycle["expanded_entry_only_frames"]==entry["expanded_instances"],"different actual lifecycle source scope")
                expected_life={x["id"] for x in m["adapters"] if x["owner"]=="parent" and x["mode"]!="construct_owned_projected"}
                req(len(lifecycle["operations"])==len(expected_life) and {x["operation"] for x in lifecycle["operations"]}==expected_life
                    and all(x["status"] in ("checked_source_only","refused","unprobed_no_expanded_operation") for x in lifecycle["operations"]),
                    "different actual parent lifecycle source roster")
            cfg=nested.get("entry_only_ir")
            if cfg is not None:
                req(complete and cfg["schema"]=="go2rust-owned-archive-entry-ir-observation/v1"
                    and cfg["root_scope"]=="entry_only_disposable_ir_without_startup_or_terminal_authority"
                    and cfg["status"] in ("complete_entry_cfg_observation_not_execution","partial_entry_cfg_observation_refused","refused"),
                    "different actual disposable entry CFG scope")
                req(all(x["status"] in ("lowered_entry_cfg_not_executable","refused") and x["blocks"]>=0 and x["operations"]>=0 for x in cfg["frames"]),
                    "different actual disposable CFG frame status")
            if nested.get("entry_only_source_layout") is not None:
                req(complete and nested["entry_only_source_layout"]["status"]=="checked_entry_source_layout_only"
                    and nested["entry_only_source_layout"]["outside_source_unprobed"],"different actual entry-only source layout scope")
            if nested.get("entry_only_ir_layout") is not None:
                req(cfg is not None and nested["entry_only_ir_layout"]["status"]=="checked_disposable_entry_ir_layout_only","different actual entry CFG layout scope")
            for key in ("entry_only_observed_byte_ir","entry_only_readonly_consumer_ir"):
                req(not nested.get(key) or cfg is not None,"actual source/IR receipt without disposable CFG")
            if nested.get("entry_only_byte_input_ir") is not None:
                req(cfg is not None and nested["entry_only_byte_input_ir"]["status"]=="checked_entry_byte_input_ir_only","different actual input IR observation scope")
            dynamic=nested.get("entry_only_provisional_dynamic")
            if dynamic is not None:
                req(cfg is not None and dynamic["status"] in ("refused","actual_provisional_dynamic_entry_cfg_bound_not_executable"),
                    "different explicit actual provisional dynamic entry status")
                dgraph=dynamic.get("graph");dir_cfg=dynamic.get("ir")
                if dgraph is not None:
                    req(not dgraph["startup_roots_queued"] and dgraph["root_scope"].startswith("entry_only_")
                        and dgraph["actual_main"]==entry["actual_main"] and not dgraph.get("startup_adapters_selected",0)
                        and not (dgraph.get("startup_adapter_source_operands_observed") or [])
                        and not (dgraph.get("startup_adapters_interned") or []) and not (dgraph.get("startup_adapters_observed") or [])
                        and not dgraph.get("opaque_callable_registrations_selected",0)
                        and not (dgraph.get("opaque_callable_registration_operands_observed") or [])
                        and not (dgraph.get("opaque_callable_registrations_interned") or [])
                        and not (dgraph.get("opaque_callable_registrations_observed") or [])
                        and not dgraph.get("opaque_callable_registration_pending",0)
                        and not dgraph.get("opaque_callable_registration_observations_complete",False),
                        "different provisional entry-only root scope")
                opaque_errors=dynamic.get("opaque_builtin_error_interface_sites") or []
                req(isinstance(opaque_errors,list) and len(opaque_errors)<=2
                    and len({(x["source"]["Start"],x["source"]["End"]) for x in opaque_errors})==len(opaque_errors)
                    and all(x["go_file"]=="cmd/readonly_full_probe/main.go"
                        and (x["source"]["Start"],x["source"]["End"]) in ((838,849),(1581,1592))
                        and x["status"]=="actual_builtin_error_interface_unresolved_concrete_and_provider"
                        and re.fullmatch(r"[0-9a-f]{64}",x["source_sha256"]) is not None
                        and x["caller_instance"]>0 and x["block"]>0 and x["instruction"]>=0 for x in opaque_errors),
                    "different actual opaque builtin error-interface source observation")
                if dynamic["status"]=="actual_provisional_dynamic_entry_cfg_bound_not_executable":
                    req(len(opaque_errors)==2 and dgraph is not None and dir_cfg is not None
                        and dgraph["status"]=="complete_source_graph_observation_not_execution"
                        and dir_cfg["status"]=="complete_entry_cfg_observation_not_execution"
                        and dynamic["owner_terminal_type"]>0 and dynamic["child_terminal_type"]>0
                        and dynamic["owner_terminal_type"]!=dynamic["child_terminal_type"]
                        and len(dynamic["methods"])>0 and len({x["declaration"] for x in dynamic["methods"]})==len(dynamic["methods"])
                        and all(x["declaration"] in actual for x in dynamic["methods"])
                        and all(x["declaration"] in actual and actual[x["declaration"]]["mode"]!="generated_method"
                            and x["checked_source_abi_sha256"]==actual[x["declaration"]]["abi_sha256"]
                            for x in dynamic["provisional_checked_hand_shells"]),
                        "different exact provisional concrete method/hand-shell/source ABI scope")
            view_ir=nested.get("entry_only_single_view_ir")
            if view_ir is not None:
                req(isinstance(view_ir,list) and (not view_ir or (dynamic is not None and dynamic["status"]=="actual_provisional_dynamic_entry_cfg_bound_not_executable")),
                    "entry-only view IR without actual provisional dynamic dispatch")
                for row in view_ir:
                    req(row["policy"]=="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"
                        and row["outside_discharged"]==0 and row.get("outside_entry_only_unentered",0)>=0
                        and len(row["observer_sites"])==len(row["consumer_sites"])>0,
                        "different actual entry-only view IR observation or false outside-source execution grant")
            if nested.get("entry_only_handle_ir") is not None:
                handle_ir=nested["entry_only_handle_ir"]
                req(cfg is not None and cfg["status"]=="complete_entry_cfg_observation_not_execution"
                    and entry is not None and entry["status"]=="complete_source_graph_observation_not_execution"
                    and handle_ir["status"]=="checked_disposable_entry_handle_ir_observer_only",
                    "different actual prior entry-only handle IR scope")
            nd.emit_json(proof/"ACTUAL-V11-BOUNDARY-REFUSAL.json",nested)
            details={"actual_cut_boundary_refusal":nd.record(proof/"ACTUAL-V11-BOUNDARY-REFUSAL.json")}
        else:
            nd.emit_json(proof/"ACTUAL-V11-GLOBAL-CLI-REFUSAL.json",diag)
            details={"actual_global_cli_refusal":nd.record(proof/"ACTUAL-V11-GLOBAL-CLI-REFUSAL.json")}
        status="TRANSLATION_REFUSED"
    req(diagnostic_path.is_file() and not diagnostic_path.is_symlink(),"missing actual selected diagnostic report")
    selected_report=nd.object_json(nd.raw(diagnostic_path))
    if status=="TRANSLATION_REFUSED":
        req(selected_report.get("stage")=="source" and selected_report.get("graph_state")=="not_built"
            and selected_report.get("normal_failure")==selected_report.get("global_failure")
            and selected_report.get("normal_failure")==diag,"different exact actual selected diagnostic global/normal refusal")
    admission=selected_report.get("archive_source_admission")
    if status=="TRANSLATION_REFUSED" and admission is not None:
        req(admission.get("normal_failure")==diag["detail"],"different actual archive source normal refusal")
    if admission is not None and admission.get("owned_source_policy") is not None:
        req(admission["owned_source_policy"]=="ordinary-archived-owned-cut-v1","different explicit actual archive policy")
        native_inputs=admission.get("owned_source_native_inputs") or []
        req(isinstance(native_inputs,list) and len({x["package"] for x in native_inputs})==len(native_inputs),
            "different actual native input source census")
        for item in native_inputs:
            req(item["disposition"]=="source_only_native_inputs_no_callable_or_linkage_authority"
                and all(x["bytes"]>=0 and re.fullmatch(r"[0-9a-f]{64}",x["sha256"]) for x in item["files"]),
                "different actual noncallable native input disposition")
        candidates=admission.get("owned_startup_candidates")
        if candidates is not None:
            req(candidates["schema"]=="go2rust-archived-owned-startup-candidates/v1"
                and candidates["status"]=="source_observations_only_no_execution_or_omission_authority",
                "different explicit startup observation status")
            proposed={x["id"] for x in m["adapters"] if x["mode"]!="generated_method"}
            req(len(candidates["proposed_cut_source_ids"])==13 and set(candidates["proposed_cut_source_ids"])==proposed,
                "different proposed source-only startup cut")
            roots=candidates["original_startup_roots"]
            req(len(roots)==392 and all(x["disposition"]=="retained_original_root_effect_ownership_unproved" for x in roots)
                and len(candidates["opaque_startup_packages_unprobed"])==114
                and sum(x["kind"]=="variable_initializer" for x in roots)==384
                and sum(x["kind"]=="explicit_init_function" for x in roots)==8,
                "different exact retained startup source census")
    req(status=="TRANSLATION_REFUSED" and nested is not None and admission is not None,"actual projected source-only attempt must still refuse emission")
    eager=nested.get("instance_graph")
    projected=nested.get("projected_deferred_startup_graph")
    preview=nested.get("retained_startup_cfg_preview")
    req(eager is not None and eager.get("startup_roots_queued") and eager.get("root_scope")!="projected_source_demand_all_startup_roots_no_execution_authority",
        "missing separate actual eager all-startup graph")
    req((projected is None)!=(not nested.get("projected_deferred_startup_failure")),
        "missing or conflicting actual projected source graph disposition")
    measured_unix=[]
    if projected is not None:
        projection_receipt=projected["projected_deferred_startup"]
        req(projected["root_scope"]=="projected_source_demand_all_startup_roots_no_execution_authority"
            and projected["startup_roots_queued"] and projection_receipt["schema"]=="go2rust-archived-owned-projected-deferred-startup-source/v1"
            and projection_receipt["all_original_source_startup_roots_retained"] and projection_receipt["source_registrations_selected"]>=projection_receipt["source_registration_operands_observed"]
            and "graph" not in projected,"different explicit deferred projected source graph scope")
        registrations=projection_receipt["registrations"]
        req(len(registrations)==projection_receipt["source_registrations_selected"]
            and sum(bool(x["registration_operand_observed"]) for x in registrations)==projection_receipt["source_registration_operands_observed"],
            "different exact deferred source registration census")
        known={(7,474,478),(7,490,496),(7,511,517),(8,27762,27842)}
        for observation in registrations:
            row=observation["source_registration"]
            if row["package"]!="golang.org/x/sys/unix" or row["original_root"]["index"] not in (7,8):
                continue
            key=(row["original_root"]["index"],row["operand_start"],row["operand_end"])
            req(key in known and row["native_package_index"]==109,"different exact observed unix callable root/operand")
            measured_unix.append({"key":key,"observed_in_projection":observation["registration_operand_observed"],
                "source_disposition":row["disposition"]})
        req(len({tuple(x["key"]) for x in measured_unix})==len(measured_unix),"duplicate observed unix source registration")

    req((preview is None)!=(not nested.get("retained_startup_cfg_preview_refusal")),
        "missing or conflicting actual visible retained root CFG preview disposition")
    if preview is not None:
        req(preview["schema"]=="go2rust-archived-retained-startup-cfg-observation/v1" and preview["status"] in ("refused","actual_retained_startup_cfg_observation_no_execution_or_omission_authority"),
            "different visible root CFG preview policy")
        selection=preview["selection"]
        req(selection["all_original_variable_initializers"]==384 and selection["all_original_explicit_init_functions"]==8
            and selection["selected_variable_initializers"]==2 and selection["selected_explicit_init_functions"]==0,
            "different exact retained source root schedule")
        if preview["status"]!="refused":
            req({x["global_id"] for x in preview["actual_original_initializer_stores"]}=={"go.global/v1:treedb.dev/cmd/readonly_full_probe#liveKeys","go.global/v1:treedb.dev/readonly#ErrClosed"},
                "different exact generated visible root stores")
    nd.emit_json(proof/"PROJECTED-STARTUP-RESULT.json",{"schema":"treedb-original-startup-projected-source-cfg/v1",
        "status":"ACTUAL_NONEMITTING_SOURCE_OBSERVATION_ATTEMPT","measured_unix_source_registrations":measured_unix,"eager":eager,"projected":projected,"projected_failure":nested.get("projected_deferred_startup_failure"),
        "retained_cfg_preview":preview,"retained_cfg_preview_refusal":nested.get("retained_startup_cfg_preview_refusal"),
        "native_reexecution":False,"manifest_author_reexecution":False,"execution_or_omission_authority":False})
    details["actual_selected_diagnostics"]=nd.record(diagnostic_path)
    nd.emit_json(proof/"RESULT.json",{"status":status,"schema":"treedb-original-v11-owned-hybrid-attempt/v1",
        "actual_author_report":nd.record(report),"actual_manifest":nd.record(manifest),"actual_v12_startup_supplement":nd.record(startup_manifest),"actual_v13_startup_registration":nd.record(cli_manifest),"actual_requested_operations":len(specs),
        "compiler":compiler_pin,"native_reexecution":False,"manifest_author_reexecution":False,"original_source_rejoined":True,
        "rust_runtime_executed":False,"original_runtime_parity":False,**details})

if __name__=="__main__":
    import re
    try:main()
    except (OSError,ValueError,TypeError,KeyError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as exc:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(exc),"translation_launched":LAUNCHED},indent=2)+"\n")
        print("STOP: "+str(exc),file=sys.stderr);sys.exit(1)
