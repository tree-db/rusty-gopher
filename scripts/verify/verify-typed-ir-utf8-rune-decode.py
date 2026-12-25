#!/usr/bin/env python3
"""Actual pinned Linux first-rune parity and two unchanged original retries.

The prior frozen #909 native evidence for utf.go and stringrange.go is
authenticated once, independently retained, and not executed again here.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import time

ROOT = Path(__file__).resolve().parents[2]
SDK = "2dc996f71b0ebafb77e64433e58333e049488a3c"
SOURCE = "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"
RANGE = "08e09814d245742077592fe53a434a630c3067273fa88321f893627dfad81a6f"
LICENSE = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
PRIOR_ARTIFACT = "2d9b4ce4a4a3d0915f1b32cd6e814f5beb54d3a4b4fb1ee24b3aa5b877406571"
PRIOR_RECEIPT = "254e1d66159b06d8aca6fc79d572e307d4c2ef22e93f30b87784a65cb7b5391a"
ORIGINALS = {
    "utf": ("utf.go", 1219, "9195b0299fbe5c193c2c03c536dff233d33e4e6b675b9f3d2bde4f2e3a35627c"),
    "stringrange": ("stringrange.go", 1500, "ebe1011163fe02ff2cc1bebc298b3edbff807b28bee2d508d7426d734d0b79a4"),
}
PREFIX = b"""65533 0 65533 0
65533 0 65533 0
0 1 0 1
90 1 90 1
233 2 233 2
26085 3 26085 3
128578 4 128578 4
1114111 4 1114111 4
65533 3 65533 3
65533 1 65533 1
65533 1 65533 1
65533 1 65533 1
65533 1 65533 1
65533 1 65533 1
"""
SUFFIX = b"""26085 3 26085 3
65533 1 65533 1
65533 1 65533 1
1
0
false 2
"""


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def need(ok, message):
    if not ok:
        raise RuntimeError(message)


def run_json(raw):
    out = []
    for line in raw.splitlines():
        try:
            x = json.loads(line)
        except (ValueError, UnicodeError):
            continue
        if isinstance(x, dict):
            out.append(x)
    return out


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "go", "cargo", "rustc", "out"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    cli, go, cargo, rustc = (x.resolve(strict=True) for x in (a.compiler, a.go, a.cargo, a.rustc))
    out = a.out.resolve()
    out.mkdir()
    env = {k: v for k, v in os.environ.items() if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), env.get("PATH", ""))),
               GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2",
               GOTELEMETRY="off", GOEXPERIMENT="", GODEBUG="", LC_ALL="C")
    empty = out / "empty"
    empty.mkdir()
    runenv = {"PATH": "", "HOME": str(empty), "LC_ALL": "C", "TZ": "UTC"}

    def run(folder, label, args, cwd=out, e=env, timeout=180, expect=None):
        begin = time.perf_counter()
        result = subprocess.run(args, cwd=cwd, env=e, timeout=timeout, capture_output=True)
        elapsed = time.perf_counter() - begin
        for kind, data in (("stdout", result.stdout), ("stderr", result.stderr),
                           ("status", f"{result.returncode}\n".encode()),
                           ("seconds", f"{elapsed:.6f}\n".encode())):
            (folder / f"{label}.{kind}").write_bytes(data)
        if expect is not None:
            need(result.returncode == expect, label + ": different actual exit")
        return result

    def streams(r):
        return {"exit": r.returncode, "stdout": sha(r.stdout), "stderr": sha(r.stderr)}

    gv = run(out, "go-version", [go, "version"], expect=0)
    rv = run(out, "rustc-version", [rustc, "-Vv"], expect=0)
    need(gv.stdout == b"go version go1.26.3 linux/amd64\n" and
         b"\nrelease: 1.93.1\n" in rv.stdout and b"\nhost: x86_64-unknown-linux-gnu\n" in rv.stdout,
         "wrong actual pinned Go/Rust toolchain")
    g = run(out, "goroot", [go, "env", "GOROOT"], expect=0)
    sdk = Path(g.stdout.decode().strip()).resolve(strict=True)
    need(sha((sdk / "src/unicode/utf8/utf8.go").read_bytes()) == SOURCE and
         sha((sdk / "src/runtime/utf8.go").read_bytes()) == RANGE and
         sha((sdk / "LICENSE").read_bytes()) == LICENSE, "changed selected stock/source receipt")
    provider = json.loads(run(out, "stock-selected", [go, "list", "-json", "-compiled",
                         "-export", "unicode/utf8"], expect=0).stdout)
    need(provider["GoFiles"] == provider["CompiledGoFiles"] == ["utf8.go"] and not provider.get("Imports"),
         "changed unicode/utf8 selected closure")
    prior_raw = (ROOT / "testdata/typed_ir/utf8-rune-decode/retained-909-native.json").read_bytes()
    need(sha(prior_raw) == PRIOR_RECEIPT, "wrong previously audited original native receipt")
    (out / "retained-909-native.json").write_bytes(prior_raw)
    prior = json.loads(prior_raw)
    need(prior["go"] == gv.stdout.decode().strip(), "retained native Go profile differs")
    previous = {r["id"]: r for r in prior["cases"]}
    empty_stream = {"exit": 0, "stdout": sha(b""), "stderr": sha(b"")}
    for case, (_, _, digest) in ORIGINALS.items():
        old = previous[case]
        need(old["source_sha256"] == digest and old["status"] == "structured-compiler-refusal" and
             old["native"] == empty_stream, "retained original source/native mismatch")
        need(old["diagnostics"][0]["detail"] ==
             "unicode/utf8 provider only supports direct canonical ValidString and RuneCountInString calls",
             "retained original measured provider blocker differs")

    tools, cargo_home = out / "rust-link-tools", out / "cargo-home"
    tools.mkdir()
    cargo_home.mkdir()
    for name in ("cc", "gcc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        link = shutil.which(name, path="/usr/bin:/bin")
        if link:
            (tools / name).symlink_to(Path(link).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists() and
         shutil.which("go", path=str(tools)) is None, "Go-free linker tools not isolated")
    rustenv = {"HOME": str(empty), "PATH": str(tools), "CARGO_HOME": str(cargo_home),
               "RUSTC": str(rustc), "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}

    def translate(folder, source, with_diagnostics=False):
        dest = folder / "generated"
        args = [cli, "translate", "--backend", "typed-ir", "--source", source, "--package", ".",
                "--out", dest, "--tests", "omit", "--postprocess", "none"]
        if with_diagnostics:
            args += ["--diagnostics", folder / "batch-diagnostics.json", "--diagnostic-scope", "reachable"]
        result = run(folder, "translate", args, cwd=source)
        if result.returncode:
            need(not dest.exists() and not dest.is_symlink(), "translation refusal published partial crate")
        return dest, result

    def rust(folder, dest, filename, source_sha, want_out, want_err, require_runtime):
        manifest = json.loads((dest / "go2rust-manifest.json").read_bytes())
        ir = json.loads((dest / "go2rust-typed-ir.json").read_bytes())
        need(manifest["backend"] == ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False,
             "candidate not actual ordinary typed IR")
        mapped, = manifest["files"]
        rs = dest / ("src/go/" + filename.removesuffix(".go") + ".rs")
        need(mapped["go"] == filename and mapped["sha256"] == source_sha and
             mapped["rust"] == rs.relative_to(dest).as_posix() and rs.is_file(),
             "actual original Go-to-Rust source mapping differs")
        need(not any(x.is_symlink() or x.suffix == ".go" for x in dest.rglob("*")), "generated source not Go-free")
        if require_runtime:
            generated = rs.read_bytes()
            need(all(x in generated for x in (b"crate::go_native_utf8_string::decode_string(",
                                               b"crate::go_native_utf8_string::decode_bytes(")),
                 "new canonical providers absent from actual emitted caller")
        result = {}
        for mode in ("debug", "release"):
            args = [cargo, "build", "--offline", "--locked", "--jobs", "1", "--message-format=json-render-diagnostics"]
            if mode == "release":
                args.append("--release")
            build = run(folder, mode + "-build", args, cwd=dest, e=rustenv)
            row = {"build": streams(build)}
            result[mode] = row
            if build.returncode:
                row["status"] = "rust-build-failed"
                continue
            actual, = [x for x in run_json(build.stdout)
                       if x.get("reason") == "compiler-artifact" and x.get("executable") and
                       x.get("target", {}).get("kind") == ["bin"]]
            binary = Path(actual["executable"])
            need(actual.get("fresh") is False and binary.parent == dest / "target" / mode and
                 actual.get("manifest_path") == str(dest / "Cargo.toml") and binary.is_file() and
                 not binary.is_symlink(), "not exact fresh candidate Rust binary")
            crate_name = actual["target"]["name"].replace("-", "_")
            linked, = [x for x in (binary.parent / "deps").iterdir()
                       if re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", x.name) and
                       x.is_file() and not x.is_symlink() and x.samefile(binary)]
            dep_file = linked.with_suffix(".d")
            need(dep_file.is_file() and not dep_file.is_symlink(), "missing exact rustc dep-info")
            dep = dep_file.read_bytes()
            escaped = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
            rule, = [line[len(escaped):] for line in dep.decode().splitlines() if line.startswith(escaped)]
            deps = {(dest / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
                    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rule)}
            want = [rs]
            if require_runtime:
                want += [dest / "src/go_native_utf8_string.rs", dest / "src/go_string_range.rs", dest / "src/go_memory.rs"]
            need(all(x.resolve() in deps for x in want), "linked mapped/provider/runtime source missing")
            (folder / (mode + "-actual-rustc.d")).write_bytes(dep)
            execution = run(folder, mode, [binary], cwd=empty, e=runenv, timeout=30)
            row.update({"run": streams(execution), "binary_sha256": sha(binary.read_bytes()),
                        "dep_info_sha256": sha(dep),
                        "status": "pass" if (execution.returncode, execution.stdout, execution.stderr) ==
                                  (0, want_out, want_err) else "runtime-mismatch"})
        return result

    neutral = out / "neutral"
    neutral.mkdir()
    source = neutral / "source"
    source.mkdir()
    for name in ("main.go", "go.mod"):
        (source / name).write_bytes((ROOT / "testdata/typed_ir/utf8-rune-decode" / name).read_bytes())
    source_raw = (source / "main.go").read_bytes()
    module_raw = (source / "go.mod").read_bytes()
    native = neutral / "native"
    run(neutral, "native-build", [go, "build", "-p=2", "-mod=readonly", "-trimpath",
                                  "-buildvcs=false", "-o", native, "."], cwd=source, expect=0)
    oracle = run(neutral, "native", [native], cwd=empty, e=runenv, expect=0, timeout=30)
    need(not oracle.stdout and oracle.stderr.startswith(PREFIX) and oracle.stderr.endswith(SUFFIX) and
         len(oracle.stderr.splitlines()) == 65556, "neutral actual native domain/output differs")
    dest, translated = translate(neutral, source)
    need(translated.returncode == 0, "actual neutral canonical decode refused")
    profiles = rust(neutral, dest, "main.go", sha(source_raw), oracle.stdout, oracle.stderr, True)
    need(all(v["status"] == "pass" for v in profiles.values()), "neutral generated Rust mismatch")
    need((source / "main.go").read_bytes() == source_raw and (source / "go.mod").read_bytes() == module_raw,
         "neutral source modified")

    # Adjacent canonical UTF-8 API remains outside the exact provider roster.
    control = out / "adjacent"
    control.mkdir()
    csrc = control / "source"
    csrc.mkdir()
    ctrl = b'package main\nimport u "unicode/utf8"\nfunc main(){r,n:=u.DecodeLastRuneInString("a\xc3\xa9");println(r,n)}\n'
    (csrc / "main.go").write_bytes(ctrl)
    (csrc / "go.mod").write_bytes(module_raw)
    exe = control / "native"
    run(control, "native-build", [go, "build", "-p=2", "-o", exe, "."], cwd=csrc, expect=0)
    previous_control = run(control, "native", [exe], cwd=empty, e=runenv, expect=0)
    need(previous_control.stdout == b"" and previous_control.stderr == b"233 2\n", "adjacent native control differs")
    _, refused = translate(control, csrc)
    need(refused.returncode == 2 and not refused.stdout and
         b"unicode/utf8 provider only supports direct canonical" in refused.stderr,
         "adjacent canonical API was unexpectedly admitted")

    original_results = {}
    for label, (filename, size, source_digest) in ORIGINALS.items():
        folder = out / label
        folder.mkdir()
        src = folder / "source"
        src.mkdir()
        original_path = sdk / "test" / filename
        raw = original_path.read_bytes()
        need((len(raw), sha(raw)) == (size, source_digest) and raw.startswith(b"// run\n") and
             not original_path.with_suffix(".out").exists(), "actual original source differs")
        (src / filename).write_bytes(raw)
        (src / "go.mod").write_bytes(f"module example.invalid/official-ordinary/{label}\n\ngo 1.26.3\n".encode())
        prior_native = previous[label]["native"]
        dest, candidate = translate(folder, src, with_diagnostics=True)
        row = {"native_reference": prior_native, "native_reexecuted": False,
               "translation": streams(candidate), "source_sha256": sha(raw)}
        original_results[label] = row
        if candidate.returncode:
            diagnostic, = run_json(candidate.stderr)
            data = (folder / "batch-diagnostics.json").read_bytes()
            report = json.loads(data)
            need(candidate.returncode == 2 and diagnostic.get("code", "").startswith("typed-ir") and
                 report["schema"] == "go2rust-typed-ir-diagnostics/v1" and report["normal_failure"] == diagnostic and
                 report["scope"] == "reachable" and
                 "unicode/utf8 provider only supports direct canonical" not in diagnostic["detail"],
                 "original remained at measured provider boundary or returned invalid diagnosis")
            row.update({"status": "next-structured-compiler-refusal",
                        "diagnostic": diagnostic, "batch_report_sha256": sha(data)})
        else:
            need(not (folder / "batch-diagnostics.json").exists(), "success emitted failure report")
            built = rust(folder, dest, filename, source_digest, b"", b"", False)
            row["profiles"] = built
            row["status"] = "pass" if all(x["status"] == "pass" for x in built.values()) else "rust-build-or-run-failed"
        need((src / filename).read_bytes() == raw, "original changed")
        print(label, row["status"], row.get("diagnostic", ""))

    (out / "receipt.json").write_text(json.dumps({
        "scope": "canonical first-rune string/read-only byte slice API; existing checked static startup",
        "sdk_commit": SDK, "compiler_sha256": sha(cli.read_bytes()),
        "stock_source_sha256": SOURCE, "runtime_decoder_sha256": RANGE,
        "neutral": {"native": streams(oracle), "profiles": profiles, "byte_pairs": 65536,
                    "source_sha256": sha(source_raw), "adjacent_api_refused": True},
        "originals": original_results,
        "prior_native_reference": {"pr": 909, "run": 51769400185, "artifact": 17842521729,
                                   "artifact_sha256": PRIOR_ARTIFACT, "receipt_sha256": PRIOR_RECEIPT},
        "go": gv.stdout.decode().strip(), "rust": rv.stdout.decode(),
    }, sort_keys=True, indent=2) + "\n")
    need(all(x["status"] in ("next-structured-compiler-refusal", "pass") for x in original_results.values()),
         "original Rust candidate build/output failed; retained actual evidence")
    print("Actual native/Go-free Rust first-rune parity: 65,536 pairs plus boundaries and live byte windows.")


if __name__ == "__main__":
    main()
