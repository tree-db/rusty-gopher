#!/usr/bin/env python3
"""Exact two-layout replay for the 85 pinned Go-by-Example files."""

import argparse
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time

HERE = Path(__file__).resolve().parent
HEAP = "go1.26.3-linux-amd64-v1-heap"


def expect(ok, message):
    if not ok:
        raise ValueError(message)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def read_json(path):
    return json.loads(path.read_bytes())


def frozen(upstream):
    p = read_json(HERE / "provenance.json")
    pin, tree = p["input"]["commit"], p["input"]["tree"]
    def git(*args):
        return subprocess.check_output(["git", "--no-replace-objects", "-C", upstream, *args],
                                       env={**os.environ, "GIT_NO_LAZY_FETCH": "1", "GIT_ALLOW_PROTOCOL": ""})
    expect(git("rev-parse", pin+"^{commit}").strip().decode() == pin
           and git("rev-parse", pin+"^{tree}").strip().decode() == tree,
           "wrong upstream commit/tree")
    rows = read_json(HERE / "source-index.json")
    aux = read_json(HERE / "auxiliary-index.json")
    all_go = set(git("ls-tree", "-r", "--name-only", pin, "--", "examples").decode().splitlines())
    expect(len(rows) == 85 and {x for x in all_go if x.endswith(".go")} == {r["path"] for r in rows},
           "upstream Go corpus does not match all 85 rows")
    payload = {}
    for row in rows + aux:
        name = row["path"]
        path = PurePosixPath(name)
        expect(not path.is_absolute() and ".." not in path.parts and name == path.as_posix()
               and name not in payload, f"invalid corpus path: {name}")
        b = git("show", pin+":"+name)
        oid = hashlib.sha1(f"blob {len(b)}\0".encode() + b, usedforsecurity=False).hexdigest()
        expect(oid == row["sha"] and len(b) == row["size"], f"unexpected original blob: {name}")
        payload[name] = b
    return p, rows, payload


def snapshot(path):
    """Exact output contents. No normalizing generated paths, Rust, or JSON."""
    data = {}
    for p in sorted(path.rglob("*")):
        k = p.relative_to(path).as_posix()
        expect(not p.is_symlink() and (p.is_file() or p.is_dir()), f"non-ordinary output path: {k}")
        if p.is_file():
            data[k] = sha(p.read_bytes())
    return data


def different(a, b):
    return sorted(k for k in a.keys() | b.keys() if a.get(k) != b.get(k))


def normalize(text, source, output):
    # Only scratch paths in console diagnostics. Never normalize receipts
    # with generated-source, manifest, or program-output bytes.
    return re.sub(rf"(?:{re.escape(str(source))}|{re.escape(str(output))})(?=$|[/\s:'\x22,])",
                  lambda m: "$SOURCE" if m.group() == str(source) else "$OUT", text)


def refusal(code, out, err, source, target):
    expect(code == 2 and not os.path.lexists(target), f"status {code} or partial output")
    expect(not out, f"unexpected refusal stdout: {out[:200]!r}")
    diagnostic = json.loads(err.decode())
    expect(isinstance(diagnostic, dict) and isinstance(diagnostic.get("code"), str)
           and isinstance(diagnostic.get("detail"), str), "expected exact structured refusal")
    expect(not any(word in diagnostic["detail"].lower() for word in
                   ("no space left", "insufficient space", "out of memory", "resource temporarily unavailable",
                    "gocacheprog", "signal: killed", "failed to contact")), "infrastructure failure")
    diagnostic = {k:normalize(v, source, target) if isinstance(v,str) else v for k,v in diagnostic.items()}
    return {"status": "loader-refusal" if diagnostic["code"] in
            ("go-build", "go-list", "go-types", "go-source", "go-parse") else "refused",
            "exit": code, "diagnostic": diagnostic}


