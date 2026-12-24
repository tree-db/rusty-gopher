"""Materialize only the exact reviewed actual frozen root-record capsule policy.

No source acquisition, Go command, app execution, compilation or provider
permission occurs here. All input rows come from the two authenticated
historical artifacts and the explicit separately reviewed compact decisions.
The first expanded manifest has an empty observer grant and must stop.
"""
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import stat

INDEX_SHA = "b9b38c7aa165dc1c6d004e53a1cdd3406189e89189cc04fa5c1c5060a26f55ea"
OBSERVER_SCOPE_SHA = "5c64956a7a4493468730fc0d7ae0e3f269006d76a2323a1e7ec2b346194edd49"
CANDIDATE_SHA = "1798a65406ee7a98eb76eb3c809833a914998f45900faf21a7bcd8774def2fe9"
SOURCE_SHA = "7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
LINKED_SHA = "c326a57883bbeeb641ed35b23fcf99e3671d37ecea169d9e6c7b02c87f167ef9"
LIST_SHA = "d6919f76d4eece9b07c7f71861ef9d05cedce1ea041c50cfa65a6d5abbeafc99"
BINARY_SHA = "a4fb66834613e3075dbff3cd3a7ea4066c81b92906967003b71605f550e01fc7"
PREFLIGHT_SHA = "24a236947682f8ebd9d74e459add9201a287d502370933f97193ed18aaad8d90"
PREFLIGHT_BYTES = 6692151
MAIN = "treedb.dev/cmd/page_root_record_probe"


def req(condition, message):
    if not condition:
        raise ValueError(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def is_sha(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def canonical(value, sort_keys=False):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"),
                      sort_keys=sort_keys, allow_nan=False).encode("utf-8")


def no_duplicate_keys(items):
    result = {}
    for key, value in items:
        req(key not in result, "duplicate JSON object key: " + key)
        result[key] = value
    return result


def decode(raw):
    def invalid_constant(value):
        raise ValueError("invalid JSON constant: " + value)
    return json.loads(raw.decode("utf-8"), object_pairs_hook=no_duplicate_keys,
                      parse_constant=invalid_constant)


def exact_keys(value, keys, description):
    req(isinstance(value, dict) and set(value) == set(keys.split()),
        "different exact " + description + " keys")


def anchored(path, directory=False):
    path = Path(path).absolute()
    req(path.resolve(strict=True) == path, "symlinked evidence path: " + str(path))
    mode = path.lstat().st_mode
    req(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),
        "not an exact regular evidence path: " + str(path))
    return path


def read_exact(path, sha, size=None):
    raw = anchored(path).read_bytes()
    req((size is None or len(raw) == size) and digest(raw) == sha,
        "different physical evidence bytes: " + str(path))
    return raw


def reviewed_policy(index_path):
    path = anchored(index_path)
    index = decode(read_exact(path, INDEX_SHA))
    exact_keys(index, "schema compact_sha256 compact_bytes parts preflight_sha256 preflight_bytes", "policy index")
    req(index["schema"] == "treedb-root-record-actual872-v3-policy-index/v1"
        and index["preflight_sha256"] == PREFLIGHT_SHA
        and index["preflight_bytes"] == PREFLIGHT_BYTES and len(index["parts"]) == 15,
        "different exact reviewed policy index")
    raw = []
    for ordinal, part in enumerate(index["parts"], 1):
        exact_keys(part, "file bytes sha256", "policy fragment")
        req(part["file"] == f"part-{ordinal:02d}.json.chunk" and is_sha(part["sha256"])
            and type(part["bytes"]) is int and part["bytes"] > 0,
            "different ordered policy fragment")
        raw.append(read_exact(path.parent / part["file"], part["sha256"], part["bytes"]))
    compact = b"".join(raw)
    req(len(compact) == index["compact_bytes"] and digest(compact) == index["compact_sha256"],
        "different complete policy decision packet")
    policy = decode(compact)
    req(policy["schema"] == "treedb-root-record-actual872-explicit-v3-policy-materialization/v1"
        and policy["actual_candidate"]["sha256"] == CANDIDATE_SHA
        and policy["actual_reader"]["source_sha256"] == SOURCE_SHA
        and policy["actual_reader"]["binary_sha256"] == BINARY_SHA
        and policy["actual_reader"]["linked_sha256"] == LINKED_SHA
        and policy["actual_reader"]["go_list_sha256"] == LIST_SHA
        and policy["prior95_exact_ordered_file_member_effect_rejoin"] is True,
        "different actual reviewed policy authority")
    return policy


