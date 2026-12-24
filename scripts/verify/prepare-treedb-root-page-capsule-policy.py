"""Materialize the explicit, no-grant v4 policy for the retained root-page command.

No source acquisition, Go command, native or Rust application run or
translation occurs here. Reuse the exact prior reviewed materializer
against the exact retained prior raw evidence, then authenticate the
complete CURRENT source/candidate/content and absolute linked task
metadata before applying the explicitly reviewed delta. All actual
checked original source, IR, no-live, native effect and observer
qualification are separate from this source-only policy.
"""
from collections import Counter
import json
from pathlib import Path
import types
import hashlib
import stat

OLD_HELPER_SHA = "4a6fc44b6c1dba1b23bdef545be9d79288439447fbfda8733bca01d916dff15a"
INDEX_SHA = "8094373efc0c2e6e2ecf16f59e61890976b4c270a5f359e16dc090f6a507213a"
CANDIDATE_SHA = "6ab86b7dd585cac1069090e821c3e310ba224cf2d7c1cb88bac052088ba8e181"
SOURCE_SHA = "a0af5553ea4ef15d1325008b3120b1548cbb1147888abede621760bb82e39170"
LINKED_SHA = "be91241acb4cab3b632e2680fb6b9d03bbcd1ec825363f99d391935839f75b1f"
LIST_SHA = "4de0c5ad509b3c64df9501ce3f75406589251b80ab2a23fc9ee4fc92dcf4b001"
BINARY_SHA = "ae280d91e0a170383d0f6e1297b99cd704619377a6930c6e49e9770de70ba29b"
PREFLIGHT_SHA = "bc2d2d98026d2629d6734b37184f741617b1046ed7d4a2d2f6d4134602c43096"
PREFLIGHT_BYTES = 6683448
MAIN = "treedb.dev/cmd/page_root_page_probe"
READONLY = "treedb.dev/readonly"
NODE = "treedb.dev/internal/node"


def req(ok, detail):
    if not ok:
        raise ValueError(detail)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def old_helper():
    path = Path(__file__).absolute().with_name("prepare-treedb-root-record-capsule-policy.py")
    req(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode),
        "different original reviewed materializer path")
    raw = path.read_bytes()
    req(len(raw) == 20489 and sha(raw) == OLD_HELPER_SHA,
        "different exact previous reviewed materializer bytes")
    old = types.ModuleType("retained_root_record_policy")
    old.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), old.__dict__)
    return old


