"""Validate fresh qualification receipts and render the run's coverage."""
import hashlib
import json
import os
from pathlib import Path
import platform
import re
from runpy import run_path
import shutil
import subprocess
import sys
import time

ROOT = Path(__file__).resolve().parents[2]
CI = ROOT / "tooling/ci"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def hex_digest(value, length):
    return isinstance(value, str) and re.fullmatch(rf"[0-9a-f]{{{length}}}", value) is not None


def unique_fields(pairs):
    fields = dict(pairs)
    require(len(fields) == len(pairs), "duplicate receipt field or profile")
    return fields


def read_json(path):
    return json.loads(path.read_bytes(), object_pairs_hook=unique_fields)


def write_json(path, value):
    raw = (json.dumps(value, indent=2, sort_keys=True) + "\n").encode()
    with path.open("xb") as stream:
        stream.write(raw)
    return hashlib.sha256(raw).hexdigest()


def checkout():
    def git(*args):
        return subprocess.check_output(
            ["git", "--no-replace-objects", *args], cwd=ROOT, text=True).strip()

    commit = git("rev-parse", "--verify", "HEAD^{commit}")
    tree = git("rev-parse", "--verify", "HEAD^{tree}")
    require(hex_digest(commit, 40) and hex_digest(tree, 40), "invalid compiler checkout identity")
    if os.environ.get("GITHUB_ACTIONS") == "true":
        require(os.environ.get("GITHUB_SHA") == commit, "compiler checkout differs from Actions event SHA")
    return {"commit": commit, "tree": tree}


def run_identity():
    if os.environ.get("GITHUB_ACTIONS") != "true":
        return {"kind": "local"}
    repository = os.environ.get("GITHUB_REPOSITORY", "")
    run_id = os.environ.get("GITHUB_RUN_ID", "")
    attempt = os.environ.get("GITHUB_RUN_ATTEMPT", "")
    require(re.fullmatch(r"[\w.-]+/[\w.-]+", repository)
            and run_id.isascii() and run_id.isdecimal() and attempt.isascii() and attempt.isdecimal(),
            "incomplete Actions run identity")
    return {"kind": "actions", "repository": repository, "id": run_id, "attempt": attempt}


def toolchains(env):
    commands = {"go": ["go", "version"], "cargo": ["cargo", "--version"], "rustc": ["rustc", "--version"]}
    return {**{tool: subprocess.check_output(args, cwd=ROOT, env=env, text=True).strip()
               for tool, args in commands.items()}, "python": platform.python_version()}


def identity(compiler, env):
    return {"source": checkout(), "compiler_sha256": digest(compiler),
            "toolchains": toolchains(env), "run": run_identity()}


def build_receipt(compiler):
    return compiler.with_name(compiler.name + ".core-build.json")


def write_core_build(compiler, source, env):
    observed = identity(compiler, env)
    require(observed["source"] == source, "Core compiler checkout changed during build")
    write_json(build_receipt(compiler), observed)


def core_identity(compiler, env):
    observed = identity(compiler, env)
    receipt = build_receipt(compiler)
    if observed["run"]["kind"] == "actions" or receipt.exists() or receipt.is_symlink():
        require(receipt.is_file() and not receipt.is_symlink() and read_json(receipt) == observed,
                "missing or stale Core compiler build identity")
        return {**observed, "compiler_source": "core-build"}
    return {**observed, "compiler_source": "caller-supplied checkout"}


def verify_core_snapshot(compiler, observed):
    require(compiler.is_file() and compiler.resolve() == compiler
            and os.access(compiler, os.X_OK) and digest(compiler) == observed["compiler_sha256"],
            "private Core compiler snapshot changed")


def snapshot_core(compiler, env, work, directory):
    require(compiler.is_file() and os.access(compiler, os.X_OK), f"missing built CLI: {compiler}")
    observed = core_identity(compiler, env)
    snapshot = work / "compiler"
    with compiler.open("rb") as source, snapshot.open("xb") as dest:
        shutil.copyfileobj(source, dest)
    snapshot.chmod(0o500)
    verify_core_snapshot(snapshot, observed)
    directory.mkdir()
    if observed["compiler_source"] == "core-build":
        build = {key: value for key, value in observed.items() if key != "compiler_source"}
        write_json(directory / "compiler-build.json", build)
    return snapshot, observed


