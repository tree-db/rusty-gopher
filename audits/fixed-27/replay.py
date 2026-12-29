#!/usr/bin/env python3
"""Replay the established 16-stock + 11-TreeDB cohort with a prebuilt compiler."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import subprocess
import sys
import time

COHORTS = Path(__file__).resolve().parent
SOURCE_PIN = "22da88099fea4148bbf2580222b52508132bce8b"
STOCK_DEPENDENCIES = {"encoding/base64": "internal/byteorder", "go/version": "internal/gover"}
STOCK_ARCHIVE_SHA = "2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556"
STOCK_FILES_SHA = "f66acea46eb86b4825ba91130e632cbb31683fa09a3f9a4192191a495c31bd52"
PIN = {
    "stock": (16, "8f43652916b27476875783cd367e468d350155fbf38df8886343512800913c94"),
    "treedb": (11,"169930a276cd444cee313e57901e7777515062d55b0303ccd2ebef333d0bd96e"),
}
# Only these original suites have been reviewed for execution.
REVIEWED_SUITES = frozenset({
    ("stock", "encoding/ascii85"), ("stock", "encoding/hex"), ("stock", "go/version"),
    ("treedb", "internal/strictjson"), ("treedb", "internal/jsonsimd"),
})

RESULT_LEDGERS = ("admission.tsv", "native.tsv", "original-roots.tsv")

def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()

def completion_receipt(out, metadata_sha256, build_sha256):
    return {"schema": "rusty-gopher-fixed-27-completion-v1",
            "metadata_sha256": metadata_sha256, "build_sha256": build_sha256,
            "ledgers": {name: sha(out / name) for name in RESULT_LEDGERS}}

def verify_stock(source, packages):
    """Verify selected package subtrees against the original distribution inventory."""
    table = COHORTS / "stock-files.tsv"
    if sha(table) != STOCK_FILES_SHA:
        raise ValueError("frozen stock content inventory digest mismatch")
    head, *rows = table.read_text().splitlines()
    if head != "go_relative_path\tsha256":
        raise ValueError("invalid stock content inventory header")
    expected = dict(row.split("\t") for row in rows)
    actual = {}
    for pkg in sorted(set(packages) | set(STOCK_DEPENDENCIES.values())):
        folder = source / pkg
        if not stat.S_ISDIR(folder.lstat().st_mode):
            raise ValueError(f"stock source package directory is not a directory: {pkg}")
        for path in sorted(folder.rglob("*")):
            mode = path.lstat().st_mode
            if stat.S_ISDIR(mode):
                continue
            name = path.relative_to(source).as_posix()
            if not stat.S_ISREG(mode):
                raise ValueError(f"non-regular stock source path: {name}")
            actual[name] = path
    if missing := sorted(expected.keys() - actual.keys()):
        raise ValueError(f"missing frozen stock source: {missing[0]}")
    if extra := sorted(actual.keys() - expected.keys()):
        raise ValueError(f"unexpected stock source: {extra[0]}")
    for name, digest in expected.items():
        if sha(actual[name]) != digest:
            raise ValueError(f"frozen stock source digest mismatch: {name}")
    return len(expected)

def flatten(s):
    return str(s).replace("\t", "\\t").replace("\r", "\\r").replace("\n", "\\n")

def process(argv, *, env, cwd=None, timeout=None):
    try:
        p = subprocess.run(argv, env=env, cwd=cwd, stdout=subprocess.PIPE,
                           stderr=subprocess.STDOUT, timeout=timeout)
        return p.returncode, p.stdout
    except subprocess.TimeoutExpired as e:
        return 124, (e.stdout or b"") + b"\n[runner timeout]\n"

def checked(argv, *, env):
    rc, out = process(argv, env=env)
    if rc != 0:
        raise ValueError(f"input check failed ({rc}) {argv!r}: {out.decode(errors='replace').strip()}")
    return out.decode().strip()

def diagnose(rc, first, crate_ok, partial):
    if rc == 0:
        return "emitted" if crate_ok else "invalid-output", {}
    if partial:
        return "non-atomic-failure", {}
    if rc == 124:
        return "runner-timeout", {}
    try:
        data = json.loads(first)
        if not isinstance(data, dict):
            data = {}
    except json.JSONDecodeError:
        data = {}
    details = data.get("detail", "")
    if rc != 2 or not data.get("code"):
        return "runner-or-compiler-error", data
    if any(msg in details for msg in ("no space left on device", "read-only file system", "resource temporarily unavailable", "signal: killed", "bounded private Go cache has insufficient space")):
        return "executor-resource-blocked", data
    if "module lookup disabled by GOPROXY=off" in details or "not a known dependency in the offline" in details:
        return "offline-dependency-unavailable", data
    if data["code"] in {"go-parse", "go-list", "go-build", "go-packages", "go-source", "go-types",
                        "typecheck", "go-typecheck"}:
        return "source-load-or-typecheck", data
    return "compiler-refusal", data

TEST_RESULT = re.compile(rb"^test result: ok\. (\d+) passed; (\d+) failed; (\d+) ignored;", re.M)

TEST_ROOT = re.compile(rb"^test (?:[^\s:]+::)*g_([^\s:]+) \.\.\. ok$", re.M)

def original_roots(crate, source):
    man = json.loads((crate / "go2rust-manifest.json").read_text())
    sel = json.loads((crate / "go2rust-test-selection.json").read_text())
    assert sel["mode"] == "unit-examples"
    files = {i["go"]: i for i in man["files"]}
    selected, omitted = [], []
    for entry in sel["roots"]:
        kind = entry["kind"]
        if kind == "example" and not entry["selected"] and "no output" in entry.get("reason", "").lower():
            continue
        if kind not in {"unit", "example"}:
            continue
        if not entry["selected"]:
            omitted.append(entry["name"])
            continue
        record = files[entry["go"]]
        assert sha(source / entry["go"]) == record["sha256"], entry["go"]
        assert (crate / record["rust"]).is_file(), record["rust"]
        selected.append(entry["name"])
    return selected, omitted

def warm_engine_db_test_exports(source, env, out):
    # Mirror compiler load()'s exact Go query for this pinned untagged case.
    # This builds/cache-primes export data only; it does not run any Go tests.
    duration = 300
    cmd = ["go", "list", "-buildvcs=false", "-deps", "-export", "-json",
           "-gcflags=all=-d=variablemakethreshold=0", "-test", "./engine/db"]
    started = time.monotonic()
    try:
        result = subprocess.run(
            ["timeout", "--signal=TERM", "--kill-after=10s", f"{duration}s", *cmd],
            cwd=source, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, check=False,
        )
        rc, stderr = result.returncode, result.stderr
    except OSError as exc:
        rc, stderr = 125, str(exc).encode()
    (out/"engine-db-go-export.stderr").write_bytes(stderr[:16384])
    return {"argv": cmd, "timeout_seconds": duration, "exit": rc,
            "seconds": round(time.monotonic()-started, 3), "stderr_truncated": len(stderr)>16384}


def load_cohorts():
    cohorts = {}
    for tier, (size, expected) in PIN.items():
        manifest = COHORTS / f"{tier}.tsv"
        data = manifest.read_bytes()
        if hashlib.sha256(data).hexdigest() != expected:
            raise ValueError(f"historical manifest hash mismatch at {manifest}")
        raw = [line.split("\t") for line in data.decode().splitlines()]
        if len(raw) != size or len({line[0] for line in raw}) != size:
            raise ValueError(f"historical manifest row mismatch at {manifest}")
        cohorts[tier] = [(line[0], line[1], line[2] if len(line) == 3 else "default") for line in raw]
    return cohorts


def verify_treedb_source(tree, env):
    git = ["git", "--no-replace-objects", "-C", str(tree)]
    if checked([*git, "rev-parse", "--verify", "HEAD^{commit}"], env=env) != SOURCE_PIN:
        raise ValueError(f"wrong TreeDB input; want {SOURCE_PIN}")
    if checked([*git, "status", "--porcelain", "--untracked-files=all"], env=env):
        raise ValueError("TreeDB source has local changes")
    # Without --exclude-standard this also catches ignored Go source, assets and
    # other inputs that the toolchain could read from a nominally clean checkout.
    rc, paths = process([*git, "ls-files", "--others", "-z"], env=env)
    if rc != 0:
        raise ValueError("could not check TreeDB source for untracked inputs")
    if paths:
        first = os.fsdecode(paths.split(b"\0", 1)[0])
        raise ValueError(f"unexpected untracked TreeDB source: {first!r}")
    # Read the physical tracked files against the pin, independently of index flags.
    verifier = COHORTS.parents[1] / "tooling/ci/compiler_tree_inputs.py"
    try:
        runpy.run_path(str(verifier))["verify_tracked_tree"](tree, SOURCE_PIN)
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        raise ValueError(f"TreeDB source verification failed: {exc}") from exc


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--treedb", type=Path, required=True, help="clean checkout of the pinned TreeDB source")
    p.add_argument("--out", type=Path, required=True, help="new absolute or relative path; never overwrite previous receipts")
    p.add_argument("--native", action="store_true", help="also build and run generated crates in Rust with no Go on PATH")
    p.add_argument("--expected-compiler-sha", required=True)
    p.add_argument("--build-sha256", help="digest of the current Extended build receipt")
    p.add_argument("--compiler-ref", required=True, help="locally certified source SHA/tree provenance (recorded, not derived from binary)")
    p.add_argument("--go-cache", type=Path, required=True, help="existing writable prewarmed Go cache")
    p.add_argument("--translate-timeout", type=int, default=35)
    p.add_argument("--native-timeout", type=int, default=180)
    p.add_argument("--warm-engine-db-test-exports", action="store_true",
                   help="time and prime the exact pinned engine/db test-export query; keep the translator timeout unchanged")
    args = p.parse_args()
    if min(args.translate_timeout, args.native_timeout) < 1:
        p.error("timeouts must be positive")
    compiler = args.compiler.resolve(strict=True)
    compiler_sha = sha(compiler)
    if compiler_sha != args.expected_compiler_sha or not os.access(compiler, os.X_OK):
        p.error(f"expected existing executable compiler SHA {args.expected_compiler_sha}; observed {compiler_sha}")

    go_cache = args.go_cache.resolve(strict=True)
    if not go_cache.is_dir() or not os.access(go_cache, os.W_OK):
        p.error(f"provide an existing writable Go cache directory: {go_cache}")
    env = os.environ.copy()
    for name in ["GODEBUG", "GOEXPERIMENT", "GOCOMPILEDEBUG", "GOROOT", "CARGO_TARGET_DIR"]:
        env.pop(name, None)
    env.update({"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOMAXPROCS":"1","CGO_ENABLED":"0",
                "GOCACHE":str(go_cache),"GOMODCACHE":os.environ["GOMODCACHE"],
                "GOPROXY":"off","GOSUMDB":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOTOOLCHAIN":"local",
                "GIT_OPTIONAL_LOCKS":"0"})
    stock = Path(checked(["go","env","GOROOT"],env=env)) / "src"
    gov = checked(["go", "version"], env=env)
    rust = checked(["rustc","--version"], env=env)
    if gov != "go version go1.26.3 linux/amd64" or not rust.startswith("rustc 1.93.1 "):
        p.error(f"toolchain mismatch: {gov}; {rust}")
    tree = args.treedb.resolve(strict=True)
    verify_treedb_source(tree, env)

    try:
        cohorts = load_cohorts()
    except ValueError as exc:
        p.error(str(exc))
    stock_packages = [name for name, _, _ in cohorts["stock"]]
    stock_files = verify_stock(stock, stock_packages)
    out = args.out.absolute()
    out.mkdir(mode=0o700) # atomically refuse existing files, directories, and symlinks
    for d in ["tmp","crates","logs"]:
        (out / d).mkdir()
    env["TMPDIR"] = str(out / "tmp")
    env["GOTMPDIR"] = env["TMPDIR"]
    for manifest in ("stock.tsv", "stock-files.tsv", "treedb.tsv"):
        shutil.copyfile(COHORTS / manifest, out / manifest)
    metadata = {
        "compiler":str(compiler), "compiler_sha256":compiler_sha, "compiler_ref_supplied":args.compiler_ref,
        "stock_go":gov, "stock_source":str(stock), "rustc":rust,
        "stock_manifest_sha256":PIN["stock"][1], "treedb_manifest_sha256":PIN["treedb"][1],
        "stock_files_sha256":STOCK_FILES_SHA, "stock_files_verified":stock_files,
        "stock_original_distribution_sha256":STOCK_ARCHIVE_SHA,
        "treedb_source_pin":SOURCE_PIN,"treedb_source":str(tree),"native_requested":args.native,
        "modes":["omit","unit-examples"],"timeout_seconds":args.translate_timeout,
        "go_env":{k: env[k] for k in ("GOENV","GOWORK","GOMAXPROCS","CGO_ENABLED","GOCACHE","GOMODCACHE","GOPROXY","GOOS","GOARCH","GOAMD64")},
        "external_go_cache_command":env.get("GOCACHEPROG"),
        "limits":"Fixed modes/profiles, first observed diagnostics only. Emission does not prove correctness; optional native test rows do not replace independently reproduced differential behavior.",
    }
    metadata_bytes = (json.dumps(metadata, indent=2) + "\n").encode()
    (out / "metadata.json").write_bytes(metadata_bytes)
    if args.native:
        toolroot = Path(checked(["rustc","--print","sysroot"],env=env)) / "bin"
        no_go = out / "no-go"; no_go.mkdir()
        cargo_home = out / "cargo-home"; cargo_home.mkdir()
        for cmd in ("rustc","cargo","rustdoc","cc","gcc","as","ar","ld"):
            path = (toolroot/cmd) if cmd in {"rustc","cargo","rustdoc"} else Path(shutil.which(cmd,path=env["PATH"])).resolve(strict=True)
            if not os.access(path, os.X_OK):
                raise ValueError(f"missing native tool {path}")
            (no_go/cmd).symlink_to(path)
        if shutil.which("go",path=str(no_go)) is not None:
            raise ValueError("Go unexpectedly available on native PATH")
        native_env = {"PATH":str(no_go),"HOME":str(cargo_home),"CARGO_HOME":str(cargo_home),
                      "TMPDIR":env["TMPDIR"],"CARGO_BUILD_JOBS":"1","CARGO_INCREMENTAL":"0","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings",
                      # Target path is per crate (and shared by its two profiles) but not checked into the generated crate.
                      "CARGO_TARGET_DIR":str(out / "rust-target")}
    counts = Counter()
    problem = False
    paired_roots = []
    heads = ("cohort","package","role","profile","mode","exit","admission","code","first_path","first_line","first_detail","in_fixed_denominator")
    native_heads = ("cohort","package","role","mode","rust_profile","status","exit","original_roots_selected","original_roots_omitted","test_summary")
    with (out/"admission.tsv").open("w",buffering=1) as adm, (out/"native.tsv").open("w",buffering=1) as nat:
        print(*heads,sep="\t",file=adm); print(*native_heads,sep="\t",file=nat)
        for tier, items in cohorts.items():
            with (out/f"{tier}-sweep.tsv").open("w",buffering=1) as hist:
                for pkg, role, variant in items:
                    for mode in ("omit","unit-examples"):
                        slug = tier + "-" + pkg.replace("/","-") + "-" + mode
                        crate = out / "crates" / slug
                        log = out / "logs" / f"{slug}.translate.log"
                        profile = "go1.26.3-linux-amd64-v1-heap"
                        run_env = env.copy()
                        source = stock if tier == "stock" else tree
                        opts = ["--source",str(source)]
                        if tier == "stock":
                            opts += ["--stock-stdlib"]
                            extra = STOCK_DEPENDENCIES.get(pkg)
                            if extra:
                                opts += ["--stdlib-dependency",extra]
                        if variant == "purego":
                            run_env["GOFLAGS"] = "-tags=purego"
                            profile += "-purego"
                        argv = [str(compiler),"translate",*opts,"--package","./"+pkg,"--tests",mode,
                                "--append-profile",profile,"--postprocess","none","--out",str(crate)]
                        focus = args.warm_engine_db_test_exports and (
                            tier, pkg, mode) == ("treedb", "engine/db", "unit-examples")
                        if focus:
                            warm = warm_engine_db_test_exports(source, run_env, out)
                            if warm["exit"] != 0:
                                problem = True
                            print(f"Go engine/db test exports: exit {warm['exit']} after {warm['seconds']}s", flush=True)
                            started = time.monotonic()
                        rc, data = process(argv, env=run_env, timeout=args.translate_timeout)
                        if focus:
                            observation = {
                                "compiler_sha256": compiler_sha, "compiler_ref": args.compiler_ref,
                                "treedb_source_pin": SOURCE_PIN, "append_profile": profile,
                                "go_export_prewarm": warm,
                                "translation_after_prewarm": {
                                    "exit": rc, "timeout_seconds": args.translate_timeout,
                                    "seconds": round(time.monotonic()-started, 3),
                                },
                            }
                            (out/"engine-db-timings.json").write_text(json.dumps(observation, indent=2)+"\n")
                        log.write_bytes(data)
                        first = next(iter(data.decode(errors="replace").splitlines()),"")
                        status, info = diagnose(rc,first,(crate/"Cargo.toml").is_file(),os.path.lexists(crate))
                        if status not in {"emitted", "compiler-refusal"}:
                            problem = True
                        counts[tier,mode,status]+=1
                        print(pkg,mode,rc,first,sep="\t",file=hist)
                        print(*(flatten(v) for v in (tier,pkg,role,variant,mode,rc,status,info.get("code",""),
                              info.get("path",""),info.get("line",""),info.get("detail", first),tier!="purego")),
                              sep="\t",file=adm)
                        if not args.native or status != "emitted":
                            continue
                        selected, omitted = ([],[]) if mode=="omit" else original_roots(crate,source)
                        if mode == "unit-examples":
                            # Test only the previously qualified safe fixed cohorts
                            # unless a separate review approves a newly emitted suite.
                            if (tier, pkg) not in REVIEWED_SUITES:
                                print(*(flatten(v) for v in (tier,pkg,role,mode,"none","new-suite-awaiting-source-inspection",0,len(selected),",".join(omitted),"")), sep="\t",file=nat)
                                continue
                            # Independently execute all runnable original Go tests and examples
                            # in the reviewed package (not a compiler-provided name filter).
                            # -run excludes fuzz and benchmark roots.
                            go_env=run_env.copy()
                            go_env["GOFLAGS"] = " ".join(filter(None, [go_env["GOFLAGS"], "-gcflags=all=-d=variablemakethreshold=0"]))
                            gargs=["go","test","-p","1","-count=1","-v","-run","^(Test|Example)",
                                   (pkg if tier=="stock" else "./"+pkg)]
                            gr, gout=process(gargs,env=go_env,cwd=None if tier=="stock" else tree,timeout=args.native_timeout)
                            (out/"logs"/f"{slug}.go.log").write_bytes(gout)
                            gnames=re.findall(rb"^--- PASS: ([^ \n]+) \(",gout,re.M)
                            gstate="original-roots-pass" if gr==0 and selected and not omitted and Counter(n.decode() for n in gnames)==Counter(selected) else "original-roots-incomplete"
                            counts[tier,mode,"go:"+gstate]+=1
                            print(*(flatten(v) for v in (tier,pkg,role,mode,"go",gstate,gr,len(selected),",".join(omitted),"-")),sep="\t",file=nat)
                        native_states = {}
                        for rp in ("debug","release"):
                            flags = [] if rp=="debug" else ["--release"]
                            req = [str(no_go/"cargo"),"test","--lib","--offline","--locked",*flags]
                            nr, results = process(req, env=native_env, cwd=crate, timeout=args.native_timeout)
                            (out/"logs"/f"{slug}.{rp}.rust.log").write_bytes(results)
                            matches = TEST_RESULT.findall(results)
                            line = next((x for x in results.splitlines() if x.startswith(b"test result: ")),b"").decode(errors="replace").split("; finished in ",1)[0]
                            status_n = "native-build-or-test-failed"
                            if nr == 0 and len(matches)==1:
                                passed, failed, ignored = map(int,matches[0])
                                if mode=="omit" and failed==0:
                                    status_n="build-pass"
                                elif (failed==0 and ignored==0 and passed==len(selected) and selected and not omitted
                                      and Counter(n.decode() for n in TEST_ROOT.findall(results)) == Counter(selected)):
                                    status_n="original-roots-pass"
                                elif not selected:
                                    status_n="no-original-roots-selected"
                                else:
                                    status_n="original-roots-incomplete"
                            native_states[rp] = status_n
                            counts[tier,mode,f"{rp}:{status_n}"]+=1
                            print(*(flatten(v) for v in (tier,pkg,role,mode,rp,status_n,nr,len(selected),",".join(omitted),line)),
                                  sep="\t",file=nat)
                        if mode == "unit-examples":
                            passed = gstate == native_states["debug"] == native_states["release"] == "original-roots-pass"
                            if passed:
                                paired_roots.extend((tier, pkg, name) for name in selected)
                            else:
                                problem = True
                        elif set(native_states.values()) != {"build-pass"}:
                            problem = True
                        # Keep exact logs and emitted source; discard only this run's disposable build outputs.
                        shutil.rmtree(out/"rust-target",ignore_errors=True)
    if sha(compiler) != compiler_sha:
        raise ValueError("compiler binary changed during run")
    verify_treedb_source(tree, env)
    verify_stock(stock, stock_packages)
    with (out/"original-roots.tsv").open("w") as f:
        print("cohort","package","root","go","rust_debug","rust_release",sep="\t",file=f)
        for row in sorted(paired_roots):
            print(*row,"pass","pass","pass",sep="\t",file=f)
    with (out/"summary.tsv").open("w") as f:
        print("cohort","mode","outcome","rows",sep="\t",file=f)
        for k,v in sorted(counts.items()):
            print(*k,v,sep="\t",file=f)
    if not problem:
        metadata_sha256 = hashlib.sha256(metadata_bytes).hexdigest()
        if sha(out / "metadata.json") != metadata_sha256:
            raise ValueError("fixed-27 replay metadata changed during run")
        receipt = completion_receipt(out, metadata_sha256, args.build_sha256)
        pending = out / "completion.json.pending"
        with pending.open("x") as stream:
            stream.write(json.dumps(receipt, indent=2) + "\n")
        pending.replace(out / "completion.json")
    print(f"{out}: fixed 27 packages, explicit heap profile; no omitted named unit roots requested")
    return 2 if problem else 0

if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ValueError, KeyError, AssertionError) as e:
        print(f"qualification input or evidence error: {e}", file=sys.stderr)
        raise SystemExit(2)
