#!/usr/bin/env python3
"""Compare generated Go-free Rust to one already authenticated native reader.

Restore only exact retained source/native artifacts. Never build or launch
the original native producer or reader again; never regenerate the data.
The initial compiler invocation intentionally refuses before emission on
an empty observer declaration. Only independently reviewed observed roles
can become the final explicit manifest. Unknown observations stop.
"""
import argparse
import hashlib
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

SOURCE_ARTIFACT_SHA = "a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1"
SOURCE_ARTIFACT_BYTES = 89017249
NATIVE_ARTIFACT_SHA = "68f688caf64be608b0ed36ab8cc4081824793e19eed97a6039d8db33a949108e"
NATIVE_ARTIFACT_BYTES = 20241808
NATIVE_ARTIFACT_MEMBERS = 2294
BASELINE_SHA = "f7586fc64b2022f9f1bacf14d7195ed269d94b08a1e690c58d5ea371099b76b0"
NATIVE_SPEC_SHA = "baf7b8ff201d161d255f4537e377c6cbf5a37f4f8463416a8da6c375334cfaf8"
NATIVE_BINARY_SHA = "4ff9c527eb66008fb87dfb5f8b55351b1ba594b75433d5374bb2e9106c515ecd"
NATIVE_SOURCE_SHA = "79d142a1c0c046b5f1978d2668589e2b843287b9df43180d3ea595e7e364a17e"
NATIVE_LIST_SHA = "719bfd821a14198a62307fc56ea43fa109d58799aa0287162567f3ff9dba5ec9"
NATIVE_LINKED_SHA = "1bbbdd9c2c9367b626bf83c3be2fc27113a4e87a435e40defdd346a4ca502327"
FREEZE_SHA = "02787533b16b070b281ee70e1ae3a8c43fff729fc7771145471ab2f172b88b60"
PRODUCER_STDOUT_SHA = "ea24da38fa9b01987f1b47d64e6ba6d05227aa591100fc82518dcac787aa7391"
FROZEN_WIRE_SHA = "af13c645cde0afb9f2c4468fb4ab38a54a55f6adef9ec7c3f96ba4186f81722d"
EXPECTED_STDERR_SHA = "e164b6daaf5515ef31cfd1c70dd71fc55609af941711f0cc64dc19e0f3877f4d"
NATIVE_BUILD_RECEIPT_SHA = "c85bc78ac8c906f869463f1d09deb15743d6dc9d0509de780c34b2db2bc55508"
NATIVE_PROCESS_RECEIPT_SHA = "3a6e653d3b89093e3155f9c466fad2e3d4a4d379e18ff4bbbea29e9466225141"
NATIVE_PROCESS_REQUEST_SHA = "6507c2599feb715046f27051099f03cae65f0ba62b26d85cecf0647420bec662"
NATIVE_BUILD_REQUEST_SHA = "efd0b239adb1f8d28650698d0d6bde2cca7a22ac371a3623f8f38cba263817dc"
NATIVE_DRIVER_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
MANUAL_VERIFIER_SHA = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
POLICY_HELPER_SHA = "aa2c46bc7e52ac29c2f89dc35dde2fbf0d9f6af21c4b0eb71ffbc0370fb892bb"
POLICY_INDEX_SHA = "6242c6aac4b4402db5eb25e00c557def168f879835551663b1c2a181b76c4689"
WORK = Path("/home/runner/work/_temp/tree-db-page-native-proof")
MAIN = "treedb.dev/cmd/page_wire_probe"
SELECTOR = "./cmd/page_wire_probe"
_CENSUS_MARKER = b"GO2RUST_DEPENDENCY_CAPSULE_OBSERVER_CENSUS:"
_PHASE, _PROOF = "prerequisite", None


def req(ok, message):
    if not ok:
        raise ValueError(message)


def sha(body):
    return hashlib.sha256(body).hexdigest()