def root_set(rows):
    keys = {(row["source"], row["declaration"], row["package"]) for row in rows}
    require(len(keys) == len(rows) and all(row["status"] == "pass" for row in rows),
            "duplicate or nonpassing original root")
    return keys


def entry_row(group, name, backend, profile, status, roots=None, detail=""):
    return dict(group=group, name=name, backend=backend, profile=profile,
                status=status, original_roots=roots, detail=detail)


def library_rows(report, expected_id, b):
    raw = b["BASELINE"].read_bytes()
    baseline = b["load_baseline"](raw)
    require(report.get("schema") == "rusty-gopher-library-parity/v1", "unknown library parity receipt")
    require(hex_digest(report.get("compiler_sha256"), 64)
            and report["compiler_sha256"] == expected_id["compiler_sha256"],
            "missing or stale library compiler digest")
    require(report.get("compiler_ref_supplied") == expected_id["source"]["commit"]
            and report.get("toolchains") == expected_id["toolchains"],
            "library receipt source or toolchain differs from active compiler")
    require(report.get("baseline_sha256") == hashlib.sha256(raw).hexdigest()
            and report.get("reviewed_compiler_source") == baseline["reviewed_compiler_source"],
            "library parity receipt uses a stale expectation")
    require(report["rows"].keys() == baseline["rows"].keys(), "missing staged library or control")
    results = []
    for name, entry in sorted(baseline["rows"].items()):
        row = report["rows"][name]
        group = "typed control" if name == b["CONTROL"] else "staged libraries"
        want_roots = {(source, declaration) for source, declarations in entry["roots"].items()
                      for declaration in declarations}
        native = root_set(row["native"]["roots"])
        require(row["native"]["status"] == "passed" and len(native) == len(want_roots)
                and {(source, declaration) for source, declaration, _ in native} == want_roots
                and all(package in {entry["package"], entry["package"] + "_test"} for _, _, package in native),
                f"{name}: missing or different original roots (including false zero)")
        require(row["source"]["sha256"] == entry["source_sha256"], f"{name}: original source pin differs")
        require(row["products"].keys() == entry["expect"].keys(), f"{name}: missing or unexpected backend")
        results.append(entry_row(group, name, "Go", "native", "full suite passed", len(native)))
        for backend, expectation in sorted(entry["expect"].items()):
            product = row["products"][backend]
            require(product["backend"] == backend and product["profiles"].keys() == b["PROFILES"].keys(),
                    f"{name}/{backend}: missing or unexpected profile")
            require(product.get("refusal") == expectation and product["expect_refusal"] == expectation,
                    f"{name}/{backend}: unexpected compiler refusal or new admission")
            require(product["baseline_match"] is True, f"{name}/{backend}: baseline mismatch")
            if expectation is not None:
                require(product["status"] == "refused" and product["emitted"] is False,
                        f"{name}/{backend}: invalid refusal")
                detail = f"{expectation['code']}: {expectation['reason']}"
                if expectation["source_path"]:
                    detail += f" ({expectation['source_path']})"
                results.append(entry_row(group, name, backend, "translate", "refused", detail=detail))
            else:
                require(product["status"] == "passed" and product["emitted"] is True,
                        f"{name}/{backend}: required original suite failed")
            for profile, stage in sorted(product["profiles"].items()):
                flags = tuple(stage[field] for field in ("built", "executed", "full_suite"))
                if expectation is not None:
                    require(stage["status"] == "unrun" and all(flag is False for flag in flags)
                            and stage["roots"] == [], f"{name}/{backend}/{profile}: refused profile was not unrun")
                    results.append(entry_row(group, name, backend, profile, "unrun"))
                else:
                    require(stage["status"] == "passed" and all(flag is True for flag in flags)
                            and hex_digest(stage.get("executable_sha256"), 64)
                            and root_set(stage["roots"]) == native,
                            f"{name}/{backend}/{profile}: missing or different original roots")
                    results.append(entry_row(group, name, backend, profile, "full suite passed", len(native)))
    for field, names in (("counts", b["LIBRARIES"]), ("control_counts", (b["CONTROL"],))):
        recomputed = b["report_counts"](report["rows"][name] for name in names)
        require(json.dumps(report.get(field), sort_keys=True) == json.dumps(recomputed, sort_keys=True),
                f"incorrect library parity {field}")
    require(report.get("baseline_match") is True, "library parity baseline did not match")
    return results


