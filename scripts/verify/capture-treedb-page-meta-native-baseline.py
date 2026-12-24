#!/usr/bin/env python3
"""Capture one original page Meta oracle from the two actual frozen writer slots.

Use the authenticated complete original 597-key writer artifact and retained
page source/toolchain/two-module projection. Only the exact index bytes at
offsets 0 and 4096 become immutable inputs. No DB open, writer rerun, Node
traversal, invented expected result, or dependency acquisition.
"""
import argparse
import io
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import types
import zipfile

NATIVE_HELPER_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
WRITER_ARTIFACT = (23347868, "90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
WRITER_MEMBERS = 59
WRITER_FREEZE = (3291, "c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005")
WRITER_BINARY_SHA = "cbf9bda6b22428647be50c5dfddd0ac0f293b4eb6f2deab93905de305ef3f13d"
WRITER_REFERENCE = (316975, "7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
INDEX = (262144, "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931")
HARNESS = (2952, "12a80d8de621b18a5af203f166f049f75dea5cebbd7ddba9975dabe6b641e804")
HARNESS_GIT = "33db163366410fe5342da69ec1bfba4e0d7a7880"
TRANSCRIPT_SHA = "d387b504be2be0556408f84f3c0798106cd05233cb42c301b19f39edc862599a"
SELECTOR = "./cmd/page_meta_probe"
MAIN = "treedb.dev/cmd/page_meta_probe"
_PHASE, _OUT, _LAUNCHED = "prerequisite", None, False


def req(ok, message):
    if not ok:
        raise ValueError(message)


def freeze_slots(nd, collector, archive, out, reader):
    body = nd.raw(archive, *WRITER_ARTIFACT)
    freeze = out / "freeze"
    freeze.mkdir()
    with zipfile.ZipFile(io.BytesIO(body)) as z:
        members = {}
        for entry in z.infolist():
            nd.rel(entry.filename)
            req(not entry.is_dir() and entry.filename not in members
                and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= entry.file_size <= nd.LIMIT, "different retained writer regular roster")
            members[entry.filename] = entry
        req(len(members) == WRITER_MEMBERS, "different exact prior writer artifact file census")
        def take(name, pin):
            entry = members.get(name)
            req(entry is not None and entry.file_size == pin[0], "missing exact writer member " + name)
            data = collector.archive_member_bytes(z, entry)
            req(len(data) == pin[0] and nd.sha(data) == pin[1], "different exact writer member " + name)
            return data
        frozen_raw = take("FROZEN-ORIGINAL-597.json", WRITER_FREEZE)
        frozen = nd.object_json(frozen_raw)
        req(frozen["schema"] == "treedb-original-597-frozen-writer/v1"
            and frozen["original_commit"] == nd.ORIGINAL_COMMIT and frozen["original_tree"] == nd.ORIGINAL_TREE
            and frozen["one_targeted_native_writer"] is True and frozen["original_source_reused"] is True
            and frozen["native_reader_execution"] is False and frozen["rust_translation"] is False
            and frozen["new_original_checkout"] is False and frozen["new_module_acquisition"] is False
            and frozen["live_key_census"] == {"live_keys": 597, "empty_nonnil_values": 149}
            and frozen["native_writer"]["sha256"] == WRITER_BINARY_SHA
            and (frozen["actual_reference"]["bytes"], frozen["actual_reference"]["sha256"]) == WRITER_REFERENCE
            and len(frozen["actual_database"]) == 11
            and frozen["actual_database"]["index.db"] == {"bytes": INDEX[0], "sha256": INDEX[1]},
            "different actual frozen original writer authority")
        req({"database/" + name for name in frozen["actual_database"]}
            == {name for name in members if name.startswith("database/")},
            "different prior complete database file roster")
        for name, pin in sorted(frozen["actual_database"].items()):
            take("database/" + name, (pin["bytes"], pin["sha256"]))
        take("expected-reference.tsv", WRITER_REFERENCE)
        # Only this prior index file contributes any bytes to the native
        # Meta oracle. Do not materialize or open an actual DB directory.
        index = take("database/index.db", INDEX)
        nd.emit(freeze / "prior-frozen-original-597.json", frozen_raw)
    req(nd.raw(archive, *WRITER_ARTIFACT) == body, "prior frozen writer artifact changed during intake")
    source_lines = ["// Exact frozen original index metadata slots; do not edit.", "package main", ""]
    records = []
    for slot, offset in enumerate((0, 4096)):
        data = index[offset:offset+4096]
        req(len(data) == 4096, "different authentic index slot size")
        path = freeze / ("meta-slot-%d.bin" % slot)
        nd.emit(path, data)
        source_lines.append('const metaSlot%d = "%s"' % (slot, "".join("\\x%02x" % v for v in data)))
        records.append({"slot": slot, "index_offset": offset, "bytes": len(data),
                        "sha256": nd.sha(data), "file": path.name})
    wire = ("\n".join(source_lines) + "\n").encode("ascii")
    nd.emit(freeze / "wire_inputs.go", wire)
    nd.emit(reader / "cmd/page_meta_probe/wire_inputs.go", wire)
    nd.emit_json(freeze / "META-INPUT-FREEZE.json", {
        "schema": "treedb-original597-actual-meta-slot-input/v1", "writer_artifact": nd.record(archive),
        "writer_freeze": nd.record(freeze / "prior-frozen-original-597.json"),
        "original_index": {"path": "database/index.db", "bytes": INDEX[0], "sha256": INDEX[1]},
        "slots": records, "wire_source": nd.record(freeze / "wire_inputs.go"),
        "selection_or_root_claim": False, "native_writer_reexecution": False, "database_open": False})
    nd.readonly(freeze)
    return freeze, records


def main():
    global _OUT, _PHASE, _LAUNCHED
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "page-source-artifact", "writer-artifact", "evidence"):
        p.add_argument("--" + name, required=True, type=Path)
    a = p.parse_args()
    req(sys.platform == "linux" and os.uname().machine == "x86_64", "different native host")
    repo, out = a.repository, a.evidence
    tools = repo / "scripts/verify"
    helper = tools / "capture-treedb-page-native-baseline.py"
    body = helper.read_bytes()
    import hashlib
    req(helper.is_absolute() and helper.resolve(strict=True) == helper
        and hashlib.sha256(body).hexdigest() == NATIVE_HELPER_SHA, "different retained native helper bytes")
    nd = types.ModuleType("meta_native_helpers")
    nd.__file__ = str(helper)
    exec(compile(body, str(helper), "exec"), nd.__dict__)
    nd.directory(repo)
    req(out.is_absolute() and out.parent == out.parent.resolve(strict=True)
        and not os.path.lexists(out), "nonexclusive actual Meta output")
    out.mkdir(mode=0o700)
    _OUT = out
    collector = nd.module(tools / "capture-treedb-page-library-selection.py", nd.COLLECTOR_SHA, "meta_collector")
    restore = nd.module(tools / "restore-treedb-page-retained-preseed.py", nd.RESTORE_SHA, "meta_restore")
    freezer = nd.module(tools / "prepare-treedb-page-wire-input.py", nd.FREEZER_SHA, "meta_source_pins")
    checker = nd.module(tools / "verify-treedb-page-meta-native-transcript.py", TRANSCRIPT_SHA, "meta_independent_transcript")
    prior_assets = repo / "testdata/typed_ir/treedb_page_wire_native"
    _PHASE = "exact_retained_original_page_source_projection"
    base, custody, receipt, old, known = nd.restore_and_project(
        types.SimpleNamespace(artifact=a.page_source_artifact, assets=prior_assets), out, collector, restore, freezer)
    base_census = nd.census(base)
    reader = out / "reader"
    shutil.copytree(base, reader)
    authored = repo / "testdata/typed_ir/treedb_page_meta_native/cmd/page_meta_probe/main.go"
    source = nd.raw(authored, *HARNESS)
    req(nd.git_blob(source) == HARNESS_GIT, "different exact authored Meta oracle source")
    nd.emit(reader / "cmd/page_meta_probe/main.go", source)
    nd.emit(out / "meta-oracle-main.go", source)
    _PHASE = "freeze_two_authentic_writer_index_slots"
    freeze, slots = freeze_slots(nd, collector, a.writer_artifact, out, reader)
    for name in ("gocache", "gopath", "home", "tmp", "native-selected-content", "metadata-tool",
                 "metadata-cache", "metadata-gopath"):
        (out / name).mkdir()
    goroot, modcache = custody / "toolchain/go", custody / "preseed/modcache"
    go = goroot / "bin/go"
    go_pin = nd.record(go)
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    nd.readonly(modcache)
    nd.readonly(base)
    nd.readonly(reader)
    initial = nd.census(reader)
    req(nd.census(base) == base_census, "selected original page source changed")
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(out / "home"),
           "TMPDIR": str(out / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(out / "gopath"), "GOMODCACHE": str(modcache),
           "GOCACHE": str(out / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    proof = out / "reader-proof"
    proof.mkdir()
    _PHASE = "actual_meta_native_source_selection"
    profile = nd.effective(proof, "go-env-before", go, reader, env)
    req(nd.command(proof, "go-version", [go, "version"], reader, env)[0] ==
        b"go version go1.26.3 linux/amd64\n", "different exact retained Go")
    argv = [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", SELECTOR]
    listed_before = nd.command(proof, "selection-before", argv, reader, env)[0]
    before = nd.snapshot(out, collector, listed_before, reader, SELECTOR, env)
    nd.same_library_sources(before, receipt, old)
    req(before["main"] == MAIN, "different actual Meta native command")
    _PHASE = "build_one_actual_meta_oracle"
    exe = proof / "native.bin"
    nd.command(proof, "build", [go, "build", "-mod=readonly", "-o", exe, SELECTOR], reader, env)
    binary = nd.record(exe)
    nd.command(proof, "native-buildinfo", [go, "version", "-m", exe], reader, env)
    listed = nd.command(proof, "selection", argv, reader, env)[0]
    actual = nd.snapshot(out, collector, listed, reader, SELECTOR, env)
    req(actual == before and nd.census(reader) == initial, "actual Meta native source/export drift")
    nd.emit_json(proof / "source.json", actual)
    nd.emit_json(proof / "build-receipt.json", {"schema": "treedb-page-native-build/v1",
        "root": str(reader), "selector": SELECTOR, "source_census": initial, "effective_go_profile": profile,
        "source_snapshot": nd.record(proof / "source.json"), "selection": nd.record(proof / "selection.stdout"),
        "binary": binary, "go": go_pin, "build_status": nd.record(proof / "build.status.json"),
        "build_request": nd.record(proof / "build.request.json"), "buildinfo": nd.record(proof / "native-buildinfo.stdout")})
    _PHASE = "execute_one_original_meta_byte_oracle"
    _LAUNCHED = True
    stdout, stderr = nd.command(proof, "process", [exe], reader, env, timeout=30, silent=False)
    req(stdout == b"" and 0 < len(stderr) <= 65536 and stderr.endswith(b"\n"),
        "different bounded actual Meta oracle transcript")
    summary = stderr.splitlines()[-1]
    req(summary in (b"meta_summary 1 true", b"meta_summary 2 true"),
        "original Meta decoder did not produce a complete nonempty checked transcript")
    # No outcome is predicted from the writer reference. Persist the
    # actual native transcript and later compare Go-free Rust to it.
    nd.emit(proof / "native-reference.stdout", stdout)
    nd.emit(proof / "native-reference.stderr", stderr)
    checked_transcript = checker.verify(nd.raw(freeze / slots[0]["file"]), nd.raw(freeze / slots[1]["file"]), stderr)
    req(checked_transcript["schema"] == "treedb-page-meta-native-transcript/v1"
        and checked_transcript["actual_native_transcript_matches_independent_fields"] is True
        and checked_transcript["root_selected"] is False and checked_transcript["decoded_slots"] in (1, 2),
        "different independently authenticated actual Meta transcript")
    nd.emit_json(out / "META-NATIVE-TRANSCRIPT-PROOF.json", checked_transcript)
    req(nd.record(exe) == binary and nd.census(reader) == initial
        and nd.snapshot(out, collector, listed, reader, SELECTOR, env) == actual
        and nd.effective(proof, "go-env-after", go, reader, env) == profile,
        "actual Meta native selection/source/receipt changed")
    nd.emit_json(proof / "process-receipt.json", {"schema": "treedb-page-native-process/v1",
        "binary": binary, "root": str(reader), "effective_go_profile": profile,
        "process_request": nd.record(proof / "process.request.json"), "process_status": nd.record(proof / "process.status.json"),
        "stdout": nd.record(proof / "process.stdout"), "stderr": nd.record(proof / "process.stderr"),
        "source_census": initial, "exit": 0})
    _PHASE = "same_native_meta_executable_linked_metadata"
    source = nd.raw(repo / "internal/compiler/typed_ir_native_linked_init_elf.go", digest=nd.ELF_SOURCE_SHA)
    req(source.count(b"package compiler\n") == 1 and source.startswith(b"package compiler\n"),
        "different exact original pure ELF parser")
    standalone = out / "metadata-tool/linked.go"
    main_go = out / "metadata-tool/main.go"
    derived = source.replace(b"package compiler\n", b"package main\n", 1)
    req(nd.sha(derived) == nd.DERIVED_ELF_SHA, "different exact standalone pure ELF parser")
    nd.emit(standalone, derived)
    nd.emit(main_go, nd.raw(prior_assets / "native-init-metadata/main.go", digest=nd.ELF_MAIN_SHA))
    tool_env = dict(env, GO111MODULE="off", GOCACHE=str(out / "metadata-cache"), GOPATH=str(out / "metadata-gopath"))
    inspector = out / "metadata-tool/inspect"
    nd.command(out, "metadata-build", [go, "build", "-buildvcs=false", "-o", inspector, standalone, main_go],
               out / "metadata-tool", tool_env)
    inspector_pin = nd.record(inspector)
    linked_raw = nd.command(proof, "linked-native-init", [inspector, exe, MAIN],
                           out / "metadata-tool", tool_env, timeout=60)[0]
    linked = nd.object_json(linked_raw)
    req(linked["binary_sha256"] == binary["sha256"] and linked["binary_bytes"] == binary["bytes"]
        and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3"
        and nd.record(exe) == binary and nd.record(inspector) == inspector_pin,
        "pure linked metadata did not inspect same native Meta executable")
    spec = {"schema": "go2rust-fixed-native-artifact/v1", "main_package": MAIN}
    for key, name in (("selection", "selection.stdout"), ("source", "source.json"),
                      ("binary", "native.bin"), ("build_receipt", "build-receipt.json"),
                      ("process_receipt", "process-receipt.json")):
        spec[key + "_file"] = name
        spec[key + "_sha256"] = nd.record(proof / name)["sha256"]
    nd.emit_json(proof / "native-artifact.json", spec)
    req(nd.census(base) == base_census and nd.census(reader) == initial and nd.record(go) == go_pin
        and collector.check_known_sources(goroot, modcache, collector.module_sums(base)) == known
        and all(nd.sha(nd.raw(freeze / row["file"])) == row["sha256"] for row in slots)
        and nd.raw(freeze / "wire_inputs.go") == nd.raw(reader / "cmd/page_meta_probe/wire_inputs.go")
        and nd.raw(a.writer_artifact, *WRITER_ARTIFACT),
        "actual frozen Meta slot and retained original source changed")
    nd.emit_json(out / "META-NATIVE-BASELINE.json", {"schema": "treedb-original597-native-meta-baseline/v1",
        "prior_page_source_artifact": nd.record(a.page_source_artifact), "prior_writer_artifact": nd.record(a.writer_artifact),
        "source_projection": nd.record(out / "SELECTED-SOURCE-PROJECTION.json"),
        "frozen_input": nd.record(freeze / "META-INPUT-FREEZE.json"), "native_oracle": binary,
        "native_manifest": nd.record(proof / "native-artifact.json"), "linked_metadata": nd.record(proof / "linked-native-init.stdout"),
        "native_stdout": nd.record(proof / "native-reference.stdout"), "native_stderr": nd.record(proof / "native-reference.stderr"),
        "independent_transcript": nd.record(out / "META-NATIVE-TRANSCRIPT-PROOF.json"),
        "source_census": initial, "selected_rows": len(actual["packages"]), "native_oracle_run_count": 1,
        "native_writer_reexecution": False, "database_open": False, "node_traversal": False,
        "selected_root_claim": False, "startup_effect_authority": False, "rust_translation": False,
        "new_dependency_acquisition": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, RuntimeError, subprocess.TimeoutExpired,
            zipfile.BadZipFile) as exc:
        result = {"schema": "treedb-original597-native-meta/stop-v1", "phase": _PHASE,
                  "reason": str(exc), "native_oracle_launch_attempted": _LAUNCHED,
                  "native_writer_reexecution": False, "database_open": False, "rust_translation": False}
        if _OUT is not None:
            with (_OUT / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(result, file, sort_keys=True)
                file.write("\n")
        print(json.dumps(result, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