def reviewed_delta(old, index_path):
    path = old.anchored(index_path)
    idx = old.decode(old.read_exact(path, INDEX_SHA, 1257))
    old.exact_keys(idx, "schema compact_sha256 compact_bytes parts node_row preflight_sha256 preflight_bytes prior_preflight_sha256 prior_preflight_bytes", "root-page source policy index")
    req(idx["schema"] == "treedb-root-page-actual883-v4-policy-index/v1"
        and idx["preflight_sha256"] == PREFLIGHT_SHA and idx["preflight_bytes"] == PREFLIGHT_BYTES
        and idx["prior_preflight_sha256"] == old.PREFLIGHT_SHA
        and idx["prior_preflight_bytes"] == old.PREFLIGHT_BYTES
        and len(idx["parts"]) == 6,
        "different exact reviewed root-page preflight index")
    chunks = []
    for i, item in enumerate(idx["parts"], 1):
        old.exact_keys(item, "file bytes sha256", "root-page source policy fragment")
        req(item["file"] == f"part-{i:02d}.json.chunk" and old.is_sha(item["sha256"])
            and type(item["bytes"]) is int and item["bytes"] > 0,
            "different exact ordered root-page policy fragment")
        chunks.append(old.read_exact(path.parent / item["file"], item["sha256"], item["bytes"]))
    packet = b"".join(chunks)
    req(len(packet) == idx["compact_bytes"] and sha(packet) == idx["compact_sha256"],
        "different complete reviewed root-page policy packet")
    d = old.decode(packet)
    old.exact_keys(d, "schema actual883_source_sha256 actual883_candidate_sha256 actual883_linked_sha256 actual883_binary_sha256 actual883_go_list_sha256 owner_rows ordered_effective_native_groups", "root-page policy delta")
    req(d["schema"] == "treedb-root-page-actual883-current-source-policy-rebind-v1"
        and d["actual883_source_sha256"] == SOURCE_SHA and d["actual883_candidate_sha256"] == CANDIDATE_SHA
        and d["actual883_binary_sha256"] == BINARY_SHA and d["actual883_linked_sha256"] == LINKED_SHA
        and d["actual883_go_list_sha256"] == LIST_SHA
        and len(d["owner_rows"]) == 168 and len(d["ordered_effective_native_groups"]) == 61,
        "different actual reviewed current source/native delta")
    row = idx["node_row"]
    old.exact_keys(row, "file bytes sha256", "generated subset owner row pin")
    req(row["file"] == "node-row.json" and row["sha256"] == "b9c13a542d38d07b8d2bf7d507bbf1a2cf66b7cb26ce5c49b1f7d07cfb8a5d96"
        and row["bytes"] == 22655, "different exact reviewed generated subset row pin")
    node = old.decode(old.read_exact(path.parent / row["file"], row["sha256"], row["bytes"]))
    old.exact_keys(node, "path name disposition provider files supported unsupported effects foreign_source private_initializers",
                   "reviewed original generated subset owner")
    req(node["path"] == NODE and node["name"] == "node" and node["disposition"] == "generated_subset"
        and node["provider"] == "generated_local" and node["supported"] == node["unsupported"] == []
        and len(node["files"]) == 20 and len(node["effects"]) == 34
        and len(node["private_initializers"]) == 8
        and len(node["foreign_source"]["assembly_files"]) == 1 and len(node["foreign_source"]["bodyless_functions"]) == 6,
        "different exact conditional generated subset source role")
    return d, node