def consumer_rows(receipt, library_report, profiles):
    roots = {name: sorted(row["declaration"] for row in library_report["rows"][name]["native"]["roots"])
             for name in ("strictjson", "go-varint")}
    require(receipt["roots"] == roots, "stable consumer has missing or different original roots")
    pins = {name: library_report["rows"][name]["source"]["sha256"] for name in roots}
    require(receipt["source_sha256"] == pins, "consumer source inventory differs from paired library")
    for kind in ("profiles", "regeneration", "heap_stack"):
        require(receipt[kind].keys() == profiles.keys(), f"missing or unexpected consumer profile: {kind}")
    require(receipt.get("heap_stack_oracle") == {
        "native_argv": ["go", "run", "-trimpath", "-buildvcs=false",
                        "-gcflags=all=-d=variablemakethreshold=0", "."],
        "append_profile": "go1.26.3-linux-amd64-v1-heap",
    }, "missing or mismatched native heap stack command and translation profile")
    require(hex_digest(receipt["lock_sha256"], 64)
            and type(receipt.get("private_imports_refused")) is int
            and receipt["private_imports_refused"] == 4,
            "incomplete locked consumer or private import evidence")
    members = receipt.get("private_members_refused")
    require(members == {"box_lib::g_Box.g_size": "E0616", "box_lib::g_Box.g_hidden": "E0624",
                        "circle_lib::g_Buffer.g_size": "E0616"},
            "incomplete private member evidence")
    rows = []
    for profile, result in sorted(receipt["profiles"].items()):
        require(type(result["matched"]) is int and result["matched"] == 16, "missing consumer observations")
        revisions = receipt["regeneration"][profile]
        require(revisions == [1, 2] and all(type(r) is int for r in revisions), "incomplete regeneration")
        require(receipt["heap_stack"][profile] == ["42", "hello"], "different heap stack results")
        rows.append(entry_row("stable consumer", "strictjson + go-varint", "legacy", profile, "executed",
                              detail=f"{result['matched']} matched calls"))
        rows.append(entry_row("stable consumer", "regeneration", "legacy", profile, "executed",
                              detail="unchanged client matched Go across both revisions"))
        rows.append(entry_row("stable consumer", "heap stack", "legacy", profile, "executed",
                              detail="int and string clients matched Go"))
    rows.append(entry_row("stable consumer", "private imports", "legacy", "debug", "refused",
                          detail=f"{receipt['private_imports_refused']} expected unresolved imports"))
    for name, code in sorted(members.items()):
        rows.append(entry_row("stable consumer", name, "legacy", "debug", "refused", detail=code))
    return rows


def stamp(directory, filenames, observed):
    require(all((directory / name).is_file() for name in filenames), "missing qualification artifact")
    return {"identity": observed, "files": {name: digest(directory / name) for name in sorted(filenames)}}


def verify_stamp(directory, receipt, filenames, observed):
    require(receipt == stamp(directory, filenames, observed), "stale qualification artifact or run identity")


def run_link(run):
    return f"https://github.com/{run['repository']}/actions/runs/{run['id']}/attempts/{run['attempt']}"


