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
FIXTURE={"consumer/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"consumer/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"consumer/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"revisions/main.go.txt":[265,"9b6655ef6d0ed1abd7d806d6b0dc95df11f41fc2085494e49a4b630ffd54294d"],"donor/go.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"donor/foreign.go":[109,"87a50be339926ed6fbfd61eb3b9e382d225f0803322cbd3c328bec5b0d316b5b"],"donor/foreign_amd64.s":[239,"71dee200115c642fa0741a6d17b6d977d726995fae9f640f47b500bdc55c5eb5"],"hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"]}
MANIFEST="resource-manifest.json"
DONOR="example.test/foreign"
MODULE="neutral.example/archiveresource"
SCHEMA="go2rust-manual-local-resources/v2"
ENTRY="./cmd/probe"
EXPECTED={"positive":b"seed 5 7 12\nresource true\n","reached":b"seed 5 7 12\nresource true\ndormant true\n"}
MANIFEST_SHA="a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"
PRIOR_SHA="ffc9b7bfedee3a8bc6c2aab24e84a1fb898d8d19855408eaf4d4086a997ba286"
PRIOR_BYTES=26449377
PRIOR_MEMBERS=101
PRIOR_PINS={"archive-resource-compiler":[44757990,"b3f896de9427bf3e91d28105878e1d49e549f4f0959fbb0864324289ed35fc36"],"archive-resource-proof/RESULT.json":[5406,"e05b11be7858375e6c5258e0b311c1e70613a4967d25e30eeb6e711dd7794aeb"],"archive-resource-proof/donor-proxy-pins.json":[445,"ae1adf75f9128ed043a1a2e61d02045d3185a4cdc0da45617b276e96a0f86fa2"],"archive-resource-proof/go-env-before.request.json":[1599,"a3a45086b689c5e98e8dde4b802b4dc2e8f3272e0a022634e43c0b024dafea37"],"archive-resource-proof/go-env-before.status.json":[190,"2375219bc7fcc998dac6d6f895bfbffceeef7bad9634e74623b9f1d3a6a67249"],"archive-resource-proof/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-env-before.stdout":[701,"3d7aa0416de54fdb0580f3e368bda3b0b17d7f59973ff1a1bfedb138748cfc2d"],"archive-resource-proof/go-telemetry-off.request.json":[1183,"08debf2f69140e475abb80c5cd87933d06c536a5081fcdf25b15438c9cb3b421"],"archive-resource-proof/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-version.request.json":[1170,"d0609e9c87540b4c87e13d7af113217fe13085787910654052c96c1f23834d29"],"archive-resource-proof/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-proof/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-proof/native-positive":[1825430,"a7a700556868e7451bfdf23840d7c4202cbb11ec795bd4098ff4678b067528c5"],"archive-resource-proof/native-reached":[1825659,"f9bf278d81416a2a3a6e3a990722760bf33a2b6326adf7f6a57544efd102a706"],"archive-resource-proof/old-profile-manifest.json":[2478,"73eb708da319eb144482a94b4b640c26de0338791c4bd56aa65a780f26ce74dd"],"archive-resource-proof/old-profile.request.json":[1604,"1b826f90a12be7013afd3ad7f5ff0812fdc30df70949b432ec77c3cf10626058"],"archive-resource-proof/old-profile.status.json":[190,"7ba9a7d6fba9474a3eba2ad8ce635074efa786959cafaf2c69c9b63e6ada3fcc"],"archive-resource-proof/old-profile.stderr":[131,"0a0ab40617f687f5c41329eb358adcdc3f753ca7505b04459c83a44ad7666a1a"],"archive-resource-proof/old-profile.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-download.request.json":[1249,"cf1fbc147fa93c37c0ed716f432a0df2f378222c8aa2d7ca8356b7ea12485bf1"],"archive-resource-proof/positive-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/positive-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-foreign-export.a":[6170,"ea6db8f5f1163b76f1983e4c688d7d2091764726cd3e1a5617dc76c3cf47d13b"],"archive-resource-proof/positive-foreign_amd64.o":[1248,"36493b2dc98e784a1826520835c76dbf81a093e9109e5c92235c3c236e168685"],"archive-resource-proof/positive-go-list.request.json":[1265,"1811b06b283e72cefdbcc7af5980fd772d1eac2fec9af839cdaad2e947f46a33"],"archive-resource-proof/positive-go-list.status.json":[190,"6ba4adec9d3f5dd73b4ef97c164289fdab0c2e92f0063344ac1fc18cc1f71009"],"archive-resource-proof/positive-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-go-list.stdout":[60492,"649ea1440bc47b0b0f53463a873aabe8425b258590333ae347b1c0a1f2970fcf"],"archive-resource-proof/positive-native-build.request.json":[1288,"054ce6433589f9cdc4cf76227b2e89c5fccd4460103eaf5799685edd32d29f20"],"archive-resource-proof/positive-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/positive-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-native-run.status.json":[190,"5b0e24aa067be0781f6581ab2a31fc4759ac7bf26e2ccc08db5bcd68b7895215"],"archive-resource-proof/positive-native-run.request.json":[1175,"c51d2aa925a0c4b4565b76fc2e24de45f8a0cbc23b8cfa193cee4417ae3d5979"],"archive-resource-proof/positive-native-run.stderr":[26,"c4163ce53ab4fe44eae96f2e2452fa919939ecbe2e6d3ac9913af64190962e27"],"archive-resource-proof/positive-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-nm.request.json":[1281,"521a2c6816fa171b8795d708c36306ebf87389b0770022ff54965b1140ee9728"],"archive-resource-proof/positive-nm.status.json":[190,"d7bc66ac67fea1630edaeb279883394bf7fa46373052ca104af2782bcb52d26c"],"archive-resource-proof/positive-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-nm.stdout":[303,"77232b5af11839fca5300a9048bc9f06453c590692ae7ee13ae9df3a1e8fcf6b"],"archive-resource-proof/positive-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-proof/positive-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/positive-pack-list.request.json":[1268,"d43beada68fb891239d0bf736c3c094a049ac5597c54aea0994c82ee9c25a5b9"],"archive-resource-proof/positive-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-proof/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-proof/positive-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/positive-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/positive-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/positive-translate.request.json":[1606,"71715875babc05bf7e61dca3c4ad7179a43f7708956e9bddcb221f1ceb37335a"],"archive-resource-proof/positive-translate.status.json":[190,"208926f892afc7c36bce68d7ca795fa7ed224e4efd851545b15720547691aa03"],"archive-resource-proof/positive-translate.stderr":[177,"bf77c7f2ad115e025cb7badfea5fb109ac9e6da32dc8acff44353f272d5be9fc"],"archive-resource-proof/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.zip":[785,"0ad9db757a184cdb5dfabe6a744a62cb63afc2df2542ad174fa67c99691f612a"],"archive-resource-proof/reached-download.request.json":[1248,"b4d17f0b25f9aa69f7b2da6a122c178aaf249fd63299e32e8c419bae457e7c8b"],"archive-resource-proof/reached-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/reached-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-foreign-export.a":[6170,"ea6db8f5f1163b76f1983e4c688d7d2091764726cd3e1a5617dc76c3cf47d13b"],"archive-resource-proof/reached-foreign_amd64.o":[1248,"36493b2dc98e784a1826520835c76dbf81a093e9109e5c92235c3c236e168685"],"archive-resource-proof/reached-go-list.request.json":[1264,"546bd7b81b4a9e4dfdc3e11d61ce867ff3cccb566ab2f9502bee3bf21cebdbd7"],"archive-resource-proof/reached-go-list.status.json":[190,"90215844321922f313585b1d66de2fc0dfdb21e14e29d2c44acbdd63be4688ae"],"archive-resource-proof/reached-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-go-list.stdout":[58672,"0505d543360ed2bea1f2399d8be85f9a0bf07a0a3c04ad84902c2e65d9852b87"],"archive-resource-proof/reached-native-build.request.json":[1286,"0b93aeeaeb539bd5466efc118d7c719389e4b24c7d8dda11ca90eff9ab815eb9"],"archive-resource-proof/reached-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/reached-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-native-run.request.json":[1174,"2640d9bc8f65190653bb7565624d99ca67c3bbe307e933494d974c445afdcd7b"],"archive-resource-proof/reached-native-run.status.json":[190,"5a80dfa60ae0e80a63a69436b7862ea504e3ef82dd9deac72aa817dbb5e132a6"],"archive-resource-proof/reached-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-native-run.stderr":[39,"e407a3f229761e22a75c615fb9c6b95bc8fa7f05a114444cebfbf37e67b90c28"],"archive-resource-proof/reached-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-nm.request.json":[1279,"15423e538268d4aa1f1828ed41d314e8b376df925eae40c7a267d60f0036ae07"],"archive-resource-proof/reached-nm.status.json":[190,"d7bc66ac67fea1630edaeb279883394bf7fa46373052ca104af2782bcb52d26c"],"archive-resource-proof/reached-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-nm.stdout":[303,"77232b5af11839fca5300a9048bc9f06453c590692ae7ee13ae9df3a1e8fcf6b"],"archive-resource-proof/reached-pack-list.request.json":[1266,"e995b758a00955dd66f7d0c7666dfb052ea10cc3e530faacd254112fbde486f8"],"archive-resource-proof/reached-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-proof/reached-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/reached-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-proof/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/reached-source/cmd/probe/main.go":[265,"9b6655ef6d0ed1abd7d806d6b0dc95df11f41fc2085494e49a4b630ffd54294d"],"archive-resource-proof/reached-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/reached-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/reached-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/reached-translate.request.json":[1602,"d092618abe155e5c47fd09ad388be8ad60b752e2092737030d9f41c49f764cf5"],"archive-resource-proof/reached-translate.status.json":[190,"208926f892afc7c36bce68d7ca795fa7ed224e4efd851545b15720547691aa03"],"archive-resource-proof/reached-translate.stderr":[177,"bf77c7f2ad115e025cb7badfea5fb109ac9e6da32dc8acff44353f272d5be9fc"],"archive-resource-proof/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"]}
PRIOR_PREFIX="archive-resource-proof/"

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
    source.update({k:v for k,v in raw.items() if k.startswith("hand/")})
    if case=="reached":source["cmd/probe/main.go"]=raw["revisions/main.go.txt"]
    source[MANIFEST]=manifest
    for name,data in source.items():
        target=root/nd.rel(name);target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(data)
    return root,source