def checked_native_groups(raw, policy, selected_paths):
    req(len(raw) == 31862 and digest(raw) == LINKED_SHA,
        "different actual linked native records")
    linked = decode(raw)
    req(linked["binary_sha256"] == BINARY_SHA and linked["binary_bytes"] == 3433092
        and linked["build_path"] == MAIN and linked["go_version"] == "go1.26.3"
        and linked["other_linked_task_symbols"] == [],
        "different actual same native reader linked identity")
    seen, ordered = {}, []
    for key, count in (("runtime_list", 3), ("main_list", 61)):
        group = linked[key]
        req(group["len"] == count and len(group["tasks"]) == count,
            "different actual linked task array")
        for task in group["tasks"]:
            exact_keys(task, "symbol record state nfns functions", "linked task")
            symbol = task["symbol"]
            req(symbol.endswith("..inittask") and task["nfns"] == len(task["functions"]),
                "different actual linked task symbol or function count")
            if symbol in seen:
                req(seen[symbol] == task, "different repeated actual linked task")
            else:
                seen[symbol] = task
                ordered.append(task)
    reviewed = policy["native_task_coverage_candidates"]
    req(len(ordered) == len(reviewed) == 61
        and sum(len(t["functions"]) for t in ordered) == 96 - sum(len(t["functions"]) for t in linked["runtime_list"]["tasks"]),
        "different actual effective linked task inventory")
    omissions = []
    for ordinal, (task, row) in enumerate(zip(ordered, reviewed, strict=True)):
        name = task["symbol"].removesuffix("..inittask")
        task_sha = digest(canonical(task))
        req(row["ordinal"] == ordinal and row["package"] == name and name in selected_paths
            and row["task_symbol"] == task["symbol"] and row["task_sha256"] == task_sha
            and row["record_sha256"] == task["record"]["sha256"]
            and row["functions"] == [[f["symbol"], f["code"]["sha256"]] for f in task["functions"]],
            "different independently reviewed linked task row: " + name)
        if row["role"] in ("actual-nonlocal-omission-candidate", "actual-local-source-only-omission-candidate"):
            omissions.append((name, task["symbol"], task_sha))
        else:
            req(row["role"] in ("actual-existing-provider-task-candidate", "actual-generated-local-task-candidate"),
                "different explicit reviewed linked task disposition")
    declared = policy["native_task_group_omissions"]
    req(len(declared) == len(omissions) == 56
        and [(d["package"], d["task_symbol"], d["native_task_sha256"]) for d in declared] == omissions
        and all(isinstance(d["reason"], str) and d["reason"] for d in declared),
        "different actual explicit omitted native task groups")
    return declared


