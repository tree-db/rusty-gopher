#!/usr/bin/env python3
"""Independent physical receipt check for the frozen #871 root-record output.

No Go/Rust command, compiler invocation, native replay, database decode, or
manual implementation is performed here. The caller supplies exact retained
#871/#872 inputs and a newly emitted, not-yet-built ordinary Rust project.
Compiler proofs are checked for actual source/native/physical-output custody;
a receipt hash by itself is not a runtime or source-effect proof.
"""
import hashlib
import json
import re
import stat
from pathlib import Path, PurePosixPath


SOURCE_SHA = "7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
LINKED_SHA = "c326a57883bbeeb641ed35b23fcf99e3671d37ecea169d9e6c7b02c87f167ef9"
BINARY_SHA = "a4fb66834613e3075dbff3cd3a7ea4066c81b92906967003b71605f550e01fc7"
SELECTION_SHA = "d6919f76d4eece9b07c7f71861ef9d05cedce1ea041c50cfa65a6d5abbeafc99"
ORIGINAL_NATIVE_SHA = "77ea0ca0c23423047fa391d9cf1ef50ef39bbfa5cd2f0180f97d8f769597fbb4"
CANDIDATE_SHA = "1798a65406ee7a98eb76eb3c809833a914998f45900faf21a7bcd8774def2fe9"
LOCAL_V3_SHA = "86e6a67f457b422ce0a5a89d2baa95e434c3b1ddf66a30d19089905d12e8ba6f"
MANUAL_HELPER_SHA = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
MAIN = "treedb.dev/cmd/page_root_record_probe"
READONLY = "treedb.dev/readonly"
PAGER = "treedb.dev/internal/pager"
PAGE = "treedb.dev/engine/page"
CRC = "treedb.dev/internal/crc"
GENERATED = {MAIN, READONLY, PAGE, CRC}
DECODER_FILE = "readonly/readonly.go"
DECODER_START, DECODER_END = 20613, 23768
DECODER_SHA = "b79cd2b81dab51d49c576335e39482445c7fd660d1648c1d729ba60cb4a81298"
PROBE_FILE = "readonly/zz_go2rust_root_record_probe.go"
PROBE_SHA = "ced0cf869eab135422de3389361f179b4f6e7b865a6c668c16fb5361ab5322c1"
RESOURCE_IDS = {
    "open": ("OpenReadOnly", "go.func/v1:" + PAGER + "#OpenReadOnly"),
    "set_verify": ("SetVerifyOnRead", "go.method/v1:" + PAGER + "#Pager.SetVerifyOnRead"),
    "count": ("PageCount", "go.method/v1:" + PAGER + "#Pager.PageCount"),
    "get": ("Get", "go.method/v1:" + PAGER + "#Pager.Get"),
    "close": ("Close", "go.method/v1:" + PAGER + "#Pager.Close"),
}
ROOT_ERRORS = {
    "file_size": ("ErrFileSize", b"file size is not a multiple of page size"),
    "out_of_bounds": ("ErrPageOutOfBounds", b"page index out of bounds"),
}
# Independently authenticated D manual input/kernel bytes and static
# expected ABI wrapper bytes from the exact F wrapper source. The
# actual generated wrapper bytes remain to be measured by this proof.
RESOURCE_KERNEL = (17380, "cf055ee3491673ce1fc1af6bcc9b4ba6789499432f238a935d68bfbd74629fa1")
RESOURCE_HAND_SHA = {
    "open": "decf9500c4fa1f93044ab256c39f95b4c5cf6484601896cac50b31f80444d5fb",
    "set_verify": "0bb81db2c07fed4f330e98e3f928cd464dcf5190fe9e3606e115356ac4ef7202",
    "count": "d0983857cbb23cb4d86baf28ff7528fbfec01b23732e7bacbc2df69b378a88ad",
    "get": "0815e92e9274c624a744f12cfaf26beeacd718c5b83c544fc17c04fa56d3b28e",
    "close": "12df23cf9bd7d7fe9b88868ff6b7cdff85c812147a846b2d1bc7411d9cc37b15",
}
RESOURCE_WRAPPER = {
    "open": (1213, "511cddf8d7d5e497df2dad0c38bf749f804c351bd20ca961375847bc12dc652d"),
    "set_verify": (1087, "96214f8b9814a79fb89d3844e4fc99ce8453df4d0e179b6b54c5956fa960868a"),
    "count": (1035, "af525b467ffecffc24aaa9fbc003fdc09fdf139a44f39a3a585cbe8f7333a9cf"),
    "get": (1365, "4d54640f9d465a89766e9a5e3999e4274c1cdfc00a0b4fb5fcf3bcfa86b8bd00"),
    "close": (1100, "5a00f805ee431587788de4a2f06968e1a821fbdf3497521550c998c5aeb5fd4e"),
}
REPRESENTED_TASK_OWNERS = ["iter", "hash/crc32", "github.com/tree-db/go-crc32-asm", CRC, PAGE]
LOCAL_OMITTED_TASKS = {"treedb.dev/internal/lockfile", "treedb.dev/internal/node", "treedb.dev/internal/tree"}


def req(ok, message):
    if not ok:
        raise ValueError(message)


def sha(body):
    return hashlib.sha256(body).hexdigest()