CURRENT_PINS={"archive-resource-compiler":[44777546,"7799619032d649c4041875baf3d99891be19ed9d6486c937c39d70b27eff7c7e"],"archive-resource-proof/donor-proxy-pins.json":[475,"9c9f7abdf5a01344baa5d19ff041d9dffbd5ff051c4ee51deabed0dc5467a38e"],"archive-resource-proof/RESULT.json":[5805,"f033616835c6180bf62720185fef8068016e039670f545f4bafa5dcfa17ac208"],"archive-resource-proof/go-env-before.request.json":[1599,"a3a45086b689c5e98e8dde4b802b4dc2e8f3272e0a022634e43c0b024dafea37"],"archive-resource-proof/go-env-before.status.json":[190,"2375219bc7fcc998dac6d6f895bfbffceeef7bad9634e74623b9f1d3a6a67249"],"archive-resource-proof/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-env-before.stdout":[701,"3d7aa0416de54fdb0580f3e368bda3b0b17d7f59973ff1a1bfedb138748cfc2d"],"archive-resource-proof/go-telemetry-off.request.json":[1183,"08debf2f69140e475abb80c5cd87933d06c536a5081fcdf25b15438c9cb3b421"],"archive-resource-proof/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-version.request.json":[1170,"d0609e9c87540b4c87e13d7af113217fe13085787910654052c96c1f23834d29"],"archive-resource-proof/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-proof/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-proof/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-proof/positive-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/positive-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/positive-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/positive-translate.request.json":[1606,"71715875babc05bf7e61dca3c4ad7179a43f7708956e9bddcb221f1ceb37335a"],"archive-resource-proof/positive-translate.status.json":[190,"ce2e50a6f98aebd6802683248aaf822c79afebcf0eeda943caddaefca9445de3"],"archive-resource-proof/positive-translate.stderr":[138,"96e78093dbfb6481b86dfc16c9b063bdf7a1ec26c9ae1376bbcc420bf0475253"],"archive-resource-proof/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-proof/reached-source/cmd/probe/main.go":[265,"9b6655ef6d0ed1abd7d806d6b0dc95df11f41fc2085494e49a4b630ffd54294d"],"archive-resource-proof/proxy/example.test/foreign/@v/v1.0.0.zip":[785,"0ad9db757a184cdb5dfabe6a744a62cb63afc2df2542ad174fa67c99691f612a"],"archive-resource-proof/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/reached-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/reached-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/reached-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/reached-translate.request.json":[1602,"d092618abe155e5c47fd09ad388be8ad60b752e2092737030d9f41c49f764cf5"],"archive-resource-proof/reached-translate.status.json":[190,"cd946cd71e0534a01b9e56b8e6d6d5d2e63c560b59da82b67cb4ec4ef025fb12"],"archive-resource-proof/reached-translate.stderr":[175,"94062eace413b14dc45aa24a722b0e3d344c507ee9295c30bdea53c65705ac63"],"archive-resource-proof/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/restore-donor-module-cache.request.json":[1249,"cf1fbc147fa93c37c0ed716f432a0df2f378222c8aa2d7ca8356b7ea12485bf1"],"archive-resource-proof/restore-donor-module-cache.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/restore-donor-module-cache.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/restore-donor-module-cache.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/RESULT.json":[5406,"e05b11be7858375e6c5258e0b311c1e70613a4967d25e30eeb6e711dd7794aeb"],"archive-resource-proof/retained-prior/donor-proxy-pins.json":[445,"ae1adf75f9128ed043a1a2e61d02045d3185a4cdc0da45617b276e96a0f86fa2"],"archive-resource-proof/retained-prior/go-env-before.request.json":[1599,"a3a45086b689c5e98e8dde4b802b4dc2e8f3272e0a022634e43c0b024dafea37"],"archive-resource-proof/retained-prior/go-env-before.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/go-env-before.stdout":[701,"3d7aa0416de54fdb0580f3e368bda3b0b17d7f59973ff1a1bfedb138748cfc2d"],"archive-resource-proof/retained-prior/go-env-before.status.json":[190,"2375219bc7fcc998dac6d6f895bfbffceeef7bad9634e74623b9f1d3a6a67249"],"archive-resource-proof/retained-prior/go-telemetry-off.request.json":[1183,"08debf2f69140e475abb80c5cd87933d06c536a5081fcdf25b15438c9cb3b421"],"archive-resource-proof/retained-prior/go-telemetry-off.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/retained-prior/go-telemetry-off.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/go-telemetry-off.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/go-version.request.json":[1170,"d0609e9c87540b4c87e13d7af113217fe13085787910654052c96c1f23834d29"],"archive-resource-proof/retained-prior/go-version.status.json":[190,"f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"],"archive-resource-proof/retained-prior/go-version.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/go-version.stdout":[32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"],"archive-resource-proof/retained-prior/old-profile-manifest.json":[2478,"73eb708da319eb144482a94b4b640c26de0338791c4bd56aa65a780f26ce74dd"],"archive-resource-proof/retained-prior/old-profile.request.json":[1604,"1b826f90a12be7013afd3ad7f5ff0812fdc30df70949b432ec77c3cf10626058"],"archive-resource-proof/retained-prior/old-profile.status.json":[190,"7ba9a7d6fba9474a3eba2ad8ce635074efa786959cafaf2c69c9b63e6ada3fcc"],"archive-resource-proof/retained-prior/old-profile.stderr":[131,"0a0ab40617f687f5c41329eb358adcdc3f753ca7505b04459c83a44ad7666a1a"],"archive-resource-proof/retained-prior/old-profile.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-download.request.json":[1249,"cf1fbc147fa93c37c0ed716f432a0df2f378222c8aa2d7ca8356b7ea12485bf1"],"archive-resource-proof/retained-prior/positive-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/retained-prior/positive-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-foreign-export.a":[6170,"ea6db8f5f1163b76f1983e4c688d7d2091764726cd3e1a5617dc76c3cf47d13b"],"archive-resource-proof/retained-prior/positive-foreign_amd64.o":[1248,"36493b2dc98e784a1826520835c76dbf81a093e9109e5c92235c3c236e168685"],"archive-resource-proof/retained-prior/positive-go-list.request.json":[1265,"1811b06b283e72cefdbcc7af5980fd772d1eac2fec9af839cdaad2e947f46a33"],"archive-resource-proof/retained-prior/positive-go-list.status.json":[190,"6ba4adec9d3f5dd73b4ef97c164289fdab0c2e92f0063344ac1fc18cc1f71009"],"archive-resource-proof/retained-prior/positive-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-go-list.stdout":[60492,"649ea1440bc47b0b0f53463a873aabe8425b258590333ae347b1c0a1f2970fcf"],"archive-resource-proof/retained-prior/positive-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-native-build.request.json":[1288,"054ce6433589f9cdc4cf76227b2e89c5fccd4460103eaf5799685edd32d29f20"],"archive-resource-proof/retained-prior/positive-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/retained-prior/positive-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-native-run.request.json":[1175,"c51d2aa925a0c4b4565b76fc2e24de45f8a0cbc23b8cfa193cee4417ae3d5979"],"archive-resource-proof/retained-prior/positive-native-run.status.json":[190,"5b0e24aa067be0781f6581ab2a31fc4759ac7bf26e2ccc08db5bcd68b7895215"],"archive-resource-proof/retained-prior/positive-native-run.stderr":[26,"c4163ce53ab4fe44eae96f2e2452fa919939ecbe2e6d3ac9913af64190962e27"],"archive-resource-proof/retained-prior/positive-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-nm.request.json":[1281,"521a2c6816fa171b8795d708c36306ebf87389b0770022ff54965b1140ee9728"],"archive-resource-proof/retained-prior/positive-nm.status.json":[190,"d7bc66ac67fea1630edaeb279883394bf7fa46373052ca104af2782bcb52d26c"],"archive-resource-proof/retained-prior/positive-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-nm.stdout":[303,"77232b5af11839fca5300a9048bc9f06453c590692ae7ee13ae9df3a1e8fcf6b"],"archive-resource-proof/retained-prior/positive-pack-list.request.json":[1268,"d43beada68fb891239d0bf736c3c094a049ac5597c54aea0994c82ee9c25a5b9"],"archive-resource-proof/retained-prior/positive-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/positive-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-proof/retained-prior/positive-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-proof/retained-prior/positive-source/cmd/probe/main.go":[226,"6d742934949e5cfa4ec8fae4fe07f5bdfe58cdb57b2d2eec971c7029af3f27fd"],"archive-resource-proof/retained-prior/positive-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/retained-prior/positive-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/retained-prior/positive-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/retained-prior/positive-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/retained-prior/positive-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/retained-prior/positive-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/retained-prior/positive-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/retained-prior/positive-translate.request.json":[1606,"71715875babc05bf7e61dca3c4ad7179a43f7708956e9bddcb221f1ceb37335a"],"archive-resource-proof/retained-prior/positive-translate.status.json":[190,"208926f892afc7c36bce68d7ca795fa7ed224e4efd851545b15720547691aa03"],"archive-resource-proof/retained-prior/positive-translate.stderr":[177,"bf77c7f2ad115e025cb7badfea5fb109ac9e6da32dc8acff44353f272d5be9fc"],"archive-resource-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.info":[51,"e683f7f8ff98467fa746c6669ff58e4b28a406e78f0a4a24853f34ed63d0eb0b"],"archive-resource-proof/retained-prior/positive-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.mod":[39,"fab386d56c6a86e17d1e39d5076cd7f4aa035b792354a0390393d63899980f16"],"archive-resource-proof/retained-prior/proxy/example.test/foreign/@v/v1.0.0.zip":[785,"0ad9db757a184cdb5dfabe6a744a62cb63afc2df2542ad174fa67c99691f612a"],"archive-resource-proof/retained-prior/reached-download.request.json":[1248,"b4d17f0b25f9aa69f7b2da6a122c178aaf249fd63299e32e8c419bae457e7c8b"],"archive-resource-proof/retained-prior/reached-download.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/retained-prior/reached-download.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-download.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-foreign-export.a":[6170,"ea6db8f5f1163b76f1983e4c688d7d2091764726cd3e1a5617dc76c3cf47d13b"],"archive-resource-proof/retained-prior/reached-foreign_amd64.o":[1248,"36493b2dc98e784a1826520835c76dbf81a093e9109e5c92235c3c236e168685"],"archive-resource-proof/retained-prior/reached-go-list.request.json":[1264,"546bd7b81b4a9e4dfdc3e11d61ce867ff3cccb566ab2f9502bee3bf21cebdbd7"],"archive-resource-proof/retained-prior/reached-go-list.status.json":[190,"90215844321922f313585b1d66de2fc0dfdb21e14e29d2c44acbdd63be4688ae"],"archive-resource-proof/retained-prior/reached-go-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-go-list.stdout":[58672,"0505d543360ed2bea1f2399d8be85f9a0bf07a0a3c04ad84902c2e65d9852b87"],"archive-resource-proof/retained-prior/reached-native-build.request.json":[1286,"0b93aeeaeb539bd5466efc118d7c719389e4b24c7d8dda11ca90eff9ab815eb9"],"archive-resource-proof/retained-prior/reached-native-build.status.json":[190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"],"archive-resource-proof/retained-prior/reached-native-build.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-native-build.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-native-run.request.json":[1174,"2640d9bc8f65190653bb7565624d99ca67c3bbe307e933494d974c445afdcd7b"],"archive-resource-proof/retained-prior/reached-native-run.status.json":[190,"5a80dfa60ae0e80a63a69436b7862ea504e3ef82dd9deac72aa817dbb5e132a6"],"archive-resource-proof/retained-prior/reached-native-run.stderr":[39,"e407a3f229761e22a75c615fb9c6b95bc8fa7f05a114444cebfbf37e67b90c28"],"archive-resource-proof/retained-prior/reached-native-run.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-nm.request.json":[1279,"15423e538268d4aa1f1828ed41d314e8b376df925eae40c7a267d60f0036ae07"],"archive-resource-proof/retained-prior/reached-nm.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-nm.status.json":[190,"d7bc66ac67fea1630edaeb279883394bf7fa46373052ca104af2782bcb52d26c"],"archive-resource-proof/retained-prior/reached-nm.stdout":[303,"77232b5af11839fca5300a9048bc9f06453c590692ae7ee13ae9df3a1e8fcf6b"],"archive-resource-proof/retained-prior/reached-pack-list.request.json":[1266,"e995b758a00955dd66f7d0c7666dfb052ea10cc3e530faacd254112fbde486f8"],"archive-resource-proof/retained-prior/reached-pack-list.status.json":[190,"ba60a10a5e5a305d3badf4ac4f102afd2d4fac86f4af78d4341d12bef960712c"],"archive-resource-proof/retained-prior/reached-pack-list.stderr":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior/reached-pack-list.stdout":[33,"1fdf0005c7408d9a67ae730d64d3b3e0b9464e776c5f6f47a602078ede230420"],"archive-resource-proof/retained-prior/reached-source/cmd/probe/main.go":[265,"9b6655ef6d0ed1abd7d806d6b0dc95df11f41fc2085494e49a4b630ffd54294d"],"archive-resource-proof/retained-prior/reached-source/go.mod":[87,"298de3fab085d01116d6d84f9cfb8abc9f3c275ef0d5d5c41834051a85af9180"],"archive-resource-proof/retained-prior/reached-source/go.sum":[159,"a39d98bcf23960d097c1be9fd14aed3decee60a16130a904e79f0d8c9aa05103"],"archive-resource-proof/retained-prior/reached-source/hand/ledger-accepts.rs":[252,"262f72b204f6aa33e247d438bb0c514775b02a9973771ea9c76764e250e0b17e"],"archive-resource-proof/retained-prior/reached-source/hand/ledger-construct.rs":[229,"9e73d9e566218ef16e77153ef5af16d05175b890414047145add43252b62bad4"],"archive-resource-proof/retained-prior/reached-source/hand/ledger-retire.rs":[159,"4ee22e5acee8545dbbe9d08a871f74a8812bbdd6f9f28845fb286620dc1bfb45"],"archive-resource-proof/retained-prior/reached-source/resource-manifest.json":[2478,"a084dafecf148912efab99947cdbfb4f2cc1782af489b7303b63d205d24a784a"],"archive-resource-proof/retained-prior/reached-source/store/ledger.go":[396,"d1635aec287364a736c86e664467b529697db817aaa175d6aa0d62b4f41599d7"],"archive-resource-proof/retained-prior/reached-translate.request.json":[1602,"d092618abe155e5c47fd09ad388be8ad60b752e2092737030d9f41c49f764cf5"],"archive-resource-proof/retained-prior/reached-translate.status.json":[190,"208926f892afc7c36bce68d7ca795fa7ed224e4efd851545b15720547691aa03"],"archive-resource-proof/retained-prior/reached-translate.stderr":[177,"bf77c7f2ad115e025cb7badfea5fb109ac9e6da32dc8acff44353f272d5be9fc"],"archive-resource-proof/retained-prior/reached-translate.stdout":[0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"],"archive-resource-proof/retained-prior-pins.json":[15386,"cfe5d8b96f4fe4ad70b81b56bf7f1e7384654755ccf5ceb3197466de2225404a"]}
CURRENT_SHA="0c6f5ab88296c5a745176983e811092d10cfff1e4c30a61d1bb8cead720504b4"
CURRENT_BYTES=24267180
CURRENT_MEMBERS=145