def checked_current_owner_rows(old, reviewed, candidate_raw, source_raw, listed_raw, content_dir,
                               prior_candidate_raw, prior_source_raw):
    req(len(candidate_raw) == 15224232 and sha(candidate_raw) == CANDIDATE_SHA
        and len(source_raw) == 1227501 and sha(source_raw) == SOURCE_SHA
        and len(listed_raw) == 440620 and sha(listed_raw) == LIST_SHA,
        "different actual current root-page source/candidate/list bytes")
    c, src = old.decode(candidate_raw), old.decode(source_raw)
    previous, previous_src = old.decode(prior_candidate_raw), old.decode(prior_source_raw)
    old.exact_keys(src, "schema root main packages", "current native source")
    old.exact_keys(c, "schema root main go_version go_list_sha256 source_snapshot_sha256 physical_content_count package_count local_package_count nonlocal_package_count ignored_test_count no_provider_grant source_effect_authority program_execution rust_translation packages", "current candidate inventory")
    req(src["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
        and c["schema"] == "go2rust-dependency-capsules/native-selected-candidates-v1"
        and c["root"] == src["root"] == previous["root"] == previous_src["root"]
        and c["main"] == src["main"] == MAIN and previous["main"] == previous_src["main"] == old.MAIN
        and c["go_version"] == "go1.26.3" and c["go_list_sha256"] == LIST_SHA
        and c["source_snapshot_sha256"] == SOURCE_SHA and c["physical_content_count"] == 3063
        and c["package_count"] == 168 and c["local_package_count"] == 18 and c["nonlocal_package_count"] == 150
        and c["ignored_test_count"] == 112 and c["no_provider_grant"] is True
        and c["source_effect_authority"] is False and c["program_execution"] is False and c["rust_translation"] is False,
        "different actual current retained source-only command identity")
    paths, physical, totals, changed = set(), {}, Counter(), {}
    for i, (r, row, source, before, before_source) in enumerate(zip(
            reviewed, c["packages"], src["packages"], previous["packages"], previous_src["packages"], strict=True)):
        old.exact_keys(row, "path name standard module files export_path export_sha256 imports members local_effects blockers local member_basis source_members declaration_candidates ignored_test_files", "current candidate owner")
        old.exact_keys(source, "path name dir module_path module_version module_sum go_mod_sum go_mod_sha256 go_version go_files compiled_go_files files export_path export_sha256 imports import_map", "current actual native source owner")
        old.exact_keys(r, "ordinal path name export_path export_sha256 source_row_sha256 candidate_row_sha256 files members effects blockers file_triples_sha256 member_sha256 effect_sha256", "measured current owner digest")
        name = row["path"]
        req(r["ordinal"] == i+1 and name == r["path"] == source["path"] and name not in paths
            and row["name"] == r["name"] == source["name"]
            and sha(old.canonical(row)) == r["candidate_row_sha256"]
            and sha(old.canonical(source, sort_keys=True)) == r["source_row_sha256"]
            and row["files"] == source["files"] and row["imports"] == source["imports"]
            and all(dep in paths for dep in row["imports"])
            and row["export_path"] == source["export_path"] == r["export_path"]
            and row["export_sha256"] == source["export_sha256"] == r["export_sha256"],
            "different actual current candidate/source/export owner: " + name)
        paths.add(name)
        module = row["module"]
        if module is None:
            req(source["module_path"] == source["module_version"] == ""
                and row["standard"] is True and row["local"] is False,
                "different actual selected stock owner module: " + name)
        else:
            old.exact_keys(module, "path version sum go_mod_sum go_mod_sha256 go_version", "current candidate module")
            req(module == {"path":source["module_path"],"version":source["module_version"],
                           "sum":source["module_sum"],"go_mod_sum":source["go_mod_sum"],
                           "go_mod_sha256":source["go_mod_sha256"],"go_version":source["go_version"]}
                and row["standard"] is False and row["local"] is (module["path"] == "treedb.dev"),
                "different actual selected current module identity: " + name)
        triples = [[f["name"],f["role"],f["sha256"]] for f in row["files"]]
        req(len(triples) == r["files"] and sha(old.canonical(triples)) == r["file_triples_sha256"]
            and len(row["members"]) == r["members"] and sha(old.canonical(row["members"])) == r["member_sha256"]
            and len(row["local_effects"]) == r["effects"] and sha(old.canonical(row["local_effects"])) == r["effect_sha256"]
            and len(row["blockers"]) == r["blockers"],
            "different exact current original lexical inventory: " + name)
        # For unchanged 166 owners require the COMPLETE prior/current raw
        # candidate and source objects alike. For the two changed actual
        # generated local owners, authoritative current H full raw row
        # pins above replace old source/export/name/body evidence; source
        # effects and imports still exactly equal the prior rows.
        if i < 166:
            req(row == before and source == before_source,
                "different previously authenticated unchanged actual owner: " + name)
        else:
            expected = READONLY if i == 166 else MAIN
            prior_name = READONLY if i == 166 else old.MAIN
            req(name == expected and before["path"] == before_source["path"] == prior_name
                and row["local"] is True and before["local"] is True
                and row["module"] == before["module"] and row["imports"] == before["imports"]
                and row["local_effects"] == before["local_effects"]
                and row["blockers"] == before["blockers"],
                "different explicit revised generated local original source owner")
            changed[name] = row
        totals.update(files=len(row["files"]),members=len(row["members"]),effects=len(row["local_effects"]),
                      blockers=len(row["blockers"]),ignored=len(row["ignored_test_files"]),local=int(row["local"]))
        for f in row["files"]:
            old.exact_keys(f, "name role physical sha256 bytes", "current physical source row")
            pin, size = f["sha256"], f["bytes"]
            req(old.is_sha(pin) and type(size) is int and size >= 0
                and (pin not in physical or physical[pin] in (None,size)),
                "different current physical source size or digest")
            physical[pin] = size
        if row["export_sha256"]:
            req(old.is_sha(row["export_sha256"]) and row["export_path"], "different current selected archive")
            physical.setdefault(row["export_sha256"], None)
        else:
            req(name == "unsafe" and not row["export_path"], "missing actual current selected archive")
    req(len(paths) == len(reviewed) == 168 and len(c["packages"]) == len(src["packages"]) == 168
        and dict(totals) == {"files":2971,"members":17157,"effects":1875,"blockers":2625,"ignored":112,"local":18}
        and set(changed) == {READONLY,MAIN} and len(physical) == 3063,
        "different complete current original source/candidate census")
    root = old.anchored(content_dir, directory=True)
    req({p.name for p in root.iterdir()} == set(physical), "different current exact retained physical source/export objects")
    for digest, size in physical.items():
        old.read_exact(root / digest, digest, size)
    return paths, c["packages"], changed


def checked_current_native_groups(old, raw, expected, paths, old_manifest):
    req(len(raw) == 31860 and sha(raw) == LINKED_SHA, "different current actual native linked records")
    linked = old.decode(raw)
    req(linked["binary_sha256"] == BINARY_SHA and linked["binary_bytes"] == 3434953
        and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3"
        and linked["other_linked_task_symbols"] == [], "different current actual linked native identity")
    seen, ordered = {}, []
    for key, count in (("runtime_list",3),("main_list",61)):
        group = linked[key]
        req(group["len"] == count and len(group["tasks"]) == count, "different current raw native task array")
        for task in group["tasks"]:
            old.exact_keys(task,"symbol record state nfns functions","current native task")
            symbol = task["symbol"]
            req(symbol.endswith("..inittask") and task["nfns"] == len(task["functions"]),
                "different current native task function census")
            if symbol in seen:
                req(seen[symbol] == task, "different repeated current actual native task")
            else:
                seen[symbol] = task
                ordered.append(task)
    req(len(ordered) == len(expected) == 61 and sum(len(t["functions"]) for t in ordered) == 87,
        "different actual complete effective native task roster")
    previous = {d["package"]:d for d in old_manifest["native_task_group_omissions"]}
    req(len(previous) == 56 and NODE in previous, "different exact prior native omission inventory")
    omissions = []
    for i,(task,r) in enumerate(zip(ordered,expected,strict=True)):
        old.exact_keys(r,"effective_ordinal package symbol current_task_sha256 record_sha256 functions prior_task_sha_equal proposed_role","reviewed current native group")
        name = task["symbol"].removesuffix("..inittask")
        task_sha = sha(old.canonical(task))
        req(i == r["effective_ordinal"] and name == r["package"] and name in paths
            and task["symbol"] == r["symbol"] and task_sha == r["current_task_sha256"]
            and task["record"]["sha256"] == r["record_sha256"]
            and [[f["symbol"],f["code"]["sha256"],f["code"]["size"]] for f in task["functions"]] == r["functions"],
            "different actual reviewed current native linked group: " + name)
        role = r["proposed_role"]
        if role in ("actual-nonlocal-omission-candidate","actual-local-source-only-omission-candidate"):
            d = previous.pop(name,None)
            req(d is not None and d["task_symbol"] == task["symbol"] and d["reason"],
                "different previously explicit unrepresented native scope: " + name)
            omissions.append(dict(d,native_task_sha256=task_sha))
        elif role == "actual_generated_local_partitioned_task_candidate":
            req(name == NODE and previous.pop(name,None) is not None,
                "different newly generated original subset native task owner")
        else:
            req(role in ("actual-existing-provider-task-candidate","actual-generated-local-task-candidate")
                and name not in previous, "different actual represented task candidate")
    req(not previous and len(omissions) == 55 and sum(r["prior_task_sha_equal"] is True for r in expected) == 2,
        "different complete current task policy delta")
    return omissions


def measured_root_page_policy(actual_candidates_json, native_source, native_listed, linked, content_dir,
                              reviewed_policy_index, prior_candidates_json, prior_native_source,
                              prior_linked, prior_content_dir, prior_reviewed_policy_index):
    """Return the exact conditional v4 manifest with empty observers.

    This is source/native custody and explicit policy only, not a
    successful no-live proof or a particular application execution.
    The actual pre-emission observer census must independently refuse
    emission and a separately reviewed current scope must be bound.
    """
    old = old_helper()
    prior = old.measured_root_record_policy(prior_candidates_json, prior_native_source, prior_linked,
                                            prior_content_dir, prior_reviewed_policy_index)
    req(len(old.canonical(prior)) == old.PREFLIGHT_BYTES and sha(old.canonical(prior)) == old.PREFLIGHT_SHA
        and prior["provider_observers"] == [], "different original no-grant reviewed v3 policy")
    review, node = reviewed_delta(old, reviewed_policy_index)
    paths, rows, changed = checked_current_owner_rows(old,review["owner_rows"],actual_candidates_json,
        native_source,native_listed,content_dir,prior_candidates_json,prior_native_source)
    omissions = checked_current_native_groups(old,linked,review["ordered_effective_native_groups"],paths,prior)
    current_node = rows[155]
    req(current_node["path"] == NODE and node["files"] == [
        {"name":f["name"],"role":f["role"],"sha256":f["sha256"]} for f in current_node["files"]]
        and [(e["file"],e["offset"],e["kind"],e["name"]) for e in node["effects"]] ==
            [(e["file"],e["offset"],e["kind"],e["name"]) for e in current_node["local_effects"]+current_node["blockers"]]
        and sum(e["disposition"]=="represented" and e["phase"]=="task" for e in node["effects"]) == 13
        and sum(e["disposition"]=="unrepresented" and e["phase"]=="source_only" for e in node["effects"]) == 21,
        "different exact explicit original generated-subset source effect partition")
    # The old source decisions are not copied to a changed implementation:
    # the only changed generated owners have no manual source member grant,
    # and other full current source/candidate objects rejoined exactly.
    prior["schema"] = "go2rust-dependency-capsules/v4"
    fmt = [p for p in prior["packages"] if p["path"] == "fmt"]
    req(len(fmt) == 1 and fmt[0]["provider"] == "stock_fmt_errorf_single_wrap"
        and [(m["name"],m["kind"]) for m in fmt[0]["supported"]] == [("Errorf","function")],
        "different exact prior selected Errorf member")
    fmt[0]["provider"] = "stock_fmt_errorf_scalar_and_single_wrap"
    changed_seen, node_seen = set(), 0
    for i,row in enumerate(prior["local_packages"]):
        if row["path"] == NODE:
            req(row["disposition"] == "source_only" and row["provider"] == "omitted_local",
                "different original Node source-only policy")
            prior["local_packages"][i] = node
            node_seen += 1
            continue
        name = MAIN if row["path"] == old.MAIN else row["path"]
        if name not in changed:
            continue
        req(row["disposition"] == "generated" and row["provider"] == "generated_local"
            and row["supported"] == row["unsupported"] == row["effects"] == [],
            "different original generated owner role")
        row["path"] = name
        row["files"] = [{"name":f["name"],"role":f["role"],"sha256":f["sha256"]} for f in changed[name]["files"]]
        changed_seen.add(name)
    req(node_seen == 1 and changed_seen == {READONLY,MAIN}, "different complete revised generated owner delta")
    prior["native_task_group_omissions"] = omissions
    resource = prior["manual_resources"]
    req(len(resource) == 1 and resource[0]["package"] == "treedb.dev/internal/pager"
        and "view_carrier_mode" not in resource[0], "different exact previous readonly resource spec")
    resource[0]["view_carrier_mode"] = "local_record_field_readonly"
    req(prior["provider_observers"] == [], "unexpected conditional observer grant")
    raw = old.canonical(prior)
    req(len(raw) == PREFLIGHT_BYTES and sha(raw) == PREFLIGHT_SHA, "different exact independently expanded v4 conditional policy")
    return prior
