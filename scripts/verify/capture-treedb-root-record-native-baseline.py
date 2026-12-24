#!/usr/bin/env python3
"""One actual original durable root-record candidate oracle, no DB Open.

Reuse the exact complete original source and eleven cached modules, actual
one-time frozen writer index, and both actual prior durable Meta observations.
The new ordinary command calls the original private decoder through a
separate same-package observer using a real read-only pager. It does not
select a root, traverse a node, run a writer, or acquire upstream sources.
"""
import argparse
import io
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import types
import zipfile

WRITER_HELPER_SHA = "f167a9734e08740cfd5e085e31e225bd5e74bdc76aaff1b284163d2fa15dc627"
REPLAY_SHA = "d12784020f74f3c936cb538b7259c63a537ef361eff963f376fee49a199b7fa8"
NATIVE_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
META_CHECKER_SHA = "d387b504be2be0556408f84f3c0798106cd05233cb42c301b19f39edc862599a"
RECORD_CHECKER_SHA = "ed92e2956483c12f120a25ca758a56f63cd7a8237bf76ec96d8dbddd00e4ed81"
WRITER_ARTIFACT = (23347868, "90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
META_ARTIFACT = (18342110, "4855aa394ca68c9563636ce9a45ddc8cea81d6c432a4fab4485d873b2d1f4f1e")
WRITER_MEMBERS = {
    "ACTUAL-ELEVEN-CACHE.json": [
        1188055,
        "e3805aee59c644d27fa890b0a50459e3934a3d9710ce6bb3a453df9ed707d24d"
    ],
    "ACTUAL-ONE-PRESEED.json": [
        681803,
        "1a8aba97b07b0999e0159a57491be2b45263e0551a85a53cdef6b8d4525ffc7d"
    ],
    "FROZEN-ORIGINAL-597.json": [
        3291,
        "c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"
    ],
    "LICENSE-TreeDB": [
        1071,
        "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"
    ],
    "ORIGINAL-SOURCE-CENSUS.json": [
        1593437,
        "b3501896ea1bc40069992ccc9f0c32decbdac990646c88fcc3532136bdc11a65"
    ],
    "PRIOR-COMBINED-MODULE-CACHE.json": [
        1008210,
        "c33a08b9589686e27b0a4d2217088227033daaa6712502675c21d5fa41628b51"
    ],
    "RESTORED-ORIGINAL-SOURCE.json": [
        1147,
        "ca168028d3bcd191828e3550dcf7c2b3e3e5bda71203c783c52d0ff4d0274a40"
    ],
    "RETAINED-EIGHT-MODULES-PRESEED.json": [
        892071,
        "9ebb2ddbf677b20f49556d4ea04c81c1070da49431b534a23cbdae8ce22fa31c"
    ],
    "WRITER-SOURCE.json": [
        4268,
        "6be72d7852c3b1029beb77e116eb440dabafabe49b6b779d952ac100ae1a574f"
    ],
    "actual-writer-library.status.json": [
        190,
        "ff0089ab82872d890317d9d0f0779ddd8226f8cca7766e0ec642184be96318fc"
    ],
    "actual-writer-library.stdout": [
        976619,
        "e23d47553b6f8cceab96548a1d9928b30b0a82b31df90bbb3a9f5b2e238bc1c5"
    ],
    "build-native-writer.request.json": [
        1570,
        "b2788237c7f91f2107b1c269566f2850cdaeef97feb147aa6cf1ce79e0e971fc"
    ],
    "build-native-writer.status.json": [
        190,
        "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
    ],
    "build-native-writer.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "build-native-writer.stdout": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "database/INIT.LOCK": [
        9,
        "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7"
    ],
    "database/LOCK": [
        9,
        "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7"
    ],
    "database/format.json": [
        552,
        "18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e"
    ],
    "database/index.db": [
        262144,
        "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
    ],
    "database/leaf_vlog/manifest.durable.0000000000000001.json": [
        343,
        "fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5"
    ],
    "database/leaf_vlog/manifest.durable.0000000000000002.json": [
        391,
        "3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4"
    ],
    "database/leaf_vlog/value-l255-000001.log": [
        12049,
        "fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"
    ],
    "database/value_vlog/value-l0-000001.log": [
        62650,
        "2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"
    ],
    "database/vlog_ref_counts.meta": [
        156,
        "8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6"
    ],
    "database/vlog_rid_watermark.json": [
        357,
        "a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd"
    ],
    "database/vlog_seg_ledger.meta": [
        208,
        "a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9"
    ],
    "expected-reference.tsv": [
        316975,
        "7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd"
    ],
    "extract-writer-source.request.json": [
        1848,
        "ad68fc5c574da0c57d5ee4b5f4c64e0cc73d03df8f082fb1ff0b2d98d297335e"
    ],
    "extract-writer-source.status.json": [
        190,
        "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
    ],
    "extract-writer-source.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "extract-writer-source.stdout": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "go-env-after.request.json": [
        1771,
        "4df54b89fd72416317af57c8bd6c409077c27a890c0f32d8a128105d8d4c0512"
    ],
    "go-env-after.status.json": [
        190,
        "f978ee93237c8ed6dcfeb4ad290854d00e58844664a62115e35ec3fcbc12c738"
    ],
    "go-env-after.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "go-env-after.stdout": [
        766,
        "1e999107450cbe02ddfa997ae58c2d9a46eda2f846afc0552e7df099ca50beeb"
    ],
    "go-env-before.request.json": [
        1771,
        "4df54b89fd72416317af57c8bd6c409077c27a890c0f32d8a128105d8d4c0512"
    ],
    "go-env-before.status.json": [
        190,
        "f978ee93237c8ed6dcfeb4ad290854d00e58844664a62115e35ec3fcbc12c738"
    ],
    "go-env-before.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "go-env-before.stdout": [
        766,
        "1e999107450cbe02ddfa997ae58c2d9a46eda2f846afc0552e7df099ca50beeb"
    ],
    "go-list-native-writer-after.request.json": [
        1475,
        "da609f12dff776b77592664b9545f420d4e4b82a719a413f7db0f28a649e0ff9"
    ],
    "go-list-native-writer-after.status.json": [
        190,
        "3912fdddab94f1e5fde115d6084d7e6ba5b9a962fda383409758dbebd7ae1de9"
    ],
    "go-list-native-writer-after.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "go-list-native-writer-after.stdout": [
        1011907,
        "2c0427b428d6ec8d843a5dfa7930ab000a6e164622a2838442ed72f353eebf81"
    ],
    "go-list-native-writer.request.json": [
        1475,
        "da609f12dff776b77592664b9545f420d4e4b82a719a413f7db0f28a649e0ff9"
    ],
    "go-list-native-writer.status.json": [
        190,
        "3912fdddab94f1e5fde115d6084d7e6ba5b9a962fda383409758dbebd7ae1de9"
    ],
    "go-list-native-writer.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "go-list-native-writer.stdout": [
        1011907,
        "2c0427b428d6ec8d843a5dfa7930ab000a6e164622a2838442ed72f353eebf81"
    ],
    "native-writer": [
        40723903,
        "cbf9bda6b22428647be50c5dfddd0ac0f293b4eb6f2deab93905de305ef3f13d"
    ],
    "prior-eight-writer-STOP.json": [
        365,
        "6bc1890efdac0f12bbf76218bf0e05c05e222cdbdb97f10ec4c69498a00a7ced"
    ],
    "prior-eight-writer-issues.json": [
        20616,
        "1eb3e206b4ae1143408bb3616a926efdd351ca0891ad76ffdab2e4ccf41e0fda"
    ],
    "prior-eight-writer-list.stderr": [
        54,
        "e16358e9a1ad2e45e41eb5a88a067e4a8a17055d52c6f27b8d8b15a7575e8905"
    ],
    "prior-eight-writer-list.stdout": [
        954937,
        "d3ca4b870d11dca5dc890d1f634404dbeceab13f0afbd699e57dcb9b3889570e"
    ],
    "prior-writer-STOP.json": [
        321,
        "ea977e63322504409c20bec26707c575a69daf06b8772b5d1bf1f24322183f70"
    ],
    "reference_test.go": [
        4558,
        "a199a2a676dfad3f3060c9364ff46f333faa384ee598806ca896f1630dd0feb9"
    ],
    "run-native-writer.request.json": [
        730,
        "3996edc64806306a9261cc2af30ebc8f6560a36b9d660204e11166d71a63086d"
    ],
    "run-native-writer.status.json": [
        190,
        "4f617ebe284d594b9d5dc92fbb8dcbe96086acc3edab29f805ca8845d33bae01"
    ],
    "run-native-writer.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "run-native-writer.stdout": [
        5,
        "c26de83abdc9496cd1301470918ec39ecca1cf389ef0ae1c6504da1800d1c431"
    ],
    "writer_test.go": [
        1735,
        "47f0525ca5d29a1984f9ea3614284af177b6ed026d0fd43023112277d2e5c6a9"
    ]
}
META_MEMBERS = {
    "META-NATIVE-BASELINE.json": [
        4801,
        "ea40b7c2303e934bf232b9cf00112cb35c4984cb4fbb2aca43b6102f41bf42e5"
    ],
    "freeze/META-INPUT-FREEZE.json": [
        1397,
        "4408d94ec1abebb520da40db928496e262efaeaaa09ee853d18da2a030ca8460"
    ],
    "freeze/meta-slot-0.bin": [
        4096,
        "15feec18b632c0ac6121bbe6f9c83515afe9fd95f667271d50d9a41611bd5607"
    ],
    "freeze/meta-slot-1.bin": [
        4096,
        "3861fb9831971399b186e29226aff8c0ff75b4926370cc9ef1c7e9cf6754b523"
    ],
    "freeze/prior-frozen-original-597.json": [
        3291,
        "c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"
    ],
    "reader-proof/native-reference.stderr": [
        2703,
        "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"
    ],
    "reader-proof/native-reference.stdout": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "reader-proof/process.status.json": [
        190,
        "b81de3247169561ef7fa23d55bd788b4dd0d2d641eeb7472a3e5bd44395b2efc"
    ],
    "META-NATIVE-TRANSCRIPT-PROOF.json": [
        2283,
        "53a45dd735f252a14efc4e0b5463ec6bb7aa77707c3b28339688ae9170e78b0a"
    ]
}
DB_FILES = {
    "INIT.LOCK": {
        "bytes": 9,
        "sha256": "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7"
    },
    "LOCK": {
        "bytes": 9,
        "sha256": "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7"
    },
    "format.json": {
        "bytes": 552,
        "sha256": "18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e"
    },
    "index.db": {
        "bytes": 262144,
        "sha256": "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
    },
    "leaf_vlog/manifest.durable.0000000000000001.json": {
        "bytes": 343,
        "sha256": "fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5"
    },
    "leaf_vlog/manifest.durable.0000000000000002.json": {
        "bytes": 391,
        "sha256": "3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4"
    },
    "leaf_vlog/value-l255-000001.log": {
        "bytes": 12049,
        "sha256": "fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"
    },
    "value_vlog/value-l0-000001.log": {
        "bytes": 62650,
        "sha256": "2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"
    },
    "vlog_ref_counts.meta": {
        "bytes": 156,
        "sha256": "8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6"
    },
    "vlog_rid_watermark.json": {
        "bytes": 357,
        "sha256": "a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd"
    },
    "vlog_seg_ledger.meta": {
        "bytes": 208,
        "sha256": "a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9"
    }
}
DB_DIRS = [
    "column_assets",
    "leaf_vlog",
    "value_vlog",
    "wal"
]
INDEX = (262144, "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931")
SLOT_PINS = (
    (0, 5, "15feec18b632c0ac6121bbe6f9c83515afe9fd95f667271d50d9a41611bd5607"),
    (1, 11, "3861fb9831971399b186e29226aff8c0ff75b4926370cc9ef1c7e9cf6754b523"),
)
ORIGINAL_SOURCE = {
    "readonly/readonly.go": [
        28688,
        "8d2b6110f98e4edb55a2738f88da854d61927257",
        "3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"
    ],
    "engine/page/page.go": [
        11054,
        "fa4c8cffe1867a3d27013114be62233a4c87cce7",
        "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"
    ],
    "engine/page/durable_meta_v1.go": [
        4649,
        "fe9f182c629a283a81e75a254c4943c6be93ae37",
        "7e1de9a6d2098d192332d0600cbbd42753522a3a78a205dd7eccc9d8bf993de2"
    ]
}
FIXTURE_SOURCE = {
    "readonly/zz_go2rust_root_record_probe.go": [
        3134,
        "de2a433afbd6c569b73c70c2c54343dc93014a92",
        "ced0cf869eab135422de3389361f179b4f6e7b865a6c668c16fb5361ab5322c1"
    ],
    "cmd/page_root_record_probe/main.go": [
        270,
        "9fc66859f9ef1688d18f02d0b309c04d8b36e5b5",
        "3527d69f7551dfdaaeaaf5866260f96fa275320863612b30c0c7b3aba69fdf54"
    ]
}
SELECTOR = "./cmd/page_root_record_probe"
MAIN = "treedb.dev/cmd/page_root_record_probe"
_PHASE, _PROOF, _ORACLE_LAUNCHED = "prerequisite", None, False


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def load_exact(path, digest, name):
    import hashlib
    req(path.is_absolute() and path == path.resolve(strict=True)
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact helper")
    body = path.read_bytes()
    req(hashlib.sha256(body).hexdigest() == digest, "different exact helper: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(body, str(path), "exec"), obj.__dict__)
    return obj


def archive_rows(nd, z, count, expanded):
    found = {}
    total = 0
    for entry in z.infolist():
        name = entry.filename
        nd.rel(name)
        req(not entry.is_dir() and name not in found and not entry.flag_bits & 1
            and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG)
            and 0 <= entry.file_size <= nd.LIMIT, "different retained regular artifact member")
        found[name] = entry
        total += entry.file_size
        req(total <= expanded, "different retained artifact expanded bound")
    req(len(found) == count and total == expanded, "different exact retained member census")
    return found


def take(nd, c, z, rows, name, pin):
    req(name in rows and rows[name].file_size == pin[0], "different exact retained member size: " + name)
    raw = c.archive_member_bytes(z, rows[name])
    req(len(raw) == pin[0] and nd.sha(raw) == pin[1], "different exact retained member: " + name)
    return raw


def physical_dirs(root):
    return sorted(path.relative_to(root).as_posix() for path in root.rglob("*")
                  if path.is_dir() and not path.is_symlink())


def freeze_inputs(nd, c, historical, meta_checker, writer_path, meta_path, proof):
    freeze = proof / "freeze"
    compact = freeze / "frozen-writer-custody"
    compact.mkdir(parents=True)
    database = compact / "database"
    database.mkdir()
    for name in DB_DIRS:
        (database / nd.rel(name)).mkdir()
    # The exact whole previous artifact and every actual H physical member
    # are checked before any compact file is staged. Never restore the old
    # Go writer executable, and never pass the reference map to the oracle.
    with zipfile.ZipFile(io.BytesIO(nd.raw(writer_path, *WRITER_ARTIFACT))) as z:
        rows = archive_rows(nd, z, 59, 50749815)
        req(set(rows) == set(WRITER_MEMBERS), "different actual previous writer roster")
        for name, pin in WRITER_MEMBERS.items():
            take(nd, c, z, rows, name, pin)
        frozen_raw = take(nd, c, z, rows, "FROZEN-ORIGINAL-597.json", WRITER_MEMBERS["FROZEN-ORIGINAL-597.json"])
        frozen = nd.object_json(frozen_raw)
        req(frozen["schema"] == "treedb-original-597-frozen-writer/v1"
            and frozen["original_commit"] == nd.ORIGINAL_COMMIT and frozen["original_tree"] == nd.ORIGINAL_TREE
            and frozen["actual_database"] == DB_FILES and frozen["actual_database_directories"] == DB_DIRS
            and frozen["one_targeted_native_writer"] is True and frozen["native_reader_execution"] is False
            and frozen["new_module_acquisition"] is False,
            "different original frozen writer authority")
        nd.emit(compact / "FROZEN-ORIGINAL-597.json", frozen_raw)
        for name in ("expected-reference.tsv", "WRITER-SOURCE.json"):
            nd.emit(compact / name, take(nd, c, z, rows, name, WRITER_MEMBERS[name]))
        req(historical.reference_rows(nd.raw(compact / "expected-reference.tsv")) == frozen["live_key_census"],
            "different original live-only writer reference census")
        for name, pin in DB_FILES.items():
            nd.emit(database / nd.rel(name), take(nd, c, z, rows, "database/" + name, (pin["bytes"], pin["sha256"])))
        req(nd.census(database) == DB_FILES and physical_dirs(database) == DB_DIRS,
            "different complete frozen original database, including empty directories")
    index = nd.raw(database / "index.db", *INDEX)
    prior_dir = freeze / "prior-meta"
    prior_dir.mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.raw(meta_path, *META_ARTIFACT))) as z:
        rows = archive_rows(nd, z, 2200, 63141097)
        for name, pin in META_MEMBERS.items():
            nd.emit(prior_dir / nd.rel(name), take(nd, c, z, rows, name, pin))
    meta = nd.object_json(nd.raw(prior_dir / "META-NATIVE-BASELINE.json"))
    mf = nd.object_json(nd.raw(prior_dir / "freeze/META-INPUT-FREEZE.json"))
    req(meta["schema"] == "treedb-original597-native-meta-baseline/v1"
        and meta["native_oracle_run_count"] == 1 and meta["selected_root_claim"] is False
        and meta["database_open"] is False and meta["node_traversal"] is False
        and mf["original_index"]["bytes"] == INDEX[0] and mf["original_index"]["sha256"] == INDEX[1]
        and nd.raw(prior_dir / "freeze/prior-frozen-original-597.json") == frozen_raw
        and nd.raw(prior_dir / "reader-proof/native-reference.stdout") == b"",
        "different same-writer prior native Meta authority")
    prior_stderr = nd.raw(prior_dir / "reader-proof/native-reference.stderr")
    status = nd.object_json(nd.raw(prior_dir / "reader-proof/process.status.json"))
    req(status["exit"] == 0 and status["stdout_sha256"] == nd.sha(b"")
        and status["stderr_sha256"] == nd.sha(prior_stderr), "different actual prior native Meta process")
    actual_slots = []
    for slot, record_id, digest in SLOT_PINS:
        raw = index[slot*4096:(slot+1)*4096]
        req(len(raw) == 4096 and nd.sha(raw) == digest
            and raw == nd.raw(prior_dir / f"freeze/meta-slot-{slot}.bin"),
            "different physical prior Meta slice")
        actual_slots.append(raw)
    previous = meta_checker.verify(actual_slots[0], actual_slots[1], prior_stderr)
    req(previous == nd.object_json(nd.raw(prior_dir / "META-NATIVE-TRANSCRIPT-PROOF.json"))
        and previous["decoded_slots"] == 2 and previous["root_selected"] is False
        and previous["root_record_validated"] is False,
        "different actual prior independently authenticated durable Meta transcript")
    record_rows = []
    for (slot, record_id, _), actual in zip(SLOT_PINS, previous["slots"]):
        req(actual["status"] == "durable" and actual["fields"]["root_record_page_id"] == record_id
            and 2 <= record_id < len(index)//4096, "different prior decoded candidate page identity")
        offset = record_id*4096
        raw = index[offset:offset+4096]
        req(len(raw) == 4096, "different actual candidate page physical extent")
        file = f"candidate-slot-{slot}-record-{record_id}.bin"
        nd.emit(freeze / file, raw)
        record_rows.append({"meta_slot":slot,"record_page_id":record_id,"index_offset":offset,
                            "file":file,"bytes":len(raw),"sha256":nd.sha(raw)})
    # Native process gets exactly one immutable index file in its cwd.
    # The compact full database and writer reference remain elsewhere.
    run_root = proof / "oracle-input"
    run_root.mkdir()
    nd.emit(run_root / "index.db", index)
    nd.emit_json(freeze / "ROOT-RECORD-INPUT-FREEZE.json",{
        "schema":"treedb-original597-root-record-candidate-input/v1",
        "writer_artifact":nd.record(writer_path),"meta_artifact":nd.record(meta_path),
        "original_index":nd.record(run_root/"index.db"),"physical_page_count":len(index)//4096,
        "candidate_pages":record_rows,"full_database_custody":DB_FILES,"database_directories":DB_DIRS,
        "writer_reference_separate":nd.record(compact/"expected-reference.tsv"),
        "prior_native_meta_transcript":nd.record(prior_dir/"reader-proof/native-reference.stderr"),
        "selected_root_claim":False,"root_record_accepted_before_native":False,
        "database_open":False,"native_writer_reexecution":False})
    nd.readonly(freeze)
    nd.readonly(run_root)
    return freeze, run_root, index, prior_stderr, meta, nd.census(freeze), nd.census(run_root)


def main():
    global _PHASE, _PROOF, _ORACLE_LAUNCHED
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","latest-artifact","eight-artifact","preseed-artifact",
                 "writer-artifact","meta-artifact","evidence"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned native host")
    repo, proof = a.repository, a.evidence
    tools=repo/"scripts/verify"
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",WRITER_HELPER_SHA,"original_writer_custody_only")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",REPLAY_SHA,"original_source_restore_only")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",NATIVE_SHA,"native_reader_helpers")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_retained_restore")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"prior_eight_source_checks_only")
    meta_checker=nd.module(tools/"verify-treedb-page-meta-native-transcript.py",META_CHECKER_SHA,"prior_meta_checker")
    checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",RECORD_CHECKER_SHA,"actual_record_checker")
    nd.directory(repo)
    req(proof.is_absolute() and proof.parent==proof.parent.resolve(strict=True)
        and not os.path.lexists(proof) and repo not in proof.parents,"nonexclusive actual root-record evidence")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    _PHASE="authenticate_same_frozen_index_and_two_prior_meta_candidates"
    freeze, run_root, index, prior_stderr, prior_meta, freeze_census, run_census=freeze_inputs(
        nd,c,historical,meta_checker,a.writer_artifact,a.meta_artifact,proof)

    _PHASE="restore_exact_prior_original_source_and_eleven_cache_no_acquisition"
    root, original_files, modes, selector, retained8, _, prior=replay.restore_source(
        nd,c,writer,eight,a.eight_artifact,proof)
    one_cache, actual_cache_files, old_list, one=historical.restore_latest(nd,c,replay,a.latest_artifact,proof)
    restore.ARTIFACT_ID,restore.SOURCE_RUN,restore.SOURCE_HEAD=nd.ARTIFACT_ID,nd.SOURCE_RUN,nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES,restore.ARTIFACT_SHA256,restore.ARTIFACT_MEMBERS=nd.ARTIFACT_BYTES,nd.ARTIFACT_SHA,nd.ARTIFACT_MEMBERS
    old=proof/"old-custody"
    restore.restore(types.SimpleNamespace(artifact=a.preseed_artifact,original=root,out=old),c)
    goroot,old_cache=old/"toolchain/go",old/"preseed/modcache"
    go=goroot/"bin/go"
    go_pin=nd.record(go)
    nd.readonly(goroot,allow_authenticated_toolchain_links=True)
    for path in (old_cache,retained8,one_cache):
        nd.readonly(path)
    combined=proof/"combined-modcache"
    cache_files=replay.cache_union(nd,(old_cache,retained8,one_cache),combined)
    req(cache_files==actual_cache_files and len(cache_files)==3290,"different physical eleven-module source cache projection")
    sums,pins=c.module_sums(root),tuple(c.KNOWN_CACHE_MODULES)+tuple(eight.MISSING)+(replay.ONE_PIN,)
    req(len(pins)==11 and len({p[:2] for p in pins})==11 and selector=="treedb.dev","different exact retained original scope")
    def checked_modules():
        return [c.check_cached_module({"Path":path,"Version":version,"Sum":module_sum,
            "GoModSum":mod_sum,"Dir":str(combined/(c.escape_module(path)+"@"+c.escape_module(version)))},
            combined,sums) for path,version,module_sum,mod_sum in pins]
    checked=checked_modules()
    nd.readonly(combined)
    # The shared exact snapshot routine is unchanged. Its ordinary owner
    # census receives the actual eleven already authenticated module pins,
    # not a permissive module/registry rule or new download.
    scope=types.SimpleNamespace(decode_rows=c.decode_rows,KNOWN_CACHE_MODULES=pins)
    for name in ("home","tmp","gopath","gocache","native-selected-content","metadata-tool","metadata-cache","metadata-gopath"):
        (proof/name).mkdir()
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(proof/"home"),
         "TMPDIR":str(proof/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(proof/"gopath"),"GOMODCACHE":str(combined),
         "GOCACHE":str(proof/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
         "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off",
         "GODEBUG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
         "GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
    _PHASE="exact_retained_original_private_decoder_and_authored_observer"
    anchors={}
    for name,(size,git,digest) in ORIGINAL_SOURCE.items():
        raw=nd.raw(root/nd.rel(name),size,digest)
        req(nd.git_blob(raw)==git,"different actual original source blob: "+name)
        anchors[name]={"bytes":size,"git":git,"sha256":digest}
    raw=nd.raw(root/"readonly/readonly.go")
    req(nd.sha(raw[20613:23768])=="b79cd2b81dab51d49c576335e39482445c7fd660d1648c1d729ba60cb4a81298"
        and nd.sha(raw[23770:23879])=="fd2702e4da04d1b575d04de35e25daee164b11055c7217f22ceb8014a1b019f5",
        "different exact original private decoder/helper source")
    for name,pin in prior_meta["source_census"].items():
        if name.startswith("cmd/"):
            continue
        req(original_files.get(name)==pin and nd.sha(nd.raw(root/nd.rel(name)))==pin["sha256"],
            "different original prior Meta/page source: "+name)
    expected=dict(original_files)
    assets=repo/"testdata/typed_ir/treedb_page_root_record_native"
    for name,(size,git,digest) in FIXTURE_SOURCE.items():
        dest=root/nd.rel(name)
        req(not os.path.lexists(dest),"authored observer collides with original source")
        nd.pinned_asset(assets,name,(size,git,digest),dest)
        nd.emit(proof/"authored-source"/nd.rel(name),nd.raw(dest))
        expected[name]={"bytes":size,"sha256":digest}
    req(nd.census(root)==expected,"original tracked source changed beyond two exact new observer files")
    replay.check_source_modes(root,modes)
    nd.readonly(root)
    nd.emit_json(proof/"ACTUAL-ROOT-RECORD-SOURCE-ANCHORS.json",{
        "original":anchors,"decoder":{"file":"readonly/readonly.go","start":20613,"end":23768,
            "sha256":"b79cd2b81dab51d49c576335e39482445c7fd660d1648c1d729ba60cb4a81298"},
        "original_source_census_sha256":replay.SOURCE_INDEX[1],
        "authored_added_files":{name:expected[name] for name in FIXTURE_SOURCE},
        "upstream_files_modified":False})
    reader_proof=proof/"reader-proof"
    reader_proof.mkdir()
    _PHASE="actual_cache_only_ordinary_root_record_native_selection"
    profile=nd.effective(reader_proof,"go-env-before",go,root,env)
    req(nd.command(reader_proof,"go-version",[go,"version"],root,env)[0]==b"go version go1.26.3 linux/amd64\n",
        "different exact retained Go")
    argv=[go,"list","-mod=readonly","-deps","-export","-compiled","-json",SELECTOR]
    listed_before=nd.command(reader_proof,"selection-before",argv,root,env,timeout=600)[0]
    before=nd.snapshot(proof,scope,listed_before,root,SELECTOR,env)
    req(before["main"]==MAIN,"different actual ordinary root-record command")
    packages={row["path"]:row for row in before["packages"]}
    req("treedb.dev/readonly" in packages and "treedb.dev/internal/pager" in packages
        and "treedb.dev/engine/page" in packages
        and "zz_go2rust_root_record_probe.go" in packages["treedb.dev/readonly"]["go_files"]
        and "readonly.go" in packages["treedb.dev/readonly"]["go_files"],
        "different actual original selected private decoder/pager source owners")
    _PHASE="build_one_actual_native_root_record_candidate_oracle"
    exe=reader_proof/"native.bin"
    nd.command(reader_proof,"build",[go,"build","-p=2","-mod=readonly","-o",exe,SELECTOR],root,env,timeout=600)
    binary=nd.record(exe)
    nd.command(reader_proof,"native-buildinfo",[go,"version","-m",exe],root,env)
    listed=nd.command(reader_proof,"selection",argv,root,env,timeout=600)[0]
    actual=nd.snapshot(proof,scope,listed,root,SELECTOR,env)
    req(actual==before and nd.census(root)==expected and nd.census(combined)==cache_files
        and checked_modules()==checked and nd.record(go)==go_pin,"actual native source/export/cache/toolchain drift")
    nd.emit_json(reader_proof/"source.json",actual)
    nd.emit_json(reader_proof/"build-receipt.json",{
        "schema":"treedb-root-record-native-build/v1","root":str(root),"selector":SELECTOR,
        "source_census":expected,"effective_go_profile":profile,"source_snapshot":nd.record(reader_proof/"source.json"),
        "selection":nd.record(reader_proof/"selection.stdout"),"binary":binary,"go":go_pin,
        "build_status":nd.record(reader_proof/"build.status.json"),"build_request":nd.record(reader_proof/"build.request.json"),
        "buildinfo":nd.record(reader_proof/"native-buildinfo.stdout")})
    _PHASE="execute_one_readonly_original_private_decoder_candidate_oracle"
    run_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    def check_inputs():
        req(nd.census(freeze)==freeze_census and nd.census(run_root)==run_census
            and nd.raw(run_root/"index.db",*INDEX)==index
            and physical_dirs(freeze/"frozen-writer-custody/database")==DB_DIRS,
            "actual immutable candidate or complete writer custody changed")
    check_inputs()
    _ORACLE_LAUNCHED=True
    try:
        stdout,stderr=nd.command(reader_proof,"process",[exe],run_root,run_env,timeout=60,silent=False)
    finally:
        check_inputs()
    nd.emit(reader_proof/"native-reference.stdout",stdout)
    nd.emit(reader_proof/"native-reference.stderr",stderr)
    _PHASE="independent_actual_root_record_candidate_transcript"
    req(stdout==b"" and 0<len(stderr)<=65536 and stderr.endswith(b"\n"),"different bounded actual native candidate transcript")
    checked_record=checker.verify(index,prior_stderr,stdout,stderr)
    req(checked_record["schema"]=="treedb-original597-native-root-record-transcript-proof/v1"
        and checked_record["actual_complete_transcript_equal"] is True and checked_record["decoded_meta_slots"]==2
        and checked_record["accepted_record_candidates"] in (1,2) and checked_record["pager_closed"] is True
        and checked_record["selected_root_claim"] is False and checked_record["root_closure_validation"] is False
        and checked_record["database_open_claim"] is False and checked_record["node_traversal"] is False,
        "different independent actual candidate-only native proof")
    nd.emit_json(proof/"ROOT-RECORD-NATIVE-TRANSCRIPT-PROOF.json",checked_record)
    req(nd.record(exe)==binary and nd.census(root)==expected and nd.census(combined)==cache_files
        and nd.snapshot(proof,scope,listed,root,SELECTOR,env)==actual
        and nd.effective(reader_proof,"go-env-after",go,root,env)==profile,
        "actual native command source/profile/custody changed")
    nd.emit_json(reader_proof/"process-receipt.json",{
        "schema":"treedb-root-record-native-process/v1","binary":binary,"root":str(root),
        "process_cwd":str(run_root),"effective_go_profile":profile,"process_environment":run_env,
        "input_freeze":nd.record(freeze/"ROOT-RECORD-INPUT-FREEZE.json"),
        "process_request":nd.record(reader_proof/"process.request.json"),"process_status":nd.record(reader_proof/"process.status.json"),
        "stdout":nd.record(reader_proof/"process.stdout"),"stderr":nd.record(reader_proof/"process.stderr"),
        "source_census":expected,"exit":0})
    _PHASE="same_actual_executable_linked_native_metadata"
    source=nd.raw(repo/"internal/compiler/typed_ir_native_linked_init_elf.go",digest=nd.ELF_SOURCE_SHA)
    req(source.count(b"package compiler\n")==1 and source.startswith(b"package compiler\n"),"different exact original pure ELF parser")
    standalone=proof/"metadata-tool/linked.go"
    main_go=proof/"metadata-tool/main.go"
    derived=source.replace(b"package compiler\n",b"package main\n",1)
    req(nd.sha(derived)==nd.DERIVED_ELF_SHA,"different exact standalone pure ELF parser")
    nd.emit(standalone,derived)
    nd.emit(main_go,nd.raw(repo/"testdata/typed_ir/treedb_page_wire_native/native-init-metadata/main.go",digest=nd.ELF_MAIN_SHA))
    tool_env=dict(env,GO111MODULE="off",GOCACHE=str(proof/"metadata-cache"),GOPATH=str(proof/"metadata-gopath"))
    inspector=proof/"metadata-tool/inspect"
    nd.command(proof,"metadata-build",[go,"build","-buildvcs=false","-o",inspector,standalone,main_go],proof/"metadata-tool",tool_env)
    inspector_pin=nd.record(inspector)
    linked_raw=nd.command(reader_proof,"linked-native-init",[inspector,exe,MAIN],proof/"metadata-tool",tool_env,timeout=60)[0]
    linked=nd.object_json(linked_raw)
    req(linked["binary_sha256"]==binary["sha256"] and linked["binary_bytes"]==binary["bytes"]
        and linked["build_path"]==MAIN and linked["go_version"]=="go1.26.3"
        and nd.record(exe)==binary and nd.record(inspector)==inspector_pin,
        "pure linked metadata did not inspect same actual native root-record executable")
    spec={"schema":"treedb-root-record-native-artifact/v1","main_package":MAIN,"process_cwd":str(run_root),
          "input_freeze_sha256":nd.record(freeze/"ROOT-RECORD-INPUT-FREEZE.json")["sha256"]}
    for key,name in (("selection","selection.stdout"),("source","source.json"),("binary","native.bin"),
                     ("build_receipt","build-receipt.json"),("process_receipt","process-receipt.json"),
                     ("linked_metadata","linked-native-init.stdout")):
        spec[key+"_file"]=name
        spec[key+"_sha256"]=nd.record(reader_proof/name)["sha256"]
    nd.emit_json(reader_proof/"native-artifact.json",spec)
    check_inputs()
    replay.check_source_modes(root,modes)
    req(nd.census(root)==expected and nd.census(combined)==cache_files and checked_modules()==checked
        and nd.record(go)==go_pin and nd.raw(a.writer_artifact,*WRITER_ARTIFACT) and nd.raw(a.meta_artifact,*META_ARTIFACT),
        "actual original source, toolchain, module cache or retained oracle inputs changed")
    nd.emit_json(proof/"ROOT-RECORD-NATIVE-BASELINE.json",{
        "schema":"treedb-original597-native-root-record-candidates/v1",
        "original_commit":nd.ORIGINAL_COMMIT,"original_tree":nd.ORIGINAL_TREE,
        "prior_writer_artifact":nd.record(a.writer_artifact),"prior_meta_artifact":nd.record(a.meta_artifact),
        "input_freeze":nd.record(freeze/"ROOT-RECORD-INPUT-FREEZE.json"),"native_oracle":binary,
        "native_manifest":nd.record(reader_proof/"native-artifact.json"),
        "linked_metadata":nd.record(reader_proof/"linked-native-init.stdout"),
        "native_stdout":nd.record(reader_proof/"native-reference.stdout"),"native_stderr":nd.record(reader_proof/"native-reference.stderr"),
        "independent_transcript":nd.record(proof/"ROOT-RECORD-NATIVE-TRANSCRIPT-PROOF.json"),
        "selected_rows":len(actual["packages"]),"native_oracle_run_count":1,
        "native_writer_reexecution":False,"prior_native_meta_reexecution":False,"database_open":False,
        "node_traversal":False,"selected_root_claim":False,"root_closure_validation":False,
        "startup_effect_authority":False,"rust_translation":False,"new_original_checkout":False,"new_dependency_acquisition":False})


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,
            zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        stop={"schema":"treedb-original597-native-root-record-candidates/stop-v1","phase":_PHASE,
              "reason":str(exc),"native_oracle_launch_attempted":_ORACLE_LAUNCHED,
              "native_writer_reexecution":False,"prior_native_meta_reexecution":False,"database_open":False,
              "node_traversal":False,"selected_root_claim":False,"rust_translation":False,
              "new_original_checkout":False,"new_dependency_acquisition":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as file:
                json.dump(stop,file,sort_keys=True,indent=2)
                file.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
