#!/usr/bin/env python3
"""Ordinary checked process exit and inherited stream output: exact Linux status/streams and actual startup owners."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tomllib

ROOT = Path(__file__).resolve().parents[2]
RETAINED = "254e1d66159b06d8aca6fc79d572e307d4c2ef22e93f30b87784a65cb7b5391a"
RETAINED_911 = "b7ac25019342ce7747324e84a173dc312cbe3d358ac9802af570ee653bd6af37"
ORIGINAL = "ebe1011163fe02ff2cc1bebc298b3edbff807b28bee2d508d7426d734d0b79a4"
POSITIVE = {
    "dynamic-deferred": (r'''package main
import ("fmt"; "os")
func done(){ fmt.Println("deferred") }
func status() int { fmt.Println("argument"); return 73 }
func main(){ defer done(); fmt.Println("before"); println("raw\xff"); os.Exit(status()); fmt.Println("after") }
''', 73, b"before\nargument\n", b"raw\xff\n"),
    "zero": ('''package main
import ("fmt"; "os")
func main(){ fmt.Println("zero"); os.Exit(0); fmt.Println("after") }
''', 0, b"zero\n", b""),
    "negative": ('''package main
import ("fmt"; "os")
func main(){ fmt.Println("negative"); os.Exit(-1) }
''', 255, b"negative\n", b""),
    "wide": ('''package main
import ("fmt"; "os")
func main(){ fmt.Println("wide"); os.Exit(int(1<<32)+5) }
''', 5, b"wide\n", b""),
    "normal-return": ('''package main
import ("fmt"; "os")
func done(){ fmt.Println("deferred") }
func choose(stop bool){ if stop { os.Exit(9) }; fmt.Println("continued") }
func main(){ defer done(); fmt.Println("before"); choose(false) }
''', 0, b"before\ncontinued\ndeferred\n", b""),
    "os-only": ('''package main
import "os"
func main(){ os.Exit(3) }
''', 3, b"", b""),
    "os-only-deferred": ('''package main
import "os"
func deferred(){println("deferred")}
func main(){defer deferred();println("before");os.Exit(3)}
''', 3, b"", b"before\n"),
    "inherited-stderr-exit": (r'''package main
import("fmt";"os")
func main(){fmt.Printf("before:%d\n",7);fmt.Fprintf(os.Stderr,"problem:%s\n","message");os.Exit(3)}
''', 3, b"before:7\n", b"problem:message\n"),
    "inherited-both-no-newline": (r'''package main
import("fmt";"os")
func main(){fmt.Fprintf(os.Stdout,"left:%d",7);fmt.Fprintf(os.Stderr,"right:%s","λ");fmt.Fprintf(os.Stdout,"!\n");os.Exit(5)}
''', 5, b"left:7!\n", "right:λ".encode()),
    "inherited-return": ('''package main
import("fmt";"os")
func main(){fmt.Fprintf(os.Stderr,"%s","without newline");fmt.Fprintf(os.Stdout,"%d",9)}
''', 0, b"9", b"without newline"),
}
PROCESS_NEW = {"os-only":"direct","os-only-deferred":"direct","inherited-stderr-exit":"streams",
               "inherited-both-no-newline":"streams","inherited-return":"streams-return"}
NEGATIVE = {
    "blank-fmt": ('''package main
import (_ "fmt"; "os")
func main(){ os.Exit(5) }
''', 5, b"ordinary os.Exit requires"),
    "other-os": ('''package main
import ("fmt"; "os")
func main(){ fmt.Println(os.Getpid()); os.Exit(4) }
''', 4, b"ordinary os.Exit cannot admit any other checked os source observation"),
    "retained-exit": ('''package main
import ("fmt"; "os")
func main(){ f := os.Exit; fmt.Println("before"); f(3) }
''', 3, b"ordinary os.Exit cannot admit any other checked os source observation"),
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def records(raw):
    out = []
    for line in raw.splitlines():
        try:
            obj = json.loads(line)
        except (ValueError, UnicodeError):
            continue
        if isinstance(obj, dict):
            out.append(obj)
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
               GOTELEMETRY="off", GOEXPERIMENT="", GODEBUG="", GOFIPS140="off", GOCACHEPROG="", LC_ALL="C")
    empty, tools, home = out / "empty", out / "link-tools", out / "cargo-home"
    for x in (empty, tools, home):
        x.mkdir()
    for name in ("cc", "gcc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path:
            (tools / name).symlink_to(Path(path).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists() and
         shutil.which("go", path=str(tools)) is None, "not an isolated Go-free Rust build path")
    rust_env = {"HOME": str(empty), "PATH": str(tools), "CARGO_HOME": str(home),
                "RUSTC": str(rustc), "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
    run_env = {"HOME": str(empty), "PATH": "", "TZ": "UTC", "LC_ALL": "C"}

    def run(folder, label, args, *, cwd=out, e=env, timeout=180, expect=None):
        r = subprocess.run(args, cwd=cwd, env=e, capture_output=True, timeout=timeout)
        for suffix, data in (("stdout", r.stdout), ("stderr", r.stderr),
                             ("status", f"{r.returncode}\n".encode())):
            (folder / (label + "." + suffix)).write_bytes(data)
        if expect is not None:
            need(r.returncode == expect, label + ": unexpected native/candidate exit")
        return r

    def streams(r):
        return {"exit": r.returncode, "stdout": sha(r.stdout), "stderr": sha(r.stderr)}

    gv = run(out, "go-version", [go, "version"], expect=0)
    rv = run(out, "rustc-version", [rustc, "-Vv"], expect=0)
    need(gv.stdout == b"go version go1.26.3 linux/amd64\n" and
         b"\nrelease: 1.93.1\n" in rv.stdout and b"\nhost: x86_64-unknown-linux-gnu\n" in rv.stdout,
         "different pinned actual Go/Rust")
    gr = run(out, "goroot", [go, "env", "GOROOT"], expect=0)
    sdk = Path(gr.stdout.decode().strip()).resolve(strict=True)
    prior_raw = (ROOT / "testdata/typed_ir/utf8-rune-decode/retained-909-native.json").read_bytes()
    need(sha(prior_raw) == RETAINED, "different retained native original receipt")
    (out / "retained-909-native.json").write_bytes(prior_raw)
    prior = json.loads(prior_raw)
    prev, = [x for x in prior["cases"] if x["id"] == "stringrange"]
    need(prior["go"] == gv.stdout.decode().strip() and prev["source_sha256"] == ORIGINAL and
         prev["native"] == {"exit": 0, "stdout": sha(b""), "stderr": sha(b"")},
         "different original native streams/source")

    prior_911_raw = (ROOT / "testdata/typed_ir/process-exit/retained-911.json").read_bytes()
    need(sha(prior_911_raw) == RETAINED_911, "different retained first retry receipt")
    prior_911 = json.loads(prior_911_raw)["originals"]["stringrange"]
    need(prior_911["source_sha256"] == ORIGINAL and prior_911["native_reference"] == prev["native"] and
         prior_911["diagnostic"]["detail"] == "typed-ir external package initialization not yet lowered: os",
         "different measured prior os startup refusal")
    (out / "retained-911.json").write_bytes(prior_911_raw)

    def write_case(label, text, module_name=None):
        folder = out / label
        folder.mkdir()
        source = folder / "source"
        source.mkdir()
        raw = text.encode() if isinstance(text, str) else text
        (source / "main.go").write_bytes(raw)
        (source / "go.mod").write_text(f"module {module_name or 'example.invalid/process-exit/' + label}\n\ngo 1.26.3\n")
        return folder, source, raw

    def native(folder, source, status):
        exe = folder / "native"
        run(folder, "native-build", [go, "build", "-p=2", "-trimpath", "-buildvcs=false",
                                      "-mod=readonly", "-o", exe, "."], cwd=source, expect=0)
        return run(folder, "native", [exe], cwd=empty, e=run_env, expect=status)

    def translate(folder, source, batch=False):
        dest = folder / "generated"
        cmd = [cli, "translate", "--backend", "typed-ir", "--source", source, "--package", ".",
               "--out", dest, "--tests", "omit", "--postprocess", "none"]
        if batch:
            cmd += ["--diagnostics", folder / "batch-diagnostics.json", "--diagnostic-scope", "reachable"]
        result = run(folder, "translate", cmd, cwd=source)
        if result.returncode:
            need(not dest.exists() and not dest.is_symlink(), "refusal published partial project")
        return dest, result

    def compare_rust(folder, dest, filename, raw, expected, need_exit, kind=None, additional=None):
        mapping = json.loads((dest / "go2rust-manifest.json").read_bytes())
        ir = json.loads((dest / "go2rust-typed-ir.json").read_bytes())
        expected_source = {filename: raw, **(additional or {})}
        rows = {r["go"]:r for r in mapping["files"]}
        need(mapping["backend"] == ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False and
             len(rows) == len(mapping["files"]) and set(rows) == set(expected_source), "wrong actual generated source roster")
        counterparts = set()
        for name, data in expected_source.items():
            item = rows[name]
            rel = Path(item["rust"])
            path = dest / rel
            need(not rel.is_absolute() and ".." not in rel.parts and rel.parts[0]=="src" and rel.suffix==".rs" and
                 item["sha256"]==sha(data) and path.is_file() and not path.is_symlink(), "wrong actual generated source mapping")
            counterparts.add(path.resolve())
        need(len(counterparts)==len(expected_source), "duplicate original generated source counterpart")
        row = rows[filename]
        rs = dest / row["rust"]
        if additional is None:
            need(row["rust"] == "src/go/" + filename.removesuffix(".go") + ".rs", "different one-file counterpart path")
        need(not any(x.is_symlink() or x.suffix == ".go" for x in dest.rglob("*")), "generated Rust not Go-free")
        cargo_manifest = tomllib.loads((dest / "Cargo.toml").read_text())
        cargo_lock = tomllib.loads((dest / "Cargo.lock").read_text())
        need(not any(cargo_manifest.get(k) for k in ("dependencies", "build-dependencies", "dev-dependencies", "target", "workspace")) and
             len(cargo_lock.get("package", [])) == 1 and not cargo_lock["package"][0].get("dependencies") and
             not (dest / "build.rs").exists() and not (dest / ".cargo").exists(), "unexpected generated build dependency/effect")
        if kind is not None:
            receipt = json.loads((dest / "go2rust-stock-process-exit.json").read_bytes())
            operations = (["os.Exit(int)"] if need_exit else []) + (["fmt.Fprintf(inherited standard stream)"] if kind.startswith("streams") else [])
            need(receipt["schema"] == "go2rust-ordinary-process/v3" and receipt["operations"] == operations and
                 receipt["supported_process_scope"] and row["package"] in receipt["owners"] and
                 receipt["test_coverage_and_race_hooks"] == "absent_in_selected_ordinary_profile" and
                 re.fullmatch(r"[0-9a-f]{64}", receipt["selected_source_hook_census_sha256"]) and
                 bool(receipt["independent_os_owners"]) == (kind == "direct") and
                 bool(receipt["inherited_stream_owners"]) == kind.startswith("streams") and
                 (not need_exit or receipt["exit_status"]=="linux_amd64_int32_process_exit") and
                 (b"::std::process::exit(__rg_exit_status)" in rs.read_bytes()) == need_exit,
                 "wrong bounded inherited process receipt/emitter")
        elif need_exit:
            receipt = json.loads((dest / "go2rust-stock-process-exit.json").read_bytes())
            need(receipt["schema"] == "go2rust-ordinary-process-exit/v1" and
                 receipt["operation"] == "os.Exit(int)" and
                 receipt["startup"] == "existing_admitted_direct_fmt_to_os_edge_redundant" and
                 receipt["test_coverage_and_race_hooks"] == "absent_in_selected_ordinary_profile" and
                 receipt["exit_status"] == "linux_amd64_int32_process_exit" and
                 re.fullmatch(r"[0-9a-f]{64}", receipt["selected_source_hook_census_sha256"]) and
                 row["package"] in receipt["owners"] and
                 b"::std::process::exit(__rg_exit_status)" in rs.read_bytes(),
                 "wrong actual stock process receipt/emitter")
        results = {}
        for mode in ("debug", "release"):
            args = [cargo, "build", "--offline", "--locked", "--jobs", "1", "--message-format=json-render-diagnostics"]
            if mode == "release":
                args += ["--release"]
            built = run(folder, mode + "-build", args, cwd=dest, e=rust_env)
            r = {"build": streams(built)}
            results[mode] = r
            if built.returncode:
                r["status"] = "rust-build-failed"
                continue
            actual, = [x for x in records(built.stdout) if x.get("reason") == "compiler-artifact" and
                       x.get("executable") and x.get("target", {}).get("kind") == ["bin"]]
            exe = Path(actual["executable"])
            need(actual.get("fresh") is False and exe.parent == dest / "target" / mode and
                 actual.get("manifest_path") == str(dest / "Cargo.toml") and exe.is_file() and
                 not exe.is_symlink(), "wrong compiled actual Rust binary")
            crate = actual["target"]["name"].replace("-", "_")
            link, = [x for x in (exe.parent / "deps").iterdir()
                     if re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", x.name) and
                     x.is_file() and not x.is_symlink() and x.samefile(exe)]
            dep = link.with_suffix(".d").read_bytes()
            escaped = str(link).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
            rule, = [line[len(escaped):] for line in dep.decode().splitlines() if line.startswith(escaped)]
            paths = {(dest / Path(re.sub(r"\\(.)", r"\1", item))).resolve()
                     for item in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rule)}
            need(counterparts <= paths, "actual original mapped Rust absent from linked dep-info")
            (folder / (mode + "-actual-rustc.d")).write_bytes(dep)
            execution = run(folder, mode, [exe], cwd=empty, e=run_env, timeout=20)
            r.update({"run": streams(execution), "binary_sha256": sha(exe.read_bytes()),
                      "linked_sha256": sha(dep), "status": "pass" if
                      (execution.returncode, execution.stdout, execution.stderr) == expected else "runtime-mismatch"})
        return results

    outcomes = {}
    for label, (text, status, stdout, stderr) in POSITIVE.items():
        folder, source, raw = write_case(label, text)
        oracle = native(folder, source, status)
        need((oracle.stdout, oracle.stderr) == (stdout, stderr), "actual native stream/order differs: " + label)
        dest, translated = translate(folder, source)
        need(translated.returncode == 0, "ordinary checked process exit refused: " + label)
        kind = PROCESS_NEW.get(label)
        result = compare_rust(folder, dest, "main.go", raw, (status, stdout, stderr), kind != "streams-return", kind)
        need(all(x["status"] == "pass" for x in result.values()), "actual generated process exit differs: " + label)
        need((source / "main.go").read_bytes() == raw, "neutral source changed")
        outcomes[label] = {"native": streams(oracle), "profiles": result, "sha256": sha(raw)}

    for label, (text, status, expectation) in NEGATIVE.items():
        folder, source, raw = write_case(label, text)
        oracle = native(folder, source, status)
        _, tr = translate(folder, source)
        need(tr.returncode == 2 and not tr.stdout and expectation in tr.stderr,
             "ordinary process exit control not explicitly refused: " + label)
        need((source / "main.go").read_bytes() == raw, "negative source changed")
        outcomes[label] = {"native": streams(oracle), "translation": streams(tr), "atomically_refused": True}

    # A different generated dependency's fmt edge does not belong to the
    # caller. The caller can now have its own independent direct process
    # startup proof, while its dependency retains the actual fmt owner.
    label = "other-package-fmt"
    folder, src, raw = write_case(label, '''package main
import ("os"; "example.invalid/other-console/dep")
func main(){ dep.Say(); os.Exit(6) }
''', "example.invalid/other-console")
    (src / "dep").mkdir()
    child = b'package dep\nimport "fmt"\nfunc Say(){fmt.Println("other")}\n'
    (src / "dep" / "dep.go").write_bytes(child)
    oracle = native(folder, src, 6)
    need(oracle.stdout == b"other\n" and not oracle.stderr, "different actual second package reference")
    dest, tr = translate(folder, src)
    need(tr.returncode == 0, "independent direct os owner with another package fmt refused")
    result = compare_rust(folder, dest, "main.go", raw, (6,b"other\n",b""), True, "direct", {"dep/dep.go": child})
    need(all(x["status"] == "pass" for x in result.values()), "actual independent cross-package process output differs")
    need((src / "main.go").read_bytes() == raw and (src / "dep" / "dep.go").read_bytes() == child,
         "other package original source changed")
    outcomes[label] = {"native": streams(oracle), "profiles": result, "independent_direct_owner": True}

    # Retry only the actual unchanged measured original. Its prior native
    # output has already been independently authenticated and is not rerun.
    folder = out / "stringrange"
    folder.mkdir()
    src = folder / "source"
    src.mkdir()
    original = (sdk / "test/stringrange.go").read_bytes()
    need(len(original) == 1500 and sha(original) == ORIGINAL and original.startswith(b"// run\n") and
         not (sdk / "test/stringrange.out").exists(), "different actual original source")
    (src / "stringrange.go").write_bytes(original)
    (src / "go.mod").write_text("module example.invalid/official-ordinary/stringrange\n\ngo 1.26.3\n")
    dest, tr = translate(folder, src, batch=True)
    original_result = {"source_sha256": sha(original), "native_reference": prev["native"],
                       "native_reexecuted": False, "translation": streams(tr),
                       "prior_911_diagnostic": prior_911["diagnostic"]}
    if tr.returncode:
        diagnostic, = records(tr.stderr)
        raw_report = (folder / "batch-diagnostics.json").read_bytes()
        report = json.loads(raw_report)
        need(tr.returncode == 2 and diagnostic.get("code", "").startswith("typed-ir") and
             report["schema"] == "go2rust-typed-ir-diagnostics/v1" and report["normal_failure"] == diagnostic and
             report["scope"] == "reachable", "invalid actual original diagnostic")
        original_result.update({"status": "structured-refusal", "diagnostic": diagnostic,
                                "batch_sha256": sha(raw_report),
                                "same_previous_os_startup": diagnostic == prior_911["diagnostic"]})
    else:
        need(not (folder / "batch-diagnostics.json").exists(), "successful original emitted failure report")
        result = compare_rust(folder, dest, "stringrange.go", original, (0, b"", b""), True)
        original_result["profiles"] = result
        original_result["status"] = "pass" if all(x["status"] == "pass" for x in result.values()) else "rust-build-or-run-failed"
    need((src / "stringrange.go").read_bytes() == original, "actual original modified")
    print("stringrange", original_result["status"], original_result.get("diagnostic", ""))
    (out / "receipt.json").write_text(json.dumps({
        "scope": "bounded canonical ordinary Linux os.Exit and inherited blocking stdout/stderr stream semantics; independent direct or existing redundant fmt startup owner",
        "compiler_sha256": sha(cli.read_bytes()), "go": gv.stdout.decode().strip(), "rust": rv.stdout.decode(),
        "neutral": outcomes, "original": original_result, "retained_native_receipt_sha256": RETAINED,
    }, sort_keys=True, indent=2) + "\n")
    need(original_result["status"] in ("pass", "structured-refusal"), "original actual Rust build/run failed")
    print("Actual Go and Go-free Rust process-exit statuses and raw streams match; independent startup/other-operation controls refused.")


if __name__ == "__main__":
    main()