def invoke(argv, cwd, env, limit=65):
    p = subprocess.Popen([str(x) for x in argv], cwd=cwd, env=env, start_new_session=True,
                         stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    try:
        out, err = p.communicate(timeout=limit)
        return p.returncode, out, err
    except subprocess.TimeoutExpired:
        try:
            os.killpg(p.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        p.communicate()
        raise ValueError(f"timeout in {Path(argv[0]).name}")


def checked(argv, cwd, env):
    code, out, err = invoke(argv, cwd, env)
    expect(code == 0, f"{Path(argv[0]).name} native step exit {code}: {err[-1600:]!r}")
    return out


def translate(exe, layout, source, target, profile, env, original):
    opts = [] if layout is None else ["--rust-layout", layout]
    if profile == "heap":
        opts += ["--append-profile", HEAP]
    test = original.endswith("_test.go")
    opts += ["--tests", "unit-examples" if test else "omit"]
    code, out, err = invoke([exe, "translate", "--source", source, "--package", ".",
                            "--postprocess", "none", "--out", target, *opts], source, env)
    if code != 0:
        return refusal(code, out, err, source, target)
    expect(target.is_dir() and not target.is_symlink() and not err,
           f"successful CLI must publish an ordinary crate: {err[:200]!r}")
    files = snapshot(target)
    manifest = read_json(target / "go2rust-manifest.json")
    counterpart = "src/ported/" + original.removesuffix(".go") + ".rs"
    expect(manifest.get("schema") == "go2rust-manifest/v1" and len(manifest.get("files", [])) == 1
           and {f for f in files if f.startswith("src/ported/")} == {counterpart}
           and ("src/lib.rs" if test else "src/main.rs") in files
           and "Cargo.toml" in files and "Cargo.lock" in files,
           "wrong number/path of source counterparts or no crate")
    row = manifest["files"][0]
    expect((row["go"], row["rust"], row["role"], row["sha256"]) ==
           (original, counterpart, "test" if test else "production", sha((source/original).read_bytes())),
           "legacy manifest lost source identity or file SHA")
    stamp = target/"go2rust-rust-layout.json"
    if layout == "readable":
        doc = read_json(stamp)
        expect((doc["schema"], doc["layout"]) == ("go2rust-rust-layout/v1", "readable"),
               "missing readable schema")
        expect([(item["go"], item["rust"], item["go_package"]) for item in doc["files"]]
               == [(original, counterpart, row["package"])], "readable sidecar contradicts file map")
        expect([item["go_package"] for item in doc["packages"]] == [row["package"]],
               "readable package map contradicts file map")
        scope = doc["packages"][0]["rust_module"]
        leaf = doc["files"][0]["rust_module"].split("::")
        expect(len(leaf) == 2 and leaf[0] == scope and
               all(re.fullmatch(r"(?:r#)?[A-Za-z_][A-Za-z_0-9]*", name) for name in leaf),
               "readable source module is not in the declared package")
    else:
        expect(not stamp.exists(), "legacy illegally added readable sidecar")
    return {"status": "emitted", "exit": 0, "files": files,
            "stdout_sha256": sha(out), "stderr_sha256": sha(err)}


def equal(a, b, label):
    diffs = different(a.get("files", {}), b.get("files", {}))
    if diffs:
        raise ValueError(f"{label}: changed output file(s): {', '.join(diffs[:8])}")
    expect(a == b, f"{label}: status/diagnostic/stream changed: "
           f"{ {k:v for k,v in a.items() if k != 'files'}!r} != "
           f"{ {k:v for k,v in b.items() if k != 'files'}!r}")


def write_input(directory, slug, original, raw, payload, go_version):
    directory.mkdir()
    (directory/original).write_bytes(raw)
    (directory/"go.mod").write_text(f"module example.invalid/gobyexample/{slug}\n\ngo {go_version}\n")
    prefix = f"examples/{slug}/"
    for name, body in payload.items():
        if name.startswith(prefix) and not name.endswith(".go"):
            asset = directory/name.removeprefix(prefix)
            asset.parent.mkdir(parents=True, exist_ok=True)
            asset.write_bytes(body)
    for path in directory.rglob("*"):
        if path.is_file():
            path.chmod(0o444)
    return snapshot(directory)


def build_rust(rustc, crate, work, env, profile, layout):
    rs = [rustc, "--edition=2021", "-Awarnings", "-C", "debuginfo=0",
          "--crate-name", "go2rust_output"]
    options = ["opt-level=0", "debug-assertions=yes", "overflow-checks=yes"] if profile == "debug" else [
        "opt-level=3", "debug-assertions=no", "overflow-checks=no"]
    for opt in options:
        rs += ["-C", opt]
    expect((crate/"src/main.rs").is_file(), "batch allows only executable original Go cases")
    lib = work/f"{layout}-{profile}.rlib"
    extra = []
    if (crate/"src/lib.rs").is_file():
        lib = work/"libgo2rust_output.rlib"
        checked([*rs, "--crate-type", "rlib", crate/"src/lib.rs", "-o", lib], work, env)
        extra = ["--extern", f"go2rust_output={lib}"]
    exe = work/f"{layout}-{profile}"
    checked([*rs, *extra, crate/"src/main.rs", "-o", exe], work, env)
    if extra:
        lib.unlink()
    return exe


def native_run(go, rustc, profile, work, env, rust_env, source, source_copy, expected_sources, outputs, report):
    go_ref = work/"native-go"
    flags = ["-gcflags=all=-d=variablemakethreshold=0"] if profile == "heap" else []
    checked([go,"build","-p","1","-buildvcs=false",*flags,"-o",go_ref,"."], source, env)
    expect([snapshot(s) for s in (source, source_copy)] == expected_sources, "copied Go inputs were mutated")
    shutil.rmtree(source)
    shutil.rmtree(source_copy)
    oracle = invoke([go_ref], work, rust_env, limit=12)
    expect(oracle[0] == 0, f"allowlisted Go program failed: {oracle[2]!r}")
    def transcript(result):
        return dict(zip(("exit", "stdout_sha256", "stderr_sha256"),
                        (result[0], sha(result[1]), sha(result[2]))))
    report["go"] = transcript(oracle)
    for layout, crate in outputs:
        for flavor in ("debug", "release"):
            exe = build_rust(rustc, crate, work, rust_env, flavor, layout)
            report["compiled"].append(f"{layout}-{flavor}")
            actual = invoke([exe], work, rust_env, limit=12)
            expect(actual == oracle, f"Go/Rust raw stdout, stderr or status differ: {layout}-{flavor}")
            report["executed"].append(f"{layout}-{flavor}")
            exe.unlink()
    return report


def case(row, arg, go, rustc, p, payload, env, rust_env, allow_native, mutant):
    path = Path(row["path"])
    slug, original = path.parent.name, path.name
    raw = payload[row["path"]]
    result = {"id": slug, "path": row["path"], "source_sha256": sha(raw)}
    try:
        with tempfile.TemporaryDirectory(prefix=".case-"+slug+"-", dir=arg.output) as scratch:
            w = Path(scratch)
            a, b = w/"source-a", w/"source-b"
            inputs = [write_input(s, slug, original, raw, payload, p["input"]["standalone_module_go"])
                      for s in (a, b)]
            matrix = [("baseline", arg.baseline, None, a), ("default", arg.candidate, None, a),
                      ("legacy", arg.candidate, "legacy", b), ("readable", arg.candidate, "readable", a),
                      ("repeat", arg.candidate, "readable", b)]
            result["layouts"] = records = {}
            for tag, exe, layout, source in matrix:
                records[tag] = translate(exe, layout, source, w/tag, arg.profile, env, original)
                expect(snapshot(source) == inputs[0], f"translation mutated copied Go source: {tag}")
            equal(records["baseline"], records["default"], "baseline vs candidate default")
            equal(records["default"], records["legacy"], "candidate default vs explicit legacy")
            equal(records["readable"], records["repeat"], "readable repeat")
            if records["readable"]["status"] == "emitted":
                expect(records["default"]["status"] == "emitted", "readable emitted a case default refused")
                expect(records["readable"]["files"]["go2rust-manifest.json"] ==
                       records["default"]["files"]["go2rust-manifest.json"],
                       "readable changed canonical v1 file manifest bytes")
                if mutant:
                    copy = w/"readable-mutant"
                    shutil.copytree(w/"readable", copy)
                    name = "src/ported/" + original.removesuffix(".go") + ".rs"
                    path = copy/name
                    path.write_bytes(path.read_bytes()+b"// deliberate readable output mutant\n")
                    altered = {**records["readable"], "files": snapshot(copy)}
                    try:
                        equal(records["readable"], altered, "mutant")
                    except ValueError as exc:
                        expect("changed output file(s)" in str(exc) and name in str(exc),
                               "mutation failed for the wrong reason")
                        result["mutant"] = {"caught": True, "path": name}
                    else:
                        raise ValueError("output comparison falsely passed a modified generated Rust file")
            if slug in allow_native:
                modes = [(layout, w/layout) for layout in ("legacy", "readable")
                         if records[layout]["status"] == "emitted"]
                expect(bool(modes), "selected native command was refused by both layouts")
                result["native"] = {"compiled": [], "executed": []}
                native_run(go,rustc,arg.profile,w,env,rust_env,a,b,inputs,modes,result["native"])
            else:
                expect([snapshot(s) for s in (a,b)] == inputs, "copied Go inputs were mutated")
    except (ValueError, OSError, KeyError, TypeError) as exc:
        result["failure"] = str(exc).replace(str(arg.output), "$RESULT")
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("upstream", type=Path)
    ap.add_argument("baseline", type=Path, help="frozen original compiler")
    ap.add_argument("candidate", type=Path)
    ap.add_argument("output", type=Path, help="new result directory")
    for name in ("baseline", "candidate"):
        ap.add_argument(f"--{name}-sha256", required=True)
    ap.add_argument("--profile", choices=("default","heap"), default="default")
    ap.add_argument("--jobs", type=int, default=3)
    ap.add_argument("--native", help="comma-separated reviewed original commands, or all; default none")
    ap.add_argument("--mutant-check", metavar="LESSON", help="mutate only a copied readable crate; require rejection")
    args = ap.parse_args()
    expect(1 <= args.jobs <= 8, "--jobs must be in 1..8")
    args.upstream, args.baseline, args.candidate = [p.resolve(strict=True) for p in
                                                   (args.upstream,args.baseline,args.candidate)]
    args.output = args.output.absolute()
    source_roots = (args.upstream, HERE.parents[1])
    expect(not os.path.lexists(args.output) and
           not any(args.output.resolve().is_relative_to(src) for src in source_roots),
           "result must not exist or reside inside either checkout")
    binaries = {n: sha(getattr(args,n).read_bytes()) for n in ("baseline","candidate")}
    expect(all(getattr(args,n+"_sha256") == s for n,s in binaries.items()), "compiler SHA-256 pin mismatch")
    started = time.monotonic()
    provenance, rows, payload = frozen(args.upstream)
    expect(args.mutant_check is None or args.mutant_check in {Path(row["path"]).parent.name for row in rows},
           "mutation lesson is not in the immutable corpus")
    allowed = {line.split()[1] for line in (HERE/"batch-safe-run.txt").read_text().splitlines()
               if line.strip() and not line.lstrip().startswith("#") and line.split()[0] == args.profile}
    requested = allowed if args.native == "all" else set((args.native or "").split(",")) - {""}
    expect(requested <= allowed, f"native selection not allowlisted: {sorted(requested-allowed)}")
    go = Path(shutil.which("go") or "missing-go").resolve(strict=True)
    env = {k:v for k,v in os.environ.items() if k in
           ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH","TMPDIR")}
    for name in ("GOCACHE","GOMODCACHE"):
        if value:=env.get(name):
            expect(not any(Path(value).resolve().is_relative_to(src) for src in source_roots),
                   f"{name} must be outside source checkouts")
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOSUMDB="off",GOPROXY="off",GOMAXPROCS="1",GOOS="linux",GOARCH="amd64",
               GOAMD64="v1",CGO_ENABLED="0",GOTELEMETRY="off",TZ="UTC",LC_ALL="C")
    expect(checked([go,"version"], HERE, env).decode().strip() == provenance["go"], "wrong Go toolchain")
    for n in binaries:
        stamp = checked([go,"version","-m",getattr(args,n)], HERE, env).splitlines()[0]
        expect(stamp.endswith(b"go1.26.3"), f"wrong build Go in compiler: {n}")
    expect(shutil.disk_usage(args.output.parent).free >= 96*1024**2, "need 96 MiB free for replay")
    args.output.mkdir()
    rustc, rust_env, rust_identity = None, None, None
    if requested:
        wrapper = shutil.which("rustc")
        expect(wrapper is not None, "native replay requires rustc")
        sysroot = checked([wrapper,"--print","sysroot"], HERE, {**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).decode().strip()
        rustc = Path(sysroot)/"bin/rustc"
        tools = args.output/"native-tools"
        tools.mkdir()
        for tool in ("cc","gcc","as","ar","ld"):
            if src := shutil.which(tool):
                (tools/tool).symlink_to(Path(src).resolve())
        home = args.output/"native-home"
        home.mkdir()
        rust_env = {"PATH":str(tools),"HOME":str(home),"LC_ALL":"C","TZ":"UTC"}
        if "LD_LIBRARY_PATH" in env:
            rust_env["LD_LIBRARY_PATH"] = env["LD_LIBRARY_PATH"]
        rust_identity = checked([rustc,"-vV"], HERE, rust_env).decode()
        expect(rust_identity.split()[1] == provenance["rust"] and
               "\nhost: x86_64-unknown-linux-gnu\n" in rust_identity and
               shutil.which("go",path=rust_env["PATH"]) is None, "wrong Go-free Rust toolchain")
    def worker(row):
        return case(row,args,go,rustc,provenance,payload,env,rust_env,requested,
                    Path(row["path"]).parent.name == args.mutant_check)
    report = []
    with ThreadPoolExecutor(max_workers=args.jobs) as pool, (args.output/"results.jsonl").open("w") as f:
        for row in pool.map(worker, sorted(rows,key=lambda r:r["path"])):
            report.append(row)
            print(json.dumps(row,sort_keys=True),file=f,flush=True)
            status = row.get("layouts",{}).get("readable",{}).get("status","not completed")
            print(row["id"], row.get("failure",status), flush=True)
    compilation = Counter(x for row in report for x in row.get("native",{}).get("compiled",[]))
    execution = Counter(x for row in report for x in row.get("native",{}).get("executed",[]))
    mutant = [r["id"] for r in report if r.get("mutant",{}).get("caught")]
    summary = {"schema":"rusty-gopher-gbe-dual-layout/v1","programs":len(report),
               "upstream":provenance["input"],"compiler_sha256":binaries,"go":provenance["go"],
               "rust":rust_identity,"profile":args.profile,"native_selected":sorted(requested),
               "outcomes":{layout:dict(Counter(r.get("layouts",{}).get(layout,{}).get("status","incomplete")
                                              for r in report))
                           for layout in ("baseline","default","legacy","readable","repeat")},
               "compiled":dict(compilation),"executed":dict(execution),"mutants_caught":mutant,
               "mutant_requested":args.mutant_check,
               "failures":{r["id"]:r["failure"] for r in report if "failure" in r},
               "seconds":round(time.monotonic()-started,2),
               "compiler_files_unchanged":all(sha(getattr(args,n).read_bytes())==digest
                                              for n,digest in binaries.items())}
    (args.output/"summary.json").write_text(json.dumps(summary,sort_keys=True,indent=2)+"\n")
    return 0 if not summary["failures"] and summary["compiler_files_unchanged"] and (
        args.mutant_check is None or mutant == [args.mutant_check]) else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (ValueError,OSError,KeyError,subprocess.CalledProcessError) as exc:
        sys.exit(f"dual_layout: {exc}")
