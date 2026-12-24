#!/usr/bin/env python3
"""Materialize the exact reviewed measured first-page dependency policy.

These are explicit per-row decisions over two authenticated actual source
and native ledgers, not a general dependency or provider inference rule.
An empty observer list deliberately refuses; bind only measured actual
roles within the exact separately reviewed observer policy.
"""
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import stat
import zipfile

CANDIDATE_ZIP_SHA = "9131d3b92e3ef80fce0997e0d380bf593dda6c37577ee8577d954308aa65ecae"
CANDIDATE_ZIP_BYTES = 4646125
CANDIDATE_SHA = "6cfcb50886741bab788e86ea024268e0cf09c65655f13df89d117cdeb331a340"
CANDIDATE_RECEIPT_SHA = "d0546e21730c0b29024201b53cee40df58d81e346a49d14ff834687d0dc0758f"
SOURCE_SHA = "79d142a1c0c046b5f1978d2668589e2b843287b9df43180d3ea595e7e364a17e"
LINKED_SHA = "1bbbdd9c2c9367b626bf83c3be2fc27113a4e87a435e40defdd346a4ca502327"
BINARY_SHA = "4ff9c527eb66008fb87dfb5f8b55351b1ba594b75433d5374bb2e9106c515ecd"
PREFLIGHT_SHA = "879d85f58e60bd3174a0e615c7e58b51f2b6f0ecdc64cd6cb3657dc7116100e6"
ROOT = "/home/runner/work/_temp/tree-db-page-native-proof/reader"
MAIN = "treedb.dev/cmd/page_wire_probe"


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def sha(body):
    return hashlib.sha256(body).hexdigest()


def canonical_manifest(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode("utf-8")


def obj(raw):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "duplicate explicit policy/source key")
            result[key] = value
        return result
    result = json.loads(raw, object_pairs_hook=unique)
    require(isinstance(result, dict), "different explicit policy/source object")
    return result


def regular(path, size=None, digest=None):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "noncanonical actual reviewed input file")
    raw = path.read_bytes()
    require((size is None or len(raw) == size) and (digest is None or sha(raw) == digest),
            "different actual reviewed input bytes: " + str(path))
    return raw


def local_file(root, name):
    require(name and Path(name).name == name and name not in (".", "..")
            and not any(c in name for c in "\\/\x00\r\n"), "different exact policy part name")
    return root / name


def candidate_archive(path):
    raw = regular(path, CANDIDATE_ZIP_BYTES, CANDIDATE_ZIP_SHA)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members = {}
        total = 0
        for entry in z.infolist():
            name = entry.filename
            p = PurePosixPath(name)
            require(not entry.is_dir() and name not in members and p.parts
                    and not p.is_absolute() and p.as_posix() == name
                    and all(v not in ("", ".", "..") for v in p.parts)
                    and not any(c in name for c in "\\\x00\r\n")
                    and stat.S_IFMT(entry.external_attr >> 16) in (0, stat.S_IFREG)
                    and 0 <= entry.file_size <= 32 * 1024 * 1024,
                    "different actual retained policy-free artifact member")
            members[name] = entry
            total += entry.file_size
        require(len(members) == 13 and total <= 64 * 1024 * 1024,
                "different actual retained policy-free artifact census")
        def take(name, size, digest):
            entry = members.get(name)
            require(entry is not None and entry.file_size == size, "missing actual candidate artifact member")
            data = z.read(entry)
            require(len(data) == size and sha(data) == digest, "different exact actual candidate evidence")
            return data
        candidate = obj(take("candidate-inventory.stdout", 1564328, CANDIDATE_SHA))
        take("CANDIDATE-INVENTORY-RECEIPT.json", 1322, CANDIDATE_RECEIPT_SHA)
    require(candidate["schema"] == "go2rust-dependency-capsules/library-selected-candidates-v1"
            and candidate["library"] == "treedb.dev/engine/page"
            and len(candidate["packages"]) == 95, "different actual measured library candidate output")
    return candidate


def identity_array(values, keys):
    return [[row[k] for k in keys] for row in values]


def identity_sha(values, keys):
    return sha(canonical_manifest(identity_array(values, keys)))


