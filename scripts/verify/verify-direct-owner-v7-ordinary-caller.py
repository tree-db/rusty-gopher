#!/usr/bin/env python3
"""Resume actual v7 owner-only ordinary hybrid release proof.
Actual source manifest, compiler emission, native and debug output already
qualified on prior exact artifact. Rejoin an emitted crate only as needed
to recover missing bytes, requiring every previous physical digest. Never
rerun actual native/debug/manifest-author; run only necessary release.
"""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,time,zipfile
from pathlib import Path,PurePosixPath

SOURCES={
  "testdata/typed_ir/direct_owner_catalog/go.mod": [
    "ec63772eb3825187a3450c10f43c7ade3586f88cb573f85d60845e7c656fc3f4",
    "original_go",
    "go.mod"
  ],
  "testdata/typed_ir/direct_owner_catalog/catalog/catalog.go": [
    "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "original_go",
    "catalog/catalog.go"
  ],
  "testdata/typed_ir/direct_owner_catalog/cmd/probe/main.go": [
    "3c200ce56bcbe6b81be16abcfa8e6e6404ad5a9a4d4fa14770f94692a6a72425",
    "original_go",
    "cmd/probe/main.go"
  ],
  "testdata/typed_ir/direct_owner_catalog/hand_operations.rs": [
    "b1871d07db9cf51c76989a9f0e75c3c46b645ca7931336fc9053872e62131062",
    "hand_source",
    "hand_operations.rs"
  ]
}
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
RETAINED_ZIP=(3020849,"28cf8c3397bdf26ec97bacb3d05df72e878ef9ded80e62a6548b673acc10a4f0")
PRIOR_NATIVE_STDERR=(288,"d47f21c85fd99a18222922964d8c8436d8a9000fb132a3fecf9a10c62c92b146")
# Filled from independently verified raw prior members, before publication.
PRIOR_NATIVE_BINARY=(1840245,"ab3b8ff66f31c477a6654cebf0d572bd4dc8890fdbfcb729159e7a0f50f82ba9")
PRIOR_DEBUG_BINARY=(6575864,"000476b840758814cdcd88a0cd1487b3360d1b6d94c9170248221fecad4c608a")
PRIOR_CENSUS=(4150,"cdd33db276c9b131e22a3ee8da2225ce1e00ab7210fbb4afe9b994232cd93a5a")
PRIOR_MANIFEST=(3526,"65220bdca23cf551315d95a4ec3ca0ac1c41d3baeb3faa06016fb4013faf37b9")
EXPECTED_MISSING_GENERATED=[
  "Cargo.lock",
  "Cargo.toml",
  "LICENSE-Go",
  "PATENTS-Go",
  "src/go_callable.rs",
  "src/go_exit.rs",
  "src/go_fmt_scalar.rs",
  "src/go_interface.rs",
  "src/go_interface_std.rs",
  "src/go_map.rs",
  "src/go_memory.rs",
  "src/go_memory_types.rs",
  "src/go_string_range.rs",
  "src/ir_pkg_1_g_catalog.rs",
  "src/ir_pkg_2_g_main.rs",
  "src/typed_ir_runtime.rs"
]
PRIOR_MEMBER_PINS={
  "EXPECTED-INDEPENDENT.stderr": [
    288,
    "d47f21c85fd99a18222922964d8c8436d8a9000fb132a3fecf9a10c62c92b146"
  ],
  "ORIGINAL-AND-HAND-INPUTS.json": [
    573,
    "dc34cd54182563bb5e2530dbb2746001747b20cc63f16156dfc687b135c340b0"
  ],
  "GENERATED-PHYSICAL-CENSUS.json": [
    4150,
    "cdd33db276c9b131e22a3ee8da2225ce1e00ab7210fbb4afe9b994232cd93a5a"
  ],
  "STOP.json": [
    140,
    "5f0b58df6ded0c14eb9a747d354c29a1e99b32ea0ca60303124b88469469da19"
  ],
  "actual-checked-v7-manifest-author.request.json": [
    1497,
    "ab9a6d8ccb7dd5f192dba6e0bc0ab64c6d48b0dffe2299520087ea05831ad6eb"
  ],
  "actual-checked-v7-manifest-author.status.json": [
    278,
    "7bc39a1006dc477d4df6822ca2ddec8ea6367153bf5e92b081b7accecf170c43"
  ],
  "actual-checked-v7-manifest-author.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "actual-checked-v7-manifest-author.stdout": [
    54,
    "4ad34f40d58c237c87c5f27f6eb6b64ce71afd16a499508a2b5729e7585aaee7"
  ],
  "actual-generated-source/src/generated_resource.rs": [
    175,
    "e1716363a36e477c4fc8bf27e2a8fbf777026c645276785022bc919bf3538c19"
  ],
  "actual-generated-source/src/go/catalog/catalog.rs": [
    6489,
    "5186c25865f9ef763a90dd88641b9cc9cde6722f28387d9806bc77ac1d66079b"
  ],
  "actual-generated-source/src/go/cmd/probe/main.rs": [
    46614,
    "9dbe53c93cc3be4381f9261a114d2de5040145398ab722ca5f42be948f274877"
  ],
  "actual-generated-source/src/go_native_local_resource.rs": [
    6909,
    "47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc"
  ],
  "actual-generated-source/src/go_native_owned_resource_lifecycle.rs": [
    17102,
    "2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678"
  ],
  "actual-generated-source/src/go_native_readonly_snapshot.rs": [
    8816,
    "378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d"
  ],
  "actual-generated-source/src/hand_operations.rs": [
    1574,
    "b1871d07db9cf51c76989a9f0e75c3c46b645ca7931336fc9053872e62131062"
  ],
  "actual-generated-source/src/main.rs": [
    760,
    "34f7627a92e74d2a3781a24fe8213751a0c58869a3f92fc67ebd81d11d586af8"
  ],
  "actual-generated-source/src/manual_adapter_1.rs": [
    1147,
    "45e81a403f43241b21596d18444e6bfdcba7f96ea8a95f00ed3b7bd871ec8231"
  ],
  "actual-generated-source/src/manual_adapter_2.rs": [
    1264,
    "477ab1b5d5958b24c166cf832edfbf832a40bad658fad84a543d6cdcad3d2f5c"
  ],
  "actual-generated-source/src/manual_adapter_3.rs": [
    1108,
    "27b3e724f6a8b34b1873b16cea2b98b1df32995cb7363dfe5bdf28c69662659b"
  ],
  "actual-generated-source/src/manual_adapter_4.rs": [
    940,
    "e2001191a66d1333b23ef9fc1e0314b66995927f24aed8236c52677b5afc171b"
  ],
  "actual-ordinary-translate.status.json": [
    275,
    "3be4a1b6227c1fdc8b83cda1e64e69749016bd0b0cc886b2da17fee4f1e62446"
  ],
  "actual-ordinary-translate.request.json": [
    1706,
    "c4b0c906cbca40e873828c76f273b2d0b9b9022c29b4473ef8e6b18f224a00aa"
  ],
  "actual-ordinary-translate.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "actual-ordinary-translate.stdout": [
    45,
    "5e1e3446c00131c179d006d630d3fdb6ac53e780aadddd6111cee70cc452444a"
  ],
  "adapters.json": [
    3526,
    "65220bdca23cf551315d95a4ec3ca0ac1c41d3baeb3faa06016fb4013faf37b9"
  ],
  "cargo-metadata.request.json": [
    961,
    "ad0630e8372cd2598c7897ce7131f0e1b073c50111b313fed9a033d08720a186"
  ],
  "cargo-metadata.status.json": [
    277,
    "0a8121f8787d378b43d61dc8f1ed3ce5df00fe4d2e62529a1661b6b623ae7900"
  ],
  "cargo-metadata.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "cargo-metadata.stdout": [
    1728,
    "5b4f13bff7536dff46d19a39f431916cc1a9fd347ad0370cc58bc595d6f7c6b3"
  ],
  "cargo-path.request.json": [
    276,
    "388a40c0da2acbe5276f3db76c8d4fb4abd8427119dd035ed2aa14bb1a6f2e83"
  ],
  "cargo-path.status.json": [
    274,
    "54939732d81d87c657e0edfb15f47985b4180cd46c6ffec06c06ce0feb3cc95f"
  ],
  "cargo-path.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "cargo-path.stdout": [
    74,
    "5c045ddfac405b9645ba1ae0ff5edf735d5bcd0b7a207926a6325cc0b99b4df2"
  ],
  "cargo-version.request.json": [
    903,
    "04129db36160511f08e853d84bd5eb5479e97a169b30cf10be1ff112c6c2f864"
  ],
  "cargo-version.status.json": [
    275,
    "d2887580a9b5e708098bfa56015e24ef0b2dbc4db548d190120e38436a430427"
  ],
  "cargo-version.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "cargo-version.stdout": [
    337,
    "7b520e617200812b6fe1608525a126e100b33bb1c049adf1e31a0e2df7a226f5"
  ],
  "compiler-build.request.json": [
    1274,
    "3c7c8dbbaa7753182aaa03c639a8b31adc4d5c18c881e0eea56801c9905e432d"
  ],
  "compiler-build.status.json": [
    277,
    "1e478b15cf8af8f423a7dfa756ce7d86b319b18d22a7ae87f3bfeb61f5e71cb2"
  ],
  "compiler-build.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "compiler-build.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "debug-ACTUAL-LINKED-RUST-SOURCE.json": [
    3255,
    "cbd3a8e341677518fd68216799fde44019662f5159c067281fdef24aade5849b"
  ],
  "debug-application": [
    6575864,
    "000476b840758814cdcd88a0cd1487b3360d1b6d94c9170248221fecad4c608a"
  ],
  "debug-application.status.json": [
    275,
    "129c484037380e79369476df008d9b4555b3e1aef9595088f8cf31240498b9ce"
  ],
  "debug-application.request.json": [
    891,
    "e1c53e7cfc07a775f0d1452a27a36820206eb626122867e3822a890d65d42c9c"
  ],
  "debug-application.stderr": [
    288,
    "d47f21c85fd99a18222922964d8c8436d8a9000fb132a3fecf9a10c62c92b146"
  ],
  "debug-application.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "debug-cargo-build.request.json": [
    973,
    "c0ec76afb35dcd38f1164956109bb10332fc55e00842c2de106ec889e60a09c7"
  ],
  "debug-cargo-build.status.json": [
    281,
    "bca76dd55bdabe33cd60deb5fdadec9f253b985f72886c2280b3e57fa254b7b5"
  ],
  "debug-cargo-build.stderr": [
    17020,
    "f57de1b7c3f2f80e3bdff91eb73b837dc712b76c9c9b5249aa27a42c12726f9c"
  ],
  "debug-cargo-build.stdout": [
    898,
    "b2ef438c0c8e8350902fa6329293cb3e319c9e21d303d57c1738e69f5679c30a"
  ],
  "debug-executable.d": [
    2516,
    "c52ea091c34a89b3c72504442efc801418ccf9392908be529af035ecbf7c55a8"
  ],
  "go-build.request.json": [
    1336,
    "06a1acbc85ffe4da5404ee06ecd13bad0dee3839137519a3bece54aa503c6e61"
  ],
  "go-build.status.json": [
    274,
    "ca41d25d30bc7a5acc74804eb9f7497adf9cbae32c7f770d0727d71cbc0fb8f5"
  ],
  "go-build.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "go-build.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "go-effective-env.request.json": [
    1493,
    "79e3db3a0af3193a3c3ceb4553b89692f2d09c7ce63e3fa48919fd4b9e3fe100"
  ],
  "go-effective-env.status.json": [
    275,
    "ece2d3090f01835e8fee5347482379bd1549d7d640f03bd922a17379fdfa4ab0"
  ],
  "go-effective-env.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "go-effective-env.stdout": [
    686,
    "cf54f66034a6abb6b883c9e501f1a395a5625b26fef46e915425b1b48bbdd5da"
  ],
  "go-telemetry-off.request.json": [
    1148,
    "7b1dfddefb3ef4d92bcf6dcdbc77405468d03bfb5aaaa2451f0bf3a2fa37ac9b"
  ],
  "go-telemetry-off.status.json": [
    273,
    "c17c20976e9f52a726a47fa8225d8fd23f071547a24cd90d8c2645d28ce8a5d0"
  ],
  "go-telemetry-off.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "go-telemetry-off.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "go2rust-manifest.json": [
    620,
    "6036d44d5f04a8a3b4d05979235814fd569d8891b503ec7dd826f15820543751"
  ],
  "go2rust-manual-adapters.json": [
    8747,
    "bfcf57ff084aa3a6efeace400d96343d609b8e94878966d0c59f22396ca90678"
  ],
  "go2rust-typed-ir.json": [
    310,
    "88b324ba7582b6c41e13552b72e5a9f9e0484feb01a3396fedc008e0d5795fe1"
  ],
  "native-owner-executable": [
    1840245,
    "ab3b8ff66f31c477a6654cebf0d572bd4dc8890fdbfcb729159e7a0f50f82ba9"
  ],
  "native-run.request.json": [
    873,
    "83f232a2df3ff8fe21bef5572f61bd25c04d04d18f4926da3e3935606fbf22dd"
  ],
  "native-run.status.json": [
    275,
    "89945e02a54f49fe782a4a96adcff7db552acb72ec25adefabf570bb3b070e78"
  ],
  "native-run.stderr": [
    288,
    "d47f21c85fd99a18222922964d8c8436d8a9000fb132a3fecf9a10c62c92b146"
  ],
  "native-run.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "release-cargo-build.request.json": [
    990,
    "0197ce22469eb558d4ed9b5de1f7c901b72a04b99e01099896d14d8ff168b8b9"
  ],
  "release-cargo-build.status.json": [
    282,
    "c588783310fc08cc1d57f3f0ce42b7b70f691b7278e853bed13b03b4547ebb71"
  ],
  "release-cargo-build.stderr": [
    17010,
    "b3f01014f3ddb033c3810e5a2ee60589d58e1cfd4873bd31ff8ae42a567d204d"
  ],
  "release-cargo-build.stdout": [
    904,
    "5c5d8046bbb5cc7d7c27e0fbf79f2f4726ee1282da7af90d1eee89a6848f16a7"
  ],
  "rustc-path.request.json": [
    276,
    "3577a27fc2ee0204ddf22fec75d4636c9f053c41b38381e8c295f851a4c577fb"
  ],
  "rustc-path.status.json": [
    274,
    "6e63f4d263922557d6b6876bb86515f2d716db1319c8b48ff20a4d2a42aa1f11"
  ],
  "rustc-path.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "rustc-path.stdout": [
    74,
    "a4218f2899b6db62e6d0941ff10654e3b145fff95ab8724b93a42e996db16d88"
  ],
  "rustc-version.request.json": [
    903,
    "6edb58deec28d52637b9d7f2d25b02ba39f73f74bf5b951bc32d07b0a33cbc47"
  ],
  "rustc-version.status.json": [
    275,
    "41feba16c0a7a0653f6b2a913edde3663652db990229942b44cfcd440066198d"
  ],
  "rustc-version.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "rustc-version.stdout": [
    196,
    "b1008d5f7681db91d446d2bb0a07af00372bb6cb4d4599e95212e3a8edce4e11"
  ]
}
EXPECTED=b"""disabled true true false
nil-owner true true false true
owners true true true false
first true true 2 2 41 42
fresh true 41 false
empty-missing true true 0 0 true true true true false true
last true 1 43
retired true true true true false true
independent true 53 true
root-identity false
"""
EXPECTED_ADAPTERS=[
  {
    "id": "go.func/v1:example.com/catalogownerprobe/catalog#Open",
    "mode": "construct_owned",
    "function": "Open",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "6fe26bac746262949cb49ce8c681043225d7d5dee41c6085cb75520fa1a8019c",
    "body_sha256": "7d05ad8f049f3bfff82241759b01d4cc715da431791be5ee96dbdcf0182adef9",
    "hand": "open_fields"
  },
  {
    "id": "go.method/v1:example.com/catalogownerprobe/catalog#Catalog.Read",
    "mode": "read_owned",
    "function": "Read",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "8b56b04159f0e1fb4b7814ce70b44adbcc436c7472fa2ee6a776aa8a8b19f9e6",
    "body_sha256": "d7afd5a8f49402b8b9b562ac4fc5e82faafc0e6b005604a0decc05c11cd07bf4",
    "hand": "read"
  },
  {
    "id": "go.method/v1:example.com/catalogownerprobe/catalog#Catalog.Has",
    "mode": "read_owned",
    "function": "Has",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "ca90e001f1a76dd4ed53b4a4a0d599513f8413f8b30c8a01d92e6bff7a1d3235",
    "body_sha256": "cf9f110fcf6b326fcc058a9f647872f6e8baf5fe87f1c53c254ff60e3df92ad0",
    "hand": "has"
  },
  {
    "id": "go.method/v1:example.com/catalogownerprobe/catalog#Catalog.Close",
    "mode": "retire_idempotent",
    "function": "Close",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "3834a1ca7c56d462dce04ca768b3126124a85c3db83e16136b4a80dc8e521284",
    "body_sha256": "fc26457deb232dbe180cb9ca73ff94c4105b84f48ac9834593a2d8a6bd47383e",
    "hand": "close"
  }
]
EXPECTED_ERROR_ROOTS=[
  {
    "variable": "ErrClosed",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "7a4dbf7e70e25869baee4eba956d326b38ab9e49b500429d67271ab6e1e74a3a",
    "rhs_sha256": "2743ae68cffa549aeed35f13fdfca188f88f4838078c1aaac4e7f7297f7934a4"
  },
  {
    "variable": "ErrDisabled",
    "go_file": "catalog/catalog.go",
    "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "declaration_sha256": "3fde229c281c379ae2ee4266713e543a1654a42f3b755c02229aa97976e0c3cc",
    "rhs_sha256": "2a466c66101df1f30fb1c28db62078d9013dcd0bc69e4fb02bfc945c4b310574"
  }
]
EXPECTED_RESOURCE={
  "package": "example.com/catalogownerprobe/catalog",
  "type": "Catalog",
  "go_file": "catalog/catalog.go",
  "go_sha256": "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
  "type_sha256": "77046b366413a8d5cdfe83a487cee4e971426bf4a8cd2b3e9947254cf3775f98",
  "rust_file": "hand_operations.rs",
  "rust_sha256": "b1871d07db9cf51c76989a9f0e75c3c46b645ca7931336fc9053872e62131062",
  "state": "Roster"
}
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical exact source/input "+str(p))
    b=p.read_bytes()
    if expected is not None:req((len(b),sha(b))==expected,"different exact physical binary "+str(p))
    return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):write(p,(json.dumps(v,indent=2,sort_keys=True)+"\n").encode())
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        req(not p.is_symlink(),"unexpected source symlink")
        if p.is_dir():continue
        result[p.relative_to(root).as_posix()]=pin(raw(p))
    return result