def retained_initial(nd,proof,path):
    require(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode)
            and path.stat().st_size==CURRENT_BYTES and sha(path.read_bytes())==CURRENT_SHA,"different exact corrected #1015 raw artifact")
    old=proof/"retained-prior";old.mkdir()
    retained={};recent={};prefix=PRIOR_PREFIX+"retained-prior/"
    with zipfile.ZipFile(path) as z:
        names=z.namelist()
        require(len(names)==CURRENT_MEMBERS and len(set(names))==CURRENT_MEMBERS and set(names)==set(CURRENT_PINS),"different corrected raw member roster")
        for name in sorted(names):
            info=z.getinfo(name);length,digest=CURRENT_PINS[name]
            require(info.file_size==length,"different corrected raw member size: "+name)
            body=z.read(name);require(len(body)==length and sha(body)==digest,"different corrected raw member SHA: "+name)
            if name.startswith(prefix):
                logical=name.removeprefix(prefix)
                require(PRIOR_PINS[PRIOR_PREFIX+logical]==[length,digest],"different retained initial raw member")
                dest=old/nd.rel(logical);dest.parent.mkdir(parents=True,exist_ok=True);nd.emit(dest,body)
                retained[logical]=body
            elif name.startswith(PRIOR_PREFIX) and name.removeprefix(PRIOR_PREFIX) in ("RESULT.json","reached-translate.status.json","reached-translate.stderr","reached-translate.stdout","reached-translate.request.json","positive-translate.status.json","positive-translate.stderr","positive-translate.stdout","retained-prior-pins.json"):
                logical=name.removeprefix(PRIOR_PREFIX)
                dest=proof/"retained-current"/nd.rel(logical);dest.parent.mkdir(parents=True,exist_ok=True);nd.emit(dest,body)
                recent[logical]=body
    expected=set(PRIOR_PINS)-{"archive-resource-compiler",PRIOR_PREFIX+"native-positive",PRIOR_PREFIX+"native-reached"}
    require({PRIOR_PREFIX+k for k in retained}==expected,"different retained initial materialized roster")
    prior=nd.object_json(recent["retained-prior-pins.json"])
    require(prior["sha256"]==PRIOR_SHA and prior["all_member_pins"]==PRIOR_PINS and not prior["old_native_binaries_materialized"],"different prior independent raw custody")
    nd.emit_json(proof/"retained-prior-pins.json",{"artifact":17859433416,"bytes":CURRENT_BYTES,"sha256":CURRENT_SHA,"members":CURRENT_MEMBERS,
        "all_member_pins":CURRENT_PINS,"old_native_binaries_materialized":False,"initial_artifact_sha256":PRIOR_SHA})
    return retained,recent