def actual_linked_groups(linked, reviewed):
    require(sha(canonical_manifest(linked) + b"\n") == LINKED_SHA
            and linked["binary_sha256"] == BINARY_SHA and linked["build_path"] == MAIN
            and linked["runtime_list"]["len"] == 3 and linked["main_list"]["len"] == 34,
            "different actual same native reader linked metadata")
    actual, seen = [], {}
    for phase in ("runtime_list", "main_list"):
        for task in linked[phase]["tasks"]:
            symbol = task["symbol"]
            if symbol in seen:
                require(task == seen[symbol], "different repeated actual linked task record")
                continue
            seen[symbol] = task
            require(symbol.endswith("..inittask"), "different actual native owner task symbol")
            actual.append((symbol[:-len("..inittask")], symbol, sha(canonical_manifest(task)),
                           [f["symbol"] for f in task["functions"]], task["nfns"], phase == "runtime_list"))
    require(len(actual) == len(reviewed) == 34 and sum(row[4] for row in actual) == 56,
            "different actual measured native linked groups/functions")
    for a, row in zip(actual, reviewed, strict=True):
        require(a == (row["package"], row["task_symbol"], row["native_task_sha256"],
                      row["ordered_functions"], row["nfns"], row["runtime_phase"]),
                "different exact actual native linked function order/group digest")
    return {p: (sym, digest) for p, sym, digest, _, _, _ in actual}


def explicit_source_policy(index_path, index_sha, native_source, linked, candidate_path):
    ix = obj(regular(index_path, digest=index_sha))
    require(ix["schema"] == "treedb-page-v2-measured-policy-replay-index/v1"
            and ix["source_artifact"] == 17777774358 and ix["native_artifact"] == 17780444017
            and ix["candidate_artifact"] == 17778573655, "different exact reviewed policy index")
    spec = ix["materialization"]
    require(len(spec["parts"]) == 8 and spec["bytes"] == 297834, "different actual policy part census")
    material = b"".join(regular(local_file(index_path.parent, part["file"]),
                               part["bytes"], part["sha256"]) for part in spec["parts"])
    require(len(material) == spec["bytes"] and sha(material) == spec["sha256"],
            "different exact complete reviewed source decision array")
    packet = obj(material)
    require(packet["schema"] == "treedb-page-actual854-855-explicit-policy-materialization/v1"
            and packet["actual_candidate"]["sha256"] == CANDIDATE_SHA
            and packet["actual_reader"]["source_sha256"] == SOURCE_SHA
            and packet["actual_reader"]["linked_raw_sha256"] == LINKED_SHA
            and packet["actual_reader"]["binary_sha256"] == BINARY_SHA
            and packet["actual_reader"]["root"] == ROOT and packet["actual_reader"]["main"] == MAIN,
            "different actual source/native policy premise")
    require(native_source["schema"] == "go2rust-dependency-capsules/source-snapshot-v1"
            and native_source["root"] == ROOT and native_source["main"] == MAIN
            and len(native_source["packages"]) == 98
            and sha((json.dumps(native_source, sort_keys=True, indent=2) + "\n").encode()) == SOURCE_SHA,
            "different exact source snapshot for policy expansion")
    candidate = candidate_archive(candidate_path)
    actual_packages = [p for p in native_source["packages"] if p["module_path"] != "treedb.dev"]
    require(len(actual_packages) == len(candidate["packages"]) == len(packet["packages"]) == 95,
            "different exact nonlocal source/candidate/policy owner census")
    task_map = actual_linked_groups(linked, packet["native_task_coverage_candidates"])
    groups = packet["native_task_group_omissions"]
    require(len(groups) == 29 and len({r["package"] for r in groups}) == 29
            and {r["package"] for r in groups} == {r["package"] for r in packet["native_task_coverage_candidates"]
                          if r["scope"] == "explicit_unrepresented_native_task_group"},
            "different explicit actual native omission group roster")
    for row in groups:
        require(task_map[row["package"]] == (row["task_symbol"], row["native_task_sha256"])
                and row["reason"], "different actual native omission group declaration")

    reasons = packet["reasons"]
    def reason(n):
        require(type(n) is int and 1 <= n <= len(reasons) and isinstance(reasons[n - 1], str)
                and reasons[n - 1], "missing exact reviewed policy reason")
        return reasons[n - 1]

    packages = []
    counts = {"packages": 0, "supported": 0, "unsupported": 0, "effects": 0,
              "phase": {"source_only": 0, "task": 0, "static_read": 0, "lazy": 0},
              "native_groups": len(groups)}
    file_count = 0
    for source, original, d in zip(actual_packages, candidate["packages"], packet["packages"], strict=True):
        require(source["path"] == original["path"] == d["path"]
                and source["name"] == original["name"] == d["name"]
                and sha(json.dumps(original, ensure_ascii=False, indent=2).encode()) == d["candidate_row_sha256"],
                "different exact originally measured package row")
        files, members, effects, imports = original["files"], original["members"], \
            original["local_effects"] + original["blockers"], original["imports"]
        require(len(files) == d["source_file_count"]
                and identity_sha(files, ("name","role","sha256")) == d["source_files_sha256"]
                and len(members) == d["source_member_count"]
                and identity_sha(members, ("name","kind","file","offset")) == d["source_members_sha256"]
                and len(effects) == d["source_effect_count"]
                and identity_sha(effects, ("file","offset","kind","name")) == d["source_effects_sha256"]
                and sha(canonical_manifest(imports)) == d["imports_sha256"]
                and identity_array(files, ("name","role","sha256")) ==
                    identity_array(source["files"], ("name","role","sha256"))
                and imports == source["imports"]
                and source["export_path"] == d["reader_export_path"]
                and source["export_sha256"] == d["reader_export_sha256"],
                "different actual source roles/imports/current reader archive or aligned policy identity: " + d["path"])
        module = original["module"]
        if module is None:
            require(not source["module_path"] and d["module_licenses"] is None and original["standard"],
                    "different actual standard owner")
        else:
            require(not original["standard"] and {
                "path": source["module_path"], "version": source["module_version"],
                "sum": source["module_sum"], "go_mod_sum": source["go_mod_sum"],
                "go_mod_sha256": source["go_mod_sha256"], "go_version": source["go_version"]
                } == module and isinstance(d["module_licenses"], list),
                "different actual external module owner/sums")
            module = dict(module, licenses=d["module_licenses"])
        reason(d["scope_reason_id"])
        supported, unsupported, source_effects = [], [], []
        for row, choice in zip(members, d["member_decisions"], strict=True):
            admit, why = choice
            require(type(admit) is bool, "different exact explicit member disposition")
            (supported if admit else unsupported).append({"name": row["name"], "kind": row["kind"],
                                                          "reason": reason(why)})
        for row, choice in zip(effects, d["effect_decisions"], strict=True):
            disposition, phase, why = choice
            require(phase in counts["phase"], "different explicit source effect phase")
            source_effects.append({"file": row["file"], "offset": row["offset"], "kind": row["kind"],
                                   "name": row["name"], "disposition": disposition,
                                   "phase": phase, "reason": reason(why)})
            counts["phase"][phase] += 1
        package = {"path": d["path"], "name": d["name"], "role": d["role"], "provider": d["provider"],
                   "module": module, "files": files, "supported": supported, "unsupported": unsupported,
                   "effects": source_effects}
        packages.append(package)
        counts["packages"] += 1
        counts["supported"] += len(supported)
        counts["unsupported"] += len(unsupported)
        counts["effects"] += len(source_effects)
        file_count += len(files)
    require(counts == ix["totals"] and file_count == 2065, "different explicit complete reviewed policy counts")
    manifest = dict(packet["manifest_header"], packages=packages, native_task_group_omissions=groups)
    require(manifest["provider_observers"] == [] and len(canonical_manifest(manifest)) == 2508143
            and sha(canonical_manifest(manifest)) == PREFLIGHT_SHA == ix["preflight"]["sha256"],
            "different exact reviewed expanded pre-emission source/effect manifest")
    observer = ix["observer_scope"]
    allowed = obj(regular(local_file(index_path.parent, observer["file"]), observer["bytes"], observer["sha256"]))
    require(allowed["schema"] == "treedb-page-v2-reviewed-provider-observer-policy/v1"
            and allowed["actual855_source_sha256"] == SOURCE_SHA
            and allowed["actual855_binary_sha256"] == BINARY_SHA and allowed["max_roles"] == 22,
            "different exact reviewed actual observer scope")
    return manifest, allowed