def render(scorecard):
    identity = scorecard["evidence"]["identity"]
    source, tools, run = identity["source"], identity["toolchains"], identity["run"]
    lines = [f"## Coverage scorecard · {scorecard['lane']}", "",
             f"- Source commit `{source['commit']}` and tree `{source['tree']}`",
             f"- Compiler SHA-256 `{identity['compiler_sha256']}`",
             "- Toolchains " + ", ".join(f"`{version}`" for version in tools.values())]
    if run["kind"] == "actions":
        lines.append(f"- [Actions run {run['id']}, attempt {run['attempt']}]({run_link(run)})")
    else:
        lines.append("- Local qualification")
    if "compiler_source" in identity:
        lines.append(f"- Compiler source binding `{identity['compiler_source']}`")
    lines.extend(["", "| Scope | Subject | Backend | Profile | Outcome | Original roots | Detail |",
                  "| --- | --- | --- | --- | --- | ---: | --- |"])
    for row in scorecard["rows"]:
        values = [row[key] for key in ("group", "name", "backend", "profile", "status", "original_roots", "detail")]
        cells = [str(value if value is not None else "—").replace("|", r"\|").replace("\n", " ") for value in values]
        lines.append("| " + " | ".join(cells) + " |")
    if scorecard["lane"] == "core":
        repo = run.get("repository", "tree-db/rusty-gopher")
        lines += ["", "[Separate fixed-27 and tutorial artifacts in Extended qualification]"
                   f"(https://github.com/{repo}/actions/workflows/qualification.yml).",
                   "Each extended scorecard uses its own run, checkout, compiler digest and toolchains.",
                   "See the [manual unsafe-region ledger]"
                   "(https://github.com/tree-db/rusty-gopher/blob/main/docs/typed-ir-foundation.md#explicit-mixed-source-dispositions-for-ordinary-manual-hybrid-commands) "
                   "for separately maintained Rust."]
    elif run["kind"] == "actions":
        artifact = f"{scorecard['lane']}-{run['id']}-{run['attempt']}"
        lines += ["", f"Archive `{artifact}` in the linked run."]
    return "\n".join(lines) + "\n"


def publish(directory, scorecard):
    write_json(directory / "scorecard.json", scorecard)
    markdown = render(scorecard)
    with (directory / "scorecard.md").open("x") as stream:
        stream.write(markdown)
    if summary := os.environ.get("GITHUB_STEP_SUMMARY"):
        with Path(summary).open("a") as stream:
            stream.write(markdown)


def run_core(compiler, env, rust, directory, consumer, run, observed):
    started = time.monotonic()
    verify_core_snapshot(compiler, observed)
    b = run_path(str(CI / "library_parity.py"))
    run(sys.executable, "-IB", CI / "library_parity.py", "--compiler", compiler,
        "--out", directory / "library", "--compiler-ref", observed["source"]["commit"], env=env)
    report_raw = (directory / "library/report.json").read_bytes()
    report = json.loads(report_raw, object_pairs_hook=unique_fields)
    files = {"library/report.json": hashlib.sha256(report_raw).hexdigest()}
    rows = library_rows(report, observed, b)
    verify_core_snapshot(compiler, observed)
    scripts = run_path(str(ROOT / "scripts/verify/verify-library-cargo.py"))
    rust_home = consumer / "home"
    rust_home.mkdir()
    isolated = {"PATH": rust["PATH"], "RUSTC": rust["RUSTC"],
                "HOME": str(rust_home), "CARGO_HOME": str(rust_home), "TMPDIR": str(consumer),
                **{name: value for name, value in rust.items() if name.startswith("CARGO_")}}
    receipt = scripts["verify"](compiler, consumer, env=env, rust=isolated, heap_stack=True,
                                staged=directory / "library", inventory=b["source_inventory"])
    rows += consumer_rows(receipt, report, b["PROFILES"])
    # Reached only after the existing manual smoke completed in check.py parity.
    rows.append(entry_row("manual smoke", "imported library regeneration", "typed-ir", "debug+release",
                          "manual", detail="mixed-source runtime comparison passed"))
    files["consumer.json"] = write_json(directory / "consumer.json", {"identity": observed, "result": receipt})
    current = {**observed, "source": checkout(), "toolchains": toolchains(env), "run": run_identity()}
    verify_core_snapshot(compiler, observed)
    if observed["compiler_source"] == "core-build":
        build = {key: value for key, value in observed.items() if key != "compiler_source"}
        raw = (directory / "compiler-build.json").read_bytes()
        require(json.loads(raw, object_pairs_hook=unique_fields) == build, "stale archived Core build receipt")
        files["compiler-build.json"] = hashlib.sha256(raw).hexdigest()
    evidence = {"identity": observed, "files": files}
    verify_stamp(directory, evidence, files, current)
    publish(directory, {"schema": "rusty-gopher-scorecard/v1", "lane": "core",
                        "evidence": evidence, "rows": rows})
    print(f"Library parity and stable consumer scorecard: {time.monotonic() - started:.3f}s; {directory}",
          flush=True)
