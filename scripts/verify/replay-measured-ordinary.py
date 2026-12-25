#!/usr/bin/env python3
"""Actual authored ordinary Go/Rust feature replay and retained-native original retry."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess
import tomllib

ROOT = Path(__file__).resolve().parents[2]
SCHEMA = "rusty-gopher-ordinary-measured-feature-retry/v1"


def sha(b):
    return hashlib.sha256(b).hexdigest()


def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def git_blob(b):
    return hashlib.sha1(b"blob " + str(len(b)).encode() + b"\0" + b).hexdigest()


def pin(root, record):
    path = PurePosixPath(record["path"])
    need(path.parts and path.parts[0] == "test" and not path.is_absolute() and ".." not in path.parts,
         "different official source scope")
    source = root.joinpath(*path.parts)
    need(source.resolve(strict=True) == source and source.is_file(), "nonphysical original source")
    raw = source.read_bytes()
    need((len(raw), sha(raw), git_blob(raw)) == (record["bytes"], record["sha256"], record["git"]),
         "official original file identity differs")
    return raw


def json_records(raw):
    result = []
    for line in raw.splitlines():
        try:
            obj = json.loads(line)
        except (ValueError, UnicodeError):
            continue
        if isinstance(obj, dict):
            result.append(obj)
    return result


def pointer_address_shape(raw):
    # Go's builtin print address is implementation-dependent. Observe
    # exact nil/non-nil syntax and equality partitions separately per
    # line, never equating numeric addresses from different processes.
    text = raw.decode("ascii", "strict")
    need(text.endswith("\n"), "pointer diagnostic missing newline")
    shape = []
    for line in text.splitlines():
        label, *values = line.split(" ")
        need(re.fullmatch(r"[a-z-]+", label) is not None and bool(values), "invalid pointer diagnostic row")
        aliases = {}
        row = [label]
        for value in values:
            need(re.fullmatch(r"0x(?:0|[1-9a-f][0-9a-f]*)", value) is not None,
                 "invalid actual lowercase hexadecimal pointer diagnostic")
            if value == "0x0":
                row.append(0)
            else:
                if value not in aliases:
                    aliases[value] = len(aliases) + 1
                row.append(aliases[value])
        shape.append(row)
    return shape


def retained_neutral_prior_refusal(stopped, ref):
    receipt = ref.get("regenerated_after_structured_refusal")
    if receipt is None:
        return None
    need("regenerated_after_build_failure" not in ref and isinstance(receipt, dict) and
         set(receipt) == {"prior_diagnostic", "prior_batch_sha256"},
         "invalid exact stopped neutral structured-refusal contract")
    rows = stopped["rows"]
    need(not any(path.startswith("generated/") for path in rows),
         "stopped structured refusal unexpectedly has generated source")
    raw = {}
    for leaf in ("translate.status", "translate.stderr", "batch-diagnostics.json"):
        stored = rows[leaf]
        value = base64.b64decode(stored["base64"], validate=True)
        need((len(value), sha(value)) == (stored["bytes"], stored["sha256"]),
             "different exact stopped neutral refusal evidence")
        raw[leaf] = value
    records = json_records(raw["translate.stderr"])
    diagnostic = receipt["prior_diagnostic"]
    report = json.loads(raw["batch-diagnostics.json"])
    need(raw["translate.status"] == b"2\n" and records == [diagnostic] and
         diagnostic.get("code", "").startswith("typed-ir") and
         sha(raw["batch-diagnostics.json"]) == receipt["prior_batch_sha256"] and
         report["schema"] == "go2rust-typed-ir-diagnostics/v1" and report["scope"] == "reachable" and
         report["normal_failure"] == diagnostic,
         "different actual stopped neutral structured refusal")
    return receipt


def retained_neutral_runtime_mismatch(frozen, ref, key, original, module):
    # A digest-only oracle is allowed only for a previously executed
    # neutral case whose *both* actual Rust profiles built and ran but
    # did not match its actual native raw stream. The old independently
    # audited receipt and original source/module/member byte digests
    # remain explicit. The ordinary raw-byte oracle is unchanged.
    need(set(ref) == {"path","sha256","compiler_sha256","source","module","mapped",
                      "native_stdout","native_stderr","native_status","artifact_id","artifact_sha256"},
         "invalid prior neutral runtime-mismatch contract")
    digest = lambda s: isinstance(s,str) and re.fullmatch(r"[0-9a-f]{64}",s) is not None
    def member(row):
        need(isinstance(row,dict) and set(row)=={"bytes","sha256"} and
             type(row["bytes"]) is int and row["bytes"]>=0 and digest(row["sha256"]),
             "invalid retained actual member digest")
        return row["bytes"],row["sha256"]
    need(type(ref["artifact_id"]) is int and ref["artifact_id"]>0 and digest(ref["artifact_sha256"]) and
         digest(ref["sha256"]) and digest(ref["compiler_sha256"]) and sha(frozen)==ref["sha256"],
         "different independently retained neutral runtime receipt")
    need(member(ref["source"])==(len(original),sha(original)) and
         member(ref["module"])==(len(module),sha(module)),
         "different exact retained neutral source/module")
    native_out=member(ref["native_stdout"]);native_err=member(ref["native_stderr"]);native_status=member(ref["native_status"])
    need(native_out==(0,sha(b"")) and native_status==(2,sha(b"0\n")),
         "prior neutral native execution not successful")
    prior=json.loads(frozen)
    need(prior["schema"]==SCHEMA and prior["compiler_sha256"]==ref["compiler_sha256"] and
         prior["native_reexecution"] is False,"different prior actual neutral compiler scope")
    old,=[x for x in prior["cases"] if x["id"]==key]
    want={"exit":0,"stdout":native_out[1],"stderr":native_err[1]}
    mapped=member(ref["mapped"])
    need(mapped[0]>0 and old["source_sha256"]==ref["source"]["sha256"] and
         old["neutral"] is True and old["neutral_native_executed"] is True and
         old["native_reexecution"] is False and old["native"]==want and
         old["translation"]["exit"]==0 and old["status"]=="rust-build-or-run-failed" and
         old["mapped"]["sha256"]==mapped[1] and set(old["profiles"])=={"debug","release"},
         "different actual stopped neutral runtime case")
    for mode in ("debug","release"):
        r=old["profiles"][mode]
        need(r["build"]["exit"]==0 and r["run"]["exit"]==0 and r["run"]["stdout"]==native_out[1] and
             digest(r["run"]["stderr"]) and r["run"]["stderr"]!=native_err[1] and
             r["status"]=="runtime-mismatch",
             "prior actual Rust profile not a successful runtime stream mismatch")
    return {"native":want,"native_stderr_bytes":native_err[0],"mapped":ref["mapped"],
            "prior_profiles":old["profiles"],"prior_receipt_sha256":ref["sha256"],
            "prior_artifact_id":ref["artifact_id"],"prior_artifact_sha256":ref["artifact_sha256"]}


def required_original_pass(row, neutral):
    if "required_pass" not in row:
        return False
    need(row["required_pass"] is True and not neutral and "expected_refusal_detail" not in row,
         "required_pass must be true for an original success contract only")
    return True


def accepted_result(x):
    if x.get("required_pass") is True:
        profiles = x.get("profiles")
        native = x.get("native")
        return (not x.get("neutral") and "expected_refusal_detail" not in x and
                x.get("status") == "pass" and isinstance(native, dict) and native.get("exit") == 0 and
                isinstance(profiles, dict) and set(profiles) == {"debug", "release"} and
                all(isinstance(p, dict) and p.get("status") == "pass" and
                    isinstance(p.get("build"), dict) and p["build"].get("exit") == 0 and
                    p.get("run") == native for p in profiles.values()))
    if "expected_refusal_detail" in x:
        return (x["status"] == "structured-refusal" and
                x["expected_refusal_detail"] in x["diagnostic"]["detail"])
    if x["neutral"]:
        return x["status"] == "pass"
    return x["status"] in ("pass", "structured-refusal")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "manifest", "go", "cargo", "rustc", "out"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    cli, go, cargo, rustc = (x.resolve(strict=True) for x in (a.compiler, a.go, a.cargo, a.rustc))
    out = a.out.resolve()
    out.mkdir()
    selection = a.manifest.read_bytes()
    manifest = json.loads(selection)
    need(manifest["schema"] == SCHEMA and manifest["go"] == "go1.26.3" and
         manifest["target"] == "linux/amd64", "wrong retry profile")
    (out / "selection.json").write_bytes(selection)
    prior_record = manifest["prior_native"]
    prior_path = ROOT / prior_record["receipt_path"]
    need(prior_path.resolve(strict=True).is_relative_to(ROOT), "nonlocal retained receipt")
    prior_raw = prior_path.read_bytes()
    need(sha(prior_raw) == prior_record["receipt_sha256"], "wrong independently retained native receipt")
    (out / "retained-native.json").write_bytes(prior_raw)
    prior = json.loads(prior_raw)
    previous = {row["id"]: row for row in prior["cases"]}
    native_env = {k: v for k, v in os.environ.items()
                  if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    native_env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), native_env.get("PATH", ""))),
                      GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOOS="linux",
                      GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
                      GOMAXPROCS="2", GOTELEMETRY="off", GOEXPERIMENT="", GODEBUG="", GOFIPS140="off", GOCACHEPROG="", LC_ALL="C")
    empty, tools, cargo_home = out / "empty", out / "link-tools", out / "cargo-home"
    for x in (empty, tools, cargo_home):
        x.mkdir()
    for name in ("cc", "gcc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path:
            (tools / name).symlink_to(Path(path).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists() and
         shutil.which("go", path=str(tools)) is None, "not a Go-free Rust linker PATH")
    rust_env = {"PATH": str(tools), "HOME": str(empty), "CARGO_HOME": str(cargo_home),
                "RUSTC": str(rustc), "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
    run_env = {"PATH": "", "HOME": str(empty), "TZ": "UTC", "LC_ALL": "C"}

    def run(folder, label, cmd, *, cwd=out, env=native_env, timeout=180):
        r = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, timeout=timeout)
        for suffix, data in (("stdout", r.stdout), ("stderr", r.stderr),
                             ("status", f"{r.returncode}\n".encode())):
            (folder / (label + "." + suffix)).write_bytes(data)
        return r

    def streams(r):
        return {"exit": r.returncode, "stdout": sha(r.stdout), "stderr": sha(r.stderr)}

    gv = run(out, "go-version", [go, "version"])
    rv = run(out, "rustc-version", [rustc, "-Vv"])
    need(gv.returncode == rv.returncode == 0 and gv.stdout == b"go version go1.26.3 linux/amd64\n" and
         prior["go"] == gv.stdout.decode().strip() and b"\nrelease: 1.93.1\n" in rv.stdout and
         b"\nhost: x86_64-unknown-linux-gnu\n" in rv.stdout, "changed retained/native target")
    gr = run(out, "goroot", [go, "env", "GOROOT"])
    need(gr.returncode == 0, "missing actual Go SDK")
    sdk = Path(gr.stdout.decode().strip()).resolve(strict=True)
    need(sha((sdk / "LICENSE").read_bytes()) == manifest["license_sha256"], "wrong original attribution")
    compiler_source_pins = []
    for expected_pin in manifest.get("go_compiler_source_pins", []):
        rel = PurePosixPath(expected_pin["path"])
        need(not rel.is_absolute() and ".." not in rel.parts and rel.parts[:3] == ("src", "cmd", "compile"),
             "invalid pinned Go compiler source path")
        physical = sdk.joinpath(*rel.parts)
        need(physical.resolve(strict=True) == physical and physical.is_file(), "nonphysical compiler source pin")
        raw = physical.read_bytes()
        actual_pin = {"path": expected_pin["path"], "bytes": len(raw), "sha256": sha(raw), "git": git_blob(raw)}
        need(actual_pin == expected_pin, "different actual Go compiler conversion source: " + str(rel))
        compiler_source_pins.append(actual_pin)
    if compiler_source_pins:
        (out / "go-compiler-source-pins.json").write_text(json.dumps(compiler_source_pins, sort_keys=True, indent=2) + "\n")

    last_record = manifest["prior_candidate"]
    last_raw = (ROOT / last_record["path"]).read_bytes()
    need(sha(last_raw) == last_record["sha256"], "different actual measured earlier candidate receipt")
    (out / "retained-candidate.json").write_bytes(last_raw)
    last = json.loads(last_raw)
    results = []
    for row in manifest["cases"]:
        key = row["id"]
        need(re.fullmatch(r"[a-z0-9-]+", key) is not None, "invalid selected case")
        neutral = "neutral_source" in row
        must_pass = required_original_pass(row, neutral)
        stopped = None
        prior_neutral_refusal = None
        retained_mismatch = None
        case = out / key
        case.mkdir()
        src = case / "source"
        src.mkdir()
        module = f"module example.invalid/official-ordinary/{key}\n\ngo 1.26.3\n".encode()
        (src / "go.mod").write_bytes(module)
        if neutral:
            filename = "main.go"
            original = row["neutral_source"].encode()
            (src / filename).write_bytes(original)
            if "retained_neutral_runtime_mismatch" in row:
                need("retained_neutral" not in row and "expected_refusal_detail" not in row and "pointer_address_relations" not in row,
                     "digest oracle cannot combine with other neutral correction/refusal/relations")
                ref = row["retained_neutral_runtime_mismatch"]
                prior_path=(ROOT/ref["path"]).resolve(strict=True)
                need(prior_path.is_relative_to(ROOT), "nonlocal retained neutral runtime receipt")
                frozen=prior_path.read_bytes()
                retained_mismatch=retained_neutral_runtime_mismatch(frozen,ref,key,original,module)
                (case/"retained-neutral-runtime-mismatch.json").write_bytes(frozen)
                want=retained_mismatch["native"]
                expected_err=None
            elif "retained_neutral" in row:
                ref = row["retained_neutral"]
                frozen = (ROOT / ref["path"]).read_bytes()
                need(sha(frozen) == ref["sha256"], "different exact stopped neutral native receipt")
                stopped = json.loads(frozen)
                need(stopped["case"] == key, "different stopped neutral case")
                prior_neutral_refusal = retained_neutral_prior_refusal(stopped, ref)
                (case / "retained-neutral.json").write_bytes(frozen)
                data = stopped["rows"]
                for path, raw in (("source/main.go", original), ("source/go.mod", module)):
                    need((len(raw), sha(raw)) == (data[path]["bytes"], data[path]["sha256"]),
                         "different retained neutral source/module bytes")
                streams_raw = {}
                for leaf in ("native.stdout", "native.stderr", "native.status"):
                    r = data[leaf]
                    raw = base64.b64decode(r["base64"], validate=True)
                    need((len(raw), sha(raw)) == (r["bytes"], r["sha256"]), "different retained native stream bytes")
                    streams_raw[leaf] = raw
                    (case / ("retained-" + leaf)).write_bytes(raw)
                need(not streams_raw["native.stdout"] and streams_raw["native.status"] == b"0\n",
                     "retained neutral native execution not successful")
                expected_err = streams_raw["native.stderr"]
                want = {"exit": 0, "stdout": sha(b""), "stderr": sha(expected_err)}
            else:
                exe = case / "native"
                built = run(case, "native-build", [go, "build", "-p=2", "-trimpath", "-buildvcs=false",
                                                  "-mod=readonly", "-o", exe, "."], cwd=src)
                need(built.returncode == 0, "neutral original native Go build failed")
                actual = run(case, "native", [exe], cwd=empty, env=run_env, timeout=20)
                need(actual.returncode == 0 and not actual.stdout, "neutral original native execution failed")
                expected_err = actual.stderr
                want = streams(actual)
            previous_diagnostic = None
        else:
            need("retained_neutral_runtime_mismatch" not in row,"digest oracle requires a neutral source")
            original = pin(sdk, row["source"])
            filename = PurePosixPath(row["source"]["path"]).name
            need(original.startswith(b"// run\n"), "not original ordinary plain-run source")
            expected = row["output"]
            output_path = (sdk / row["source"]["path"]).with_suffix(".out")
            if expected is None:
                need(not output_path.exists(), "unexpected actual .out")
                expected_err = b""
            else:
                need(output_path == sdk / expected["path"], "different paired .out scope")
                expected_err = pin(sdk, expected)
                (case / "retained-native.out").write_bytes(expected_err)
            old = previous[key]
            want = {"exit": 0, "stdout": sha(b""), "stderr": sha(expected_err)}
            need(old["source_sha256"] == sha(original) and old["native"] == want and
                 old["status"] == "structured-compiler-refusal", "different exact retained original native source/streams")
            actual_last = last["original"] if "original" in last else next(x for x in last["cases"] if x["id"] == key)
            last_diagnostic = actual_last.get("diagnostic")
            if last_diagnostic is None:
                old_diagnostics = actual_last.get("diagnostics", [])
                need(len(old_diagnostics) == 1, "ambiguous prior measured refusal")
                last_diagnostic = old_diagnostics[0]
            need(actual_last["source_sha256"] == sha(original) and
                 actual_last.get("native_reference", actual_last.get("native")) == want and
                 actual_last["status"] in ("structured-refusal", "structured-compiler-refusal") and
                 last_diagnostic == last_record["diagnostic"],
                 "different earlier actual measured original refusal")
            previous_diagnostic = last_diagnostic
            (src / filename).write_bytes(original)
        pointer_relations = row.get("pointer_address_relations")
        if pointer_relations is not None:
            need(neutral and pointer_address_shape(expected_err) == pointer_relations,
                 "actual native pointer relation differs from authored invariant")
        dest = case / "generated"
        batch = case / "batch-diagnostics.json"
        tr = run(case, "translate", [cli, "translate", "--backend", "typed-ir", "--source", src,
                                    "--package", ".", "--out", dest, "--tests", "omit",
                                    "--postprocess", "none", "--diagnostics", batch,
                                    "--diagnostic-scope", "reachable"], cwd=src)
        rec = {"id": key, "source_sha256": sha(original), "native": want, "native_reexecution": False, "neutral": neutral,
               "neutral_native_executed": neutral and stopped is None and retained_mismatch is None, "retained_neutral_oracle": stopped is not None or retained_mismatch is not None,
               "prior_primary": previous_diagnostic, "translation": streams(tr),
               "comparison": ("exact-retained-native-stream-digests-and-status" if retained_mismatch is not None else
                              "implementation-specific-pointer-address-relations" if pointer_relations is not None else "exact-raw-streams-and-status")}
        if retained_mismatch is not None:
            rec["retained_neutral_runtime_mismatch"]=retained_mismatch
        if prior_neutral_refusal is not None:
            rec["retained_neutral_previous_refusal"] = prior_neutral_refusal
        if must_pass:
            rec["required_pass"] = True
        if pointer_relations is not None:
            rec["native_pointer_relations"] = pointer_address_shape(expected_err)
        if "expected_refusal_detail" in row:
            need(neutral, "only authored neutral scope control may expect refusal")
            rec["expected_refusal_detail"] = row["expected_refusal_detail"]
        results.append(rec)
        if tr.returncode:
            need(not dest.exists() and not dest.is_symlink(), "refusal published partial generated source")
            diagnostics = json_records(tr.stderr)
            if tr.returncode != 2 or len(diagnostics) != 1 or not batch.is_file():
                rec["status"] = "translation-failed"
            else:
                actual, = diagnostics
                raw_report = batch.read_bytes()
                report = json.loads(raw_report)
                need(report["schema"] == "go2rust-typed-ir-diagnostics/v1" and report["scope"] == "reachable" and
                     report["normal_failure"] == actual and actual.get("code", "").startswith("typed-ir"),
                     "invalid actual retained-retry diagnostic")
                rec.update({"status": "structured-refusal", "diagnostic": actual,
                            "same_primary_as_prior": actual == previous_diagnostic,
                            "batch_sha256": sha(raw_report)})
        else:
            need("expected_refusal_detail" not in row, "native-valid out-of-scope neutral unexpectedly admitted")
            need(not batch.exists() and not any(x.is_symlink() or x.suffix == ".go" for x in dest.rglob("*")),
                 "successful generated crate had failure report/Go source")
            cargo_manifest = tomllib.loads((dest / "Cargo.toml").read_text())
            cargo_lock = tomllib.loads((dest / "Cargo.lock").read_text())
            need(not any(cargo_manifest.get(k) for k in ("dependencies", "build-dependencies", "dev-dependencies", "target", "workspace")) and
                 len(cargo_lock.get("package", [])) == 1 and not cargo_lock["package"][0].get("dependencies") and
                 not (dest / "build.rs").exists() and not (dest / ".cargo").exists(), "unexpected generated build dependency/effect")
            # Canonical compiler output leaves only. Go-derived runtime
            # notices are actual attribution, not an executable input.
            notices = {"LICENSE-Go": manifest["license_sha256"],
                       "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}
            for leaf in dest.rglob("*"):
                if leaf.is_file():
                    rel = leaf.relative_to(dest)
                    if len(rel.parts) == 1:
                        allowed = leaf.name in ("Cargo.toml", "Cargo.lock", "rustfmt.toml", "LICENSE", *notices) or re.fullmatch(r"go2rust-[a-z0-9-]+\.json", leaf.name)
                        if leaf.name in notices:
                            need(sha(leaf.read_bytes()) == notices[leaf.name], "different canonical Go attribution: " + leaf.name)
                    else:
                        allowed = rel.parts[0] == "src" and leaf.suffix == ".rs"
                    need(allowed, "unexpected generated source leaf: " + str(rel))
            mapping = json.loads((dest / "go2rust-manifest.json").read_bytes())
            ir = json.loads((dest / "go2rust-typed-ir.json").read_bytes())
            mapped, = mapping["files"]
            want_rs = "src/go/" + filename.removesuffix(".go") + ".rs"
            need(mapping["backend"] == ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False and
                 mapped["go"] == filename and mapped["sha256"] == sha(original) and
                 mapped["rust"] == want_rs and mapped["role"] == "production", "wrong physical original mapping")
            rs = dest / want_rs
            if stopped is not None and prior_neutral_refusal is not None:
                rec["retained_neutral_regenerated_after_structured_refusal"] = True
            elif stopped is not None:
                previous_rust = stopped["rows"]["generated/src/go/main.rs"]
                previous_mapping = (previous_rust["bytes"], previous_rust["sha256"])
                actual_mapping = (len(rs.read_bytes()), sha(rs.read_bytes()))
                correction = row["retained_neutral"].get("regenerated_after_build_failure")
                if correction is None:
                    need(actual_mapping == previous_mapping,
                         "actual retranslated mapped Rust differs from stopped candidate")
                else:
                    # A real compiler correction is distinct from a harness-only
                    # replay. Keep the exact original native oracle and require
                    # proof of both prior failed Cargo builds, not a guessed
                    # reason or a permissive changed-source flag.
                    need(isinstance(correction, dict) and set(correction) == {"prior_mapped_sha256"} and
                         correction["prior_mapped_sha256"] == previous_rust["sha256"] and
                         previous_rust["bytes"] > 0 and actual_mapping != previous_mapping,
                         "different stopped mapping or no actual regenerated Rust correction")
                    for leaf, expected in (("translate.status", b"0\n"),
                                           ("debug-build.status", b"101\n"),
                                           ("release-build.status", b"101\n")):
                        stored_status = stopped["rows"][leaf]
                        raw_status = base64.b64decode(stored_status["base64"], validate=True)
                        need((len(raw_status), sha(raw_status)) ==
                             (stored_status["bytes"], stored_status["sha256"]) and raw_status == expected,
                             "different exact prior compiler/Cargo process status")
                    rec["retained_neutral_previous_mapping"] = {"bytes": previous_mapping[0],
                                                                  "sha256": previous_mapping[1]}
                    rec["retained_neutral_regenerated_after_build_failure"] = True
            if retained_mismatch is not None:
                need(sha(rs.read_bytes())!=retained_mismatch["mapped"]["sha256"],
                     "prior runtime mismatch requires a changed actual mapped compiler result")
            if neutral:
                need(all(marker.encode() in rs.read_bytes() for marker in row["required_markers"]), "missing actual generic feature emitter")
            profiles = {}
            rec["profiles"] = profiles
            rec["mapped"] = {"path": want_rs, "sha256": sha(rs.read_bytes())}
            for mode in ("debug", "release"):
                args = [cargo, "build", "--offline", "--locked", "--jobs", "1", "--message-format=json-render-diagnostics"]
                if mode == "release":
                    args.append("--release")
                built = run(case, mode + "-build", args, cwd=dest, env=rust_env)
                result = {"build": streams(built)}
                profiles[mode] = result
                if built.returncode:
                    result["status"] = "rust-build-failed"
                    continue
                found, = [x for x in json_records(built.stdout) if x.get("reason") == "compiler-artifact" and
                          x.get("executable") and x.get("target", {}).get("kind") == ["bin"]]
                exe = Path(found["executable"])
                need(found.get("fresh") is False and exe.parent == dest / "target" / mode and
                     found.get("manifest_path") == str(dest / "Cargo.toml") and exe.is_file() and
                     not exe.is_symlink(), "not actual fresh generated executable")
                crate = found["target"]["name"].replace("-", "_")
                linked, = [x for x in (exe.parent / "deps").iterdir()
                           if re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", x.name) and
                           x.is_file() and not x.is_symlink() and x.samefile(exe)]
                dep_path = linked.with_suffix(".d")
                need(dep_path.is_file() and not dep_path.is_symlink(), "missing actual executable dep-info")
                dep = dep_path.read_bytes()
                escaped = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
                rule, = [line[len(escaped):] for line in dep.decode().splitlines() if line.startswith(escaped)]
                deps = {(dest / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
                        for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rule)}
                need(rs.resolve() in deps, "actual mapped original absent from linked Rust dep-info")
                (case / (mode + "-actual-rustc.d")).write_bytes(dep)
                execution = run(case, mode, [exe], cwd=empty, env=run_env, timeout=20)
                if pointer_relations is not None:
                    norm = pointer_address_shape(execution.stderr)
                    matches = execution.returncode == 0 and not execution.stdout and norm == pointer_relations
                    result["pointer_address_relations"] = norm
                elif retained_mismatch is not None:
                    matches=(streams(execution)==want and len(execution.stdout)==0 and
                             len(execution.stderr)==retained_mismatch["native_stderr_bytes"])
                else:
                    matches = (execution.returncode, execution.stdout, execution.stderr) == (0, b"", expected_err)
                result.update({"run": streams(execution), "binary_sha256": sha(exe.read_bytes()),
                               "dep_info_sha256": sha(dep),
                               "status": "pass" if matches else "runtime-mismatch"})
            rec["status"] = "pass" if all(x["status"] == "pass" for x in profiles.values()) else "rust-build-or-run-failed"
        need((src / filename).read_bytes() == original and (src / "go.mod").read_bytes() == module, "original source modified")
        print(key, rec["status"], rec.get("diagnostic", ""))

    (out / "receipt.json").write_text(json.dumps({
        "schema": SCHEMA, "compiler_sha256": sha(cli.read_bytes()), "selection_sha256": sha(selection),
        "prior_native": prior_record, "prior_candidate": last_record, "native_reexecution": False, "cases": results,
        "go_compiler_source_pins": compiler_source_pins,
        "go": gv.stdout.decode().strip(), "rust": rv.stdout.decode(),
    }, sort_keys=True, indent=2) + "\n")
    return 0 if all(accepted_result(x) for x in results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