def bind_observer_census(rows, allowed):
    expected = allowed["roles"]
    require(len(rows) == len(expected) == allowed["max_roles"] == 22
            and [r["role"] for r in rows] == sorted(r["role"] for r in rows)
            and [r["role"] for r in rows] == [r["role"] for r in expected],
            "unexpected missing or extra actual provider role")
    result, seen = [], {}
    for measured, scope in zip(rows, expected, strict=True):
        names, role = measured["observed_packages"], measured["role"]
        require(set(measured) == {"role", "observed_packages"} and scope["required"] is True
                and role not in allowed["forbidden_roles"]
                and isinstance(names, list) and all(isinstance(p, str) and p for p in names)
                and names == sorted(set(names)), "different exact measured provider role/package row")
        if scope["match"] == "exact":
            require(names == scope["observed_packages"], "actual observer row differs from exact approved scope: " + role)
        elif scope["match"] == "subset_equal_stock_interface":
            require(role in ("stock", "interface") and set(names).issubset(scope["observed_packages"]),
                    "unexpected broader actual stock/interface observed owner")
        else:
            raise ValueError("different explicit reviewed observer match rule")
        seen[role] = names
        result.append({"role": role, "observed_packages": names, "reason": scope["reason"]})
    require(seen["stock"] == seen["interface"], "different actual same-stock/interface observed package sets")
    return result