def measured_root_record_policy(actual_candidates_json, native_source, linked, content_dir, reviewed_policy_index):
    """Return the exact conditional v3 manifest with no provider observer grants.

    The caller must demonstrate that this manifest refuses emission and then
    separately bind the actual pre-emission observer census.
    """
    req(len(actual_candidates_json) == 15223609 and digest(actual_candidates_json) == CANDIDATE_SHA,
        "different actual source-only candidate inventory")
    req(len(native_source) == 1227517 and digest(native_source) == SOURCE_SHA,
        "different actual native source snapshot")
    p = reviewed_policy(reviewed_policy_index)
    candidate, source = decode(actual_candidates_json), decode(native_source)
    exact_keys(source, "schema root main packages", "native source snapshot")
    exact_keys(candidate, "schema root main go_version go_list_sha256 source_snapshot_sha256 physical_content_count package_count local_package_count nonlocal_package_count ignored_test_count no_provider_grant source_effect_authority program_execution rust_translation packages", "candidate inventory")
    req(source["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
        and candidate["schema"] == "go2rust-dependency-capsules/native-selected-candidates-v1"
        and candidate["root"] == source["root"] and candidate["main"] == source["main"] == MAIN
        and candidate["go_version"] == "go1.26.3" and candidate["go_list_sha256"] == LIST_SHA
        and candidate["source_snapshot_sha256"] == SOURCE_SHA
        and candidate["physical_content_count"] == 3063 and candidate["package_count"] == 168
        and candidate["local_package_count"] == 18 and candidate["nonlocal_package_count"] == 150
        and candidate["ignored_test_count"] == 112 and candidate["no_provider_grant"] is True
        and candidate["source_effect_authority"] is False and candidate["program_execution"] is False
        and candidate["rust_translation"] is False,
        "different actual no-grant source-only candidate identity")
    reviewed = sorted(p["packages"] + p["local_packages"], key=lambda row: row["ordinal"])
    req(len(reviewed) == len(candidate["packages"]) == len(source["packages"]) == 168
        and [r["ordinal"] for r in reviewed] == list(range(168))
        and len(p["packages"]) == 150 and len(p["local_packages"]) == 18,
        "different complete policy owner census")
    paths = set()
    physical = {}
    totals = Counter()
    phases = Counter()
    nonlocal_rows, local_rows = [], []
    reasons = p["reasons"]
    req(len(reasons) == 13 and all(isinstance(r, str) and r for r in reasons),
        "different reviewed explicit reasons")

    def reason(index):
        req(type(index) is int and 1 <= index <= len(reasons), "invalid explicit reason ID")
        return reasons[index - 1]

    for n, (review, c, src) in enumerate(zip(reviewed, candidate["packages"], source["packages"], strict=True)):
        exact_keys(c, "path name standard module files export_path export_sha256 imports members local_effects blockers local member_basis source_members declaration_candidates ignored_test_files", "candidate package")
        name = review["path"]
        req(name == c["path"] == src["path"] and name not in paths
            and review["name"] == c["name"] == src["name"]
            and digest(canonical(c, sort_keys=True)) == review["actual_candidate_row_sha256"]
            and digest(canonical(src, sort_keys=True)) == review["actual_source_row_sha256"]
            and c["files"] == src["files"] and c["imports"] == src["imports"]
            and all(dep in paths for dep in c["imports"])
            and c["export_path"] == src["export_path"]
            and c["export_sha256"] == src["export_sha256"] == review["reader_export_sha256"],
            "different exact actual candidate/source identity: " + name)
        paths.add(name)
        module = c["module"]
        if module is None:
            req(src["module_path"] == src["module_version"] == review["module_path"] == review["module_version"] == ""
                and c["standard"] is True and c["local"] is False,
                "different actual stock package module: " + name)
        else:
            exact_keys(module, "path version sum go_mod_sum go_mod_sha256 go_version", "candidate module")
            req(module == {"path":src["module_path"], "version":src["module_version"],
                           "sum":src["module_sum"], "go_mod_sum":src["go_mod_sum"],
                           "go_mod_sha256":src["go_mod_sha256"], "go_version":src["go_version"]}
                and module["path"] == review["module_path"] and module["version"] == review["module_version"]
                and c["standard"] is False,
                "different exact actual module provenance: " + name)
        is_local = "disposition" in review
        req(c["local"] is is_local and is_local == (module is not None and module["path"] == "treedb.dev"),
            "different actual local ownership classification: " + name)
        files = [[f["name"], f["role"], f["sha256"], f["bytes"]] for f in c["files"]]
        members = [[m["name"], m["kind"], m["file"], m["offset"]] for m in c["members"]]
        effects = [[e["file"], e["offset"], e["kind"], e["name"]] for e in c["local_effects"] + c["blockers"]]
        for label, rows in (("file", files), ("member", members), ("effect", effects)):
            plural = {"file": "files", "member": "members", "effect": "effects"}[label]
            req(len(rows) == review["source_" + label + "_count"]
                and digest(canonical(rows)) == review["source_" + plural + "_sha256"],
                "different ordered actual " + label + " inventory: " + name)
        req(digest(canonical(c["imports"])) == review["imports_sha256"],
            "different ordered actual imports: " + name)
        totals.update({"files":len(files), "members":len(members), "effects":len(c["local_effects"]),
                       "blockers":len(c["blockers"]), "ignored":len(c["ignored_test_files"])})
        for f in c["files"]:
            pin, size = f["sha256"], f["bytes"]
            req(is_sha(pin) and type(size) is int and size >= 0
                and (pin not in physical or physical[pin] in (None, size)),
                "different actual physical source size or digest")
            physical[pin] = size
        if c["export_sha256"]:
            req(is_sha(c["export_sha256"]) and c["export_path"], "different actual export archive identity")
            physical.setdefault(c["export_sha256"], None)
        else:
            req(name == "unsafe" and not c["export_path"], "missing actual selected export archive")
        row = {"path":name, "name":c["name"]}
        if is_local:
            row.update(disposition=review["disposition"], provider=review["provider"])
        else:
            row.update(role=review["role"], provider=review["provider"],
                       module=None if module is None else dict(module, licenses=review["module_licenses"] or []))
        row.update(files=[dict(name=f[0], role=f[1], sha256=f[2]) for f in files],
                   supported=[], unsupported=[], effects=[])
        decisions = review["member_decisions"]
        if decisions is None:
            req(is_local and review["disposition"] == "generated" and review["effect_decisions"] is None,
                "missing explicit per-row member/effect decisions")
            totals.update({"generatedLocal":1,"generatedLocalMembers":len(members),"generatedLocalEffects":len(effects)})
        else:
            req(len(decisions) == len(members) and len(review["effect_decisions"]) == len(effects),
                "missing individually reviewed actual decisions: " + name)
            prefix = "local" if is_local else "nonlocal"
            if is_local:
                req(review["disposition"] == "source_only", "different explicit local source disposition")
                totals["sourceOnlyLocal"] += 1
            for (member_name, kind, _, _), (supported, reason_id) in zip(members, decisions, strict=True):
                req(type(supported) is bool, "invalid explicit member support decision")
                row["supported" if supported else "unsupported"].append(
                    {"name":member_name,"kind":kind,"reason":reason(reason_id)})
                totals[prefix + ("Supported" if supported else "Unsupported")] += 1
            for (file, offset, kind, effect_name), (disposition, phase, reason_id) in zip(effects, review["effect_decisions"], strict=True):
                row["effects"].append({"file":file,"offset":offset,"kind":kind,"name":effect_name,
                                       "disposition":disposition,"phase":phase,"reason":reason(reason_id)})
                phases[disposition + "/" + phase] += 1
                totals[prefix+"Effects"] += 1
        (local_rows if is_local else nonlocal_rows).append(row)
    req(dict(totals)["files"] == 2971 and totals["members"] == 17157
        and totals["effects"] == 1875 and totals["blockers"] == 2625 and totals["ignored"] == 112,
        "different complete actual source candidate census")
    req(dict(phases) == p["totals"]["phase"] and all(totals[k] == v for k,v in p["totals"].items()
        if k not in ("phase","taskGroups","omittedGroups")), "different explicit policy phase/member census")
    req(MAIN in paths and len(physical) == 3063, "different actual source/export content census")
    content = anchored(content_dir, directory=True)
    req({f.name for f in content.iterdir()} == set(physical), "different exact retained physical object inventory")
    for pin, size in physical.items():
        read_exact(content / pin, pin, size)
    omissions = checked_native_groups(linked, p, paths)
    h = p["manifest_header"]
    req(h == {"schema":"go2rust-dependency-capsules/v3","target":"go1.26.3/linux/amd64/v1",
              "launch":"ordinary-sequential-non-fips","default_godebug":"","provider_observers":[]},
        "different exact no-grant manifest header")
    manifest = {"schema":h["schema"],"target":h["target"],"launch":h["launch"],
                "default_godebug":h["default_godebug"],"packages":nonlocal_rows,"provider_observers":[],
                "native_task_group_omissions":omissions,"local_packages":local_rows,
                "manual_resources":p["manual_resources"]}
    raw = canonical(manifest)
    req(len(raw) == PREFLIGHT_BYTES and digest(raw) == PREFLIGHT_SHA,
        "different exact independently expanded conditional preflight manifest")
    return manifest


def bind_root_record_observers(actual, reviewed_scope):
    """Use only the actual refused pre-emission census, with a fixed reviewed ceiling."""
    scope = decode(read_exact(reviewed_scope, OBSERVER_SCOPE_SHA))
    req(scope["schema"] == "treedb-root-record-v3-reviewed-provider-observer-policy/v1"
        and scope["actual871_source_sha256"] == SOURCE_SHA
        and scope["actual871_binary_sha256"] == BINARY_SHA
        and scope["preflight_manifest_sha256"] == PREFLIGHT_SHA,
        "different actual reviewed observer scope")
    exact_keys(actual, "schema program_scope source_sha256 native_binary_sha256 manifest_sha256 roles",
               "actual stopped observer census")
    req(actual["schema"] == "typed-ir-dependency-capsule-observer-census/v1"
        and actual["program_scope"] == "fixed_command_pre_emission_no_grant"
        and actual["source_sha256"] == SOURCE_SHA and actual["native_binary_sha256"] == BINARY_SHA
        and actual["manifest_sha256"] == PREFLIGHT_SHA,
        "different actual no-grant observer census authority")
    rows, expected = actual["roles"], scope["roles"]
    req(len(rows) == len(expected) == scope["max_roles"] == 24
        and [r["role"] for r in rows] == sorted(r["role"] for r in rows)
        and [r["role"] for r in rows] == [r["role"] for r in expected],
        "different actual complete reviewed provider role census")
    result, seen = [], {}
    for measured, rule in zip(rows, expected, strict=True):
        exact_keys(measured, "role observed_packages", "actual observer row")
        role, names = measured["role"], measured["observed_packages"]
        req(rule["required"] is True and role not in scope["forbidden_roles"]
            and isinstance(names,list) and all(isinstance(v,str) and v for v in names)
            and names == sorted(set(names)), "different actual observer row: " + role)
        if rule["match"] == "exact":
            req(names == rule["observed_packages"], "different actual exact approved observer scope: " + role)
        else:
            req(rule["match"] == "subset_equal_stock_interface" and role in ("stock","interface")
                and set(names).issubset(rule["observed_packages"]), "different actual stock/interface observer scope")
        seen[role] = names
        result.append({"role":role,"observed_packages":names,"reason":rule["reason"]})
    req(seen["stock"] == seen["interface"], "different shared stock/interface observer")
    return result
