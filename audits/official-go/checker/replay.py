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
SCHEMA = "rusty-gopher-official-go-checker-v1"
PIN = "2dc996f71b0ebafb77e64433e58333e049488a3c"
ROOTS = {"check": "TestCheck", "spec": "TestSpec"}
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
        match = re.fullmatch(re.escape(SOURCE_PREFIX) + r"(check|spec)/([A-Za-z0-9][A-Za-z0-9_.]*[.]go)", name)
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


def validate_boundary(leaf, package, expected, rc, stdout, stderr, output_exists):
    require(rc == 2 and stdout == b"" and not output_exists,
            f"{leaf}: not an atomic CLI refusal, exit={rc}, stdout={stdout!r}, stderr={stderr!r}, output={output_exists}")
    reply = json.loads(stderr)
    require(isinstance(reply, dict) and reply.get("code") == "go-build",
            f"{leaf}: not a stock Go loader refusal: {reply!r}")
    lines = reply["detail"].splitlines()
    require(lines and lines[0] == "# "+package, f"{leaf}: not the selected package: {reply!r}")
    source_line = re.compile(r"(?:\./)?"+re.escape(leaf)+r":([1-9]\d*):([1-9]\d*): (.+)")
    observed = []
    for line in lines[1:]:
        m = source_line.fullmatch(line)
        require(m, f"{leaf}: unrelated loader error, path or tool failure: {line!r}")
        observed.append((int(m[1]),int(m[2]),m[3]))
    for obligation in expected:
        require(any(a == obligation["line"] and b == obligation["column"] and obligation["contains"] in c
                    for a,b,c in observed), f"{leaf}: missing original diagnostic obligation {obligation}, got {observed!r}")
    return [dict(line=a,column=b,detail=c) for a,b,c in observed]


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
            diagnostics = validate_boundary(leaf, pkg, boundary["required_diagnostic_spans"],
                                            p.returncode, p.stdout, p.stderr, os.path.lexists(dst))
            require((inp/leaf).read_bytes() == row["source"], f"{leaf}: fixture altered")
            boundaries.append(dict(case, cli="atomic-go-loader-rejection", exit=p.returncode,
                                   output_created=False, observed_diagnostics=diagnostics))
    require(sha(compiler.read_bytes()) == compiler_sha, "compiler changed during replay")
    counts = dict(stock_go_checker_subtests=len(native),
                  stock_go_expected_diagnostic_subtests=sum(r["go_checker_expect"]=="diagnostics"
                                                            for r in boundaries),
                  stock_go_expected_acceptance_subtests=sum(r["go_checker_expect"]=="accepted"
                                                            for r in boundaries),
                  cli_go_loader_negative_matches=sum(r["cli"]=="atomic-go-loader-rejection"
                                                     for r in boundaries),
                  checker_only_not_sent_to_cli=sum(r["cli"]=="not-run" for r in boundaries),
                  native_rust_equivalence_cases=0)
    receipt = dict(schema=SCHEMA, upstream_commit=PIN, inventory_sha256=sha(inv_data),
                   compiler_sha256=compiler_sha, go_version=inv["go_version"], target=PROFILES,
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
