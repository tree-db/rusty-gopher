#!/usr/bin/env python3
"""One explicit archive+resource source/foreign-custody witness.

The selected Go assembly object is present in the native fixture only.
Generated Rust uses an exact original source counterpart and a separate
local hand resource, with no foreign implementation or provider.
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

OLD_SHA="c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
FIXTURE={"consumer/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"consumer/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"consumer/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"revisions/main.go.txt":[275,"005bff71fff7db7772bc2b4ab40cca5913e4ca7510d20b6e1ff087b7d655f34c"],"donor/go.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"donor/foreign.go":[215,"9e521a47171adabee85fad1868c26a23123dd16f40419138e8f0cad3dcd9f694"],"donor/foreign_amd64.s":[309,"0e0e94f9f8934aeb0776c4e41e3d82b5a6d87f6af7a87c855f93337e562daf56"],"hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"]}
MANIFEST="resource-manifest.json"
DONOR="example.test/foreign"
MODULE="neutral.example/archiveresource"
SCHEMA="go2rust-manual-local-resources/v3"
ENTRY="./cmd/probe"
EXPECTED={"positive":b"seed 5 7 12\nresource true\n","reached":b"seed 5 7 12\nresource true\nstartup true\n"}
MANIFEST_SHA="3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"

def require(ok,detail):
    if not ok:raise RuntimeError(detail)

def sha(raw):return hashlib.sha256(raw).hexdigest()

def load_old(repo):
    path=repo/"scripts/verify/qualify-typed-ir-manual-regeneration.py"
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different pinned verifier")
    raw=path.read_bytes();require(sha(raw)==OLD_SHA,"different pinned old verifier")
    mod=types.ModuleType("archive_resource_existing_tools");mod.__file__=str(path)
    exec(compile(raw,str(path),"exec"),mod.__dict__)
    return mod

def emit_case(nd,proof,case,raw,manifest):
    root=proof/(case+"-source");root.mkdir()
    source={k.removeprefix("consumer/"):v for k,v in raw.items() if k.startswith("consumer/")}
    source.update({k:v for k,v in raw.items() if k.startswith("hand/") or k.startswith("manual/")})
    if case=="reached":source["cmd/probe/main.go"]=raw["revisions/main.go.txt"]
    source[MANIFEST]=manifest
    for name,data in source.items():
        target=root/nd.rel(name);target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(data)
    return root,source

PRIOR_SHA="8d48282c5ae67ccfd8603154b1c41f757f50be292ce3b0bc0ceab79158b315cf"
PRIOR_BYTES=26497953
PRIOR_MEMBERS=115
PRIOR_PREFIX="archive-resource-startup-proof/"
PRIOR_PINS={"archive-startup-compiler":[44824677,"368ea29550e3733af6dac4273592ae709445d11bdde4550d69bcd6f15b0ebefd"],"archive-resource-startup-proof/donor-proxy-pins.json":[461,"0edb7cabb14272cb8709de63a11f4a9eb91557ae74b1910807994f6dd31a2a3f"],"archive-resource-startup-proof/RESULT.json":[6368,"3854dcf5408512d77aaaaf481d32b8c91fa1051546bf946987544a9b69bc4035"],"archive-resource-startup-proof/go-env-before.request.json":[1647,"f3dcf2e43fabb1a4dcfb78f14cf06c6f2ca62c8b5942c35b75c7f49dcda0752e"],"archive-resource-startup-proof/go-env-before.status.json":[190,"501d92f76be3e06ee64af4c95e9baff9da52bfc7f4072e0ac5e7218ea5ec2d91"],"archive-resource-startup-proof/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-env-before.stdout":[725,"cc0fc89717c4d845b249d7d88108bdaf961cb9d0b2ff450d90a2c59a0b554fd9"],"archive-resource-startup-proof/go-telemetry-off.request.json":[1231,"68179df7719288aa2f548631c16bfefe993db12a2366856b01818638c34a0f57"],"archive-resource-startup-proof/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-version.request.json":[1218,"e8f9064475eb6bfb035298bed00f03d45f41ae74e2a9b792d0f336ae57fdd233"],"archive-resource-startup-proof/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-startup-proof/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-startup-proof/native-positive":[1825958,"64cab5f5e9bf73ffe955d213bb8773af4ac98190d02079c0c9b1738154ae5cb9"],"archive-resource-startup-proof/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/old-profile.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/native-reached":[1825966,"74fa4b3c290556461e13df4890db9ffbd937be04366f836e8330ae17119341e7"],"archive-resource-startup-proof/old-profile-manifest.json":[2478,"6a88801866d270332e3d5e49c2a960f412faa1093290cf130eaf901785a41874"],"archive-resource-startup-proof/old-profile.request.json":[1798,"876c125cd9dd113b06b3297a93fcd39f7da1529fd1b63e95d3c8e72d1f8b9414"],"archive-resource-startup-proof/old-profile.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/old-profile.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-download.request.json":[1305,"f28514c32e4645ed2bc33b5cdc86bdef02e8f10e00f165e681c17830b221512a"],"archive-resource-startup-proof/positive-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/positive-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-foreign-export.a":[9022,"e564c05465a451af3ab324fd893fd7913d760c45b5f07ab21e442a1cdfd61f49"],"archive-resource-startup-proof/positive-foreign_amd64.o":[2090,"caa6055b9f0442a631844b43a5021c78a7a52acf1b2cee12ac8f904cdd273875"],"archive-resource-startup-proof/positive-go-list.request.json":[1313,"25f478397f6fea7f847f311e01fb17dc427569e8fc9d1e3c3f0dea118c94b6f0"],"archive-resource-startup-proof/positive-go-list.status.json":[190,"b161f46615cde65abf0dfc7fda04e59f29e74d8e234bb6186319acacad65af5e"],"archive-resource-startup-proof/positive-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-go-list.stdout":[60852,"e17a0feb701c9ae2a47f09ecb8e9e6c40e3f14fef5d8f455ce49ac69dfdae2ca"],"archive-resource-startup-proof/positive-native-build.request.json":[1344,"343394294e36742d4701dc7926e8acd0026da3052a3c6c696f1900303507f3fb"],"archive-resource-startup-proof/positive-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/positive-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-native-run.request.json":[1231,"a56be7486da153a5a6c37698ca36f44f48fb19ba62d6cfb208211b22456c55a2"],"archive-resource-startup-proof/positive-native-run.status.json":[190,"5b0e24aa067be0781f6581ab2a31fc4759ac7bf26e2ccc08db5bcd68b7895215"],"archive-resource-startup-proof/positive-native-run.stderr":[26,"c4163ce53ab4fe44eae96f2e2452fa919939ecbe2e6d3ac9913af64190962e27"],"archive-resource-startup-proof/positive-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-nm.request.json":[1337,"b437e443e44990e245d7d9c463d555218618cd42d7400b65573092c468cca4a5"],"archive-resource-startup-proof/positive-nm.status.json":[190,"540e7a57472cef44d1b7cd358e7530ad1ff8479e18763bed7b2791038712572b"],"archive-resource-startup-proof/positive-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-nm.stdout":[508,"dc45c4124a6d160f5244c3392d7440a4df6426f1ec123266e4f72fe85a3da275"],"archive-resource-startup-proof/positive-pack-list.request.json":[1324,"115588d5849108f58b77c050b4fad5d044fae6bd9dc13aa57b1eb8f898168029"],"archive-resource-startup-proof/positive-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-startup-proof/positive-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-startup-proof/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-startup-proof/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/positive-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/positive-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/positive-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/positive-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/positive-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/positive-translate.request.json":[1801,"654486c40964311c50ce42b1f7c1b42d06668edf59c1aef6c8a5d49a61d4f6f6"],"archive-resource-startup-proof/positive-translate.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/positive-translate.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.zip":[851,"69ced1e15bf6a8f08aa583cd4e327841394b1983d020bfcfce05f31ca926990e"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-startup-proof/reached-download.request.json":[1304,"941b21e566aa92b5933bb71c79ef9b97423d4155174143a66ad0a346211f1418"],"archive-resource-startup-proof/reached-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/reached-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-foreign-export.a":[9022,"e564c05465a451af3ab324fd893fd7913d760c45b5f07ab21e442a1cdfd61f49"],"archive-resource-startup-proof/reached-foreign_amd64.o":[2090,"caa6055b9f0442a631844b43a5021c78a7a52acf1b2cee12ac8f904cdd273875"],"archive-resource-startup-proof/reached-go-list.request.json":[1312,"68c5e91fb6dc239f6fb62a220730c47288caa904acae5257cfc3cd9e8bb9c853"],"archive-resource-startup-proof/reached-go-list.status.json":[190,"f84c5eb8356f8c8c8545f0b26d35ef839fcbe8a0380f3852c4ca37c30bce62cd"],"archive-resource-startup-proof/reached-go-list.stdout":[59032,"827c793f8366665ed6c93ba74137634bbd1aa012f5241aa187e2c32a9d195bcc"],"archive-resource-startup-proof/reached-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-native-build.request.json":[1342,"45730edfa32ebd700eb5f203eaac7a98bfddf39d5a647e4d51832665882f7b30"],"archive-resource-startup-proof/reached-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/reached-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-native-run.request.json":[1230,"12d9fd73b4f6d5a103e189855419ebbc3e3249d6cfd6bb8551cb78e4480308e3"],"archive-resource-startup-proof/reached-native-run.status.json":[190,"703518723acb69f465ae202f2e1c0af42aa99b05fec107c45e7a7a93a5907ee0"],"archive-resource-startup-proof/reached-native-run.stderr":[39,"120922bcc5adef6fff2fa097f7ec591d0309a03dbdd47051d94334ba361d1828"],"archive-resource-startup-proof/reached-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-nm.request.json":[1335,"2e85a0d4c711082b54aed5a9d8caa55c0a72d9bac822a7a293f60e7cbbf2a7bb"],"archive-resource-startup-proof/reached-nm.status.json":[190,"540e7a57472cef44d1b7cd358e7530ad1ff8479e18763bed7b2791038712572b"],"archive-resource-startup-proof/reached-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-nm.stdout":[508,"dc45c4124a6d160f5244c3392d7440a4df6426f1ec123266e4f72fe85a3da275"],"archive-resource-startup-proof/reached-pack-list.request.json":[1322,"6f5de8a5978148a64260794a3b6f5540038fa2d90d24832e744504b71357993b"],"archive-resource-startup-proof/reached-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-startup-proof/reached-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/reached-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-startup-proof/reached-source/cmd/probe/main.go":[275,"005bff71fff7db7772bc2b4ab40cca5913e4ca7510d20b6e1ff087b7d655f34c"],"archive-resource-startup-proof/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/reached-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/reached-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/reached-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/reached-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/reached-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/reached-translate.request.json":[1796,"c85e36536361b63f6b64f4d65260a5e8e2776bba926f5aac0e26e1ab8fef6979"],"archive-resource-startup-proof/reached-translate.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/reached-translate.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/stale-root-manifest.json":[3417,"0c4a8398e94842d2a78f8fbf01f4c2f66d697c2f438d17aea00da3e6ea73d26f"],"archive-resource-startup-proof/stale-root.request.json":[1796,"ba57ab5ea43fbf87f5c8087e9cee3e52f76b8911eb64cd4bca01e21b90678056"],"archive-resource-startup-proof/stale-root.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/stale-root.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/stale-root.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/wrong-order-manifest.json":[3417,"78e142454c155b63d55dde1e022bbd493c81b3efbe2f1953f83b5d610b75917e"],"archive-resource-startup-proof/wrong-order.request.json":[1798,"47d1cb384875c14ce059a85ac3c3e9c7771dd2770d346bdaa3051054780e99ee"],"archive-resource-startup-proof/wrong-order.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/wrong-order.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/wrong-order.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"]}

CURRENT_PINS={"archive-resource-startup-proof/RESULT.json":[6577,"ceee6d5a4fce94dc636b027650d739d85f261130165e39aac0978e4c6475b019"],"archive-startup-compiler":[44825253,"801eae10ef12a7968c7d756702f672925f9629a58e1a7aef4cbe2df60c4860f8"],"archive-resource-startup-proof/donor-proxy-pins.json":[491,"0630ebac4e52c059dceb08828884be3829b634340ddc41e983c8cebd57ea4086"],"archive-resource-startup-proof/go-env-before.request.json":[1647,"f3dcf2e43fabb1a4dcfb78f14cf06c6f2ca62c8b5942c35b75c7f49dcda0752e"],"archive-resource-startup-proof/go-env-before.status.json":[190,"501d92f76be3e06ee64af4c95e9baff9da52bfc7f4072e0ac5e7218ea5ec2d91"],"archive-resource-startup-proof/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-env-before.stdout":[725,"cc0fc89717c4d845b249d7d88108bdaf961cb9d0b2ff450d90a2c59a0b554fd9"],"archive-resource-startup-proof/go-telemetry-off.request.json":[1231,"68179df7719288aa2f548631c16bfefe993db12a2366856b01818638c34a0f57"],"archive-resource-startup-proof/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-version.request.json":[1218,"e8f9064475eb6bfb035298bed00f03d45f41ae74e2a9b792d0f336ae57fdd233"],"archive-resource-startup-proof/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-startup-proof/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-startup-proof/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-startup-proof/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/positive-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/positive-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/positive-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/positive-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/positive-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/positive-translate.request.json":[1801,"654486c40964311c50ce42b1f7c1b42d06668edf59c1aef6c8a5d49a61d4f6f6"],"archive-resource-startup-proof/positive-translate.status.json":[190,"b028ecec79c8cb3aca87ace303e0219d95b9b67597399a2141180ba72ee64402"],"archive-resource-startup-proof/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/positive-translate.stderr":[119,"47a04de1a9482827c3a28aa8939d4e8a619174b1c2180399900fd22844af88f5"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-startup-proof/proxy/example.test/foreign/@v/v1.0.0.zip":[851,"69ced1e15bf6a8f08aa583cd4e327841394b1983d020bfcfce05f31ca926990e"],"archive-resource-startup-proof/reached-source/cmd/probe/main.go":[275,"005bff71fff7db7772bc2b4ab40cca5913e4ca7510d20b6e1ff087b7d655f34c"],"archive-resource-startup-proof/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/reached-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/reached-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/reached-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/reached-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/reached-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/restore-donor-module-cache.request.json":[1305,"f28514c32e4645ed2bc33b5cdc86bdef02e8f10e00f165e681c17830b221512a"],"archive-resource-startup-proof/restore-donor-module-cache.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/restore-donor-module-cache.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/restore-donor-module-cache.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-current/RESULT.json":[6429,"93e293f2cbbcceb9330a3c5790034fbcc4544818ad4bfc151c9fc56d410f875c"],"archive-resource-startup-proof/retained-current/positive-translate.request.json":[1801,"654486c40964311c50ce42b1f7c1b42d06668edf59c1aef6c8a5d49a61d4f6f6"],"archive-resource-startup-proof/retained-current/positive-translate.status.json":[190,"ab4ec752039507c300ead72c3d7515e8b1cbc83aaf92248d9f3fa7078756b8cf"],"archive-resource-startup-proof/retained-current/positive-translate.stderr":[136,"bb892a2ce81a6c1fb7af753c9859ba4558a15bca56c435f33986edeb31d8f9d4"],"archive-resource-startup-proof/retained-current/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-current/reached-translate.request.json":[1796,"c85e36536361b63f6b64f4d65260a5e8e2776bba926f5aac0e26e1ab8fef6979"],"archive-resource-startup-proof/retained-current/reached-translate.status.json":[190,"31985a8de9271c6dfd32fa411b61d6010f13d1f2563ca6f3687a8187ecda0866"],"archive-resource-startup-proof/retained-current/reached-translate.stderr":[151,"6a47e2062e3164e032d38c14b1321ddefd0ec4884bc67216b033b62950c6133e"],"archive-resource-startup-proof/retained-current/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-current/retained-prior-pins.json":[18360,"48a72e38def6a27406969396d0b593da5ec3a1794929482afa2f44df0c70954c"],"archive-resource-startup-proof/retained-current/stale-root-manifest.json":[3417,"0c4a8398e94842d2a78f8fbf01f4c2f66d697c2f438d17aea00da3e6ea73d26f"],"archive-resource-startup-proof/retained-current/stale-root.request.json":[1796,"ba57ab5ea43fbf87f5c8087e9cee3e52f76b8911eb64cd4bca01e21b90678056"],"archive-resource-startup-proof/retained-current/stale-root.status.json":[190,"7f29b3d2155b9b3bb86ecde953e4d8b7fac840d91cc7fe9d173621426e20df2f"],"archive-resource-startup-proof/retained-current/stale-root.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-current/stale-root.stderr":[126,"c66fe9d388014977e1de2b86ccb3fa14ec75af542e09c957b9f714a0bb80e3ae"],"archive-resource-startup-proof/retained-current/wrong-order-manifest.json":[3417,"78e142454c155b63d55dde1e022bbd493c81b3efbe2f1953f83b5d610b75917e"],"archive-resource-startup-proof/retained-current/wrong-order.request.json":[1798,"47d1cb384875c14ce059a85ac3c3e9c7771dd2770d346bdaa3051054780e99ee"],"archive-resource-startup-proof/retained-current/wrong-order.status.json":[190,"7f29b3d2155b9b3bb86ecde953e4d8b7fac840d91cc7fe9d173621426e20df2f"],"archive-resource-startup-proof/retained-current/wrong-order.stderr":[126,"c66fe9d388014977e1de2b86ccb3fa14ec75af542e09c957b9f714a0bb80e3ae"],"archive-resource-startup-proof/retained-current/wrong-order.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/RESULT.json":[6368,"3854dcf5408512d77aaaaf481d32b8c91fa1051546bf946987544a9b69bc4035"],"archive-resource-startup-proof/retained-prior/donor-proxy-pins.json":[461,"0edb7cabb14272cb8709de63a11f4a9eb91557ae74b1910807994f6dd31a2a3f"],"archive-resource-startup-proof/retained-prior/go-env-before.request.json":[1647,"f3dcf2e43fabb1a4dcfb78f14cf06c6f2ca62c8b5942c35b75c7f49dcda0752e"],"archive-resource-startup-proof/retained-prior/go-env-before.status.json":[190,"501d92f76be3e06ee64af4c95e9baff9da52bfc7f4072e0ac5e7218ea5ec2d91"],"archive-resource-startup-proof/retained-prior/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/go-env-before.stdout":[725,"cc0fc89717c4d845b249d7d88108bdaf961cb9d0b2ff450d90a2c59a0b554fd9"],"archive-resource-startup-proof/retained-prior/go-telemetry-off.request.json":[1231,"68179df7719288aa2f548631c16bfefe993db12a2366856b01818638c34a0f57"],"archive-resource-startup-proof/retained-prior/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/retained-prior/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/go-version.request.json":[1218,"e8f9064475eb6bfb035298bed00f03d45f41ae74e2a9b792d0f336ae57fdd233"],"archive-resource-startup-proof/retained-prior/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-startup-proof/retained-prior/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/old-profile-manifest.json":[2478,"6a88801866d270332e3d5e49c2a960f412faa1093290cf130eaf901785a41874"],"archive-resource-startup-proof/retained-prior/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-startup-proof/retained-prior/old-profile.request.json":[1798,"876c125cd9dd113b06b3297a93fcd39f7da1529fd1b63e95d3c8e72d1f8b9414"],"archive-resource-startup-proof/retained-prior/old-profile.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/retained-prior/old-profile.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-download.request.json":[1305,"f28514c32e4645ed2bc33b5cdc86bdef02e8f10e00f165e681c17830b221512a"],"archive-resource-startup-proof/retained-prior/old-profile.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/retained-prior/positive-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/retained-prior/positive-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-foreign-export.a":[9022,"e564c05465a451af3ab324fd893fd7913d760c45b5f07ab21e442a1cdfd61f49"],"archive-resource-startup-proof/retained-prior/positive-foreign_amd64.o":[2090,"caa6055b9f0442a631844b43a5021c78a7a52acf1b2cee12ac8f904cdd273875"],"archive-resource-startup-proof/retained-prior/positive-go-list.request.json":[1313,"25f478397f6fea7f847f311e01fb17dc427569e8fc9d1e3c3f0dea118c94b6f0"],"archive-resource-startup-proof/retained-prior/positive-go-list.status.json":[190,"b161f46615cde65abf0dfc7fda04e59f29e74d8e234bb6186319acacad65af5e"],"archive-resource-startup-proof/retained-prior/positive-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-go-list.stdout":[60852,"e17a0feb701c9ae2a47f09ecb8e9e6c40e3f14fef5d8f455ce49ac69dfdae2ca"],"archive-resource-startup-proof/retained-prior/positive-native-build.request.json":[1344,"343394294e36742d4701dc7926e8acd0026da3052a3c6c696f1900303507f3fb"],"archive-resource-startup-proof/retained-prior/positive-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/retained-prior/positive-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-native-run.status.json":[190,"5b0e24aa067be0781f6581ab2a31fc4759ac7bf26e2ccc08db5bcd68b7895215"],"archive-resource-startup-proof/retained-prior/positive-native-run.request.json":[1231,"a56be7486da153a5a6c37698ca36f44f48fb19ba62d6cfb208211b22456c55a2"],"archive-resource-startup-proof/retained-prior/positive-native-run.stderr":[26,"c4163ce53ab4fe44eae96f2e2452fa919939ecbe2e6d3ac9913af64190962e27"],"archive-resource-startup-proof/retained-prior/positive-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-nm.request.json":[1337,"b437e443e44990e245d7d9c463d555218618cd42d7400b65573092c468cca4a5"],"archive-resource-startup-proof/retained-prior/positive-nm.status.json":[190,"540e7a57472cef44d1b7cd358e7530ad1ff8479e18763bed7b2791038712572b"],"archive-resource-startup-proof/retained-prior/positive-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-nm.stdout":[508,"dc45c4124a6d160f5244c3392d7440a4df6426f1ec123266e4f72fe85a3da275"],"archive-resource-startup-proof/retained-prior/positive-pack-list.request.json":[1324,"115588d5849108f58b77c050b4fad5d044fae6bd9dc13aa57b1eb8f898168029"],"archive-resource-startup-proof/retained-prior/positive-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-startup-proof/retained-prior/positive-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/positive-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-startup-proof/retained-prior/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/retained-prior/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-startup-proof/retained-prior/positive-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/retained-prior/positive-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/retained-prior/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/retained-prior/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/retained-prior/positive-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/retained-prior/positive-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/retained-prior/positive-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/retained-prior/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/retained-prior/positive-translate.request.json":[1801,"654486c40964311c50ce42b1f7c1b42d06668edf59c1aef6c8a5d49a61d4f6f6"],"archive-resource-startup-proof/retained-prior/positive-translate.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/retained-prior/positive-translate.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/retained-prior/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-startup-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-startup-proof/retained-prior/reached-download.request.json":[1304,"941b21e566aa92b5933bb71c79ef9b97423d4155174143a66ad0a346211f1418"],"archive-resource-startup-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.zip":[851,"69ced1e15bf6a8f08aa583cd4e327841394b1983d020bfcfce05f31ca926990e"],"archive-resource-startup-proof/retained-prior/reached-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/retained-prior/reached-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-foreign-export.a":[9022,"e564c05465a451af3ab324fd893fd7913d760c45b5f07ab21e442a1cdfd61f49"],"archive-resource-startup-proof/retained-prior/reached-foreign_amd64.o":[2090,"caa6055b9f0442a631844b43a5021c78a7a52acf1b2cee12ac8f904cdd273875"],"archive-resource-startup-proof/retained-prior/reached-go-list.request.json":[1312,"68c5e91fb6dc239f6fb62a220730c47288caa904acae5257cfc3cd9e8bb9c853"],"archive-resource-startup-proof/retained-prior/reached-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-go-list.stdout":[59032,"827c793f8366665ed6c93ba74137634bbd1aa012f5241aa187e2c32a9d195bcc"],"archive-resource-startup-proof/retained-prior/reached-go-list.status.json":[190,"f84c5eb8356f8c8c8545f0b26d35ef839fcbe8a0380f3852c4ca37c30bce62cd"],"archive-resource-startup-proof/retained-prior/reached-native-build.request.json":[1342,"45730edfa32ebd700eb5f203eaac7a98bfddf39d5a647e4d51832665882f7b30"],"archive-resource-startup-proof/retained-prior/reached-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-startup-proof/retained-prior/reached-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-native-run.request.json":[1230,"12d9fd73b4f6d5a103e189855419ebbc3e3249d6cfd6bb8551cb78e4480308e3"],"archive-resource-startup-proof/retained-prior/reached-native-run.status.json":[190,"703518723acb69f465ae202f2e1c0af42aa99b05fec107c45e7a7a93a5907ee0"],"archive-resource-startup-proof/retained-prior/reached-native-run.stderr":[39,"120922bcc5adef6fff2fa097f7ec591d0309a03dbdd47051d94334ba361d1828"],"archive-resource-startup-proof/retained-prior/reached-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-nm.request.json":[1335,"2e85a0d4c711082b54aed5a9d8caa55c0a72d9bac822a7a293f60e7cbbf2a7bb"],"archive-resource-startup-proof/retained-prior/reached-nm.status.json":[190,"540e7a57472cef44d1b7cd358e7530ad1ff8479e18763bed7b2791038712572b"],"archive-resource-startup-proof/retained-prior/reached-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-nm.stdout":[508,"dc45c4124a6d160f5244c3392d7440a4df6426f1ec123266e4f72fe85a3da275"],"archive-resource-startup-proof/retained-prior/reached-pack-list.request.json":[1322,"6f5de8a5978148a64260794a3b6f5540038fa2d90d24832e744504b71357993b"],"archive-resource-startup-proof/retained-prior/reached-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-startup-proof/retained-prior/reached-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/reached-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-startup-proof/retained-prior/reached-source/cmd/probe/main.go":[275,"005bff71fff7db7772bc2b4ab40cca5913e4ca7510d20b6e1ff087b7d655f34c"],"archive-resource-startup-proof/retained-prior/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-startup-proof/retained-prior/reached-source/go.sum":[159,"5d20300b00fe735d42e21b7ad3016c7ecab41794d0fbd52a8ccf7c2c10b7015f"],"archive-resource-startup-proof/retained-prior/reached-source/hand/ledger-accepts.rs":[257,"f53004cee32144f46953cbb17b5c0d59416f1528f2c3e1d18eab4cb5ffb973eb"],"archive-resource-startup-proof/retained-prior/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-startup-proof/retained-prior/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-startup-proof/retained-prior/reached-source/manual/manifest.json":[461,"10302bf4133a88661771fd8ce15b08625b1d43dd4a457b8280feb065a8840872"],"archive-resource-startup-proof/retained-prior/reached-source/manual/startup.rs":[50,"81364832cd29d883a9ab544ff6969247944d5f97aec3f57a908b44e49c9f9950"],"archive-resource-startup-proof/retained-prior/reached-source/resource-manifest.json":[3417,"3224b7ee4df0d4fda5987c54c754a0f821ea43ea02d070cdfdbce51a4e36683d"],"archive-resource-startup-proof/retained-prior/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-startup-proof/retained-prior/reached-translate.request.json":[1796,"c85e36536361b63f6b64f4d65260a5e8e2776bba926f5aac0e26e1ab8fef6979"],"archive-resource-startup-proof/retained-prior/reached-translate.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/retained-prior/reached-translate.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/retained-prior/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/stale-root-manifest.json":[3417,"0c4a8398e94842d2a78f8fbf01f4c2f66d697c2f438d17aea00da3e6ea73d26f"],"archive-resource-startup-proof/retained-prior/stale-root.request.json":[1796,"ba57ab5ea43fbf87f5c8087e9cee3e52f76b8911eb64cd4bca01e21b90678056"],"archive-resource-startup-proof/retained-prior/stale-root.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/retained-prior/stale-root.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/retained-prior/stale-root.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior/wrong-order-manifest.json":[3417,"78e142454c155b63d55dde1e022bbd493c81b3efbe2f1953f83b5d610b75917e"],"archive-resource-startup-proof/retained-prior/wrong-order.request.json":[1798,"47d1cb384875c14ce059a85ac3c3e9c7771dd2770d346bdaa3051054780e99ee"],"archive-resource-startup-proof/retained-prior/wrong-order.status.json":[190,"65315738d49f479272653c4e6e4032548cfd0e1e04ce134c7d28f3ff1b00fd02"],"archive-resource-startup-proof/retained-prior/wrong-order.stderr":[243,"d7fd17d6696911813689a618f9fb74152477c574e4bd1d9bea9624291937de98"],"archive-resource-startup-proof/retained-prior/wrong-order.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-startup-proof/retained-prior-pins.json":[29421,"fdcc49e582656bfe998faaeef4277b96c8d16b5997a9761694129751cf2cb900"]}
CURRENT_SHA="95494c82ddc82a256dff2a8bc99cad840f6a7524ee46b0ea596b159ff9169f31"
CURRENT_BYTES=24324129
CURRENT_MEMBERS=179

def retained_initial(nd,proof,path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode)
            and path.stat().st_size==CURRENT_BYTES and sha(path.read_bytes())==CURRENT_SHA,"different exact current #1025 raw artifact")
    old=proof/"retained-prior";old.mkdir()
    retained={};recent={};prefix=PRIOR_PREFIX+"retained-prior/"
    with zipfile.ZipFile(path) as z:
        names=z.namelist()
        require(len(names)==CURRENT_MEMBERS and len(set(names))==CURRENT_MEMBERS and set(names)==set(CURRENT_PINS),"different exact current raw member roster")
        for name in sorted(names):
            info=z.getinfo(name);length,digest=CURRENT_PINS[name]
            require(info.file_size==length,"different exact current raw member size: "+name)
            body=z.read(name);require(len(body)==length and sha(body)==digest,"different exact current raw member SHA: "+name)
            if name.startswith(prefix):
                logical=name.removeprefix(prefix)
                require(PRIOR_PINS[PRIOR_PREFIX+logical]==[length,digest],"different exact retained original native raw member")
                dest=old/nd.rel(logical);dest.parent.mkdir(parents=True,exist_ok=True);nd.emit(dest,body);retained[logical]=body
            elif name.startswith(PRIOR_PREFIX+"retained-current/") or name.startswith(PRIOR_PREFIX) and name.removeprefix(PRIOR_PREFIX) in (
                "RESULT.json","retained-prior-pins.json",*(tag+suffix for tag in ("positive-translate",)
                                                      for suffix in (".status.json",".stdout",".stderr",".request.json"))):
                logical=name.removeprefix(PRIOR_PREFIX)
                dest=proof/"retained-current"/nd.rel(logical);dest.parent.mkdir(parents=True,exist_ok=True);nd.emit(dest,body);recent[logical]=body
                if logical.startswith("retained-current/") and logical.removeprefix("retained-current/") not in ("RESULT.json","retained-prior-pins.json","positive-translate.request.json","positive-translate.status.json","positive-translate.stdout","positive-translate.stderr"):
                    recent[logical.removeprefix("retained-current/")]=body
    expected=set(PRIOR_PINS)-{"archive-startup-compiler",PRIOR_PREFIX+"native-positive",PRIOR_PREFIX+"native-reached"}
    require({PRIOR_PREFIX+k for k in retained}==expected,"different original native materialized roster")
    prior=nd.object_json(recent["retained-current/retained-prior-pins.json"])
    require(prior["sha256"]==PRIOR_SHA and prior["all_member_pins"]==PRIOR_PINS and not prior["old_native_binaries_materialized"],
            "different original native/object raw custody")
    nd.emit_json(proof/"retained-prior-pins.json",{"artifact":17862056170,"bytes":CURRENT_BYTES,"sha256":CURRENT_SHA,
        "all_member_pins":CURRENT_PINS,"old_native_binaries_materialized":False,"first_actual_artifact_sha256":PRIOR_SHA})
    return retained,recent

def proxy_fixture(nd,proof,raw,retained):
    proxy=proof/"proxy";where=proxy/"example.test/foreign/@v";where.mkdir(parents=True)
    for name in ("v1.0.0.mod","v1.0.0.info","v1.0.0.zip"):
        data=retained["proxy/example.test/foreign/@v/"+name];(where/name).write_bytes(data)
    require(nd.raw(where/"v1.0.0.mod")==raw["donor/go.mod"],"different exact retained donor metadata")
    with zipfile.ZipFile(where/"v1.0.0.zip") as z:
        names=z.namelist();expected={DONOR+"@v1.0.0/"+k.removeprefix("donor/"):v for k,v in raw.items() if k.startswith("donor/")}
        require(len(names)==len(expected) and set(names)==set(expected),"different exact retained donor archive")
        for name,value in expected.items():require(z.read(name)==value,"different exact retained donor original source")
    nd.emit_json(proof/"donor-proxy-pins.json",{"archive":nd.record(where/"v1.0.0.zip"),"module":nd.record(where/"v1.0.0.mod"),"prior_bytes_reused":True})
    return proxy

def selected_rows(raw):
    text=raw.decode("utf-8");decoder=json.JSONDecoder();rows=[];offset=0
    while offset<len(text):
        while offset<len(text) and text[offset].isspace():offset+=1
        if offset==len(text):break
        row,offset=decoder.raw_decode(text,offset);rows.append(row)
    require(len({r["ImportPath"] for r in rows})==len(rows),"different selected Go package identity roster")
    return {r["ImportPath"]:r for r in rows}

def retained_case(nd,tag,src,source,raw,retained,prior):
    source["go.sum"]=retained[tag+"-source/go.sum"];(src/"go.sum").write_bytes(source["go.sum"])
    for file,data in source.items():require(retained[tag+"-source/"+file]==data,"different exact retained native source/manifest/hand:"+file)
    for phase in ("download","go-list","pack-list","nm","native-build","native-run"):
        label=tag+"-"+phase;status=nd.object_json(retained[label+".status.json"])
        require(status["exit"]==0 and status["stdout_sha256"]==sha(retained[label+".stdout"])
                and status["stderr_sha256"]==sha(retained[label+".stderr"]),"different retained actual process:"+label)
    rows=selected_rows(retained[tag+"-go-list.stdout"]);row=rows[DONOR]
    require({k for k,v in rows.items() if not v.get("Standard",False)}=={DONOR,MODULE+"/store",MODULE+"/cmd/probe"}
            and row["GoFiles"]==["foreign.go"] and nd.names(Path(row["Dir"]),row["CompiledGoFiles"],absolute=True)==["foreign.go"]
            and row["SFiles"]==["foreign_amd64.s"] and row["Module"]["Path"]==DONOR and row["Module"]["Version"]=="v1.0.0"
            and row["Module"]["GoVersion"]=="1.26.3" and not row["Module"].get("Replace"),"different retained actual selected source graph")
    obj=prior["cases"][tag]["source_object"];archive=retained[tag+"-foreign-export.a"];body=retained[tag+"-foreign_amd64.o"];nm=retained[tag+"-nm.stdout"]
    require(obj["archive"]["sha256"]==sha(archive) and obj["object"]["sha256"]==sha(body) and obj["nm_sha256"]==sha(nm)
            and obj["row"]==row and retained[tag+"-pack-list.stdout"].decode().splitlines()==["__.PKGDEF","_go_.o","foreign_amd64.o"],
            "different retained actual selected archive/object evidence")
    require(b"example.test/foreign.StartupCapability" in nm and b"example.test/foreign.Dormant" in nm and b"valueTable<1>" in nm
            and nm.count(b"         U \n")==4,"different exact observed native object symbol surface")
    native=(retained[tag+"-native-run.stdout"],retained[tag+"-native-run.stderr"])
    require(native==(b"",EXPECTED[tag]) and prior["cases"][tag]["native"]["sha256"]==PRIOR_PINS[PRIOR_PREFIX+"native-"+tag][1],
            "different exact retained actual Go native oracle")
    tr=tag+"-translate";status=nd.object_json(retained[tr+".status.json"])
    require(status["exit"]==2 and status["stderr_sha256"]==sha(retained[tr+".stderr"]) and retained[tr+".stdout"]==b""
            and "explicit nonempty --manual-local-resources requires fresh ordinary typed-ir" in nd.object_json(retained[tr+".stderr"])["detail"],
            "different retained actual CLI refusal")
    return native,obj,prior["cases"][tag]["native"]

def reject(nd,proof,tag,argv,src,env,out,detail):
    argv=[str(x) for x in argv];nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(src),"environment":env})
    r=subprocess.run(argv,cwd=src,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    nd.emit(proof/(tag+".stdout"),r.stdout);nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out),"different actual atomic archived resource refusal")
    actual=nd.object_json(r.stderr);require(detail in actual["detail"],"different observed archived resource refusal: "+str(actual))
    return actual

def retained_refusal(nd,raw,tag,detail):
    status=nd.object_json(raw[tag+".status.json"]);failure=nd.object_json(raw[tag+".stderr"])
    require(status["exit"]==2 and status["stderr_sha256"]==sha(raw[tag+".stderr"]) and
            raw[tag+".stdout"]==b"" and detail in failure["detail"],"different retained actual refusal:"+tag)
    return failure

def actual_receipts(nd,out,raw,manifest,object_proof):
    foreign=nd.object_json(nd.raw(out/"go2rust-archive-resource-foreign-custody.json"))
    require(foreign["schema"]=="go2rust-archived-resource-foreign-custody/v1"
            and foreign["native_linked"] is False and foreign["provider_authority"] is False
            and len(foreign["assembly_files"])==1 and len(foreign["unentered_bodyless"])==1,
            "different actual archived foreign source no-entry proof")
    file=foreign["assembly_files"][0];row=foreign["unentered_bodyless"][0]
    asm=raw["donor/foreign_amd64.s"];body=raw["donor/foreign.go"];decl=b"func Dormant() bool"
    at=body.index(decl)
    require(file["package"]==DONOR and file["assembly_go_path"]=="@modules/"+DONOR+"@v1.0.0/foreign_amd64.s"
            and file["assembly_sha256"]==sha(asm) and file["assembly_bytes"]==len(asm)
            and file["object_member"]=="foreign_amd64.o"
            and file["go_archive_sha256"]==object_proof["archive"]["sha256"]
            and file["object_sha256"]==object_proof["object"]["sha256"]
            and file["nm_stdout_sha256"]==object_proof["nm_sha256"]
            and row["id"]=="go.func/v1:"+DONOR+"#Dormant" and row["declaration_start"]==at
            and row["declaration_end"]==at+len(decl) and row["declaration_sha256"]==sha(decl),
            "different exact original assembly and object source custody")
    use=foreign["complete_actual_no_entry"]
    require(use["manifest_sha256"]==sha(manifest) and use["unentered_bodyless"]==[row]
            and use["checked_instances"]>0 and use["checked_functions"]>0 and use["checked_symbols"]>0,
            "different final actual selected no-entry graph")
    action=foreign["explicit_startup_action"];adapted=foreign["adapted_startup_bodyless"]
    spec=json.loads(manifest)["startup"]
    require(action["source"]==spec and action["native_linked"] is False and action["assembly"]==file and
            len(adapted)==1 and adapted==use["adapted_bodyless"] and adapted[0]["id"]==spec["bodyless_id"] and
            adapted[0]["declaration_sha256"]==spec["declaration_sha256"] and action["manual_symbol"]==adapted[0]["symbol"] and
            action["manual_instance"]==adapted[0]["instance"] and action["store_index"]==action["call_index"]+1 and action["global_symbol"]>0,
            "different exact original startup-only adapted source/actual Store")
    root=next(x for x in use["packages"] if x["package"]==DONOR)
    init=root["initializers"]
    at=body.index(b"7",body.index(b"var Seed"))
    require(len(init)==2 and init[0]["ordinal"]==0 and init[0]["lhs"]==["Seed"]
            and init[0]["start"]==at and init[0]["end"]==at+1 and init[0]["rhs_sha256"]==sha(b"7")
            and init[1]["ordinal"]==spec["ordinal"] and init[1]["lhs"]==[spec["variable"]] and init[1]["start"]==spec["rhs_start"] and
            init[1]["end"]==spec["rhs_end"] and init[1]["rhs_sha256"]==spec["rhs_sha256"] and
            root["init_owner_instance"]==action["initializer_instance"] and root["init_owner_symbol"]==action["initializer_symbol"] and root["explicit_inits"]==[],
            "different actual preserved original foreign-owner InitOrder")
    archive=nd.object_json(nd.raw(out/"go2rust-ordinary-archive-source.json"))
    source_rows=archive["Sources"]
    require(len(source_rows)==1 and source_rows[0]["Go"]=="@modules/"+DONOR+"@v1.0.0/foreign.go"
            and source_rows[0]["SHA256"]==sha(body),"different original archived Go source mapping")
    startup=nd.object_json(nd.raw(out/"go2rust-ordinary-archive-stock-actions.json"))
    source_order=[x["Owner"] for x in startup["Steps"] if x["Kind"]=="source"]
    require(source_order==[DONOR,MODULE+"/store",MODULE+"/cmd/probe"] and not any(x["Kind"]=="stock-action" for x in startup["Steps"]),
            "different original native lexical resource startup projection")
    resource=nd.object_json(nd.raw(out/"go2rust-manual-local-resources.json"))
    require(resource["schema"]=="go2rust-manual-local-resources/ordinary-receipt-v1"
            and resource["input_sha256"]==sha(manifest) and len(resource["operations"])==3
            and not resource["host"]["host_imports"] and not resource["stock_startup_ranges"],
            "different actual resource wrapper/startup ownership")
    expected={x["role"]:x for x in json.loads(manifest)["resources"][0]["source"]["operations"]}
    emitted={x["role"]:x for x in resource["operations"]}
    require(len(emitted)==len(resource["operations"]) and set(emitted)==set(expected),"different exact resource operation role roster")
    required=set()
    for role,spec in expected.items():
        x=emitted[role]
        require(x["owner"]=="ledger" and x["role"]==spec["role"] and x["mode"]==spec["mode"]
                and x["go_file"]==spec["go_file"] and x["go_sha256"]==spec["go_sha256"]
                and x["declaration_sha256"]==spec["declaration_sha256"] and x["body_sha256"]==spec["body_sha256"]
                and x["function_symbol"]>0 and x["instance"]>0 and not x["callbacks"],"different actual hand resource declaration/ABI")
        w,h=x["wrapper"],x["hand_snapshot"]
        require(w!=h and sha(nd.raw(out/nd.rel(w)))==x["wrapper_sha256"]
                and nd.raw(out/nd.rel(h))==raw[spec["rust_file"]],"different physical generated wrapper and authored hand")
        required.update((w,h))
    require(resource["host"]["explicit_archived_bodyless_startup"]==action,"different actual ordinary resource startup proof")
    manual=nd.object_json(nd.raw(out/"go2rust-manual-adapters.json"))
    require(manual["schema"]=="go2rust-manual-bodyless-adapters/receipt-v1" and manual["manifest_path"]=="manual/manifest.json"
            and manual["manifest_sha256"]==sha(raw["manual/manifest.json"]) and manual["manual_bodies"]==1 and len(manual["adapters"])==1,
            "different actual explicit startup hand ABI manifest")
    adapter=manual["adapters"][0]
    require(adapter["foreign_bodyless_id"]==spec["bodyless_id"] and adapter["go_file"]==spec["go_file"] and
            adapter["go_sha256"]==spec["go_sha256"] and adapter["go_signature"]=="func() bool" and adapter["argument_modes"]==[] and
            adapter["symbol"]==action["manual_symbol"] and adapter["instance"]==action["manual_instance"] and adapter["rust_sha256"]==sha(raw["manual/startup.rs"]),
            "different exact original startup-only bool ABI")
    w,src=adapter["wrapper_path"],adapter["source_path"]
    require(nd.raw(out/nd.rel(src))==raw["manual/startup.rs"] and sha(nd.raw(out/nd.rel(w)))==adapter["wrapper_sha256"],
            "different actual separate original hand and safe ABI wrapper")
    require(b"const IMPLEMENTATION: fn() -> Result0 = source::invoke;" in nd.raw(out/nd.rel(w)),
            "missing actual typed startup hand callable")
    required.update((w,src))
    mapped=nd.object_json(nd.raw(out/"go2rust-manifest.json"))
    source_map={"cmd/probe/main.go":raw["consumer/cmd/probe/main.go"],"store/ledger.go":raw["consumer/store/ledger.go"],
                "@modules/"+DONOR+"@v1.0.0/foreign.go":raw["donor/foreign.go"]}
    require(mapped["backend"]=="typed-ir" and {x["go"] for x in mapped["files"]}==set(source_map)
            and len(mapped["files"])==3,"different exact source file-for-file mapping")
    for x in mapped["files"]:
        require(x["sha256"]==sha(source_map[x["go"]]) and x["role"]=="production","different mapped source bytes")
        required.add(x["rust"]);nd.raw(out/nd.rel(x["rust"]))
    require(all(not f.is_file() or f.suffix not in (".a",".o",".s",".go") for f in out.rglob("*")),
            "foreign or Go compilation inputs copied to Rust output")
    return {"required":sorted(required),"foreign":foreign,"archive":archive,"resource":resource,"startup":startup}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","out","prior-artifact"):p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args();repo=a.repository;proof=a.out
    require(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo and repo.is_absolute(),"different pinned host/repo")
    old=load_old(repo)
    nd=old.load_helper(repo/"scripts/verify/capture-treedb-page-native-baseline.py",old.NATIVE_HELPER_SHA,"archive_resource_native")
    author=old.load_helper(repo/"scripts/verify/verify-typed-ir.py",old.AUTHOR_SHA,"archive_resource_author")
    manual=old.load_helper(repo/"scripts/verify/verify-typed-ir-manual.py",old.MANUAL_HELPER_SHA,"archive_resource_rust")
    compiler=nd.regular(a.compiler);compiler_pin=nd.record(compiler)
    prior_fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_foreign_neutral")
    fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_startup_neutral")
    distinct={"donor/foreign.go","donor/foreign_amd64.s","revisions/main.go.txt","manual/startup.rs","manual/manifest.json"}
    raw={name:nd.raw((fixture if name in distinct else prior_fixture)/nd.rel(name)) for name in FIXTURE}
    require(all([len(v),sha(v)]==FIXTURE[k] for k,v in raw.items()),"different independent frozen source/hand bytes")
    manifest=nd.raw(fixture/"resource-manifest.json.txt");require(sha(manifest)==MANIFEST_SHA,"different exact resource manifest")
    require(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof) and repo not in proof.parents,"different fresh proof directory")
    proof.mkdir(mode=0o700)
    for name in ("home","tmp","gopath","modcache","gocache","native-run-cwd"):(proof/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);goroot=nd.directory(go.parent.parent);go_pin=nd.record(go)
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),"TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"on","GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),
         "GOMODCACHE":str(proof/"modcache"),"GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
         "CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
         "GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","GOTELEMETRY":"off"}
    retained,recent=retained_initial(nd,proof,a.prior_artifact);prior=nd.object_json(retained["RESULT.json"])
    require(prior["status"]=="FAIL" and prior["native_source_cases"]==2,"different exact prior measured CLI stop")
    last=nd.object_json(recent["RESULT.json"])
    require(last["status"]=="FAIL" and set(last["failures"])=={"positive"} and last["native_source_cases"]==0,"different exact prior graph-gate stop")
    retained_refusal(nd,recent,"positive-translate","missing original retained local resource body")
    retained_refusal(nd,recent,"retained-current/positive-translate","instance graph: different actual ordinary resource source plan")
    proxy=proxy_fixture(nd,proof,raw,retained)
    cases={tag:emit_case(nd,proof,tag,raw,manifest) for tag in EXPECTED}
    prior_cases={tag:retained_case(nd,tag,src,source,raw,retained,prior) for tag,(src,source) in cases.items()}
    first=cases["positive"][0]
    require(nd.command(proof,"go-version",[go,"version"],first,env)[0]==b"go version go1.26.3 linux/amd64\n","different actual pinned Go SDK")
    nd.command(proof,"go-telemetry-off",[go,"telemetry","off"],first,env)
    profile=nd.effective(proof,"go-env-before",go,first,env)
    require(profile==nd.object_json(retained["go-env-before.stdout"]),"different exact retained Go source profile")
    local=dict(env,GOPROXY=proxy.as_uri())
    nd.command(proof,"restore-donor-module-cache",[go,"mod","download","all"],first,local)
    for tag,(src,source) in cases.items():
        require(nd.census(src)==old.source_map(source),"different exact staged original source/hand")
    owner=Path(env["GOMODCACHE"])/"example.test/foreign@v1.0.0"
    for name in ("foreign.go","foreign_amd64.s","go.mod"):
        require(nd.raw(owner/name)==raw["donor/"+name],"different exact restored selected donor source")
    results={};failures={};oracle=None;receipt=None
    for tag,(src,source) in cases.items():
        try:
            output,obj,native_pin=prior_cases[tag]
            results[tag]={"retained_native":native_pin,"retained_source_object":obj,"native_replayed":False}
            out=proof/("generated-"+tag)
            args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--manual-local-resources",src/MANIFEST,"--manual-adapters",src/"manual/manifest.json","--out",out]
            if tag=="reached":
                results[tag]["refusal"]=retained_refusal(nd,recent,tag+"-translate","explicit archived resource startup bodyless call is used outside its original root")
                results[tag]["current_translation"]=False
            else:
                nd.command(proof,tag+"-translate",args,src,env,timeout=600)
                selected=manual.generated_snapshot(out);nd.emit_json(proof/"generated-positive-snapshot.json",selected)
                receipt=actual_receipts(nd,out,raw,manifest,obj)
                results[tag]["actual_emission"]=receipt;oracle=output
            require(nd.census(src)==old.source_map(source),"different actual final source custody")
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures[tag]=str(exc)
            for label in ("translate","native-build","nm"):
                stop=proof/(tag+"-"+label+".stderr")
                if stop.is_file():print("ACTUAL_ARCHIVE_RESOURCE_STOP",json.dumps({"case":tag,"phase":label,"sha256":sha(stop.read_bytes()),"detail":stop.read_bytes()[:1400].decode("utf-8","replace")}))
    # Current previous attempt already qualified all negative source
    # guards before the newly changed instance graph gate.
    for tag,mutator in (
        ("stale-root",lambda v:v["startup"].__setitem__("rhs_sha256","0"*64)),
        ("wrong-order",lambda v:v["startup"].__setitem__("ordinal",0)),
    ):
        value=json.loads(manifest);mutator(value)
        require(json.loads(recent[tag+"-manifest.json"])==value,"different retained exact negative manifest:"+tag)
        results[tag]={"retained_refusal":retained_refusal(nd,recent,tag,"unproved exact archived resource startup-only source call"),
                      "current_translation":False}
    # Exact prior old-v2 refusal remains unchanged: only positively
    # parsed explicit v3 may cross the CLI option pairing guard.
    old_status=nd.object_json(retained["old-profile.status.json"]);old_reject=nd.object_json(retained["old-profile.stderr"])
    old_manifest=json.loads(manifest);old_manifest["schema"]="go2rust-manual-local-resources/v2";old_manifest.pop("startup")
    require(old_status["exit"]==2 and old_status["stderr_sha256"]==sha(retained["old-profile.stderr"])
            and retained["old-profile.stdout"]==b"" and json.loads(retained["old-profile-manifest.json"])==old_manifest
            and "explicit nonempty --manual-local-resources requires fresh ordinary typed-ir" in old_reject["detail"],
            "different exact retained old-v2 CLI refusal")
    results["old-profile"]={"retained_refusal":old_reject,"current_translation":False}
    if receipt is not None and oracle is not None:
        try:
            require(nd.effective(proof,"go-env-after",go,first,env)==profile,"different actual source Go profile after translation")
            hidden=proof/"detached-inputs";hidden.mkdir()
            for src,_ in cases.values():src.rename(hidden/src.name)
            for name in ("gocache","modcache","proxy"):(proof/name).rename(hidden/name)
            out=proof/"generated-positive"
            require(not first.exists() and not (proof/"modcache").exists(),"original Go source/cache still at translation path")
            selected=manual.generated_snapshot(out)
            results["positive"]["rust"]=old.qualify_rust(nd,author,manual,proof,"positive",out,selected,receipt,oracle,old.tool_environment(nd,proof))
            require(all(nd.census(hidden/src.name)==old.source_map(source) for src,source in cases.values())
                    and nd.record(compiler)==compiler_pin and nd.record(go)==go_pin and manual.generated_snapshot(out)==selected,
                    "changed final original/Go/hand/generated custody")
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:failures["rust"]=str(exc)
    result={"schema":"rg-explicit-archive-resource-startup-only-bodyless-proof/v1","status":"PASS" if not failures and
            "rust" in results.get("positive",{}) and "refusal" in results.get("reached",{}) and all(k in results for k in ("stale-root","wrong-order","old-profile")) else "FAIL",
            "cases":results,"failures":failures,"compiler":compiler_pin,"native_source_cases":0,"native_oracles_reused":2,"previous_native_replay":False,"retained_prior_artifact_sha256":CURRENT_SHA,"current_translation_cases":["positive"],
            "foreign_native_linked_in_rust":False,"ordinary_resource_manual_code":True,"actual_original_treedb_reader":False}
    nd.emit_json(proof/"RESULT.json",result)
    print("ACTUAL_ARCHIVE_RESOURCE_RESULT",json.dumps({"status":result["status"],"failures":failures},sort_keys=True))
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
