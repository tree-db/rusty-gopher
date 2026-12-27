#!/usr/bin/env python3
"""First external public-library witness for unchanged TreeDB jsonsimd, purego only."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tomllib

COMPILER = Path(__file__).resolve().parents[2]
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL = "2981ed978647a4c197912596e2581eec663cd9fd"
BASE = "325d04accc1ff45581e69af2bfda230b710fec15"
PACKAGE = "./internal/jsonsimd"
IMPORT = "treedb.dev/internal/jsonsimd"
ORIGINAL_BLOBS = {
    "scan_generic.go": "ee57583984443295cc7239dd377b7564097c2312",
    "scan_scalar.go": "07cdf1a68b6a92f062defae29d4ff21a61fa0148",
    "scan_test.go": "2c18139f7ce0bf4bd5458e5ab38f9c79d5144a32",
    "scan_amd64.go": "55fec0f15edb2ace44fab36e565d1f745baf2468",
    "scan_amd64.s": "c4630cd6bac2af0b21d629ca4324a10e04b1f905",
}
ROOTS = ["TestScanStringEndAllByteValuesAndAlignments", "TestScanStringEndDifferential",
         "TestScanStringEndEdgeCases"]
MODULES = {"github.com/klauspost/cpuid/v2": "v2.4.2", "golang.org/x/sys": "v0.48.0"}
ORACLE = COMPILER / "oracle/treedb-jsonsimd"
CONSUMER = r'''use original_scanner::GoLibrarySession;
use std::io::{self, BufRead, Write};
fn main() {
    let mut lib = GoLibrarySession::initialize().expect("single initial owner");
    assert!(GoLibrarySession::initialize().is_none());
    let mut out = io::BufWriter::new(io::stdout().lock());
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let (input, start) = line.split_once(' ').unwrap();
        let data = match input {
            "-" | "_" => vec![],
            _ => (0..input.len()).step_by(2)
                .map(|i| u8::from_str_radix(&input[i..i+2], 16).unwrap()).collect(),
        };
        let data = if input == "-" { None } else { Some(data.as_slice()) };
        writeln!(out, "{}", lib.copy_in_ScanStringEnd(data, start.parse::<i64>().unwrap())).unwrap();
    }
    out.flush().unwrap();
}
'''


def need(ok, why):
    if not ok:
        raise SystemExit(why)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def store(name, value):
    (evidence / name).write_text(json.dumps(value, sort_keys=True, indent=2) + "\n")


def run(name, argv, cwd, env, status=0, data=None):
    x = subprocess.run(argv, cwd=cwd, env=env, input=data, capture_output=True, timeout=600)
    for suffix, raw in (("stdout", x.stdout), ("stderr", x.stderr),
                        ("status", f"{x.returncode}\n".encode())):
        (evidence / f"{name}.{suffix}").write_bytes(raw)
    need(x.returncode == status, f"{name}: expected status {status}, got {x.returncode}")
    return x.stdout, x.stderr


def git(repo, *args):
    return subprocess.check_output(["git", "-C", repo, *args], stderr=subprocess.PIPE).decode().strip()


def objects(raw):
    decoder = json.JSONDecoder()
    rest = raw.decode().strip()
    while rest:
        row, end = decoder.raw_decode(rest)
        yield row
        rest = rest[end:].lstrip()


def tool(name):
    path = shutil.which(name)
    need(path is not None, f"missing {name}")
    return Path(path).resolve(strict=True)


# Make parser from the protected public initialized-library guide check.
dollar = chr(36)

def depfile_words(text):
    words, word = [], []
    i = 0
    while i < len(text):
        ch = text[i]
        if ch == "\\":
            need(i + 1 < len(text), "dangling Cargo dependency escape")
            following = text[i + 1]
            if following.isspace() or following in "\\#:":
                word.append(following)
                i += 2
                continue
        if ch == "#":
            break
        if ch == dollar:
            need(text[i:i + 2] == dollar * 2, "unescaped Cargo dependency Make variable")
            word.append(dollar)
            i += 2
            continue
        if ch.isspace():
            if word:
                words.append("".join(word))
                word = []
        else:
            word.append(ch)
        i += 1
    if word:
        words.append("".join(word))
    return words

def depfile_rules(text):
    rules, pending = [], ""
    for physical in text.splitlines():
        backslashes = len(physical) - len(physical.rstrip("\\"))
        if backslashes % 2:
            pending += physical[:-1] + " "
            continue
        line, pending = pending + physical, ""
        i = 0
        while i < len(line):
            ch = line[i]
            if ch == "\\" and i + 1 < len(line):
                following = line[i + 1]
                if following.isspace() or following in "\\#:":
                    i += 2
                    continue
            if ch == "#":
                break
            if ch == ":" and (i + 1 == len(line) or line[i + 1].isspace()):
                rules.append((depfile_words(line[:i]), depfile_words(line[i + 1:])))
                break
            i += 1
    need(not pending, "unterminated Cargo dependency continuation")
    return rules

def dep_members(path, artifact, client, library):
    need(path.is_file() and not path.is_symlink(), f"missing actual depfile: {path}")
    roots = [client, library]
    bases = [*roots, path.parent]
    def choices(token):
        p = Path(token)
        return {p.resolve()} if p.is_absolute() else {(b / p).resolve() for b in bases}
    records = [deps for targets, deps in depfile_rules(path.read_text())
               if len(targets) == 1 and artifact in choices(targets[0])]
    need(len(records) == 1 and records[0], f"missing unique actual artifact rule: {path}")
    out = set()
    for token in records[0]:
        matches = {p for p in choices(token) if p.is_file() and any(p.is_relative_to(b) for b in roots)}
        need(len(matches) == 1, f"noncanonical or ambiguous actual prerequisite: {token!r}")
        out.update(matches)
    need(len(out) == len(records[0]), f"duplicate actual prerequisites: {path}")
    return out


def select_original(name, go, source, profile):
    raw, _ = run(name + "-selection", [go, "list", "-mod=readonly", "-deps", "-compiled",
                                       "-export", "-json", PACKAGE], source, profile)
    seen = list(objects(raw))
    rows = {row["ImportPath"]: row for row in seen}
    need(len(seen) == len(rows) and all(not x.get("Error") and not x.get("DepsErrors")
         and not x.get("Incomplete") for x in seen), "different Go selection closure")
    root = rows[IMPORT]
    need(root["Dir"] == str((source / PACKAGE).resolve()) and not root.get("DepOnly")
         and root["Module"]["Main"], "different selected original owner")
    return rows


def qualify_default(go, source, work, env, flags, pure_rows):
    # Completely separate caches: no default Go proxy request or dependency
    # selection can prevent reaching or change the positive proof.
    env = dict(env, GOMODCACHE=str(work / "default-module-cache"),
               GOCACHE=str(work / "default-go-cache"))
    store("default-control.json", {"status": "incomplete", "phase": "preseed"})
    sums = set((source / "go.sum").read_text().splitlines())
    # Preseed only the default-control dependency candidates from the fixed public proxy.
    # Native selection, tests, compiler translation and both Rust profiles run with resolution off.
    preseed = dict(env, GOPROXY="https://proxy.golang.org")
    raw, _ = run("default-cache-seed", [go, "mod", "download", "-json",
                       *(f"{p}@{v}" for p, v in MODULES.items())], work, preseed)
    downloads = list(objects(raw))
    need(len(downloads) == len(MODULES) and {x.get("Path") for x in downloads} == set(MODULES),
         "different exact default Go dependency seed")
    for dl in downloads:
        p, v = dl["Path"], dl["Version"]
        need(not dl.get("Error") and MODULES[p] == v and
             f"{p} {v} {dl.get('Sum')}" in sums and f"{p} {v}/go.mod {dl.get('GoModSum')}" in sums,
             "different original default-control Go sums")
    store("default-control.json", {"status": "incomplete", "phase": "select"})
    default_rows = select_original("default", go, source, env)
    d = default_rows[IMPORT]
    need(d["GoFiles"] == ["scan_amd64.go", "scan_scalar.go"] and d["SFiles"] == ["scan_amd64.s"] and
         "github.com/klauspost/cpuid/v2" in d.get("Imports", []), "different default native source")
    for row in default_rows.values():
        mod = row.get("Module")
        if mod and not mod.get("Main"):
            need(MODULES.get(mod["Path"]) == mod["Version"] and not mod.get("Replace") and
                 f"{mod['Path']} {mod['Version']} {mod.get('Sum')}" in sums and
                 f"{mod['Path']} {mod['Version']}/go.mod {mod.get('GoModSum')}" in sums,
                 "different actual default external module")
    store("default-control.json", {"status": "incomplete", "phase": "translate"})
    refused = work / "default-crate"
    stdout, stderr = run("default-translate", [*flags, "--out", refused], source, env, status=2)
    need(not stdout and not os.path.lexists(refused), "default refusal was not atomic")
    reject = json.loads(stderr)
    prefix, _, owner = reject.get("detail", "").partition(": ")
    need(reject.get("code") == "typed-ir-initialized-library" and owner in default_rows and
         prefix in {"typed-ir source package has foreign code", "typed-ir source dependency outside selected main module"} and
         (owner == IMPORT or owner not in pure_rows and not default_rows[owner].get("Standard")),
         "not the actual selected foreign/external boundary")
    return {"status": "verified_atomic_refusal", "diagnostic": reject, "selected_go": d["GoFiles"],
            "selected_assembly": d["SFiles"], "module_pins": MODULES, "selected_rows": len(default_rows),
            "exit": 2, "stdout_bytes": 0, "crate_exists": False}


def main(source, work):
    need(not os.path.lexists(work), "need fresh work directory")
    work.mkdir(mode=0o700)
    global evidence
    evidence = work / "evidence"
    evidence.mkdir()
    need(git(COMPILER, "rev-parse", "HEAD^1") == BASE and
         not git(COMPILER, "status", "--porcelain=v1", "--untracked-files=no"),
         "different protected base or tracked compiler bytes")
    need(git(source, "rev-parse", "HEAD") == ORIGINAL and
         git(source, "rev-parse", "HEAD^{tree}") == TREE and
         not git(source, "status", "--porcelain=v1", "--untracked-files=all"),
         "different actual original checkout")
    src = source / PACKAGE
    need(all(git(source, "hash-object", src / name) == blob for name, blob in ORIGINAL_BLOBS.items()),
         "different actual original scanner bytes")
    need(git(COMPILER, "hash-object", ORACLE / "tape.py") == "a0137e927f456b2a463a56b7b40afa2a86d0df13" and
         git(COMPILER, "hash-object", ORACLE / "probe.go.in") == "86f43a24435c7fc9f65472417ce39634fe862f82",
         "different exact historic oracle inputs")
    go = tool("go")
    rustup = tool("rustup")
    rust = {name: Path(subprocess.check_output([rustup, "which", "--toolchain", "1.93.1", name],
                                               text=True).strip()).resolve(strict=True)
            for name in ("rustc", "rustdoc", "cargo")}
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOEXPERIMENT="", GOFLAGS="",
               GOMAXPROCS="1", GOFIPS140="off", GOTELEMETRY="off", GODEBUG="", GOCACHEPROG="",
               GOPROXY="off", GONOPROXY="none", GOSUMDB="off", GOVCS="*:off",
               GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "module-cache"))
    need(run("go-version", [go, "version"], work, env)[0] == b"go version go1.26.3 linux/amd64\n",
         "different Go toolchain")
    rust_info = run("rust-version", [rust["rustc"], "--version", "--verbose"], work, env)[0]
    need(b"\nrelease: 1.93.1\n" in rust_info and b"\nhost: x86_64-unknown-linux-gnu\n" in rust_info,
         "different Rust toolchain")
    exe = work / "go2rust"
    run("compiler-build", [go, "build", "-p", "1", "-trimpath", "-mod=readonly", "-buildvcs=false",
                           "-o", exe, "."], COMPILER, env)
    run("compiler-buildinfo", [go, "version", "-m", exe], work, env)
    store("provenance.json", {"base": BASE, "compiler_checkout": git(COMPILER, "rev-parse", "HEAD"),
          "compiler_checkout_tree": git(COMPILER, "rev-parse", "HEAD^{tree}"), "compiler_sha256": digest(exe),
          "original_commit": ORIGINAL, "original_tree": TREE, "original_blobs": ORIGINAL_BLOBS,
          "original_go_mod_sha256": digest(source / "go.mod"), "original_go_sum_sha256": digest(source / "go.sum"),
          "go_binary_sha256": digest(go), "rustc_sha256": digest(rust["rustc"]), "cargo_sha256": digest(rust["cargo"]),
          "positive_goflags": "-tags=purego", "default_control_goflags": ""})
    store("result.json", {"status": "not_qualified", "phase": "purego"})
    store("default-control.json", {"status": "not_run"})
    pure = dict(env, GOFLAGS="-tags=purego")
    pure_rows = select_original("purego", go, source, pure)
    p = pure_rows[IMPORT]
    selected = ["scan_generic.go", "scan_scalar.go"]
    need(all(k == IMPORT or x.get("Standard") for k, x in pure_rows.items()) and
         p["GoFiles"] == p["CompiledGoFiles"] == selected and
         p["TestGoFiles"] == ["scan_test.go"] and not any(p.get(k) for k in
         ("Imports", "SFiles", "CgoFiles", "SysoFiles", "EmbedFiles")), "different import-free purego source")
    flags = [exe, "translate", "--backend", "typed-ir", "--source", source, "--package", PACKAGE,
             "--tests", "omit", "--postprocess", "none", "--initialized-library-byte-input-export", "ScanStringEnd"]
    library = work / "library"
    run("purego-translate", [*flags, "--out", library], source, pure)
    store("phase.json", {"phase": "actual_purego_library_emission_only"})
    for f in ("go2rust-manifest.json", "go2rust-initialized-library.json", "go2rust-initialized-library-byte-input-copies.json"):
        shutil.copyfile(library / f, evidence / f)
    public = json.loads((library / "go2rust-initialized-library.json").read_bytes())
    copies = json.loads((library / "go2rust-initialized-library-byte-input-copies.json").read_bytes())
    lib_public = (library / "src/lib.rs").read_text()
    need(re.findall(r"^    pub fn (\w+)\(", lib_public, re.M) == ["initialize", "copy_in_ScanStringEnd"] and
         'pub fn copy_in_ScanStringEnd(&mut self, arg_0: Option<&[u8]>, arg_1: i64) -> i64 {' in lib_public and
         public["Package"] == IMPORT and len(public["Exports"]) == 1 and
         public["Exports"][0]["Name"] == "ScanStringEnd" and public["Exports"][0]["ByteInputCopy"] and
         not public["PublicRawGeneratedFunctions"] and
         copies["Schema"] == "go2rust-initialized-library-byte-input-copies/v1" and copies["RustInputCopied"] and
         copies["PreservesNilEmpty"] and copies["Exports"] ==
         [{"Name": "ScanStringEnd", "Parameter": 0, "ByteSnapshotResult": False}], "different public library ABI")
    manifest = json.loads((library / "go2rust-manifest.json").read_bytes())
    need(manifest["schema"] == "go2rust-manifest/v1" and manifest["backend"] == "typed-ir",
         "different actual typed IR source manifest")
    files = manifest["files"]
    rust_sources = []
    need(len(files) == 2 and {x["go"] for x in files} == {f"internal/jsonsimd/{f}" for f in selected},
         "different generated source roster")
    for f in files:
        rel = f["go"]
        target = f"src/go/{rel[:-3]}.rs"
        path = library / target
        need(f["rust"] == target and f["package"] == IMPORT and f["role"] == "production" and
             f["sha256"] == digest(source / rel) and path.is_file() and not path.is_symlink(),
             "different physically mapped original scanner source")
        rust_sources.append(path)
    cargo_spec = tomllib.loads((library / "Cargo.toml").read_text())
    need((library / "src/lib.rs").is_file() and not (library / "src/main.rs").exists() and
         not cargo_spec["package"].get("build") and
         not any(k in cargo_spec for k in ("workspace", "target", "patch", "replace")) and
         not any(cargo_spec.get(k) for k in ("dependencies", "build-dependencies", "dev-dependencies")) and
         not any(f.is_symlink() or f.name in {".cargo", "build.rs"} or f.suffix in {".go", ".s"} for f in library.rglob("*")),
         "different dependency-free generated library")
    native, _ = run("unchanged-native-tests", [go, "test", "-p", "1", "-mod=readonly", "-buildvcs=false",
                         "-count=1", "-v", PACKAGE], source, pure)
    need(sorted(re.findall(r"^--- PASS: (Test\w+) ", native.decode(), re.M)) == ROOTS, "different original test roots")
    tape = evidence / "tape.txt"
    run("tape-generate", [sys.executable, "-IB", ORACLE / "tape.py", tape], work, env)
    need(len(tape.read_bytes().splitlines()) == 16384, "different historic tape size")
    with tape.open("ab") as stream:
        stream.write(b"- 0\n_ 0\n785c -9223372036854775808\n7822 9223372036854775807\n")
    # Auxiliary Go oracle only: exact original module and whole scanner directory, plus probe.
    oracle = work / "oracle"
    (oracle / "internal").mkdir(parents=True)
    for name in ("go.mod", "go.sum"):
        shutil.copyfile(source / name, oracle / name)
    shutil.copytree(src, oracle / "internal/jsonsimd")
    probe = (ORACLE / "probe.go.in").read_text()
    needle = 'if f[0]!="-" {'
    need(probe.count(needle) == 1, "different oracle argument decoder")
    (oracle / "main.go").write_text(probe.replace(needle, 'if f[0]=="_" { input=[]byte{} } else ' + needle))
    shutil.copyfile(oracle / "main.go", evidence / "native-oracle.go.txt")
    go_oracle = oracle / "go-oracle"
    run("native-oracle-build", [go, "build", "-p", "1", "-mod=readonly", "-buildvcs=false", "-o", go_oracle, "."],
        oracle, pure)
    reference, trace = run("native-oracle", [go_oracle], oracle, {"PATH": ""}, data=tape.read_bytes())
    need(not trace and len(reference.splitlines()) == 16388, "different native oracle row count")
    shutil.rmtree(oracle)

    client, tools, empty, home, cargo_home, tmp = (work / x for x in ("client", "tools", "empty", "home", "cargo-home", "tmp"))
    for folder in (client / "src", tools, empty, home, cargo_home, tmp):
        folder.mkdir(parents=True)
    (client / "src/main.rs").write_text(CONSUMER)
    (evidence / "external-consumer.rs.txt").write_text(CONSUMER)
    (client / "Cargo.toml").write_text('[package]\nname="jsonsimd_client"\nversion="0.0.0"\nedition="2021"\n'
        '[dependencies.original_scanner]\npath="../library"\npackage=' + json.dumps(cargo_spec["package"]["name"]) + '\n')
    need(not any(os.path.lexists(parent / ".cargo" / name)
                 for p in (client, library) for parent in (p, *p.parents)
                 for name in ("config", "config.toml")), "ambient Cargo configuration")
    admitted = {**rust, **{x: tool(x) for x in ("cc", "gcc", "as", "ar", "ld")}}
    for name, path in admitted.items():
        need(path != go, "Go in Rust tool allowlist")
        (tools / name).symlink_to(path)
    renv = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(cargo_home), "TMPDIR": str(tmp),
            "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
    need(shutil.which("go", path=renv["PATH"]) is None, "Go on Rust PATH")
    run("client-lockfile", [tools / "cargo", "generate-lockfile", "--offline"], client, renv)
    metadata, _ = run("client-metadata", [tools / "cargo", "metadata", "--format-version=1",
                                         "--locked", "--offline"], client, renv)
    cargo_graph = json.loads(metadata)
    wanted_manifests = {str(client / "Cargo.toml"), str(library / "Cargo.toml")}
    packages = cargo_graph["packages"]
    need(len(packages) == 2 and {p["manifest_path"] for p in packages} == wanted_manifests and
         all(p["source"] is None for p in packages) and
         Path(cargo_graph["target_directory"]).resolve() == client / "target",
         "different exact local compiler-output/client Cargo graph")
    physical = [library / "src/lib.rs", *rust_sources]
    retained = evidence / "generated"
    for path in [*physical, library / "Cargo.toml", library / "Cargo.lock"]:
        out = retained / path.relative_to(library)
        out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(path, out)
    shutil.copyfile(source / "LICENSE", retained / "original-license.txt")
    hashes = {str(x.relative_to(library)): digest(x) for x in physical}
    results = {}
    for profile in ("debug", "release"):
        args = [] if profile == "debug" else ["--release"]
        raw, _ = run(profile + "-build", [tools / "cargo", "build", "--locked", "--offline", "--message-format=json",
                                         *args], client, renv)
        artifacts = [x for x in objects(raw) if x["reason"] == "compiler-artifact"]
        by_manifest = {m: [x for x in artifacts if x["manifest_path"] == m] for m in wanted_manifests}
        need(len(artifacts) == 2 and all(len(xs) == 1 for xs in by_manifest.values()),
             "different exact linked Cargo artifact census")
        c, l = (by_manifest[str(p / "Cargo.toml")][0] for p in (client, library))
        debug = profile == "debug"
        opt_level = "0" if debug else "3"
        need(all(not x["fresh"] and not x["profile"]["test"] and x["profile"]["opt_level"] == opt_level and
                 x["profile"]["debug_assertions"] == debug for x in (c, l)) and
             c["target"]["kind"] == ["bin"] and c["target"]["name"] == "jsonsimd_client" and
             c["target"]["src_path"] == str(client / "src/main.rs") and
             l["target"]["kind"] == ["lib"] and l["target"]["src_path"] == str(library / "src/lib.rs"),
             "different fresh exact public library and consumer artifacts")
        binary = client / "target" / profile / "jsonsimd_client"
        libs = [Path(f) for f in l["filenames"] if f.endswith(".rlib")]
        need(c["executable"] == str(binary) and binary.is_file() and not binary.is_symlink() and
             len(libs) == 1 and libs[0].parent == binary.parent / "deps" and
             libs[0].is_file() and not libs[0].is_symlink(), "different actual executable/rlib paths")
        rlib = libs[0]
        lib_dep = rlib.with_name(rlib.stem.removeprefix("lib") + ".d")
        exe_dep = binary.with_suffix(".d")
        need(set(physical) <= dep_members(lib_dep, rlib, client, library) and
             {client / "src/main.rs", *physical} <= dep_members(exe_dep, binary, client, library),
             "different original library/client dep-info")
        for label, path in (("library", lib_dep), ("client", exe_dep)):
            shutil.copyfile(path, evidence / f"{profile}-{label}.d")
        out, err = run(profile + "-run", [binary], empty, {"PATH": "", "HOME": str(home)}, data=tape.read_bytes())
        need(not err and out == reference and not any(empty.iterdir()), f"{profile}: actual external consumer differs")
        results[profile] = {"binary_sha256": digest(binary), "library_sha256": digest(rlib),
                            "stdout_sha256": hashlib.sha256(out).hexdigest()}
    need(hashes == {str(x.relative_to(library)): digest(x) for x in physical} and
         not git(source, "status", "--porcelain=v1", "--untracked-files=all"), "source changed")
    positive = {"actual_external_go_free_rust_parity": True, "scope": "original purego ScanStringEnd only",
         "native_original_go_tests": ROOTS, "original_tests_translated_here": False, "tool_path_no_go": True,
         "native_reference_detached": True, "runtime_path_empty": True, "startup_session_once": True,
         "rows": 16388, "generated_physical_sha256": hashes, "profiles": results}
    store("purego-result.json", positive)
    store("result.json", {"status": "not_qualified", "phase": "default_control", "purego_parity": True})
    try:
        default = qualify_default(go, source, work, env, flags, pure_rows)
        need(not git(source, "status", "--porcelain=v1", "--untracked-files=all"),
             "source changed in default control")
    except (Exception, SystemExit) as failure:
        receipt = json.loads((evidence / "default-control.json").read_bytes())
        receipt.update(status="not_qualified", error_type=type(failure).__name__, error=str(failure))
        store("default-control.json", receipt)
        raise
    store("default-control.json", default)
    store("result.json", {"status": "qualified", "purego": positive, "default_control": default})


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve(strict=True), Path(sys.argv[2]).resolve())