def digest_string(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def compact(value):
    body = json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    # Go encoding/json escapes HTML-sensitive and line-separator runes.
    return (body.replace(b"&", b"\\u0026").replace(b"<", b"\\u003c").replace(b">", b"\\u003e")
            .replace("\u2028".encode("utf-8"), b"\\u2028").replace("\u2029".encode("utf-8"), b"\\u2029"))


def unique(rows, key, description):
    out = {key(row): row for row in rows}
    req(len(out) == len(rows), "duplicate " + description)
    return out


def root(path):
    p = Path(path)
    req(p.is_absolute() and p == p.resolve(strict=True) and p.is_dir(),
        "different canonical directory: " + str(p))
    return p


def relative(name):
    req(isinstance(name, str) and name and "\\" not in name and "\x00" not in name,
        "invalid physical relative path")
    p = PurePosixPath(name)
    req(not p.is_absolute() and p.as_posix() == name and all(x not in (".", "..") for x in p.parts)
        and p.parts, "noncanonical physical relative path: " + name)
    return Path(*p.parts)


def raw(path, want=None, size=None):
    p = Path(path)
    req(p.is_absolute() and p.resolve(strict=True) == p, "noncanonical physical file: " + str(p))
    before = p.lstat()
    req(stat.S_ISREG(before.st_mode), "nonregular physical file: " + str(p))
    data = p.read_bytes()
    after = p.lstat()
    req((before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns) ==
        (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns) and len(data) == before.st_size,
        "changed physical bytes: " + str(p))
    if want is not None:
        req(digest_string(want) and sha(data) == want, "different physical SHA: " + str(p))
    if size is not None:
        req(type(size) is int and len(data) == size, "different physical size: " + str(p))
    return data


def doc(data):
    def pairs(items):
        out = dict(items)
        req(len(out) == len(items), "duplicate JSON key")
        return out
    value = json.loads(data.decode("utf-8"), object_pairs_hook=pairs)
    req(isinstance(value, dict), "expected exact JSON object")
    return value


def source_slice(source, start, end, description):
    req(type(start) is int and type(end) is int and 0 <= start < end <= len(source),
        "different physical bounds: " + description)
    return source[start:end]


def source_file_key(row):
    return row["name"], row["role"], row["sha256"], row["bytes"]


def source_pin_key(row):
    return row["name"], row["role"], row["sha256"]


def selected_owner_sha(row):
    # Independently serialize the actual original selected package in the
    # compiler snapshot Go struct's field order (not sorted Python receipt
    # object order). This is the existing sourceSHA authority.
    keys = ("path", "name", "dir", "module_path", "module_version", "module_sum", "go_mod_sum",
            "go_mod_sha256", "go_version", "go_files", "compiled_go_files", "files", "export_path",
            "export_sha256", "imports", "import_map")
    req(set(row) == set(keys), "different original selected package snapshot fields")
    ordered = {key: row[key] for key in keys}
    file_keys = ("name", "role", "physical", "sha256", "bytes")
    ordered["files"] = []
    for file in row["files"]:
        req(set(file) == set(file_keys), "different original selected file snapshot fields")
        ordered["files"].append({key: file[key] for key in file_keys})
    ordered["import_map"] = {key: row["import_map"][key] for key in sorted(row["import_map"])}
    return sha(compact(ordered))


def member_key(row):
    return row["name"], row["kind"]


def effect_key(row):
    return row["file"], row["offset"], row["kind"], row["name"]


def ref_key(row):
    return row["owner"], row["unit"]


def require_refs(rows, expected, description):
    actual = [ref_key(row) for row in rows]
    req(len(actual) == len(set(actual)) and set(actual) == set(expected),
        "different exact " + description)
    return actual


def source_policy(source_root, native, candidate, policy):
    req(native["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
        and native["main"] == candidate["main"] == MAIN
        and native["root"] == candidate["root"] == str(source_root)
        and candidate["schema"] == "go2rust-dependency-capsules/native-selected-candidates-v1"
        and candidate["source_snapshot_sha256"] == SOURCE_SHA
        and candidate["go_list_sha256"] == SELECTION_SHA
        and candidate["no_provider_grant"] is True and candidate["source_effect_authority"] is False
        and candidate["program_execution"] is False and candidate["rust_translation"] is False
        and policy["schema"] == "go2rust-dependency-capsules/v3",
        "different actual original selected source/candidate/policy scope")
    selected = unique(native["packages"], lambda row: row["path"], "selected source owner")
    measured = unique(candidate["packages"], lambda row: row["path"], "candidate source owner")
    local_specs = unique(policy["local_packages"], lambda row: row["path"], "explicit local role")
    nonlocal_specs = unique(policy["packages"], lambda row: row["path"], "explicit nonlocal owner")
    req(list(selected) == list(measured) and len(selected) == 168
        and len(local_specs) == 18 and len(nonlocal_specs) == 150
        and set(local_specs).isdisjoint(nonlocal_specs)
        and set(local_specs) | set(nonlocal_specs) == set(selected)
        and {p for p, row in local_specs.items() if row["disposition"] == "generated"} == GENERATED,
        "different complete selected physical local/nonlocal role graph")
    sources, gen_files, omitted_files, policy_owners = {}, {}, set(), {}
    for path, actual in selected.items():
        measured_row = measured[path]
        req(actual["name"] == measured_row["name"] and actual["imports"] == measured_row["imports"]
            and actual["export_sha256"] == measured_row["export_sha256"]
            and actual["export_path"] == measured_row["export_path"]
            and measured_row["local"] == (path in local_specs),
            "different exact selected candidate package: " + path)
        files = unique(actual["files"], source_file_key, "native selected file")
        measured_files = unique(measured_row["files"], source_file_key, "candidate selected file")
        req(set(files) == set(measured_files), "different physical selected candidate files: " + path)
        spec = local_specs[path] if path in local_specs else nonlocal_specs[path]
        module = None if not actual["module_path"] else {
            "path": actual["module_path"], "version": actual["module_version"], "sum": actual["module_sum"],
            "go_mod_sum": actual["go_mod_sum"], "go_mod_sha256": actual["go_mod_sha256"], "go_version": actual["go_version"]}
        policy_module = spec.get("module")
        req(measured_row["module"] == module and measured_row["standard"] == (module is None)
            and (path in local_specs or (policy_module is None if module is None else
                isinstance(policy_module, dict) and {key: policy_module[key] for key in module} == module)),
            "different actual source/candidate/policy module identity: " + path)
        req(spec["name"] == actual["name"]
            and {source_pin_key(row) for row in spec["files"]} == {key[:3] for key in files}
            and len(spec["files"]) == len(files),
            "different complete explicit source file pins: " + path)
        if path in GENERATED:
            req(spec["provider"] == "generated_local"
                and spec["supported"] == spec["unsupported"] == spec["effects"] == [],
                "generated local owner gained a manual source disposition")
        else:
            if path in local_specs:
                req(spec["disposition"] == "source_only"
                    and spec["provider"] == ("manual_readonly_resource" if path == PAGER else "omitted_local"),
                    "different explicit local source-only ownership")
            roster = spec["supported"] + spec["unsupported"]
            req(set(unique(roster, member_key, "explicit source member")) ==
                set(unique(measured_row["members"], member_key, "actual exported candidate member")),
                "different actual complete source member dispositions: " + path)
            effects = measured_row["local_effects"] + measured_row["blockers"]
            req(set(unique(spec["effects"], effect_key, "explicit source effect")) ==
                set(unique(effects, effect_key, "actual source effect/blocker candidate")),
                "different actual complete source effect census: " + path)
            policy_owners[path] = spec
        if path in local_specs:
            for f in actual["files"]:
                if f["role"] != "go":
                    continue
                physical = Path(f["physical"])
                go_file = physical.relative_to(source_root).as_posix()
                req(physical == source_root / relative(go_file) and go_file not in sources,
                    "different original local Go physical identity")
                sources[go_file] = (f, path)
                raw(physical, f["sha256"], f["bytes"])
                if path in GENERATED:
                    gen_files[go_file] = path
                else:
                    omitted_files.add(go_file)
    req(len(gen_files) == 14 and len(omitted_files) == 93 and len(sources) == 107
        and len(policy_owners) == 164, "different actual root-record source disposition counts")
    return selected, local_specs, sources, gen_files, omitted_files, policy_owners


def generated_counterparts(generated, source_root, sources, gen_files, omitted_files):
    common = doc(raw(generated / "go2rust-typed-ir.json"))
    mappings = doc(raw(generated / "go2rust-manifest.json"))
    req(common["backend"] == "typed-ir" and common["legacy_fallback"] is False
        and common["packages"] == 4 and common["files"] == len(gen_files)
        and all(type(common[k]) is int and common[k] > 0 for k in ("functions", "blocks")),
        "different actual generated typed-IR compiler receipt")
    req(mappings["schema"] == "go2rust-manifest/v1" and mappings["backend"] == "typed-ir"
        and mappings["not_selected"] == sorted(omitted_files), "different explicit source-only Go paths")
    rows = unique(mappings["files"], lambda x: x["go"], "generated counterpart")
    req(set(rows) == set(gen_files), "different complete generated local Go counterparts")
    counterparts = {}
    for go_file, item in rows.items():
        pin, path = sources[go_file]
        rust_file = "src/go/" + go_file[:-3] + ".rs"
        req(item["package"] == gen_files[go_file] == path and item["role"] == "production"
            and item["sha256"] == pin["sha256"] and item["rust"] == rust_file,
            "different actual generated counterpart: " + go_file)
        raw(source_root / relative(go_file), pin["sha256"], pin["bytes"])
        counterpart = raw(generated / relative(rust_file))
        req(counterpart.startswith(("// Typed Go source counterpart: " + go_file + "\n").encode()),
            "different original physical counterpart header: " + go_file)
        counterparts[go_file] = rust_file
    actual_rs = set()
    for file in (generated / "src").rglob("*"):
        req(not file.is_symlink(), "symlinked generated output")
        if file.is_file() and file.suffix == ".rs":
            raw(file)
            actual_rs.add(file.relative_to(generated).as_posix())
    req({p for p in actual_rs if p.startswith("src/go/")} == set(counterparts.values()),
        "unowned or source-only generated counterpart")
    return common, counterparts, actual_rs


def linked_effects(generated, native, linked, native_spec, sidecar, selected, local_specs, policy_owners, policy, counterparts):
    req(sidecar["schema"] == "go2rust-dependency-capsules/receipt-v3"
        and sidecar["native_binary_sha256"] == BINARY_SHA
        and sidecar["source_snapshot_sha256"] == SOURCE_SHA
        and sidecar["actual_linked_init_evidence"] == linked
        and sidecar["linked_evidence_sha256"] == sha(compact(linked))
        and sidecar["original_native_manifest_sha256"] == ORIGINAL_NATIVE_SHA
        and sidecar["original_linked_metadata_sha256"] == LINKED_SHA
        and sidecar["native_process_cwd"] == native_spec["process_cwd"]
        and sidecar["native_input_freeze_sha256"] == native_spec["input_freeze_sha256"],
        "different actual fixed separate-process native receipt")
    for key in ("source_selection_sha256", "observer_scope_sha256", "graph_sha256",
                "immutable_root_startup_sha256", "inactive_type_metadata_sha256"):
        req(digest_string(sidecar[key]), "missing actual receipt digest: " + key)
    observed = [{k: row[k] for k in ("role", "observed_packages")} for row in sidecar["provider_observers"]]
    declared = [{k: row[k] for k in ("role", "observed_packages")} for row in policy["provider_observers"]]
    req(observed == declared and bool(observed)
        and all(digest_string(r["proof_sha256"]) for r in sidecar["provider_observers"]),
        "different exact bound provider observer scope")
    source_owners = unique(sidecar["source_checked_dependency_owners"], lambda x: x["path"], "source-checked owner")
    req(set(source_owners) == set(policy_owners), "different exact source-checked dependency roster")
    for path, spec in policy_owners.items():
        actual = source_owners[path]
        role = "local_source_only" if path in local_specs else spec["role"]
        req(actual["role"] == role and actual["provider"] == spec["provider"]
            and actual["supported"] == spec["supported"] and actual["unsupported"] == spec["unsupported"]
            and actual["original_source_effects"] == spec["effects"]
            and {(f["path"], f["role"], f["sha256"], f["bytes"]) for f in actual["source_files"]} ==
                {source_file_key(f) for f in selected[path]["files"]}
            and len(actual["source_files"]) == len(selected[path]["files"]),
            "different exact physical source/member/effect receipt: " + path)
    by_path = unique(sidecar["owners"], lambda x: x["path"], "fixed source graph owner")
    by_id = unique(sidecar["owners"], lambda x: x["id"], "fixed source graph owner ID")
    req(list(by_path) == list(selected) and set(by_id) == set(range(1, 169)),
        "different exact ordered selected source graph")
    local_ids = set()
    for j, (path, actual) in enumerate(by_path.items(), 1):
        req(actual["id"] == j and actual["imports"] == [by_path[x]["id"] for x in selected[path]["imports"]]
            and actual["source_sha256"] == selected_owner_sha(selected[path])
            and digest_string(actual["effect_census_sha256"]),
            "different actual source owner/direct imports: " + path)
        local_id = actual.get("local_package_id", 0)
        req(bool(local_id) == (path in GENERATED)
            and actual.get("local_source_only", False) == (path in local_specs and path not in GENERATED),
            "different actual generated vs local source-only owner identity")
        if local_id:
            req(type(local_id) is int and local_id not in local_ids, "repeated actual generated local IR ID")
            local_ids.add(local_id)
    req(local_ids == {1, 2, 3, 4}, "different actual generated local IR package IDs")
    graph_data = [sidecar["manifest_sha256"], SOURCE_SHA, sidecar["source_selection_sha256"],
                  sidecar["observer_scope_sha256"], sidecar["native_receipt_sha256"]]
    for owner in by_id.values():
        graph_data.extend([owner["path"], owner["source_sha256"], owner["effect_census_sha256"]])
    req(sidecar["graph_sha256"] == sha(compact(graph_data)), "different complete actual owner/source/effect graph digest")
    effects = unique(sidecar["effects"], ref_key, "actual source effect unit")
    phase_ids = {"static": 1, "static_read": 2, "task": 3, "lazy": 4, "source_only": 5}
    disposition_ids = {"represented": 1, "explicitly_unrepresented": 2}
    for owner in by_id.values():
        rows = [x for x in sidecar["effects"] if x["owner"] == owner["id"]]
        actual = [x["unit"] for x in rows]
        req(actual == owner["effect_units"] and (bool(actual) != bool(owner.get("no_effects_sha256")))
            and (actual or digest_string(owner["no_effects_sha256"])), "different complete owner effect census")
        if owner["path"] in GENERATED:
            census = [owner["source_sha256"], "actual local source groups"] + [x["proof_sha256"] for x in rows]
            no_effects_label = "actual empty local InitOrder and explicit init census"
        else:
            census = [owner["source_sha256"], "complete source effect units"]
            no_effects_label = "actual empty selected declaration and linkage census"
            for unit in rows:
                census.extend([unit["unit"], unit["proof_sha256"], str(phase_ids[unit["phase"]]),
                               str(disposition_ids[unit["disposition"]]), unit.get("action", ""),
                               unit.get("observer_sha256", ""), unit.get("pure_sha256", "")])
                if unit.get("native_task_group_sha256"):
                    census.append(unit["native_task_group_sha256"])
        req(owner["effect_census_sha256"] == sha(compact(census)), "different actual complete effect-unit census digest")
        if not actual:
            req(owner["no_effects_sha256"] == sha(compact([owner["source_sha256"], owner["effect_census_sha256"],
                                                          no_effects_label])), "different exact source zero-work receipt")
    req(all(key[0] in by_id for key in effects), "unowned actual source effect")
    task_rows = sidecar["actual_linked_task_order"]
    effective, seen = [], {}
    for phase in ("runtime_list", "main_list"):
        for task in linked[phase]["tasks"]:
            if task["symbol"] in seen:
                req(seen[task["symbol"]] == task, "different repeated native linked task record")
                continue
            seen[task["symbol"]] = task
            effective.append((phase == "runtime_list", task))
    req(len(effective) == len(task_rows) == 61, "different measured native linked task count")
    task_by_owner = unique(task_rows, lambda x: x["owner"], "native task owner")
    task_refs = []
    for row, (runtime_phase, task) in zip(task_rows, effective):
        owner = by_id[row["owner"]]
        req(row["runtime_phase"] is runtime_phase and row["actual_linked_task"] == task
            and task["symbol"] == owner["path"] + "..inittask"
            and owner["task_coverage_sha256"] == sha(compact([SOURCE_SHA, owner["source_sha256"],
                owner["effect_census_sha256"], owner["path"], sha(compact(task)), sidecar["manifest_sha256"]]
                + owner["effect_units"])),
            "different actual runtime-first linked task record/owner and bound effect coverage")
        refs = [ref_key(x) for x in row["ordered_effect_units"]]
        req(refs and refs == [k for k, e in effects.items() if k[0] == row["owner"] and e["phase"] == "task"],
            "different actual native task effect-unit group")
        task_refs.extend(refs)
    req(sidecar["no_linked_executable_invocation"] == [x for x in by_id if x not in task_by_owner]
        and all("task_coverage_sha256" not in by_id[x] for x in by_id if x not in task_by_owner),
        "different actual non-invoked native owner complement")
    phases = {"static", "static_read", "task", "lazy", "source_only"}
    omitted, represented = {}, {}
    for key, unit in effects.items():
        req(unit["phase"] in phases and digest_string(unit["proof_sha256"]), "different actual effect unit proof")
        if unit["disposition"] == "represented":
            req(unit["phase"] != "source_only" and not unit.get("observer_sha256")
                and not unit.get("native_task_group_sha256") and not unit.get("reason"),
                "represented unit masquerades as source omission")
            req(bool(unit.get("action")) == (unit["phase"] in ("static", "task"))
                and (unit["phase"] not in ("static", "static_read") or digest_string(unit["pure_sha256"]))
                and (unit["phase"] in ("static", "static_read") or not unit.get("pure_sha256"))
                and (unit["phase"] not in ("static_read", "lazy") or unit["after"] == []),
                "different actual represented phase/action proof")
            represented[key] = unit
        else:
            req(unit["disposition"] == "explicitly_unrepresented" and unit["phase"] != "static_read"
                and not unit.get("action") and not unit.get("pure_sha256") and unit["after"] == []
                and digest_string(unit["observer_sha256"]) and bool(unit["reason"])
                and (unit["phase"] != "source_only" or by_id[key[0]]["path"] not in GENERATED),
                "different exact explicit omitted effect observer proof")
            omitted[key] = unit
    expected_source_omissions = set()
    for path, declaration in policy_owners.items():
        owner = by_path[path]
        for source_effect in declaration["effects"]:
            if source_effect["disposition"] not in ("unrepresented", "launch_baseline"):
                continue
            req(source_effect["phase"] == "source_only", "different explicit original omission source-only phase")
            unit_id = ":".join((path, source_effect["file"], str(source_effect["offset"]),
                                source_effect["kind"], source_effect["name"]))
            key = owner["id"], unit_id
            expected_source_omissions.add(key)
            unit = omitted[key]
            proof = sha(compact([SOURCE_SHA, sidecar["manifest_sha256"], owner["source_sha256"],
                                 path, source_effect["file"], str(source_effect["offset"]), source_effect["kind"],
                                 source_effect["name"], source_effect["disposition"], source_effect["phase"],
                                 source_effect["reason"]]))
            observer = sha(compact([sidecar["observer_scope_sha256"], proof, path, source_effect["reason"]]))
            req(unit["phase"] == "source_only" and unit["proof_sha256"] == proof
                and unit["reason"] == source_effect["reason"] and unit["observer_sha256"] == observer,
                "different actual original source-only effect/observer proof")
    require_refs(sidecar["source_only"], expected_source_omissions, "source-only phase roster")
    req(expected_source_omissions == {k for k in omitted if effects[k]["phase"] == "source_only"},
        "missing or fabricated original source-only effect unit")
    # Every represented dependency/source-only owner source effect
    # must also survive. Runtime target constants are the only extra
    # source-member (not source-effect) units in this explicit profile.
    for path, declaration in policy_owners.items():
        owner_id = by_path[path]["id"]
        want_counts = {}
        for row in declaration["effects"]:
            if row["disposition"] in ("unrepresented", "launch_baseline"):
                continue
            phase = row["phase"]
            want_counts[phase] = want_counts.get(phase, 0) + 1
        extra = {"target-constant-" + x["name"] for x in declaration["supported"]
                 if path == "runtime" and declaration["provider"] == "runtime_target"
                 and x["kind"] == "constant" and x["name"] in ("GOARCH", "GOOS")}
        seen_extra = set()
        got_counts = {}
        for key, unit in represented.items():
            if key[0] != owner_id:
                continue
            if key[1] in extra:
                req(unit["phase"] == "static_read", "different actual represented runtime target source value")
                seen_extra.add(key[1])
            else:
                phase = unit["phase"]
                got_counts[phase] = got_counts.get(phase, 0) + 1
        req(got_counts == want_counts and seen_extra == extra,
            "different actual represented source effect phase census: " + path)
    require_refs(sidecar["unrepresented"], omitted, "unrepresented effect roster")
    require_refs(sidecar["static_read"], [k for k in represented if effects[k]["phase"] == "static_read"], "static-read roster")
    require_refs(sidecar["lazy"], [k for k in represented if effects[k]["phase"] == "lazy"], "lazy roster")
    req(set(task_refs) == {k for k, unit in effects.items() if unit["phase"] == "task"}
        and len(task_refs) == len(set(task_refs)), "source-only or missing effects masquerade as native task")
    omissions = unique(policy["native_task_group_omissions"], lambda x: x["package"], "manifest native omission group")
    actual_omissions = {}
    actual_represented_task_owners = []
    for row in task_rows:
        owner, task = by_id[row["owner"]], row["actual_linked_task"]
        path = owner["path"]
        keys = [ref_key(x) for x in row["ordered_effect_units"]]
        omitted_keys = [k for k in keys if k in omitted]
        if omitted_keys:
            req(len(keys) == len(omitted_keys) == 1 and path in omissions and path not in GENERATED,
                "different actual explicit whole native omitted group")
            k = keys[0]
            declaration = omissions[path]
            group = {"Domain": "go2rust-fixed-linked-native-omission-group/v1", "Path": path,
                     "SourceSHA": owner["source_sha256"], "NativeReceiptSHA": sidecar["native_receipt_sha256"],
                     "BinarySHA": BINARY_SHA, "Task": task}
            digest = sha(compact(group))
            fields = ("file", "offset", "kind", "name", "disposition", "phase", "reason")
            source_census = sha(compact([{name: row[name] for name in fields} for row in policy_owners[path]["effects"]]))
            group_fields = ("package", "task_symbol", "native_task_sha256", "reason")
            group_policy_sha = sha(compact({name: declaration[name] for name in group_fields}))
            proof = sha(compact([SOURCE_SHA, sidecar["manifest_sha256"], owner["source_sha256"],
                                 source_census, group_policy_sha, digest, sidecar["observer_scope_sha256"],
                                 "actual native linked task-group explicitly omitted under complete fixed observer scope"]))
            observer = sha(compact([sidecar["observer_scope_sha256"], proof, path, declaration["reason"]]))
            req(declaration["task_symbol"] == task["symbol"] and declaration["native_task_sha256"] == sha(compact(task))
                and effects[k]["native_task_group_sha256"] == digest and k[1] == "native-linked-task-group:" + digest
                and effects[k]["reason"] == declaration["reason"] and effects[k]["proof_sha256"] == proof
                and effects[k]["observer_sha256"] == observer,
                "different actual immutable native task-group origin")
            actual_omissions[path] = k
        else:
            actual_represented_task_owners.append(path)
    req(set(actual_omissions) == set(omissions) and len(actual_omissions) == 56
        and set(actual_omissions) & set(local_specs) == LOCAL_OMITTED_TASKS
        and actual_represented_task_owners == REPRESENTED_TASK_OWNERS,
        "different actual represented vs explicit omitted native group roster")
    req(all(not unit.get("native_task_group_sha256") for k, unit in omitted.items() if unit["phase"] != "task"),
        "non-native source omission claims actual linked group")
    static = require_refs(sidecar["static"], [k for k in represented if effects[k]["phase"] == "static"], "represented static roster")
    req([by_id[k[0]]["path"] for k in static] == [PAGER, PAGER, READONLY],
        "different actual pure static source dependency order (not native task order)")
    expected_actions = static + [k for k in task_refs if k in represented]
    actions = sidecar["represented_startup_actions"]
    req([ref_key(row) for row in actions] == expected_actions and len(actions) == len(set(expected_actions)),
        "different actual represented startup action sequence")
    req(sidecar["root_rust"] == "src/main.rs", "different actual Rust command root")
    body = raw(generated / "src/main.rs")
    header = b"fn main() {\n"
    req(body.count(header) == 1, "different unique emitted command entry")
    start = body.index(header) + len(header)
    ancestry = {}
    for owner in by_id.values():
        deps = set(owner["imports"])
        req(all(dep in ancestry for dep in deps), "different actual source prerequisite order")
        ancestry[owner["id"]] = deps | set().union(*(ancestry[dep] for dep in deps))
    completed = set()
    for action in actions:
        key = ref_key(action)
        unit = effects[key]
        region = source_slice(body, action["rust_start"], action["rust_end"], "startup action")
        req(action["rust_start"] == start and sha(region) == action["rust_sha256"]
            and action["action"] == unit["action"]
            and len({ref_key(x) for x in unit["after"]}) == len(unit["after"])
            and all(ref_key(x) in completed and (x["owner"] == key[0] or x["owner"] in ancestry[key[0]])
                    for x in unit["after"]),
            "different actual represented physical startup action or prerequisite")
        if action["action"].startswith("resource-error-root-"):
            role = action["action"].removeprefix("resource-error-root-")
            req(role in ROOT_ERRORS and region == ("    crate::go_manual_resource_errors::init_" + role + "();\n").encode(),
                "different real source-owned static resource action")
        if action["action"].startswith("local-init-symbol-"):
            symbol = action["action"].removeprefix("local-init-symbol-")
            req(re.fullmatch(rb"    crate::ir_pkg_[0-9]+_[A-Za-z0-9_]+::s_" + symbol.encode() + rb"_[A-Za-z0-9_]+\(\);\n", region),
                "different actual generated local startup symbol call")
        completed.add(key)
        start = action["rust_end"]
    # The actual ordinary emitter mangles the checked names as g_main.
    # Join the unique final invocation to its real selected command module,
    # wrapper export, and already authenticated original Go counterpart.
    invocation = re.fullmatch(rb"    crate::(ir_pkg_[0-9]+_g_main)::(s_[0-9]+_g_main)\(\);\n}\n", body[start:])
    req(invocation is not None, "different actual command call after complete represented startup")
    module, symbol = invocation.groups()
    main_file = MAIN.removeprefix("treedb.dev/") + "/main.go"
    module_number = sorted(GENERATED).index(MAIN) + 1
    source_number = 1 + sum(len(selected[x]["go_files"]) for x in sorted(GENERATED)[:module_number - 1])
    req(selected[MAIN]["go_files"] == ["main.go"] and main_file in counterparts
        and module == ("ir_pkg_%d_g_main" % module_number).encode()
        and body[:body.index(header)].count(b"pub mod " + module + b";\n") == 1,
        "different actual selected command source or module")
    module_file = raw(generated / relative("src/" + module.decode("ascii") + ".rs"))
    source_module = ("source_%d" % source_number).encode()
    counterpart_path = counterparts[main_file]
    req(counterpart_path.startswith("src/"), "different actual command counterpart path")
    wrapper = (b'#[path = "' + counterpart_path.removeprefix("src/").encode() + b'"]\nmod ' + source_module
               + b";\npub use self::" + source_module + b"::" + symbol + b";\n")
    req(module_file == wrapper, "different actual command wrapper and export")
    command_body = raw(generated / relative(counterpart_path))
    counterpart_header = ("// Typed Go source counterpart: " + main_file + "\n").encode()
    declaration = b"pub fn " + symbol + b"() -> () {\n"
    req(command_body.startswith(counterpart_header + declaration)
        and command_body.count(declaration) == 1,
        "different actual selected command function in original counterpart")
    return by_path, by_id, effects, task_by_owner, actual_omissions, static, actions


def physical_operation_sites(generated, source_root, selected, counterparts, sidecar):
    files, file_packages = {}, {}
    for package in sorted(GENERATED):
        for name in selected[package]["go_files"]:
            source_path = (Path(selected[package]["dir"]) / name).relative_to(source_root).as_posix()
            files[source_path] = len(files) + 1
            file_packages[source_path] = package
    rust_to_go = {path: name for name, path in counterparts.items()}
    action_owner = {x["id"]: x["path"] for x in sidecar["owners"]}
    local_actions = {}
    static_refs = {ref_key(x) for x in sidecar["static"]}
    readonly_static_symbol = None
    for action in sidecar["represented_startup_actions"]:
        prefix = "local-init-symbol-"
        if action["action"].startswith(prefix):
            symbol = int(action["action"].removeprefix(prefix))
            local_actions[symbol] = action_owner[action["owner"]]
            if ref_key(action) in static_refs and local_actions[symbol] == READONLY:
                req(readonly_static_symbol is None, "different actual singleton readonly static source group")
                readonly_static_symbol = symbol
    req(readonly_static_symbol is not None, "missing actual readonly generated static source group")
    req(set(files) == set(counterparts), "different exact generated IR source-file roster")
    resource_expected = {
        "manual-resource-open": [("pager.OpenReadOnly(indexPath, defaultChunkSize)", PROBE_FILE)],
        "manual-resource-open-store": [("pager.OpenReadOnly(indexPath, defaultChunkSize)", PROBE_FILE)],
        "manual-resource-set_verify": [("p.SetVerifyOnRead(true)", PROBE_FILE)],
        "manual-resource-count": [("p.PageCount()", PROBE_FILE)],
        "manual-resource-get": [("p.Get(slot)", PROBE_FILE), ("p.Get(meta.RootRecordPageID)", DECODER_FILE)],
        "manual-resource-close": [("p.Close()", PROBE_FILE)],
        "manual-resource-forward-receiver": [("loadDurableRootRecordV1(p, meta, physicalPageCount)", PROBE_FILE)],
        "manual-resource-forward-invoke": [("loadDurableRootRecordV1(p, meta, physicalPageCount)", PROBE_FILE)],
    }
    for role in ("set_verify", "count", "get", "close"):
        resource_expected["manual-resource-" + role + "-receiver"] = resource_expected["manual-resource-" + role][:]
    sites = sidecar["emitted_operation_sites"]
    physical = unique(sites, lambda row: (row["caller_symbol"], row["block"], row["instruction"]), "physical emitted IR site")
    req(list(physical) == sorted(physical), "different canonical actual physical operation order")
    source_bodies, rust_bodies, funcs, ranges, roles, resource_actual = {}, {}, {}, {}, {}, {}
    decoder_callers = set()
    constructor_stores = {}
    for site in sites:
        go_file, rust_file, caller = site["go_file"], site["rust_file"], site["caller_rust_symbol"]
        req(go_file in counterparts and rust_file in rust_to_go
            and type(site["caller_symbol"]) is int and site["caller_symbol"] > 0
            and type(site["caller_instance"]) is int and site["caller_instance"] > 0
            and caller.startswith("s_" + str(site["caller_symbol"]) + "_"),
            "different actual source counterpart/operation caller")
        if rust_file != counterparts[go_file]:
            # A single real original package InitOwner can contain an
            # initializer from another physical source file. Cross-file
            # placement is allowed only for its actual represented local
            # startup action in the same canonical generated package.
            req(local_actions.get(site["caller_symbol"]) == file_packages[go_file] ==
                file_packages[rust_to_go[rust_file]], "different actual cross-file initializer owner")
        if go_file not in source_bodies:
            source_bodies[go_file] = raw(source_root / relative(go_file))
        if rust_file not in rust_bodies:
            body = raw(generated / relative(rust_file))
            rust_bodies[rust_file] = body
            methods = list(re.finditer(rb"(?m)^pub fn (s_[0-9]+_[A-Za-z0-9_]+)\(", body))
            funcs[rust_file] = {}
            for j, method in enumerate(methods):
                name = method.group(1).decode("ascii")
                upper = methods[j + 1].start() if j + 1 < len(methods) else len(body)
                # Each actual ordinary emitter function is appended as
                # one string, with no nested public IR function. The
                # intervening CFG blocks have unindented braces: use
                # the exact next function header, not the first brace.
                req(name not in funcs[rust_file] and body[method.start():upper].endswith(b"}\n"),
                    "different actual emitted function interval")
                funcs[rust_file][name] = (method.start(), upper)
        source, body = source_bodies[go_file], rust_bodies[rust_file]
        span, instr = site["go_span"], site["instruction_span"]
        req(set(span) == set(instr) == {"File", "Start", "End"}
            and span["File"] == instr["File"] == files[go_file]
            and 0 <= instr["Start"] <= instr["End"] <= len(source),
            "different precise original operation and IR instruction span")
        expression = source_slice(source, span["Start"], span["End"], "original selected operation")
        emitted = source_slice(body, site["rust_start"], site["rust_end"], "physical selected operation")
        req(sha(emitted) == site["rust_sha256"] and caller in funcs[rust_file],
            "different physical selected operation bytes or caller")
        first, last = funcs[rust_file][caller]
        req(first <= site["rust_start"] < site["rust_end"] <= last,
            "emitted operation lies outside its actual Rust caller")
        ranges.setdefault(rust_file, []).append((site["rust_start"], site["rust_end"]))
        role = site["role"]
        roles[role] = roles.get(role, 0) + 1
        if role == "errors-new-init-store":
            package = file_packages[go_file]
            req(local_actions.get(site["caller_symbol"]) == package,
                "different actual original global error constructor Store owner")
            if package == READONLY:
                req(site["caller_symbol"] == readonly_static_symbol,
                    "readonly constructor Store not in its actual represented static InitOwner")
            constructor_stores[package] = constructor_stores.get(package, 0) + 1
        if go_file == DECODER_FILE and DECODER_START <= span["Start"] < span["End"] <= DECODER_END:
            req(caller.endswith("_loadDurableRootRecordV1"), "original private decoder site has a different generated caller")
            decoder_callers.add(caller)
        if role.startswith("manual-resource-"):
            req(role in resource_expected, "unowned actual resource operation role")
            resource_actual.setdefault(role, []).append((expression.decode("utf-8"), go_file))
            req(caller.endswith("_loadDurableRootRecordV1" if go_file == DECODER_FILE else "_ProbeDurableRootRecords"),
                "different actual resource operation caller")
            direct = role.removeprefix("manual-resource-")
            if direct in RESOURCE_IDS:
                req(("crate::manual_resource_" + direct + "::call(").encode() in emitted,
                    "resource invocation did not enter its exact ABI bridge")
            elif role != "manual-resource-forward-invoke":
                req(b"crate::manual_resource_" not in emitted,
                    "resource sampling/store re-invokes a hand implementation")
    for bounds in ranges.values():
        ordered = sorted(bounds)
        req(all(a[1] <= b[0] for a, b in zip(ordered, ordered[1:])), "overlapping physical operation spans")
    req(set(resource_actual) == set(resource_expected)
        and all(sorted(resource_actual[k]) == sorted(v) for k, v in resource_expected.items())
        and sum(len(v) for v in resource_actual.values()) == 14,
        "different actual source resource, sample, store and forward site census")
    req(constructor_stores == {PAGE: 6, READONLY: 9}, "different actual original generated error-root Store census")
    req(len(decoder_callers) == 1, "missing original private root-record generated caller")
    decoder = next(iter(decoder_callers))
    forwards = [row for row in sites if row["role"] == "manual-resource-forward-invoke"]
    req(len(forwards) == 1
        and ("::" + decoder + "(").encode() in rust_bodies[forwards[0]["rust_file"]][
            forwards[0]["rust_start"]:forwards[0]["rust_end"]],
        "ordinary generated forwarding did not call actual private generated decoder")
    req(sha(source_slice(raw(source_root / DECODER_FILE), DECODER_START, DECODER_END, "private decoder")) == DECODER_SHA
        and sha(raw(source_root / PROBE_FILE)) == PROBE_SHA,
        "different original private decoder or explicit native observer source")
    return roles, decoder


def check_local_manual(generated, source_root, local_manifest, counterparts, manual_verifier):
    # Reuse only the existing pinned pure bridge/token checks, never its
    # historical application, test-runner, or source selection pipeline.
    raw(Path(manual_verifier.__file__), MANUAL_HELPER_SHA)
    explicit = doc(raw(local_manifest, LOCAL_V3_SHA))
    receipt = doc(raw(generated / "go2rust-manual-adapters.json"))
    regions = doc(raw(generated / "go2rust-manual-unsafe-regions.json"))
    req(explicit["schema"] == "go2rust-manual-adapters/v3"
        and receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
        and receipt["manifest_sha256"] == LOCAL_V3_SHA and receipt["manual_bodies"] == 1
        and len(receipt["adapters"]) == len(explicit["adapters"]) == 1
        and receipt["manual_initializer_actions"] == len(receipt["initializers"]) == len(explicit["initializers"]) == 1
        and regions["schema"] == "go2rust-manual-unsafe-regions/v1"
        and regions["manifest_sha256"] == LOCAL_V3_SHA
        and [r["entry"] for r in regions["omitted_declarations"]] == explicit["omissions"]
        and len(regions["omitted_declarations"]) == 4,
        "different exact original page manual/initializer/omission proof")
    body_spec, init_spec = explicit["adapters"][0], explicit["initializers"][0]
    body, init = receipt["adapters"][0], receipt["initializers"][0]
    req(body["function"] == body_spec["function"] == "DecodeHeader"
        and init["variable"] == init_spec["variable"] == "nativeLittleEndian",
        "different original page hand-owned declarations")
    for row, spec in ((body, body_spec), (init, init_spec)):
        source = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
        req(bool(source), "missing original page source")
        original_hand = raw(local_manifest.parent / relative(spec["rust_file"]), spec["rust_sha256"])
        copied = raw(generated / relative(row["source_path"]), spec["rust_sha256"])
        wrapper = raw(generated / relative(row["wrapper_path"]), row.get("wrapper_sha256"))
        req(copied == original_hand and b"#[forbid(unsafe_code)]" in wrapper
            and "unsafe" not in manual_verifier.rust_tokens(copied.decode("utf-8")),
            "different actual explicit page hand input and generated ABI bridge")
    manual_verifier.exact_symbol_bridge(generated / relative(counterparts[body_spec["go_file"]]),
                                        body["symbol"], body["function"], body["module"])
    for row in regions["omitted_declarations"]:
        spec = row["entry"]
        source = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
        span = row["declaration"]
        req(row["role"] == "omitted_unreached" and 0 <= span["Start"] < span["End"] <= len(source),
            "different actual explicit omitted original declaration source span")
    path = receipt["readonly_runtime_path"]
    raw(generated / relative(path), receipt["readonly_runtime_sha256"])
    return receipt, regions


def check_resource_assets(generated, source_root, capsule_manifest, policy, sidecar, by_path, effects, actions, manual_verifier):
    receipt_path = generated / "go2rust-manual-resources.json"
    receipt_raw = raw(receipt_path, sidecar["resource_receipt_sha256"])
    receipt = doc(receipt_raw)
    specs = policy["manual_resources"]
    req(len(specs) == 1, "different explicit resource manifest")
    spec = specs[0]
    req(receipt["schema"] == "go2rust-manual-resources/receipt-v1"
        and receipt["scope"] == "explicit fixed-unit readonly snapshot; no general live mmap, fault or writer parity"
        and receipt["go_package"] == spec["package"] == PAGER
        and receipt["nominal_type"] == spec["type"] == "Pager"
        and receipt["go_file"] == spec["go_file"]
        and receipt["go_sha256"] == spec["go_sha256"] and receipt["type_sha256"] == spec["type_sha256"],
        "different actual original opaque resource type receipt")
    raw_type = raw(source_root / relative(spec["go_file"]), spec["go_sha256"])
    req(sha(source_slice(raw_type, receipt["type_start"], receipt["type_end"], "original Pager type")) == spec["type_sha256"],
        "different actual original Pager type bytes")
    operations = unique(receipt["operations"], lambda row: row["role"], "resource ABI operation")
    declarations = unique(spec["operations"], lambda row: row["role"], "resource manifest operation")
    req(set(operations) == set(declarations) == set(RESOURCE_IDS), "different exact five resource operation roles")
    resource_assets = unique(sidecar["resource_assets"], lambda row: row["path"], "resource output asset")
    expected_assets = {"src/go_native_readonly_resource.rs": "manual_resource_runtime",
                       "src/go_manual_resource_errors.rs": "manual_resource_abi_bridge",
                       "go2rust-manual-resources.json": "manual_resource_receipt"}
    for role, row in operations.items():
        op = declarations[role]
        function, declaration_id = RESOURCE_IDS[role]
        req(op["function"] == function and row["declaration_id"] == declaration_id
            and row["go_file"] == op["go_file"] and row["go_sha256"] == op["go_sha256"]
            and row["declaration_sha256"] == op["declaration_sha256"]
            and row["body_sha256"] == op["body_sha256"] and row["rust_input"] == op["rust_file"]
            and row["hand_sha256"] == op["rust_sha256"] == RESOURCE_HAND_SHA[role]
            and row["wrapper_sha256"] == RESOURCE_WRAPPER[role][1],
            "different exact original resource stable operation/source ABI receipt")
        source = raw(source_root / relative(op["go_file"]), op["go_sha256"])
        req(sha(source_slice(source, row["declaration_start"], row["declaration_end"], "resource declaration")) == op["declaration_sha256"]
            and sha(source_slice(source, row["body_start"], row["body_end"], "resource body")) == op["body_sha256"]
            and row["declaration_start"] < row["body_start"] < row["body_end"] <= row["declaration_end"],
            "different exact original resource declaration/body bytes")
        wrapper_path, hand_path = "src/manual_resource_" + role + ".rs", "src/manual_resource_" + role + "_source.rs"
        req(row["wrapper_path"] == wrapper_path and row["hand_path"] == hand_path,
            "different exact resource physical wrapper/hand paths")
        hand = raw(capsule_manifest.parent / relative(op["rust_file"]), op["rust_sha256"])
        copied = raw(generated / relative(hand_path), row["hand_sha256"])
        wrapper = raw(generated / relative(wrapper_path), RESOURCE_WRAPPER[role][1], RESOURCE_WRAPPER[role][0])
        req(copied == hand and b"#[forbid(unsafe_code)]" in wrapper
            and ('#[path = "manual_resource_' + role + '_source.rs"]').encode() in wrapper
            and b"source::invoke" in wrapper and b"pub(crate) fn call(" in wrapper
            and "unsafe" not in manual_verifier.rust_tokens(hand.decode("utf-8"))
            and (b"with_resource_ref(&receiver" in wrapper) == (role != "open")
            and (b"load_file_size()" in wrapper) == (role == "open")
            and (b"load_out_of_bounds()" in wrapper) == (role == "get"),
            "different actual resource handwritten input/generated checked ABI bridge")
        expected_assets[wrapper_path] = "manual_resource_abi_bridge"
        expected_assets[hand_path] = "manual_resource_handwritten"
    req(set(resource_assets) == set(expected_assets) and len(resource_assets) == 13,
        "different exact resource hand/runtime/bridge physical asset census")
    for path, role in expected_assets.items():
        row = resource_assets[path]
        req(row["role"] == role, "different resource physical asset role")
        raw(generated / relative(path), row["sha256"], row["bytes"])
    req(receipt["kernel_sha256"] == RESOURCE_KERNEL[1], "different independently pinned resource kernel receipt")
    kernel = raw(generated / "src/go_native_readonly_resource.rs", RESOURCE_KERNEL[1], RESOURCE_KERNEL[0])
    req("unsafe" not in manual_verifier.rust_tokens(kernel.decode("utf-8")), "different safe readonly resource runtime scope")
    error_bridge = raw(generated / "src/go_manual_resource_errors.rs", receipt["error_bridge_sha256"])
    roots = unique(receipt["error_roots"], lambda row: row["role"], "resource static error root")
    declared_roots = unique(spec["error_roots"], lambda row: row["role"], "resource static error declaration")
    req(set(roots) == set(declared_roots) == set(ROOT_ERRORS),
        "different exact static source-owned resource roots")
    root_order = []
    for role, (variable, message) in ROOT_ERRORS.items():
        row, declared = roots[role], declared_roots[role]
        req(row["variable"] == declared["variable"] == variable and row["text_sha256"] == sha(message),
            "different original resource singleton error message")
        source = raw(source_root / relative(declared["go_file"]), declared["go_sha256"])
        rhs = b"errors.New(" + json.dumps(message.decode("ascii")).encode("ascii") + b")"
        matches = list(re.finditer(rb"\b" + variable.encode() + rb"\s*=\s*" + re.escape(rhs), source))
        req(len(matches) == 1 and sha(matches[0].group()) == declared["declaration_sha256"]
            and sha(rhs) == declared["rhs_sha256"], "different actual original static error declaration/RHS")
        key = by_path[PAGER]["id"], row["unit"]
        root_order.append((declared["go_file"], matches[0].start(), key))
        effect = effects[key]
        req(row["proof_sha256"] == effect["proof_sha256"] and effect["phase"] == "static"
            and effect["disposition"] == "represented" and effect["action"] == "resource-error-root-" + role
            and len([a for a in actions if ref_key(a) == key]) == 1
            and error_bridge.count(("fn init_" + role + "()").encode()) == 1
            and error_bridge.count(("fn load_" + role + "()").encode()) == 1
            and error_bridge.count(("static ROOT_" + role.upper() + ":").encode()) == 1
            and ("new_text_error(vec![" + ", ".join(map(str, message)) + "]").encode() in error_bridge,
            "different actual once-only static resource root source/effect/action")
    req([ref_key(a) for a in actions if a["owner"] == by_path[PAGER]["id"]] ==
        [key for _, _, key in sorted(root_order)], "different original resource static source declaration order")
    return receipt


def validate_root_record_emission(generated, source_root, source_snapshot, linked_metadata, native_input,
                                  capsule_manifest, local_v3_manifest, candidate_json, manual_verifier):
    generated, source_root = root(generated), root(source_root)
    source_snapshot, linked_metadata, native_input = map(Path, (source_snapshot, linked_metadata, native_input))
    capsule_manifest, local_v3_manifest, candidate_json = map(Path, (capsule_manifest, local_v3_manifest, candidate_json))
    native_raw = raw(source_snapshot, SOURCE_SHA, 1227517)
    linked_raw = raw(linked_metadata, LINKED_SHA, 31862)
    candidate_raw = raw(candidate_json, CANDIDATE_SHA, 15223609)
    native, linked, candidate = doc(native_raw), doc(linked_raw), doc(candidate_raw)
    input_raw, policy_raw = raw(native_input), raw(capsule_manifest)
    spec, policy = doc(input_raw), doc(policy_raw)
    req(spec["schema"] == "go2rust-fixed-native-artifact/v2" and spec["main_package"] == MAIN
        and spec["source_sha256"] == SOURCE_SHA and spec["binary_sha256"] == BINARY_SHA
        and spec["selection_sha256"] == SELECTION_SHA and spec["linked_metadata_sha256"] == LINKED_SHA
        and spec["original_manifest_sha256"] == ORIGINAL_NATIVE_SHA
        and source_snapshot == native_input.parent / relative(spec["source_file"])
        and linked_metadata == native_input.parent / relative(spec["linked_metadata_file"])
        and linked["binary_sha256"] == BINARY_SHA and linked["binary_bytes"] == 3433092
        and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3",
        "different immutable actual root-record native input envelope")
    for kind in ("selection", "source", "binary", "build_receipt", "process_receipt",
                 "input_freeze", "linked_metadata", "original_manifest"):
        size = linked["binary_bytes"] if kind == "binary" else None
        raw(native_input.parent / relative(spec[kind + "_file"]), spec[kind + "_sha256"], size)
    original = doc(raw(native_input.parent / relative(spec["original_manifest_file"]), ORIGINAL_NATIVE_SHA))
    for key in ("main_package", "process_cwd", "input_freeze_sha256", "selection_file", "selection_sha256",
                "source_file", "source_sha256", "binary_file", "binary_sha256", "build_receipt_file",
                "build_receipt_sha256", "process_receipt_file", "process_receipt_sha256",
                "linked_metadata_file", "linked_metadata_sha256"):
        req(spec[key] == original[key], "different historical native process field: " + key)
    selected, local, sources, gen_files, omitted_files, policy_owners = source_policy(source_root, native, candidate, policy)
    common, counterparts, rust_sources = generated_counterparts(generated, source_root, sources, gen_files, omitted_files)
    sidecar_raw = raw(generated / "go2rust-dependency-capsules.json")
    sidecar = doc(sidecar_raw)
    req(sidecar["manifest_sha256"] == sha(policy_raw) and sidecar["native_receipt_sha256"] == sha(input_raw),
        "different actual generated capsule and original input manifest receipt")
    by_path, by_id, effects, tasks, omissions, static, actions = linked_effects(
        generated, native, linked, spec, sidecar, selected, local, policy_owners, policy, counterparts)
    roles, decoder = physical_operation_sites(generated, source_root, selected, counterparts, sidecar)
    manual, regions = check_local_manual(generated, source_root, local_v3_manifest, counterparts, manual_verifier)
    resource = check_resource_assets(generated, source_root, capsule_manifest, policy, sidecar,
                                     by_path, effects, actions, manual_verifier)
    for category in ("runtime_assets", "cargo_assets", "licenses"):
        rows = unique(sidecar[category], lambda x: x["path"], category)
        for row in rows.values():
            raw(generated / relative(row["path"]), row["sha256"], row["bytes"])
    req({(x["path"], x["role"]) for x in sidecar["cargo_assets"]} ==
        {("Cargo.toml", "cargo_manifest"), ("Cargo.lock", "cargo_lock")}
        and {(x["path"], x["role"]) for x in sidecar["runtime_assets"]} ==
        {(name, "runtime_asset") for name in ("src/go_crc32_roots.rs", "src/go_stock_crc32_roots.rs",
                                             "src/go_selected_crc32_external.rs", "src/go_selected_sha256.rs")}
        and "src/go_selected_sha256.rs" in rust_sources
        and "src/go_iter_startup.rs" in rust_sources
        and {x["path"] for x in sidecar["resource_assets"] if x["path"].endswith(".rs")} <= rust_sources,
        "different actual Cargo/runtime/hand physical output source roster")
    return {
        "schema": "treedb-root-record-emitted-physical-receipt/v1",
        "native_binary_sha256": BINARY_SHA,
        "original_source_snapshot_sha256": SOURCE_SHA,
        "candidate_sha256": CANDIDATE_SHA,
        "capsule_receipt_sha256": sha(sidecar_raw),
        "typed_ir": common,
        "generated_original_packages": sorted(GENERATED),
        "generated_original_go_counterparts": len(counterparts),
        "explicit_source_only_original_go_files": sorted(omitted_files),
        "actual_selected_owners": len(by_path),
        "inactive_type_metadata_sha256": sidecar["inactive_type_metadata_sha256"],
        "actual_linked_native_groups": len(tasks),
        "actual_explicit_omitted_native_groups": len(omissions),
        "represented_static_actions": [{"owner": by_id[x[0]]["path"], "unit": x[1]} for x in static],
        "represented_startup_actions": actions,
        "actual_physical_operation_role_counts": roles,
        "original_private_generated_decoder": decoder,
        "manual_page_bodies": [x["function"] for x in manual["adapters"]],
        "manual_page_initializers": [x["variable"] for x in manual["initializers"]],
        "explicit_omitted_page_declarations": len(regions["omitted_declarations"]),
        "manual_resource_operations": [x["declaration_id"] for x in resource["operations"]],
        "manual_resource_static_error_roots": resource["error_roots"],
        "required_linked_rust_sources": sorted(rust_sources),
        "native_replay": False,
        "application_run": False,
    }
