#!/usr/bin/env python3
"""Purely rejoin the one actual retained positive original V1 manifest run.

This verifier reads the exact historical archive and current unchanged
authored observer/checker source. It never extracts or executes the old
native binary, toolchain, compiler, Go application, generated Rust or any
archived code. It invokes only the exact pinned pure original Python
source/transcript checker against inert retained bytes. No provider grant,
source acquisition, DB.Open, selected root or new native observation.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import stat
import types
import zipfile

P = "tree-db-v1-manifest-native-proof/"
R = P + "reader-proof/"
CONTENT = P + "native-selected-content/"
ASSETS = "testdata/typed_ir/treedb_page_manifest_native/"
LEDGER = ASSETS + "proof/actual-891-native-positive-members.json"
ARTIFACT_ID = 17811071781
ACTUAL_RUN = 51690224008
ACTUAL_JOB = 159786586783
ACTUAL_HEAD = "551d01e21da3264fe8094009d4cf4e940433b34b"
ACTUAL_TREE = "768dc1a5d48c03b23a26d40f88bf2afbc48d8495"
ARTIFACT_BYTES = 43549542
ARTIFACT_SHA = "bcee5426c7f7378cdbd734d87335b836498ef26449525c759f7cf484771c3b30"
H_PROOF_SHA = "e8619b323f7a62c47dc8f95a02aecd0e6918a6e370c431d62ed175b5c4dd1a1e"
LEDGER_BYTES = 17332
LEDGER_SHA = "400635c38914b10e1f1abc90254be6b16cb91d178521f3397dfb5bebd1699358"
NONCONTENT_COUNT = 101
NONCONTENT_EXPANDED = 51327665
CONTENT_COUNT = 3063
CONTENT_CENSUS_SHA = "d37d12bfbcdfe6a7cbca34451341779f8226d83409fda659569b078bbdc7473d"
SOURCE_SHA = "5dfc52f45cf79f8c7d50b3105c238ed7566a0d66b02c059dac3701e7895bff1c"
CANDIDATE_SHA = "004d23ef63a03d5cf28af5441a74d79b824cd81b8e37f6eb8821129d75c00fe4"
NATIVE_SHA = "2b506c05fb0832bae172677b2493f28b102b33b800ba2694ced7c30b3fbcb0c1"
STDERR_SHA = "6c4a49eaa98ca46bd023f7846d8cf5979bd58ab3fbd8c4ad1b9043d0cd238c4d"
EMPTY_SHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
ORIGINAL_COMMIT = "2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
MAIN = "treedb.dev/cmd/page_manifest_probe"
HISTORICAL_ROOT = PurePosixPath("/home/runner/work/_temp/tree-db-v1-manifest-native-proof")
ORIGINAL_ROOT = PurePosixPath("/home/runner/work/_temp/tree-db-root-record-native-proof/original-source")
PROCESS_CWD = HISTORICAL_ROOT / "frozen-manifest-input"
CHECKER = ("scripts/verify/verify-treedb-v1-manifest-native-transcript.py",
           34783, "bf8f621eb53d3b18413e203347deb22ef8d4aab8a98ff245de9ad4288cc981da")
PRIOR_CHECKER = ("scripts/verify/verify-treedb-root-page-native-transcript.py",
                 19934, "aaa9ab72d4b14f83f11d3383077cc2725914a2bdbb0fbf3f1beba6e37865a738")
CAPTURE = ("scripts/verify/capture-treedb-v1-dependency-manifest-native-baseline.py",
           33978, "c784aa36ed3f35b335fd2b836cc1df11696abbc7f5f6fdf9c52112c6910f0e5f")
ORIGINAL = {
    "readonly/readonly.go": (28688, "3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"),
    "readonly/vlog.go": (24121, "f6fa247c3c138cbadac8094d30597d305b487608655afffa7838719c58372b40"),
    "engine/page/page.go": (11054, "912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
    "engine/page/value_log.go": (513, "5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03"),
}
AUTHORED = {
    "cmd/page_manifest_probe/main.go": (234, "0d99ef6870ffe2674435120e37a89ce07cd6915d94aee0f04fb2f54f7bb0f590"),
    "readonly/zz_go2rust_manifest_v1_probe.go": (3873, "111930b5c51d4e6d83bf5d347c17b10112f5343a8295f6505e9b9c294a11e27f"),
}
FROZEN = {
    "index.db": (262144, "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"),
    "leaf_vlog/manifest.durable.0000000000000001.json": (343, "fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5"),
    "leaf_vlog/manifest.durable.0000000000000002.json": (391, "3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4"),
    "leaf_vlog/value-l255-000001.log": (12049, "fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"),
    "value_vlog/value-l0-000001.log": (62650, "2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"),
}
ROLE_GROUPS = (
    ("go", "GoFiles"), ("ignored_go", "IgnoredGoFiles"), ("assembly", "SFiles"),
    ("header", "HFiles"), ("c", "CFiles"), ("cxx", "CXXFiles"), ("objc", "MFiles"),
    ("fortran", "FFiles"), ("swig", "SwigFiles"), ("swigcxx", "SwigCXXFiles"),
    ("syso", "SysoFiles"), ("embed", "EmbedFiles"), ("ignored_other", "IgnoredOtherFiles"),
)


def req(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def digest_ok(value):
    return isinstance(value, str) and len(value) == 64 and all(c in "0123456789abcdef" for c in value)


def unique_json(pairs):
    result = {}
    for key, value in pairs:
        req(key not in result, "duplicate retained JSON key")
        result[key] = value
    return result


def doc(raw):
    return json.loads(raw, object_pairs_hook=unique_json)


def obj(raw):
    result = doc(raw)
    req(isinstance(result, dict), "different retained JSON object")
    return result


def raw_file(path, size, expected):
    req(path.is_absolute() and path.resolve(strict=True) == path
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical retained proof file")
    data = path.read_bytes()
    req(len(data) == size and sha(data) == expected, "different exact retained proof/source bytes: " + str(path))
    return data


def pin_record(data):
    return {"bytes": len(data), "sha256": sha(data)}


def historical_record(data, path):
    return {"path": str(path), **pin_record(data)}


def safe_rel(name):
    req(isinstance(name, str) and name and not name.startswith("/")
        and "\\" not in name and "\x00" not in name
        and all(x not in ("", ".", "..") for x in name.split("/")),
        "noncanonical retained relative path")
    return name


def absolute_posix(path):
    req(isinstance(path, str) and path.startswith("/") and path == str(PurePosixPath(path))
        and ".." not in PurePosixPath(path).parts and "\\" not in path and "\x00" not in path,
        "noncanonical actual historical source path")
    return PurePosixPath(path)


def load_exact_module(repository, pin, name):
    rel, size, digest = pin
    path = repository / rel
    raw = raw_file(path, size, digest)
    mod = types.ModuleType(name)
    mod.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), mod.__dict__)
    return mod


def load_pins(repository):
    rows = doc(raw_file(repository / LEDGER, LEDGER_BYTES, LEDGER_SHA))
    req(isinstance(rows, list) and len(rows) == NONCONTENT_COUNT, "different retained noncontent ledger")
    pins = {}
    for row in rows:
        req(isinstance(row, list) and len(row) == 4, "different retained physical member row")
        name, size, digest, mode = row
        req(name == safe_rel(name) and name not in pins and not name.startswith(CONTENT)
            and (name.startswith(P) or name == "tree-db-root-record-native-proof/LICENSE-TreeDB")
            and type(size) is int and 0 <= size <= 128 * 1024 * 1024
            and digest_ok(digest) and mode in ("0o100444", "0o100644", "0o100755"),
            "different exact historical noncontent member pin")
        pins[name] = (size, digest, mode)
    req(sum(pin[0] for pin in pins.values()) == NONCONTENT_EXPANDED,
        "different historical noncontent expanded length")
    return pins


def read_retained_archive(artifact, pins):
    # Use precisely the authenticated outer bytes throughout. Never
    # extract anything (including native/metadata tool executables).
    outer = raw_file(artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    needed_content = {digest for _, digest in list(ORIGINAL.values()) + list(AUTHORED.values())}
    files = {}
    content_sizes = {}
    source_bytes = {}
    seen = set()
    directories = set()
    expanded = 0
    content_expanded = 0
    with zipfile.ZipFile(io.BytesIO(outer)) as archive:
        infos = archive.infolist()
        req(len(infos) <= NONCONTENT_COUNT + CONTENT_COUNT + 10000,
            "different retained ZIP member bound")
        for info in infos:
            name = info.filename
            req(info.orig_filename == name and name not in seen and not (info.flag_bits & 1),
                "duplicate or different exact retained ZIP member")
            seen.add(name)
            mode = info.external_attr >> 16
            if info.is_dir():
                path = safe_rel(name[:-1])
                req(name == path + "/" and stat.S_IFMT(mode) in (0, stat.S_IFDIR)
                    and info.file_size == 0 and (path == P[:-1] or path.startswith(P)
                        or path == "tree-db-root-record-native-proof"),
                    "different retained directory entry")
                directories.add(path)
                continue
            req(name == safe_rel(name) and stat.S_IFMT(mode) == stat.S_IFREG,
                "different exact regular retained member")
            if name.startswith(CONTENT):
                address = name[len(CONTENT):]
                req(digest_ok(address) and address not in content_sizes
                    and 0 <= info.file_size <= 256 * 1024 * 1024,
                    "different historical content address or size")
                h = hashlib.sha256()
                size = 0
                chunks = []
                with archive.open(info) as stream:
                    while True:
                        chunk = stream.read(1024 * 1024)
                        if not chunk:
                            break
                        size += len(chunk)
                        req(size <= info.file_size, "different physical content extent")
                        h.update(chunk)
                        if address in needed_content:
                            chunks.append(chunk)
                req(size == info.file_size and h.hexdigest() == address,
                    "different actual retained source content bytes")
                content_sizes[address] = size
                content_expanded += size
                req(content_expanded <= 1024 * 1024 * 1024, "different retained source expanded bound")
                if address in needed_content:
                    source_bytes[address] = b"".join(chunks)
            else:
                req(name in pins and name not in files, "unexpected historical noncontent member")
                size, digest, wanted_mode = pins[name]
                req(info.file_size == size and oct(mode) == wanted_mode,
                    "different historical noncontent size/mode")
                raw = archive.read(info)
                req(len(raw) == size and sha(raw) == digest,
                    "different retained physical noncontent member: " + name)
                files[name] = raw
                expanded += size
                req(expanded <= NONCONTENT_EXPANDED, "different retained noncontent expanded bound")
    req(set(files) == set(pins) and expanded == NONCONTENT_EXPANDED
        and len(content_sizes) == CONTENT_COUNT and set(source_bytes) == needed_content,
        "different complete exact retained roster")
    req(not directories.intersection(set(files)) and not directories.intersection(
        CONTENT + address for address in content_sizes), "different retained file/directory identities")
    census = json.dumps(sorted([[address, size] for address, size in content_sizes.items()]),
                        separators=(",", ":")).encode("ascii")
    req(sha(census) == CONTENT_CENSUS_SHA, "different exact complete retained content census")
    return files, content_sizes, source_bytes, len(directories), content_expanded


def json_list_rows(raw):
    decoder = json.JSONDecoder(object_pairs_hook=unique_json)
    text = raw.decode("utf-8")
    rows = []
    pos = 0
    while pos < len(text):
        while pos < len(text) and text[pos].isspace():
            pos += 1
        if pos == len(text):
            break
        row, end = decoder.raw_decode(text, pos)
        req(isinstance(row, dict) and end > pos, "different actual selected go-list row")
        rows.append(row)
        pos = end
    return rows


def source_names(directory, names, compiled=False):
    out = []
    for name in names:
        path = PurePosixPath(name)
        if path.is_absolute():
            req(compiled and absolute_posix(name).parent == directory,
                "different actual compiled physical source path")
            name = path.name
        out.append(safe_rel(name))
    req(len(set(out)) == len(out), "duplicate actual selected source filename")
    return out


def rejoin_source_rows(files, sizes):
    snapshot = obj(files[R + "source.json"])
    rows = snapshot["packages"]
    req(snapshot["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
        and snapshot["main"] == MAIN and absolute_posix(snapshot["root"]) == ORIGINAL_ROOT
        and isinstance(rows, list) and len(rows) == 168
        and sha(files[R + "source.json"]) == SOURCE_SHA, "different actual selected source snapshot")
    owners = {row["path"]: row for row in rows}
    req(len(owners) == len(rows) and MAIN in owners, "different actual selected source owner roster")
    all_content = set()
    exports = 0
    for row in rows:
        directory = absolute_posix(row["dir"])
        actual = {}
        for member in row["files"]:
            name = safe_rel(member["name"])
            address = member["sha256"]
            req(name not in actual and digest_ok(address) and address in sizes
                and type(member["bytes"]) is int and sizes[address] == member["bytes"]
                and absolute_posix(member["physical"]) == directory / name,
                "different actual selected physical source member")
            actual[name] = member
            all_content.add(address)
        req(row["go_files"] and set(row["go_files"]) ==
            {name for name, member in actual.items() if member["role"] == "go"},
            "different selected source file role roster")
        export = row["export_sha256"]
        if export:
            req(digest_ok(export) and export in sizes and row["export_path"]
                and absolute_posix(row["export_path"]), "missing actual retained selected export content")
            all_content.add(export)
            exports += 1
        else:
            req(not row["export_path"], "different empty actual selected export owner")
        req(len(set(row["imports"])) == len(row["imports"])
            and all(dep in owners for dep in row["imports"])
            and all(dep in owners for dep in row["import_map"].values()),
            "different actual selected direct import identities")
    req(all_content == set(sizes), "different actual complete source/export content membership")

    # Rejoin both actual native selected lists to the complete raw source
    # snapshot, not an earlier package census or current host files.
    for list_name in ("selection-before.stdout", "selection.stdout"):
        listed = json_list_rows(files[R + list_name])
        req([row["ImportPath"] for row in listed] == [row["path"] for row in rows],
            "different actual selected source row sequence")
        roots = [row for row in listed if not row.get("DepOnly", False)]
        req(len(roots) == 1 and roots[0]["ImportPath"] == MAIN and roots[0]["Name"] == "main",
            "different actual command root")
        for selected, row in zip(listed, rows):
            directory = absolute_posix(row["dir"])
            req(selected["Name"] == row["name"] and selected["Dir"] == row["dir"]
                and not selected.get("ForTest") and not selected.get("CgoFiles")
                and not selected.get("Error") and not selected.get("DepsErrors")
                and not selected.get("Incomplete")
                and bool(selected.get("Standard")) == bool(selected.get("Goroot")),
                "different actual selected native source profile")
            req(source_names(directory, selected.get("GoFiles", [])) == row["go_files"]
                and source_names(directory, selected.get("CompiledGoFiles", []), True) == row["compiled_go_files"],
                "different actual original selected Go file list")
            roles = {}
            for role, field in ROLE_GROUPS:
                for name in source_names(directory, selected.get(field, [])):
                    if role == "ignored_go" and name.endswith("_test.go"):
                        continue
                    req(name not in roles, "duplicate selected physical source role")
                    roles[name] = role
            req(roles == {member["name"]: member["role"] for member in row["files"]},
                "different actual selected physical source roles")
            imports = [selected.get("ImportMap", {}).get(i, i) for i in selected.get("Imports", [])]
            req(imports == row["imports"] and selected.get("ImportMap", {}) == row["import_map"]
                and selected.get("Export", "") == row["export_path"],
                "different actual selected import/export metadata")
            module = selected.get("Module")
            if selected.get("Standard"):
                req(module is None and not row["module_path"] and not row["module_version"]
                    and not row["module_sum"] and not row["go_mod_sum"] and row["go_version"] == "go1.26.3",
                    "different actual standard source module metadata")
            else:
                req(isinstance(module, dict) and not module.get("Replace")
                    and (module["Path"], module.get("Version", ""), module.get("Sum", ""),
                         module.get("GoModSum", ""), module["GoVersion"]) ==
                        (row["module_path"], row["module_version"], row["module_sum"],
                         row["go_mod_sum"], row["go_version"]),
                    "different actual selected module identity")
    candidate = obj(files[P + "CANDIDATES.json"])
    req(files[P + "actual-source-candidates.stdout"] == files[P + "CANDIDATES.json"]
        and sha(files[P + "CANDIDATES.json"]) == CANDIDATE_SHA
        and candidate["schema"] == "go2rust-dependency-capsules/native-selected-candidates-v1"
        and candidate["package_count"] == len(rows) and candidate["physical_content_count"] == len(sizes)
        and candidate["go_list_sha256"] == sha(files[R + "selection.stdout"])
        and candidate["source_snapshot_sha256"] == SOURCE_SHA
        and candidate["source_effect_authority"] is False and candidate["no_provider_grant"] is True
        and candidate["program_execution"] is False, "different actual retained source candidate no-grant inventory")
    return snapshot, owners, exports


def selected_local_file(owners, rel, pin, selected_bytes):
    parent, filename = str(PurePosixPath(rel).parent), PurePosixPath(rel).name
    owner = owners["treedb.dev/" + parent]
    rows = [member for member in owner["files"] if member["name"] == filename]
    req(len(rows) == 1 and rows[0]["role"] == "go" and
        (rows[0]["bytes"], rows[0]["sha256"]) == pin
        and rows[0]["physical"] == str(ORIGINAL_ROOT / rel)
        and filename in owner["go_files"] and filename in owner["compiled_go_files"],
        "different actual original/authored selected local source: " + rel)
    body = selected_bytes[pin[1]]
    req((len(body), sha(body)) == pin, "different actual retained selected local source bytes")
    return body


def rejoin_original_and_frozen(repository, files, owners, source_bytes):
    anchors = obj(files[P + "ACTUAL-MANIFEST-SOURCE-ANCHORS.json"])
    req(anchors["schema"] == "treedb-original597-manifest-source-anchors/v1"
        and anchors["original_upstream_files_modified"] is False
        and set(anchors["original"]) == set(ORIGINAL)
        and set(anchors["new_authored_additions"]) == set(AUTHORED)
        and set(anchors["removed_only_prior_authored_scratch"]) ==
            {"cmd/page_root_page_probe/main.go", "readonly/zz_go2rust_root_page_probe.go"},
        "different original native manifest source anchors")
    original = {}
    for name, pin in ORIGINAL.items():
        body = selected_local_file(owners, name, pin, source_bytes)
        req(anchors["original"][name] == historical_record(body, ORIGINAL_ROOT / name),
            "different original source anchor")
        original[name] = body
    for name, pin in AUTHORED.items():
        body = selected_local_file(owners, name, pin, source_bytes)
        req(body == files[P + "authored-source/" + name] ==
            raw_file(repository / ASSETS / name, *pin)
            and anchors["new_authored_additions"][name] == pin_record(body),
            "different actual current retained authored observer source")
    req("treedb.dev/cmd/page_root_page_probe" not in owners
        and not any(member["name"] == "zz_go2rust_root_page_probe.go"
                    for member in owners["treedb.dev/readonly"]["files"]),
        "different original selected scratch source boundary")
    freeze = obj(files[P + "MANIFEST-INPUT-FREEZE.json"])
    custody = obj(files[P + "FROZEN-WRITER-DATABASE-CUSTODY.json"])
    req(freeze["schema"] == "treedb-original597-v1-dependency-manifest-input-freeze/v1"
        and freeze["directories"] == ["leaf_vlog", "value_vlog"]
        and freeze["process_cwd"] == str(PROCESS_CWD)
        and freeze["prior_native_reexecuted"] is False and freeze["new_source_acquisition"] is False
        and freeze["selected_root_claim"] is False
        and custody["schema"] == "treedb-original597-v1-manifest-restored-writer-database/v1"
        and custody["native_reexecuted"] is False
        and set(freeze["files"]) == set(FROZEN), "different actual retained original frozen input")
    req(freeze["prior_candidate_observation"] == historical_record(
            files[P + "ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"],
            HISTORICAL_ROOT / "ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json")
        and freeze["prior_root_page_observation"] == historical_record(
            files[P + "ACTUAL-PRIOR-ROOT-PAGE-OBSERVATION.json"],
            HISTORICAL_ROOT / "ACTUAL-PRIOR-ROOT-PAGE-OBSERVATION.json")
        and freeze["restored_complete_writer_database"] == historical_record(
            files[P + "FROZEN-WRITER-DATABASE-CUSTODY.json"],
            HISTORICAL_ROOT / "FROZEN-WRITER-DATABASE-CUSTODY.json"),
        "different actual prior original candidate/writer evidence reference")
    frozen = {}
    for name, pin in FROZEN.items():
        body = files[P + "frozen-manifest-input/" + name]
        req((len(body), sha(body)) == pin and freeze["files"][name] == pin_record(body)
            and custody["complete_database"][name] == pin_record(body),
            "different actual frozen manifest cwd file")
        frozen[name] = body
    req(freeze["index"] == historical_record(frozen["index.db"], PROCESS_CWD / "index.db"),
        "different actual same immutable index reference")
    # The complete writer database is an earlier retained custody
    # receipt. This archive physically contains only the five inputs
    # needed by this original observer, not a new writer restore.
    return original, frozen, freeze


def rejoin_process(files, snapshot):
    for name in sorted(files):
        if not name.endswith(".status.json"):
            continue
        prefix = name[:-len(".status.json")]
        status = obj(files[name])
        req(status == {"exit": 0, "stdout_sha256": sha(files[prefix + ".stdout"]),
                       "stderr_sha256": sha(files[prefix + ".stderr"])}
            and prefix + ".request.json" in files, "different actual historical positive process status")
    stdout, stderr = files[R + "native-reference.stdout"], files[R + "native-reference.stderr"]
    status = obj(files[R + "process.status.json"])
    req(stdout == files[R + "process.stdout"] == b"" and stderr == files[R + "process.stderr"]
        and len(stderr) == 2548 and sha(stderr) == STDERR_SHA and status["exit"] == 0,
        "different exact retained original native process result")
    request = obj(files[R + "process.request.json"])
    req(request["argv"] == [str(HISTORICAL_ROOT / "reader-proof/native.bin")]
        and request["cwd"] == str(PROCESS_CWD), "different actual frozen native-only process request")
    native = obj(files[R + "native-artifact.json"])
    req(native["schema"] == "treedb-v1-manifest-native-artifact/v1" and native["main_package"] == MAIN
        and native["process_cwd"] == str(PROCESS_CWD)
        and native["input_freeze_sha256"] == sha(files[P + "MANIFEST-INPUT-FREEZE.json"]),
        "different retained original native artifact manifest")
    for role, name in (("selection", "selection.stdout"), ("source", "source.json"),
                       ("binary", "native.bin"), ("build_receipt", "build-receipt.json"),
                       ("process_receipt", "process-receipt.json"), ("linked_metadata", "linked-native-init.stdout")):
        req(native[role + "_file"] == name and native[role + "_sha256"] == sha(files[R + name]),
            "different actual retained native manifest linked bytes")
    req(native["binary_sha256"] == NATIVE_SHA and native["source_sha256"] == SOURCE_SHA,
        "different actual original native code/source identity")
    build = obj(files[R + "build-receipt.json"])
    run = obj(files[R + "process-receipt.json"])
    binary = historical_record(files[R + "native.bin"], HISTORICAL_ROOT / "reader-proof/native.bin")
    profile = obj(files[R + "go-env-before.stdout"])
    req(profile == obj(files[R + "go-env-after.stdout"]) == build["effective_go_profile"] == run["effective_go_profile"]
        and profile["GOVERSION"] == "go1.26.3" and profile["GOOS"] == "linux" and profile["GOARCH"] == "amd64"
        and profile["GOAMD64"] == "v1" and profile["CGO_ENABLED"] == "0"
        and profile["GOPROXY"] == "off" and profile["GOSUMDB"] == "off",
        "different actual retained native source/toolchain execution profile")
    req(build["schema"] == "treedb-v1-manifest-native-build/v1"
        and run["schema"] == "treedb-v1-manifest-native-process/v1"
        and build["binary"] == run["binary"] == binary and build["root"] == run["root"] == snapshot["root"]
        and build["selector"] == "./cmd/page_manifest_probe" and run["process_cwd"] == str(PROCESS_CWD)
        and run["process_environment"] == request["environment"] and run["exit"] == 0
        and build["source_census"] == run["source_census"], "different actual native build/process source receipt")
    for name, pin in {**ORIGINAL, **AUTHORED}.items():
        req(build["source_census"][name] == {"bytes": pin[0], "sha256": pin[1]},
            "different actual original build source census row")
    for receipt, field, member in (
        (build, "source_snapshot", R + "source.json"), (build, "selection", R + "selection.stdout"),
        (build, "build_request", R + "build.request.json"), (build, "build_status", R + "build.status.json"),
        (build, "buildinfo", R + "native-buildinfo.stdout"), (run, "input_freeze", P + "MANIFEST-INPUT-FREEZE.json"),
        (run, "process_request", R + "process.request.json"), (run, "process_status", R + "process.status.json"),
        (run, "stdout", R + "process.stdout"), (run, "stderr", R + "process.stderr"),
    ):
        req(receipt[field] == historical_record(files[member], HISTORICAL_ROOT / member[len(P):]),
            "different actual native process/source receipt member")
    baseline = obj(files[P + "MANIFEST-NATIVE-BASELINE.json"])
    req(baseline["schema"] == "treedb-original597-native-v1-dependency-manifest-candidates/v1"
        and baseline["original_commit"] == ORIGINAL_COMMIT and baseline["original_tree"] == ORIGINAL_TREE
        and baseline["selected_rows"] == 168 and baseline["new_native_oracle_run_count"] == 1
        and baseline["v1_manifest_candidate_validation"] is True
        and all(baseline[key] is False for key in (
            "native_writer_reexecution", "prior_native_meta_reexecution", "prior_native_root_record_reexecution",
            "prior_native_root_page_reexecution", "selected_root_claim", "root_closure_validation",
            "v2_directory_validation", "database_open", "node_traversal", "startup_effect_authority",
            "rust_translation", "new_original_checkout", "new_dependency_acquisition")),
        "different historical native positive qualification scope")
    for field, member in (
        ("input_freeze", P + "MANIFEST-INPUT-FREEZE.json"), ("native_oracle", R + "native.bin"),
        ("native_manifest", R + "native-artifact.json"), ("linked_metadata", R + "linked-native-init.stdout"),
        ("native_symbols", R + "native-symbols.stdout"), ("source_candidates", P + "CANDIDATES.json"),
        ("native_stdout", R + "native-reference.stdout"), ("native_stderr", R + "native-reference.stderr"),
        ("independent_transcript", P + "MANIFEST-NATIVE-TRANSCRIPT-PROOF.json"),
    ):
        req(baseline[field] == historical_record(files[member], HISTORICAL_ROOT / member[len(P):]),
            "different actual historical native baseline reference")
    return stdout, stderr, status["exit"]


def verify(repository, artifact, evidence):
    pins = load_pins(repository)
    # Preserve the original native author and pure verifier source;
    # the current compiler remains subject to the normal separate gates.
    raw_file(repository / CAPTURE[0], CAPTURE[1], CAPTURE[2])
    checker = load_exact_module(repository, CHECKER, "retained_original_v1_manifest_verifier")
    raw_file(repository / PRIOR_CHECKER[0], PRIOR_CHECKER[1], PRIOR_CHECKER[2])
    files, sizes, source_bytes, directory_count, expanded_content = read_retained_archive(artifact, pins)
    snapshot, owners, export_count = rejoin_source_rows(files, sizes)
    original, frozen, freeze = rejoin_original_and_frozen(repository, files, owners, source_bytes)
    stdout, stderr, exit_code = rejoin_process(files, snapshot)
    source_proof = checker.authenticate_manifest_source(original)
    req(source_proof == obj(files[P + "ACTUAL-ORIGINAL-MANIFEST-SOURCE-PROOF.json"])
        and source_proof["authenticated_source_region_count"] == 30,
        "different independent original authenticated manifest source")
    prior = obj(files[P + "ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"])
    observed = checker.verify(frozen["index.db"], prior, stdout, stderr,
        original_sources=original, frozen_files=frozen,
        prior_checker_path=repository / PRIOR_CHECKER[0], native_exit=exit_code)
    req(observed == obj(files[P + "MANIFEST-NATIVE-TRANSCRIPT-PROOF.json"])
        and observed["authenticated_original_source"] == source_proof
        and observed["accepted_record_candidates"] == observed["valid_manifest_candidates"] ==
            observed["manifest_validation_calls"] == 2
        and observed["actual_vlog_closed"] is True and observed["actual_pager_closed"] is True
        and observed["actual_complete_transcript_equal"] is True
        and all(observed[key] is False for key in (
            "selected_root_claim", "root_closure_validation", "full_root_closure_validation",
            "v2_dependency_directory_validation", "database_open_claim", "node_traversal",
            "value_log_record_reads", "remote_segments", "native_execution_by_verifier")),
        "different independently rejoined original V1 native positive transcript")
    page_images = {}
    for candidate in observed["actual_original_manifest_candidates"]:
        for row in candidate["actual_original_page_checks"]:
            name = str(row["page_id"])
            offset = row["index_offset"]
            raw = frozen["index.db"][offset:offset + source_proof["page_size"]]
            member = "candidate-manifest-pages/page-" + name + ".bin"
            req(name not in page_images and raw == files[P + member] and sha(raw) == row["page_sha256"],
                "different actual frozen candidate manifest page image")
            page_images[name] = historical_record(raw, HISTORICAL_ROOT / member)
    req(page_images == freeze["candidate_manifest_page_images"] and len(page_images) == 2,
        "different complete retained candidate page image roster")

    # Recheck original inputs after the pure computation. Write only a
    # fresh disjoint report; never extract or run historical binaries.
    raw_file(artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    raw_file(repository / LEDGER, LEDGER_BYTES, LEDGER_SHA)
    raw_file(repository / CHECKER[0], CHECKER[1], CHECKER[2])
    raw_file(repository / PRIOR_CHECKER[0], PRIOR_CHECKER[1], PRIOR_CHECKER[2])
    raw_file(repository / CAPTURE[0], CAPTURE[1], CAPTURE[2])
    for name, pin in AUTHORED.items():
        raw_file(repository / ASSETS / name, *pin)
    req(evidence.is_absolute() and evidence.parent.resolve(strict=True) == evidence.parent
        and not os.path.lexists(evidence) and repository not in evidence.parents
        and evidence != artifact and evidence not in artifact.parents,
        "expected fresh disjoint retained-positive evidence directory")
    evidence.mkdir(mode=0o700)
    result = {
        "schema": "treedb-original597-v1-manifest-retained-native-positive-reverification/v1",
        "status": "PASS", "historical_original_run": ACTUAL_RUN, "historical_original_job": ACTUAL_JOB,
        "historical_original_head": ACTUAL_HEAD, "historical_original_tree": ACTUAL_TREE,
        "historical_artifact_id": ARTIFACT_ID, "historical_artifact_bytes": ARTIFACT_BYTES,
        "historical_artifact_sha256": ARTIFACT_SHA, "independent_historical_proof_sha256": H_PROOF_SHA,
        "noncontent_members": len(files), "noncontent_ledger_sha256": LEDGER_SHA,
        "source_content_members": len(sizes), "source_content_census_sha256": CONTENT_CENSUS_SHA,
        "source_content_expanded_bytes": expanded_content, "observed_explicit_zip_directories": directory_count,
        "source_snapshot_sha256": SOURCE_SHA, "source_candidate_sha256": CANDIDATE_SHA,
        "actual_selected_source_rows": len(owners), "actual_selected_exports": export_count,
        "original_source_region_count": source_proof["authenticated_source_region_count"],
        "native_binary_sha256": NATIVE_SHA, "historical_native_exit": exit_code,
        "historical_native_stdout_sha256": sha(stdout), "historical_native_stderr_sha256": sha(stderr),
        "historical_native_stderr_bytes": len(stderr), "actual_original_manifest_candidates": 2,
        "actual_original_scan_inventory": observed["actual_original_captured_segment_inventory"],
        "actual_original_vlog_closed": True, "actual_original_pager_closed": True,
        "retained_original_transcript_sha256": sha(files[P + "MANIFEST-NATIVE-TRANSCRIPT-PROOF.json"]),
        "new_native_execution": False, "new_translation": False, "new_rust_execution": False,
        "new_source_acquisition": False, "startup_effect_authority": False, "provider_grant": False,
        "database_open": False, "selected_root_claim": False, "root_closure_validation": False,
        "v2_directory_validation": False, "value_log_record_reads": False, "node_traversal": False,
    }
    with (evidence / "RESULT.json").open("x", encoding="utf-8") as handle:
        json.dump(result, handle, sort_keys=True, indent=2)
        handle.write("\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repository", required=True, type=Path)
    parser.add_argument("--prior-proof", required=True, type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    verify(args.repository.resolve(strict=True), args.prior_proof, args.evidence)


if __name__ == "__main__":
    main()