def proxy_fixture(nd,proof,raw,retained):
    proxy=proof/"proxy";where=proxy/"example.test/foreign/@v";where.mkdir(parents=True)
    for name in ("v1.0.0.mod","v1.0.0.info","v1.0.0.zip"):
        data=retained["proxy/example.test/foreign/@v/"+name];(where/name).write_bytes(data)
    require(nd.raw(where/"v1.0.0.mod")==raw["donor/go.mod"],"different retained original module metadata")
    with zipfile.ZipFile(where/"v1.0.0.zip") as z:
        names=z.namelist();expected={DONOR+"@v1.0.0/"+k.removeprefix("donor/"):v for k,v in raw.items() if k.startswith("donor/")}
        require(len(names)==len(expected) and set(names)==set(expected),"different exact retained donor proxy ZIP source roster")
        for name,value in expected.items():require(z.read(name)==value,"different retained exact donor source bytes")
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
    source["go.sum"]=retained[tag+"-source/go.sum"]
    (src/"go.sum").write_bytes(source["go.sum"])
    for file,data in source.items():require(retained[tag+"-source/"+file]==data,"different exact retained native source/manifest/hand:"+file)
    for phase in ("download","go-list","pack-list","nm","native-build","native-run"):
        label=tag+"-"+phase
        status=nd.object_json(retained[label+".status.json"])
        require(status["exit"]==0 and status["stdout_sha256"]==sha(retained[label+".stdout"])
                and status["stderr_sha256"]==sha(retained[label+".stderr"]),"different retained actual process:"+label)
    rows=selected_rows(retained[tag+"-go-list.stdout"])
    row=rows[DONOR]
    require({k for k,v in rows.items() if not v.get("Standard",False)}=={DONOR,MODULE+"/store",MODULE+"/cmd/probe"}
            and row["GoFiles"]==["foreign.go"] and nd.names(Path(row["Dir"]),row["CompiledGoFiles"],absolute=True)==["foreign.go"]
            and row["SFiles"]==["foreign_amd64.s"] and row["Module"]["Path"]==DONOR and row["Module"]["Version"]=="v1.0.0"
            and row["Module"]["GoVersion"]=="1.26.3" and not row["Module"].get("Replace"),"different retained actual selected source graph")
    obj=prior["cases"][tag]["source_object"]
    archive=retained[tag+"-foreign-export.a"];body=retained[tag+"-foreign_amd64.o"];nm=retained[tag+"-nm.stdout"]
    require(obj["archive"]["sha256"]==sha(archive) and obj["object"]["sha256"]==sha(body) and obj["nm_sha256"]==sha(nm)
            and obj["row"]==row and retained[tag+"-pack-list.stdout"].decode().splitlines()==["__.PKGDEF","_go_.o","foreign_amd64.o"],
            "different retained actual selected archive/object evidence")
    require(b"example.test/foreign.Dormant" in nm and b"valueTable<1>" in nm and nm.count(b"         U \n")==2,
            "different exact observed native object symbol surface") 
    native=(retained[tag+"-native-run.stdout"],retained[tag+"-native-run.stderr"])
    require(native==(b"",EXPECTED[tag]) and prior["cases"][tag]["native"]["sha256"]==PRIOR_PINS[PRIOR_PREFIX+"native-"+tag][1],
            "different exact retained actual Go native oracle")
    tr=tag+"-translate";status=nd.object_json(retained[tr+".status.json"])
    require(status["exit"]==2 and status["stderr_sha256"]==sha(retained[tr+".stderr"]) and retained[tr+".stdout"]==b""
            and "selected source is not a canonical physical file" in nd.object_json(retained[tr+".stderr"])["detail"],
            "different retained actual tool-path refusal")
    return native,obj,prior["cases"][tag]["native"]