def load_exact(path, digest, name):
    req(path.is_absolute() and path == path.resolve(strict=True)
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact qualification helper")
    body = path.read_bytes()
    req(sha(body) == digest, "different exact qualification helper: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(body, str(path), "exec"), obj.__dict__)
    return obj


def restore_native(nd, collector, freezer, artifact, work, proof, base):
    body = nd.raw(artifact, NATIVE_ARTIFACT_BYTES, NATIVE_ARTIFACT_SHA)
    with zipfile.ZipFile(io.BytesIO(body)) as archive:
        members = {}
        expanded = 0
        for entry in archive.infolist():
            name = entry.filename
            nd.rel(name)
            req(not entry.is_dir() and name not in members
                and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= entry.file_size <= nd.LIMIT, "different retained native regular member census")
            expanded += entry.file_size
            req(expanded <= 256 * 1024 * 1024, "retained native expanded bound")
            members[name] = entry
        req(len(members) == NATIVE_ARTIFACT_MEMBERS, "different native archive member roster")

        def take(name, digest=None, size=None):
            nd.rel(name)
            entry = members.get(name)
            req(entry is not None and (size is None or entry.file_size == size),
                "missing exact retained native member: " + name)
            data = collector.archive_member_bytes(archive, entry)
            req(len(data) == entry.file_size and (digest is None or sha(data) == digest),
                "different retained native member: " + name)
            return data

        baseline_raw = take("PAGE-NATIVE-BASELINE.json", BASELINE_SHA)
        baseline = nd.object_json(baseline_raw)
        req(baseline["schema"] == "treedb-page-wire-native-baseline/v1"
            and baseline["native_expected_streams_equal"] is True
            and baseline["producer_run_count"] == baseline["reader_run_count"] == 1
            and baseline["database_execution"] is False and baseline["rust_translation"] is False
            and baseline["startup_effect_authority"] is False and baseline["selected_rows"] == 98,
            "different exact prior native baseline")
        req(nd.record(work / "SELECTED-SOURCE-PROJECTION.json") == baseline["source_projection"],
            "different actual selected-source projection on retained replay")
        freeze_bytes = take("freeze/PAGE-WIRE-FREEZE.json", FREEZE_SHA)
        freeze = nd.object_json(freeze_bytes)
        req(freeze["schema"] == "treedb-page-wire-freeze/v1"
            and freeze["expected_reader_exit_status"] == 0
            and freeze["data_go"]["sha256"] == FROZEN_WIRE_SHA, "different actual frozen reader data")
        spec_raw = take("reader-proof/native-artifact.json", NATIVE_SPEC_SHA)
        spec = nd.object_json(spec_raw)
        req(spec["schema"] == "go2rust-fixed-native-artifact/v1" and spec["main_package"] == MAIN
            and spec["binary_file"] == "native.bin" and spec["binary_sha256"] == NATIVE_BINARY_SHA
            and spec["source_file"] == "source.json" and spec["source_sha256"] == NATIVE_SOURCE_SHA
            and spec["selection_file"] == "selection.stdout" and spec["selection_sha256"] == NATIVE_LIST_SHA
            and spec["build_receipt_file"] == "build-receipt.json"
            and spec["build_receipt_sha256"] == NATIVE_BUILD_RECEIPT_SHA
            and spec["process_receipt_file"] == "process-receipt.json"
            and spec["process_receipt_sha256"] == NATIVE_PROCESS_RECEIPT_SHA,
            "different native reader manifest identity")
        source_data = take("reader-proof/source.json", NATIVE_SOURCE_SHA, 796389)
        selection_data = take("reader-proof/selection.stdout", NATIVE_LIST_SHA, 218786)
        linked_data = take("reader-proof/linked-native-init.stdout", NATIVE_LINKED_SHA, 20402)
        native_source = nd.object_json(source_data)
        linked = nd.object_json(linked_data)
        reader = work / "reader"
        req(native_source["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
            and native_source["root"] == str(reader) and native_source["main"] == MAIN
            and len(native_source["packages"]) == 98 and linked["binary_sha256"] == NATIVE_BINARY_SHA
            and linked["binary_bytes"] == 2457428 and linked["build_path"] == MAIN
            and linked["runtime_list"]["len"] == 3 and linked["main_list"]["len"] == 34,
            "different actual reader selection/linked task identity")
        # Restore the exact complete reader module, not a new data file.
        expected_source = baseline["source_census"]
        original = nd.census(base)
        req(all(expected_source.get(name) == pin for name, pin in original.items()),
            "actual frozen reader changed original selected source")
        req({x[len("reader/"):] for x in members if x.startswith("reader/")} == set(expected_source),
            "different complete frozen reader source file census")
        for relative, pin in sorted(expected_source.items()):
            nd.emit(reader / nd.rel(relative), take("reader/" + relative, pin["sha256"], pin["bytes"]))
        req(nd.census(reader) == expected_source, "restored immutable native reader differs")
        # The native reader binary remains a non-executable data file.
        # No program from the old native archive is launched.
        native_proof = work / "reader-proof"
        native_proof.mkdir()
        proof_members = {x[len("reader-proof/"):] for x in members if x.startswith("reader-proof/")}
        stages = ("go-env-before", "go-version", "selection-before", "build", "native-buildinfo",
                  "selection", "process", "go-env-after", "linked-native-init")
        expected_proof = {stage + suffix for stage in stages
                          for suffix in (".request.json", ".stdout", ".stderr", ".status.json")}
        expected_proof |= {"source.json", "build-receipt.json", "process-receipt.json",
                           "native.bin", "native-artifact.json"}
        req(proof_members == expected_proof, "different complete native reader proof member census")
        pins = {"native-artifact.json": NATIVE_SPEC_SHA, "native.bin": NATIVE_BINARY_SHA,
                "source.json": NATIVE_SOURCE_SHA, "selection.stdout": NATIVE_LIST_SHA,
                "linked-native-init.stdout": NATIVE_LINKED_SHA, "build-receipt.json": NATIVE_BUILD_RECEIPT_SHA,
                "process-receipt.json": NATIVE_PROCESS_RECEIPT_SHA,
                "process.request.json": NATIVE_PROCESS_REQUEST_SHA, "build.request.json": NATIVE_BUILD_REQUEST_SHA,
                "process.stderr": EXPECTED_STDERR_SHA, "process.stdout": sha(b"")}
        for name in sorted(proof_members):
            nd.emit(native_proof / name, take("reader-proof/" + name, pins.get(name)))
        req(not native_proof.joinpath("native.bin").stat().st_mode & 0o111,
            "retained native reader must remain data, never executable")
        for stage in stages:
            status = nd.object_json(nd.raw(native_proof / (stage + ".status.json")))
            stdout = nd.raw(native_proof / (stage + ".stdout"))
            stderr = nd.raw(native_proof / (stage + ".stderr"))
            req(status == {"exit": 0, "stdout_sha256": sha(stdout), "stderr_sha256": sha(stderr)},
                "different actual retained native stage status/streams")
        process = nd.object_json(nd.raw(native_proof / "process-receipt.json", digest=NATIVE_PROCESS_RECEIPT_SHA))
        build = nd.object_json(nd.raw(native_proof / "build-receipt.json", digest=NATIVE_BUILD_RECEIPT_SHA))
        proc_req = nd.object_json(nd.raw(native_proof / "process.request.json", digest=NATIVE_PROCESS_REQUEST_SHA))
        build_req = nd.object_json(nd.raw(native_proof / "build.request.json", digest=NATIVE_BUILD_REQUEST_SHA))
        env = proc_req["environment"]
        req(proc_req["argv"] == [str(native_proof / "native.bin")] and proc_req["cwd"] == str(reader)
            and build_req["cwd"] == str(reader) and build_req["environment"] == env
            and process["exit"] == 0 and process["binary"]["sha256"] == NATIVE_BINARY_SHA
            and build["binary"] == process["binary"] and build["source_census"] == expected_source
            and process["source_census"] == expected_source
            and nd.object_json(nd.raw(native_proof / "go-env-before.stdout")) ==
                nd.object_json(nd.raw(native_proof / "go-env-after.stdout")) ==
                process["effective_go_profile"] == build["effective_go_profile"],
            "different actual historical native process/build/source/profile evidence")
        req(record_match(nd, native_proof / "native.bin", process["binary"])
            and record_match(nd, native_proof / "source.json", build["source_snapshot"])
            and record_match(nd, native_proof / "selection.stdout", build["selection"])
            and record_match(nd, native_proof / "process.stdout", process["stdout"])
            and record_match(nd, native_proof / "process.stderr", process["stderr"])
            and record_match(nd, native_proof / "process.status.json", process["process_status"])
            and record_match(nd, native_proof / "process.request.json", process["process_request"]),
            "different actual prior native binary/process custody")
        # Recheck the original actual captured wire stream with the same
        # independent freezer reader, without invoking freezer.main,
        # writing data, or calculating a replacement corpus.
        frozen = work / "freeze"
        for name, digest, size in (
            ("PAGE-WIRE-FREEZE.json", FREEZE_SHA, 8732),
            ("producer.stdout", PRODUCER_STDOUT_SHA, 9845), ("producer.stderr", sha(b""), 0),
            ("expected-reader.stdout", sha(b""), 0), ("expected-reader.stderr", EXPECTED_STDERR_SHA, 154),
            ("wire_inputs.go", FROZEN_WIRE_SHA, 19575)):
            nd.emit(frozen / name, take("freeze/" + name, digest, size))
        raw_capture = nd.raw(frozen / "producer.stdout")
        records, full_crc, sub_crc = freezer.parse_capture(raw_capture)
        req((full_crc, sub_crc) == (freeze["full_crc"], freeze["sub_crc"])
            and freezer.serialize_data(records) == nd.raw(frozen / "wire_inputs.go") ==
                nd.raw(reader / "cmd/page_wire_probe/wire_inputs.go")
            and freezer.expected_stderr(full_crc, sub_crc) == nd.raw(frozen / "expected-reader.stderr") ==
                nd.raw(native_proof / "process.stderr")
            and freeze["records"] == [{"name": name, "bytes": len(records[name]), "sha256": sha(records[name])}
                                      for name, _ in freezer.RECORDS],
            "different actual original frozen five wire records or expected output")
        content_names = [x for x in members if x.startswith("native-selected-content/")]
        req(len(content_names) == 2144 and sum(members[x].file_size for x in content_names) == 53312026,
            "different complete actual native selected content member census")
        for name in sorted(content_names):
            digest = name.removeprefix("native-selected-content/")
            req(len(digest) == 64 and all(c in "0123456789abcdef" for c in digest),
                "different actual native content address")
            nd.emit(work / nd.rel(name), take(name, digest))
        cache = work / "gocache"
        cache.mkdir()
        exports = 0
        for package in native_source["packages"]:
            for f in package["files"]:
                physical = Path(f["physical"])
                req(nd.raw(physical, f["bytes"], f["sha256"]) ==
                    nd.raw(work / "native-selected-content" / f["sha256"]),
                    "restored actual native selected source differs")
            export = package["export_path"]
            if not export:
                req(package["path"] == "unsafe", "missing expected actual native selected archive")
                continue
            file = Path(export)
            req(file.is_absolute() and cache in file.parents, "native archive outside actual cache")
            data = nd.raw(work / "native-selected-content" / package["export_sha256"],
                          digest=package["export_sha256"])
            if file.exists():
                req(nd.raw(file) == data, "different duplicate actual native export cache path")
            else:
                nd.emit(file, data)
            exports += 1
        req(exports == 97, "different complete actual native export census")
    req(nd.raw(artifact, NATIVE_ARTIFACT_BYTES, NATIVE_ARTIFACT_SHA) == body,
        "retained native source/evidence archive changed")
    nd.emit(proof / "prior-native-baseline.json", baseline_raw)
    return reader, native_proof, frozen, native_source, linked, expected_source, env


def record_match(nd, path, expected):
    return nd.record(path) == expected


def compile_attempt(nd, proof, tag, argv, reader, env, want_refusal):
    argv = [str(x) for x in argv]
    nd.emit_json(proof / (tag + ".request.json"), {"argv": argv, "cwd": str(reader), "environment": env})
    try:
        r = subprocess.run(argv, cwd=reader, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=600, check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof / (tag + ".stdout"), exc.stdout or b"")
        nd.emit(proof / (tag + ".stderr"), exc.stderr or b"")
        nd.emit_json(proof / (tag + ".status.json"), {"timed_out": True})
        raise
    nd.emit(proof / (tag + ".stdout"), r.stdout)
    nd.emit(proof / (tag + ".stderr"), r.stderr)
    nd.emit_json(proof / (tag + ".status.json"), {"exit": r.returncode,
                 "stdout_sha256": sha(r.stdout), "stderr_sha256": sha(r.stderr)})
    if want_refusal:
        req(r.returncode != 0, "empty explicit observer manifest unexpectedly emitted")
    else:
        req(r.returncode == 0, "actual final typed-IR translation refused")
    return r


def observed_census(nd, result, manifest, empty_out, native_source_sha=NATIVE_SOURCE_SHA,
                    native_binary_sha=NATIVE_BINARY_SHA):
    req(not empty_out.exists() and not empty_out.is_symlink(),
        "empty observer census attempt emitted a generated crate")
    # The actual common CLI serializes Reject as one JSON object on
    # stderr and returns 2. Decode that exact outer transport first;
    # the typed census JSON is the Detail string, not raw stderr text.
    reject = nd.object_json(result.stderr)
    req(result.returncode == 2 and result.stdout == b""
        and set(reject) == {"code", "path", "line", "column", "detail"}
        and reject["code"] == "typed-ir-unsupported" and reject["path"] == ""
        and reject["line"] == reject["column"] == 0 and isinstance(reject["detail"], str),
        "missing exact actual fail-closed observer Reject transport")
    detail = reject["detail"].encode("utf-8")
    req(detail.startswith(_CENSUS_MARKER) and detail.count(_CENSUS_MARKER) == 1,
        "missing exact fail-closed actual observer census")
    value = nd.object_json(detail[len(_CENSUS_MARKER):])
    req(set(value) == {"schema", "program_scope", "source_sha256", "native_binary_sha256",
                       "manifest_sha256", "roles"}
        and value["schema"] == "typed-ir-dependency-capsule-observer-census/v1"
        and value["program_scope"] == "fixed_command_pre_emission_no_grant"
        and value["source_sha256"] == native_source_sha and value["native_binary_sha256"] == native_binary_sha
        and value["manifest_sha256"] == sha(nd.raw(manifest)),
        "different actual pre-emission observer measurement authority")
    req(isinstance(value["roles"], list) and value["roles"], "missing actual observer owner census")
    return value


def validate_generated(nd, manifest, evidence, generated, reader, source_census, native_source, linked,
                       observer_specs, observed, manual_verifier, profile=None):
    # The earlier wire proof is unchanged when no explicit validation
    # profile is supplied. A later frozen command has its own actually
    # measured native pins and independently checked manual boundary.
    if profile is None:
        profile = {"native_binary_sha256": NATIVE_BINARY_SHA, "native_receipt_sha256": NATIVE_SPEC_SHA,
                   "source_snapshot_sha256": NATIVE_SOURCE_SHA, "manual_path": "cmd/page_wire_probe/page-local-adapters.json",
                   "manual_bodies": {"DecodeHeader", "DecodeValuePtr"}, "omissions": 3}
    native_binary_sha = profile["native_binary_sha256"]
    native_receipt_sha = profile["native_receipt_sha256"]
    native_source_sha = profile["source_snapshot_sha256"]
    common = nd.object_json(nd.raw(generated / "go2rust-typed-ir.json"))
    mappings = nd.object_json(nd.raw(generated / "go2rust-manifest.json"))
    sidecar = nd.object_json(nd.raw(generated / "go2rust-dependency-capsules.json"))
    req(common["backend"] == "typed-ir" and common["legacy_fallback"] is False
        and all(type(common[k]) is int and common[k] > 0 for k in ("packages", "files", "functions", "blocks"))
        and common["files"] == len(mappings["files"]), "different actual shared typed-IR compiler receipt")
    expected = {name for name in source_census if name.endswith(".go")}
    mapped, linked_required, counterparts = set(), set(), {}
    for item in mappings["files"]:
        g, r = item["go"], item["rust"]
        req(g in expected and g not in mapped and r not in linked_required
            and item["sha256"] == source_census[g]["sha256"]
            and sha(nd.raw(reader / nd.rel(g))) == item["sha256"],
            "different original physical Go source counterpart")
        nd.regular(generated / nd.rel(r))
        mapped.add(g)
        counterparts[g] = r
        linked_required.add(r)
    req(mapped == expected and len(mapped) == 12, "different complete original selected Go counterparts")
    req(sidecar["schema"] == "go2rust-dependency-capsules/receipt-v2"
        and sidecar["manifest_sha256"] == sha(nd.raw(manifest))
        and sidecar["native_binary_sha256"] == native_binary_sha
        and sidecar["native_receipt_sha256"] == native_receipt_sha
        and sidecar["source_snapshot_sha256"] == native_source_sha
        and sidecar["actual_linked_init_evidence"] == linked,
        "different final actual dependency capsule/native artifact receipt")
    actual_roles = [{k: row[k] for k in ("role", "observed_packages")} for row in sidecar["provider_observers"]]
    req(actual_roles == observed["roles"] ==
        [{k: row[k] for k in ("role", "observed_packages")} for row in observer_specs]
        and all(len(row["proof_sha256"]) == 64 for row in sidecar["provider_observers"])
        and len(sidecar["observer_scope_sha256"]) == 64,
        "final actual bound observer proof differs from measured and explicitly declared scope")
    policy = nd.object_json(nd.raw(manifest))
    owners = {p["path"]: p for p in sidecar["source_checked_dependency_owners"]}
    req(set(owners) == {p["path"] for p in policy["packages"]} and len(owners) == 95,
        "different final actual nonlocal source owner census")
    for p in policy["packages"]:
        actual = owners[p["path"]]
        req(actual["role"] == p["role"] and actual["provider"] == p["provider"]
            and actual["supported"] == p["supported"] and actual["unsupported"] == p["unsupported"]
            and actual["original_source_effects"] == p["effects"]
            and [(r["path"], r["role"], r["sha256"]) for r in actual["source_files"]] ==
                [(r["name"], r["role"], r["sha256"]) for r in p["files"]],
            "different final explicit source/member/effect owner receipt: " + p["path"])
    owner_rows = {row["id"]: row["path"] for row in sidecar["owners"]}
    req(len(owner_rows) == 98 and set(owner_rows.values()) == {p["path"] for p in native_source["packages"]},
        "different final selected graph owner census")
    task_rows = sidecar["actual_linked_task_order"]
    effective = []
    seen = set()
    for phase in ("runtime_list", "main_list"):
        for task in linked[phase]["tasks"]:
            if task["symbol"] not in seen:
                effective.append(task)
                seen.add(task["symbol"])
    req(len(effective) == len(task_rows) == 34
        and [x["actual_linked_task"] for x in task_rows] == effective,
        "different measured native runtime-first deduplicated task order")
    effect_map = {(row["owner"], row["unit"]): row for row in sidecar["effects"]}
    req(len(effect_map) == len(sidecar["effects"]), "duplicate final actual source effect unit")
    def ref_key(row):
        return row["owner"], row["unit"]
    source_only = {key for key, row in effect_map.items() if row["phase"] == "source_only"}
    req(len(source_only) == 3253 and source_only == {ref_key(r) for r in sidecar["source_only"]}
        and all(effect_map[k]["disposition"] == "explicitly_unrepresented" and not effect_map[k].get("action")
                for k in source_only),
        "different explicit source-only effect omission roster")
    omitted = {key: row for key, row in effect_map.items()
               if row.get("native_task_group_sha256")}
    req(len(omitted) == 29 and all(row["phase"] == "task"
        and row["disposition"] == "explicitly_unrepresented" and not row.get("action")
        for row in omitted.values()), "different explicit measured omitted native linked task groups")
    task_refs = [ref_key(ref) for row in task_rows for ref in row["ordered_effect_units"]]
    req(source_only.isdisjoint(task_refs) and set(omitted).issubset(task_refs),
        "source-only exclusions masquerade as native executable task groups")
    by_owner = {r["id"]: r for r in sidecar["owners"]}
    tasks_by_owner = {r["owner"]: r["actual_linked_task"] for r in task_rows}
    for key, row in omitted.items():
        owner = by_owner[key[0]]
        task = tasks_by_owner[key[0]]
        group = {"Domain": "go2rust-fixed-linked-native-omission-group/v1", "Path": owner["path"],
                 "SourceSHA": owner["source_sha256"], "NativeReceiptSHA": native_receipt_sha,
                 "BinarySHA": native_binary_sha, "Task": task}
        digest = sha(json.dumps(group, ensure_ascii=False, separators=(",", ":")).encode())
        req(row["native_task_group_sha256"] == digest and row["unit"] == "native-linked-task-group:" + digest,
            "different exact actual omitted native task-group origin")
    req(set(sidecar["no_linked_executable_invocation"]) == set(owner_rows) - set(tasks_by_owner)
        and len(sidecar["no_linked_executable_invocation"]) == 64
        and len(sidecar["source_only"]) == 3253
        and {(owner_rows[x["owner"]], x["unit"]) for x in sidecar["static_read"]} ==
            {("encoding/binary", "encoding/binary:binary.go:1992:variable:LittleEndian"),
             ("runtime", "target-constant-GOARCH")}
        and len(sidecar["static_read"]) == 2 and len(sidecar["lazy"]) == 2 and not sidecar["static"],
        "different actual omitted/noninvoked, static-read or lazy effect roster")
    actions = sidecar["represented_startup_actions"]
    root = nd.raw(generated / nd.rel(sidecar["root_rust"]))
    req(sidecar["root_rust"] == "src/main.rs" and actions, "missing generated actual startup actions")
    req(root.count(b"fn main() {\n") == 1, "different actual Rust root command entry")
    start = root.index(b"fn main() {\n") + len(b"fn main() {\n")
    actual_action_keys = []
    for row in actions:
        key = ref_key(row)
        e = effect_map[key]
        req(e["disposition"] == "represented" and e["phase"] in ("task", "static")
            and row["action"] == e["action"] and row["rust_start"] == start
            and row["rust_end"] > start and row["rust_end"] <= len(root)
            and sha(root[start:row["rust_end"]]) == row["rust_sha256"],
            "different actual startup action emission or omitted effect action")
        start = row["rust_end"]
        actual_action_keys.append(key)
    req(len(actual_action_keys) == len(set(actual_action_keys)) == 10
        and actual_action_keys == [k for k in task_refs if effect_map[k]["disposition"] == "represented"]
        and [owner_rows[k[0]] for k in actual_action_keys] ==
            ["iter", "hash/crc32", "hash/crc32", "hash/crc32",
             "github.com/tree-db/go-crc32-asm", "github.com/tree-db/go-crc32-asm",
             "treedb.dev/internal/crc", "treedb.dev/internal/crc",
             "treedb.dev/engine/page", "treedb.dev/engine/page"]
        and set(actual_action_keys) == {k for k, e in effect_map.items()
                if e["disposition"] == "represented" and e["phase"] in ("task", "static")},
        "different complete represented actual startup action census")
    seen_sites, by_rust_file, roles = set(), {}, {}
    for site in sidecar["emitted_operation_sites"]:
        key = (site["caller_symbol"], site["block"], site["instruction"])
        req(key not in seen_sites, "duplicate actual physical emitted operation site")
        seen_sites.add(key)
        by_rust_file.setdefault(site["rust_file"], []).append((site["rust_start"], site["rust_end"]))
        roles[site["role"]] = roles.get(site["role"], 0) + 1
        source = nd.raw(reader / nd.rel(site["go_file"]))
        span = site["go_span"]
        body = nd.raw(generated / nd.rel(site["rust_file"]))
        req(0 <= span["Start"] < span["End"] <= len(source)
            and 0 <= site["rust_start"] < site["rust_end"] <= len(body)
            and sha(body[site["rust_start"]:site["rust_end"]]) == site["rust_sha256"],
            "different actual source/physical Rust operation span")
        linked_required.add(site["rust_file"])
    for ranges in by_rust_file.values():
        ordered = sorted(ranges)
        req(all(a[1] <= b[0] for a, b in zip(ordered, ordered[1:])), "overlap in actual emitted operation sites")
    req(roles.get("errors-new") == 6 and roles.get("errors-new-init-store") == 6
        and roles.get("crc32-call-MakeTable") == 2 and roles.get("crc32-root-store") == 2,
        "different actual canonical source constructor/store site census")
    for row in sidecar["runtime_assets"]:
        nd.raw(generated / nd.rel(row["path"]), row["bytes"], row["sha256"])
        linked_required.add(row["path"])
    if "selected_value_roles" in profile:
        req(all(roles.get(name) == count for name, count in profile["selected_value_roles"].items()),
            "different actual selected Meta source operation census")
        root_sha = sidecar.get("immutable_root_startup_sha256")
        req(isinstance(root_sha, str) and len(root_sha) == 64 and all(c in "0123456789abcdef" for c in root_sha),
            "missing actual immutable original error-root startup proof")
        cargo = {row["path"]: row for row in sidecar["cargo_assets"]}
        req(len(cargo) == len(sidecar["cargo_assets"]) == 2 and set(cargo) == set(profile["cargo_assets"]),
            "different actual selected source Cargo pair")
        for path, expected_sha in profile["cargo_assets"].items():
            row = cargo[path]
            req(row["sha256"] == expected_sha, "different actual selected Cargo identity")
            nd.raw(generated / nd.rel(path), row["bytes"], expected_sha)
        req("src/go_selected_sha256.rs" in linked_required, "missing actual selected SHA runtime source")
    for row in sidecar["licenses"]:
        nd.raw(generated / nd.rel(row["path"]), row["bytes"], row["sha256"])
    manual_path = reader / nd.rel(profile["manual_path"])
    manual = nd.object_json(nd.raw(generated / "go2rust-manual-adapters.json"))
    regions = nd.object_json(nd.raw(generated / "go2rust-manual-unsafe-regions.json"))
    explicit = nd.object_json(nd.raw(manual_path))
    req(manual["schema"] == "go2rust-manual-adapters/receipt-v2"
        and manual["manifest_sha256"] == sha(nd.raw(manual_path))
        and manual["manual_bodies"] == len(profile["manual_bodies"]) == len(manual["adapters"])
        and len(manual["initializers"]) == 1 and manual["manual_initializer_actions"] == 1
        and regions["schema"] == "go2rust-manual-unsafe-regions/v1"
        and regions["manifest_sha256"] == manual["manifest_sha256"]
        and len(regions["omitted_declarations"]) == profile["omissions"],
        "different actual explicit local owned body/initializer/omission proof")
    req({row["function"] for row in manual["adapters"]} == profile["manual_bodies"]
        and {row["variable"] for row in manual["initializers"]} == {"nativeLittleEndian"},
        "different actual original local handwritten boundary")
    req([row["entry"] for row in regions["omitted_declarations"]] == explicit["omissions"],
        "different exact actual explicit dead-source omissions")
    body_spec = {x["function"]: x for x in explicit["adapters"]}
    init_spec = {x["variable"]: x for x in explicit["initializers"]}
    for row in [*manual["adapters"], *manual["initializers"]]:
        spec = body_spec[row["function"]] if "function" in row else init_spec[row["variable"]]
        impl = nd.raw(generated / nd.rel(row["source_path"]))
        wrapper = nd.raw(generated / nd.rel(row["wrapper_path"]))
        req(sha(impl) == spec["rust_sha256"] and b"#[forbid(unsafe_code)]" in wrapper
            and "unsafe" not in manual_verifier.rust_tokens(impl.decode()),
            "different actual explicitly pinned safe native Rust adapter source/wrapper")
        if "function" in row:
            manual_verifier.exact_symbol_bridge(generated / counterparts[spec["go_file"]],
                                                row["symbol"], row["function"], row["module"])
        linked_required.update([row["source_path"], row["wrapper_path"]])
    for row in regions["omitted_declarations"]:
        spec = row["entry"]
        source = nd.raw(reader / nd.rel(spec["go_file"]), digest=spec["go_sha256"])
        span = row["declaration"]
        req(row["role"] == "omitted_unreached" and 0 <= span["Start"] < span["End"] <= len(source),
            "different actual explicit original omitted declaration span")
    readonly_path = manual.get("readonly_runtime_path")
    req(isinstance(readonly_path, str) and readonly_path, "missing actual shared readonly byte bridge")
    nd.raw(generated / nd.rel(readonly_path), digest=manual["readonly_runtime_sha256"])
    linked_required.update(["src/main.rs", "src/go_iter_startup.rs", readonly_path])
    nd.emit_json(evidence / "actual-selected-site-action-owners.json", {
        "typed_ir": common, "source_counterparts": len(mapped), "linked_tasks": len(task_rows),
        "explicit_source_only_effects": len(source_only), "omitted_native_task_groups": len(omitted),
        "represented_startup_actions": actions, "actual_operation_sites": len(sidecar["emitted_operation_sites"]),
        "manual_bodies": len(manual["adapters"]), "manual_initializers": len(manual["initializers"]),
        "omitted_unreached_declarations": len(regions["omitted_declarations"]),
        "required_linked_rust_sources": sorted(linked_required)})
    return linked_required


def validate_maintenance(nd, generated, reader, compiler_pin, selected, baseline_stdout, repeat_stdout):
    """Read actual maintenance/ownership receipts, not a replacement policy."""
    marker = "go2rust-generated-ownership.json"
    report = nd.object_json(nd.raw(generated / "go2rust-manual-maintenance.json"))
    ownership = nd.object_json(nd.raw(generated / marker))
    manual = nd.object_json(nd.raw(generated / "go2rust-manual-adapters.json"))
    regions = nd.object_json(nd.raw(generated / "go2rust-manual-unsafe-regions.json"))
    capsule_raw = nd.raw(generated / "go2rust-dependency-capsules.json")
    capsule = nd.object_json(capsule_raw)
    mappings = nd.object_json(nd.raw(generated / "go2rust-manifest.json"))
    names = [item["go"] for item in mappings["files"]] + ["go.mod", "go.sum"]
    req(len(names) == len(set(names)) == 14, "different exact maintenance source profile census")
    selected_go = [{"Path": name, "SHA256": sha(nd.raw(reader / nd.rel(name)))} for name in sorted(names)]
    source_profile = {"Files": selected_go, "GoVersion": "go1.26.3", "GoOS": "linux",
                      "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
    req(report["source_sha256"] == sha(json.dumps(source_profile, separators=(",", ":")).encode()),
        "different exact maintenance source profile")
    req(report["schema"] == "go2rust-manual-maintenance/v2" and report["entry_package"] == MAIN
        and report["compiler_sha256"] == compiler_pin["sha256"]
        and report["manual_manifest_sha256"] == manual["manifest_sha256"]
        and report["candidate_id"] == "" and report["explicitly_promoted"] == []
        and report["manual_bodies"] == 2 and report["generated_bodies"] > 0
        and report["manual_initializers"] == 1 and report["mixed_initializer_owners"] == 1,
        "different actual v3 maintenance command/ownership report")
    req(report["dependency_capsule"] == {
        "manifest_sha256": capsule["manifest_sha256"], "native_receipt_sha256": NATIVE_SPEC_SHA,
        "native_binary_sha256": NATIVE_BINARY_SHA, "source_snapshot_sha256": NATIVE_SOURCE_SHA,
        "receipt_sha256": sha(capsule_raw)}
        and report["omission_receipt_sha256"] == sha(nd.raw(generated / "go2rust-manual-unsafe-regions.json")),
        "different maintenance dependency/source/omission authority")
    rows = [r for r in report["declarations"] if r["ownership"] == "manual"]
    init = report["initializers"]
    req(len(rows) == 2 and len(init) == 1 and
        {r["id"] for r in rows} == {"go.func/v1:treedb.dev/engine/page#DecodeHeader",
                                  "go.func/v1:treedb.dev/engine/page#DecodeValuePtr"}
        and init[0]["id"] == "go.init-value/v1:treedb.dev/engine/page#nativeLittleEndian"
        and init[0]["ownership"] == "manual_initializer",
        "different stable actual manual body/initializer identities")
    witness = init[0].get("checked_semantics_sha256")
    req(isinstance(witness, str) and len(witness) == 64
        and all(c in "0123456789abcdef" for c in witness),
        "missing exact current checked initializer semantic witness")
    req(ownership["schema"] == "go2rust-generated-ownership/v1"
        and isinstance(ownership["files"], list), "different managed output inventory")
    owned = {r["path"]: r for r in ownership["files"]}
    req(len(owned) == len(ownership["files"])
        and list(owned) == sorted(owned) and set(owned) == set(selected) - {marker},
        "different complete actual generated file ownership census")
    for name, rec in owned.items():
        nd.raw(generated / nd.rel(name), rec["bytes"], rec["sha256"])
    pairs = set()
    actual_assets = {r["function"]: r for r in manual["adapters"]}
    actual_assets.update({r["variable"]: r for r in manual["initializers"]})
    for row in rows + init:
        key = row.get("function", row.get("variable"))
        site = actual_assets[key]
        input_name = "cmd/page_wire_probe/" + site["input_rust_file"]
        req(row["package"] == site["go_package"] and row["go_file"] == site["go_file"]
            and row["go_sha256"] == site["go_sha256"]
            and row["rust_input"] == input_name and row["rust_sha256"] == site["rust_sha256"]
            and row["wrapper_path"] == site["wrapper_path"] and row["snapshot_path"] == site["source_path"]
            and row["counterpart"] == site["original_rust"],
            "different actual maintenance bridge/source counterpart")
        nd.raw(reader / nd.rel(row["go_file"]), digest=row["go_sha256"])
        nd.raw(reader / nd.rel(input_name), digest=row["rust_sha256"])
        if "variable" in row:
            req(row["init_ordinal"] == site["init_ordinal"] and row["go_result"] == site["go_result"]
                and row["init_owner_counterpart"] == site["init_owner_rust"],
                "different original initializer action/owner")
        for path, role in ((row["wrapper_path"], "manual_wrapper"), (row["snapshot_path"], "manual_snapshot")):
            item = owned[path]
            req(item["role"] == role and item["owner"] == row["id"] and item["input"] == input_name
                and item["input_sha256"] == row["rust_sha256"], "different physical manual asset owner")
            pairs.add(path)
    req({name for name, item in owned.items() if item["role"] in ("manual_wrapper", "manual_snapshot")} == pairs,
        "unexpected maintained manual artifact")
    omitted = {r["id"]: r for r in report["omissions"]}
    req(len(omitted) == len(report["omissions"]) == 3, "different exact maintenance omission census")
    req(len({row["go_file_version"] for row in rows + init + list(omitted.values())}) == 1
        and all(row["go_file_version"] in ("go1.26", "go1.26.0") for row in rows + init + list(omitted.values())),
        "different actual effective checked Go language version of same original page file")
    for site in regions["omitted_declarations"]:
        spec = site["entry"]
        receiver, name = spec["receiver_type"], spec["function"]
        key = ("go.method/v1:" + spec["package"] + "#" + receiver + "." + name if receiver else
               "go.func/v1:" + spec["package"] + "#" + name)
        row = omitted[key]
        source = nd.raw(reader / nd.rel(spec["go_file"]), digest=spec["go_sha256"])
        span = site["declaration"]
        req(row["ownership"] == "omitted_unreached" and row["package"] == spec["package"]
            and row["receiver_type"] == receiver and row["function"] == name and row["pointer"] == spec["pointer"]
            and row["go_file"] == spec["go_file"] and row["go_sha256"] == spec["go_sha256"]
            and row["declaration_sha256"] == sha(source[span["Start"]:span["End"]]),
            "different actual omitted declaration maintenance identity")
    expected_summary = ("fresh regeneration: %d unchanged, 0 changed, 0 added, 0 removed in new output; "
                        "previous output retained\n" % len(owned)).encode()
    req(baseline_stdout.startswith(b"typed-ir: generated 12 Go source counterparts\nmanual-maintenance: ")
        and b"candidate " not in baseline_stdout
        and repeat_stdout == baseline_stdout + expected_summary,
        "different actual human fresh-regeneration report")
    return {"maintenance_report_sha256": sha(nd.raw(generated / "go2rust-manual-maintenance.json")),
            "ownership_sha256": sha(nd.raw(generated / marker)), "entry_package": MAIN,
            "manual_bodies": len(rows), "manual_initializers": len(init),
            "checked_initializer_semantics_sha256": witness,
            "omitted_unreached_declarations": len(omitted), "managed_files": len(owned),
            "actual_previous_generation_compared": True, "candidate_admission": False}


def main():
    global _PHASE, _PROOF
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("source-artifact", "native-artifact", "candidate-artifact", "repository", "policy-index", "evidence"):
        parser.add_argument("--" + name, required=True, type=Path)
    parser.add_argument("--manual-maintain", action="store_true",
                        help="check actual v3 hand/generated ownership and fresh previous regeneration")
    a = parser.parse_args()
    req(sys.platform == "linux" and os.uname().machine == "x86_64", "different pinned qualification host")
    repo = a.repository.resolve(strict=True)
    tools = repo / "scripts/verify"
    nd = load_exact(tools / "capture-treedb-page-native-baseline.py", NATIVE_DRIVER_SHA, "page_native_helpers")
    collector = nd.module(tools / "capture-treedb-page-library-selection.py", nd.COLLECTOR_SHA, "page_rejoin_collector")
    restore = nd.module(tools / "restore-treedb-page-retained-preseed.py", nd.RESTORE_SHA, "page_rejoin_restore")
    freezer = nd.module(tools / "prepare-treedb-page-wire-input.py", nd.FREEZER_SHA, "page_rejoin_freezer")
    author = load_exact(tools / "verify-typed-ir.py", AUTHOR_SHA, "page_independent_author")
    manual = load_exact(tools / "verify-typed-ir-manual.py", MANUAL_VERIFIER_SHA, "page_independent_manual")
    policy = load_exact(tools / "prepare-treedb-page-final-capsule-policy.py", POLICY_HELPER_SHA, "page_explicit_policy")
    proof = a.evidence
    req(proof.is_absolute() and proof.parent == proof.parent.resolve(strict=True)
        and not proof.exists() and not WORK.exists() and WORK.parent == WORK.parent.resolve(strict=True),
        "different canonical fresh qualification roots")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    WORK.mkdir(mode=0o700)
    _PHASE = "exact_prior_source_and_native_restore"
    req(a.source_artifact == WORK.parent / "retained-treedb-page-native-input.zip"
        and sha(nd.raw(a.source_artifact, SOURCE_ARTIFACT_BYTES)) == SOURCE_ARTIFACT_SHA,
        "different actual prior source artifact path/bytes")
    base, custody, _, _, known = nd.restore_and_project(types.SimpleNamespace(
        artifact=a.source_artifact, assets=repo / "testdata/typed_ir/treedb_page_wire_native"),
        WORK, collector, restore, freezer)
    reader, native_proof, frozen, native_source, linked, source_census, env = restore_native(
        nd, collector, freezer, a.native_artifact, WORK, proof, base)
    goroot, modcache, go = custody / "toolchain/go", custody / "preseed/modcache", custody / "toolchain/go/bin/go"
    for key in ("GOPATH", "HOME", "TMPDIR"):
        Path(env[key]).mkdir()
    req(env == {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(WORK / "home"),
           "TMPDIR": str(WORK / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(WORK / "gopath"), "GOMODCACHE": str(modcache),
           "GOCACHE": str(WORK / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""},
        "different exact actual native reader process profile")
    nd.readonly(base)
    nd.readonly(modcache)
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    # Rejoin the actual same physical source and native export archive
    # identities; fresh Go list is cache-only metadata, never native build.
    _PHASE = "actual_same_reader_source_export_rejoin"
    listed = nd.command(proof, "actual-reader-rejoin-go-list",
                        [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", SELECTOR],
                        reader, env)[0]
    req(nd.snapshot(WORK, collector, listed, reader, SELECTOR, env) == native_source
        and nd.census(reader) == source_census, "native and actual compiler selected source/archive identity drift")
    req(nd.effective(proof, "actual-reader-rejoin-go-env", go, reader, env) ==
        nd.object_json(nd.raw(native_proof / "go-env-before.stdout")),
        "different native and translation effective Go profile")
    # Compiler itself is built once from the current normal PR, with the
    # same authenticated retained Go distribution and an isolated cache.
    _PHASE = "actual_candidate_compiler_build"
    compiler_cache = proof / "compiler-gocache"
    compiler_cache.mkdir()
    compiler = proof / "go2rust"
    compiler_env = dict(env, GOCACHE=str(compiler_cache))
    nd.command(proof, "compiler-build", [go, "build", "-p=2", "-mod=readonly", "-trimpath",
                "-buildvcs=false", "-o", compiler, "."], repo, compiler_env, timeout=600)
    compiler_pin = nd.record(compiler)
    # The policy helper is itself exact reviewed source and input data.
    # The first explicit manifest has NO observer authority.
    manifest = reader / "cmd/page_wire_probe/dependency-capsules.json"
    actual_policy, allowed = policy.explicit_source_policy(a.policy_index, POLICY_INDEX_SHA, native_source, linked,
                                                            a.candidate_artifact)
    req(actual_policy["provider_observers"] == [], "pre-emission source manifest must contain no observer authority")
    nd.emit(manifest, policy.canonical_manifest(actual_policy))
    nd.emit(proof / "pre-emission-source-manifest.json", nd.raw(manifest))
    manual_path = reader / "cmd/page_wire_probe/page-local-adapters.json"
    def translation(out):
        return [compiler, "translate", "--backend", "typed-ir", "--source", reader, "--package", SELECTOR,
                "--tests", "omit", "--postprocess", "none", "--out", out,
                "--manual-adapters", manual_path, "--manual-dependency-capsules", manifest,
                "--native-init-evidence", native_proof / "native-artifact.json"]
    _PHASE = "fail_closed_actual_pre_emission_observer_census"
    no_output = proof / "no-observer-output"
    result = compile_attempt(nd, proof, "pre-emission-census", translation(no_output), reader, env, True)
    observed = observed_census(nd, result, manifest, no_output)
    nd.emit_json(proof / "ACTUAL-OBSERVER-CENSUS.json", observed)
    # Deterministically bind only the concrete measured role/package rows
    # within the previously independently reviewed exact allowed policy.
    # The same compiler separately checks the complete explicit manifest.
    observer_specs = policy.bind_observer_census(observed["roles"], allowed)
    req([{k: row[k] for k in ("role", "observed_packages")} for row in observer_specs] ==
        observed["roles"], "different actual explicit validated observer scope")
    actual_policy["provider_observers"] = observer_specs
    manifest.unlink()
    nd.emit(manifest, policy.canonical_manifest(actual_policy))
    nd.emit(proof / "FINAL-DEPENDENCY-CAPSULE-MANIFEST.json", nd.raw(manifest))
    nd.readonly(reader)
    expected_with_manifest = dict(source_census)
    expected_with_manifest[manifest.relative_to(reader).as_posix()] = {
        "bytes": manifest.stat().st_size, "sha256": sha(nd.raw(manifest))}
    req(nd.census(reader) == expected_with_manifest, "original frozen reader source changed")
    _PHASE = "actual_final_explicit_dependency_capsule_translation"
    generated, repeat = proof / "generated", proof / "repeat"
    maintenance_stdout = []
    for ordinal, target in enumerate((generated, repeat), 1):
        argv = translation(target)
        if a.manual_maintain:
            argv += ["--manual-maintain"]
            if ordinal == 2:
                argv += ["--manual-previous", generated]
        result = compile_attempt(nd, proof, "translate-" + str(ordinal), argv, reader, env, False)
        if a.manual_maintain:
            req(result.stderr == b"", "unexpected v3 maintenance diagnostics")
            maintenance_stdout.append(result.stdout)
        req(nd.record(compiler) == compiler_pin and nd.census(reader) == expected_with_manifest,
            "actual source/compiler changed during final translation")
    selected = manual.generated_snapshot(generated)
    req(manual.generated_snapshot(repeat) == selected,
        "different repeated generated crate physical bytes")
    required = validate_generated(nd, manifest, proof, generated, reader, source_census, native_source,
                                  linked, observer_specs, observed, manual)
    if a.manual_maintain:
        nd.emit_json(proof / "MAINTENANCE-REGENERATION.json",
                     validate_maintenance(nd, generated, reader, compiler_pin, selected, *maintenance_stdout))
    nd.emit_json(proof / "GENERATED-SNAPSHOT.json", selected)
    nd.emit(proof / "LICENSE-TreeDB", nd.raw(reader / "LICENSE"))
    req(nd.snapshot(WORK, collector, listed, reader, SELECTOR, env) == native_source
        and collector.check_known_sources(goroot, modcache, collector.module_sums(base)) == known,
        "actual selected source/export/module proof changed during translation")
    # Rust qualification is deliberately detached from the selected Go
    # source and original canonical Go toolchain/cache paths.
    _PHASE = "detach_original_go_paths"
    original_paths = (reader, base, goroot, modcache, WORK / "gocache", compiler_cache)
    detached_paths = {}
    # Keep each read-only directory in its original parent. Moving it to
    # a different parent would require changing its own read-only '..'.
    for path in original_paths:
        detached = path.with_name(path.name + "-detached-after-translation")
        req(not os.path.lexists(detached), "detached Go custody path already exists")
        req(path.is_dir() and not path.is_symlink(), "different original Go custody directory")
        path.rename(detached)
        req(not os.path.lexists(path) and detached.is_dir() and not detached.is_symlink(),
            "selected Go source/cache/toolchain remains at actual translated path")
        detached_paths[path] = detached
    req(nd.census(detached_paths[reader]) == expected_with_manifest,
        "different source custody after removing original build paths")
    _PHASE = "actual_go_free_rust_debug_release"
    rustup = Path(shutil.which("rustup") or "").resolve(strict=True)
    tool_env = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "RUSTUP_TOOLCHAIN": "1.93.1"}
    rust = Path(nd.command(proof, "rustc-path", [rustup, "which", "rustc"], proof, tool_env)[0]
                .decode().strip()).resolve(strict=True)
    cargo = Path(nd.command(proof, "cargo-path", [rustup, "which", "cargo"], proof, tool_env)[0]
                 .decode().strip()).resolve(strict=True)
    rust_tools, empty_path, cargo_home, rust_tmp = (proof / "rust-tools", proof / "empty-path",
                                                     proof / "cargo-home", proof / "rust-tmp")
    for d in (rust_tools, empty_path, cargo_home, rust_tmp):
        d.mkdir()
    tool_paths = {}
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "ar", "as", "ld"):
        path = rust.parent / name if name in ("cargo", "rustc", "rustdoc") else Path(shutil.which(name) or "")
        real = path.resolve(strict=True)
        req(real.is_file() and os.access(real, os.X_OK), "missing actual individual Rust build tool")
        (rust_tools / name).symlink_to(real)
        tool_paths[name] = str(real)
    clean = {"PATH": str(rust_tools), "HOME": str(cargo_home), "CARGO_HOME": str(cargo_home),
             "TMPDIR": str(rust_tmp), "RUSTC": str(rust), "LC_ALL": "C", "TZ": "UTC",
             "CARGO_NET_OFFLINE": "true", "RUSTUP_TOOLCHAIN": "1.93.1"}
    clean_run = dict(clean, PATH=str(empty_path))
    req(not shutil.which("go", path=clean["PATH"]) and not shutil.which("go", path=clean_run["PATH"]),
        "Go is present on actual Rust build/run PATH")
    req(nd.command(proof, "rustc-version", [rust, "--version"], proof, clean)[0].startswith(b"rustc 1.93.1 ")
        and nd.command(proof, "cargo-version", [cargo, "--version"], proof, clean)[0].startswith(b"cargo 1.93.1 "),
        "different actual pinned Rust/Cargo toolchain")
    nd.emit_json(proof / "RUST-TOOL-CUSTODY.json", {"compiler": compiler_pin, "rust_tools": tool_paths,
                 "build_env": clean, "run_env": clean_run, "go_on_rust_path": False,
                 "original_selected_source_available_at_original_path": False,
                 "original_go_toolchain_available_at_original_path": False})
    target = proof / "target"
    outputs = {}
    for mode in ("debug", "release"):
        req(manual.generated_snapshot(generated) == selected, "generated source changed before Rust build")
        args = [cargo, "build", "--locked", "--offline", "--target-dir", target]
        if mode == "release":
            args.append("--release")
        nd.command(proof, mode + "-build", args, generated, clean, timeout=600, silent=False)
        exe, dep = target / mode / "go2rust-output", target / mode / "go2rust-output.d"
        raw_dep = nd.raw(dep)
        actual_paths, dependencies = manual.exact_prerequisites(raw_dep, dep, exe, generated, selected,
                                      author.bound_dependency_sources, author.cargo_dependency_words)
        req({generated / rel for rel in required}.issubset(actual_paths),
            "missing actual linked original counterpart or explicit capsule/manual Rust implementation")
        nd.emit(proof / (mode + "-sources.d"), raw_dep)
        nd.emit_json(proof / (mode + "-actual-source-prerequisites.json"), dependencies)
        exe_pin = nd.record(exe)
        stdout, stderr = nd.command(proof, mode + "-run", [exe], empty_path, clean_run,
                                    timeout=30, silent=False)
        req((stdout, stderr) == (nd.raw(frozen / "expected-reader.stdout"),
                                 nd.raw(frozen / "expected-reader.stderr"))
            and (stdout, stderr) == (nd.raw(native_proof / "process.stdout"),
                                     nd.raw(native_proof / "process.stderr"))
            and nd.record(exe) == exe_pin and manual.generated_snapshot(generated) == selected,
            "Go-free Rust output/source differs from exact prior native reader/frozen expected stream")
        nd.emit(proof / (mode + "-go2rust-output"), nd.raw(exe))
        outputs[mode] = {"binary": exe_pin, "status": 0, "stdout_sha256": sha(stdout),
                         "stderr_sha256": sha(stderr), "prerequisites": len(actual_paths)}
    req(nd.census(detached_paths[reader]) == expected_with_manifest and nd.record(compiler) == compiler_pin
        and nd.raw(native_proof / "native.bin", digest=NATIVE_BINARY_SHA)
        and all(not os.path.lexists(path) for path in original_paths),
        "original frozen source/native artifact or generated compiler custody changed")
    nd.emit_json(proof / "RESULT.json", {
        "schema": "treedb-page-wire-go-free-rust-positive/v1", "status": "PASS",
        "native_binary_sha256": NATIVE_BINARY_SHA, "native_receipt_sha256": NATIVE_SPEC_SHA,
        "frozen_input_sha256": FREEZE_SHA, "native_reader_reexecution": False,
        "source_snapshot_sha256": NATIVE_SOURCE_SHA, "native_source_rows": 98,
        "final_manifest_sha256": sha(nd.raw(proof / "FINAL-DEPENDENCY-CAPSULE-MANIFEST.json")),
        "capsule_receipt_sha256": sha(nd.raw(generated / "go2rust-dependency-capsules.json")),
        "original_go_source_counterparts": 12, "ordinary_native_expected_bytes_equal": True,
        "repeated_generated_source_byte_identical": True, "rust": outputs,
        "go_on_rust_path": False, "selected_go_source_hidden": True,
        "database_execution": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, RuntimeError,
            subprocess.TimeoutExpired, zipfile.BadZipFile) as exc:
        result = {"schema": "treedb-page-wire-go-free-rust/stop-v1", "phase": _PHASE,
                  "reason": str(exc), "native_reader_reexecution": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(result, file, sort_keys=True)
                file.write("\n")
        print(json.dumps(result, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
