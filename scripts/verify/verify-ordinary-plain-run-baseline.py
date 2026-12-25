#!/usr/bin/env python3
"""Run independently frozen ordinary Go SDK commands through actual typed IR.

A refusal, failed Rust build, or mismatch is recorded rather than substituted
with a different source. The selected command's original Go bytes remain
unchanged; the only authored input is its enclosing one-file Go module.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess

SCHEMA = "rusty-gopher-ordinary-plain-run-baseline/v1"


def digest(b):
    return hashlib.sha256(b).hexdigest()


def blob(b):
    return hashlib.sha1(b"blob " + str(len(b)).encode() + b"\0" + b).hexdigest()


def need(condition, message):
    if not condition:
        raise RuntimeError(message)


def pinned_file(root, row):
    p = PurePosixPath(row["path"])
    need(not p.is_absolute() and ".." not in p.parts and p.parts[0] == "test", "invalid official path")
    source = root.joinpath(*p.parts)
    need(source.resolve(strict=True) == source and source.is_file(), "nonphysical selected file")
    raw = source.read_bytes()
    need((len(raw), digest(raw), blob(raw)) == (row["bytes"], row["sha256"], row["git"]),
         "official input identity mismatch: " + row["path"])
    return raw


def streams(r):
    return {"exit": r.returncode, "stdout": digest(r.stdout), "stderr": digest(r.stderr)}


def records(raw):
    result = []
    for line in raw.splitlines():
        try:
            value = json.loads(line)
        except (ValueError, UnicodeError):
            continue
        if isinstance(value, dict):
            result.append(value)
    return result


def selected_root(raw, source, name):
    data = raw.decode("utf-8", "strict")
    decoder = json.JSONDecoder()
    packages = []
    n = 0
    while n < len(data):
        while n < len(data) and data[n].isspace():
            n += 1
        if n == len(data):
            break
        item, n = decoder.raw_decode(data, n)
        if not item.get("Standard") and not item.get("Goroot"):
            packages.append(item)
    need(len(packages) == 1, "unexpected nonstock source closure")
    p = packages[0]
    need(p["Name"] == "main" and p["GoFiles"] == [name] and Path(p["Dir"]) == source and
         p["Module"]["Main"] is True and Path(p["Module"]["Dir"]) == source and
         not any(p.get(k) for k in ("CgoFiles", "SFiles", "CFiles", "SysoFiles")),
         "actual selected native source differs from frozen command")
    return p["ImportPath"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for label in ("compiler", "manifest", "go", "cargo", "rustc", "out"):
        parser.add_argument("--" + label, type=Path, required=True)
    a = parser.parse_args()
    compiler, go, cargo, rustc = (p.resolve(strict=True) for p in (
        a.compiler, a.go, a.cargo, a.rustc))
    out = a.out.resolve()
    out.mkdir()
    manifest_bytes = a.manifest.read_bytes()
    manifest = json.loads(manifest_bytes)
    need(manifest["schema"] == SCHEMA and manifest["version"] == "go1.26.3" and
         manifest["platform"] == "linux/amd64" and manifest["upstream"] == "golang/go",
         "wrong ordinary baseline specification")
    need(1 <= len(manifest["cases"]) <= 10 and
         len({x["id"] for x in manifest["cases"]}) == len(manifest["cases"]) and
         len({x["path"] for x in manifest["cases"]}) == len(manifest["cases"]),
         "empty or duplicate case selection")
    (out / "selection.json").write_bytes(manifest_bytes)
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), env.get("PATH", ""))),
               GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOPROXY="off",
               GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="2", GOTELEMETRY="off",
               GOEXPERIMENT="", GODEBUG="", LC_ALL="C")
    runtime_home = out / "empty"
    runtime_home.mkdir()
    runenv = {"PATH": "", "HOME": str(runtime_home), "TZ": "UTC", "LC_ALL": "C"}

    def run(directory, label, args, *, cwd=out, e=env, timeout=180):
        r = subprocess.run(args, env=e, cwd=cwd, capture_output=True, timeout=timeout)
        for kind, data in (("stdout", r.stdout), ("stderr", r.stderr),
                           ("status", f"{r.returncode}\n".encode())):
            (directory / f"{label}.{kind}").write_bytes(data)
        return r

    go_version = run(out, "go-version", [go, "version"])
    rust_version = run(out, "rustc-version", [rustc, "-Vv"])
    need(go_version.returncode == rust_version.returncode == 0 and
         go_version.stdout == b"go version go1.26.3 linux/amd64\n" and
         b"\nrelease: 1.93.1\n" in rust_version.stdout and
         b"\nhost: x86_64-unknown-linux-gnu\n" in rust_version.stdout,
         "wrong actual toolchain")
    g = run(out, "goroot", [go, "env", "GOROOT"])
    need(g.returncode == 0, "could not determine actual GOROOT")
    goroot = Path(g.stdout.decode().strip()).resolve(strict=True)
    license_bytes = (goroot / "LICENSE").read_bytes()
    need(digest(license_bytes) == manifest["license_sha256"] and
         digest((goroot / "src/cmd/internal/testdir/testdir_test.go").read_bytes()) ==
         manifest["testdir_sha256"], "installed stock source profile differs")
    (out / "LICENSE-Go").write_bytes(license_bytes)
    # Verify every selected physical source and .out before any attempt.
    frozen = []
    for row in manifest["cases"]:
        need(re.fullmatch(r"[a-z0-9-]+", row["id"]) is not None and
             row["path"].endswith(".go"), "invalid frozen case")
        original = pinned_file(goroot, row)
        need(original.startswith(b"// run\n") and not re.search(rb"(?m)^//(?:go:build| \+build) ", original),
             "selected file does not have exact plain run recipe")
        expected = row["output"]
        out_path = (goroot / row["path"]).with_suffix(".out")
        if expected is None:
            need(not out_path.exists(), "expected upstream output unexpectedly present")
            want = b""
        else:
            need((goroot / expected["path"]) == out_path, "wrong paired .out")
            want = pinned_file(goroot, expected)
        frozen.append((row, original, want))

    # A physically Go-free Rust build PATH and clean Cargo home.
    tools, cargo_home = out / "link-tools", out / "cargo-home"
    tools.mkdir()
    cargo_home.mkdir()
    for name in ("cc", "gcc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        target = shutil.which(name, path="/usr/bin:/bin")
        if target:
            (tools / name).symlink_to(Path(target).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists() and
         shutil.which("go", path=str(tools)) is None, "wrong isolated linker PATH")
    rust_env = {"PATH": str(tools), "HOME": str(runtime_home), "CARGO_HOME": str(cargo_home),
                "RUSTC": str(rustc), "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0",
                "LC_ALL": "C"}
    results = []

    for row, original, expected in frozen:
        label = row["id"]
        case = out / label
        case.mkdir()
        source = case / "source"
        source.mkdir()
        filename = PurePosixPath(row["path"]).name
        (source / filename).write_bytes(original)
        module = f"module example.invalid/official-ordinary/{label}\n\ngo 1.26.3\n".encode()
        (source / "go.mod").write_bytes(module)
        if row["output"] is not None:
            (case / "original.out").write_bytes(expected)
        result = {"id": label, "upstream": row["path"], "source_sha256": digest(original), "profiles": {}}
        results.append(result)

        try:
            selected = run(case, "native-selected", [go, "list", "-deps", "-json", "-mod=readonly", "."], cwd=source)
            need(selected.returncode == 0, "native source selection failed")
            package = selected_root(selected.stdout, source, filename)
            exe = case / "native"
            build = run(case, "native-build", [go, "build", "-p=2", "-trimpath", "-buildvcs=false",
                                                "-mod=readonly", "-o", exe, "."], cwd=source)
            result["native_build"] = streams(build)
            need(build.returncode == 0, "native build failed")
            native = run(case, "native", [exe], cwd=runtime_home, e=runenv, timeout=20)
            result["native"] = streams(native)
            need(native.returncode == 0 and not (native.stdout and native.stderr) and
                 native.stdout + native.stderr == expected, "native stream differs from official .out")
            dest = case / "generated"
            report_path = case / "batch-diagnostics.json"
            # One actual translation invocation: the existing opt-in batch
            # diagnostics preserves the normal first error and collects
            # independently representable failing source functions.
            tr = run(case, "translate", [compiler, "translate", "--backend", "typed-ir", "--source", source,
                                         "--package", ".", "--out", dest, "--tests", "omit",
                                         "--postprocess", "none", "--diagnostics", report_path,
                                         "--diagnostic-scope", "reachable"], cwd=source)
            result["translation"] = streams(tr)
            diagnostics = records(tr.stderr)
            if tr.returncode:
                result["diagnostics"] = diagnostics
                need(not dest.exists() and not dest.is_symlink(), "non-atomic refusal")
                if (tr.returncode == 2 and len(diagnostics) == 1 and
                        isinstance(diagnostics[0].get("code"), str) and
                        diagnostics[0]["code"].startswith("typed-ir") and
                        isinstance(diagnostics[0].get("detail"), str) and diagnostics[0]["detail"]):
                    need(report_path.is_file() and not report_path.is_symlink(),
                         "structured refusal missing requested best-effort function report")
                    raw_report = report_path.read_bytes()
                    report = json.loads(raw_report)
                    need(report["schema"] == "go2rust-typed-ir-diagnostics/v1" and
                         report["scope"] == "reachable" and report["normal_failure"] == diagnostics[0],
                         "batch investigation changed original normal diagnosis")
                    result["batch_diagnostics"] = {"sha256": digest(raw_report),
                                                   "summary": report.get("summary"),
                                                   "global_failure": report.get("global_failure")}
                    result["status"] = "structured-compiler-refusal"
                    continue
                result["status"] = "translation-failed"
                continue

            need(not report_path.exists(), "successful ordinary translation unexpectedly emitted failure report")
            need(not dest.is_symlink() and not any(p.is_symlink() or p.suffix == ".go" for p in dest.rglob("*")),
                 "generated crate contains source/symlink")
            mapping = json.loads((dest / "go2rust-manifest.json").read_bytes())
            ir = json.loads((dest / "go2rust-typed-ir.json").read_bytes())
            need(mapping["schema"] == "go2rust-manifest/v1" and mapping["backend"] == "typed-ir" and
                 ir["schema"] == "go2rust-typed-ir/v1" and ir["backend"] == "typed-ir" and
                 ir["legacy_fallback"] is False and ir["files"] == ir["packages"] == 1,
                 "not the actual ordinary typed IR command")
            mapped, = mapping["files"]
            want_rs = "src/go/" + filename.removesuffix(".go") + ".rs"
            need(mapped["go"] == filename and mapped["sha256"] == digest(original) and
                 mapped["package"] == package and mapped["role"] == "production" and mapped["rust"] == want_rs,
                 "missing actual original source mapping")
            rs = dest / want_rs
            need(rs.is_file(), "mapped source is missing")
            result["mapped"] = {"path": want_rs, "sha256": digest(rs.read_bytes())}

            for profile in ("debug", "release"):
                args = [cargo, "build", "--locked", "--offline", "--jobs", "1", "--message-format=json-render-diagnostics"]
                if profile == "release":
                    args.append("--release")
                compiled = run(case, profile + "-build", args, cwd=dest, e=rust_env)
                r = {"build": streams(compiled)}
                result["profiles"][profile] = r
                if compiled.returncode:
                    r["status"] = "rust-build-failed"
                    continue
                binaries = [x for x in records(compiled.stdout) if x.get("reason") == "compiler-artifact" and
                            x.get("executable") and x.get("target", {}).get("kind") == ["bin"]]
                actual, = binaries
                binary = Path(actual["executable"])
                need(actual.get("fresh") is False and binary.parent == dest / "target" / profile and
                     actual.get("manifest_path") == str(dest / "Cargo.toml") and binary.is_file() and
                     not binary.is_symlink(), "not actual newly compiled generated binary")
                crate_name = actual["target"]["name"].replace("-", "_")
                links = [p for p in (binary.parent / "deps").iterdir()
                         if re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", p.name) and
                         p.is_file() and not p.is_symlink() and p.samefile(binary)]
                linked, = links
                dep_path = linked.with_suffix(".d")
                need(dep_path.is_file() and not dep_path.is_symlink(), "missing exact linked rustc dep-info")
                dep = dep_path.read_bytes()
                target_rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
                rules = [line[len(target_rule):] for line in dep.decode("utf-8", "strict").splitlines()
                         if line.startswith(target_rule)]
                need(len(rules) == 1, "missing unique exact rustc executable dependency rule")
                dependencies = {(dest / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
                                for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rules[0])}
                need(rs.resolve() in dependencies, "missing compiled original mapped dependency")
                (case / (profile + "-rustc-dependencies.d")).write_bytes(dep)
                executed = run(case, profile, [binary], cwd=runtime_home, e=runenv, timeout=20)
                r.update({"binary_sha256": digest(binary.read_bytes()), "dependencies_sha256": digest(dep),
                          "run": streams(executed),
                          "status": "pass" if (executed.returncode, executed.stdout, executed.stderr) ==
                                    (native.returncode, native.stdout, native.stderr) else "runtime-mismatch"})
            result["status"] = ("pass" if all(x["status"] == "pass" for x in result["profiles"].values()) else
                                "rust-build-or-runtime-failed")
        except (RuntimeError, OSError, ValueError, KeyError, subprocess.TimeoutExpired) as ex:
            result["status"] = "runner-or-native-failed"
            result["error"] = str(ex)
        finally:
            need((source / filename).read_bytes() == original and (source / "go.mod").read_bytes() == module,
                 "original source or surrounding module was modified")

    receipt = {"schema": SCHEMA, "compiler_sha256": digest(compiler.read_bytes()),
               "manifest_sha256": digest(manifest_bytes), "go": go_version.stdout.decode().strip(),
               "rust": rust_version.stdout.decode(), "cases": results}
    (out / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    for row in results:
        print(row["id"], row["status"], json.dumps(row.get("diagnostics", [])))
    # A recognized refusal is a measured result, not a compiler parity claim.
    # Other failures stay non-green but the entire actual cohort is retained.
    return 0 if all(r["status"] in ("pass", "structured-compiler-refusal") for r in results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
