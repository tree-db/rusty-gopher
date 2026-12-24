#!/usr/bin/env python3
"""Independent ordinary manual source lifecycle qualification.

Use the actual current compiler, original authored Go source and existing
physical generated/Go-free Cargo proof helpers. No compiler source-routing
by fixture names, no external Go/Rust dependencies, no synthetic promotion.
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

NATIVE_HELPER_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
MANUAL_HELPER_SHA = "5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf"
FIXTURE = {
    "consumer/go.mod": "63a599d54f9b67af7f6e1fc6fe2d4d0fb3f531517cc852bcad22cfbbfdfb6f5a",
    "consumer/score.go": "66a6e8e46b0164c319d973f2638f7d51658b0085accce958510e24074205ee6d",
    "consumer/main.go": "5dd98d600548595bae7da91b57abb51fc4b46e91604f5847e3b3218ebd87b066",
    "consumer/manual/fold_sample.rs": "c58e12f4daa0e4b47bf7bf6ae2fc7eca4b38a4d20e95923f760ac06f4f02591b",
    "revisions/main-v2.go.txt": "a410e516bc47f6206e8f212cc4ef7d61845d60df0f4e9ffefc330a37fe34eaca",
    "revisions/stale-body.go.txt": "f3333ece2922a8d91f3348026115c7019bfcb8cdfcc90ef821ad90eb5140503e",
    "revisions/stale-signature.go.txt": "8d1d24a6622eb58096bb89c7d508164aefad00323c41f5e27e48f481975bff80",
    "revisions/stale-signature-main.go.txt": "2026ee608217e375aec828194cadfcceccaaf797ae726488646780ec1b4d3a24",
    "consumer/manual/manual-adapters.json": "e07efc6dbc94ebcba4b1afb2c2200cf23c0c067a15771de149b1a03914ab601f",
}
MODULE = "example.invalid/manualregen"
FUNCTION = "FoldSample"
IDENTITY = "go.func/v1:example.invalid/manualregen#FoldSample"
SIGNATURE = "func(data []byte) uint32"
HAND = "manual/fold_sample.rs"
PLAN = "manual/manual-adapters.json"
MAINTENANCE = "go2rust-manual-maintenance.json"
OWNERSHIP = "go2rust-generated-ownership.json"
ANALYTIC_BASE = b"4 77\n4 95\n13 31\n0 0\n"
ANALYTIC_UPDATE = ANALYTIC_BASE + b"66\n"
_PROOF = None
_PHASE = "prerequisite"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def digest(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def load_helper(path, pin, name):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different immutable qualification helper")
    raw = path.read_bytes()
    require(sha(raw) == pin, "different exact helper bytes: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), obj.__dict__)
    return obj


def physical_fixture(nd, fixture):
    observed = nd.census(fixture)
    require({name: row["sha256"] for name, row in observed.items()} == FIXTURE,
            "different exact authored regeneration fixture census")
    return observed


def expected_work(nd, fixture, update=False, body=None, plan=None, signature=False):
    raw = {name.removeprefix("consumer/"): nd.raw(fixture / name)
           for name in FIXTURE if name.startswith("consumer/")}
    if update:
        raw["main.go"] = nd.raw(fixture / "revisions/main-v2.go.txt")
    if body is not None:
        raw["score.go"] = nd.raw(fixture / body)
    if signature:
        raw["main.go"] = nd.raw(fixture / "revisions/stale-signature-main.go.txt")
    if plan is not None:
        raw[PLAN] = plan
    return raw


def source_map(raw):
    return {name: {"bytes": len(body), "sha256": sha(body)} for name, body in raw.items()}


def author_work(nd, source, raw):
    # This is the explicit test-author source edit, never a compiler action.
    # All files reside in a private disposable consumer copy, not the
    # immutable canonical authored fixture or a generated crate.
    current = nd.census(source)
    require(set(current) == set(raw), "different private working source census")
    for name, body in raw.items():
        path = source / nd.rel(name)
        if nd.raw(path) != body:
            path.write_bytes(body)
            require(nd.raw(path) == body, "different explicit authored source revision")
    require(nd.census(source) == source_map(raw), "different explicit working source revision")


def checked_program(nd, out, raw, wanted_role, candidate, manifest_pin, compiler_pin, promoted):
    common = nd.object_json(nd.raw(out / "go2rust-typed-ir.json"))
    manifest = nd.object_json(nd.raw(out / "go2rust-manifest.json"))
    require(common["backend"] == "typed-ir" and common["legacy_fallback"] is False
            and common["packages"] == 1 and common["files"] == 2
            and all(type(common[k]) is int and common[k] > 0
                    for k in ("functions", "blocks", "operations")),
            "different actual ordinary typed-IR command")
    rows = manifest["files"]
    require(len(rows) == 2 and manifest["backend"] == "typed-ir",
            "different mapped original source file census")
    counterparts = {}
    for row in rows:
        name = row["go"]
        require(name in ("main.go", "score.go") and name not in counterparts
                and row["package"] == MODULE and row["role"] == "production"
                and row["sha256"] == sha(raw[name]), "different actual mapped original Go source")
        counterpart = str(nd.rel(row["rust"]))
        require(counterpart.endswith(".rs") and counterpart not in counterparts.values(),
                "different actual physical Rust counterpart")
        nd.raw(out / counterpart)
        counterparts[name] = counterpart
    require(set(counterparts) == {"main.go", "score.go"},
            "missing actual original Go counterpart")

    doc = nd.object_json(nd.raw(out / MAINTENANCE))
    keys = {"schema", "entry_package", "source_sha256", "compiler_sha256", "manual_manifest_sha256",
            "candidate_id", "generated_bodies", "manual_bodies", "explicitly_promoted", "declarations"}
    if candidate:
        keys.update(("candidate_status", "candidate_original_rust", "candidate_original_rust_sha256"))
    selected_go = [{"Path": name, "SHA256": sha(raw[name])}
                   for name in ("go.mod", "main.go", "score.go")]
    selected_go.append({"Path": "go.sum", "SHA256": "absent"})
    selected_go.sort(key=lambda row: row["Path"])
    source_profile = {"Files": selected_go, "GoVersion": "go1.26.3",
                      "GoOS": "linux", "GoArch": "amd64", "GoFlags": "", "IntBits": 64}
    require(set(doc) == keys and doc["schema"] == "go2rust-manual-maintenance/v1"
            and doc["entry_package"] == MODULE
            and doc["candidate_id"] == candidate
            and doc["manual_manifest_sha256"] == manifest_pin
            and doc["compiler_sha256"] == compiler_pin["sha256"]
            and doc["source_sha256"] == sha(json.dumps(source_profile, separators=(",", ":")).encode())
            and doc["explicitly_promoted"] == ([IDENTITY] if promoted else [])
            and type(doc["generated_bodies"]) is int and doc["generated_bodies"] > 0
            and doc["manual_bodies"] == (1 if wanted_role == "manual" else 0)
            and doc["generated_bodies"] + doc["manual_bodies"] == common["functions"],
            "different actual maintenance selection/source/compiler/ownership transaction")
    if candidate:
        require(doc["candidate_status"] == "compiler_generated_candidate_not_promoted"
                and doc["candidate_original_rust"] == HAND
                and doc["candidate_original_rust_sha256"] == sha(raw[HAND]),
                "different actual nonpromoting compiler candidate report")
    declarations = doc["declarations"]
    require(isinstance(declarations, list)
            and len({r["go_file_version"] for r in declarations}) == 1
            and all(r["go_file_version"] in ("go1.26", "go1.26.0") for r in declarations)
            and [r["id"] for r in declarations] == sorted({r["id"] for r in declarations}),
            "duplicate actual maintenance declaration identity")
    found = [r for r in declarations if r["id"] == IDENTITY]
    require(len(found) == 1, "missing actual stable FoldSample declaration")
    fold = found[0]
    require(fold["package"] == doc["entry_package"] == MODULE and fold["function"] == FUNCTION
            and fold["go_file"] == "score.go" and fold["go_sha256"] == sha(raw["score.go"])
            and fold["go_signature"] == SIGNATURE and fold["ownership"] == wanted_role
            and all(digest(fold[k]) for k in ("declaration_sha256", "body_sha256", "signature_sha256")),
            "different actual maintenance declaration/signature/ownership")
    original = raw["score.go"]
    decl_start = original.index(b"func FoldSample(")
    decl_end = original.rindex(b"}") + 1
    body_start = original.index(b"{", decl_start)
    require(fold["declaration_sha256"] == sha(original[decl_start:decl_end])
            and fold["body_sha256"] == sha(original[body_start:decl_end])
            and fold["signature_sha256"] == "e3c45663d48b3692213ecd9af32ce30528eac445ad7a2e0d63512ab75ee22bca",
            "different actual checked declaration/body or canonical typed ABI hash")
    row_keys = {"id", "package", "function", "go_file", "go_sha256", "go_file_version", "declaration_sha256",
                "body_sha256", "signature_sha256", "go_signature", "argument_modes",
                "ownership", "counterpart"}
    if wanted_role == "manual":
        row_keys.update(("rust_input", "rust_sha256", "wrapper_path", "snapshot_path"))
    require(set(fold) == row_keys and fold["argument_modes"] == ["readonly_visible_bytes"]
            and fold["counterpart"] == counterparts["score.go"],
            "different actual selected readonly argument contract or source counterpart")
    required = set(counterparts.values())
    go_body = nd.raw(out / counterparts["score.go"])
    caller = nd.raw(out / counterparts["main.go"])
    # The source evidence comes from actual physical ordinary counterparts,
    # plus emitted ABI/ownership/linked prerequisites and native parity.
    declaration = re.findall(rb"\bfn\s+(s_[0-9]+_g_FoldSample)\s*\(", go_body)
    require(len(declaration) == 1 and declaration[0] + b"(" in caller,
            "missing actual FoldSample counterpart or ordinary generated caller")
    manual_path = out / "go2rust-manual-adapters.json"
    hand_receipt = None
    if wanted_role == "manual":
        evidence = nd.object_json(nd.raw(manual_path))
        require(evidence["schema"] == "go2rust-manual-adapters/receipt-v1"
                and evidence["manifest_sha256"] == manifest_pin
                and evidence["manual_bodies"] == 1 and len(evidence["adapters"]) == 1,
                "different actual explicit single manual body receipt")
        hand_receipt = evidence["adapters"][0]
        require(hand_receipt["go_package"] == MODULE and hand_receipt["go_file"] == "score.go"
                and hand_receipt["function"] == FUNCTION
                and hand_receipt["go_sha256"] == sha(raw["score.go"])
                and hand_receipt["go_signature"] == SIGNATURE
                and hand_receipt["argument_modes"] == ["readonly_visible_bytes"]
                and hand_receipt["role"] == "manual" and hand_receipt["readonly_bytes"] is True
                and hand_receipt["original_rust"] == counterparts["score.go"]
                and hand_receipt["input_rust_file"] == "fold_sample.rs"
                and hand_receipt["rust_sha256"] == sha(raw[HAND]),
                "different actual manual ABI/source ownership")
        hand_source = str(nd.rel(hand_receipt["source_path"]))
        wrapper = str(nd.rel(hand_receipt["wrapper_path"]))
        require(fold["rust_input"] == HAND and fold["rust_sha256"] == sha(raw[HAND])
                and fold["wrapper_path"] == wrapper and fold["snapshot_path"] == hand_source
                and hand_source != wrapper and hand_source not in required and wrapper not in required
                and nd.raw(out / hand_source) == raw[HAND]
                and sha(nd.raw(out / wrapper)) == hand_receipt["wrapper_sha256"]
                and ("crate::" + hand_receipt["module"] + "::").encode() in go_body,
                "different actual physical selected hand implementation or wrapper")
        required.update((hand_source, wrapper))
    else:
        require(not os.path.lexists(manual_path),
                "automatic promotion still selected a manual body receipt")
        require(b"crate::manual_adapter_" not in go_body
                and b"crate::manual_adapter_" not in caller,
                "automatic promotion still calls a manual wrapper")
        # Same physical user hand source is never regenerated into the
        # generated candidate merely because it remains in input.
        for name in nd.census(out):
            if name.endswith(".rs"):
                require(nd.raw(out / nd.rel(name)) != raw[HAND],
                        "automatic target still contains the hand implementation")
    return {"declaration": fold, "required": sorted(required), "manual": hand_receipt,
            "common": common, "counterparts": counterparts, "maintenance": doc}


def same_contract(a, b):
    keys = ("id", "package", "function", "go_file", "go_sha256", "go_file_version",
            "declaration_sha256", "body_sha256", "signature_sha256", "go_signature", "argument_modes")
    return all(a["declaration"][k] == b["declaration"][k] for k in keys)


def output_ownership(nd, out, selected, receipt):
    # Actual final inventory schema is bound separately by the independent
    # owned-source proof. The driver validates it against all physical rows,
    # not against a claimed file count from the compiler alone.
    doc = nd.object_json(nd.raw(out / OWNERSHIP))
    require(doc["schema"] == "go2rust-generated-ownership/v1", "different actual ownership ledger")
    rows = doc["files"]
    require(isinstance(rows, list) and rows, "missing actual ownership rows")
    names = [r["path"] for r in rows]
    require(names == sorted(set(names))
            and set(names) == set(selected) - {OWNERSHIP},
            "different full actual generated file ownership census")
    roles = {}
    provenance = {}
    base_fields = {"path", "role", "owner", "bytes", "sha256"}
    physical_go = {path: name for name, path in receipt["counterparts"].items()}
    actual_go = {r["rust"]: r for r in nd.object_json(nd.raw(out / "go2rust-manifest.json"))["files"]}
    for row in rows:
        name = str(nd.rel(row["path"]))
        raw = nd.raw(out / name)
        role = row["role"]
        require(type(row["bytes"]) is int and row["bytes"] == len(raw)
                and row["sha256"] == sha(raw), "different actual owned output physical digest")
        if name in physical_go:
            require(set(row) == base_fields | {"input", "input_role", "input_sha256"}
                    and role == "go_counterpart" and row["owner"] == MODULE
                    and row["input"] == physical_go[name] and row["input_role"] == "production"
                    and row["input_sha256"] == actual_go[name]["sha256"],
                    "different actual original Go counterpart ownership")
        elif role == "generated":
            require(set(row) == base_fields and row["owner"] == "compiler",
                    "different actual ordinary compiler-generated ownership")
        else:
            require(role in ("manual_snapshot", "manual_wrapper")
                    and set(row) == base_fields | {"input", "input_sha256"}
                    and row["owner"] == IDENTITY and row["input"] == HAND
                    and row["input_sha256"] == FIXTURE["consumer/" + HAND],
                    "different actual copied manual input provenance")
            provenance[name] = row
        roles[name] = role
    hand = receipt["manual"]
    if hand is not None:
        require(set(provenance) == {hand["source_path"], hand["wrapper_path"]}
                and roles[hand["source_path"]] == "manual_snapshot"
                and roles[hand["wrapper_path"]] == "manual_wrapper"
                and provenance[hand["source_path"]]["sha256"] ==
                    provenance[hand["source_path"]]["input_sha256"],
                "different manual wrapper/copied snapshot ownership roles")
    else:
        require(not provenance and not ({"manual_snapshot", "manual_wrapper"} & set(roles.values())),
                "automatic promotion retained manual assets")
    return doc


def human_report(nd, proof, tag, receipt, ownership, previous_ownership):
    doc = receipt["maintenance"]
    stdout = nd.raw(proof / (tag + "-translate.stdout")).decode("utf-8")
    lines = stdout.splitlines()
    expected = [f'manual-maintenance: {doc["generated_bodies"]} generated bodies, {doc["manual_bodies"]} manually owned bodies']
    expected += [f'  {row["ownership"]} {row["id"]}' for row in doc["declarations"]]
    if doc["candidate_id"]:
        expected.append(f'candidate {doc["candidate_id"]}: generated by this compiler; not promoted or behavior-qualified')
    for identity in doc["explicitly_promoted"]:
        expected.append(f"explicit generated ownership: {identity} (qualification still required)")
    diff = {}
    if previous_ownership is not None:
        before = {r["path"]: r for r in previous_ownership["files"]}
        after = {r["path"]: r for r in ownership["files"]}
        for name in sorted(set(before) | set(after)):
            diff[name] = ("added" if name not in before else "removed" if name not in after else
                          "unchanged" if before[name] == after[name] else "changed")
        counts = {status: list(diff.values()).count(status)
                  for status in ("unchanged", "changed", "added", "removed")}
        expected.extend(f"  {status} {name}" for name, status in diff.items() if status != "unchanged")
        expected.append(f'fresh regeneration: {counts["unchanged"]} unchanged, {counts["changed"]} changed, '
                        f'{counts["added"]} added, {counts["removed"]} removed in new output; previous output retained')
    matches = [i for i in range(len(lines)) if lines[i:i+len(expected)] == expected]
    require(len(matches) == 1, "different actual human maintenance report or physical regeneration counts")
    nd.emit_json(proof / (tag + "-independent-physical-diff.json"), diff)


def reject_attempt(nd, proof, tag, argv, source, env, out, expected_reason):
    argv = [str(v) for v in argv]
    nd.emit_json(proof / (tag + ".request.json"),
                 {"argv": argv, "cwd": str(source), "environment": env})
    try:
        r = subprocess.run(argv, cwd=source, env=env, stdin=subprocess.DEVNULL,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=600, check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof / (tag + ".stdout"), exc.stdout or b"")
        nd.emit(proof / (tag + ".stderr"), exc.stderr or b"")
        nd.emit_json(proof / (tag + ".status.json"), {"timed_out": True})
        raise
    nd.emit(proof / (tag + ".stdout"), r.stdout)
    nd.emit(proof / (tag + ".stderr"), r.stderr)
    nd.emit_json(proof / (tag + ".status.json"),
                 {"exit": r.returncode, "stdout_sha256": sha(r.stdout), "stderr_sha256": sha(r.stderr)})
    reject = nd.object_json(r.stderr)
    require(r.returncode == 2 and r.stdout == b"" and not os.path.lexists(out)
            and set(reject) == {"code", "path", "line", "column", "detail"}
            and reject["code"] == "typed-ir-manual-maintenance"
            and isinstance(reject["detail"], str)
            and "stale manual contract " + IDENTITY + ": " + expected_reason in reject["detail"],
            "different actual stale manual contract refusal")
    return reject


def tool_environment(nd, proof):
    rustup = Path(shutil.which("rustup") or "").resolve(strict=True)
    discovery = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "RUSTUP_TOOLCHAIN": "1.93.1"}
    rust = Path(nd.command(proof, "rustc-path", [rustup, "which", "rustc"], proof, discovery)[0]
                .decode().strip()).resolve(strict=True)
    cargo = Path(nd.command(proof, "cargo-path", [rustup, "which", "cargo"], proof, discovery)[0]
                 .decode().strip()).resolve(strict=True)
    rust_tools, empty, cargo_home, rust_tmp = (proof / "rust-tools", proof / "empty-path",
                                                proof / "cargo-home", proof / "rust-tmp")
    for d in (rust_tools, empty, cargo_home, rust_tmp):
        d.mkdir()
    paths = {}
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "ar", "as", "ld"):
        path = rust.parent / name if name in ("cargo", "rustc", "rustdoc") else Path(shutil.which(name) or "")
        real = path.resolve(strict=True)
        require(real.is_file() and os.access(real, os.X_OK), "missing actual individual Rust build tool")
        (rust_tools / name).symlink_to(real)
        paths[name] = str(real)
    clean = {"PATH": str(rust_tools), "HOME": str(cargo_home), "CARGO_HOME": str(cargo_home),
             "TMPDIR": str(rust_tmp), "RUSTC": str(rust), "LC_ALL": "C", "TZ": "UTC",
             "CARGO_NET_OFFLINE": "true", "RUSTUP_TOOLCHAIN": "1.93.1"}
    run = dict(clean, PATH=str(empty))
    require(not shutil.which("go", path=clean["PATH"]) and not shutil.which("go", path=run["PATH"]),
            "Go present on actual Rust build/run PATH")
    require(nd.command(proof, "rustc-version", [rust, "--version"], proof, clean)[0].startswith(b"rustc 1.93.1 ")
            and nd.command(proof, "cargo-version", [cargo, "--version"], proof, clean)[0].startswith(b"cargo 1.93.1 "),
            "different actual pinned Rust toolchain")
    nd.emit_json(proof / "RUST-TOOLS.json", {"build": clean, "run": run, "tools": paths,
                                            "go_on_rust_path": False})
    return cargo, clean, run, empty


def qualify_rust(nd, author, manual, proof, phase, generated, selected, receipt, expected, tools):
    cargo, clean, run, empty = tools
    target = proof / ("target-" + phase)
    result = {}
    for mode in ("debug", "release"):
        require(manual.generated_snapshot(generated) == selected,
                "different actual generated bytes before Rust build")
        args = [cargo, "build", "--locked", "--offline", "--target-dir", target]
        if mode == "release":
            args.append("--release")
        label = phase + "-" + mode
        nd.command(proof, label + "-build", args, generated, clean, timeout=600, silent=False)
        binary, dep = target / mode / "go2rust-output", target / mode / "go2rust-output.d"
        raw_dep = nd.raw(dep)
        paths, dependencies = manual.exact_prerequisites(raw_dep, dep, binary, generated, selected,
                          author.bound_dependency_sources, author.cargo_dependency_words)
        require({generated / nd.rel(r) for r in receipt["required"]}.issubset(paths),
                "missing actual linked original Rust counterpart or selected hand module")
        nd.emit(proof / (label + "-sources.d"), raw_dep)
        nd.emit_json(proof / (label + "-actual-source-prerequisites.json"), dependencies)
        binary_pin = nd.record(binary)
        stdout, stderr = nd.command(proof, label + "-run", [binary], empty, run,
                                    timeout=30, silent=False)
        require((stdout, stderr) == expected and nd.record(binary) == binary_pin
                and manual.generated_snapshot(generated) == selected,
                "actual Go-free Rust source/output differs from original Go")
        result[mode] = {"binary": binary_pin, "stdout_sha256": sha(stdout),
                        "stderr_sha256": sha(stderr), "prerequisites": len(paths), "exit": 0}
    return result


def main():
    global _PROOF, _PHASE
    p = argparse.ArgumentParser(description=__doc__)
    for arg in ("repository", "compiler", "out"):
        p.add_argument("--" + arg, required=True, type=Path)
    a = p.parse_args()
    require(sys.platform == "linux" and os.uname().machine == "x86_64", "different actual pinned host")
    repo = a.repository
    require(repo.is_absolute() and repo.resolve(strict=True) == repo and repo.is_dir(),
            "different actual repository input")
    nd = load_helper(repo / "scripts/verify/capture-treedb-page-native-baseline.py",
                     NATIVE_HELPER_SHA, "manual_lifecycle_native_helpers")
    author = load_helper(repo / "scripts/verify/verify-typed-ir.py", AUTHOR_SHA,
                         "manual_lifecycle_author")
    manual = load_helper(repo / "scripts/verify/verify-typed-ir-manual.py", MANUAL_HELPER_SHA,
                         "manual_lifecycle_physical_proof")
    compiler = nd.regular(a.compiler)
    compiler_pin = nd.record(compiler)
    fixture = nd.directory(repo / "testdata/typed_ir/manual_regeneration_lifecycle_fixture")
    fixture_pin = physical_fixture(nd, fixture)
    proof = a.out
    require(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
            and not os.path.lexists(proof) and repo not in proof.parents,
            "different nonexclusive proof output")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    for name in ("home", "tmp", "gopath", "modcache", "gocache", "native-run-cwd"):
        (proof / name).mkdir()
    source = proof / "consumer"
    shutil.copytree(fixture / "consumer", source)
    baseline = expected_work(nd, fixture)
    update = expected_work(nd, fixture, update=True)
    require(nd.census(source) == source_map(baseline), "different actual private source copy")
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
    require(nd.command(proof, "go-version", [go, "version"], source, env)[0] ==
            b"go version go1.26.3 linux/amd64\n", "different actual pinned Go toolchain")
    profile = nd.effective(proof, "go-env-before", go, source, env)
    records, full_outputs, ownership_docs, docs, native_outputs = {}, {}, {}, {}, {}
    hand_pin = sha(baseline[HAND])
    manifest_pin = sha(baseline[PLAN])

    def check_all(raw):
        require(nd.census(source) == source_map(raw) and sha(nd.raw(source / HAND)) == hand_pin
                and physical_fixture(nd, fixture) == fixture_pin and nd.record(compiler) == compiler_pin
                and nd.record(go) == go_pin, "actual source, hand implementation or compiler input drift")
        for key, (previous, snapshot) in records.items():
            require(manual.generated_snapshot(previous) == snapshot
                    and nd.census(previous) == full_outputs[key],
                    "actual prior generated output changed during lifecycle")

    def native(label, raw, analytic):
        check_all(raw)
        exe = proof / ("native-" + label)
        nd.command(proof, "native-" + label + "-build",
                   [go, "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", exe, "."],
                   source, env, timeout=600)
        before = nd.record(exe)
        actual = nd.command(proof, "native-" + label + "-run", [exe], proof / "native-run-cwd",
                            env, timeout=30, silent=False)
        require(actual == (b"", analytic) and nd.record(exe) == before,
                "different actual original native fixture output")
        check_all(raw)
        native_outputs[label] = actual

    def translation(name, previous=None, candidate="", explicit_manual=True):
        target = proof / ("generated-" + name)
        require(not os.path.lexists(target), "preexisting generated output")
        argv = [compiler, "translate", "--backend", "typed-ir", "--source", source,
                "--package", ".", "--tests", "omit", "--postprocess", "none",
                "--manual-maintain", "--out", target]
        if explicit_manual:
            argv.extend(("--manual-adapters", source / PLAN))
        if previous is not None:
            argv.extend(("--manual-previous", records[previous][0]))
        if candidate:
            require(previous is not None, "missing actual prior active manual selection")
            argv.extend(("--manual-candidate", candidate))
        return target, argv

    def generate(name, raw, wanted, previous=None, candidate="", explicit_manual=True):
        check_all(raw)
        target, argv = translation(name, previous, candidate, explicit_manual)
        nd.emit_json(proof / (name + "-source-before.json"), nd.census(source))
        nd.command(proof, name + "-translate", argv, source, env, timeout=600)
        receipt = checked_program(nd, target, raw, wanted, candidate,
                                  manifest_pin if explicit_manual else "", compiler_pin,
                                  promoted=not explicit_manual)
        snapshot = manual.generated_snapshot(target)
        physical_output = nd.census(target)
        ownership = output_ownership(nd, target, physical_output, receipt)
        records[name] = target, snapshot
        full_outputs[name] = physical_output
        docs[name] = receipt
        human_report(nd, proof, name, receipt, ownership,
                     None if previous is None else ownership_docs[previous])
        ownership_docs[name] = ownership
        nd.emit_json(proof / (name + "-generated-snapshot.json"), snapshot)
        nd.emit_json(proof / (name + "-ownership.json"), ownership)
        nd.emit_json(proof / (name + "-source-after.json"), nd.census(source))
        check_all(raw)
        return receipt

    _PHASE = "ordinary_manual_selection_and_repeat"
    native("baseline", baseline, ANALYTIC_BASE)
    first = generate("baseline", baseline, "manual")
    repeat = generate("repeat", baseline, "manual", previous="baseline")
    # Previous comparison metadata itself can differ; all actual generated
    # contents other than its two bookkeeping sidecars must be identical.
    keep = lambda row: {name: data for name, data in row.items()
                        if name not in (OWNERSHIP, MAINTENANCE)}
    require(keep(nd.census(records["baseline"][0])) == keep(nd.census(records["repeat"][0]))
            and same_contract(first, repeat), "different same-input generated Rust contents")

    _PHASE = "authored_generated_caller_revision"
    author_work(nd, source, update)
    native("updated", update, ANALYTIC_UPDATE)
    current = generate("updated", update, "manual", previous="repeat")
    require(same_contract(first, current) and current["declaration"]["ownership"] == "manual"
            and nd.raw(records["baseline"][0] / first["counterparts"]["main.go"]) !=
                nd.raw(records["updated"][0] / current["counterparts"]["main.go"]),
            "generated caller update lost or changed the original manual declaration")

    _PHASE = "explicit_nonmutating_candidate"
    candidate = generate("candidate", update, "generated", previous="updated",
                         candidate=IDENTITY, explicit_manual=True)
    require(same_contract(current, candidate)
            and docs["updated"]["declaration"]["ownership"] == "manual"
            and nd.raw(source / PLAN) == baseline[PLAN],
            "actual candidacy probe changed active manual selection or source")

    _PHASE = "actual_candidate_go_free_qualification_before_promotion"
    # A successful translation report is not sufficient to adopt the body.
    # First actually build and run both candidate profiles with selected
    # Go input/cache paths absent, then restore those exact original paths
    # before making a deliberate later compiler selection.
    candidate_hidden = proof / "candidate-detached-inputs"
    candidate_hidden.mkdir()
    for path in (source, proof / "modcache", proof / "gocache"):
        path.rename(candidate_hidden / path.name)
        require(not os.path.lexists(path), "actual candidate source remains at translation path")
    require(nd.census(candidate_hidden / "consumer") == source_map(update),
            "different actual detached candidate user inputs")
    tools = tool_environment(nd, proof)
    results = {"candidate": qualify_rust(nd, author, manual, proof, "candidate",
                records["candidate"][0], records["candidate"][1], docs["candidate"],
                native_outputs["updated"], tools)}
    require(nd.census(candidate_hidden / "consumer") == source_map(update)
            and physical_fixture(nd, fixture) == fixture_pin,
            "actual candidate qualification changed original user inputs")
    for path in (source, proof / "modcache", proof / "gocache"):
        (candidate_hidden / path.name).rename(path)
    check_all(update)

    _PHASE = "explicit_promotion_after_qualified_candidate"
    promoted = generate("promoted", update, "generated", previous="updated",
                        explicit_manual=False)
    require(same_contract(current, promoted)
            and nd.raw(source / PLAN) == baseline[PLAN],
            "actual explicit promotion changed user source or selected declaration identity")

    _PHASE = "source_and_signature_stale_review"
    stale_body_raw = expected_work(nd, fixture, update=True, body="revisions/stale-body.go.txt")
    author_work(nd, source, stale_body_raw)
    check_all(stale_body_raw)
    target, argv = translation("stale-body", previous="updated")
    stale_body = reject_attempt(nd, proof, "stale-body", argv, source, env, target, "declaration/body changed")
    check_all(stale_body_raw)

    # Explicit test author re-pins only the new source file digest, not the
    # previous checked ABI/ownership or unchanged user-owned Rust source.
    old_plan = json.loads(baseline[PLAN])
    new_source = nd.raw(fixture / "revisions/stale-signature.go.txt")
    old_plan["adapters"][0]["go_sha256"] = sha(new_source)
    stale_plan = (json.dumps(old_plan, indent=2) + "\n").encode()
    stale_sig_raw = expected_work(nd, fixture, update=True, body="revisions/stale-signature.go.txt",
                                  plan=stale_plan, signature=True)
    author_work(nd, source, stale_sig_raw)
    check_all(stale_sig_raw)
    target, argv = translation("stale-signature", previous="updated")
    stale_signature = reject_attempt(nd, proof, "stale-signature", argv, source, env, target, "signature changed")
    check_all(stale_sig_raw)
    author_work(nd, source, update)
    check_all(update)
    require(nd.effective(proof, "go-env-after", go, source, env) == profile,
            "different actual Go profile during lifecycle")
    # Detach the private source and Go caches from their actual translation
    # paths. Do not move/modify the installed shared toolchain or repo.
    hidden = proof / "frozen-inputs-after-translation"
    hidden.mkdir()
    for path in (source, proof / "modcache", proof / "gocache"):
        path.rename(hidden / path.name)
        require(not os.path.lexists(path), "selected original input remains at translation path")
    require(nd.census(hidden / "consumer") == source_map(update)
            and physical_fixture(nd, fixture) == fixture_pin,
            "different detached original user/source inputs")

    _PHASE = "actual_go_free_rust_ordinary_lifecycle"
    # Same-input repeat has exact identical generated Rust source and
    # Cargo inputs; actual baseline proves that source independently.
    # The candidate was actually qualified before the explicit switch.
    for name in ("baseline", "updated", "promoted"):
        target, snapshot = records[name]
        expected = native_outputs["baseline" if name == "baseline" else "updated"]
        results[name] = qualify_rust(nd, author, manual, proof, name, target,
                                    snapshot, docs[name], expected, tools)
    require(physical_fixture(nd, fixture) == fixture_pin and nd.record(compiler) == compiler_pin
            and nd.census(hidden / "consumer") == source_map(update)
            and all(manual.generated_snapshot(path) == snap and nd.census(path) == full_outputs[key]
                    for key, (path, snap) in records.items()),
            "actual final user-owned source/generated artifact custody drift")
    nd.emit_json(proof / "RESULT.json", {
        "schema": "go2rust-manual-regeneration-lifecycle-positive/v1",
        "status": "PASS", "declaration_id": IDENTITY, "manual_source_sha256": hand_pin,
        "original_explicit_manifest_sha256": manifest_pin,
        "same_input_generated_contents_equal": True, "caller_revision_same_manual_contract": True,
        "nonmutating_actual_candidate": True, "candidate_debug_release_before_promotion": True,
        "deliberate_promotion": True,
        "stale_body": stale_body, "stale_signature": stale_signature,
        "actual_raw_go_and_rust_outputs_equal": True, "native_oracles": 2,
        "source_at_translation_path": False, "go_on_rust_path": False,
        "rounds": results, "compiler": compiler_pin})


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired) as exc:
        stop = {"schema": "go2rust-manual-regeneration-lifecycle/stop-v1",
                "phase": _PHASE, "reason": str(exc)}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x", encoding="utf-8") as f:
                json.dump(stop, f, sort_keys=True, indent=2)
                f.write("\n")
        print(json.dumps(stop, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
