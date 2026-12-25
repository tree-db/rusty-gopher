#!/usr/bin/env python3
"""Replay three pinned anonymous matrix table unit tests with an existing compiler."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import urllib.error
import urllib.request
from urllib.parse import quote

# Fetch only these exact source files, never setup scripts or floating heads.
CORPUS = {
    "wealth": {
        "slug": "minearithmeticop",
        "repo": "minearithmeticop/leetcode-practice-2025",
        "commit": "91724075a4011178e101676db9e828fa5bf203b4",
        "dir": "problems/problem-1672",
        "unit": "TestMaximumWealth",
        "cases": 5,
        "subtests": [],
        "files": {
            "go.mod": "c30242e1d41cf7f8f0edf2287b7bda6d8936221ca7cac21be966b9b7ff4bb635",
            "problems/problem-1672/problem.go": "a14801fcb9ba8a9f64a68662679a5e7ff5ff6b1ec07a36ab546e9b66d2055e66",
            "problems/problem-1672/problem_test.go": "b473ac3bcc58035c61a3f1077f6f1165e4eb22bbc674b7bcc6e15f7acd67e885"
        }
    },
    "negative-count": {
        "slug": "techoc",
        "repo": "techoc/leetcodego",
        "commit": "bddcb229cebbcb29dfd7c1b38df69450469416e8",
        "dir": "leetcode/easy/t1351",
        "unit": "TestCountNegatives",
        "cases": 2,
        "subtests": [
            "Case_1",
            "Case_2"
        ],
        "files": {
            "go.mod": "e5782c3ef580da92e3b5fc0da5b9b02a81e2bdd52a5f080895b8020ff6c6b8ca",
            "leetcode/easy/t1351/solution.go": "e5ad0c7ee2d66ba5e497ab2021ec029b8f4eaa4622e214b3903ceaf6c122776b",
            "leetcode/easy/t1351/solution_test.go": "27aae09807bd22d5726ba0b133406b14b3960ed7a478bf4722ac738863125b87"
        }
    },
    "toeplitz": {
        "slug": "architagr",
        "repo": "architagr/leetcode_solutions",
        "commit": "897e2c8503abc7d6cf0bb641f4c2f30b3b933f0d",
        "dir": "easy_problems/701_800/toeplitz_matrix",
        "unit": "TestIsToePlitzMatrix",
        "cases": 2,
        "subtests": [
            "example_1",
            "example_2"
        ],
        "files": {
            "go.mod": "1203778b56038fff9c87284aa2318752e9050ea6984526ebff3059eb4739189c",
            "easy_problems/701_800/toeplitz_matrix/main_test.go": "8388e49fe0e1512cb879020ca8812b6efaec390133040201d862f6232ab0ab70",
            "easy_problems/701_800/toeplitz_matrix/toeplitz_matrix.go": "564a78bf2b80761bea71d8deae6e0ed15253e209d96a8c3d9a809fa90b2997d8"
        }
    }
}

# Exact immutable Git blob identities independently authenticated by the
# original source-only acquisition. Only this explicitly online owner
# has no authorized local source mirror; never retain these raw bytes in
# the repository or expose an automatic fallback for another owner.
ONLINE_GIT_BLOB = {
    "repo": "minearithmeticop/leetcode-practice-2025",
    "commit": "91724075a4011178e101676db9e828fa5bf203b4",
    "files": {
        "go.mod": (33, "cd010c8f18f434aafc32c37af18b47342296cf02", "c30242e1d41cf7f8f0edf2287b7bda6d8936221ca7cac21be966b9b7ff4bb635"),
        "problems/problem-1672/problem.go": (557, "2de4d2ccc8ed25349a561658c645775312a08bc5", "a14801fcb9ba8a9f64a68662679a5e7ff5ff6b1ec07a36ab546e9b66d2055e66"),
        "problems/problem-1672/problem_test.go": (678, "fd124dbe8424b76a242b7acf5cd896cb6e245da9", "b473ac3bcc58035c61a3f1077f6f1165e4eb22bbc674b7bcc6e15f7acd67e885"),
    },
}

# Semantic witness inputs from the pinned originals, independent of Rust codegen.
ROWS = {
    "wealth": ("g_tc", "g_accounts", "g_expect", [
        ("-", "6", [[1,2,3],[3,2,1]]),
        ("-", "10", [[1,5],[7,3],[3,5]]),
        ("-", "17", [[2,8,7],[7,1,3],[1,9,5]]),
        ("-", "42", [[42]]),
        ("-", "10", [[5,5],[10,0],[2,8]]),
    ]),
    "negative-count": ("g_tt", "g_nums", "g_want", [
        ("Case 1", "8", [[4,3,2,-1],[3,2,1,-1],[1,1,-1,-2],[-1,-1,-2,-3]]),
        ("Case 2", "0", [[3,2],[1,0]]),
    ]),
    "toeplitz": ("g_tt", "g_matrix", "g_want", [
        ("example 1", "true", [[1,2,3,4],[5,1,2,3],[9,5,1,2]]),
        ("example 2", "false", [[1,2],[2,2]]),
    ]),
}


def require(ok, why):
    if not ok:
        raise RuntimeError(why)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def run(tag, command, cwd, env, evidence):
    try:
        p = subprocess.run(list(map(str, command)), cwd=cwd, env=env, capture_output=True, timeout=60)
    except subprocess.TimeoutExpired as failure:
        (evidence / (tag + ".stdout")).write_bytes(failure.stdout or b"")
        (evidence / (tag + ".stderr")).write_bytes(failure.stderr or b"")
        raise
    (evidence / (tag + ".stdout")).write_bytes(p.stdout)
    (evidence / (tag + ".stderr")).write_bytes(p.stderr)
    if p.returncode:
        raise RuntimeError(f"{tag} exited {p.returncode}\n"
                           f"{p.stdout.decode(errors='replace')[-1500:]}\n"
                           f"{p.stderr.decode(errors='replace')[-1500:]}")
    return p.stdout


class NoGitBlobRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise RuntimeError("exact pinned Git blob request redirected")


def online_git_blob(spec, path, digest, blob_token=None):
    require(spec["slug"] == "minearithmeticop"
            and spec["repo"] == ONLINE_GIT_BLOB["repo"]
            and spec["commit"] == ONLINE_GIT_BLOB["commit"]
            and set(spec["files"]) == set(ONLINE_GIT_BLOB["files"])
            and path in ONLINE_GIT_BLOB["files"],
            "different immutable explicit online Git blob owner/path")
    size, git, expected = ONLINE_GIT_BLOB["files"][path]
    require(expected == spec["files"][path] == digest,
            "different original verifier and independent Git blob byte pins")
    url = f"https://api.github.com/repos/{ONLINE_GIT_BLOB['repo']}/git/blobs/{git}"
    request = urllib.request.Request(url, headers={
        "Accept": "application/vnd.github+json",
        "X-GitHub-Api-Version": "2022-11-28",
        "User-Agent": "rusty-gopher-pinned-original-test-input",
    })
    # One exact public request for the same transient original input.
    # CI may supply its existing contents:read job token only for this
    # exact owner and blob route. Never forward credentials on redirects
    # or through environment proxies; do not retry or fall back.
    if blob_token is None:
        opener = urllib.request.build_opener(NoGitBlobRedirect())
    else:
        request.add_unredirected_header("Authorization", "Bearer " + blob_token)
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoGitBlobRedirect())
    try:
        with opener.open(request, timeout=15) as response:
            require(response.geturl() == url and response.status == 200,
                    "different exact public Git blob response")
            raw = response.read(8193)
    except Exception as failure:
        if blob_token is None:
            raise
        # Keep authenticated transport failures precise but never
        # expose request/header values or a server-controlled message.
        code = failure.code if isinstance(failure, urllib.error.HTTPError) else None
        if type(code) is int and 100 <= code <= 599:
            raise RuntimeError(f"exact authenticated pinned Git blob request failed (HTTP {code})") from None
        raise RuntimeError("exact authenticated pinned Git blob request failed") from None
    require(len(raw) <= 8192, "overlong pinned Git blob response")
    def closed_object(pairs):
        obj = {}
        for key, value in pairs:
            require(key not in obj, "duplicate pinned Git blob response key")
            obj[key] = value
        return obj
    result = json.loads(raw, object_pairs_hook=closed_object)
    require(type(result) is dict and result.get("sha") == git
            and type(result.get("size")) is int and result["size"] == size
            and result.get("url") == url and result.get("encoding") == "base64"
            and type(result.get("content")) is str,
            "different immutable public Git blob identity/encoding")
    content = result["content"].replace("\n", "").replace("\r", "")
    data = base64.b64decode(content.encode("ascii"), validate=True)
    git_digest = hashlib.sha1(b"blob " + str(len(data)).encode("ascii") + b"\0" + data).hexdigest()
    require((len(data), git_digest, sha(data)) == (size, git, digest),
            "different exact original Git blob bytes")
    return data


def original(spec, path, digest, checkouts, git_blob=False, blob_token=None):
    require(git_blob or blob_token is None, "unexpected credential outside exact online Git blob route")
    if git_blob:
        require(checkouts is None, "explicit online Git blob route cannot replace a supplied local input")
        data = online_git_blob(spec, path, digest, blob_token)
    elif checkouts:
        data = (checkouts / spec["slug"] / path).read_bytes()
    else:
        url = f"https://raw.githubusercontent.com/{spec['repo']}/{spec['commit']}/{quote(path)}"
        with urllib.request.urlopen(url, timeout=15) as response:
            require(response.geturl() == url, "raw source request redirected")
            data = response.read(16385)
    require(len(data) <= 16384 and sha(data) == digest, "pinned original differs: " + spec["repo"] + "/" + path)
    return data


def test_passed(stdout, test):
    return (re.search(rb"(?m)^test [^\r\n]*\bg_" + re.escape(test.encode()) + rb" \.\.\. ok$", stdout)
            and b"1 passed; 0 failed; 0 ignored" in stdout)


def tree_digests(root):
    return {p.relative_to(root).as_posix(): sha(p.read_bytes()) for p in root.rglob("*") if p.is_file()}


def insertion(path, marker, offset, line):
    raw = path.read_bytes()
    req_marker = marker.encode()
    require(raw.count(req_marker) == 1, "ambiguous positive witness anchor: " + path.name)
    point = raw.index(req_marker) + offset
    injected = line.encode()
    changed = raw[:point] + injected + raw[point:]
    require(changed[:point] + changed[point+len(injected):] == raw, "not an insertion-only witness")
    path.write_bytes(changed)


def witness_events(stderr):
    records = []
    for line in stderr.decode().splitlines():
        data = line.split("\t")
        if data[0] == "RG_CASE" and len(data) == 6:
            records.append(["row", int(data[1]), *data[2:5], json.loads(data[5])])
        elif data[0] == "RG_DONE" and len(data) == 2:
            records.append(["subtest-passed", data[1]])
        else:
            raise RuntimeError("unexpected positive witness stderr: " + repr(line))
    return records


def verify_witness(label, spec, crate, test_file, out, native):
    # Never build the witness in the original crate or replace the primary test.
    witness = out/(label+"-row-witness")
    originals = tree_digests(crate)
    rel_test = test_file.relative_to(crate).as_posix()
    shutil.copytree(crate, witness)
    bind, matrix, want, rows = ROWS[label]
    named = bool(spec["subtests"])
    require(len(rows) == spec["cases"] and [n.replace(" ", "_") for n, _, _ in rows if n != "-"] == spec["subtests"],
            "positive witness does not describe all source cases")
    comparison = f"if (g_got != (({bind}).clone()).{want}) {{".encode()
    require((witness/rel_test).read_bytes().count(comparison) == 1, "missing original comparison")
    marker = "\n}\n}\n}); if !_g_ok" if named else "\n}\n}\n}\n}\n})();"
    case_name = bind+".g_name" if named else '"-"'
    # Still inside the actual row/callback, after the original comparison.
    line = (f"let _rg_witness_matrix: Vec<Vec<i64>> = {bind}.{matrix}.to_vec().iter().map(|r| r.to_vec()).collect();\n"
            f'eprintln!("RG_CASE\\t{{}}\\t{{}}\\t{{}}\\t{{}}\\t{{:?}}", _gri, {case_name}, g_got, {bind}.{want}, _rg_witness_matrix);\n')
    insertion(witness/rel_test, marker, len("\n}\n"), line)
    edited = {rel_test}
    if named:
        runtime = "src/go_subtest.rs"
        insertion(witness/runtime, "    !failed.get()\n}", 0,
                  '    if !failed.get() { eprintln!("RG_DONE\\t{}", name); }\n')
        edited.add(runtime)
    trace_sources = tree_digests(witness)
    require(trace_sources.keys() == originals.keys() and
            {path for path in originals if originals[path] != trace_sources[path]} == edited,
            "positive witness changed unrelated generated source")
    changes = {path: dict(original_sha256=originals[path], witness_sha256=trace_sources[path])
               for path in sorted(edited)}
    expected = []
    for i, (name, value, cells) in enumerate(rows):
        expected.append(["row", i, name, value, value, cells])
        if named:
            expected.append(["subtest-passed", name])
    target = out/(label+"-witness-target")
    env = native | {"CARGO_TARGET_DIR": str(target)}
    profiles = {}
    for mode in ("debug", "release"):
        tag = label+"-positive-witness-"+mode
        release = ["--release"] if mode == "release" else []
        build = run(tag+"-build", ["cargo", "test", "--no-run", "--offline", "--locked",
                                  "--message-format=json", *release], witness, env, out)
        bins = [Path(row["executable"]).resolve() for line in build.splitlines() if
                (row := json.loads(line)).get("reason") == "compiler-artifact"
                and row.get("profile", {}).get("test") and row.get("executable")]
        require(len(bins) == 1 and bins[0].is_relative_to(target), "wrong positive witness binary")
        stdout = run(tag, [bins[0], "--test-threads=1", "--nocapture"], witness, native, out)
        require(test_passed(stdout, spec["unit"]), "original root failed in positive witness")
        trace = (out/(tag+".stderr")).read_bytes()
        cases = witness_events(trace)
        require(cases == expected, "missing, duplicate or misbound positive runtime events: " + label + ": " + repr(cases))
        profiles[mode] = dict(events=cases, stderr_sha256=sha(trace), executable_sha256=sha(bins[0].read_bytes()))
    require(tree_digests(crate) == originals, "positive witness altered original generated crate")
    return dict(kind="separate positive instrumentation", source_edits=changes, profiles=profiles)


def verify(label, spec, c, out, g, native, checkouts, git_blob=False, blob_token=None):
    src = out / (label + "-input")
    crate = out / (label + "-rust")
    for path, digest in spec["files"].items():
        dst = src / path
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(original(spec, path, digest, checkouts, git_blob, blob_token))
    target = "./" + spec["dir"]
    test = spec["unit"]
    result = run(label + "-go", ["go", "test", "-p=1", "-mod=readonly", "-json", "-count=1", "-run",
                "^" + re.escape(test) + "$", target], src, g, out)
    passed = [x["Test"] for row in result.splitlines() if (x := json.loads(row)).get("Action") == "pass" and x.get("Test")]
    names = {test} | {f"{test}/{n}" for n in spec["subtests"]}
    require(len(passed) == len(names) and set(passed) == names, "wrong original Go unit verdicts: " + label)
    run(label + "-translate", [c, "translate", "--source", src, "--package", target, "--tests", "unit-examples",
                               "--postprocess", "none", "--out", crate], src, g, out)
    manifest = json.loads((crate/"go2rust-manifest.json").read_bytes())["files"]
    expected = set(spec["files"]) - {"go.mod"}
    require(len(manifest) == 2 and {f["go"] for f in manifest} == expected, "wrong translated source set")
    mapped = {}
    for f in manifest:
        path = (crate / f["rust"]).resolve()
        role = "test" if f["go"].endswith("_test.go") else "production"
        require(path.is_relative_to(crate) and path.is_file() and f["role"] == role
                and f["sha256"] == spec["files"][f["go"]], "wrong counterpart for " + f["go"])
        mapped[role] = path
    sel = json.loads((crate/"go2rust-test-selection.json").read_bytes())
    require([(r["name"], r["kind"]) for r in sel["roots"] if r["selected"]] == [(test, "unit")],
            "wrong original Rust root selection")
    body = mapped["test"].read_bytes()
    require(body.count(b"#[test]") == 1 and body.count(b"Slice<crate::go_slice::Slice<i64>>>::literal") == spec["cases"],
            "emitted original root or table rows were omitted")
    require(not spec["subtests"] or b"crate::go_subtest::run" in body, "missing original named subtest logic")
    require(not (crate/"go2rust-append-profile.json").exists() and not any(crate.rglob("*.go")),
            "unexpected explicit heap profile or Go input in generated crate")
    src.rename(out / (label + "-input-retired"))
    require(not src.exists(), "input directory still available for generated build")
    env = native | {"CARGO_TARGET_DIR": str(out/(label+"-target"))}
    for mode in ("debug", "release"):
        release = ["--release"] if mode == "release" else []
        stdout = run(label + "-" + mode, ["cargo", "test", "--offline", "--locked", *release,
                                            "--", "--test-threads=1"], crate, env, out)
        require(test_passed(stdout, test), "wrong original generated Rust unit verdict: " + label)
    witness = verify_witness(label, spec, crate, mapped["test"], out, native)
    return dict(repo=spec["repo"], revision=spec["commit"], original_unit=test, original_cases=spec["cases"],
                native_go_passes=passed, rust_debug="pass", rust_release="pass",
                original_file_sha256=spec["files"], generated_test_sha256=sha(body), manifest=manifest,
                positive_witness=witness)


def main():
    # Isolate the private single-step CI credential before any child
    # Go/Rust/native environment is constructed. Never pass it to a
    # process, evidence file, or another source transport.
    blob_token = os.environ.pop("RG_PINNED_PUBLIC_BLOB_TOKEN", None)
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--inputs", type=Path, help="local pinned source snapshots; default is offline when supplied")
    p.add_argument("--online-owner", action="append", default=[],
                   choices=sorted(spec["slug"] for spec in CORPUS.values()),
                   help="explicit existing pinned owner still acquired transiently; exact Git blob API for the single unmirrored owner, no automatic fallback")
    p.add_argument("--compiler-sha256")
    p.add_argument("--ci-checkout", action="store_true", help="record/check current CI checkout provenance")
    a = p.parse_args()
    online_owners = set(a.online_owner)
    require(len(online_owners) == len(a.online_owner) and (not online_owners or a.inputs is not None),
            "explicit online owner requires local --inputs and must be unique")
    ci_blob_route = a.ci_checkout and "minearithmeticop" in online_owners
    if ci_blob_route:
        require(online_owners == {"minearithmeticop"} and a.inputs is not None
                and os.environ.get("GITHUB_ACTIONS") == "true"
                and os.environ.get("GITHUB_REPOSITORY") == "tree-db/rusty-gopher"
                and isinstance(blob_token, str) and bool(blob_token)
                and all(33 <= ord(ch) <= 126 for ch in blob_token),
                "exact CI pinned public Git blob route requires its private read-only job token")
    else:
        require(blob_token is None, "unexpected private token outside exact CI pinned Git blob route")
    c = a.compiler.resolve(strict=True)
    compiler_sha = sha(c.read_bytes())
    require(not a.ci_checkout or a.compiler_sha256, "CI requires the compiler digest")
    if a.compiler_sha256:
        require(compiler_sha == a.compiler_sha256, "compiler digest mismatch")
    out = a.output.absolute()
    out.mkdir()
    for name in ("tmp", "tools", "home", "cargo-home"):
        (out/name).mkdir()
    go = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="",
                           GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           TMPDIR=str(out/"tmp"), GOTMPDIR=str(out/"tmp"), LC_ALL="C")
    require(run("go-version", ["go", "version"], out, go, out) == b"go version go1.26.3 linux/amd64\n",
            "unexpected Go toolchain")
    meta = run("compiler-info", ["go", "version", "-m", c], out, go, out)
    require(meta.splitlines()[0].endswith(b": go1.26.3") and
            all(b"build\t"+x in meta for x in (b"CGO_ENABLED=0", b"GOAMD64=v1", b"GOARCH=amd64", b"GOOS=linux")),
            "wrong translator build profile")
    if a.ci_checkout:
        top = run("compiler-source", ["git", "show", "-s", "--format=%H%n%T", "HEAD"], Path.cwd(), go, out)
        revtree = top.decode().splitlines()
        require(len(revtree) == 2 and all(re.fullmatch("[0-9a-f]{40}", h) for h in revtree)
                and revtree[0] == os.environ.get("GITHUB_SHA") and b"build\tvcs." not in meta,
                "wrong exact CI checkout or compiler build mode")
    else:
        revtree = None
    rustbin = Path(run("rust-sysroot", ["rustc", "--print", "sysroot"], out, go, out).decode().strip())/"bin"
    for n in ("cargo", "rustc", "rustdoc"):
        (out/"tools"/n).symlink_to((rustbin/n).resolve(strict=True))
    for n in ("cc", "gcc", "as", "ld", "ar"):
        (out/"tools"/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
    native = dict(PATH=str(out/"tools"), HOME=str(out/"home"), TMPDIR=str(out/"tmp"), LC_ALL="C",
                  CARGO_HOME=str(out/"cargo-home"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
    require(shutil.which("go", path=native["PATH"]) is None, "Go present in generated runtime PATH")
    for n in ("rustc", "cargo"):
        require(run(n+"-version", [n, "--version"], out, native, out).split()[:2] == [n.encode(), b"1.93.1"],
                "unexpected " + n)
    inputs = a.inputs.resolve() if a.inputs else None
    results = {label: verify(label, spec, c, out, go, native,
                             None if spec["slug"] in online_owners else inputs,
                             git_blob=(spec["slug"] == "minearithmeticop" and spec["slug"] in online_owners),
                             blob_token=blob_token if ci_blob_route and spec["slug"] == "minearithmeticop" else None)
               for label, spec in CORPUS.items()}
    del blob_token
    require(sha(c.read_bytes()) == compiler_sha, "compiler changed during replay")
    receipt = dict(provenance=revtree, compiler_sha256=compiler_sha, profile="default", go_free_rust=True, results=results)
    if online_owners:
        receipt["source_input_modes"] = {spec["slug"]: "pinned_online" if spec["slug"] in online_owners else "local_pinned"
                                         for spec in CORPUS.values()}
        receipt["source_input_transport"] = {
            spec["slug"]: ("pinned_git_blob_api" if spec["slug"] == "minearithmeticop"
                           else "pinned_raw_https") if spec["slug"] in online_owners else "local_pinned"
            for spec in CORPUS.values()
        }
    if ci_blob_route:
        receipt["source_input_authentication"] = {"minearithmeticop": "github_actions_read_token"}
    (out/"receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2)+"\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
