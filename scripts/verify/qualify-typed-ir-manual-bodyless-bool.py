#!/usr/bin/env python3
"""Explicit checked local bodyless bool ABI, original native and detached Rust proof.

Only the selected, separately hand-authored function is callable in Rust.
Original Go selected native file and dormant declaration remain exact custody.
Resume from exact prior #1003 native and unaffected negative raw receipts.
Only current positive translates; retain the actual corrected dormant refusal and no native replay.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import types
import zipfile

MODULE="neutral.example/bodylessprobe"
SCHEMA="go2rust-manual-bodyless-adapters/v1"
DISPOSITIONS="source-dispositions.json"
PLAN="manual/manual-adapters.json"
HAND="manual/probe.rs"
OLD_SHA="c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE={"go.mod":"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918","main.go":"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd","probe_amd64.s":"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"}
VARIANTS={"reached-dormant":{"sha256":"af078108756bd2b7be5411dadc6c20a4196e17b2fbaa60b7811c2d00fc8bfb19","stderr":"true true false\n"},"wrong-signature":{"sha256":"1dc55d0a6047e97c358f0e9c6f7f6daf3aeabe23d7e6af2924800fa3a39b6d8e","stderr":"1 1\n"}}
PRIOR_SHA="c5e14dc60bf2e2c6de5deeaa83c9f6c024211e89a3c4a471ce676d2f9d9a8920"
PRIOR_BYTES=27249405
PRIOR_PREFIX="manual-bodyless-bool-proof/"
SECOND_PRIOR_SHA="598af33afdc99f23aab8f0fdfabee1cb2835fcecd14f9b2083adb4991cd5bbe1"
SECOND_PRIOR_BYTES=23945786
SECOND_PRIOR_PINS={"positive-translate.status.json":[190,"39760453f14e32273485e63aaae0c980ef24af19b10bea1eb092ed6071dfce35"],"positive-translate.stderr":[123,"e78e0784ac43a7ce5a03315e8efe3bc5f83fa89e2a4375290820e98530fe363e"],"positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant.status.json":[190,"1aa327179fb712588e5d8ad0a71cae68ed7c9e3e4689bfba4662384c8ec28025"],"reached-dormant.stderr":[187,"90eed0969e534e5ab858c0b47db93b2bfd5cb23a51dfd7d0af6d5cbd17b48f3c"],"reached-dormant.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"RESULT.json":[3550,"000d2ee54df1d952ddbac7f1abf3aa7b3bcca2362e93174dcfc42454ad6b95cf"]}
PRIOR_PINS={"go-env-before.status.json":[190,"03bee634315221c86259ec38e41235bef780f427c735aa0e6fd8b2f21655b298"],"go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"native-positive":[1821720,"e4a1315d4dce20452b6215f3c2624ccd6db0e90e3943e4b18c25bf2fc9f32781"],"native-reached-dormant":[1821788,"f0c3cd375758b1d30957f452dbc1c82812468321ed369dd7184760453f679adb"],"native-wrong-signature":[1821736,"d018333c3960bcd5be8068b0a2733a03582806a7dea41bffed123fcfebbdcb43"],"old-v1-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"old-v1-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"old-v1-source/manual/manual-adapters.json":[417,"1ff5eeddd64e9935db4c711c18a36d00f2aa0d4fc3d6d62049457fed5d0f8577"],"old-v1-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"old-v1-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"old-v1-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"old-v1.status.json":[190,"684ee3ef26f5683b2267fb2b271ed7c961c03db32386b2d6cb4d8e5fba28a519"],"positive-go-list.request.json":[1249,"484e25c43fa3c74cd0ac788461b2831f413bb36f1bc09af4dec8ee5147a4ba45"],"positive-go-list.status.json":[190,"b9302c7fee431e26e8a9843d0921e6e10f0a5deb02aca7d53d275ed46def43cf"],"positive-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"positive-go-list.stdout":[1512,"30237bd5d2bba7ad490aa94f6937ea04a07e2797b71c38e7bb7a8021a9049ceb"],"positive-native-build.request.json":[1344,"0b9ff8698e91de5b4ea5decc10c142335ffe19b607c526be279dfa275635c2ba"],"positive-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"positive-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"positive-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"positive-native-run.request.json":[1201,"3d23edc514364ab1e4f6b1f52a35639f11846c18c1118d8a4edee6985696fdf0"],"positive-native-run.status.json":[190,"1c083389f8fc34182f958fe22562b2062b1d1b4378d6a3af0633087160c7ff80"],"positive-native-run.stderr":[10,"05de384028ee63d0edc7697cfebbc07fbe9b216d70ad53f705f8dfdcfe734356"],"positive-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"positive-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"positive-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"positive-source/manual/manual-adapters.json":[426,"8c3bd35c25bfe9015712d2cbb159260f4b1a5d2ca788e1c487f458a1fbad88ec"],"positive-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"positive-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"positive-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"positive-translate.request.json":[1753,"4a92b3f441a1c2e4d600ef1f47ae1e19995a86662387727c83d4acc999336cc4"],"positive-translate.status.json":[190,"2d70473e50779161e5dba204a7e59af6cb404e2a950124860112407ccdc50a27"],"positive-translate.stderr":[177,"9e96ddcd43d68fa8e86e62621d94718cf8b2389140ef8f6ad3593db8cc1f8690"],"positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant-go-list.request.json":[1256,"fe38dabdb9cac1ade53ba1e371e762894da945741a20ec4a90c5d4cb8936e3fb"],"reached-dormant-go-list.status.json":[190,"3babb4e60a0eee4844a129b7d32efb4be059b1de86cd6d40399f78d94652c280"],"reached-dormant-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant-go-list.stdout":[1524,"3961255ad1763a20315033b3e1dad81854c7e54bec7eddffb8f15ff5f8d40331"],"reached-dormant-native-build.request.json":[1358,"22c282cd00c6789418bca2e7a0a60725b0043ccebb2f7e32dec9c84ef0fb9c32"],"reached-dormant-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"reached-dormant-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant-native-run.request.json":[1208,"7c0a3977fdc3d155c5cda229bc548a8f481dfe18c110c37d185651f10367ad6a"],"reached-dormant-native-run.status.json":[190,"392b81857778c75ad3b6e0465f268604c1ce9c2333c55d1a8d3a278642761979"],"reached-dormant-native-run.stderr":[16,"21292c9bf3d397e9d379e157bff311c26bc22df8ada5d51ad926baaefe9ce070"],"reached-dormant-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"reached-dormant-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"reached-dormant-source/main.go":[217,"af078108756bd2b7be5411dadc6c20a4196e17b2fbaa60b7811c2d00fc8bfb19"],"reached-dormant-source/manual/manual-adapters.json":[426,"2d934211a4f73d9252a3d1368986278a785184a07650e3cf5f6aee062b7cabea"],"reached-dormant-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"reached-dormant-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"reached-dormant-source/source-dispositions.json":[1644,"54088bfebe6572cbe50c07515cd510401025fac6e1bb2853bee4c611206a16a2"],"reached-dormant.status.json":[190,"2d70473e50779161e5dba204a7e59af6cb404e2a950124860112407ccdc50a27"],"stale-asm-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"stale-asm-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"stale-asm-source/manual/manual-adapters.json":[426,"8c3bd35c25bfe9015712d2cbb159260f4b1a5d2ca788e1c487f458a1fbad88ec"],"stale-asm-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"stale-asm-source/probe_amd64.s":[161,"f4c1332632a339bfa5638b8785572e4654ff3ce0e3434808eb549afef6fb8031"],"stale-asm-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"stale-asm.status.json":[190,"38e277ec71e018520733046428399e59403ca3ffafff5ddf166f936c0e7869bb"],"stale-rust-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"stale-rust-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"stale-rust-source/manual/manual-adapters.json":[426,"8c3bd35c25bfe9015712d2cbb159260f4b1a5d2ca788e1c487f458a1fbad88ec"],"stale-rust-source/manual/probe.rs":[51,"f43acd43a701b17dfc5a187e1c05dfee9d7a10e3ae8362b417ccc6db363e558c"],"stale-rust-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"stale-rust-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"stale-rust.status.json":[190,"9f0d6eaab9d6f646a457675f56c4bfb0db710433a822d2b9c86eeab69d1affed"],"stale-source-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"stale-source-source/main.go":[197,"1ba37f8d44f93c0cbbbeb4cc14ea38e8659432d1a5fb862bb21054849c181d69"],"stale-source-source/manual/manual-adapters.json":[426,"8c3bd35c25bfe9015712d2cbb159260f4b1a5d2ca788e1c487f458a1fbad88ec"],"stale-source-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"stale-source-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"stale-source-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"stale-source.status.json":[190,"2661f2126e8b0e228b123b7aff65df9aa34c4dfe7c8c4b0b0d08741441f412d0"],"without-source-dispositions-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"without-source-dispositions-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"without-source-dispositions-source/manual/manual-adapters.json":[426,"8c3bd35c25bfe9015712d2cbb159260f4b1a5d2ca788e1c487f458a1fbad88ec"],"without-source-dispositions-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"without-source-dispositions-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"without-source-dispositions-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"without-source-dispositions.status.json":[190,"270fd25b76ef352d6f898400c04800bd62e1b968561843ca36e279e218763827"],"wrong-owner-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"wrong-owner-source/main.go":[196,"05ad176d7c747c4b1d832872eb7ebf35d96fbc62f437e2b5589e4be1de52c3cd"],"wrong-owner-source/manual/manual-adapters.json":[418,"e276d0a74ed2157eb5b9ebfb858ed70fa702a363bd99209faa720639d324d569"],"wrong-owner-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"wrong-owner-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"wrong-owner-source/source-dispositions.json":[1644,"18d6d81872f8224d7621bc7cc8d7bf1e764c686366558821f8fd25f03efb4199"],"wrong-owner.status.json":[190,"4453d301e310715b63359354db2ea94474dce04c6febff0c8d73803a827601be"],"wrong-signature-go-list.request.json":[1256,"7d89556ec81dd3da0aa4df09f6bdda7cf043153709cb078bf239569ecfcb0886"],"wrong-signature-go-list.status.json":[190,"52c29d3c6791b7dcd147da5c928d83fe0a62c0619c393726ed20ec7be6354671"],"wrong-signature-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-signature-go-list.stdout":[1524,"ada66e789fc38394ea5eb1d776cb0c219aec71f6620035fcbcd69141b55bcab4"],"wrong-signature-native-build.request.json":[1358,"5ec857f9f4563009d8fd769cd2c8b0f6bd19bddc570318d236937e75b5c94bdb"],"wrong-signature-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"wrong-signature-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-signature-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-signature-native-run.request.json":[1208,"1c13b8c7124bb83627f9bdb56675dc76ec60aab1ce1086228f51cb0488312c42"],"wrong-signature-native-run.status.json":[190,"102a511b90c05f0db4dbf1a1344a26743d12f2eb9956160e31f7df4d379047ea"],"wrong-signature-native-run.stderr":[4,"3f11ad6bbc7ecca0b2416b713dee77f1a635c00aaeaa946e14cde1c2bfae56d5"],"wrong-signature-source/go.mod":[48,"d985990ef1f83a5ee13ea961b0faeabc5f99f50b8118e4eaaf01bf595f18c918"],"wrong-signature-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-signature-source/main.go":[197,"1dc55d0a6047e97c358f0e9c6f7f6daf3aeabe23d7e6af2924800fa3a39b6d8e"],"wrong-signature-source/manual/manual-adapters.json":[426,"b8e4d3f3e3d1ac06c157c8f857fb40f55605e791651bba699987519e592567d2"],"wrong-signature-source/manual/probe.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"wrong-signature-source/probe_amd64.s":[160,"71fcfc84d11b700256fa6c8170ad8273a396eaa15701b6a8844770eb5f3e02f6"],"wrong-signature-source/source-dispositions.json":[1644,"8777f04bc85777b434fd5b75d6200071fda3e84f5ccbc40c09657a9af41c17c4"],"wrong-signature.status.json":[190,"ec9bfad8e982bbd88a020e3e7b1a724b23a43d1e131430d1af7b3e198521f315"],"old-v1.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"old-v1.stderr":[116,"9974155df24138a19ca320922477209cb5406ca63ac000894599ca498b9cf45f"],"stale-asm.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"stale-asm.stderr":[122,"b9e9fa99334e73f061fbe18e16f5246d9008397131a046fa0cd424c31b0be8aa"],"stale-rust.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"stale-rust.stderr":[114,"700c7d4122c3d0c9a6b09c119dbfcfb3918ad2a8c8a67b5a9d5d1a1f1906510d"],"stale-source.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"stale-source.stderr":[179,"bbdc2fdcc03014822a15716be7e3b0fb7cb56ab4609c0dbb919b62c6fbc5e5ec"],"without-source-dispositions.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"without-source-dispositions.stderr":[140,"47b4a5b214c9e5079155ef063bc4d9f0f315634ac9a6c30966dccfca9cdc10f3"],"wrong-owner.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-owner.stderr":[126,"eb260f64d16d365744f65f048aac2b0065ce229bf14a7942c243388e74cff994"],"wrong-signature.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"wrong-signature.stderr":[145,"d6e06db1e5470ac219e9c725b25efd76c04241a98c2813472079cd981aa22e45"],"RESULT.json":[2605,"c1acbff413648d3f81cd65b67471da4256702672d50baa3dbdb9dfc3b29f4e4e"],"reached-dormant.stderr":[177,"9e96ddcd43d68fa8e86e62621d94718cf8b2389140ef8f6ad3593db8cc1f8690"],"reached-dormant.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"]}
PRIOR_CONTROL_DETAILS={"old-v1":"different actual manual Go function declaration","stale-asm":"changed selected assembly source bytes: probe_amd64.s","stale-rust":"different manual Rust source digest: probe.rs","stale-source":"different explicit selected bodyless source/symbol: go.func/v1:neutral.example/bodylessprobe#dormantCapability","without-source-dispositions":"typed-ir source package has foreign code: neutral.example/bodylessprobe","wrong-owner":"different actual manual Go package: neutral.example/other","wrong-signature":"unproved explicit selected source bodyless bool declaration: probeCapability"}
EXPECTED=b"true true\n"
HAND_BYTES=b"pub(super) fn invoke() -> super::Result0 { true }\n"

def require(ok,detail):
    if not ok:raise ValueError(detail)

def sha(raw):return hashlib.sha256(raw).hexdigest()

def load_old(repo):
    path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different old verifier path")
    raw=path.read_bytes();require(sha(raw)==OLD_SHA,"different pinned old verifier")
    mod=types.ModuleType("bodyless_manual_previous_tools");mod.__file__=str(path)
    exec(compile(raw,str(path),"exec"),mod.__dict__)
    return mod

def write_case(nd,proof,tag,raw,schema=SCHEMA,mutation=None):
    src=proof/(tag+"-source");src.mkdir()
    go=raw["main.go"];asm=raw["probe_amd64.s"];hand=HAND_BYTES
    bodyless=[]
    for name in ("probeCapability","dormantCapability"):
        declaration=("func "+name+"() "+("uint8" if name=="probeCapability" and tag=="wrong-signature" else "bool")).encode()
        start=go.index(declaration);directive=start-len(b"//go:noescape\n")
        require(go[directive:start]==b"//go:noescape\n","different exact original directive/declaration")
        bodyless.append({"id":"go.func/v1:"+MODULE+"#"+name,"go_file":"main.go","go_sha256":sha(go),
            "declaration_start":start,"declaration_end":start+len(declaration),"declaration_sha256":sha(declaration),
            "asm_symbol":"·"+name+"(SB)","directive_start":directive,"directive_end":directive+len(b"//go:noescape"),
            "directive_sha256":sha(b"//go:noescape")})
    spec={"schema":"go2rust-selected-source-dispositions/v1","packages":[{"go_package":MODULE,
        "disposition":"generated_unentered_assembly","assembly_files":[{"file":"probe_amd64.s","bytes":len(asm),"sha256":sha(asm)}],
        "bodyless_functions":sorted(bodyless,key=lambda x:x["id"])}]}
    manifest={"schema":schema,"adapters":[{"package":MODULE,"go_file":"main.go","go_sha256":sha(go),
        "function":"probeCapability","rust_file":"probe.rs","rust_sha256":sha(hand),"args":[]}]}
    if mutation=="wrong-owner":manifest["adapters"][0]["package"]="neutral.example/other"
    if mutation=="stale-rust":hand=hand.replace(b"true",b"false")
    if mutation=="stale-asm":asm=asm+b"\n"
    if mutation=="stale-source":go=go+b"\n"
    expected=dict(raw,**{"main.go":go,"probe_amd64.s":asm,HAND:hand,
        PLAN:(json.dumps(manifest,sort_keys=True,indent=2)+"\n").encode(),
        DISPOSITIONS:(json.dumps(spec,sort_keys=True,indent=2)+"\n").encode()})
    for file,data in expected.items():
        p=src/nd.rel(file);p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(data)
    return src,expected,spec

def reject(nd,proof,tag,argv,src,env,out,detail):
    argv=[str(x) for x in argv]
    nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(src),"environment":env})
    r=subprocess.run(argv,cwd=src,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    nd.emit(proof/(tag+".stdout"),r.stdout);nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out),"different atomic explicit bodyless refusal: "+tag)
    actual=nd.object_json(r.stderr)
    require(isinstance(actual.get("detail"),str) and detail in actual["detail"],"different bodyless refusal detail: "+tag+":"+str(actual))
    return actual

def positive_receipts(nd,out,raw,spec):
    source=nd.object_json(nd.raw(out/"go2rust-source-dispositions.json"))
    require(source["schema"]=="go2rust-source-dispositions-receipt/v2" and source["unentered_assembly"] is True
        and source["whole_init_order_preserved"] is True and source["foreign_implementation_generated"] is False and source["provider_grant"] is False
        and source["source"]["packages"]==spec["packages"] and source["source"]["manifest_sha256"]==sha(raw[DISPOSITIONS]),
        "different exact bodyless source/native assembly custody receipt")
    rows=source["proof"];adapted=rows["adapted_bodyless"];unentered=rows["unentered_bodyless"]
    require(len(adapted)==len(unentered)==1,"different adapted/unentered declaration partition")
    expected={d["id"]:d for d in spec["packages"][0]["bodyless_functions"]}
    for x,name in ((adapted[0],"probeCapability"),(unentered[0],"dormantCapability")):
        ident="go.func/v1:"+MODULE+"#"+name
        d=expected[ident]
        require(x["id"]==ident and x["package"]==MODULE and x["go_file"]=="main.go"
            and all(x[k]==d[k] for k in ("declaration_start","declaration_end","declaration_sha256")),"different exact selected declaration")
    packages=rows["packages"]
    require(len(packages)==1 and packages[0]["package"]==MODULE and packages[0]["globals"]==["initialized"]
        and packages[0]["explicit_inits"]==[] and packages[0]["init_owner_instance"]>0 and packages[0]["init_owner_symbol"]>0
        and len(packages[0]["initializers"])==1,"different original actual package initialization roster")
    init=packages[0]["initializers"][0];rhs=b"probeCapability()";start=raw["main.go"].index(rhs,raw["main.go"].index(b"var initialized"))
    require(init["ordinal"]==0 and init["lhs"]==["initialized"] and init["go_file"]=="main.go" and init["start"]==start
        and init["end"]==start+len(rhs) and init["rhs_sha256"]==sha(rhs),"different original actual initializer expression/ordinal")
    manual=nd.object_json(nd.raw(out/"go2rust-manual-adapters.json"))
    require(manual["schema"]=="go2rust-manual-bodyless-adapters/receipt-v1" and manual["manifest_path"]==PLAN
        and manual["manifest_sha256"]==sha(raw[PLAN]) and manual["manual_bodies"]==1 and manual["manual_wrapper_operations"]==1
        and manual["generated_package_initializers"]==1 and manual["generated_operations"]>0 and len(manual["adapters"])==1,
        "different actual manual bodyless wrapper census")
    item=manual["adapters"][0];a=adapted[0];decl=expected[a["id"]]
    require(item["foreign_bodyless_id"]==a["id"] and item["go_package"]==MODULE and item["go_file"]=="main.go"
        and item["go_sha256"]==sha(raw["main.go"]) and item["function"]=="probeCapability" and item["go_signature"]=="func() bool"
        and item["argument_modes"]==[] and not item["readonly_bytes"] and item["role"]=="manual"
        and item["input_rust_file"]=="probe.rs" and item["rust_sha256"]==sha(raw[HAND])
        and item["symbol"]==a["symbol"] and item["instance"]==a["instance"] and a["manual_adapter"]==1
        and item["span"]["Start"]==decl["declaration_start"] and item["span"]["End"]==decl["declaration_end"],
        "different actual checked bool bodyless ABI/physical source")
    wrapper=str(nd.rel(item["wrapper_path"]));hand=str(nd.rel(item["source_path"]))
    expected_wrapper=(
        '// Explicit manually owned Rust callable; generated ABI only.\n'
        '#[forbid(unsafe_code)]\n#[path = "manual_adapter_1_source.rs"]\nmod source;\n'
        'pub(crate) type Result0 = bool;\n'
        'const IMPLEMENTATION: fn() -> Result0 = source::invoke;\n'
        'pub(crate) fn call() -> Result0 {\n    IMPLEMENTATION()\n}\n').encode()
    require(wrapper=="src/manual_adapter_1.rs" and hand=="src/manual_adapter_1_source.rs"
        and nd.raw(out/hand)==raw[HAND] and nd.raw(out/wrapper)==expected_wrapper
        and item["wrapper_sha256"]==sha(expected_wrapper),"different exact separately owned hand bool ABI wrapper")
    mapping=nd.object_json(nd.raw(out/"go2rust-manifest.json"))
    require(mapping["backend"]=="typed-ir" and len(mapping["files"])==1,"different selected Go source mapping")
    go=mapping["files"][0]
    require(go["go"]=="main.go" and go["package"]==MODULE and go["sha256"]==sha(raw["main.go"])
        and go["rust"]==item["original_rust"] and go["role"]=="production","different actual selected Go Rust counterpart")
    counterpart=str(nd.rel(go["rust"]));nd.raw(out/counterpart)
    require(len({wrapper,hand,counterpart})==3,"different source mapping/hand ownership separation")
    return {"required":[wrapper,hand,counterpart],"source_dispositions":source,"manual":manual}


def retained_prior(nd,proof,path):
    require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different retained prior actual artifact path")
    require(path.stat().st_size==PRIOR_BYTES and sha(path.read_bytes())==PRIOR_SHA,"different retained #1003 whole raw artifact")
    archive=zipfile.ZipFile(path)
    names=archive.namelist()
    require(len(names)==143 and len(names)==len(set(names)),"different retained #1003 raw member roster")
    retained=proof/"retained-1003"
    retained.mkdir()
    # Every reused byte is individually pinned; native executables are
    # authenticated but never restored as executable files or launched.
    def read(name,copy=True):
        require(name in PRIOR_PINS,"unfrozen prior retained member "+name)
        data=archive.read(PRIOR_PREFIX+name)
        expected=PRIOR_PINS[name]
        require([len(data),sha(data)]==expected,"different retained prior raw member "+name)
        if copy:
            out=retained/nd.rel(name)
            out.parent.mkdir(parents=True,exist_ok=True)
            if out.exists():require(nd.raw(out)==data,"different retained copy")
            else:out.write_bytes(data)
        return data
    previous=json.loads(read("RESULT.json"))
    require(previous["status"]=="FAIL" and set(previous["failures"])=={"positive","reached-dormant"},"different previous actual guard failure scope")
    for name,tag in (("positive","positive-translate"),("reached-dormant","reached-dormant")):
        status=json.loads(read(tag+".status.json"))
        stderr=read(tag+".stderr");stdout=read(tag+".stdout")
        require(status["exit"]==2 and stdout==b"" and status["stderr_sha256"]==sha(stderr)
                and status["stdout_sha256"]==sha(stdout) and json.loads(stderr)["detail"]==
                "first selected source disposition profile coexists only with explicit ordinary v1 body adapters",
                "different previous measured schema guard refusal "+name)
    return archive,read

def prior_native(nd,read,name,expected):
    selection=json.loads(read(name+"-go-list.stdout"))
    selection_err=read(name+"-go-list.stderr")
    require(selection_err==b"" and selection["ImportPath"]==MODULE and selection["GoFiles"]==selection["CompiledGoFiles"]==["main.go"]
            and selection["SFiles"]==["probe_amd64.s"] and selection["Module"]["Path"]==MODULE,
            "different retained actual Go source and assembly selection")
    for key in ("CgoFiles","IgnoredGoFiles","IgnoredOtherFiles","CFiles","CXXFiles","MFiles","HFiles","FFiles","SwigFiles","SwigCXXFiles","SysoFiles","EmbedFiles"):
        require(not selection.get(key),"different retained actual foreign metadata")
    for step in ("go-list","native-build","native-run"):
        tag=name+"-"+step
        status=json.loads(read(tag+".status.json"));out=read(tag+".stdout");err=read(tag+".stderr")
        read(tag+".request.json")
        require(status["exit"]==0 and status["stdout_sha256"]==sha(out) and status["stderr_sha256"]==sha(err),
                "different retained actual native/checker status "+tag)
        if step=="native-build":require(out==err==b"","different retained native build stdout/stderr")
        if step=="native-run":require(out==b"" and err==expected,"different exact retained native oracle")
    executable=read("native-"+name,copy=False)
    return (out,err),{"bytes":len(executable),"sha256":sha(executable),"prior_native_executed":True,"current_native_executed":False}

def prior_rejection(read,name):
    status=json.loads(read(name+".status.json"));out=read(name+".stdout");err=read(name+".stderr")
    detail=json.loads(err)
    require(status["exit"]==2 and out==b"" and status["stdout_sha256"]==sha(out) and status["stderr_sha256"]==sha(err)
            and detail["detail"]==PRIOR_CONTROL_DETAILS[name],"different retained prior unaffected source/ABI refusal "+name)
    return detail


def retained_corrected_prior(nd,proof,path):
    require(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different corrected prior actual artifact path")
    require(path.stat().st_size==SECOND_PRIOR_BYTES and sha(path.read_bytes())==SECOND_PRIOR_SHA,"different corrected prior whole raw artifact")
    archive=zipfile.ZipFile(path)
    names=archive.namelist()
    require(len(names)==194 and len(names)==len(set(names)),"different corrected prior raw member roster")
    retained=proof/"retained-corrected-1003";retained.mkdir()
    def read(name):
        pin=SECOND_PRIOR_PINS.get(name)
        if pin is None and name.startswith(("positive-source/","reached-dormant-source/")):pin=PRIOR_PINS.get(name)
        require(pin is not None,"unfrozen corrected prior raw member "+name)
        raw=archive.read(PRIOR_PREFIX+name)
        require([len(raw),sha(raw)]==pin,"different corrected prior raw member "+name)
        out=retained/nd.rel(name);out.parent.mkdir(parents=True,exist_ok=True)
        out.write_bytes(raw)
        return raw
    previous=json.loads(read("RESULT.json"))
    require(previous["status"]=="FAIL" and set(previous["failures"])=={"positive"}
            and previous["current_translation_cases"]==["positive","reached-dormant"] and previous["native_oracles_reused"]==3
            and previous["retained_prior_negative_cases"]==7 and previous["old_native_replayed"] is False
            and previous["prior_artifact_sha256"]==PRIOR_SHA,"different corrected prior actual scope")
    for tag,detail in (("positive-translate","typed IR function lacks checked signature or body"),
        ("reached-dormant","selected source-only foreign body is reached: go.func/v1:"+MODULE+"#dormantCapability")):
        status=json.loads(read(tag+".status.json"));stdout=read(tag+".stdout");stderr=read(tag+".stderr")
        error=json.loads(stderr)
        require(status["exit"]==2 and stdout==b"" and status["stdout_sha256"]==sha(stdout) and status["stderr_sha256"]==sha(stderr)
                and error["code"]=="typed-ir-unsupported" and error["detail"]==detail,"different corrected prior actual measured refusal "+tag)
        if tag=="reached-dormant":
            require(error["path"]=="main.go" and (error["line"],error["column"])==(12,42) and previous["cases"]["reached-dormant"]["refusal"]==error,
                    "different prior actual unlisted bodyless call refusal")
            dormant=error
    return archive,read,dormant

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out","prior-artifact","corrected-prior-artifact"):p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args();repo=a.repository;proof=a.out
    require(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo and repo.is_absolute(),"different pinned host/repo")
    old=load_old(repo)
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",old.NATIVE_HELPER_SHA,"bodyless_native_tools")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"bodyless_author_tools")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"bodyless_rust_tools")
    compiler=nd.regular(a.compiler);compiler_pin=nd.record(compiler)
    fixture=nd.directory(repo/"testdata/typed_ir/manual_bodyless_bool_fixture")
    raw={file:nd.raw(fixture/"consumer"/file) for file in FIXTURE}
    require({name:sha(data) for name,data in raw.items()}==FIXTURE,"different independent frozen positive source")
    revisions={name:nd.raw(fixture/"revisions"/(name+".go.txt")) for name in VARIANTS}
    require(all(sha(rawgo)==VARIANTS[name]["sha256"] for name,rawgo in revisions.items()),"different independent frozen native-valid controls")
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):(proof/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);goroot=nd.directory(go.parent.parent)
    go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
        "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"","GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),
        "GOMODCACHE":str(proof/"modcache"),"GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off",
        "GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","GOTELEMETRY":"off"}
    positive,baseline,spec=write_case(nd,proof,"positive",raw)
    require(nd.command(proof,"go-version",[go,"version"],positive,env)[0]==b"go version go1.26.3 linux/amd64\n","different Go profile")
    nd.command(proof,"go-telemetry-off",[go,"telemetry","off"],positive,env)
    profile=nd.effective(proof,"go-env-before",go,positive,env)
    cases=[("positive",positive,baseline,spec,EXPECTED,"")]
    variants_detail={"reached-dormant":"selected source-only foreign body is reached: go.func/v1:"+MODULE+"#dormantCapability",
        "wrong-signature":"unproved explicit selected source bodyless bool declaration: probeCapability"}
    for name,newgo in revisions.items():
        src,actual,policy=write_case(nd,proof,name,dict(raw,**{"main.go":newgo}))
        cases.append((name,src,actual,policy,VARIANTS[name]["stderr"].encode(),variants_detail[name]))
    controls=[("old-v1","go2rust-manual-adapters/v1",None,"different actual manual Go function declaration"),
        ("without-source-dispositions",SCHEMA,None,"typed-ir source package has foreign code"),
        ("stale-rust",SCHEMA,"stale-rust","different manual Rust source digest"),
        ("stale-asm",SCHEMA,"stale-asm","changed selected assembly source bytes"),
        ("stale-source",SCHEMA,"stale-source","different explicit selected bodyless source/symbol"),
        ("wrong-owner",SCHEMA,"wrong-owner","different actual manual Go package")]
    for name,schema,mutation,detail in controls:
        src,actual,policy=write_case(nd,proof,name,raw,schema,mutation)
        cases.append((name,src,actual,policy,None,detail))
    archive,read=retained_prior(nd,proof,a.prior_artifact)
    corrected_archive,read_corrected,dormant_refusal=retained_corrected_prior(nd,proof,a.corrected_prior_artifact)
    results={};failures={};receipt=None;oracle=None
    for name,src,source,policy,expected,detail in cases:
        try:
            require(nd.census(src)==old.source_map(source),"different captured source fixture")
            for file,data in source.items():require(read(name+"-source/"+file)==data,"different exact retained prior original/manifest/hand bytes")
            if name in ("positive","reached-dormant"):
                for file,data in source.items():require(read_corrected(name+"-source/"+file)==data,"different corrected prior original source bytes")
            native_pin=None
            if expected is not None:
                native,native_pin=prior_native(nd,read,name,expected)
                if name=="positive":oracle=native
            if name in PRIOR_CONTROL_DETAILS:
                # All seven original negative paths refused before the
                # old loader schema compatibility guard (source selection
                # or manual source/ABI matching). That source is unchanged.
                results[name]={"prior_refusal":prior_rejection(read,name),"current_translation":False,"native":native_pin}
                continue
            if name=="reached-dormant":
                results[name]={"prior_current_dormant_refusal":dormant_refusal,"current_translation":False,"native":native_pin}
                continue
            out=proof/("generated-"+name)
            argv=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".","--tests","omit","--postprocess","none","--manual-adapters",src/PLAN,"--out",out]
            if name!="without-source-dispositions":argv.extend(("--source-dispositions",src/DISPOSITIONS))
            if detail:
                results[name]={"refusal":reject(nd,proof,name,argv,src,env,out,detail),"current_translation":True,"native":native_pin}
            else:
                nd.command(proof,name+"-translate",argv,src,env,timeout=600)
                receipt=positive_receipts(nd,out,source,policy)
                results[name]={"actual_source_binding":receipt,"current_translation":True,"native":native_pin}
            require(nd.census(src)==old.source_map(source),"actual input changed during selected translation")
        except (OSError,ValueError,RuntimeError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures[name]=str(exc)
            raw_stop=proof/(name+"-translate.stderr")
            if raw_stop.is_file():
                data=raw_stop.read_bytes()
                print("ACTUAL_BODYLESS_STOP",json.dumps({"case":name,"stderr_sha256":sha(data),"detail":data[:1400].decode("utf-8","replace")}))
    archive.close()
    corrected_archive.close()
    if receipt is not None and oracle is not None and "positive" in results:
        try:
            require(nd.effective(proof,"go-env-after",go,positive,env)==profile,"different exact Go profile")
            hidden=proof/"detached-inputs";hidden.mkdir()
            for _,src,_,_,_,_ in cases:src.rename(hidden/src.name)
            for path in (proof/"modcache",proof/"gocache"):path.rename(hidden/path.name)
            out=proof/"generated-positive";selected=manual.generated_snapshot(out)
            nd.emit_json(proof/"generated-positive-snapshot.json",selected)
            require(not positive.exists() and not (proof/"modcache").exists(),"Go source/cache still at translation path")
            results["positive"]["rust"]=old.qualify_rust(nd,author,manual,proof,"positive",out,selected,receipt,oracle,old.tool_environment(nd,proof))
            require(all(nd.census(hidden/src.name)==old.source_map(source) for _,src,source,_,_,_ in cases)
                and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin and manual.generated_snapshot(out)==selected,"actual final source/tool/generated custody drift")
        except (OSError,ValueError,RuntimeError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures["rust"]=str(exc)
    result={"schema":"go2rust-manual-bodyless-bool-proof/v1","status":"PASS" if not failures and len(results)==len(cases) and "rust" in results["positive"] else "FAIL",
        "cases":results,"failures":failures,"compiler":compiler_pin,"prior_artifact_sha256":PRIOR_SHA,"native_oracles_reused":3,"retained_prior_negative_cases":8,"corrected_prior_artifact_sha256":SECOND_PRIOR_SHA,"current_translation_cases":["positive"],"old_native_replayed":False,"foreign_assembly_implementation_granted":False}
    nd.emit_json(proof/"RESULT.json",result)
    print("ACTUAL_BODYLESS_RESULT",json.dumps({"status":result["status"],"failures":failures,"current_translation_cases":result["current_translation_cases"]},sort_keys=True))
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
