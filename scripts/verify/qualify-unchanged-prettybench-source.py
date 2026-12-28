#!/usr/bin/env python3
"""One fresh source-only diagnostic of the unchanged prettybench CLI."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys

ORIG = "6c871300d121abb90f1fc4f03b01f862e4b3c8f7"
TREE = "d47aa10aa5d62ab2d97eeb465fd34dbd6a607eac"
ORIGINAL = {
    ".gitignore": ("e7adc042413b0a968fd7c3205258ce0ee5795d2d", 13),
    "LICENSE.txt": ("7d8244a5f9d51bd54a016fdc9947908569ed9b8b", 1068),
    "README.md": ("ead9f1d27e7e14912f99cb19c32e9ddc09aae309", 4869),
    "go.mod": ("a45cefae78f157a6e21ad395c2cc56b38bb6e268", 82),
    "go.sum": ("60d6519a5c2e3f67e5d34bb68c64164fec3c3795", 2432),
    "prettybench.go": ("a5a66ab066060567fbe162d730bd1abf2270f358", 4618),
    "screenshots/after.png": ("8c6f654ee0d9f0b2cc990ac7631b518f97592580", 82946),
    "screenshots/before.png": ("45df68c29a93ba7a3db391fb144259b1492b1183", 81064),
}
DEP = "golang.org/x/tools"
VER = "v0.1.5"
DEP_COMMIT = "ef97713d99aa4e69742aa68fd45a63247b5d3ea0"
SUM = "h1:ouewzE6p+/VEB31YYnTbEJdi8pFqKp4P4n85vwo3DHA="
MODSUM = "h1:o0xws9oXOQQZyjljx8fwUC0k7L1pTE6eaCbjGeHmOkk="
DEP_FILES = {
    "benchmark/parse/parse.go": ("b37e6f0f975b6956c172a0a96026ecba94cefb91", 3467),
    "benchmark/parse/parse_test.go": ("ca3dfa658f6b6cfedf451d0e47c9d3846436440d", 5226),
    "go.mod": ("69c5e7492643b1c46627c2e8a4f31ca1e2d13620", 323),
    "go.sum": ("9dde34b5d0aa37ad085719a562ccc5c7254fa382", 2834),
    "LICENSE": ("6a66aea5eafe0ca6a688840c47219556c552488e", 1479),
}
MAX_LOG = 32 * 1024 * 1024

def require(ok, why):
    if not ok:
        raise RuntimeError(why)

def regular(p):
    require(stat.S_ISREG(p.lstat().st_mode) and p.resolve() == p, "nonregular physical file: " + p.name)
    return p.read_bytes()

def digest(b):
    return {"bytes": len(b), "sha256": hashlib.sha256(b).hexdigest()}

def git_blob(b):
    return hashlib.sha1(b"blob " + str(len(b)).encode("ascii") + b"\0" + b).hexdigest()

def exact_files(root, roster):
    result = {}
    for name, (blob, length) in sorted(roster.items()):
        b = regular(root / name)
        require((git_blob(b), len(b)) == (blob, length), "different pinned Git source: " + name)
        result[name] = {"git_blob": blob, **digest(b)}
    return result

def run(cmd, cwd, env, evidence, label, timeout=240, good=True):
    p = subprocess.run(cmd, cwd=cwd, env=env, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=timeout, check=False)
    require(len(p.stdout) <= MAX_LOG and len(p.stderr) <= MAX_LOG, "too much command output")
    for kind, b in (("stdout", p.stdout), ("stderr", p.stderr)):
        (evidence / (label + "." + kind)).write_bytes(b)
    if good and p.returncode:
        print(label + " failed: " + p.stderr.decode("utf-8", "replace")[:4000], flush=True)
        raise RuntimeError(label + " failed")
    return p

def json_stream(b):
    t = b.decode("utf-8")
    d = json.JSONDecoder()
    result = []
    while t.strip():
        t = t.lstrip()
        obj, end = d.raw_decode(t)
        result.append(obj)
        t = t[end:]
    return result

def main():
    compiler, source, proof = (Path(x).resolve(strict=True) for x in sys.argv[1:])
    require(compiler.is_file() and source.is_dir() and proof.is_dir(), "bad input roots")
    require(not any(proof.iterdir()), "proof directory must be fresh")
    require(source not in compiler.parents and proof not in source.parents and source not in proof.parents, "overlapping original source and proof")
    evidence = proof / "evidence"
    evidence.mkdir()
    cache, gocache = proof / "modcache", proof / "gocache"
    cache.mkdir()
    gocache.mkdir()
    env = os.environ.copy()
    for k in tuple(env):
        if k.startswith("GO") or k in ("CGO_ENABLED", "GIT_CONFIG_COUNT"):
            env.pop(k)
    env.update(GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOFLAGS="",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOMAXPROCS="2", GOTELEMETRY="off", GOEXPERIMENT="", GODEBUG="",
               GOFIPS140="off", GOCACHEPROG="", GOMODCACHE=str(cache),
               GOCACHE=str(gocache), GOPROXY="off", GONOPROXY="none",
               GOSUMDB="off", GOVCS="*:off", GOPRIVATE="", GONOSUMDB="none")
    go = shutil.which("go", path=env["PATH"])
    require(go is not None, "missing pinned Go")
    def git(*args):
        p = subprocess.run(["git", "-C", str(source), *args], env=env,
                           capture_output=True, check=True)
        return p.stdout
    def source_snapshot():
        require(git("rev-parse", "HEAD").decode().strip() == ORIG, "different original commit")
        require(git("rev-parse", "HEAD^{tree}").decode().strip() == TREE, "different original tree")
        require(not git("status", "--porcelain", "--untracked-files=all"), "original checkout changed")
        tracked = git("ls-files", "-z").decode().split("\0")[:-1]
        require(sorted(tracked) == sorted(ORIGINAL), "different full original tracked file roster")
        return exact_files(source, ORIGINAL)
    original = source_snapshot()
    compiler_bytes = digest(regular(compiler))
    require(run([go, "version"], source, env, evidence, "go-version").stdout ==
            b"go version go1.26.3 linux/amd64\n", "different Go SDK")
    # This is the sole online phase. Exact selected version already exists in
    # untouched go.sum; no dependency source synthesis or manifest updates.
    setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
    p = run([go, "mod", "download", "-json", DEP + "@" + VER], source, setup,
            evidence, "dependency-download")
    dep = json.loads(p.stdout)
    require(dep.get("Path") == DEP and dep.get("Version") == VER and
            dep.get("Sum") == SUM and dep.get("GoModSum") == MODSUM and
            not dep.get("Error"), "different exact authenticated module")
    require(original == source_snapshot(), "dependency setup modified original source")
    # Go's module extraction directory is <module>@<version>.
    depdir = cache / (DEP + "@" + VER)
    prefix = cache / "cache/download" / DEP / "@v" / VER
    module_files = {k: Path(dep[k]) for k in ("Dir", "GoMod", "Zip")}
    require(module_files == {"Dir": depdir, "GoMod": Path(str(prefix) + ".mod"),
                             "Zip": Path(str(prefix) + ".zip")}, "different canonical module cache paths")
    require(depdir.resolve() == depdir and depdir.is_dir(), "different module root")
    def cache_snapshot():
        run([go, "mod", "verify"], source, env, evidence, "dependency-verify")
        f = exact_files(depdir, DEP_FILES)
        z = regular(module_files["Zip"])
        mod = regular(module_files["GoMod"])
        require(mod == regular(depdir / "go.mod"), "different pinned module manifest bytes")
        require(regular(Path(str(prefix) + ".ziphash")).decode().strip() == SUM,
                "different retained module ZIP H1")
        return {"files": f, "zip": digest(z), "mod": digest(mod)}
    cache_before = cache_snapshot()
    listing = run([go, "list", "-deps", "-json", "-mod=readonly", "."],
                  source, env, evidence, "offline-source-selection")
    rows = json_stream(listing.stdout)
    main_rows = [r for r in rows if r.get("ImportPath") == "github.com/cespare/prettybench"]
    dependency_rows = [r for r in rows if r.get("ImportPath") == DEP + "/benchmark/parse"]
    require(len(main_rows) == len(dependency_rows) == 1, "different selected main/dependency owner")
    a, b = main_rows[0], dependency_rows[0]
    for row, path, names in ((a, source, ["prettybench.go"]),
                             (b, depdir / "benchmark/parse", ["parse.go"])):
        require(Path(row["Dir"]) == path and row.get("GoFiles") == names and
                not row.get("CgoFiles") and not row.get("Error") and
                not row.get("Incomplete"), "different selected physical Go source")
    require(a.get("Name") == "main" and a["Module"]["Main"] is True and
            a["Module"]["GoVersion"] == "1.17", "different original main module")
    require(b["Module"]["Path"] == DEP and b["Module"]["Version"] == VER and
            not b["Module"].get("Replace"), "different selected dependency module")
    nonstock = sorted(r["ImportPath"] for r in rows if not r.get("Standard"))
    require(nonstock == sorted([a["ImportPath"], b["ImportPath"]]), "different source owner closure")
    require(original == source_snapshot(), "offline source selection modified input")
    require(cache_before == cache_snapshot(), "offline selection changed module bytes")
    diagnostic = evidence / "diagnostic.json"
    out = proof / "generated"
    print("SOURCE CHECK BEGIN: unchanged prettybench; native=false rust=false", flush=True)
    process = run([str(compiler), "translate", "--backend", "typed-ir",
                   "--source", str(source), "--package", ".", "--tests", "omit",
                   "--postprocess", "none", "--out", str(out), "--diagnostics",
                   str(diagnostic), "--diagnostic-scope", "selected"],
                  source, env, evidence, "compiler-source", timeout=600, good=False)
    require(original == source_snapshot(), "compiler modified original input")
    require(cache_before == cache_snapshot(), "compiler changed authenticated module bytes")
    require(compiler_bytes == digest(regular(compiler)), "compiler binary changed")
    require(diagnostic.is_file(), "missing actual selected compiler diagnostic")
    diagnostic_bytes = regular(diagnostic)
    report = json.loads(diagnostic_bytes)
    require(isinstance(report, dict), "invalid compiler diagnostic")
    result = {"original_commit": ORIG, "original_tree": TREE, "original": original,
              "dependency": {"module": DEP, "version": VER, "upstream_commit": DEP_COMMIT,
                             "sum": SUM, "go_mod_sum": MODSUM, **cache_before},
              "source_owners": nonstock, "go_version": "go1.26.3 linux/amd64",
              "compiler": compiler_bytes, "source_check_entered": True,
              "source_check_returned": True, "source_exit": process.returncode,
              "source_stdout": digest(process.stdout), "source_stderr": digest(process.stderr),
              "diagnostic": digest(diagnostic_bytes), "native_execution": False,
              "rust_build": False, "rust_execution": False,
              "original_manifest_changed": False, "offline_compiler": True}
    if process.returncode == 2:
        reject = json.loads(process.stderr)
        require(isinstance(reject, dict) and isinstance(reject.get("code"), str) and
                reject["code"].startswith("typed-ir-") and isinstance(reject.get("detail"), str) and
                bool(reject["detail"]) and not out.exists(), "not a clean typed-IR source refusal")
        result.update(status="SOURCE_REFUSED", rejection=reject, source_admitted=False)
        print("MEASURED SOURCE REFUSAL: " + json.dumps(reject, sort_keys=True), flush=True)
    elif process.returncode == 0:
        require(out.is_dir() and out.resolve() == out, "compiler success without source output")
        generated = {}
        for p in sorted(out.rglob("*")):
            require(not p.is_symlink(), "generated symlink")
            if p.is_dir():
                continue
            generated[p.relative_to(out).as_posix()] = digest(regular(p))
        require(generated and any(p.endswith(".rs") for p in generated), "no actual generated Rust")
        result.update(status="SOURCE_EMITTED", source_admitted=True, generated=generated)
    else:
        raise RuntimeError("compiler tooling failure, not a measured source refusal")
    result["graph_state"] = report.get("graph_state")
    result["archive_source_admission_present"] = isinstance(report.get("archive_source_admission"), dict)
    data = (json.dumps(result, sort_keys=True, indent=2) + "\n").encode()
    (evidence / "RESULT.json").write_bytes(data)
    print("SOURCE ONLY RESULT " + json.dumps({"status": result["status"], "diagnostic": result["diagnostic"],
          "result": digest(data), "native": False, "rust": False}, sort_keys=True), flush=True)

if __name__ == "__main__":
    main()
