#!/usr/bin/env python3
"""Offline positive/refusal and flag-off replay for one authenticated zmap slice."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import subprocess
import time
import tomllib
import zipfile

ROOT = "zgo.at/zstd"
VERSION = "v0.0.0-20260819203842-7567984d0ee9"
MODULE_SUM = "h1:oaWpzu6FII4jAo/2lxvbAcVFcrJmxmOiGaKYeAikAdw="
MOD_SUM = "h1:5vR5jYems3c7xfd8nHny5qMh67gbZwl8IockSF4pDSI="
PIN_FILES = {
    "LICENSE": "a16b7f40ff19a9321a3849de21347ae35160b5a4ed84936c42574e6d92184688",
    "zmap/zmap.go": "e4ca9280428688c733ffa2fbe0082dc2a8501728ac947fc5f513cff9ef4e9db6",
    "zmap/zmap_test.go": "2e53d13a5ba7c007e76d5243f8d712faa14289c65a64a33df2616a8184e7fd14",
}
RUST_COMMIT = "01f6ddf7588f42ae2d7eb0a2f21d44e8e96674cf"
DONOR_LOGICAL = f"@modules/{ROOT}@{VERSION}/zmap/zmap.go"
POSTED = b"1 5 5 \x00 a \x80 \xe9\x9b\xaa \xff\n5 5 6\ndifferent a ascii\nfalse 0 0 false 0 0\n"
LEGACY = b"false 0 0 2 2 a z true true false\n"
HERE = Path(__file__).resolve().parent / "external-zmap"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def digest(path):
    return sha(path.read_bytes())


def must(yes, detail):
    if not yes:
        raise SystemExit(detail)


def write_json(path, obj):
    path.write_text(json.dumps(obj, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def inventory(root):
    return {p.relative_to(root).as_posix(): digest(p) for p in sorted(root.rglob("*")) if p.is_file()}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("baseline", type=Path, help="compiler on the exact main used for the flag-off comparison")
    p.add_argument("candidate", type=Path)
    p.add_argument("report", type=Path, help="fresh report/working directory")
    p.add_argument("--modcache", type=Path, required=True, help="preseeded Go module zip and extracted source; never modified")
    a = p.parse_args()
    baseline, candidate, report, seed = (x.resolve() for x in (a.baseline, a.candidate, a.report, a.modcache))
    must(baseline.is_file() and candidate.is_file() and digest(baseline) != digest(candidate),
         "need two actual distinct compiler binaries")
    must(not report.is_relative_to(seed), "report may not be inside the seed module cache")
    report.mkdir()
    work = report / "work"
    work.mkdir()
    clean = work / "no-go-home"
    clean.mkdir()
    empty = work / "empty-path"
    empty.mkdir()
    cache = work / "gomodcache"
    basepath = "/usr/bin:/bin"
    go, cargo, rustc = [Path(shutil.which(tool) or f"/unavailable-{tool}").resolve() for tool in ("go", "cargo", "rustc")]
    must(all(x.is_file() for x in (go, cargo, rustc)), "Go and actual Rust 1.93.1 binaries must be on PATH")
    must(os.uname().sysname == "Linux" and os.uname().machine == "x86_64", "requires Linux/amd64")
    env = {k: v for k, v in os.environ.items() if not k.startswith("GO") and k != "GODEBUG"}
    env.update(PATH=f"{go.parent}:{basepath}", GOENV="off", GOTOOLCHAIN="local", GOWORK="off",
               GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off", GOFLAGS="-mod=readonly",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMODCACHE=str(cache))
    rust = dict(PATH=f"{cargo.parent}:{rustc.parent}:{basepath}", HOME=str(clean),
                CARGO_HOME=str(clean / ".cargo"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1")
    native = dict(PATH=str(empty), HOME=str(clean))
    must(shutil.which("go", path=rust["PATH"]) is None, "Go must be absent from Rust build PATH")
    observed = {}

    def run(name, argv, environ, want=0, stdin=None):
        start = time.monotonic()
        x = subprocess.run([str(arg) for arg in argv], cwd=work, env=environ, capture_output=True,
                           input=stdin, timeout=100, check=False)
        observed[name] = dict(status=x.returncode, stdout_sha256=sha(x.stdout), stderr_sha256=sha(x.stderr),
                              wall_seconds=round(time.monotonic()-start, 4))
        (report / f"{name}.stdout").write_bytes(x.stdout)
        (report / f"{name}.stderr").write_bytes(x.stderr)
        must(x.returncode == want, f"{name}: status {x.returncode}, expected {want}; see retained stderr")
        return x.stdout, x.stderr

    gv, _ = run("go-version", [go, "version"], env)
    rv, _ = run("rust-version", [rustc, "--version", "--verbose"], rust)
    cv, _ = run("cargo-version", [cargo, "--version"], rust)
    must(gv.startswith(b"go version go1.26.3 ") and b"x86_64-unknown-linux-gnu" in rv
         and rv.startswith(b"rustc 1.93.1 ") and RUST_COMMIT.encode() in rv and cv.startswith(b"cargo 1.93.1 "),
         "requires Go 1.26.3 and Rust/Cargo 1.93.1")
    rel = Path("cache/download") / ROOT / "@v"
    src = seed / rel
    dst = cache / rel
    dst.mkdir(parents=True)
    for ext in (".zip", ".ziphash", ".mod", ".info"):
        shutil.copyfile(src / (VERSION + ext), dst / (VERSION + ext))
    archive = dst / (VERSION + ".zip")
    with zipfile.ZipFile(archive) as z:
        for name, want in PIN_FILES.items():
            raw = z.read(f"{ROOT}@{VERSION}/{name}")
            must(sha(raw) == want, f"wrong pinned archive member: {name}")
            if name == "LICENSE":
                (report / "zstd-LICENSE").write_bytes(raw)

    def source(name, dependency):
        dst = work / name
        dst.mkdir()
        shutil.copyfile(HERE / f"{name}.go.txt", dst / "main.go")
        mod = f"module example.invalid/rg-external-zmap/{name}\n\ngo 1.26.3\n"
        if dependency:
            mod += f"\nrequire {ROOT} {VERSION}\n"
            (dst / "go.sum").write_text(f"{ROOT} {VERSION} {MODULE_SUM}\n{ROOT} {VERSION}/go.mod {MOD_SUM}\n",
                                        encoding="ascii")
        (dst / "go.mod").write_text(mod, encoding="ascii")
        return dst

    caller, legacy, function_value = source("caller", True), source("legacy", False), source("function-value", True)
    originals = {x: inventory(x) for x in (caller, legacy, function_value)}
    run("module-go-download-offline", [go, "-C", caller, "mod", "download", "-json"], env)
    run("module-go-verify", [go, "-C", caller, "mod", "verify"], env)
    installed = cache / f"{ROOT}@{VERSION}"
    for name, want in PIN_FILES.items():
        must(digest(installed / name) == want, f"wrong extracted member: {name}")
    pins = dict(package=f"{ROOT}/zmap", module=ROOT, version=VERSION, sum=MODULE_SUM,
                go_files_sha256={"zmap.go": PIN_FILES["zmap/zmap.go"]})

    def pin(src, suffix="", wrong=False):
        out = work / f"{src.name}{suffix}-pin.json"
        write_json(out, dict(pins, app_go_mod_sha256=digest(src/"go.mod"), app_go_sum_sha256=digest(src/"go.sum"),
                            go_files_sha256={"zmap.go": "0"*64 if wrong else PIN_FILES["zmap/zmap.go"]}))
        return out

    def translate(name, cli, src, selected=None, problem=None):
        out = work / name
        args = [cli, "translate", "--source", src, "--package", ".", "--tests", "omit", "--postprocess", "none",
                "--out", out]
        if selected:
            args += ["--external-source-pin", selected]
        stdout, stderr = run(name, args, env, want=2 if problem is not None else 0)
        if problem is not None:
            must(not stdout and not out.exists() and (not problem or problem in stderr),
                 f"{name}: refusal was not atomic or expected")
        return out

    def stock(src, stderr, name):
        exe = work / f"{name}-bin"
        run(f"{name}-build", [go, "-C", src, "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", exe, "."], env)
        must(run(name, [exe], native) == (b"", stderr), f"{name}: stock process differed from independent golden")
        exe.unlink()

    stock(caller, POSTED, "caller-go")
    stock(legacy, LEGACY, "legacy-go")
    stock(function_value, b"x\n", "function-value-go")
    old_legacy = translate("legacy-baseline", baseline, legacy)
    new_legacy = translate("legacy-candidate", candidate, legacy)
    must(inventory(old_legacy) == inventory(new_legacy), "flag-off legacy crates differ")
    translate("caller-no-pin-baseline", baseline, caller, problem=b"generic function values are not lowered")
    translate("caller-no-pin-candidate", candidate, caller, problem=b"generic function values are not lowered")
    must((report/"caller-no-pin-baseline.stderr").read_bytes() == (report/"caller-no-pin-candidate.stderr").read_bytes(),
         "flag-off diagnostics differ")
    translate("caller-wrong-source-pin", candidate, caller, pin(caller, "-wrong", True), b"dependency Go file pin mismatch")
    translate("function-value-rejected", candidate, function_value, pin(function_value), b"dependency references require")
    project = translate("caller-candidate", candidate, caller, pin(caller))

    manifest = json.loads((project/"go2rust-manifest.json").read_bytes())
    rows = [row for row in manifest["files"] if row["go"] == DONOR_LOGICAL]
    must(len(rows) == 1, "missing unique original zmap source mapping")
    row = rows[0]
    leaf = PurePosixPath(row["rust"])
    must(not leaf.is_absolute() and ".." not in leaf.parts and (project/leaf).is_file()
         and row["package"] == f"{ROOT}/zmap" and row["sha256"] == PIN_FILES["zmap/zmap.go"],
         "zmap source mapping has wrong identity")
    ext = json.loads((project/"go2rust-external-source.json").read_bytes())
    must(ext["retained_declarations"] == ["Keys", "KeysOrdered"]
         and ext["unavailable_declarations"] == ["KeyValue", "LongestKey", "Reverse", "Values"]
         and ext["pin"]["sum"] == MODULE_SUM and "not SDK bytes" in ext["toolchain_trust"],
         "external source receipt changed scope or tooling trust")
    archive_sha256 = digest(archive)
    for original, hashes in originals.items():
        must(inventory(original) == hashes, f"input changed: {original.name}")
        shutil.rmtree(original)
    run("remove-isolated-module-cache", [go, "clean", "-modcache"], env)
    must(not cache.exists(), "isolated module cache remains present before Rust build")
    for path in list(work.glob("*-pin.json")):
        path.unlink()

    artifacts = {}
    for label, crate, expected, profiles in (("caller", project, POSTED, ("debug", "release")),
                                               ("legacy", new_legacy, LEGACY, ("debug",))):
        binname = tomllib.loads((crate / "Cargo.toml").read_text(encoding="utf-8"))["package"]["name"]
        for profile in profiles:
            target = work / f"{label}-{profile}-target"
            build = [cargo, "build", "--offline", "--locked", "--manifest-path", crate/"Cargo.toml"]
            if profile == "release":
                build.append("--release")
            run(f"{label}-rust-{profile}-build", build, dict(rust, CARGO_TARGET_DIR=str(target)))
            executable = target / profile / binname
            dep = target / profile / f"{binname}.d"
            if label == "caller":
                must(str(crate/leaf).encode() in dep.read_bytes(), f"{profile} rustc dep-info omitted original dependency leaf")
            shlibs, _ = run(f"{label}-rust-{profile}-linkage", ["/usr/bin/ldd", executable], rust)
            must(b"libgo.so" not in shlibs, "unexpected Go runtime library")
            must(run(f"{label}-rust-{profile}", [executable], native) == (b"", expected),
                 f"{label} Rust {profile} did not match stock and golden")
            artifacts[f"{label}-{profile}"] = dict(binary_sha256=digest(executable), dep_info_sha256=digest(dep))

    write_json(report/"receipt.json", dict(baseline_sha256=digest(baseline), candidate_sha256=digest(candidate),
               archive_sha256=archive_sha256, zmap_members=PIN_FILES, toolchains={"go": gv.decode().strip(),
               "rust": rv.decode().strip(), "cargo": cv.decode().strip()}, observed=observed,
               rust_artifacts=artifacts, source_mapping=row,
               manifest_sha256=digest(project/"go2rust-manifest.json"),
               external_receipt_sha256=digest(project/"go2rust-external-source.json"),
               timings="single descriptive runs; not performance comparison or gate"))
    print(f"PASS: unchanged zmap.go called by authored command, Rust debug/release; flag-off legacy byte identity at {report}")


if __name__ == "__main__":
    main()
