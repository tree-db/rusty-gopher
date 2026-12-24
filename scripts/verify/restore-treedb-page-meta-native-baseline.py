#!/usr/bin/env python3
"""Rejoin the actual #860 native Meta capture without launching it.

Pure authenticated archive restoration for the future Go-free Rust proof.
The same selected original source and actual native source/export/physical
receipt are returned. No writer/database/native execution or new acquisition.
"""
import io
import json
import os
from pathlib import Path
import shutil
import stat
import types
import zipfile

WORK = Path("/home/runner/work/_temp/tree-db-page-meta-native-proof")
MAIN = "treedb.dev/cmd/page_meta_probe"
SELECTOR = "./cmd/page_meta_probe"
ARTIFACT_BYTES = 18342110
ARTIFACT_SHA = "4855aa394ca68c9563636ce9a45ddc8cea81d6c432a4fab4485d873b2d1f4f1e"
ARTIFACT_MEMBERS = 2200
CONTENT_COUNT = 2138
CONTENT_BYTES = 52845240
SOURCE_COUNT = 98
EXPORT_COUNT = 97
SOURCE_SHA = "9112146ef94a7e05d1ad62936d33a788b56ee951c8c24ef3860bb2d13bd35276"
BINARY_SHA = "45c89745f25a513c93cb717147ea9184e8783d554dbba15dcb921c8fb091fed2"
NATIVE_SHA = "a3ca3d6413dd89f039577dd7058fe3ef0d75735e4aa910a3b0804aead7d1888e"
LINKED_SHA = "319e3c26b1175fe82bda5b49b22167b51f33353aa25bb7679748ae72b68d0039"
STDERR_SHA = "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"
FREEZE_SHA = "4408d94ec1abebb520da40db928496e262efaeaaa09ee853d18da2a030ca8460"
# H independently verified every non-content archive member in the actual
# first native Meta success. Content-addressed members below derive their
# own exact identities from the authenticated source/exports.
PINS = {
    "META-NATIVE-BASELINE.json": (4801, "ea40b7c2303e934bf232b9cf00112cb35c4984cb4fbb2aca43b6102f41bf42e5"),
    "META-NATIVE-TRANSCRIPT-PROOF.json": (2283, "53a45dd735f252a14efc4e0b5463ec6bb7aa77707c3b28339688ae9170e78b0a"),
    "SELECTED-SOURCE-PROJECTION.json": (109051, "6e45af06b0723a32e719b1333f71a50c6d714b2e753ffb5b63c84cbebcdbe8b2"),
    "freeze/META-INPUT-FREEZE.json": (1397, "4408d94ec1abebb520da40db928496e262efaeaaa09ee853d18da2a030ca8460"),
    "freeze/meta-slot-0.bin": (4096, "15feec18b632c0ac6121bbe6f9c83515afe9fd95f667271d50d9a41611bd5607"),
    "freeze/meta-slot-1.bin": (4096, "3861fb9831971399b186e29226aff8c0ff75b4926370cc9ef1c7e9cf6754b523"),
    "freeze/prior-frozen-original-597.json": (3291, "c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"),
    "freeze/wire_inputs.go": (32884, "6879e21452256c762338bac8f6985b131371c54971af121741377bfda369b08e"),
    "meta-oracle-main.go": (2952, "12a80d8de621b18a5af203f166f049f75dea5cebbd7ddba9975dabe6b641e804"),
    "metadata-build.request.json": (1631, "70b70f18917168c0e0227b96c5508ae740131944f4e51b7748e14f614340ea59"),
    "metadata-build.status.json": (190, "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
    "metadata-build.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "metadata-build.stdout": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "metadata-tool/inspect": (4170787, "ef2fc30d0c78a347f191d1729a34e5dc619bea88605db52fc3b7231dd90d70a4"),
    "metadata-tool/linked.go": (17781, "ec57dcea8c4bd614ade4b283c5d058e38ff003a7c2357ff50f4b9e56698c0e7e"),
    "metadata-tool/main.go": (2163, "a61b78f2816a5e7e01554df47ab2a85a79f26cb7d8ef12a9652d581e5ecd88a4"),
    "prior-library-go-list.stdout": (222417, "22167879c896a6fbf7fa2ce2477903d2c16a7ed2d436e8ac814dd8df8326db04"),
    "prior-library-selection.json": (1652061, "31ab48da74f20dadc83f4c8c125dd674fa15f2445bc9de405fe38b3ad6d69952"),
    "prior-retained-selection-proof.json": (907, "bae398c677fafe4bdc4b528c1530b77ff28a7f03c8fb0ee295efc6427fcb28ca"),
    "reader-proof/build-receipt.json": (4745, "9d958547a1686dcb8df37d3b286291fcf0e022733ac7d1112a89f2d3c0197fdd"),
    "reader-proof/build.request.json": (1464, "9889eb3175220cae0900e0994214f7d433403f1d8eebe8ebecc63bb15e048df9"),
    "reader-proof/build.status.json": (190, "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
    "reader-proof/build.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/build.stdout": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/go-env-after.request.json": (1730, "b7fba2533e49ef8a4c117f1197931dc016629b94a7a842b33a6c5d1dbb4216d3"),
    "reader-proof/go-env-after.status.json": (190, "24f70671042b52117eaed535d042117be7ff6b69aee20c80d8c4f7c3185c5176"),
    "reader-proof/go-env-after.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/go-env-after.stdout": (757, "b4d8ede0eec348473fa96039054703e8241cfea668c7cbcc32f4a719e674b12e"),
    "reader-proof/go-env-before.request.json": (1730, "b7fba2533e49ef8a4c117f1197931dc016629b94a7a842b33a6c5d1dbb4216d3"),
    "reader-proof/go-env-before.status.json": (190, "24f70671042b52117eaed535d042117be7ff6b69aee20c80d8c4f7c3185c5176"),
    "reader-proof/go-env-before.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/go-env-before.stdout": (757, "b4d8ede0eec348473fa96039054703e8241cfea668c7cbcc32f4a719e674b12e"),
    "reader-proof/go-version.request.json": (1320, "7d4097ea29482ff55ecfc93e45420d879b65225c9d7ef4c8ed9f27b9a7eac8ca"),
    "reader-proof/go-version.status.json": (190, "f4ae0087eb6bed931f63b637e00f3b177eee3ad4ecb9b2aa4c85bd7a580c4b7a"),
    "reader-proof/go-version.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/go-version.stdout": (32, "8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"),
    "reader-proof/linked-native-init.request.json": (1449, "f56629b9edf95eb547a6dedea405a97e5a9451040bcb8af94e3be1dcba29f4f8"),
    "reader-proof/linked-native-init.status.json": (190, "0021d2fcf7d0437cc8e5c47f0092245ed2314224fb04b15ff76edb30245e5856"),
    "reader-proof/linked-native-init.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/linked-native-init.stdout": (20402, "319e3c26b1175fe82bda5b49b22167b51f33353aa25bb7679748ae72b68d0039"),
    "reader-proof/native-artifact.json": (756, "a3ca3d6413dd89f039577dd7058fe3ef0d75735e4aa910a3b0804aead7d1888e"),
    "reader-proof/native-buildinfo.request.json": (1416, "c7ce72fb923beb60b2f7f80e478f5cee320b1fadd3359c09f57989377df55bd1"),
    "reader-proof/native-buildinfo.status.json": (190, "0067c03b77a4ea12c1e4f7adda6e7befb02748dec9eff90f48f778f97006bfee"),
    "reader-proof/native-buildinfo.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/native-buildinfo.stdout": (440, "2d699348d9fc754aac29c6f6571ed9b5f5da9d8ffc7f9a4d3e74232b5e78e39f"),
    "reader-proof/native-reference.stderr": (2703, "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"),
    "reader-proof/native-reference.stdout": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/native.bin": (2755730, "45c89745f25a513c93cb717147ea9184e8783d554dbba15dcb921c8fb091fed2"),
    "reader-proof/process-receipt.json": (4266, "448165f916b260b601010524755cb34f588d8e27033598297bf79eec27276420"),
    "reader-proof/process.request.json": (1301, "6cf68b6030b223c2c6e704e45fb027ac274aed7227c5dc5bbb748c4d55b5e8f6"),
    "reader-proof/process.status.json": (190, "b81de3247169561ef7fa23d55bd788b4dd0d2d641eeb7472a3e5bd44395b2efc"),
    "reader-proof/process.stderr": (2703, "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"),
    "reader-proof/process.stdout": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/selection-before.request.json": (1425, "2c456313918d9c8855ede988eba73e8550d6694c24032e0578da6e8663e9bd18"),
    "reader-proof/selection-before.status.json": (190, "b89974895c6f35f46785b21fdd77a5561b3ddd64482a7081218583e23e59fa3f"),
    "reader-proof/selection-before.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/selection-before.stdout": (226650, "63dc2b77e600f84baf6bc8deccb23b19da3493f38411e7bdacfc2a88249fd2b9"),
    "reader-proof/selection.request.json": (1425, "2c456313918d9c8855ede988eba73e8550d6694c24032e0578da6e8663e9bd18"),
    "reader-proof/selection.status.json": (190, "7b8692ddb0e85b0bc6324f191a2549f024901d56ae7e8d637b7a8b960e72adb1"),
    "reader-proof/selection.stderr": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "reader-proof/selection.stdout": (220386, "307936c46c94c38af50ef5b5379c0c62a4d4d976eb733880c02350471c941c2f"),
    "reader-proof/source.json": (807772, "9112146ef94a7e05d1ad62936d33a788b56ee951c8c24ef3860bb2d13bd35276"),
}


def req(ok, message):
    if not ok:
        raise ValueError(message)


def restore_meta_native(nd, collector, freezer, restore, checker, repository,
                        page_artifact, native_artifact, proof):
    """Return actual immutable native reader input, not another native command."""
    work = WORK
    req(work.parent == work.parent.resolve(strict=True) and not os.path.lexists(work),
        "different canonical fresh native Meta path")
    work.mkdir(mode=0o700)
    previous = repository / "testdata/typed_ir/treedb_page_wire_native"
    base, custody, library_receipt, old_library, known = nd.restore_and_project(
        types.SimpleNamespace(artifact=page_artifact, assets=previous), work, collector, restore, freezer)
    req(nd.record(work / "SELECTED-SOURCE-PROJECTION.json")["sha256"] ==
        PINS["SELECTED-SOURCE-PROJECTION.json"][1], "different prior actual original page source projection")
    raw_zip = nd.raw(native_artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    reader, native_proof, frozen = work / "reader", work / "reader-proof", work / "freeze"
    shutil.copytree(base, reader)
    native_proof.mkdir()
    frozen.mkdir()
    for name in ("gocache", "gopath", "home", "tmp", "native-selected-content"):
        (work / name).mkdir()
    with zipfile.ZipFile(io.BytesIO(raw_zip)) as z:
        members = {}
        expanded = 0
        for entry in z.infolist():
            name = entry.filename
            nd.rel(name)
            req(not entry.is_dir() and name not in members
                and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= entry.file_size <= nd.LIMIT, "different actual native Meta regular roster")
            members[name] = entry
            expanded += entry.file_size
        req(len(members) == ARTIFACT_MEMBERS and expanded <= 128 * 1024 * 1024,
            "different bounded actual native Meta artifact")
        contents = {name for name in members if name.startswith("native-selected-content/")}
        req(set(members) - contents == set(PINS) and len(contents) == CONTENT_COUNT
            and sum(members[name].file_size for name in contents) == CONTENT_BYTES,
            "different actual complete native Meta content roster")

        def take(name, size, digest):
            entry = members.get(name)
            req(entry is not None and entry.file_size == size, "missing exact native Meta member " + name)
            raw = collector.archive_member_bytes(z, entry)
            req(len(raw) == size and nd.sha(raw) == digest, "different exact native Meta bytes " + name)
            return raw
        for name, pin in sorted(PINS.items()):
            data = take(name, *pin)
            if name.startswith("reader-proof/") or name.startswith("freeze/"):
                nd.emit(work / nd.rel(name), data)
        baseline_raw = take("META-NATIVE-BASELINE.json", *PINS["META-NATIVE-BASELINE.json"])
        independent_raw = take("META-NATIVE-TRANSCRIPT-PROOF.json", *PINS["META-NATIVE-TRANSCRIPT-PROOF.json"])
        baseline = nd.object_json(baseline_raw)
        native = nd.object_json(nd.raw(native_proof / "native-artifact.json"))
        native_source = nd.object_json(nd.raw(native_proof / "source.json"))
        linked = nd.object_json(nd.raw(native_proof / "linked-native-init.stdout"))
        input_freeze = nd.object_json(nd.raw(frozen / "META-INPUT-FREEZE.json"))
        prior_writer = nd.object_json(nd.raw(frozen / "prior-frozen-original-597.json"))
        req(baseline["schema"] == "treedb-original597-native-meta-baseline/v1"
            and baseline["native_oracle_run_count"] == 1 and baseline["selected_rows"] == SOURCE_COUNT
            and baseline["native_writer_reexecution"] is False and baseline["database_open"] is False
            and baseline["node_traversal"] is False and baseline["selected_root_claim"] is False
            and baseline["startup_effect_authority"] is False and baseline["rust_translation"] is False
            and baseline["new_dependency_acquisition"] is False
            and baseline["source_projection"] == nd.record(work / "SELECTED-SOURCE-PROJECTION.json")
            and baseline["frozen_input"] == nd.record(frozen / "META-INPUT-FREEZE.json")
            and baseline["native_manifest"] == nd.record(native_proof / "native-artifact.json")
            and baseline["native_oracle"] == nd.record(native_proof / "native.bin")
            and baseline["linked_metadata"] == nd.record(native_proof / "linked-native-init.stdout"),
            "different actual native Meta proof identity")
        req(input_freeze["schema"] == "treedb-original597-actual-meta-slot-input/v1"
            and input_freeze["database_open"] is False and input_freeze["native_writer_reexecution"] is False
            and input_freeze["selection_or_root_claim"] is False
            and input_freeze["writer_freeze"] == nd.record(frozen / "prior-frozen-original-597.json")
            and prior_writer["schema"] == "treedb-original-597-frozen-writer/v1"
            and prior_writer["one_targeted_native_writer"] is True
            and prior_writer["actual_database"]["index.db"] == {
                "bytes": input_freeze["original_index"]["bytes"],
                "sha256": input_freeze["original_index"]["sha256"]}
            and [(row["slot"],row["index_offset"],row["bytes"]) for row in input_freeze["slots"]]
                == [(0,0,4096),(1,4096,4096)] and input_freeze["wire_source"] == nd.record(frozen / "wire_inputs.go"),
            "different actual frozen native Meta origin")
        for row in input_freeze["slots"]:
            nd.raw(frozen / nd.rel(row["file"]), row["bytes"], row["sha256"])
        source = take("meta-oracle-main.go", *PINS["meta-oracle-main.go"])
        expected_main = repository / "testdata/typed_ir/treedb_page_meta_native/cmd/page_meta_probe/main.go"
        req(source == nd.raw(expected_main, *PINS["meta-oracle-main.go"]),
            "actual original Meta harness changed")
        nd.emit(reader / "cmd/page_meta_probe/main.go", source)
        nd.emit(reader / "cmd/page_meta_probe/wire_inputs.go", nd.raw(frozen / "wire_inputs.go"))
        expected = baseline["source_census"]
        req(nd.census(reader) == expected and len(expected) == 15,
            "different actual native selected source root bytes")
        req(native["schema"] == "go2rust-fixed-native-artifact/v1" and native["main_package"] == MAIN
            and native["binary_sha256"] == BINARY_SHA and native["source_sha256"] == SOURCE_SHA
            and native_source["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
            and native_source["root"] == str(reader) and native_source["main"] == MAIN
            and len(native_source["packages"]) == SOURCE_COUNT and linked["binary_sha256"] == BINARY_SHA
            and linked["binary_bytes"] == nd.record(native_proof / "native.bin")["bytes"]
            and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3",
            "different actual native Meta source/linked receipt")
        for key in ("selection", "source", "binary", "build_receipt", "process_receipt"):
            req(nd.record(native_proof / nd.rel(native[key + "_file"]))["sha256"] == native[key + "_sha256"],
                "different actual native receipt member")
        build = nd.object_json(nd.raw(native_proof / "build-receipt.json"))
        process = nd.object_json(nd.raw(native_proof / "process-receipt.json"))
        request = nd.object_json(nd.raw(native_proof / "process.request.json"))
        status = nd.object_json(nd.raw(native_proof / "process.status.json"))
        env = request["environment"]
        req(build["schema"] == "treedb-page-native-build/v1" and process["schema"] == "treedb-page-native-process/v1"
            and build["root"] == process["root"] == request["cwd"] == str(reader)
            and build["selector"] == SELECTOR and build["source_census"] == process["source_census"] == expected
            and build["binary"] == process["binary"] == nd.record(native_proof / "native.bin")
            and build["source_snapshot"] == nd.record(native_proof / "source.json")
            and build["selection"] == nd.record(native_proof / "selection.stdout")
            and build["build_request"] == nd.record(native_proof / "build.request.json")
            and build["build_status"] == nd.record(native_proof / "build.status.json")
            and build["effective_go_profile"] == process["effective_go_profile"]
            == nd.object_json(nd.raw(native_proof / "go-env-before.stdout"))
            == nd.object_json(nd.raw(native_proof / "go-env-after.stdout"))
            and request["argv"] == [str(native_proof / "native.bin")] and process["exit"] == 0
            and process["process_request"] == nd.record(native_proof / "process.request.json")
            and process["process_status"] == nd.record(native_proof / "process.status.json")
            and process["stdout"] == nd.record(native_proof / "process.stdout")
            and process["stderr"] == nd.record(native_proof / "process.stderr")
            and status == {"exit": 0, "stdout_sha256": nd.sha(b""), "stderr_sha256": STDERR_SHA}
            and not nd.raw(native_proof / "process.stdout") and not nd.raw(native_proof / "native-reference.stdout")
            and nd.raw(native_proof / "process.stderr") == nd.raw(native_proof / "native-reference.stderr"),
            "different actual native Meta build/process custody")
        req(build["go"] == nd.record(custody / "toolchain/go/bin/go")
            and nd.object_json(independent_raw) == checker.verify(nd.raw(frozen / "meta-slot-0.bin"),
                nd.raw(frozen / "meta-slot-1.bin"), nd.raw(native_proof / "process.stderr")),
            "different authenticated native decoder reference/Go identity")
        for name in sorted(contents):
            digest = name.removeprefix("native-selected-content/")
            req(len(digest)==64 and all(c in "0123456789abcdef" for c in digest)
                and "/" not in digest, "different actual native content-addressed member")
            nd.emit(work / nd.rel(name), take(name, members[name].file_size, digest))
        needed_content, exports = set(), 0
        for package in native_source["packages"]:
            directory = nd.directory(Path(package["dir"]))
            for file in package["files"]:
                digest = file["sha256"]
                content = nd.raw(work / "native-selected-content" / digest, file["bytes"], digest)
                physical = directory / nd.rel(file["name"])
                req(str(physical) == file["physical"] and nd.raw(physical, file["bytes"], digest) == content,
                    "different actual restored native selected physical source")
                needed_content.add(digest)
            export = package["export_path"]
            if not export:
                req(package["path"] == "unsafe", "missing actual native selected export")
                continue
            path = Path(export)
            req(path.is_absolute() and work / "gocache" in path.parents,
                "different actual native export cache location")
            digest = package["export_sha256"]
            content = nd.raw(work / "native-selected-content" / digest, digest=digest)
            if os.path.lexists(path):
                req(nd.raw(path) == content, "different duplicate actual native export path")
            else:
                nd.emit(path, content)
            needed_content.add(digest)
            exports += 1
        req(exports == EXPORT_COUNT and needed_content == {
            name.removeprefix("native-selected-content/") for name in contents},
            "different actual native source/export content-addressed closure")
    req(nd.raw(native_artifact, ARTIFACT_BYTES, ARTIFACT_SHA) == raw_zip,
        "actual prior Meta artifact changed during rejoin")
    nd.emit(proof / "prior-native-meta-baseline.json", baseline_raw)
    nd.emit(proof / "prior-native-meta-transcript-proof.json", independent_raw)
    # Explicitly nonexecutable retained input; later output is only Rust.
    req(not os.access(native_proof / "native.bin", os.X_OK), "retained native Meta input unexpectedly executable")
    nd.readonly(native_proof)
    nd.readonly(frozen)
    return base, custody, reader, native_proof, frozen, native_source, linked, expected, env, known