def reject(nd,proof,tag,argv,src,env,out,detail):
    argv=[str(x) for x in argv];nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(src),"environment":env})
    r=subprocess.run(argv,cwd=src,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=600,check=False)
    nd.emit(proof/(tag+".stdout"),r.stdout);nd.emit(proof/(tag+".stderr"),r.stderr)
    nd.emit_json(proof/(tag+".status.json"),{"exit":r.returncode,"stdout_sha256":sha(r.stdout),"stderr_sha256":sha(r.stderr)})
    require(r.returncode==2 and r.stdout==b"" and not os.path.lexists(out),"different actual atomic archived resource refusal")
    actual=nd.object_json(r.stderr);require(detail in actual["detail"],"different observed archived resource refusal: "+str(actual))
    return actual

def actual_receipts(nd,out,raw,manifest,object_proof):
    foreign=nd.object_json(nd.raw(out/"go2rust-archive-resource-foreign-custody.json"))
    require(foreign["schema"]=="go2rust-archived-resource-foreign-custody/v1"
            and foreign["native_linked"] is False and foreign["provider_authority"] is False
            and all(len(foreign[k])==64 for k in ("go_driver_sha256","nm_sha256","nm_resolution_stdout_sha256"))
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
    root=next(x for x in use["packages"] if x["package"]==DONOR)
    init=root["initializers"]
    at=body.index(b"7",body.index(b"var Seed"))
    require(len(init)==1 and init[0]["ordinal"]==0 and init[0]["lhs"]==["Seed"]
            and init[0]["start"]==at and init[0]["end"]==at+1 and init[0]["rhs_sha256"]==sha(b"7")
            and root["init_owner_instance"]>0 and root["init_owner_symbol"]>0 and root["explicit_inits"]==[],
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
    fixture=nd.directory(repo/"testdata/typed_ir/archive_resource_foreign_neutral")
    raw={name:nd.raw(fixture/nd.rel(name)) for name in FIXTURE}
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
    retained,recent=retained_initial(nd,proof,a.prior_artifact)
    prior=nd.object_json(retained["RESULT.json"]);require(prior["status"]=="FAIL","different exact prior measured compiler stop")
    proxy=proxy_fixture(nd,proof,raw,retained)
    cases={tag:emit_case(nd,proof,tag,raw,manifest) for tag in EXPECTED}
    prior_cases={tag:retained_case(nd,tag,src,source,raw,retained,prior) for tag,(src,source) in cases.items()}
    first=cases["positive"][0]
    require(nd.command(proof,"go-version",[go,"version"],first,env)[0]==b"go version go1.26.3 linux/amd64\n","different actual pinned Go SDK")
    nd.command(proof,"go-telemetry-off",[go,"telemetry","off"],first,env)
    profile=nd.effective(proof,"go-env-before",go,first,env)
    require(profile==nd.object_json(retained["go-env-before.stdout"]),"different exact retained Go source profile")
    # Only rematerialize the exact prior donor module cache. No old
    # Go application, independent object/pack/nm or native build rerun.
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
            args=[compiler,"translate","--backend","typed-ir","--source",src,"--package",ENTRY,"--tests","omit","--postprocess","none","--manual-local-resources",src/MANIFEST,"--out",out]
            if tag=="reached":
                status=nd.object_json(recent["reached-translate.status.json"])
                refusal=nd.object_json(recent["reached-translate.stderr"])
                require(status["exit"]==2 and status["stderr_sha256"]==sha(recent["reached-translate.stderr"]) and
                        recent["reached-translate.stdout"]==b"" and "archived resource foreign body is reached: go.func/v1:"+DONOR+"#Dormant" in refusal["detail"],
                        "different retained actual reached foreign refusal")
                results[tag]["refusal"]=refusal
                results[tag]["current_translation"]=False
            else:
                nd.command(proof,tag+"-translate",args,src,env,timeout=600)
                selected=manual.generated_snapshot(out);nd.emit_json(proof/"generated-positive-snapshot.json",selected)
                receipt=actual_receipts(nd,out,raw,manifest,obj)
                results[tag]["actual_emission"]=receipt;oracle=output
            require(nd.census(src)==old.source_map(source),"different actual final source custody")
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,subprocess.TimeoutExpired) as exc:
            failures[tag]=str(exc)
            stop=proof/(tag+"-translate.stderr")
            if stop.is_file():print("ACTUAL_ARCHIVE_RESOURCE_STOP",json.dumps({"case":tag,"phase":"translate","sha256":sha(stop.read_bytes()),"detail":stop.read_bytes()[:1400].decode("utf-8","replace")}))
    # This prior v1 compiler-only refusal stops outside the new tool
    # setup before any archive+resource-v2 authority. Do not rerun it.
    old_status=nd.object_json(retained["old-profile.status.json"]);old_reject=nd.object_json(retained["old-profile.stderr"])
    require(old_status["exit"]==2 and old_status["stderr_sha256"]==sha(retained["old-profile.stderr"])
            and retained["old-profile.stdout"]==b"" and "typed-ir source package has foreign code: "+DONOR in old_reject["detail"],
            "different exact retained old-profile refusal")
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
    result={"schema":"rg-explicit-archive-resource-foreign-custody-proof/v1","status":"PASS" if not failures and
            "rust" in results.get("positive",{}) and "refusal" in results.get("reached",{}) and "old-profile" in results else "FAIL",
            "cases":results,"failures":failures,"compiler":compiler_pin,"native_oracles_reused":2,"previous_native_replay":False,
            "retained_prior_artifact_sha256":CURRENT_SHA,"current_translation_cases":["positive"],"prior_native_object_reexecuted":False,
            "foreign_native_linked_in_rust":False,"ordinary_resource_manual_code":True,"actual_original_treedb_reader":False}
    nd.emit_json(proof/"RESULT.json",result)
    print("ACTUAL_ARCHIVE_RESOURCE_RESULT",json.dumps({"status":result["status"],"failures":failures},sort_keys=True))
    if result["status"]!="PASS":raise SystemExit(1)

if __name__=="__main__":main()
