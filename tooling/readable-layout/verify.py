#!/usr/bin/env python3
"""Run the legacy or readable layout through the real CLI and Go/Rust oracles."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

from fixture_data import CMD_FILES, LIB_FILES, OUTPUT, TEST_FILES, TEST_NAMES, write
from manifest import Manifest, require


P = "example.org/readable/"
NATURAL = {"cmd/report/main.go": "main", "service/counter.go": "counter",
           "service/format.go": "format", "east/shared/value.go": "value",
           "west/shared/value.go": "value", "service/internal_test.go": "internal_test",
           "service/external_test.go": "external_test"}


def run(argv, cwd, env, want=0):
    command = subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=90)
    if command.returncode != want:
        raise ValueError(f"{Path(argv[0]).name} {argv[1:]}: expected status {want}, "
                         f"got {command.returncode}:\nstdout={command.stdout!r}\nstderr={command.stderr!r}")
    return command


def clean_env():
    return {"LANG": "C", "LC_ALL": "C", "TZ": "UTC"}


def go_env(go, work):
    # Explicit compiler, toolchain and workspace; never fetch external modules.
    return clean_env() | {"PATH": str(go.parent) + ":/usr/bin:/bin", "HOME": str(work),
                         "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod-cache"),
                         "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                         "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
                         "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOSUMDB": "off", "GOMAXPROCS": "2"}


def rust_env(cargo, work):
    # No Go executable, source checkout, inherited Rust overrides or networked Cargo.
    tools = work / "linker-bin"
    tools.mkdir()
    for name in ("cc", "gcc", "ld", "as", "ar"):
        binary = Path("/usr/bin") / name
        if binary.is_file():
            (tools / name).symlink_to(binary)
    path = str(cargo.parent) + ":" + str(tools)
    require(shutil.which("go", path=path) is None, "Go must not be available to Rust")
    return clean_env() | {"PATH": path, "HOME": str(work), "CARGO_HOME": str(work / "cargo-home"),
                          "CARGO_NET_OFFLINE": "true", "RUSTC": str(cargo.parent / "rustc"),
                          "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                          "CARGO_PROFILE_DEV_DEBUG": "0"}


def files(root):
    return {p.relative_to(root).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
            for p in root.rglob("*") if p.is_file()}


def matches_module(text, rust_module):
    return re.search(r"\bmod\s+" + re.escape(rust_module) + r"(?![\w#])", text) is not None


def readable_checks(m, command):
    seen = {k: r["rust_module"] for k, r in m.packages.items()}
    require(seen[P+"service"] == "service", "unique package module should be plainly readable")
    for direction in ("east", "west"):
        key = P+direction+"/shared"
        require("shared" in seen[key] and not seen[key].startswith("p_"),
                f"duplicate basename lost its readable stem: {key}")
    root_module = m.root / ("src/main.rs" if command else "src/lib.rs")
    text = root_module.read_text()
    for key, name in seen.items():
        require(matches_module(text, name), f"manifest package not declared in crate root: {key} {name}")
    for path, row in m.layout_files.items():
        leaf = row["rust_module"].split("::")[-1]
        want = NATURAL[path]
        # Command file main.go naturally collides with re-exported Go main.
        require(leaf == want or path == "cmd/report/main.go" and leaf.startswith(want+"_"),
                f"unambiguous basename needlessly mangled: {path}: {row['rust_module']}")
    format_rs = m.rust_file("service/format.go").read_text()
    symbols = {}
    for fn in ("APIValue", "ApiValue", "match", "code", "type_"):
        s = m.declared("service/format.go", fn, {"APIValue": 3,"ApiValue":4,"match":5,"type_":6,"code":8}[fn])
        name = s["rust_name"]
        require(not name.startswith("g_") and
                re.search(r"\bfn\s+" + re.escape(name) + r"\s*\(", format_rs),
                f"manifest function is not the actually emitted declaration: {fn} {name}")
        symbols[fn] = name
    require(symbols["APIValue"] != symbols["ApiValue"] and
            all(symbols[x].startswith("api_value") for x in ("APIValue", "ApiValue")),
            "Go acronym/case collision must render distinct human names")
    require(symbols["match"] != "match" and "match" in symbols["match"],
            "Rust keyword must escape without hiding its source spelling")
    require(symbols["code"] == "code", "uncollided local function should be plain code")
    local_api = m.declared("service/format.go", "apiValue")
    # Function and local share a Go spelling at different physical locations.
    local_shadows_func = m.declared("service/format.go", "APIValue", 10)
    nested_match = sorted((r for r in m.symbols if r["go"] == "service/format.go"
                           and r["go_name"] == "match" and r["line"] > 8),
                          key=lambda r: r["line"])
    require(len(nested_match) == 2 and local_api["rust_name"] != local_shadows_func["rust_name"],
            "readable manifest lost two simultaneous different objects or nested shadow")
    for row in [local_api, local_shadows_func, *nested_match]:
        name = row["rust_name"]
        require(not name.startswith("g_") and
                re.search(r"\blet\s+(?:mut\s+)?" + re.escape(name) + r"(?![\w#])", format_rs),
                f"local declaration is missing from emitted source: {name!r}")
    counter = m.rust_file("service/counter.go").read_text()
    for direction in ("east", "west"):
        key = P+direction+"/shared"
        count = m.declared(f"{direction}/shared/value.go", "Count")["rust_name"]
        require(f"crate::{seen[key]}::{count}(" in counter,
                f"call must target exact visible readable package: {key}")
    require(f"crate::service::{symbols['code']}(" in counter,
            "cross-file private helper did not use service's readable namespace")
    if not command:
        ext = P+"service_test ["+P+"service.test]"
        require(m.files["service/internal_test.go"]["package"] == P+"service",
                "internal test lost augmented package identity")
        require(m.files["service/external_test.go"]["package"] == ext and
                m.data.get("test_only_packages") == [ext]
                and seen[ext] != seen[P+"service"], "external test identity collides with owner")
        require(re.search(r"#\[cfg\(test\)\]\s*(?:#\[path[^\]]+\]\s*)?pub mod\s+"
                           + re.escape(seen[ext]) + r"\b", text),
                "external package is compiled outside cfg(test)")
        body = m.rust_file("service/external_test.go").read_text()
        witness = m.declared("service/internal_test.go", "InternalWitness")["rust_name"]
        require(f"crate::service::{witness}(" in body,
                "external test no longer sees the authenticated augmented Go package")


def translate(exe, source, output, selector, tests, env, layout):
    args = [exe,"translate","--source",source,"--out",output,
            "--tests",tests,"--postprocess","none"]
    if selector is not None:
        args += ["--package",selector]
    if layout is not None:
        args += ["--rust-layout",layout]
    return run(args, source, env)


def cargo_run(cargo, root, env, extra, test, manifest):
    cmd = [cargo, "test" if test else "build", "--offline", "--locked",
           "--message-format=json-render-diagnostics", *extra]
    if test:
        cmd += ["--no-run"]
    output = run(cmd, root, env)
    executable = []
    for line in output.stdout.splitlines():
        row = json.loads(line)
        if row.get("reason") == "compiler-artifact" and row.get("executable"):
            executable.append(Path(row["executable"]))
    require(len(executable) == 1, f"unexpected Cargo executable set: {executable!r}")
    result = run([executable[0], "--test-threads=1"] if test else executable, root, env)
    if test:
        require(result.stderr == b"" and re.search(rb"test result: ok\. 2 passed; 0 failed;", result.stdout),
                f"Rust did not run both original test counterparts: {result.stdout!r}\n{result.stderr!r}")
        # Prevent a same-count wrong-root false green. The readable mapping is
        # sufficient to derive both test names; legacy is scoped against
        # source test roles, and each legacy packet runs exactly two tests.
        if manifest.symbols:
            listing = run([executable[0],"--list"],root,env).stdout.decode()
            for f, test_name in (("service/internal_test.go","TestInternalBindings"),
                                 ("service/external_test.go","TestExternalBindings")):
                got = manifest.declared(f, test_name)["rust_name"]
                leaves = [line.split(": test")[0].split("::")[-1] for line in listing.splitlines()
                          if line.endswith(": test")]
                require(got in leaves, f"missing original test registration {test_name}: {listing!r}")
    else:
        require((result.stdout,result.stderr) == (OUTPUT,b""),
                f"Rust command differs from native Go raw output: {result.stdout!r} {result.stderr!r}")
    # Remove only this scratch target, avoiding cross-artefact Cargo reuse.
    shutil.rmtree(Path(env["CARGO_TARGET_DIR"]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--go", required=True, type=Path)
    parser.add_argument("--cargo", required=True, type=Path)
    parser.add_argument("--legacy-only", action="store_true")
    parser.add_argument("--baseline", type=Path, help="optional exact pre-feature compiler")
    parser.add_argument("--tmp-parent", type=Path)
    parser.add_argument("--go-cache", type=Path, help="optional disposable owned Go oracle cache")
    args = parser.parse_args()
    exe, go, cargo = (p.absolute() for p in (args.compiler,args.go,args.cargo))
    with tempfile.TemporaryDirectory(prefix="readable-layout-", dir=args.tmp_parent) as scratch:
        w = Path(scratch)
        g, r = go_env(go,w), rust_env(cargo,w)
        if args.go_cache is not None:
            g["GOCACHE"] = str(args.go_cache.resolve())
        require(run([go,"version"],w,g).stdout == b"go version go1.26.3 linux/amd64\n",
                "unexpected Go reference")
        require(run([cargo.parent/"rustc","--version"],w,r).stdout.startswith(b"rustc 1.93.1 "),
                "unexpected Rust compiler")
        a,b,c = w/"source-first",w/"source-reversed",w/"source-production-only"
        write(a)
        write(b,reverse=True)
        write(c,tests=False)
        emitted = []
        go_bin = w/"go-reference"
        run([go,"build","-buildvcs=false","-o",go_bin,"./cmd/report"],a,g)
        reference = run([go_bin],a,g)
        require((reference.stdout,reference.stderr) == (OUTPUT,b""), "unexpected Go command witness")
        test_go = run([go,"test","-buildvcs=false","-count=1","-v","./service"],a,g)
        require(set(re.findall(r"^--- PASS: (Test\w+)",test_go.stdout.decode(),re.M)) == TEST_NAMES
                and not test_go.stderr, "both original fixture Go roots must pass")
        identities = {}
        for key,selector,tests,expected in (("command","./cmd/report","omit",CMD_FILES),
                                            ("mixed","./service","include",LIB_FILES | TEST_FILES)):
            default = w/(key+"-default")
            translate(exe,a,default,selector,tests,g,None)
            if args.baseline is not None:
                old = w/(key+"-baseline")
                translate(args.baseline.absolute(),a,old,selector,tests,g,None)
                require(files(old) == files(default), "legacy bytes differ from recorded pre-feature compiler")
            base = Manifest(default,a)
            require(base.files.keys() == expected,"legacy emitted file inventory differs")
            emitted.append((key,default,base))
            if args.legacy_only:
                continue
            explicit = w/(key+"-legacy")
            translate(exe,b,explicit,selector,tests,g,"legacy")
            require(files(explicit) == files(default), "legacy default output changed")
            first,repeat = w/(key+"-readable"),w/(key+"-repeat")
            translate(exe,a,first,selector,tests,g,"readable")
            translate(exe,b,repeat,selector,tests,g,"readable")
            require(files(first) == files(repeat), "readable output depends on absolute path or creation order")
            manifest = Manifest(first,a,readable=True)
            require(manifest.data == base.data,"readable output changed the file counterpart contract")
            readable_checks(manifest,key == "command")
            identities[key] = {package: manifest.packages[P+package]["rust_module"]
                               for package in ("east/shared","west/shared","service")}
            emitted.append((key,first,manifest))
        if not args.legacy_only:
            whole = w/"whole-readable"
            translate(exe,c,whole,None,"include",g,"readable")
            whole_m = Manifest(whole,c,readable=True)
            require(whole_m.files == emitted[1][2].files,
                    "whole-module include lost a counterpart")
            no_output = w/"unselected-mixed"
            cli = [exe,"translate","--source",a,"--out",no_output,"--tests","include",
                   "--postprocess","none","--rust-layout","readable"]
            rejection = run(cli,a,g,want=2)
            require(not no_output.exists() and json.loads(rejection.stderr)["code"] == "package-surface",
                    "mixed-test selection fence changed or was not atomic")
            require(identities["command"] == identities["mixed"], "shared package names depend on test graph")
        shutil.rmtree(a)
        shutil.rmtree(b)
        shutil.rmtree(c)
        go_bin.unlink()
        for i,(key,root,m) in enumerate(emitted):
            for j,opts in enumerate(([],["--release"])):
                cargo_run(cargo,root,r | {"CARGO_TARGET_DIR":str(w/f"cargo-target-{i}-{j}")},
                          opts,key == "mixed",m)
        print(json.dumps({"compiler_sha256":hashlib.sha256(exe.read_bytes()).hexdigest(),
                          "layout":"legacy" if args.legacy_only else "legacy/readable",
                          "baseline_sha256":hashlib.sha256(args.baseline.read_bytes()).hexdigest()
                          if args.baseline is not None else None,
                          "program_stdout":OUTPUT.decode().strip(),"original_tests":sorted(TEST_NAMES),
                          "native_profiles":["debug","release"],
                          "package_identities":identities},sort_keys=True))


if __name__ == "__main__":
    main()
