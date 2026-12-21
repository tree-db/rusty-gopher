#!/usr/bin/env python3
"""Official Go checker/spec selections and Rusty Gopher's Go-load boundary."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
MANIFEST = HERE/"inventory.json"
SCHEMA = "rusty-gopher-official-go-checker-v2"
PIN = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ROOTS = {"check": "TestCheck", "spec": "TestSpec", "fixedbugs": "TestFixedbugs"}
RUSTC_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
SOURCE_PREFIX = "src/internal/types/testdata/"
PROFILES = {"goos": "linux", "goarch": "amd64", "goamd64": "v1", "cgo_enabled": "0"}


def require(ok, why):
    if not ok:
        raise ValueError(why)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def literal_file(root, path):
    src = root/path
    require(src.is_file() and src.resolve() == src, f"missing or symlinked input: {path}")
    return src.read_bytes()


def checker_profile(go, env):
    result = subprocess.run([str(go), "env", "-json", "GOROOT", "GOVERSION", "GOHOSTOS",
                             "GOHOSTARCH", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED"], env=env,
                            check=True, capture_output=True, timeout=12)
    profile = json.loads(result.stdout)
    require(profile["GOVERSION"] == "go1.26.3" and profile["GOHOSTOS"] == "linux"
            and profile["GOHOSTARCH"] == "amd64"
            and {k: profile[k.upper()] for k in PROFILES} == PROFILES,
            f"unexpected native toolchain/profile: {profile!r}")
    return Path(profile["GOROOT"]).resolve(strict=True)


def read_inventory(goroot, inv):
    require(inv["schema"] == SCHEMA and inv["upstream_commit"] == PIN and inv["go_version"] == "go1.26.3"
            and inv["target"] == PROFILES and inv["checker"]["package"] == "go/types"
            and inv["checker"]["suites"] == ROOTS, "unrecognized checker inventory")
    for identity in (inv["checker"], inv["spec"]):
        require(sha(literal_file(goroot, identity["path"])) == identity["sha256"],
                f"wrong stock {identity['path']} bytes")
    require(inv["checker"]["path"] == "src/go/types/check_test.go" and
            inv["spec"]["path"] == "doc/go_spec.html", "wrong official checker/spec source")
    spec = literal_file(goroot, inv["spec"]["path"])
    rows = {}
    for case in inv["cases"]:
        name = case["path"]
        match = re.fullmatch(re.escape(SOURCE_PREFIX) + r"(check|spec|fixedbugs)/([A-Za-z0-9][A-Za-z0-9_.]*[.]go)", name)
        require(match is not None and name not in rows, f"unsafe, duplicate or unknown fixture {name}")
        suite, leaf = match.groups()
        source = literal_file(goroot, name)
        require(sha(source) == case["sha256"] and hashlib.sha1(
            b"blob "+str(len(source)).encode()+b"\0"+source).hexdigest() == case["git_blob"],
            f"wrong pinned fixture bytes: {name}")
        lines = source.decode("utf-8").splitlines()
        flags = lines[0][3:].split() if lines[0].startswith("// -") else []
        build = [l for l in lines if l.startswith(("//go:build ", "// +build "))]
        require(flags == case["checker_flags"] and build == case["go_build_directives"],
                f"unexpected directives: {name}")
        require(bool(case["spec_sections"]) and all(('id="'+tag+'"').encode() in spec
                for tag in case["spec_sections"]), f"missing pinned specification section: {name}")

        # Only classify rows here; the real Go harness interprets marker
        # positions, ERROR literals and ERRORx regexes and adjudicates them.
        expects = case["go_checker_expect"]
        require(expects in {"accepted", "diagnostics"}
                and (expects == "diagnostics") == bool(re.search(rb"\bERRORx? ", source)),
                f"checker outcome class inconsistent with original: {name}")
        boundary = case["cli"]
        if boundary["mode"] == "reject-original":
            require(not flags and not build and expects == "diagnostics" and
                    len(boundary["required_diagnostic_spans"]) > 0,
                    f"directive-sensitive input cannot run with the default translator: {name}")
        elif boundary["mode"] == "compile-original":
            require(not flags and not build and expects == "accepted" and
                    boundary["program_kind"] == "library" and boundary["required_leaf_text"],
                    f"compile-only case must be an unmodified valid library fixture: {name}")
        else:
            require(boundary["mode"] == "checker-only" and boundary["reason"],
                    f"missing checker-only boundary: {name}")
        rows[name] = {**case, "suite": suite, "leaf": leaf, "source": source}
    require(rows and {r["suite"] for r in rows.values()} == set(ROOTS), "missing checker/spec selection")
    return rows


def verify_native_json(stdout, root, names):
    expected = {root+"/"+leaf for leaf in names}
    rows = [json.loads(line) for line in stdout.splitlines()]
    tests = [(r["Action"], r["Test"]) for r in rows if r.get("Test", "").startswith(root+"/")
             and r["Action"] in {"run", "pass", "fail", "skip"}]
    require(set(tests) == {(status, name) for status in ("run", "pass") for name in expected}
            and len(tests) == len(expected)*2, f"selected Go checker cases missing, duplicated or failed: {tests!r}")
    require(sum(r["Action"] == "pass" and r.get("Test") == root for r in rows) == 1
            and sum(r["Action"] == "pass" and r.get("Package") == "go/types" and not r.get("Test")
                    for r in rows) == 1, "stock checker package/root did not pass")
    return sorted(expected)


def validate_boundary(leaf, package, expected, rc, stdout, stderr, output_exists, stock_stderr):
    require(rc == 2 and stdout == b"" and not output_exists,
            f"{leaf}: not an atomic CLI refusal, exit={rc}, stdout={stdout!r}, stderr={stderr!r}, output={output_exists}")
    reply = json.loads(stderr)
    require(isinstance(reply, dict) and reply.get("code") == "go-build",
            f"{leaf}: not a stock Go loader refusal: {reply!r}")
    # The CLI wraps stock Go's error in JSON without its final newline.
    # Keep every other byte, including order, repetitions and related spans.
    require((reply["detail"] + "\n").encode() == stock_stderr,
            f"{leaf}: CLI diagnostic differs from the independent stock Go build")
    lines = reply["detail"].splitlines()
    require(lines and lines[0] == "# "+package, f"{leaf}: not the selected package: {reply!r}")
    source_line = re.compile(r"(?:\./)?"+re.escape(leaf)+r":([1-9]\d*):([1-9]\d*): (.+)")
    observed = []
    for line in lines[1:]:
        related = line.startswith("\t")
        m = source_line.fullmatch(line[1:] if related else line)
        require(m, f"{leaf}: unrelated loader error, path or tool failure: {line!r}")
        entry = dict(line=int(m[1]), column=int(m[2]), detail=m[3])
        if related:
            require(observed and any(item.get("related") is True and item["line"] == entry["line"]
                                     and item["column"] == entry["column"] and item["contains"] == m[3]
                                     for item in expected), f"{leaf}: unpinned related diagnostic: {line!r}")
            entry["related"] = True
        observed.append(entry)
    for obligation in expected:
        require(any(entry["line"] == obligation["line"] and entry["column"] == obligation["column"]
                    and entry.get("related", False) == obligation.get("related", False)
                    and obligation["contains"] in entry["detail"] for entry in observed), f"{leaf}: missing original diagnostic obligation {obligation}, got {observed!r}")
    return observed


def compiled_leaf(generated, leaf, package, source, markers):
    path = generated/"go2rust-manifest.json"
    require(path.is_file() and path.resolve() == path, f"{leaf}: missing emitted manifest")
    record = json.loads(path.read_text())["files"]
    rel = Path("src/ported")/Path(leaf).with_suffix(".rs")
    require(record == [dict(go=leaf, rust=rel.as_posix(), package=package, role="production",
                            sha256=sha(source))], f"{leaf}: original mapping not retained: {record!r}")
    root = generated/"src/lib.rs"
    require(root.is_file() and root.resolve() == root and not (generated/"src/main.rs").exists(),
            f"{leaf}: library root not retained, or command entry point invented")
    source_leaf = generated/rel
    require(source_leaf.is_file() and source_leaf.resolve() == source_leaf
            and all(m.encode() in source_leaf.read_bytes() for m in markers),
            f"{leaf}: required declarations/method were not generated")
    return root, source_leaf


def compile_case(go, rust, leaf, package, row, inp, generated, scratch, out, env, index):
    # The stock checker fixture is also a real Go-buildable input; we do not
    # promote every successful checker test to equivalence with a Rust build.
    archive = scratch/f"go-{index}.a"
    p = subprocess.run([str(go),"build","-p","1","-trimpath","-buildvcs=false","-o",str(archive),"."],
                       cwd=inp,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=45)
    (out/f"go-build-{index}-{leaf}.stderr").write_bytes(p.stderr)
    require(p.returncode == 0 and archive.is_file() and archive.read_bytes().startswith(b"!<arch>\n"),
            f"{leaf}: stock Go did not build an actual library archive: {p.stderr!r}")
    root, text = compiled_leaf(generated,leaf,package,row["source"],row["cli"]["required_leaf_text"])
    cfg = scratch/f"no-go-{index}"
    cfg.mkdir()
    shutil.rmtree(inp)
    native = dict(PATH=str(cfg),HOME=str(cfg),LANG="C.UTF-8",TZ="UTC",TMPDIR=env["TMPDIR"])
    if "LD_LIBRARY_PATH" in env:
        native["LD_LIBRARY_PATH"] = env["LD_LIBRARY_PATH"]
    require(not shutil.which("go", path=native["PATH"]) and not inp.exists(),
            "compile-only Rust proof accidentally sees Go or the original source")
    leaf_hash = sha(text.read_bytes())
    outcomes = {}
    for profile, opt, checks in (("debug","0","yes"), ("release","3","no")):
        rust_archive = scratch/f"rust-{index}-{profile}.rlib"
        args = [str(rust),"--edition=2021","--crate-type=rlib","--crate-name=go2rust_output",
                "-Awarnings","-C",f"opt-level={opt}","-C",f"debug-assertions={checks}",
                "-C",f"overflow-checks={checks}","--remap-path-prefix",str(scratch)+"=/rg-checker",
                str(root),"-o",str(rust_archive)]
        q = subprocess.run(args,cwd=generated,env=native,stdin=subprocess.DEVNULL,
                           capture_output=True,timeout=45)
        (out/f"rust-{index}-{profile}-{leaf}.stderr").write_bytes(q.stderr)
        require(q.returncode == 0 and rust_archive.is_file()
                and rust_archive.read_bytes().startswith(b"!<arch>\n"), f"{profile}: Rust archive missing: {q.stderr!r}")
        outcomes[profile] = dict(exited=0, archive_sha256=sha(rust_archive.read_bytes()))
        mutant = scratch/f"mutated-{index}-{profile}"
        shutil.copytree(generated,mutant)
        with (mutant/text.relative_to(generated)).open("ab") as fd:
            fd.write(b'\ncompile_error!("rg_checker_original_leaf_link_guard");\n')
        bad = subprocess.run([*args[:-3],str(mutant/root.relative_to(generated)),"-o",
                              str(scratch/f"must-not-compile-{profile}.rlib")],cwd=mutant,env=native,
                             stdin=subprocess.DEVNULL,capture_output=True,timeout=45)
        (out/f"leaf-control-{index}-{profile}-{leaf}.stderr").write_bytes(bad.stderr)
        require(bad.returncode != 0 and b"rg_checker_original_leaf_link_guard" in bad.stderr
                and not (scratch/f"must-not-compile-{profile}.rlib").exists(),
                f"{profile}: actual compiler skipped the generated mapped leaf: {bad.stderr!r}")
    require(sha(text.read_bytes()) == leaf_hash, "reviewed output mutated by the negative control")
    return dict(go_library_sha256=sha(archive.read_bytes()), rust_profiles=outcomes,
                emitted_leaf_sha256=leaf_hash, native_go_on_path=False, execution="not run")


def rust_toolchain(out, env):
    wrapper = shutil.which("rustc")
    require(wrapper, "stock Rust 1.93.1 is required for compile-only cases")
    probe = dict(env, RUSTUP_TOOLCHAIN="1.93.1", RUSTUP_AUTO_INSTALL="0")
    # This locator may be a rustup proxy. Only the probe needs its configured home.
    if "RUSTUP_HOME" in os.environ:
        probe["RUSTUP_HOME"] = os.environ["RUSTUP_HOME"]
    q = subprocess.run([wrapper,"--print","sysroot"],env=probe,
                       check=True,capture_output=True,timeout=12)
    rust = Path(q.stdout.decode().strip())/"bin/rustc"
    p = subprocess.run([str(rust),"-Vv"],env=env,check=True,capture_output=True,timeout=12)
    require(sha(rust.read_bytes()) == RUSTC_SHA and
            p.stdout.startswith(b"rustc 1.93.1 ") and
            b"host: x86_64-unknown-linux-gnu" in p.stdout.splitlines(),
            f"unexpected Rust compiler at {rust}: {p.stdout!r}")
    (out/"rustc-vv.txt").write_bytes(p.stdout)
    return rust


def replay(go, compiler, compiler_sha, out):
    inv_data = MANIFEST.read_bytes()
    inv = json.loads(inv_data)
    require(re.fullmatch("[0-9a-f]{64}", compiler_sha) and sha(compiler.read_bytes()) == compiler_sha,
            "compiler must be the exact previously built executable")
    require(not os.path.lexists(out), "output already exists")
    out.mkdir()
    # Permit the installed toolchain and caller-supplied build caches, but
    # no ambient Go flags/experiments, workspace, module server or download.
    env = {k:v for k,v in os.environ.items() if k in ("PATH","HOME","GOCACHE","GOCACHEPROG","GOMODCACHE",
                                                      "GOMEMLIMIT","GOGC","LD_LIBRARY_PATH","TMPDIR")}
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
               GOCOMPILEDEBUG="", GODEBUG="", GOTELEMETRY="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2")
    goroot = checker_profile(go, env)
    inventory = read_inventory(goroot, inv)
    rust = rust_toolchain(out,env)
    native = set()
    boundaries = []
    with tempfile.TemporaryDirectory(prefix=".work-", dir=out) as t:
        scratch = Path(t)
        tmp = scratch/"tmp"
        tmp.mkdir()
        env.update(TMPDIR=str(tmp), GOTMPDIR=str(tmp))
        for suite, root in ROOTS.items():
            names = sorted(r["leaf"] for r in inventory.values() if r["suite"] == suite)
            selected = "^"+root+"$/^("+"|".join(map(re.escape,names))+")$"
            cmd = [str(go), "test", "-p", "1", "-json", "-count=1", "-timeout=60s", "-run", selected, "go/types"]
            result = subprocess.run(cmd, cwd=scratch, env=env, stdin=subprocess.DEVNULL,
                                    capture_output=True, timeout=180)
            (out/f"stock-{suite}.jsonl").write_bytes(result.stdout)
            (out/f"stock-{suite}.stderr").write_bytes(result.stderr)
            require(result.returncode == 0 and not result.stderr, f"stock {root} failed; see raw receipt")
            native.update(verify_native_json(result.stdout, root, names))

        for n,(key, row) in enumerate(inventory.items()):
            leaf, boundary = row["leaf"],row["cli"]
            case = dict(path=key, sha256=row["sha256"], oracle=f'{ROOTS[row["suite"]]}/{leaf}',
                        stock_go_checker="pass", go_checker_expect=row["go_checker_expect"],
                        checker_flags=row["checker_flags"], go_build_directives=row["go_build_directives"])
            require(case["oracle"] in native, f"{key}: no native receipt")
            if boundary["mode"] == "checker-only":
                boundaries.append(dict(case, cli="not-run", reason=boundary["reason"]))
                continue
            # Only metadata (go.mod) is added; the complete fixture is copied
            # exactly, regardless of how many expected original errors it has.
            pkg = "example.invalid/officialgocheck/case"+str(n)
            inp, dst = scratch/f"go-{n}", scratch/f"rust-{n}"
            inp.mkdir()
            (inp/"go.mod").write_text(f"module {pkg}\n\ngo 1.26.3\n")
            (inp/leaf).write_bytes(row["source"])
            cmd = [str(compiler), "translate", "--source", str(inp), "--package", ".",
                   "--tests", "omit", "--postprocess", "none", "--out", str(dst)]
            p = subprocess.run(cmd, cwd=inp, env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=35)
            (out/f"cli-{n}-{leaf}.stdout").write_bytes(p.stdout)
            (out/f"cli-{n}-{leaf}.stderr").write_bytes(p.stderr)
            if boundary["mode"] == "compile-original":
                require(p.returncode == 0 and p.stderr == b"" and (inp/leaf).read_bytes() == row["source"],
                        f"{leaf}: not unchanged CLI acceptance: exit {p.returncode}, {p.stdout!r}, {p.stderr!r}")
                result = compile_case(go,rust,leaf,pkg,row,inp,dst,scratch,out,env,n)
                boundaries.append(dict(case, cli="compile-only-go-and-go-free-rust", **result))
                continue
            # Independent referee: a fresh stock build of this exact original, not
            # the CLI's own go list output fed back into its validator.
            invalid_archive = scratch/f"must-not-build-{n}.a"
            stock = subprocess.run([str(go),"build","-p","1","-buildvcs=false","-o",str(invalid_archive),"."],
                                   cwd=inp,env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=45)
            (out/f"stock-build-{n}-{leaf}.stderr").write_bytes(stock.stderr)
            require(stock.returncode == 1 and not stock.stdout and not os.path.lexists(invalid_archive),
                    f"{leaf}: stock Go build did not refuse cleanly: {stock.returncode}, {stock.stdout!r}")
            diagnostics = validate_boundary(leaf, pkg, boundary["required_diagnostic_spans"],
                                            p.returncode, p.stdout, p.stderr, os.path.lexists(dst), stock.stderr)
            require((inp/leaf).read_bytes() == row["source"], f"{leaf}: fixture altered")
            boundaries.append(dict(case, cli="atomic-go-loader-rejection", exit=p.returncode,
                                   output_created=False, stock_build_stderr_sha256=sha(stock.stderr),
                                   observed_diagnostics=diagnostics))
    require(sha(compiler.read_bytes()) == compiler_sha, "compiler changed during replay")
    counts = dict(stock_go_checker_subtests=len(native),
                  stock_go_expected_diagnostic_subtests=sum(r["go_checker_expect"]=="diagnostics"
                                                            for r in boundaries),
                  stock_go_expected_acceptance_subtests=sum(r["go_checker_expect"]=="accepted"
                                                            for r in boundaries),
                  cli_go_loader_negative_matches=sum(r["cli"]=="atomic-go-loader-rejection"
                                                     for r in boundaries),
                  checker_only_not_sent_to_cli=sum(r["cli"]=="not-run" for r in boundaries),
                  cli_go_valid_go_free_rust_builds=sum(r["cli"]=="compile-only-go-and-go-free-rust"
                                                      for r in boundaries),
                  native_rust_equivalence_cases=0)
    receipt = dict(schema=SCHEMA, upstream_commit=PIN, inventory_sha256=sha(inv_data),
                   compiler_sha256=compiler_sha, rustc_sha256=RUSTC_SHA,
                   go_version=inv["go_version"], target=PROFILES,
                   counts=counts, rows=boundaries)
    (out/"receipt.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print(json.dumps(counts,sort_keys=True), flush=True)


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("expected_compiler_sha256")
    p.add_argument("fresh_output", type=Path)
    args = p.parse_args()
    if not (go:=shutil.which("go")):
        p.error("pinned stock Go must be available on PATH")
    replay(Path(go).resolve(strict=True),args.compiler.resolve(strict=True),
           args.expected_compiler_sha256,args.fresh_output.absolute())
