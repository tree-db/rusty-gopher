#!/usr/bin/env python3
"""Neutral manual initializer report/regeneration qualification, first v2 scope.

The actual ordinary v1 lifecycle author supplies unchanged Go-free Rust
tool and .d proof helpers; the immutable original v2 physical initializer
verifier supplies original source/InitOrder/Store/startup joins. This
fixture adds only scenario-specific stable-contract/ownership evidence.
No initializer candidate or promotion is requested in this first step.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import types

BASE_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
V2_PHYSICAL_SHA = "d258fd228dc6389243034820f0fa6fbe6172459b03f812b1985f5c11edb8b54a"
FIXTURE = {
    "consumer/go.mod": "f734ceb40f8217a7e14bbcab8b6c687484eed084d2c142226e6760e7c317d951",
    "consumer/a_before.go": "46eabbb5b7712c0017cac1d64037f78f6a17dc85decd0f5eaca25409ca12714e",
    "consumer/b_values.go": "e50faf38d6cce61d789a366a77cc8a25537b43daeaf40213baf0f6f2d66dd562",
    "consumer/c_transform.go": "d8a6660c644af0c0efb6e985f3476f029ab9dfb180db347a70be6c8011992164",
    "consumer/main.go": "b82217da74209b57afef6555a2ef61e8cbbbb8a9e8c1da70c95717e861baf81a",
    "consumer/manual/bias.rs": "12a8c9e7732dac6053c4248b5879a1b833a9763ee3cfaa7021ecb092af404ddd",
    "consumer/manual/scale.rs": "23f7d3ba819ae504b681464c34e64d806f16d7b7c9023abb73fdc2f5f7f074cb",
    "consumer/manual/transform.rs": "b8d8b181fb0c05caa7ac33b6d4c03e9bebfe97fe08bcdada3a0cd2799408daa8",
    "revisions/main-v2.go.txt": "df0bf43b1f2c61d8c4077bec2d13878c8817d3cc18f102ffede7fd8e4dcc95dd",
    "revisions/a_before-shifted.go.txt": "142b34292c9c6c60bf313d751eec77eeec0e52d01d811256ca0f33938bd32361",
    "consumer/manual/manual-adapters.json": "274e7a5416769beed870a0b6dfa7f5d9732e707e4d1c658ddc60628cca2e802b",
}
MODULE = "example.invalid/manualinitregen"
BODY_ID = "go.func/v1:" + MODULE + "#Transform"
INIT_IDS = {name: "go.init-value/v1:" + MODULE + "#" + name for name in ("bias", "scale")}
PLAN = "manual/manual-adapters.json"
SOURCE_SHA = "5303aad240bbaece22082df35dda0c55ea923b91111981a3881d74eccc5561b2"
BODY_SIGNATURE_SHA = "614b013df5ea23f9b16614239862d8d51afcba4b7cc0bcfc67a3302a91c4c134"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
GO_FILES = ("a_before.go", "b_values.go", "c_transform.go", "main.go")
HAND = {"manual/bias.rs", "manual/scale.rs", "manual/transform.rs"}
ANALYTIC_BASE = b"1 9 12 23 123 168 1234\n337 47\n"
ANALYTIC_SHIFTED = b"1 9 152 23 1523 1708 15234\n3417 47\n66\n"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def exact_base(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different immutable lifecycle base helper")
    raw = path.read_bytes()
    require(sha(raw) == BASE_SHA, "different actual qualified ordinary lifecycle helper")
    obj = types.ModuleType("initializer_lifecycle_base")
    obj.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), obj.__dict__)
    return obj


def fixture_census(nd, fixture):
    result = nd.census(fixture)
    require({name: row["sha256"] for name, row in result.items()} == FIXTURE,
            "different actual exact authored initializer fixture")
    return result


def raw_source(nd, fixture, shifted):
    out = {name.removeprefix("consumer/"): nd.raw(fixture / name)
           for name in FIXTURE if name.startswith("consumer/")}
    if shifted:
        out["a_before.go"] = nd.raw(fixture / "revisions/a_before-shifted.go.txt")
        out["main.go"] = nd.raw(fixture / "revisions/main-v2.go.txt")
    return out


def original_rows(raw, shifted):
    names = [("first", "a_before.go")]
    if shifted:
        names.append(("extra", "a_before.go"))
    names += [(name, "b_values.go") for name in ("bias", "middle", "scale", "last", "joined")]
    result = []
    for ordinal, (name, file) in enumerate(names):
        data = raw[file]
        token = ("var " + name + " = ").encode()
        require(data.count(token) == 1, "different exact authored initializer declaration")
        lhs = data.index(token) + 4
        rhs = lhs + len(name) + 3
        manual = name in INIT_IDS
        end = data.index(b"}()", rhs) + 3 if manual else data.index(b"\n", rhs)
        row = {"ordinal": ordinal, "name": name, "file": file,
               "role": "manual_initializer" if manual else "generated",
               "var_span": (lhs, lhs + len(name)), "rhs_span": (rhs, end),
               "decl_sha": sha(data[lhs:end]), "rhs_sha": sha(data[rhs:end]),
               "file_sha": sha(data)}
        if manual:
            row["body_sha"] = sha(data[data.index(b"{", rhs):end-2])
        result.append(row)
    return result


def body_contract(raw):
    data = raw["c_transform.go"]
    start, end = data.index(b"func Transform("), data.rindex(b"}") + 1
    body = data.index(b"{", start)
    return {"id": BODY_ID, "package": MODULE, "function": "Transform", "go_file": "c_transform.go",
            "go_sha256": sha(data), "declaration_sha256": sha(data[start:end]),
            "body_sha256": sha(data[body:end]), "signature_sha256": BODY_SIGNATURE_SHA,
            "go_signature": "func(value uint32) uint32", "argument_modes": ["value"]}


def mapped_sources(nd, generated, raw):
    common = nd.object_json(nd.raw(generated / "go2rust-typed-ir.json"))
    manifest = nd.object_json(nd.raw(generated / "go2rust-manifest.json"))
    require(common["schema"] == "go2rust-typed-ir/v1" and common["backend"] == "typed-ir"
            and common["legacy_fallback"] is False and common["packages"] == 1
            and common["files"] == len(GO_FILES) and common["package_initializers"] == 1
            and manifest["schema"] == "go2rust-manifest/v1" and manifest["backend"] == "typed-ir"
            and manifest["not_selected"] == [], "different actual ordinary initializer compilation")
    result = {}
    for row in manifest["files"]:
        name = row["go"]
        require(name in GO_FILES and name not in result and row["package"] == MODULE
                and row["role"] == "production" and row["sha256"] == sha(raw[name])
                and row["rust"] == "src/go/" + name[:-3] + ".rs",
                "different actual original physical Go source counterpart")
        nd.raw(generated / row["rust"])
        result[name] = row["rust"]
    require(set(result) == set(GO_FILES), "missing actual selected source counterparts")
    return common, result


def maintenance(nd, generated, raw, compiler_pin, shifted):
    common, mapped = mapped_sources(nd, generated, raw)
    report = nd.object_json(nd.raw(generated / MAINTENANCE))
    receipt = nd.object_json(nd.raw(generated / "go2rust-manual-adapters.json"))
    wanted_rows = original_rows(raw, shifted)
    wanted_inits = {r["name"]: r for r in wanted_rows if r["role"] == "manual_initializer"}
    selected = [{"Path": name, "SHA256": sha(raw[name])} for name in ("go.mod", *GO_FILES)]
    selected.append({"Path": "go.sum", "SHA256": "absent"})
    selected.sort(key=lambda row: row["Path"])
    source_profile = {"Files": selected, "GoVersion": "go1.26.3",
                      "GoOS": "linux", "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
    report_keys = {"schema", "entry_package", "source_sha256", "compiler_sha256", "manual_manifest_sha256",
                   "candidate_id", "generated_bodies", "manual_bodies", "explicitly_promoted", "declarations",
                   "manual_initializers", "mixed_initializer_owners", "initializers"}
    require(set(report) == report_keys and report["schema"] == "go2rust-manual-maintenance/v2"
            and report["entry_package"] == MODULE
            and report["source_sha256"] == sha(json.dumps(source_profile, separators=(",", ":")).encode())
            and report["compiler_sha256"] == compiler_pin["sha256"]
            and report["manual_manifest_sha256"] == sha(raw[PLAN])
            and report["candidate_id"] == "" and report["explicitly_promoted"] == []
            and not report.get("candidate_status")
            and report["manual_bodies"] == 1 and report["manual_initializers"] == 2
            and report["mixed_initializer_owners"] == 1
            and type(report["generated_bodies"]) is int and report["generated_bodies"] > 0
            and report["generated_bodies"] + 1 == common["functions"],
            "different actual v2 generated/manual declaration and source/ABI transaction")
    receipt_keys = {"schema", "manifest_path", "manifest_sha256", "manual_bodies",
                    "generated_concrete_instances", "generated_closure_bodies", "generated_package_initializers",
                    "generated_operations", "manual_wrapper_operations", "adapters", "initializers",
                    "initializer_owners", "startup", "manual_initializer_actions",
                    "mixed_package_initializer_owners", "fully_generated_package_initializer_owners",
                    "manual_initializer_bridge_operations"}
    require(set(receipt) == receipt_keys and receipt["schema"] == "go2rust-manual-adapters/receipt-v2"
            and receipt["manifest_path"] == PLAN and receipt["manifest_sha256"] == sha(raw[PLAN])
            and receipt["manual_bodies"] == 1 and receipt["manual_initializer_actions"] == 2
            and receipt["manual_initializer_bridge_operations"] == 4
            and receipt["mixed_package_initializer_owners"] == 1
            and receipt["fully_generated_package_initializer_owners"] == 0,
            "different actual separate body and initializer ownership")
    declarations = report["declarations"]
    version_rows = declarations + report["initializers"]
    versions = {r["go_file_version"] for r in version_rows}
    require(len(versions) == 1 and versions <= {"go1.26", "go1.26.0"},
            "different actual original checked Go file language version")
    file_version = next(iter(versions))
    require(all(r["package"] == report["entry_package"] for r in declarations)
            and [r["id"] for r in declarations] == sorted({r["id"] for r in declarations}),
            "different stable actual body declaration roster")
    body = [r for r in declarations if r["id"] == BODY_ID]
    require(len(body) == 1 and len(receipt["adapters"]) == 1, "missing retained manual body")
    body = body[0]
    adapter = receipt["adapters"][0]
    require(set(body) == set(body_contract(raw)) |
                {"ownership", "counterpart", "rust_input", "rust_sha256", "wrapper_path", "snapshot_path", "go_file_version"}
            and all(body[k] == v for k, v in body_contract(raw).items())
            and body["ownership"] == "manual" and body["counterpart"] == mapped["c_transform.go"]
            and adapter["go_signature"] == body["go_signature"]
            and adapter["role"] == "manual" and adapter["readonly_bytes"] is False
            and adapter["argument_modes"] == ["value"],
            "different actual retained manual body stable contract")
    owners = receipt["initializer_owners"]
    require(len(owners) == 1 and owners[0]["package"] == MODULE
            and owners[0]["rust"] == mapped[owners[0]["go_file"]],
            "different actual whole original initializer owner")
    owner = owners[0]
    source_rows = owner["rows"]
    require(len(source_rows) == len(wanted_rows), "different complete actual original InitOrder rows")
    actual = {r["variable"]: r for r in receipt["initializers"]}
    require(set(actual) == set(wanted_inits) and len(receipt["initializers"]) == 2,
            "different actual selected initializers")
    actual_maintenance = report["initializers"]
    require(all(r["package"] == report["entry_package"] for r in actual_maintenance)
            and [r["id"] for r in actual_maintenance] == sorted(INIT_IDS.values()),
            "different sorted stable initializer identities")
    init_report = {r["variable"]: r for r in actual_maintenance}
    for expected, row in zip(wanted_rows, source_rows):
        lhs = row["lhs"]
        require(len(lhs) == 1 and lhs[0]["name"] == expected["name"]
                and row["ordinal"] == expected["ordinal"] and row["go_file"] == expected["file"]
                and row["role"] == expected["role"]
                and (row["span"]["Start"], row["span"]["End"]) == expected["rhs_span"]
                and (lhs[0]["span"]["Start"], lhs[0]["span"]["End"]) == expected["var_span"]
                and lhs[0]["span"]["File"] == row["span"]["File"]
                and type(lhs[0]["symbol"]) is int and lhs[0]["symbol"] > 0,
                "different actual original whole ordered source initializer bytes")
        name = expected["name"]
        if name not in wanted_inits:
            require(row["manual_id"] == 0, "ordinary initializer appropriated by manual owner")
            continue
        r = actual[name]
        m = init_report[name]
        contract = {"id": INIT_IDS[name], "package": MODULE, "variable": name,
                    "go_file": expected["file"], "go_sha256": expected["file_sha"], "go_file_version": file_version,
                    "declaration_sha256": expected["decl_sha"], "rhs_sha256": expected["rhs_sha"],
                    "body_sha256": expected["body_sha"], "signature_sha256": SOURCE_SHA,
                    "go_result": "uint32", "init_ordinal": expected["ordinal"],
                    "ownership": "manual_initializer", "counterpart": mapped[expected["file"]],
                    "init_owner_counterpart": owner["rust"]}
        require(set(m) == set(contract) | {"rust_input", "rust_sha256", "wrapper_path", "snapshot_path", "checked_semantics_sha256"}
                and all(m[k] == v for k, v in contract.items())
                and isinstance(m["checked_semantics_sha256"], str)
                and re.fullmatch(r"[0-9a-f]{64}", m["checked_semantics_sha256"]) is not None
                and r["init_ordinal"] == expected["ordinal"] and r["go_result"] == "uint32"
                and r["span"] == row["span"] and r["variable_span"] == lhs[0]["span"]
                and r["symbol"] == lhs[0]["symbol"] and r["owner_symbol"] == owner["symbol"]
                and r["instance"] == owner["instance"] and row["manual_id"] == r["id"],
                "different actual stable typed initializer contract or original ordered destination")
    # The old immutable physical verifier below independently checks each
    # original source/IR row, exact physical invocation + same Place Store,
    # sampled value carrier, wrapper and explicit startup. Here join those
    # actual emitted artifacts with new ownership and contract reports.
    artifact_map = {}
    for stable, name, m, r in (
        (BODY_ID, "transform", body, adapter),
        *((INIT_IDS[n], n, init_report[n], actual[n]) for n in ("bias", "scale"))):
        hand = "manual/" + name + ".rs"
        wrap, snap = r["wrapper_path"], r["source_path"]
        require(m["rust_input"] == hand and m["rust_sha256"] == sha(raw[hand])
                and m["wrapper_path"] == wrap and m["snapshot_path"] == snap
                and r["input_rust_file"] == name + ".rs" and r["rust_sha256"] == sha(raw[hand])
                and nd.raw(generated / nd.rel(snap)) == raw[hand]
                and sha(nd.raw(generated / nd.rel(wrap))) == r["wrapper_sha256"]
                and wrap != snap and wrap not in artifact_map and snap not in artifact_map,
                "different stable owner/manual snapshot/bridge source")
        artifact_map[wrap] = ("manual_wrapper", stable, hand)
        artifact_map[snap] = ("manual_snapshot", stable, hand)
    return {"report": report, "receipt": receipt, "counterparts": mapped, "artifacts": artifact_map,
            "body": body, "initializers": init_report, "owner": owner, "common": common,
            "required": sorted({"src/main.rs", *mapped.values(), *artifact_map})}


def verify_ownership(nd, generated, raw, item):
    selected = nd.census(generated)
    doc = nd.object_json(nd.raw(generated / OWNERSHIP))
    require(doc["schema"] == "go2rust-generated-ownership/v1", "different actual ownership schema")
    rows = doc["files"]
    paths = [r["path"] for r in rows]
    require(paths == sorted(set(paths)) and set(paths) == set(selected) - {OWNERSHIP},
            "different complete generated physical ownership census")
    counterparts = {r: g for g, r in item["counterparts"].items()}
    expected_assets = item["artifacts"]
    seen = set()
    base_fields = {"path", "role", "owner", "bytes", "sha256"}
    for row in rows:
        name = str(nd.rel(row["path"]))
        content = nd.raw(generated / name)
        require(type(row["bytes"]) is int and row["bytes"] == len(content)
                and row["sha256"] == sha(content), "different actual owned file bytes")
        if name in counterparts:
            go = counterparts[name]
            require(set(row) == base_fields | {"input", "input_role", "input_sha256"}
                    and row["role"] == "go_counterpart" and row["owner"] == MODULE
                    and row["input"] == go and row["input_role"] == "production"
                    and row["input_sha256"] == sha(raw[go]),
                    "different actual original counterpart ownership")
        elif name in expected_assets:
            role, stable, hand = expected_assets[name]
            require(set(row) == base_fields | {"input", "input_sha256"}
                    and row["role"] == role and row["owner"] == stable and row["input"] == hand
                    and row["input_sha256"] == sha(raw[hand])
                    and (role != "manual_snapshot" or content == raw[hand]),
                    "different actual stable initializer/body manual artifact ownership")
            seen.add(name)
        else:
            require(set(row) == base_fields and row["role"] == "generated" and row["owner"] == "compiler",
                    "unexpected actual manual or noncompiler file ownership")
    require(seen == set(expected_assets), "missing actual explicit manual ownership assets")
    return doc


def report_human(nd, round_dir, item, ownership, previous):
    value = item["report"]
    expected = [f'manual-maintenance: {value["generated_bodies"]} generated body owners, '
                f'{value["manual_bodies"]} manually owned bodies, {value["manual_initializers"]} '
                f'manually owned initializer values ({value["mixed_initializer_owners"]} mixed initializer owners)']
    expected += [f'  {r["ownership"]} {r["id"]}' for r in value["declarations"]]
    expected += [f'  manual_initializer {r["id"]} (InitOrder {r["init_ordinal"]})'
                 for r in value["initializers"]]
    diff = {}
    if previous is not None:
        before = {r["path"]: r for r in previous["files"]}
        after = {r["path"]: r for r in ownership["files"]}
        for name in sorted(set(before) | set(after)):
            diff[name] = ("added" if name not in before else "removed" if name not in after else
                          "unchanged" if before[name] == after[name] else "changed")
        counts = {status: list(diff.values()).count(status)
                  for status in ("unchanged", "changed", "added", "removed")}
        expected += [f"  {status} {name}" for name, status in diff.items() if status != "unchanged"]
        expected.append(f'fresh regeneration: {counts["unchanged"]} unchanged, {counts["changed"]} changed, '
                        f'{counts["added"]} added, {counts["removed"]} removed in new output; previous output retained')
    lines = nd.raw(round_dir / "translate.stdout").decode("utf-8").splitlines()
    require(sum(lines[i:i+len(expected)] == expected for i in range(len(lines))) == 1,
            "different actual human body/initializer/physical changed-path report")
    nd.emit_json(round_dir / "INDEPENDENT-PHYSICAL-DIFF.json", diff)


def check_physical_after_differential(nd, v2, manual, author, proof, name, round_dir, item, selected, outputs):
    # RESULT.json here is actual independently observed ordinary differential
    # evidence, not a placeholder pretending older author qualification.
    # Reuse ONLY pure physical v2 methods, not that old driver's native or
    # Cargo orchestration; the shared current lifecycle author ran them.
    generated = round_dir / "generated"
    result = nd.object_json(nd.raw(round_dir / "RESULT.json"))
    require(result["status"] == "ACTUAL_DIFFERENTIAL_PASS_AWAITING_PHYSICAL_JOIN",
            "missing actual ordinary Go/Rust differential prerequisite")
    actual_sizes = {p: (generated / nd.rel(p)).stat().st_size for p in selected}
    body_specs, init_specs = v2.manifest_rows(nd.object_json(nd.raw(round_dir / "source" / PLAN)))
    old = v2.Proof(round_dir, PLAN, FIXTURE["consumer/" + PLAN],
                   vars(manual), vars(author), selected, actual_sizes, {})
    old.root = old.selected_file(generated, "src/main.rs", ".rs")
    old.linked.add(old.root)
    old.check_source_counterparts()
    bodies, ops = old.bodies(body_specs)
    init, owners = old.initializer_rows(init_specs)
    startup = old.startup(owners)
    old.generated_occurrences(init, owners)
    accounting = old.accounting(bodies, ops, init, owners)
    require(set(owners) == {MODULE} and owners[MODULE]["receipt"] == item["owner"]
            and {r["variable"] for r in init} == set(INIT_IDS)
            and len(bodies) == 1 and bodies[0]["function"] == "Transform"
            and [r["kind"] for r in item["receipt"]["startup"]] ==
                ["package_initializer", "explicit_init", "entry"],
            "different actual original body/initializer/startup physical proof")
    # Preserve the prior v2 independent complete hand asset namespace
    # check and link all its verified physical source prerequisites in the
    # actual already built current lifecycle binaries.
    assets = {generated / p for p in selected
              if Path(p).parent == Path("src") and Path(p).name.startswith(("manual_adapter_", "manual_initializer_"))}
    require(assets == old.assets, "unaccounted actual manual body or initializer asset")
    for mode in ("debug", "release"):
        target = proof / ("target-" + name) / mode
        dep = target / "go2rust-output.d"
        binary = target / "go2rust-output"
        label = name + "-" + mode
        actual, retained = manual.exact_prerequisites(nd.raw(dep), dep, binary, generated, selected,
                                            author.bound_dependency_sources, author.cargo_dependency_words)
        require(old.linked <= actual and len(actual) == outputs[mode]["prerequisites"]
                and retained == nd.object_json(nd.raw(proof / (label + "-actual-source-prerequisites.json"))),
                "different actual independent v2 physical Cargo links")
    nd.emit_json(round_dir / "INDEPENDENT-INITIALIZER-PHYSICAL-PROOF.json",
                 {"schema": "go2rust-initializer-maintenance-physical-join/v1",
                  "body": bodies, "initializers": init, "initializer_owner": item["owner"],
                  "startup": startup, "accounting": accounting,
                  "required_linked_paths": sorted(p.relative_to(generated).as_posix() for p in old.linked)})


def main():
    global _PROOF, _PHASE
    arg = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "compiler", "out"):
        arg.add_argument("--" + name, type=Path, required=True)
    a = arg.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "different actual pinned host")
    repo = a.repository
    require(repo.is_absolute() and repo.resolve(strict=True) == repo and repo.is_dir(),
            "different actual repo")
    base = exact_base(repo / "scripts/verify/qualify-typed-ir-manual-regeneration.py")
    nd = base.load_helper(repo / "scripts/verify/capture-treedb-page-native-baseline.py",
                          base.NATIVE_HELPER_SHA, "initializer_nd")
    author = base.load_helper(repo / "scripts/verify/verify-typed-ir.py", base.AUTHOR_SHA, "initializer_author")
    manual = base.load_helper(repo / "scripts/verify/verify-typed-ir-manual.py",
                              base.MANUAL_HELPER_SHA, "initializer_manual")
    v2 = base.load_helper(repo / "scripts/verify/verify-typed-ir-manual-initializer.py",
                          V2_PHYSICAL_SHA, "initializer_existing_physical_v2")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_initializer_maintenance_fixture")
    fixture_pin = fixture_census(nd, fixture)
    proof = a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents,
            "different actual exclusive proof root")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    for name in ("home", "tmp", "gopath", "modcache", "gocache", "native-run-cwd"):
        (proof / name).mkdir()
    go = Path(shutil.which("go") or "").resolve(strict=True)
    goroot = nd.directory(go.parent.parent)
    go_pin = nd.record(go)
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(proof / "home"),
           "TMPDIR": str(proof / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(proof / "gopath"), "GOMODCACHE": str(proof / "modcache"),
           "GOCACHE": str(proof / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    require(nd.command(proof, "go-version", [go, "version"], proof, env)[0] ==
            b"go version go1.26.3 linux/amd64\n", "different actual pinned Go toolchain")
    profile = nd.effective(proof, "go-env-before", go, proof, env)
    rounds = {}

    def check_prior():
        require(fixture_census(nd, fixture) == fixture_pin and nd.record(compiler) == compiler_pin
                and nd.record(go) == go_pin, "changed actual immutable original or compiler")
        for info in rounds.values():
            require(nd.census(info["dir"] / "source") == base.source_map(info["raw"])
                    and nd.census(info["dir"] / "generated") == info["full"],
                    "changed actual prior original/user source or managed generation")

    def generate(name, shifted, previous=None, do_native=True):
        check_prior()
        round_dir = proof / ("round-" + name)
        round_dir.mkdir()
        source = round_dir / "source"
        generated = round_dir / "generated"
        shutil.copytree(fixture / "consumer", source)
        raw = raw_source(nd, fixture, shifted)
        base.author_work(nd, source, raw)
        snapshot = base.source_map(raw)
        nd.emit_json(round_dir / "SOURCE-SNAPSHOT.json", snapshot)
        native = None
        if do_native:
            exe = round_dir / "native"
            nd.command(round_dir, "native-build", [go, "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                                                   "-o", exe, "."], source, env, timeout=600)
            native = nd.command(round_dir, "native-run", [exe], proof / "native-run-cwd",
                                env, timeout=30, silent=False)
            require(native == (b"", ANALYTIC_SHIFTED if shifted else ANALYTIC_BASE),
                    "different actual authored native startup/order output")
        require(nd.census(source) == snapshot, "changed actual original inputs during native stage")
        argv = [compiler, "translate", "--backend", "typed-ir", "--source", source, "--package", ".",
                "--tests", "omit", "--postprocess", "none", "--manual-adapters", source / PLAN,
                "--manual-maintain", "--out", generated]
        if previous is not None:
            argv.extend(("--manual-previous", rounds[previous]["dir"] / "generated"))
        nd.command(round_dir, "translate", argv, source, env, timeout=600)
        item = maintenance(nd, generated, raw, compiler_pin, shifted)
        ownership = verify_ownership(nd, generated, raw, item)
        report_human(nd, round_dir, item, ownership,
                     None if previous is None else rounds[previous]["ownership"])
        full = nd.census(generated)
        require(nd.census(source) == snapshot, "changed actual original/user inputs during regeneration")
        nd.emit_json(round_dir / "GENERATED-SNAPSHOT.json", full)
        rounds[name] = {"dir": round_dir, "raw": raw, "item": item, "full": full,
                        "selected": manual.generated_snapshot(generated), "ownership": ownership,
                        "native": native}
        check_prior()

    _PHASE = "initializers_report_and_repeat"
    generate("baseline", False)
    generate("repeat", False, previous="baseline", do_native=False)
    require(rounds["baseline"]["full"] == rounds["repeat"]["full"],
            "same-input fresh generated project changed physical bytes")

    _PHASE = "actual_new_source_order_and_retained_manual_ownership"
    generate("shifted", True, previous="repeat")
    old, new = rounds["baseline"]["item"], rounds["shifted"]["item"]
    stable_fields = ("id", "package", "variable", "go_file", "go_sha256", "go_file_version", "declaration_sha256",
                     "rhs_sha256", "body_sha256", "signature_sha256", "go_result", "checked_semantics_sha256",
                     "rust_input", "rust_sha256", "ownership")
    for name, ordinal in (("bias", 1), ("scale", 3)):
        a, b = old["initializers"][name], new["initializers"][name]
        require(all(a[key] == b[key] for key in stable_fields)
                and a["init_ordinal"] == ordinal and b["init_ordinal"] == ordinal + 1,
                "same actual checked initializer identity/ABI/body lost during new ordered generation")
    require(all(old["body"][key] == new["body"][key] for key in body_contract(rounds["baseline"]["raw"]))
            and old["body"]["rust_sha256"] == new["body"]["rust_sha256"]
            and old["body"]["go_file_version"] == new["body"]["go_file_version"],
            "different retained manual body after initializer order revision")
    require(nd.effective(proof, "go-env-after", go, proof, env) == profile
            and all(sha(nd.raw(info["dir"] / "source" / name)) == FIXTURE["consumer/" + name]
                    for info in rounds.values() for name in {*HAND, PLAN}),
            "actual launch or original user-owned hand/manifest bytes changed")

    _PHASE = "actual_go_free_rust_debug_release"
    # Detach the actual selected input of every round, including repeat,
    # during all Rust builds/runs. The original repo fixture is unchanged,
    # not available at any of the actual translation paths.
    for info in rounds.values():
        path = info["dir"] / "source"
        path.rename(info["dir"] / "detached-source")
        require(not os.path.lexists(path), "actual selected Go source remains visible at translation path")
    for name in ("modcache", "gocache"):
        (proof / name).rename(proof / ("detached-" + name))
        require(not os.path.lexists(proof / name), "actual Go cache remains at translation path")
    tools = base.tool_environment(nd, proof)
    results = {}
    for name in ("baseline", "shifted"):
        info = rounds[name]
        result = base.qualify_rust(nd, author, manual, proof, name, info["dir"] / "generated",
                                   info["selected"], info["item"], info["native"], tools)
        results[name] = result
        nd.emit_json(info["dir"] / "RESULT.json", {
            "schema": "go2rust-initializer-maintenance-ordinary-differential/v1",
            "status": "ACTUAL_DIFFERENTIAL_PASS_AWAITING_PHYSICAL_JOIN",
            "native_stdout_sha256": sha(info["native"][0]), "native_stderr_sha256": sha(info["native"][1]),
            "actual_rust": result})
    # Restore the same exact selected bytes for pure independent physical
    # source/row validation. No Rust program is rebuilt or rerun afterward.
    for info in rounds.values():
        hidden = info["dir"] / "detached-source"
        require(nd.census(hidden) == base.source_map(info["raw"]), "actual user source changed during Rust proof")
        hidden.rename(info["dir"] / "source")
    check_prior()

    _PHASE = "independent_original_v2_physical_initializer_join"
    for name in ("baseline", "shifted"):
        info = rounds[name]
        check_physical_after_differential(nd, v2, manual, author, proof, name, info["dir"],
                                          info["item"], info["selected"], results[name])
    check_prior()
    nd.emit_json(proof / "RESULT.json", {
        "schema": "go2rust-manual-initializer-maintenance-report-regeneration-positive/v1",
        "status": "PASS", "same_input_generated_source_byte_identical": True,
        "actual_manual_initializer_identities": INIT_IDS, "retained_manual_body": BODY_ID,
        "original_order_revision": {"bias": [1, 2], "scale": [3, 4]},
        "source_rows_verified": {"baseline": 6, "shifted": 7}, "actual_native_oracles": 2,
        "actual_go_free_rust": results, "all_original_source_and_manual_inputs_unchanged": True,
        "selected_source_detached_during_rust": True, "go_on_rust_path": False,
        "initializer_candidate": False, "initializer_promotion": False, "compiler": compiler_pin})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, KeyError, TypeError, subprocess.TimeoutExpired) as exc:
        stop = {"schema": "go2rust-manual-initializer-maintenance/stop-v1",
                "phase": _PHASE, "reason": str(exc)}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as f:
                json.dump(stop, f, sort_keys=True, indent=2)
                f.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
