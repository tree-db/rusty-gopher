#!/usr/bin/env python3
"""Apply the explicit measured Meta decision delta to the authenticated page policy.

The complete original package/source/member/effect identities are reused, not
inferred. Only exact reviewed old/new decisions and actual current linked
and export identities may change. An empty observer list deliberately stops.
"""
import hashlib
import json
from pathlib import Path

BASE_INDEX_SHA = "6242c6aac4b4402db5eb25e00c557def168f879835551663b1c2a181b76c4689"
BASE_POLICY_SHA = "a5527defb150d66b1ab29348c07082e9aee03ac8922bf5afedaee37f6f531702"
DELTA_SHA = "3150e24675a2412537ce725b910ac1dd419be9c25a48c1c17d57e1dd5649d5c2"
SOURCE_SHA = "9112146ef94a7e05d1ad62936d33a788b56ee951c8c24ef3860bb2d13bd35276"
LINKED_SHA = "319e3c26b1175fe82bda5b49b22167b51f33353aa25bb7679748ae72b68d0039"
BINARY_SHA = "45c89745f25a513c93cb717147ea9184e8783d554dbba15dcb921c8fb091fed2"
PREFLIGHT_SHA = "4712871050b29ba694d3c786a4662adb4f63fb09db3e8c43fafa47cd9f67cc6f"
ROOT = "/home/runner/work/_temp/tree-db-page-meta-native-proof/reader"
MAIN = "treedb.dev/cmd/page_meta_probe"


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def measured_meta_policy(old, base_index, delta_index, delta_index_sha,
                         native_source, linked, candidate_archive, content_dir):
    """Return explicit actual source/effect policy with no observer authority."""
    ix = old.obj(old.regular(base_index, digest=BASE_INDEX_SHA))
    req(ix["schema"] == "treedb-page-v2-measured-policy-replay-index/v1"
        and ix["source_artifact"] == 17777774358 and ix["native_artifact"] == 17780444017
        and ix["candidate_artifact"] == 17778573655, "different exact original explicit policy index")
    original = ix["materialization"]
    material = b"".join(old.regular(old.local_file(base_index.parent, row["file"]),
                       row["bytes"], row["sha256"]) for row in original["parts"])
    req(len(original["parts"]) == 8 and len(material) == original["bytes"] == 297834
        and old.sha(material) == original["sha256"] == BASE_POLICY_SHA,
        "different reviewed complete original policy")
    packet = old.obj(material)
    req(packet["schema"] == "treedb-page-actual854-855-explicit-policy-materialization/v1"
        and packet["actual_candidate"]["sha256"] == old.CANDIDATE_SHA
        and packet["actual_reader"]["binary_sha256"] ==
            "4ff9c527eb66008fb87dfb5f8b55351b1ba594b75433d5374bb2e9106c515ecd"
        and packet["manifest_header"]["provider_observers"] == [],
        "different original explicit policy premise")
    delta_ix = old.obj(old.regular(delta_index, digest=delta_index_sha))
    req(delta_ix["schema"] == "treedb-meta-v2-measured-delta-held-index/v1"
        and len(delta_ix["parts"]) == 2 and delta_ix["bytes"] == 68759
        and delta_ix["sha256"] == DELTA_SHA, "different exact reviewed measured delta index")
    raw = b"".join(old.regular(old.local_file(delta_index.parent, row["file"]),
                  row["bytes"], row["sha256"]) for row in delta_ix["parts"])
    req(len(raw) == delta_ix["bytes"] and old.sha(raw) == DELTA_SHA,
        "different exact reviewed complete Meta decision delta")
    delta = old.obj(raw)
    actual = delta["actual_reader"]
    req(delta["schema"] == "treedb-meta-v2-explicit-measured-policy-delta/v1"
        and delta["base"] == delta_ix["base"] and delta["base"]["policy_sha256"] == BASE_POLICY_SHA
        and delta["base"]["preflight_sha256"] == ix["preflight"]["sha256"]
        and delta["base"]["candidate_sha256"] == old.CANDIDATE_SHA
        and actual == delta_ix["actual_reader"] and actual["source_sha256"] == SOURCE_SHA
        and actual["linked_raw_sha256"] == LINKED_SHA and actual["binary_sha256"] == BINARY_SHA
        and actual["root"] == ROOT and actual["main"] == MAIN
        and delta["expected_preflight"] == delta_ix["expected_preflight"],
        "different exact actual current source-policy premise")
    req(native_source["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
        and native_source["root"] == ROOT and native_source["main"] == MAIN
        and len(native_source["packages"]) == 98
        and old.sha((json.dumps(native_source, sort_keys=True, indent=2) + "\n").encode()) == SOURCE_SHA
        and old.sha(old.canonical_manifest(linked) + b"\n") == LINKED_SHA
        and linked["binary_sha256"] == BINARY_SHA and linked["build_path"] == MAIN
        and linked["runtime_list"]["len"] == 3 and linked["main_list"]["len"] == 34,
        "different authenticated actual Meta native source and linked evidence")
    candidate = old.candidate_archive(candidate_archive)
    actual_packages = [p for p in native_source["packages"] if p["module_path"] != "treedb.dev"]
    req(len(actual_packages) == len(candidate["packages"]) == len(packet["packages"])
        == len(delta["actual_reader_exports"]) == 95, "different exact source owner census")
    # Rejoin actual native task records, including identical duplicate runtime
    # entries in main; all old physical task hashes are stale on this binary.
    tasks, seen = [], {}
    for phase in ("runtime_list", "main_list"):
        for task in linked[phase]["tasks"]:
            symbol = task["symbol"]
            if symbol in seen:
                req(task == seen[symbol], "different duplicate actual native task")
                continue
            seen[symbol] = task
            req(symbol.endswith("..inittask"), "different actual task identity")
            tasks.append((symbol[:-len("..inittask")], symbol, old.sha(old.canonical_manifest(task)),
                          [f["symbol"] for f in task["functions"]], task["nfns"], phase == "runtime_list"))
    reviewed = delta["native_task_coverage_candidates"]
    req(len(tasks) == len(reviewed) == 34 and sum(row[4] for row in tasks) == 56,
        "different current actual native task/function census")
    for task, row in zip(tasks, reviewed, strict=True):
        req(task == (row["package"], row["task_symbol"], row["native_task_sha256"],
                     row["ordered_functions"], row["nfns"], row["runtime_phase"]),
            "different current actual ordered linked group")
    task_map = {p: (sym, digest) for p, sym, digest, _, _, _ in tasks}
    groups = delta["native_task_group_omissions"]
    req(len(groups) == 29 and len({r["package"] for r in groups}) == 29
        and {r["package"] for r in groups} == {r["package"] for r in reviewed
            if r["scope"] == "explicit_unrepresented_native_task_group"},
        "different current actual explicit omitted group roster")
    for row in groups:
        req(task_map[row["package"]] == (row["task_symbol"], row["native_task_sha256"])
            and row["reason"], "different current actual omitted native group")
    # Exact old/new explicit decision edits; no package wildcard or automatic
    # support/phase inference. Every unchanged old row retains identity.
    reasons = packet["reasons"]
    for row in delta["reason_replacements"]:
        n = row["id"]
        req(type(n) is int and 0 < n <= len(reasons) and reasons[n - 1] == row["before"],
            "different exact original source decision reason")
        reasons[n - 1] = row["after"]
    for row in delta["reason_additions"]:
        req(row["id"] == len(reasons) + 1 and row["reason"], "different explicit appended source reason")
        reasons.append(row["reason"])
    def reason(n):
        req(type(n) is int and 0 < n <= len(reasons) and isinstance(reasons[n - 1],str)
            and reasons[n - 1], "missing actual explicit decision reason")
        return reasons[n - 1]
    edits = {row["path"]: row for row in delta["package_changes"]}
    req(len(edits) == len(delta["package_changes"]) == 5, "different explicit provider role edits")
    packages = []
    counts = {"package_rows": 0, "supported_members": 0, "unsupported_members": 0, "source_effects": 0,
              "phases": {"source_only": 0, "task": 0, "static_read": 0, "lazy": 0}, "provider_observers": []}
    file_count = 0
    for source, original, decision, export in zip(actual_packages, candidate["packages"],
                                                 packet["packages"], delta["actual_reader_exports"], strict=True):
        path = source["path"]
        req(path == original["path"] == decision["path"] == export["path"]
            and source["name"] == original["name"] == decision["name"]
            and old.sha(json.dumps(original, ensure_ascii=False, indent=2).encode()) == decision["candidate_row_sha256"],
            "different exact original measured package row")
        files, members, effects, imports = original["files"], original["members"], \
            original["local_effects"] + original["blockers"], original["imports"]
        req(len(files) == decision["source_file_count"]
            and old.identity_sha(files, ("name","role","sha256")) == decision["source_files_sha256"]
            and len(members) == decision["source_member_count"]
            and old.identity_sha(members, ("name","kind","file","offset")) == decision["source_members_sha256"]
            and len(effects) == decision["source_effect_count"]
            and old.identity_sha(effects, ("file","offset","kind","name")) == decision["source_effects_sha256"]
            and old.sha(old.canonical_manifest(imports)) == decision["imports_sha256"]
            and old.identity_array(files, ("name","role","sha256")) ==
                old.identity_array(source["files"], ("name","role","sha256"))
            and imports == source["imports"] and source["export_sha256"] == export["export_sha256"],
            "different actual complete physical source/role/import or current export: " + path)
        if export["export_sha256"]:
            digest = export["export_sha256"]
            req(export["export_member"] == "native-selected-content/" + digest and source["export_path"],
                "different actual current export archive identity")
            raw = old.regular(content_dir / digest, export["export_bytes"], digest)
            req(old.regular(Path(source["export_path"]), export["export_bytes"], digest) == raw,
                "different actual current physical checked export archive")
        else:
            req(path == "unsafe" and export["export_member"] is None and export["export_bytes"] is None
                and not source["export_path"], "different actual canonical unsafe export absence")
        module = original["module"]
        if module is None:
            req(not source["module_path"] and decision["module_licenses"] is None and original["standard"],
                "different original standard source owner")
        else:
            req(not original["standard"] and {
                "path": source["module_path"], "version": source["module_version"],
                "sum": source["module_sum"], "go_mod_sum": source["go_mod_sum"],
                "go_mod_sha256": source["go_mod_sha256"], "go_version": source["go_version"]}
                == module and isinstance(decision["module_licenses"],list), "different original external module owner")
            module = dict(module, licenses=decision["module_licenses"])
        edit = edits.pop(path, None)
        if edit is not None:
            req(decision["role"] == edit["before_role"] and decision["provider"] == edit["before_provider"],
                "different exact original role/provider")
            decision["role"], decision["provider"] = edit["after_role"], edit["after_provider"]
            for change in edit["member_decision_changes"]:
                j = change["index"]
                req(type(j) is int and 0 <= j < len(members)
                    and {k: members[j][k] for k in ("name","kind","file","offset")} == change["identity"]
                    and decision["member_decisions"][j] == change["before"],
                    "different exact original supported member decision")
                decision["member_decisions"][j] = change["after"]
        reason(decision["scope_reason_id"])
        supported, unsupported, source_effects = [], [], []
        for row, choice in zip(members, decision["member_decisions"], strict=True):
            admit, why = choice
            req(type(admit) is bool, "different actual explicit original member decision")
            (supported if admit else unsupported).append({"name": row["name"], "kind": row["kind"], "reason": reason(why)})
        for row, choice in zip(effects, decision["effect_decisions"], strict=True):
            disposition, phase, why = choice
            req(phase in counts["phases"], "different explicit source effect phase")
            source_effects.append({"file": row["file"], "offset": row["offset"], "kind": row["kind"],
                "name": row["name"], "disposition": disposition, "phase": phase, "reason": reason(why)})
            counts["phases"][phase] += 1
        packages.append({"path": path, "name": decision["name"], "role": decision["role"],
            "provider": decision["provider"], "module": module, "files": files, "supported": supported,
            "unsupported": unsupported, "effects": source_effects})
        counts["package_rows"] += 1
        counts["supported_members"] += len(supported)
        counts["unsupported_members"] += len(unsupported)
        counts["source_effects"] += len(source_effects)
        file_count += len(files)
    req(not edits and file_count == 2065, "missing explicit role edit or different complete original file census")
    manifest = dict(packet["manifest_header"], packages=packages, native_task_group_omissions=groups)
    serialized = old.canonical_manifest(manifest)
    want = delta["expected_preflight"]
    req(all(counts[k] == want[k] for k in counts) and len(serialized) == want["bytes"] == 2520567
        and old.sha(serialized) == want["sha256"] == PREFLIGHT_SHA and manifest["provider_observers"] == [],
        "different exact reviewed current expanded source/effect preflight")
    return manifest


def bind_meta_observers(rows, allowed):
    """Bind only actual independently reviewed observer rows; never infer support."""
    req(allowed["actual860_source_sha256"] == SOURCE_SHA and allowed["actual860_binary_sha256"] == BINARY_SHA,
        "different current exact reviewed observer scope")
    expected = allowed["roles"]
    req(len(rows) == len(expected) == allowed["max_roles"]
        and [r["role"] for r in rows] == sorted(r["role"] for r in rows)
        and [r["role"] for r in rows] == [r["role"] for r in expected],
        "unexpected actual provider role census")
    result, seen = [], {}
    for measured, scope in zip(rows, expected, strict=True):
        names, role = measured["observed_packages"], measured["role"]
        req(set(measured) == {"role", "observed_packages"} and scope["required"] is True
            and role not in allowed["forbidden_roles"] and isinstance(names,list)
            and all(isinstance(p,str) and p for p in names) and names == sorted(set(names)),
            "different actual provider observer row")
        if scope["match"] == "exact":
            req(names == scope["observed_packages"], "different actual exact approved provider scope: " + role)
        elif scope["match"] == "subset_equal_stock_interface":
            req(role in ("stock","interface") and set(names).issubset(scope["observed_packages"]),
                "different actual broader stock/interface observer")
        else:
            raise ValueError("unexpected actual explicit observer match policy")
        seen[role] = names
        result.append({"role": role, "observed_packages": names, "reason": scope["reason"]})
    req(seen["stock"] == seen["interface"], "different actual shared stock/interface observed owner")
    return result