def freeze(root):
    for p in root.rglob("*"):p.chmod(stat.S_IMODE(p.stat().st_mode)&~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode)&~0o222)
def run(proof,tag,argv,cwd,env,timeout=180):
    argv=[str(x) for x in argv]
    emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    start=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        write(proof/(tag+".stdout"),exc.stdout or b"");write(proof/(tag+".stderr"),exc.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"elapsed_ns":time.monotonic_ns()-start,
        "stdout":pin(r.stdout),"stderr":pin(r.stderr)})
    req(r.returncode==0,"failed actual process "+tag)
    return r.stdout,r.stderr


def strict_json(b):
    def object_from_pairs(pairs):
        obj={}
        for k,v in pairs:
            req(k not in obj,"duplicate JSON object key "+k)
            obj[k]=v
        return obj
    return json.loads(b,object_pairs_hook=object_from_pairs)

def check_manifest(b):
    manifest=strict_json(b)
    req(set(manifest)=={"schema","resource","adapters","error_roots"}
        and manifest["schema"]=="go2rust-manual-adapters/v7","different exact v7 manifest schema")
    req(manifest["resource"]==EXPECTED_RESOURCE,"different actual checked owner/hand asset")
    rows=manifest["adapters"]
    req(len(rows)==len({r["id"] for r in rows})==4 and
        {row["id"]:{k:v for k,v in row.items() if k!="abi_sha256"} for row in rows}
        =={row["id"]:row for row in EXPECTED_ADAPTERS}
        and all(re.fullmatch("[0-9a-f]{64}",row["abi_sha256"]) for row in rows),
        "different exact actual checked hand function identities/ABI")
    roots=manifest["error_roots"]
    req(len(roots)==len({r["variable"] for r in roots})==2 and
        {r["variable"]:r for r in roots}=={r["variable"]:r for r in EXPECTED_ERROR_ROOTS},
        "different checked original initialized error root rows")
    return manifest

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    p.add_argument("--repository",type=Path,required=True)
    p.add_argument("--evidence",type=Path,required=True)
    p.add_argument("--retained-direct-proof",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not proof.exists()
        and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    g=work/"go";g.mkdir();manual=g
    PHASE="exact_original_go_and_separate_hand_source"
    data={p:raw(repo/p) for p in SOURCES}
    req(all(sha(data[p])==SOURCES[p][0] for p in data),"different exact original source/hand asset")
    for name,(_,role,relative) in SOURCES.items():
        write((g if role=="original_go" else manual)/relative,data[name])
    def go_census():
        return {name:row for name,row in census(g).items() if name not in ("hand_operations.rs","adapters.json")}
    def hand_census():
        return {name:row for name,row in census(g).items() if name in ("hand_operations.rs","adapters.json")}
    before=go_census();hand_before=hand_census()
    req(set(before)=={relative for _,role,relative in SOURCES.values() if role=="original_go"}
        and set(hand_before)=={"hand_operations.rs"},"different exact separate original/hand roster")
    # Original Go files/dirs and separate hand file are frozen before
    # checked authoring. The fixture root permits only the new manifest
    # write in this isolated scope; exact source and hand checks follow.
    for child in (g/"catalog",g/"cmd"):freeze(child)
    (g/"go.mod").chmod(0o444);(manual/"hand_operations.rs").chmod(0o444)
    emit(proof/"ORIGINAL-AND-HAND-INPUTS.json",{"go":before,"hand":hand_before})
    write(proof/"EXPECTED-INDEPENDENT.stderr",EXPECTED)
    PHASE="actual_compiler_and_cargo_tools"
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
    PHASE="retained_actual_checked_manifest_native_and_debug"
    manifest_path=manual/"adapters.json"
    req(not manifest_path.exists(),"unexpected prior checked manifest")
    raw(a.retained_direct_proof,RETAINED_ZIP)
    with zipfile.ZipFile(a.retained_direct_proof) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==84 and all(
            not i.is_dir() and not i.flag_bits&1 and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG)
            and i.filename==PurePosixPath(i.filename).as_posix() and not PurePosixPath(i.filename).is_absolute()
            and all(part not in (".","..") for part in PurePosixPath(i.filename).parts) and "\\" not in i.filename
            for i in rows),"different exact retained artifact member scope")
        req(set(names)==set(PRIOR_MEMBER_PINS),"different prior actual 84 member roster")
        # Authenticate all prior retained physical members without extracting
        # native/debug executables (or running either). The whole archive
        # and actual per-member digests are independently pinned.
        for name,(size,expected) in PRIOR_MEMBER_PINS.items():
            b=z.read(name);req(len(b)==size and sha(b)==expected,"different prior physical member "+name)
        del b
        prior={}
        for name in ("ORIGINAL-AND-HAND-INPUTS.json","adapters.json","GENERATED-PHYSICAL-CENSUS.json",
                     "go2rust-manual-adapters.json","go2rust-manifest.json","go2rust-typed-ir.json","STOP.json",
                     "debug-ACTUAL-LINKED-RUST-SOURCE.json","debug-executable.d"):
            prior[name]=z.read(name)
        req((len(prior["adapters.json"]),sha(prior["adapters.json"]))==PRIOR_MANIFEST and
            (len(prior["GENERATED-PHYSICAL-CENSUS.json"]),sha(prior["GENERATED-PHYSICAL-CENSUS.json"]))==PRIOR_CENSUS,
            "different retained actual manifest/census bytes")
        original=strict_json(prior["ORIGINAL-AND-HAND-INPUTS.json"])
        req(original=={"go":before,"hand":hand_before},"different retained original source/hand inputs")
        for tag in ("actual-checked-v7-manifest-author","compiler-build","actual-ordinary-translate","go-build",
                    "native-run","debug-cargo-build","debug-application","release-cargo-build"):
            status=tag+".status.json";prior[status]=z.read(status)
            r=strict_json(prior[status]);req(r["exit"]==0,"different retained successful process "+tag)
            for suffix in ("stdout","stderr"):
                name=tag+"."+suffix;prior[name]=z.read(name)
                req(pin(prior[name])==r[suffix],"different retained raw process stream "+name)
            prior[tag+".request.json"]=z.read(tag+".request.json")
        stdout=prior["native-run.stdout"];stderr=prior["native-run.stderr"]
        req(stdout==b"" and stderr==EXPECTED and (len(stderr),sha(stderr))==PRIOR_NATIVE_STDERR
            and prior["debug-application.stdout"]==stdout and prior["debug-application.stderr"]==stderr,
            "different retained native/debug actual transcript")
        native=z.read("native-owner-executable");debug=z.read("debug-application")
        req((len(native),sha(native))==PRIOR_NATIVE_BINARY and (len(debug),sha(debug))==PRIOR_DEBUG_BINARY,
            "different retained actual native/debug executable bytes")
        native_pin=pin(native);debug_pin=pin(debug);del native,debug
        req(strict_json(prior["STOP.json"])["reason"]=="missing/duplicate actual generated application binary",
            "different retained release harness stop")
        previous_census=strict_json(prior["GENERATED-PHYSICAL-CENSUS.json"])
        previous_linked=strict_json(prior["debug-ACTUAL-LINKED-RUST-SOURCE.json"])
        req(all(name in previous_census and previous_census[name]==row for name,row in previous_linked.items()),
            "different retained actual debug executable links")
        previous_assets={}
        prefix="actual-generated-source/"
        for name in names:
            if not name.startswith(prefix):continue
            rel=name[len(prefix):];b=z.read(name)
            req(rel in previous_census and pin(b)==previous_census[rel],"different retained actual emitted source "+name)
            previous_assets[rel]=b
        # Retained physical source assets are not enough to rebuild the crate
        # if the prior physical census contains other output files. Do not
        # fabricate them: use one actual exact hash-equivalent CLI emission.
        retained_physical=set(previous_assets)|{"go2rust-manual-adapters.json","go2rust-manifest.json","go2rust-typed-ir.json"}
        missing=set(previous_census)-retained_physical
        req(missing==set(EXPECTED_MISSING_GENERATED) and len(previous_census)==31 and len(previous_linked)==24,
            "different actual missing generated physical source roster")
        release_rows=[json.loads(line) for line in prior["release-cargo-build.stdout"].splitlines() if line.startswith(b"{")]
        release_artifacts=[x for x in release_rows if x.get("reason")=="compiler-artifact" and x.get("executable")]
        req(len(release_artifacts)==1 and release_artifacts[0]["target"]["name"]=="go2rust-output"
            and release_artifacts[0]["profile"]["opt_level"]=="3"
            and release_artifacts[0]["executable"].endswith("/cargo-target/release/go2rust-output")
            and any(x.get("reason")=="build-finished" and x.get("success") is True for x in release_rows),
            "different retained actual prior successful release build")
        for name,b in prior.items():write(proof/"retained"/name,b)
        for name,b in previous_assets.items():write(proof/"retained"/"actual-generated-source"/name,b)
    manifest_bytes=prior["adapters.json"];manifest=check_manifest(manifest_bytes)
    write(manifest_path,manifest_bytes)
    emit(proof/"RETAINED-PROOF.json",{"archive":pin(raw(a.retained_direct_proof)),
        "native_binary":native_pin,"debug_binary":debug_pin,"native_replayed":False,"debug_replayed":False,
        "manifest_author_replayed":False,"previous_release_build_succeeded":True,
        "previous_generated_paths":len(previous_census),"previous_retained_generated_assets":sorted(retained_physical),
        "missing_generated_assets_requiring_exact_emission":sorted(missing)})
    req(go_census()==before and pin(raw(manual/"hand_operations.rs"))==hand_before["hand_operations.rs"],
        "original/hand input changed while authoring checked manifest")
    write(proof/"adapters.json",manifest_bytes)
    manual_before=hand_census()
    req(set(manual_before)=={"hand_operations.rs","adapters.json"} and go_census()==before,
        "different checked manifest/hand source roster")
    freeze(g)
    PHASE="exact_whole_crate_emission_rejoin_only"
    compiler=work/"go2rust"
    run(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,go_env,timeout=300)
    compiler_pin=pin(raw(compiler))
    emit(proof/"ACTUAL-REJOIN-COMPILER.json",compiler_pin)
    # Actual CLI entrypoint accepted only if it emits ordinary original Go caller.
    out=proof/"generated"
    run(proof,"actual-ordinary-translate",[compiler,"translate","--backend","typed-ir","--source",g,
        "--package","./cmd/probe","--tests","omit","--postprocess","none","--manual-adapters",manifest_path,
        "--out",out],work,dict(go_env,PATH=str(go.parent)+":"+str(tools)+":/usr/bin:/bin"),timeout=300)
    req(out.is_dir(),"compiler returned success without actual generated crate")
    generated_before=census(out)
    req(generated_before==previous_census,"different exact previous generated whole-crate path/byte census")
    req(all(raw(out/name)==b for name,b in previous_assets.items()),"different exact prior retained generated source bytes")
    req(all(raw(out/name)==prior[name] for name in ("go2rust-manual-adapters.json","go2rust-manifest.json","go2rust-typed-ir.json")),
        "different exact prior generated source/typed receipts")
    req(raw(out/"src/hand_operations.rs")==raw(manual/"hand_operations.rs"),
        "different physical copied hand operation asset")
    req("src/generated_resource.rs" in generated_before,"missing actual generated resource role/wrapper module")
    receipt=raw(out/"go2rust-manual-adapters.json")
    write(proof/"go2rust-manual-adapters.json",receipt)
    # Exact actual v7 receipt and existing source counterpart files filled
    # from the production compiler contract, no handcrafted substitute.
    file_manifest_bytes=raw(out/"go2rust-manifest.json")
    file_manifest=strict_json(file_manifest_bytes)
    expected_files=[
        {"go":"catalog/catalog.go","rust":"src/go/catalog/catalog.rs",
         "package":"example.com/catalogownerprobe/catalog","role":"production","sha256":before["catalog/catalog.go"]["sha256"]},
        {"go":"cmd/probe/main.go","rust":"src/go/cmd/probe/main.rs",
         "package":"example.com/catalogownerprobe/cmd/probe","role":"production","sha256":before["cmd/probe/main.go"]["sha256"]},
    ]
    req(file_manifest["schema"]=="go2rust-manifest/v1" and file_manifest["backend"]=="typed-ir" and
        file_manifest["files"]==expected_files and not file_manifest.get("not_selected"),
        "different exact ordinary generated source counterpart manifest")
    write(proof/"go2rust-manifest.json",file_manifest_bytes)
    typed_ir_bytes=raw(out/"go2rust-typed-ir.json");typed_ir=strict_json(typed_ir_bytes)
    req(typed_ir["schema"]=="go2rust-typed-ir/v1" and typed_ir["backend"]=="typed-ir"
        and typed_ir["legacy_fallback"] is False and typed_ir["files"]==2 and typed_ir["packages"]==2
        and typed_ir["original_test_roots"]==0 and typed_ir["functions"]>=1 and typed_ir["operations"]>=1,
        "different actual generated ordinary typed IR command receipt")
    write(proof/"go2rust-typed-ir.json",typed_ir_bytes)
    wrapper_paths=sorted(name for name in generated_before if re.fullmatch(r"src/manual_adapter_[0-9]+\.rs",name))
    req(len(wrapper_paths)==4,"different actual generated per-function wrapper file roster")
    required_paths={"src/main.rs","src/go/catalog/catalog.rs","src/go/cmd/probe/main.rs",
        "src/generated_resource.rs","src/hand_operations.rs"}|set(wrapper_paths)
    req(required_paths<=set(generated_before),"missing actual generated caller/counterpart or hand files")
    required_links={str(out/name) for name in required_paths}
    for name in sorted(required_paths):
        write(proof/"actual-generated-source"/name,raw(out/name))
    v7=strict_json(receipt)
    req(v7["schema"]=="go2rust-manual-adapters/receipt-v6" and v7["manifest_path"]=="adapters.json"
        and v7["manifest_sha256"]==sha(manifest_bytes) and v7["manual_bodies"]==4
        and v7["manual_wrapper_operations"]>0 and v7["generated_operations"]>0
        and v7["generated_package_initializers"]>0,
        "different actual source-owned v7 resource/ordinary caller/init receipt")
    owned=v7["owned_resource"]
    req(owned["id"]=="go.resource/v1:example.com/catalogownerprobe/catalog#Catalog"
        and owned["source"]==manifest["resource"] and owned["hand_path"]=="src/hand_operations.rs"
        and owned["hand_sha256"]==sha(raw(out/owned["hand_path"]))
        and owned["root_module_path"]=="src/generated_resource.rs"
        and owned["root_module_sha256"]==sha(raw(out/owned["root_module_path"])),
        "different actual source-owned hand asset/root role module receipt")
    expected_runtime={
        "src/go_native_local_resource.rs": "47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc",
        "src/go_native_readonly_snapshot.rs": "378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d",
        "src/go_native_owned_resource_lifecycle.rs": "2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678"
    }
    runtime_paths=set(expected_runtime)
    req(owned["runtime_sha256"]==expected_runtime and
        all(sha(raw(out/path))==digest for path,digest in expected_runtime.items()),
        "different actual owned resource generic runtime receipt")
    required_paths|=runtime_paths;required_links={str(out/name) for name in required_paths}
    for name in sorted(runtime_paths):write(proof/"actual-generated-source"/name,raw(out/name))
    roots=owned["error_roots"]
    req(len(roots)==len({r["id"] for r in roots})==2 and
        {r["id"]:r["source"] for r in roots}==
        {"example.com/catalogownerprobe/catalog#"+r["variable"]:r for r in manifest["error_roots"]}
        and len({r["symbol"] for r in roots})==2 and all(type(r["symbol"]) is int and r["symbol"]>0 for r in roots),
        "different actual initialized source error root receipt")
    rows=v7["adapters"];by_decl={r["declaration_id"]:r for r in rows}
    req(len(rows)==len(by_decl)==4 and set(by_decl)=={r["id"] for r in manifest["adapters"]},
        "different actual per-function generated wrapper receipt")
    for source in manifest["adapters"]:
        row=by_decl[source["id"]]
        req(row["owned_resource_id"]==owned["id"] and row["declaration_sha256"]==source["declaration_sha256"]
            and row["body_sha256"]==source["body_sha256"] and row["owned_abi_sha256"]==source["abi_sha256"]
            and row["owned_operation"]==source["mode"] and row["hand_symbol"]==source["hand"]
            and row["go_file"]==source["go_file"] and row["go_sha256"]==source["go_sha256"]
            and row["function"]==source["function"] and row["wrapper_path"] in wrapper_paths
            and row["go_package"]==manifest["resource"]["package"]
            and row["source_path"]=="src/hand_operations.rs" and row["input_rust_file"]=="hand_operations.rs"
            and row["rust_sha256"]==manifest["resource"]["rust_sha256"]
            and row["original_rust"]=="src/go/catalog/catalog.rs"
            and row["wrapper_sha256"]==sha(raw(out/row["wrapper_path"])),
            "different actual checked source/function/ABI/generated wrapper link "+source["id"])
    req({r["wrapper_path"] for r in rows}==set(wrapper_paths),"different physical generated wrapper receipt roster")
    emit(proof/"GENERATED-PHYSICAL-CENSUS.json",generated_before)
    req(go_census()==before and hand_census()==manual_before and pin(raw(compiler))==compiler_pin,
        "source/hand/manifest/compiler changed during actual translation")
    PHASE="actual_go_free_ordinary_generated_cargo_release_only"
    # Exact generated Cargo.lock must exist if this is the ordinary pipeline;
    # do not silently mutate compiler-owned source during qualification.
    req("Cargo.toml" in generated_before and "Cargo.lock" in generated_before,"missing generated locked Cargo crate")
    freeze(out)
    meta=strict_json(run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],out,rust_env)[0])
    req(len(meta["packages"])==1 and len(meta["workspace_members"])==1,
        "unexpected external dependencies in neutral owner crate")
    bins=[t for t in meta["packages"][0]["targets"] if t["kind"]==["bin"]]
    req(len(bins)==1,"different actual generated binary target")
    target_name=bins[0]["name"]
    profiles=[]
    for mode in ("release",):
        flags=["--release"]
        build,_=run(proof,mode+"-cargo-build",[cargo,"build","--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],out,rust_env,timeout=300)
        records=[json.loads(line) for line in build.splitlines() if line.startswith(b"{")]
        matches=[x for x in records if x.get("reason")=="compiler-artifact" and x.get("executable")
            and x["target"]["kind"]==["bin"] and x["target"]["name"]==target_name]
        req(len(matches)==1,"missing/duplicate actual generated application binary")
        exe=Path(matches[0]["executable"]).resolve(strict=True)
        req(exe==target/mode/target_name and Path(matches[0]["manifest_path"])==out/"Cargo.toml",
            "different actual executable manifest and target")
        dep=target/mode/(target_name+".d")
        dep_raw=raw(dep);rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing exact actual executable dependency rule")
        raw_inputs=rules[0].split(": ",1)[1].split()
        inputs=set(raw_inputs)
        req(len(raw_inputs)==len(inputs),"duplicate actual executable dependency path")
        # Required source/caller/wrapper hand paths derived from actual strict
        # compiler source-map/receipt above, never hand-generated.
        req(required_links<=inputs and all(Path(x).is_file() for x in required_links),
            "physical executable did not link all actual generated caller/wrapper/hand source inputs")
        linked={}
        for source_name in sorted(x for x in inputs if Path(x).suffix==".rs"):
            path=Path(source_name)
            req(path.is_absolute() and out in path.parents and path.resolve(strict=True)==path,
                "actual Rust prerequisite outside physical generated tree")
            rel=path.relative_to(out).as_posix()
            req(rel in generated_before and pin(raw(path))==generated_before[rel],
                "actual linked Rust source differs from generated physical census")
            linked[rel]=generated_before[rel]
        req(required_links<={str(out/name) for name in linked},"missing required Rust-linked source")
        req(linked==previous_linked,"different actual release versus prior debug physical Rust source roster")
        emit(proof/(mode+"-ACTUAL-LINKED-RUST-SOURCE.json"),linked)
        write(proof/(mode+"-executable.d"),dep_raw)
        ep=pin(raw(exe));actual_stdout,actual_stderr=run(proof,mode+"-application",[exe],work,run_env)
        req(actual_stdout==stdout and actual_stderr==stderr and pin(raw(exe))==ep and
            pin(raw(a.retained_direct_proof))=={"bytes":RETAINED_ZIP[0],"sha256":RETAINED_ZIP[1]},
            "actual generated ordinary caller output differs from native")
        write(proof/(mode+"-application"),raw(exe))
        req(go_census()==before and hand_census()==manual_before and census(out)==generated_before
            and all(raw(repo/p)==data[p] for p in data),
            "source/hand/generated crate changed during actual linked build")
        profiles.append({"mode":mode,"binary":ep,"dep":pin(dep_raw),"actual_linked_required_source_count":len(required_links),"actual_linked_rust_source_count":len(linked),
            "actual_linked_rust_source":linked,
            "stdout":pin(actual_stdout),"stderr":pin(actual_stderr)})
    emit(proof/"RESULT.json",{"schema":"actual-v7-generic-owned-resource-ordinary-caller/v1","status":"PASS",
        "compiler":compiler_pin,"native":native_pin,"native_stderr":pin(stderr),"actual_transcript_lines":10,
        "retained_debug_binary":debug_pin,"retained_debug_stdout":pin(stdout),"retained_debug_stderr":pin(stderr),
        "native_replayed":False,"debug_replayed":False,"manifest_author_replayed":False,
        "previous_whole_crate_census_rejoined":True,"profiles":profiles,
        "actual_generated_ordinary_go_caller":True,"hand_operation_bodies_only":True,
        "resource_owner_methods":4,"source_error_root_identity":True,"derived_interface":False,
        "regeneration_claim":False,"original_TreeDB_execution":False})
    print("PASS actual v7 ordinary generated release caller and retained exact native/debug, whole emitted crate rejoined")

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e)})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
