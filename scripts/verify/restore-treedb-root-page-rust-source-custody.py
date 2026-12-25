#!/usr/bin/env python3
"""Restore only the actual #883 root-page native source/ELF/input evidence.

The old root-record restore is reused without its executable, and only the
two authored scratch probe files are replaced. All content and raw evidence
are bound to the actual subsequent native observation without running a
native binary, candidate helper or acquiring sources. The new Go command is
cache-only selected-source metadata. This is not a provider/effect grant.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import zipfile

PREFIX="tree-db-root-page-native-proof/"
CURRENT_ARTIFACT=(43402166,"c6bc026b935e0c200bb76cc42edae5ec61b6e943b0526460357d0ef234eeed48")
CURRENT_REGULAR_COUNT=3150
CURRENT_CONTENT_COUNT=3063
CURRENT_CONTENT_CENSUS_SHA256="f1f620de7888faea38acbc605ff64a2b247509bc2ab6b665e6d02062cc9c66f1"
CURRENT_SOURCE_SHA256="a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
CURRENT_CANDIDATE_SHA256="6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
CURRENT_LINKED_SHA256="be91241acb4cab3b632e2680fb6b9d03bbcd1ec825363f99d391935839f75b1f"
CURRENT_NATIVE_SHA256="ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
CURRENT_SPEC_SHA256="f36834d2a1feeb809d43bf38df0b61f050453bda09e7fb475e6ea19231d78268"
CURRENT_FREEZE_SHA256="321849430392e45b836f9d4bf37b7d1048c1af64f2de652569850388316ef986"
CURRENT_STDERR_SHA256="0079767a877007bc353cf5f3afedc3b54d157595cf18aadb1c39dcd64b62bdc3"
# Exact independent physical audit of all non-content regular members.
PINS={
  "tree-db-root-page-native-proof/ACTUAL-ORIGINAL-NODE-ROOT-PAGE-SOURCE-PROOF.json": [
    3428,
    "5ee44b305a6911c4174025a91767caac53d9d6ea347349c0d55cc847f882698e"
  ],
  "tree-db-root-page-native-proof/ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json": [
    3705,
    "23a1e72c9da0151fe16ed9ace68e9111afee4e0f7d060e323dd4128b0ecf7fdd"
  ],
  "tree-db-root-page-native-proof/ACTUAL-PRIOR-ROOT-RECORD-CUSTODY.json": [
    14070,
    "9482f147177160da0b73685a9f0de71e3b092ba787e4aec8f99a59f287e24c97"
  ],
  "tree-db-root-page-native-proof/ACTUAL-ROOT-PAGE-SOURCE-ANCHORS.json": [
    2355,
    "39f67abc06a3846bfed761d1d8480336f529a6c8698d0b948cf47a16516c702a"
  ],
  "tree-db-root-page-native-proof/CANDIDATES.json": [
    15224232,
    "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
  ],
  "tree-db-root-page-native-proof/ROOT-PAGE-INPUT-FREEZE.json": [
    2010,
    "321849430392e45b836f9d4bf37b7d1048c1af64f2de652569850388316ef986"
  ],
  "tree-db-root-page-native-proof/ROOT-PAGE-NATIVE-BASELINE.json": [
    2972,
    "ce69180ec6bdbd300f886d6df5872e2b867ff567034b37bb3fb656d9c33c4dde"
  ],
  "tree-db-root-page-native-proof/ROOT-PAGE-NATIVE-TRANSCRIPT-PROOF.json": [
    6575,
    "0913f65c8b0a783384d782f29fd8f8afa403881076b9c58c0fe1b5d8f014a912"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-env.request.json": [
    1762,
    "e51353f2519fb6dd78ea416ec35bcd6c2b8a5ae1ecd83ce9c02fc5e0c6475c55"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-env.status.json": [
    190,
    "9c1206b7fabb9263ac5b4c912638112d6de5cb463cdeb7163e50af55af882ece"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-env.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-env.stdout": [
    762,
    "47d18703c7c15ad7be98abc849af9f3f1b1d683c59924a1f1d8c74ce46ae3e4b"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-list.request.json": [
    1464,
    "e524f4cbe74309f7a6346dbea53bf4f6b805fb360556dc0f281eac4832db9841"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-list.status.json": [
    190,
    "c8a39160fdc042cc2c9f1fb583b36821faafce90ca40088036f218b94410b483"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-list.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/actual-root-record-rejoin-go-list.stdout": [
    451451,
    "4a41910df2c34840daa78ed4bd68978ab7905ea80e263133bbc807d520d03dff"
  ],
  "tree-db-root-page-native-proof/actual-source-candidates.request.json": [
    1850,
    "cf6e0d68baadfc338362a425a11fd8c194e2dd7378e46d5cb1199f77157aff18"
  ],
  "tree-db-root-page-native-proof/actual-source-candidates.status.json": [
    190,
    "73347da027ef3bc927a473e8eb66684e8e05bee07ada3bc1ab2def6d98f7d897"
  ],
  "tree-db-root-page-native-proof/actual-source-candidates.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/actual-source-candidates.stdout": [
    15224232,
    "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
  ],
  "tree-db-root-page-native-proof/authored-source/cmd/page_root_page_probe/main.go": [
    199,
    "ac00d3a723d522147ce623975431aef33d9f915709d219c6548c96a3d0cc85f2"
  ],
  "tree-db-root-page-native-proof/authored-source/readonly/zz_go2rust_root_page_probe.go": [
    3171,
    "7c1c334b3b639b5fe10fcb335d4d4600f7b43ed3329e28deaf48182a6df52b5b"
  ],
  "tree-db-root-page-native-proof/candidate-build.request.json": [
    1584,
    "e5b58f98389846d99203359ab3c0cc8d6e0ba3567d3bf2938a12491e9cfdf55b"
  ],
  "tree-db-root-page-native-proof/candidate-build.status.json": [
    190,
    "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
  ],
  "tree-db-root-page-native-proof/candidate-build.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/candidate-build.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/candidate-pages/page-3.bin": [
    4096,
    "cee1fa22e30d8a25f906310f3cf0e8fad4722766442a390521e1d878ad269146"
  ],
  "tree-db-root-page-native-proof/candidate-pages/page-2.bin": [
    4096,
    "308c786688928661aa5e0b134784c7b138ecf521419b34324d02e8ea968c2029"
  ],
  "tree-db-root-page-native-proof/candidate-pages/page-9.bin": [
    4096,
    "f26ece0db0c3b21835187dceacda8728e7f6fe596165b6392660c4a8da615288"
  ],
  "tree-db-root-page-native-proof/candidate-tool/inspect": [
    7571255,
    "174beb1925d494dac555fd4882bb0dcc5c253475d80020563830be324011832d"
  ],
  "tree-db-root-page-native-proof/candidate-tool/main.go": [
    36237,
    "ac1de487bbd9fda2060e925237d28f48f5d8caab4f8e6ef9c4b754f27c8e06d4"
  ],
  "tree-db-root-page-native-proof/frozen-index.db": [
    262144,
    "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
  ],
  "tree-db-root-page-native-proof/metadata-build.request.json": [
    1648,
    "faea207e1f1500bf44dd36df64e148f6ede10ed964888f34bd308ced7450f14f"
  ],
  "tree-db-root-page-native-proof/metadata-build.status.json": [
    190,
    "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
  ],
  "tree-db-root-page-native-proof/metadata-build.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/metadata-build.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/metadata-tool/linked.go": [
    17781,
    "ec57dcea8c4bd614ade4b283c5d058e38ff003a7c2357ff50f4b9e56698c0e7e"
  ],
  "tree-db-root-page-native-proof/metadata-tool/inspect": [
    4174939,
    "29c28c97c4051daed41dfa25f2cd0826e44e9ff78eb81d3b06c0d4fe50de5512"
  ],
  "tree-db-root-page-native-proof/metadata-tool/main.go": [
    2163,
    "a61b78f2816a5e7e01554df47ab2a85a79f26cb7d8ef12a9652d581e5ecd88a4"
  ],
  "tree-db-root-page-native-proof/reader-proof/build-receipt.json": [
    928534,
    "ea06935b05ae1a8196004d1b4fff84e7b90acee14bc9cea4c808811b691a89f2"
  ],
  "tree-db-root-page-native-proof/reader-proof/build.request.json": [
    1513,
    "27f99d130c4916fff805da84859f214639f861731cf87fb1b015e85bb2c16f42"
  ],
  "tree-db-root-page-native-proof/reader-proof/build.status.json": [
    190,
    "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
  ],
  "tree-db-root-page-native-proof/reader-proof/build.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/build.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-after.request.json": [
    1762,
    "e51353f2519fb6dd78ea416ec35bcd6c2b8a5ae1ecd83ce9c02fc5e0c6475c55"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-after.status.json": [
    190,
    "9c1206b7fabb9263ac5b4c912638112d6de5cb463cdeb7163e50af55af882ece"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-after.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-after.stdout": [
    762,
    "47d18703c7c15ad7be98abc849af9f3f1b1d683c59924a1f1d8c74ce46ae3e4b"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-before.request.json": [
    1762,
    "e51353f2519fb6dd78ea416ec35bcd6c2b8a5ae1ecd83ce9c02fc5e0c6475c55"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-before.status.json": [
    190,
    "9c1206b7fabb9263ac5b4c912638112d6de5cb463cdeb7163e50af55af882ece"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-before.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-env-before.stdout": [
    762,
    "47d18703c7c15ad7be98abc849af9f3f1b1d683c59924a1f1d8c74ce46ae3e4b"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-version.request.json": [
    1352,
    "5363783d0d24d89f7c75bd2626dcd64fb7a12df8f2091f42a620e85414762448"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-version.status.json": [
    190,
    "f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-version.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/go-version.stdout": [
    32,
    "8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"
  ],
  "tree-db-root-page-native-proof/reader-proof/linked-native-init.request.json": [
    1465,
    "3b814c61fc042082920d0f7cfdbb60c5a3fef609467be75b132c5d64b7b70241"
  ],
  "tree-db-root-page-native-proof/reader-proof/linked-native-init.status.json": [
    190,
    "7994cb3c51ee3855179ac03838624c01ed90d6cce969a8e5ef9783d3c16934a6"
  ],
  "tree-db-root-page-native-proof/reader-proof/linked-native-init.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/linked-native-init.stdout": [
    31860,
    "be91241acb4cab3b632e2680fb6b9d03bbcd1ec825363f99d391935839f75b1f"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-artifact.json": [
    1098,
    "f36834d2a1feeb809d43bf38df0b61f050453bda09e7fb475e6ea19231d78268"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-buildinfo.request.json": [
    1448,
    "af45ac280b9c0140b0419b2666ac4f91189ab4ab5641b01143cc337982bda059"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-buildinfo.status.json": [
    190,
    "644b68c66479de9de426b980ced9ee8e4c7638e3d6666ff350ff58dcdc6aaad2"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-buildinfo.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-buildinfo.stdout": [
    1008,
    "c25f05fa47361c24a96a8a9f7f664852308bf31416f54f084def65c9d876d377"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-reference.stderr": [
    370,
    "0079767a877007bc353cf5f3afedc3b54d157595cf18aadb1c39dcd64b62bdc3"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-reference.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-symbols.request.json": [
    1458,
    "8ebb92752235717eeed6ac4ff53c15ec5dfc5a8d2b28a2cf0905784cbe282a1d"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-symbols.status.json": [
    190,
    "32b8e3ef56b3acf62a9d5dde509008ad39788cc9b301c19155b69d82341c048a"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-symbols.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/native-symbols.stdout": [
    185708,
    "607cd737c0d9c50d5e2e3d8c5516a5f34cf950d1498d1a1a86f82789ca544fd4"
  ],
  "tree-db-root-page-native-proof/reader-proof/native.bin": [
    3434953,
    "ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
  ],
  "tree-db-root-page-native-proof/reader-proof/process-receipt.json": [
    928604,
    "7eec6ba02814f905134257c7cb79c24735ecceade99b30ea56f79ef05f4542b7"
  ],
  "tree-db-root-page-native-proof/reader-proof/process.request.json": [
    430,
    "40ac1a6770e45a1f512bd919cfab13266f25877dc39b37ba57d6526fc49cd98c"
  ],
  "tree-db-root-page-native-proof/reader-proof/process.status.json": [
    190,
    "9ae03ba02a29042a3504f9280ed4efca148c3833f3027bcf81a0eda1e163fa42"
  ],
  "tree-db-root-page-native-proof/reader-proof/process.stderr": [
    370,
    "0079767a877007bc353cf5f3afedc3b54d157595cf18aadb1c39dcd64b62bdc3"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection-before.request.json": [
    1462,
    "d39b634ffa5010358ba554b760c6d0e8f327099f4f7c335264feb7951830d2a1"
  ],
  "tree-db-root-page-native-proof/reader-proof/process.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection-before.status.json": [
    190,
    "37a5d2dfd4ba8b2cabb08cb22015d74b66cfe7e505b29fa69f7591ea344a43f1"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection-before.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection-before.stdout": [
    440668,
    "4194d77a9301d961cca7f18dc660a8819c9fd4dfdc56b6408da3262483c3b6ac"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection.request.json": [
    1462,
    "d39b634ffa5010358ba554b760c6d0e8f327099f4f7c335264feb7951830d2a1"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection.status.json": [
    190,
    "f7ef55dd915885b1d9e00d10c2f0104f01d3e5c78ccf2c43f0b233802d42fae7"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection.stderr": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "tree-db-root-page-native-proof/reader-proof/selection.stdout": [
    440620,
    "4de0c5ad509b3c64df9501ce3f75406589251b80ab2a23fc9ee4fc92dcf4b001"
  ],
  "tree-db-root-page-native-proof/reader-proof/source.json": [
    1227501,
    "a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
  ],
  "tree-db-root-record-native-proof/LICENSE-TreeDB": [
    1071,
    "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"
  ]
}

def req(ok,message):
    if not ok:
        raise ValueError(message)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def pin_tuple(name):
    return tuple(PINS[PREFIX+name])

def _canonical_member(info):
    name=info.filename
    return (name==info.orig_filename and not name.startswith("/")
            and "\\" not in name and all(x not in ("",".","..") for x in name.split("/"))
            and not info.is_dir() and stat.S_IFMT(info.external_attr>>16) in (0,stat.S_IFREG)
            and not (info.flag_bits&1) and info.file_size>=0)

def restore_current_archive(nd,artifact,retained):
    nd.raw(artifact,*CURRENT_ARTIFACT)
    req(retained.is_absolute() and retained.parent.resolve(strict=True)==retained.parent
        and not os.path.lexists(retained),"expected fresh retained actual root-page evidence")
    retained.mkdir(mode=0o700)
    fixed=set()
    content={}
    materialized={}
    archive_names=set()
    total=0
    # Old pure helper executables are retained hashes only, never restored.
    not_materialized={PREFIX+"candidate-tool/inspect",PREFIX+"metadata-tool/inspect"}
    with zipfile.ZipFile(artifact) as z:
        rows=z.infolist()
        req(len(rows)==CURRENT_REGULAR_COUNT,"different actual #883 archive row count")
        for info in rows:
            name=info.filename
            req(_canonical_member(info) and name not in archive_names,"noncanonical or duplicate #883 archive member")
            archive_names.add(name)
            total+=info.file_size
            req(total<=256*1024*1024,"retained native evidence exceeds the bounded physical custody size")
            if name in PINS:
                size,digest=PINS[name]
                req(info.file_size==size,"different actual retained root-page member size: "+name)
                fixed.add(name)
                raw=z.read(info)
                req(len(raw)==size and sha(raw)==digest,"different actual retained root-page member bytes: "+name)
                if name not in not_materialized:
                    rel=(name[len(PREFIX):] if name.startswith(PREFIX) else "LICENSE-TreeDB")
                    req(name.startswith(PREFIX) or name=="tree-db-root-record-native-proof/LICENSE-TreeDB",
                        "different retained root-page archive prefix")
                    dst=retained/nd.rel(rel)
                    nd.emit(dst,raw);dst.chmod(0o444)
                    materialized[rel]=nd.record(dst)
                continue
            content_prefix=PREFIX+"native-selected-content/"
            req(name.startswith(content_prefix),"unexpected retained root-page archive member: "+name)
            key=name[len(content_prefix):]
            req(re.fullmatch(r"[0-9a-f]{64}",key) is not None and key not in content,
                "noncanonical selected physical source/export identity")
            raw=z.read(info)
            req(len(raw)==info.file_size and sha(raw)==key,"different selected physical source/export bytes")
            dst=retained/"native-selected-content"/key
            nd.emit(dst,raw);dst.chmod(0o444)
            content[key]=info.file_size
    req(fixed==set(PINS) and len(content)==CURRENT_CONTENT_COUNT,
        "incomplete exact retained root-page archive census")
    census=sha(json.dumps(sorted([[k,v] for k,v in content.items()]),separators=(",",":"),ensure_ascii=False).encode())
    req(census==CURRENT_CONTENT_CENSUS_SHA256,"different complete selected physical content census")
    nd.raw(artifact,*CURRENT_ARTIFACT)
    return content,materialized,total

def restore_root_page_native_inputs(nd,root_driver,page_driver,prior,replay,historical,c,writer,restore,eight,
                                    prior_checker,checker,repository,native_artifact,root_page_artifact,
                                    latest_artifact,eight_artifact,preseed_artifact,evidence):
    old=prior.restore_root_record_native_inputs(nd,root_driver,replay,historical,c,writer,restore,eight,
        prior_checker,repository,native_artifact,latest_artifact,eight_artifact,preseed_artifact,evidence)
    work,root,go,env=old["work"],old["root"],old["go"],old["env"]
    run_root,index=old["run_root"],old["index"]
    retained=work/"root-page-retained-custody"
    content,materialized,expanded=restore_current_archive(nd,root_page_artifact,retained)
    native=retained/"reader-proof"
    exe=native/"native.bin"
    content_dir=retained/"native-selected-content"
    candidate_path=retained/"CANDIDATES.json"
    old_observation=old["original_observation"]
    old_freeze_census=nd.census(work/"freeze")
    def check_prior_custody():
        req(nd.census(old["native_proof"])==old["native_census"]
            and not os.access(old["native_proof"]/"native.bin",os.X_OK)
            and nd.census(work/"freeze")==old_freeze_census
            and nd.census(run_root)==old["run_census"] and nd.raw(run_root/"index.db",*root_driver.INDEX)==index
            and nd.raw(native_artifact,*prior.NATIVE_ARTIFACT),
            "changed actual earlier native binary/effect/input custody")
    check_prior_custody()
    req(nd.raw(retained/"LICENSE-TreeDB")==nd.raw(work/"LICENSE-TreeDB")
        and not os.access(exe,os.X_OK),"different original license or executable retained native evidence")
    spec=nd.object_json(nd.raw(native/"native-artifact.json",digest=CURRENT_SPEC_SHA256))
    baseline=nd.object_json(nd.raw(retained/"ROOT-PAGE-NATIVE-BASELINE.json"))
    source=nd.object_json(nd.raw(native/"source.json",digest=CURRENT_SOURCE_SHA256))
    linked=nd.object_json(nd.raw(native/"linked-native-init.stdout",digest=CURRENT_LINKED_SHA256))
    candidate=nd.object_json(nd.raw(candidate_path,digest=CURRENT_CANDIDATE_SHA256))
    freeze_file=retained/"ROOT-PAGE-INPUT-FREEZE.json"
    freeze_raw=nd.raw(freeze_file,digest=CURRENT_FREEZE_SHA256)
    freeze=nd.object_json(freeze_raw)
    req(spec["schema"]=="treedb-root-page-native-artifact/v1"
        and spec["main_package"]==page_driver.MAIN and spec["process_cwd"]==str(run_root)
        and spec["input_freeze_sha256"]==CURRENT_FREEZE_SHA256
        and baseline["schema"]=="treedb-original597-native-root-page-candidates/v1"
        and baseline["new_native_oracle_run_count"]==1 and baseline["selected_rows"]==168
        and baseline["original_commit"]==nd.ORIGINAL_COMMIT and baseline["original_tree"]==nd.ORIGINAL_TREE
        and all(baseline[k] is False for k in ("native_writer_reexecution","prior_native_meta_reexecution",
            "prior_native_root_record_reexecution","selected_root_claim","root_closure_validation",
            "manifest_validation","database_open","node_traversal","startup_effect_authority",
            "rust_translation","new_original_checkout","new_dependency_acquisition")),
        "different original retained native root-page observation scope")
    for key,name in (("selection","selection.stdout"),("source","source.json"),("binary","native.bin"),
        ("build_receipt","build-receipt.json"),("process_receipt","process-receipt.json"),
        ("linked_metadata","linked-native-init.stdout")):
        req(spec[key+"_file"]==name and spec[key+"_sha256"]==pin_tuple("reader-proof/"+name)[1],
            "different exact historical root-page native artifact binding: "+key)
    req(linked["binary_sha256"]==CURRENT_NATIVE_SHA256 and linked["binary_bytes"]==pin_tuple("reader-proof/native.bin")[0]
        and linked["build_path"]==page_driver.MAIN and linked["go_version"]=="go1.26.3"
        and source["root"]==str(root) and source["main"]==page_driver.MAIN and len(source["packages"])==168,
        "different actual current source/linked ELF")
    req(freeze["schema"]=="treedb-original597-root-page-input-freeze/v1"
        and freeze["selected_root_claim"] is False and freeze["prior_native_reexecuted"] is False
        and freeze["new_source_acquisition"] is False
        and freeze["prior_native_artifact"]["bytes"]==prior.NATIVE_ARTIFACT[0]
        and freeze["prior_native_artifact"]["sha256"]==prior.NATIVE_ARTIFACT[1]
        and freeze["prior_input_freeze"]["sha256"]==prior.PINS["freeze/ROOT-RECORD-INPUT-FREEZE.json"][1]
        and freeze["prior_candidate_observation"]["sha256"]==pin_tuple("ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json")[1]
        and nd.object_json(nd.raw(retained/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"))==old_observation
        and nd.raw(retained/"frozen-index.db",*root_driver.INDEX)==index
        and freeze["index"]["sha256"]==freeze["same_frozen_run_index"]["sha256"]==root_driver.INDEX[1]
        and freeze["index"]["bytes"]==freeze["same_frozen_run_index"]["bytes"]==len(index),
        "different unchanged actual historical candidate index and freeze")
    pages=set()
    for row in old_observation["candidate_records"]:
        req(row["accepted"] is True,"different prior candidate record")
        fields=row["fields"]
        limit=fields["total_pages"] or len(index)//4096
        for page in (fields["user_root_page_id"],fields["system_root_page_id"]):
            req(type(page) is int and 0<page<limit<=len(index)//4096,"different prior root-page extent")
            pages.add(page)
    req(set(freeze["candidate_root_page_images"])=={str(page) for page in pages},
        "different complete original root-page input census")
    for page in pages:
        pin=freeze["candidate_root_page_images"][str(page)]
        req(nd.raw(retained/"candidate-pages"/f"page-{page}.bin",pin["bytes"],pin["sha256"])==
            index[page*4096:(page+1)*4096],"different exact frozen root-page slice")
    stdout=nd.raw(native/"native-reference.stdout")
    stderr=nd.raw(native/"native-reference.stderr",digest=CURRENT_STDERR_SHA256)
    process=nd.object_json(nd.raw(native/"process-receipt.json"))
    status=nd.object_json(nd.raw(native/"process.status.json"))
    req(stdout==nd.raw(native/"process.stdout")==b"" and stderr==nd.raw(native/"process.stderr")
        and process["root"]==str(root) and process["process_cwd"]==str(run_root)
        and process["exit"]==0 and status=={"exit":0,"stderr_sha256":sha(stderr),"stdout_sha256":sha(stdout)}
        and process["binary"]["sha256"]==CURRENT_NATIVE_SHA256
        and process["input_freeze"]["bytes"]==len(freeze_raw)
        and process["input_freeze"]["sha256"]==CURRENT_FREEZE_SHA256,
        "different actual prior native process/output receipt")
    # Reconstruct precisely the original #883 source selection: remove only
    # the old two authored files and insert the new two, not original Go.
    expected=dict(old["source_census"])
    for name,(size,git,digest) in root_driver.FIXTURE_SOURCE.items():
        path=root/nd.rel(name)
        raw=nd.raw(path,size,digest)
        req(nd.git_blob(raw)==git and expected.pop(name)=={"bytes":size,"sha256":digest}
            and nd.raw(work/"authored-source"/nd.rel(name),size,digest)==raw,
            "different original earlier authored scratch file")
        path.unlink()
    old_command=root/"cmd/page_root_record_probe"
    if old_command.exists() and not any(old_command.iterdir()):old_command.rmdir()
    req(len(expected)==5702 and nd.census(root)==expected,"different original tracked source without old probe")
    for name,(size,digest) in page_driver.ORIGINAL_SOURCE.items():
        nd.raw(root/nd.rel(name),size,digest)
    readonly_raw=nd.raw(root/"readonly/readonly.go")
    for name,(start,end,digest) in page_driver.PRIVATE_DECLARATIONS.items():
        req(sha(readonly_raw[start:end])==digest,"different exact original source declaration: "+name)
    assets=repository/"testdata/typed_ir/treedb_page_root_page_native"
    for name,(size,git,digest) in page_driver.FIXTURE_SOURCE.items():
        raw=nd.raw(retained/"authored-source"/nd.rel(name),size,digest)
        req(nd.raw(assets/nd.rel(name),size,digest)==raw and nd.git_blob(raw)==git,
            "different exact current authored observer bytes")
        dest=root/nd.rel(name)
        req(not os.path.lexists(dest),"current probe collides with actual original source")
        nd.emit(dest,raw)
        expected[name]={"bytes":size,"sha256":digest}
    req(len(expected)==5704 and nd.census(root)==expected,"different full actual #883 original source")
    replay.check_source_modes(root,old["source_modes"])
    # The future independently pinned adapter/manifest inputs must still
    # be staged in this private scratch root. Do not unfreeze a root after
    # claiming immutable source; verify the original bytes now, then let
    # the driver freeze the exact expanded source census before translation.
    # Compare fresh cache-only selected-source and all physically retained
    # files/exports to the independently pinned actual historical snapshot.
    profile=nd.effective(evidence,"actual-root-page-rejoin-go-env",go,root,env)
    req(profile==nd.object_json(nd.raw(native/"go-env-before.stdout"))==
        nd.object_json(nd.raw(native/"go-env-after.stdout")),"different same actual current Go target profile")
    listed=nd.command(evidence,"actual-root-page-rejoin-go-list",
        [go,"list","-mod=readonly","-deps","-export","-compiled","-json",page_driver.SELECTOR],root,env,timeout=600)[0]
    rejoin=work/"root-page-rejoined-selected-content"
    rejoin.mkdir();(rejoin/"native-selected-content").mkdir()
    current=nd.snapshot(rejoin,old["scope"],listed,root,page_driver.SELECTOR,env)
    req(current==source,"different same actual current source/export snapshot")
    owners=page_driver.source_owners(current,old["source"],root_driver.MAIN)
    content_names={f["sha256"] for owner in source["packages"] for f in owner["files"]}
    content_names.update(owner["export_sha256"] for owner in source["packages"] if owner["export_sha256"])
    actual_content=nd.census(rejoin/"native-selected-content")
    expected_content={k:{"bytes":v,"sha256":k} for k,v in content.items()}
    req(set(content)==content_names and actual_content==expected_content and nd.census(content_dir)==expected_content,
        "different complete actual current selected source/export content rejoin")
    req(candidate["schema"]=="go2rust-dependency-capsules/native-selected-candidates-v1"
        and candidate["package_count"]==len(owners)==168 and candidate["physical_content_count"]==len(content)
        and candidate["go_list_sha256"]==pin_tuple("reader-proof/selection.stdout")[1]
        and candidate["source_snapshot_sha256"]==CURRENT_SOURCE_SHA256
        and candidate["source_effect_authority"] is False and candidate["no_provider_grant"] is True
        and candidate["program_execution"] is False,"different actual source-only candidate identity/custody")
    node=owners["treedb.dev/internal/node"]
    node_sources={f["name"]:nd.raw(Path(f["physical"]),f["bytes"],f["sha256"])
                  for f in node["files"] if f["role"]=="go"}
    req(len(node_sources)==16 and len([f for f in node["files"] if f["role"]=="assembly"])==1
        and checker.authenticate_node_source(node_sources)==nd.object_json(nd.raw(retained/"ACTUAL-ORIGINAL-NODE-ROOT-PAGE-SOURCE-PROOF.json")),
        "different actual original Node source proof")
    observed=checker.verify(index,old_observation,stdout,stderr,node_sources=node_sources)
    req(observed==nd.object_json(nd.raw(retained/"ROOT-PAGE-NATIVE-TRANSCRIPT-PROOF.json"))
        and observed["root_page_checks"]==observed["valid_root_page_checks"]==4 and observed["pager_closed"] is True
        and observed["actual_complete_transcript_equal"] is True
        and all(observed[k] is False for k in ("selected_root_claim","root_closure_validation",
            "database_open_claim","node_traversal","manifest_directory_validation")),
        "different exact independent prior native root-page transcript")
    # The generic v2 envelope binds the exact original new native process,
    # input and binary paths/bytes, not a substitute process or new native run.
    freeze_name="ROOT-PAGE-INPUT-FREEZE.json"
    nd.emit(native/freeze_name,freeze_raw)
    generic=dict(spec)
    generic.update(schema="go2rust-fixed-native-artifact/v2",input_freeze_file=freeze_name,
        original_manifest_file="native-artifact.json",original_manifest_sha256=CURRENT_SPEC_SHA256)
    native_manifest=native/"fixed-native-artifact-v2.json"
    nd.emit_json(native_manifest,generic)
    nd.readonly(retained)
    nd.readonly(rejoin)
    native_census=nd.census(native)
    retained_census=nd.census(retained)
    def check_custody(staged=None):
        check_prior_custody()
        actual_expected=dict(expected)
        for name,pin in (staged or {}).items():
            relative=Path(nd.rel(name))
            req(name not in actual_expected and relative.suffix in (".rs",".json") and
                set(pin)=={"bytes","sha256"} and type(pin["bytes"]) is int and pin["bytes"]>0 and
                re.fullmatch(r"[0-9a-f]{64}",pin["sha256"]) is not None,
                "different explicitly staged adapter input census")
            actual_expected[name]=pin
        req(nd.census(root)==actual_expected and nd.census(old["combined"])==old["cache_files"]
            and old["check_modules"]()==old["checked_modules"] and nd.record(go)==old["go_pin"]
            and not os.access(exe,os.X_OK) and nd.census(native)==native_census
            and nd.census(retained)==retained_census and nd.raw(root_page_artifact,*CURRENT_ARTIFACT),
            "changed retained actual root-page/native/source/input/Go custody")
    check_custody()
    replay.check_source_modes(root,old["source_modes"])
    nd.emit_json(evidence/"ACTUAL-PRIOR-ROOT-PAGE-CUSTODY.json",{
        "schema":"treedb-original597-root-page-prior-native-custody/v1",
        "artifact":nd.record(root_page_artifact),"retained_noncontent_members":materialized,
        "all_regular_count":CURRENT_REGULAR_COUNT,"expanded_bytes":expanded,
        "selected_content_count":len(content),"selected_content_census_sha256":CURRENT_CONTENT_CENSUS_SHA256,
        "source_snapshot":nd.record(native/"source.json"),"candidate_json":nd.record(candidate_path),
        "generic_native_manifest":nd.record(native_manifest),"actual_original_source_count":len(expected),
        "native_binary_read_only":True,"retained_tool_binaries_materialized":False,
        "original_source_ready_for_exact_adapter_staging":True,"source_root_frozen":False,
        "native_reexecuted":False,"new_source_acquisition":False,"input_index":nd.record(run_root/"index.db"),
        "actual_prior_root_page_observation":observed})
    return dict(old,source=source,linked=linked,listed=listed,source_census=expected,
        native_proof=native,native_manifest=native_manifest,native_census=native_census,
        native_stdout=stdout,native_stderr=stderr,original_observation=observed,
        prior_root_record_observation=old_observation,prior_root_record=old,
        candidate_json=candidate_path,content_dir=content_dir,root_page_retained=retained,
        root_page_retained_census=retained_census,check_root_page_custody=check_custody)
