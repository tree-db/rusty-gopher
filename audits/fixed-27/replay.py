#!/usr/bin/env python3
"""Replay the established 16-stock + 11-TreeDB cohort with a prebuilt compiler."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

COHORTS = Path(__file__).resolve().parent
SOURCE_PIN = "22da88099fea4148bbf2580222b52508132bce8b"
PIN = {
    "stock": (16, "8f43652916b27476875783cd367e468d350155fbf38df8886343512800913c94"),
    "treedb": (11,"169930a276cd444cee313e57901e7777515062d55b0303ccd2ebef333d0bd96e"),
}

def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()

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
    if data["code"] in {"go-parse", "go-list", "go-build", "go-packages", "typecheck", "go-typecheck"}:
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

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--treedb", type=Path, required=True, help="clean checkout of the pinned TreeDB source")
    p.add_argument("--out", type=Path, required=True, help="new absolute or relative path; never overwrite previous receipts")
    p.add_argument("--native", action="store_true", help="also build and run generated crates in Rust with no Go on PATH")
    p.add_argument("--expected-compiler-sha", required=True)
    p.add_argument("--compiler-ref", required=True, help="locally certified source SHA/tree provenance (recorded, not derived from binary)")
    p.add_argument("--go-cache", type=Path, required=True, help="existing writable prewarmed Go cache")
    p.add_argument("--translate-timeout", type=int, default=35)
    p.add_argument("--native-timeout", type=int, default=180)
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
    if checked(["git","-C",str(tree),"rev-parse","HEAD"],env=env) != SOURCE_PIN:
        p.error(f"wrong TreeDB input; want {SOURCE_PIN}")
    if checked(["git","-C",str(tree),"status","--porcelain","--untracked-files=all"],env=env):
        p.error("TreeDB source has local changes")

    cohorts = {}
    for tier, (size, expected) in PIN.items():
        manifest = COHORTS / f"{tier}.tsv"
        if sha(manifest) != expected:
            p.error(f"historical manifest hash mismatch at {manifest}")
        raw = [line.split("\t") for line in manifest.read_text().splitlines()]
        if len(raw) != size or len({line[0] for line in raw}) != size:
            p.error(f"historical manifest row mismatch at {manifest}")
        cohorts[tier] = [(line[0],line[1],line[2] if len(line)==3 else "default") for line in raw]
    out = args.out.absolute()
    out.mkdir(mode=0o700) # atomically refuse existing files, directories, and symlinks
    for d in ["tmp","crates","logs"]:
        (out / d).mkdir()
    env["TMPDIR"] = str(out / "tmp")
    env["GOTMPDIR"] = env["TMPDIR"]
    for tier in PIN:
        shutil.copyfile(COHORTS / f"{tier}.tsv", out / f"{tier}.tsv")
    metadata = {
        "compiler":str(compiler), "compiler_sha256":compiler_sha, "compiler_ref_supplied":args.compiler_ref,
        "stock_go":gov, "stock_source":str(stock), "rustc":rust,
        "stock_manifest_sha256":PIN["stock"][1], "treedb_manifest_sha256":PIN["treedb"][1],
        "treedb_source_pin":SOURCE_PIN,"treedb_source":str(tree),"native_requested":args.native,
        "modes":["omit","unit-examples"],"timeout_seconds":args.translate_timeout,
        "go_env":{k: env[k] for k in ("GOENV","GOWORK","GOMAXPROCS","CGO_ENABLED","GOCACHE","GOMODCACHE","GOPROXY","GOOS","GOARCH","GOAMD64")},
        "external_go_cache_command":env.get("GOCACHEPROG"),
        "limits":"Fixed modes/profiles, first observed diagnostics only. Emission does not prove correctness; optional native test rows do not replace independently reproduced differential behavior.",
    }
    (out / "metadata.json").write_text(json.dumps(metadata,indent=2)+"\n")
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
                            extra = {"encoding/base64":"internal/byteorder","go/version":"internal/gover"}.get(pkg)
                            if extra:
                                opts += ["--stdlib-dependency",extra]
                        if variant == "purego":
                            run_env["GOFLAGS"] = "-tags=purego"
                            profile += "-purego"
                        argv = [str(compiler),"translate",*opts,"--package","./"+pkg,"--tests",mode,
                                "--append-profile",profile,"--postprocess","none","--out",str(crate)]
                        rc, data = process(argv, env=run_env, timeout=args.translate_timeout)
                        log.write_bytes(data)
                        first = next(iter(data.decode(errors="replace").splitlines()),"")
                        status, info = diagnose(rc,first,(crate/"Cargo.toml").is_file(),os.path.lexists(crate))
                        if status in {"runner-timeout","invalid-output","non-atomic-failure","runner-or-compiler-error","executor-resource-blocked"}:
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
                            safe = {("stock", "encoding/ascii85"), ("stock", "encoding/hex"),
                                    ("stock", "go/version"), ("treedb", "internal/strictjson"),
                                    ("treedb", "internal/jsonsimd")}
                            if (tier, pkg) not in safe:
                                print(*(flatten(v) for v in (tier,pkg,role,mode,"none","new-suite-awaiting-source-inspection",0,len(selected),",".join(omitted),"")), sep="\t",file=nat)
                                continue
                            # Run actual unchanged Go against exact selected original
                            # roots; avoid unrelated fuzz and benchmark entry points.
                            go_env=run_env.copy()
                            go_env["GOFLAGS"] = " ".join(filter(None, [go_env["GOFLAGS"], "-gcflags=all=-d=variablemakethreshold=0"]))
                            expr="^(?:"+"|".join(map(re.escape, selected))+")$"
                            gargs=["go","test","-p","1","-count=1","-v","-run",expr,(pkg if tier=="stock" else "./"+pkg)]
                            gr, gout=process(gargs,env=go_env,cwd=None if tier=="stock" else tree,timeout=args.native_timeout)
                            (out/"logs"/f"{slug}.go.log").write_bytes(gout)
                            gnames=re.findall(rb"^--- PASS: ([^ \n]+) \(",gout,re.M)
                            gstate="original-roots-pass" if gr==0 and selected and not omitted and Counter(n.decode() for n in gnames)==Counter(selected) else "original-roots-incomplete"
                            counts[tier,mode,"go:"+gstate]+=1
                            print(*(flatten(v) for v in (tier,pkg,role,mode,"go",gstate,gr,len(selected),",".join(omitted),"")),sep="\t",file=nat)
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
                            counts[tier,mode,f"{rp}:{status_n}"]+=1
                            print(*(flatten(v) for v in (tier,pkg,role,mode,rp,status_n,nr,len(selected),",".join(omitted),line)),
                                  sep="\t",file=nat)
                        # Keep exact logs and emitted source; discard only this run's disposable build outputs.
                        shutil.rmtree(out/"rust-target",ignore_errors=True)
    if sha(compiler) != compiler_sha:
        raise ValueError("compiler binary changed during run")
    if checked(["git","-C",str(tree),"status","--porcelain","--untracked-files=all"],env=env):
        raise ValueError("TreeDB sources changed during run")
    with (out/"summary.tsv").open("w") as f:
        print("cohort","mode","outcome","rows",sep="\t",file=f)
        for k,v in sorted(counts.items()):
            print(*k,v,sep="\t",file=f)
    print(f"{out}: fixed 27 packages, explicit heap profile; no omitted named unit roots requested")
    return 2 if problem else 0

if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ValueError, KeyError, AssertionError) as e:
        print(f"qualification input or evidence error: {e}", file=sys.stderr)
        raise SystemExit(2)
