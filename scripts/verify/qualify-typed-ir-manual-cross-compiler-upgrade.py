#!/usr/bin/env python3
"""Actual compiler upgrade regression for previously active function override.

Use the authenticated earlier successful v1 lifecycle's ACTIVE generated
project, original user-owned Go/hand Rust source and native reference. A
different actual compiled translator regenerates a fresh output, using the
old ownership/report as read-only input. No old compiler/native rerun, no
candidate/adoption or automatic hand-source deletion.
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

BASE_SHA = "c7b2cac4c90036f6fa4ea9e747549f2cec683d10e52f57ed27acffa7715dca21"
OLD_ARTIFACT_BYTES = 28895690
OLD_ARTIFACT_SHA = "88704a2090eca7bfa1f9a3ed88572854d111b469ff6880ba31bce0a0c7888df5"
OLD_COMPILER_SHA = "5f4844ecebcbf32a2271ea37e43d1cd56166fbce6932729c7c0e13e97479e12f"
OLD_NATIVE_STDERR = "f1585be4ccf442b3a657c16d495eb9fef3c772fac1eddd266213a4adb8f0aa99"
PREFIX = "typed-ir-manual-maintenance-proof/"
SOURCE_PREFIX = PREFIX + "frozen-inputs-after-translation/consumer/"
PREVIOUS_PREFIX = PREFIX + "generated-updated/"
PINS = {
    "manual-maintenance-compiler": (37228796, "5f4844ecebcbf32a2271ea37e43d1cd56166fbce6932729c7c0e13e97479e12f"),
    "typed-ir-manual-maintenance-proof/RESULT.json": (5659, "6aedefed99511124eba2df21d183cc0f0303a9b24ddc8dd8ce0b4a355857ecd2"),
    "typed-ir-manual-maintenance-proof/frozen-inputs-after-translation/consumer/go.mod": (46, "63a599d54f9b67af7f6e1fc6fe2d4d0fb3f531517cc852bcad22cfbbfdfb6f5a"),
    "typed-ir-manual-maintenance-proof/frozen-inputs-after-translation/consumer/main.go": (389, "a410e516bc47f6206e8f212cc4ef7d61845d60df0f4e9ffefc330a37fe34eaca"),
    "typed-ir-manual-maintenance-proof/frozen-inputs-after-translation/consumer/manual/fold_sample.rs": (354, "c58e12f4daa0e4b47bf7bf6ae2fc7eca4b38a4d20e95923f760ac06f4f02591b"),
    "typed-ir-manual-maintenance-proof/frozen-inputs-after-translation/consumer/manual/manual-adapters.json": (457, "e07efc6dbc94ebcba4b1afb2c2200cf23c0c067a15771de149b1a03914ab601f"),
    "typed-ir-manual-maintenance-proof/frozen-inputs-after-translation/consumer/score.go": (226, "66a6e8e46b0164c319d973f2638f7d51658b0085accce958510e24074205ee6d"),
    "typed-ir-manual-maintenance-proof/generated-updated/Cargo.lock": (91, "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"),
    "typed-ir-manual-maintenance-proof/generated-updated/Cargo.toml": (85, "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"),
    "typed-ir-manual-maintenance-proof/generated-updated/LICENSE-Go": (1453, "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "typed-ir-manual-maintenance-proof/generated-updated/PATENTS-Go": (1303, "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
    "typed-ir-manual-maintenance-proof/generated-updated/go2rust-generated-ownership.json": (5953, "84bbd745bf63785b441ad440d857b1244616f3b10244cc907c5e937eb834f355"),
    "typed-ir-manual-maintenance-proof/generated-updated/go2rust-manifest.json": (558, "88ea7974e2bc0922d04c650a2befd6af9c322b19e5d9898f0ae6c38a8e7062b2"),
    "typed-ir-manual-maintenance-proof/generated-updated/go2rust-manual-adapters.json": (1473, "b951aa84340f6100f77cec87b6e9d2da8aa7123f5fac63b295dfa1456a2f7de0"),
    "typed-ir-manual-maintenance-proof/generated-updated/go2rust-manual-maintenance.json": (2279, "e2782e1577c52f7dc277c1114434b2458c95caf0e14e36e8383163aac867e5ab"),
    "typed-ir-manual-maintenance-proof/generated-updated/go2rust-typed-ir.json": (309, "eeb87625b3d5e084ab54c23cc58bc8cf0bb0ddb31d5903214ab65ff0eb346708"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go/main.rs": (6244, "c35cccfb1fe4dbcdf4fa45861509d1a58db83a50c2b53a66acf0f77f45d90834"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go/score.rs": (575, "2f0152f7cad9704935cce34ee55749a1c11cc1161a8a687ade4bdbb483b42e54"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_callable.rs": (4108, "a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_exit.rs": (4859, "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_fmt_scalar.rs": (77656, "bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_interface.rs": (21738, "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_interface_std.rs": (10778, "64a8315fe4d6850f184882cf0598347e5d034f26306fa3e5b9a2de8d16922b76"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_manual_readonly.rs": (1205, "f9945ba29ed87976f5c772871eefbb68bd3b916cb2cb12f998baf58bf7381204"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_map.rs": (6971, "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_memory.rs": (23139, "99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_memory_types.rs": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/go_string_range.rs": (2044, "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/ir_pkg_1_g_main.rs": (231, "ec8ccb16433feb86ea41266bfb86374e25b189e310af3bf68c9ae896b419d8b0"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/main.rs": (467, "3f492dd54befe6e92195f7b83fbd37e031d3ffdf6c44334eaa463e89926497b7"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/manual_adapter_1.rs": (457, "12384a516fdbc9e1de131586ecfbeb593a4d86f12ac3fad4a7df9b21995307d9"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/manual_adapter_1_source.rs": (354, "c58e12f4daa0e4b47bf7bf6ae2fc7eca4b38a4d20e95923f760ac06f4f02591b"),
    "typed-ir-manual-maintenance-proof/generated-updated/src/typed_ir_runtime.rs": (279, "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
    "typed-ir-manual-maintenance-proof/native-updated": (1821876, "defc91e41477ed68d7407fcb43ff182c60b4baf2118a97e6d08ea484fd117307"),
    "typed-ir-manual-maintenance-proof/native-updated-run.request.json": (1223, "06f0474132597e3aa41347c53d815b6dc9221e0d3b61126c324e1fa1af8b3ec5"),
    "typed-ir-manual-maintenance-proof/native-updated-run.status.json": (190, "be74a34071c6ef13c12375fbb32d6950a60b22f0d789baf574fe91364ec585b0"),
    "typed-ir-manual-maintenance-proof/native-updated-run.stderr": (23, "f1585be4ccf442b3a657c16d495eb9fef3c772fac1eddd266213a4adb8f0aa99"),
    "typed-ir-manual-maintenance-proof/native-updated-run.stdout": (0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
}
_PHASE, _PROOF = "prerequisite", None


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def restore_active(nd, archive, proof, base):
    prior, source = proof / "previous-active", proof / "consumer"
    prior.mkdir()
    source.mkdir()
    raw_zip = nd.raw(archive, OLD_ARTIFACT_BYTES, OLD_ARTIFACT_SHA)
    with zipfile.ZipFile(io.BytesIO(raw_zip)) as z:
        members = {}
        for item in z.infolist():
            nd.rel(item.filename)
            req(item.filename not in members and not item.is_dir() and
                stat.S_IFMT(item.external_attr >> 16) in (0, stat.S_IFREG)
                and 0 <= item.file_size <= nd.LIMIT, "different actual prior lifecycle artifact roster")
            members[item.filename] = item
        req(len(members) == 317
            and {name for name in members if name.startswith(PREVIOUS_PREFIX)}
                == {name for name in PINS if name.startswith(PREVIOUS_PREFIX)}
            and {name for name in members if name.startswith(SOURCE_PREFIX)}
                == {name for name in PINS if name.startswith(SOURCE_PREFIX)},
            "different complete actual previous active output or user source")
        data = {}
        for name, (size,digest) in PINS.items():
            item = members.get(name)
            req(item is not None and item.file_size == size, "missing actual previous lifecycle member")
            raw = z.read(item)
            req(len(raw) == size and nd.sha(raw) == digest, "different actual previous lifecycle bytes " + name)
            if name.startswith(PREVIOUS_PREFIX):
                nd.emit(prior / nd.rel(name[len(PREVIOUS_PREFIX):]), raw)
            elif name.startswith(SOURCE_PREFIX):
                nd.emit(source / nd.rel(name[len(SOURCE_PREFIX):]), raw)
            else:
                data[name] = raw
    req(nd.raw(archive, OLD_ARTIFACT_BYTES, OLD_ARTIFACT_SHA) == raw_zip,
        "actual earlier lifecycle input artifact changed")
    result = nd.object_json(data[PREFIX + "RESULT.json"])
    status = nd.object_json(data[PREFIX + "native-updated-run.status.json"])
    expected = (data[PREFIX + "native-updated-run.stdout"], data[PREFIX + "native-updated-run.stderr"])
    req(result["schema"] == "go2rust-manual-regeneration-lifecycle-positive/v1" and result["status"] == "PASS"
        and result["actual_raw_go_and_rust_outputs_equal"] is True
        and result["compiler"]["sha256"] == OLD_COMPILER_SHA
        and nd.sha(data["manual-maintenance-compiler"]) == OLD_COMPILER_SHA
        and result["rounds"]["updated"]["debug"]["stderr_sha256"]
            == result["rounds"]["updated"]["release"]["stderr_sha256"] == OLD_NATIVE_STDERR
        and status == {"exit": 0, "stdout_sha256": nd.sha(expected[0]), "stderr_sha256": nd.sha(expected[1])}
        and expected == (b"", base.ANALYTIC_UPDATE),
        "different actual earlier active native/typed lifecycle success")
    nd.emit(proof / "previous-RESULT.json", data[PREFIX + "RESULT.json"])
    for name in ("native-updated-run.status.json", "native-updated-run.stdout", "native-updated-run.stderr"):
        nd.emit(proof / ("prior-" + name), data[PREFIX + name])
    return prior, source, result, expected


def main():
    global _PROOF, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("repository", "compiler", "prior-artifact", "out"):
        p.add_argument("--" + name, required=True, type=Path)
    a = p.parse_args()
    req(sys.platform == "linux" and os.uname().machine == "x86_64", "different pinned upgrade host")
    base_path = a.repository / "scripts/verify/qualify-typed-ir-manual-regeneration.py"
    import hashlib
    raw_base = base_path.read_bytes()
    req(base_path.is_absolute() and base_path.resolve(strict=True) == base_path
        and hashlib.sha256(raw_base).hexdigest() == BASE_SHA, "different exact prior v1 qualification helper")
    base = types.ModuleType("upgrade_v1_helpers")
    base.__file__ = str(base_path)
    exec(compile(raw_base, str(base_path), "exec"), base.__dict__)
    repo = a.repository
    nd = base.load_helper(repo / "scripts/verify/capture-treedb-page-native-baseline.py",
                          base.NATIVE_HELPER_SHA, "upgrade_native_helpers")
    author = base.load_helper(repo / "scripts/verify/verify-typed-ir.py", base.AUTHOR_SHA, "upgrade_author")
    manual = base.load_helper(repo / "scripts/verify/verify-typed-ir-manual.py",
                              base.MANUAL_HELPER_SHA, "upgrade_manual")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    req(compiler_pin["sha256"] != OLD_COMPILER_SHA, "upgrade requires an actually different compiled tool")
    proof = a.out
    req(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
        and not os.path.lexists(proof) and repo not in proof.parents, "different exclusive upgrade proof")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    _PHASE = "restore_actual_previous_active_and_hand_inputs"
    prior, source, old_result, expected = restore_active(nd, a.prior_artifact, proof, base)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_regeneration_lifecycle_fixture")
    fixture_pin = base.physical_fixture(nd, fixture)
    raw = {name: nd.raw(source / nd.rel(name)) for name in nd.census(source)}
    req(raw == base.expected_work(nd, fixture, update=True)
        and nd.census(source) == base.source_map(raw), "different actual original archived user source")
    manifest_pin = nd.sha(raw[base.PLAN])
    req(manifest_pin == old_result["original_explicit_manifest_sha256"]
        and nd.sha(raw[base.HAND]) == old_result["manual_source_sha256"], "different actual old user hand input")
    old = base.checked_program(nd, prior, raw, "manual", "", manifest_pin, old_result["compiler"], False)
    old_full = nd.census(prior)
    old_selected = manual.generated_snapshot(prior)
    previous_ownership = base.output_ownership(nd, prior, old_full, old)
    req(old["declaration"]["go_file_version"] == "go1.26.0"
        and old["maintenance"]["compiler_sha256"] == OLD_COMPILER_SHA, "different actual old active typed report")
    nd.readonly(prior)
    nd.readonly(source)
    for name in ("home", "tmp", "gopath", "modcache", "gocache"):
        (proof / name).mkdir()
    go = Path(shutil.which("go") or "").resolve(strict=True)
    goroot = nd.directory(go.parent.parent)
    go_pin = nd.record(go)
    env = {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(proof / "home"),
           "TMPDIR": str(proof / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(proof / "gopath"),
           "GOMODCACHE": str(proof / "modcache"), "GOCACHE": str(proof / "gocache"),
           "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
           "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""}
    req(nd.command(proof, "go-version", [go, "version"], source, env)[0] ==
        b"go version go1.26.3 linux/amd64\n", "different actual pinned Go toolchain")
    profile = nd.effective(proof, "go-env-before", go, source, env)
    _PHASE = "actual_cross_compiler_fresh_manual_regeneration"
    generated = proof / "generated-upgrade"
    nd.command(proof, "upgrade-translate", [compiler, "translate", "--backend", "typed-ir", "--source", source,
        "--package", ".", "--tests", "omit", "--postprocess", "none", "--manual-maintain", "--out", generated,
        "--manual-adapters", source / base.PLAN, "--manual-previous", prior], source, env, timeout=600)
    new = base.checked_program(nd, generated, raw, "manual", "", manifest_pin, compiler_pin, False)
    req(base.same_contract(old, new)
        and old["maintenance"]["source_sha256"] == new["maintenance"]["source_sha256"]
        and old["maintenance"]["entry_package"] == new["maintenance"]["entry_package"]
        and new["maintenance"]["compiler_sha256"] == compiler_pin["sha256"] != OLD_COMPILER_SHA
        and old["declaration"]["rust_input"] == new["declaration"]["rust_input"]
        and old["declaration"]["rust_sha256"] == new["declaration"]["rust_sha256"],
        "different stable actual hand function contract after compiler upgrade")
    full, selected = nd.census(generated), manual.generated_snapshot(generated)
    ownership = base.output_ownership(nd, generated, full, new)
    base.human_report(nd, proof, "upgrade", new, ownership, previous_ownership)
    req(nd.census(prior) == old_full and manual.generated_snapshot(prior) == old_selected
        and nd.census(source) == base.source_map(raw) and nd.record(compiler) == compiler_pin
        and nd.record(go) == go_pin and base.physical_fixture(nd, fixture) == fixture_pin
        and nd.effective(proof, "go-env-after", go, source, env) == profile,
        "actual previous generated bytes or original hand source changed")
    nd.emit_json(proof / "upgrade-generated-snapshot.json", selected)
    _PHASE = "actual_go_free_rust_upgrade_debug_release"
    for name in ("consumer", "modcache", "gocache"):
        path = proof / name
        path.rename(proof / ("detached-" + name))
        req(not os.path.lexists(path), "actual original source/cache path visible during Rust")
    tools = base.tool_environment(nd, proof)
    rust = base.qualify_rust(nd, author, manual, proof, "upgrade", generated, selected, new, expected, tools)
    req(nd.census(prior) == old_full and manual.generated_snapshot(prior) == old_selected
        and nd.census(proof / "detached-consumer") == base.source_map(raw)
        and nd.census(generated) == full and nd.record(compiler) == compiler_pin
        and all(not os.path.lexists(proof / name) for name in ("consumer","modcache","gocache")),
        "actual prior generation, original hand source or upgraded generated bytes changed")
    nd.emit_json(proof / "RESULT.json", {"schema": "go2rust-manual-cross-compiler-regeneration-positive/v1",
        "status": "PASS", "prior_artifact": nd.record(a.prior_artifact),
        "prior_compiler_sha256": OLD_COMPILER_SHA, "current_compiler": compiler_pin,
        "declaration_id": base.IDENTITY, "actual_hand_source_sha256": nd.sha(raw[base.HAND]),
        "actual_same_checked_source_and_contract": True, "prior_active_generation_unchanged": True,
        "original_user_inputs_unchanged": True, "actual_prior_native_oracle_reexecution": False,
        "actual_prior_compiler_execution": False, "new_go_free_rust": rust,
        "candidate": False, "promotion": False})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, KeyError, TypeError, subprocess.TimeoutExpired, zipfile.BadZipFile) as exc:
        stop = {"schema": "go2rust-manual-cross-compiler-regeneration/stop-v1", "phase": _PHASE,
                "reason": str(exc), "prior_native_or_compiler_reexecution": False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as file:
                json.dump(stop, file, sort_keys=True, indent=2)
                file.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
