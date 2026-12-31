"""Required Rusty Gopher checks. No network, downloads, mutations of inputs, or model calls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
# These are specimens, archived results or intentionally incomplete Go programs,
# not first-party packages. Every other tracked Go source directory is admitted.
DATA = {"benchmarks", "branch-proof", "evidence", "fixtures", "generated",
        "mapped-branch-proof", "oracle", "upstream"}
PROFILE = dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", GOTOOLCHAIN="local", GOTELEMETRY="off",
               CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", CARGO_NET_OFFLINE="true",
               CARGO_INCREMENTAL="0", CARGO_TERM_COLOR="never")
TESTS = {"TestPrimes", "TestComposite"}


def check(ok, message):
    if not ok:
        raise RuntimeError(message)


def run(*args, cwd=ROOT, env=None, capture=False):
    args = [str(x) for x in args]
    env = env if env is not None else {**os.environ, **PROFILE}
    print("+", " ".join(args), flush=True)
    result = subprocess.run(args, cwd=cwd, env=env,
                            stdout=subprocess.PIPE if capture else None,
                            stderr=subprocess.PIPE if capture else None)
    if result.returncode:
        if capture:
            import sys
            sys.stderr.buffer.write(result.stdout + result.stderr)
        result.check_returncode()
    return result.stdout


def packages(paths):
    result = set()
    for filename in paths:
        p = Path(filename)
        if (p.suffix != ".go" or p.parts[0] in DATA or any(
                d == "testdata" or d == "vendor" or d.startswith((".", "_"))
                for d in p.parts[:-1])):
            continue
        result.add("." if p.parent == Path(".") else "./" + p.parent.as_posix())
    return sorted(result)


def go_checks(cli, race=False):
    tracked = run("git", "ls-files", "-z", capture=True).decode().split("\0")
    pkgs = packages(filter(None, tracked))
    check("." in pkgs, "root CLI disappeared from first-party packages")
    print("First-party Go packages:", " ".join(pkgs), flush=True)
    base = {**os.environ, **PROFILE}
    check(run("go", "version", env=base, capture=True).strip() ==
          b"go version go1.26.3 linux/amd64", "wrong qualification Go toolchain")
    if not race:
        run("go", "build", "-trimpath", "-buildvcs=false", "-o", cli, ".", env=base)
        run("go", "vet", *pkgs, env=base)
    if race:
        base["CGO_ENABLED"] = "1"
    args = ["go", "test", "-buildvcs=false", "-count=1", "-timeout=30m" if race else "-timeout=45m", "-json"]
    test_env = {**base, "RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST": "1"}
    rows = [json.loads(line) for line in run(*(args + (["-race"] if race else []) + pkgs),
                                            env=test_env, capture=True).splitlines()]
    skipped = [f"{r['Package']}/{r['Test']}" for r in rows
               if r["Action"] == "skip" and "Test" in r]
    passed = [r for r in rows if r["Action"] == "pass" and "Test" in r and "/" not in r["Test"]]
    check(any(r["Package"].endswith("/internal/compiler")
              and r["Test"] == "TestCompilerCapacityFactsFailClosed" for r in passed),
          "the moved compiler capacity fixture did not run")
    check(not skipped, "unexpected skipped Go tests: " + repr(skipped))
    print(f"{len(passed)} Go test roots passed; {len(skipped)} skipped", flush=True)


def core_go_roots_module():
    # -I excludes the script directory from sys.path. Load the exact sibling.
    import importlib.util
    path = Path(__file__).with_name("core_go_roots.py")
    spec = importlib.util.spec_from_file_location("core_go_roots", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def go_root_capture(label, args, env, timeout, cwd=ROOT):
    # Separate bounded process group; only print the fixed phase, not a long regex.
    import signal
    import sys
    print("+", label, flush=True)
    proc = subprocess.Popen([str(x) for x in args], cwd=cwd, env=env,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        stdout, stderr = proc.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(proc.pid, signal.SIGTERM)
        except ProcessLookupError:
            pass
        try:
            stdout, stderr = proc.communicate(timeout=10)
        except subprocess.TimeoutExpired:
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            stdout, stderr = proc.communicate(timeout=10)
        sys.stderr.buffer.write(stdout + stderr)
        raise RuntimeError(f"{label}: timed out") from None
    if proc.returncode:
        sys.stderr.buffer.write(stdout + stderr)
        raise subprocess.CalledProcessError(proc.returncode, label)
    return stdout


def go_root_json_objects(raw):
    # Go list -json emits a concatenated sequence of package objects.
    def unique(pairs):
        d = {}
        for key, value in pairs:
            check(key not in d, "duplicate Go JSON key")
            d[key] = value
        return d
    decoder = json.JSONDecoder(object_pairs_hook=unique)
    text = raw.decode("utf-8")
    rows, offset = [], 0
    while offset < len(text):
        while offset < len(text) and text[offset].isspace():
            offset += 1
        if offset == len(text):
            break
        value, offset = decoder.raw_decode(text, offset)
        check(isinstance(value, dict), "nonobject Go JSON row")
        rows.append(value)
    return rows


GO_ROOT_SELECTED_FILES = (
    "GoFiles", "CgoFiles", "CFiles", "CXXFiles", "MFiles", "HFiles", "FFiles",
    "SFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles", "EmbedFiles",
    "TestGoFiles", "XTestGoFiles", "TestEmbedFiles", "XTestEmbedFiles",
)


def go_root_source_snapshot(root, pkgs, raw, q):
    """Project actual selected package ownership and physical selected bytes."""
    root = root.resolve(strict=True)
    expected = {}
    for p in pkgs:
        path = root / p
        check(path.is_dir() and path.resolve(strict=True) == path
              and (path == root or root in path.parents) and path not in expected,
              "invalid first-party directory census")
        expected[path] = p
    check(len(expected) == len(pkgs) and "." in pkgs and root in expected,
          "invalid first-party directory census")
    dirs, meta, selection, physical, tests = {}, {}, {}, {}, {}
    def physical_file(path):
        check(path.is_file() and not path.is_symlink() and path.resolve(strict=True) == path
              and root in path.parents, "selected physical source escaped checkout")
        data = path.read_bytes()
        rel = path.relative_to(root).as_posix()
        pin = {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}
        check(rel not in physical or physical[rel] == pin, "selected source changed during census")
        physical[rel] = pin
        return rel, data
    rows = go_root_json_objects(raw)
    check(len(rows) == len(expected), "incomplete actual first-party go list")
    for row in rows:
        check(not row.get("Error") and not row.get("DepsErrors") and not row.get("Incomplete")
              and not row.get("Standard"), "failed/nonlocal first-party package metadata")
        directory = Path(row["Dir"])
        package = row["ImportPath"]
        check(directory in expected and directory.resolve(strict=True) == directory
              and package not in meta and expected[directory] not in dirs,
              "unexpected/duplicate actual first-party package")
        module = row.get("Module", {})
        check(module.get("Main") is True and Path(module.get("Dir", "")) == root,
              "first-party package is not in checked-out main module")
        rel = expected[directory]
        dirs[rel] = package
        fields = {}
        for field in GO_ROOT_SELECTED_FILES:
            names = row.get(field, [])
            check(isinstance(names, list) and all(isinstance(n, str) and n for n in names)
                  and len(names) == len(set(names)), "invalid selected file roster")
            if field in ("TestGoFiles", "XTestGoFiles", "GoFiles", "CgoFiles"):
                check(all(Path(n).name == n and n.endswith(".go") for n in names),
                      "invalid selected Go file path")
            fields[field] = sorted(names)
            for name in names:
                leaf = Path(name)
                check(not leaf.is_absolute() and ".." not in leaf.parts, "invalid selected file path")
                source, data = physical_file(directory / leaf)
                if field in ("TestGoFiles", "XTestGoFiles"):
                    check(source not in tests, "duplicate selected test source")
                    tests[source] = data
        meta[package] = not (fields["TestGoFiles"] or fields["XTestGoFiles"])
        selection[package] = {"directory": rel, "files": fields}
    check(set(dirs) == set(pkgs) and q.COMPILER == dirs.get("./internal/compiler"),
          "wrong actual first-party package ownership")
    main = dirs["."]
    check(all(name == (main if rel == "." else main + "/" + rel.removeprefix("./"))
              for rel, name in dirs.items()), "noncanonical first-party import path")
    physical_file(root / "go.mod")
    if (root / "go.sum").exists() or (root / "go.sum").is_symlink():
        physical_file(root / "go.sum")
    return dirs, meta, q.sha({"selection": selection, "physical": physical})


def go_root_resolved_test_source(root, pkgs, plain_raw, direct_raw, expected, tracked_paths, q):
    """Preserve plain selected source and bind Go's resolved test-only embeds."""
    check(go_root_source_snapshot(root, pkgs, plain_raw, q) == expected,
          "plain selected source changed before registry resolution")
    dirs, meta, _ = expected
    tested = go_root_source_snapshot(root, pkgs, direct_raw, q)
    check(tested[:2] == (dirs, meta), "test source package ownership differs")
    ordinary = {r["ImportPath"]: r for r in go_root_json_objects(plain_raw)}
    resolved = {r["ImportPath"]: r for r in go_root_json_objects(direct_raw)}
    check(set(ordinary) == set(resolved) == set(meta), "incomplete test source projection")
    test_embed_fields = {"TestEmbedFiles": "TestEmbedPatterns", "XTestEmbedFiles": "XTestEmbedPatterns"}
    pattern_fields = ("EmbedPatterns", "TestEmbedPatterns", "XTestEmbedPatterns")
    pattern_selection, embed_selection = {}, {}
    for p in ordinary:
        a, b = ordinary[p], resolved[p]
        pattern_selection[p], embed_selection[p] = {}, {}
        for field in pattern_fields:
            x, y = a.get(field, []), b.get(field, [])
            check(isinstance(x, list) and isinstance(y, list)
                  and all(isinstance(n, str) and n for n in x + y)
                  and sorted(x) == sorted(y), "test source embed patterns differ")
            pattern_selection[p][field] = sorted(y)
        for field in GO_ROOT_SELECTED_FILES:
            before, after = sorted(a.get(field, [])), sorted(b.get(field, []))
            if field not in test_embed_fields:
                check(before == after, "test source ordinary selected files differ")
                continue
            patterns = b.get(test_embed_fields[field], [])
            # cmd/go resolves these only when it constructs the test package.
            # Never drop already selected embed bytes; bind all actual resolved
            # files to tracked checkout owners via the physical snapshot above.
            check(set(before) <= set(after) and bool(patterns) == bool(after)
                  and (not after or not meta[p]), "invalid resolved test-only embed roster")
            directory = Path(b["Dir"]).relative_to(root.resolve(strict=True))
            check(all((directory / n).as_posix() in tracked_paths for n in after),
                  "resolved test-only embed is not tracked source")
            embed_selection[p][field] = after
    return {"source_sha256": tested[2], "embed_patterns_sha256": q.sha(pattern_selection),
            "test_embed_files_sha256": q.sha(embed_selection)}


def go_root_registry_snapshot(root, pkgs, dirs, meta, source_sha, plain_raw, tracked_paths,
                              observer, cache, env, q, mode):
    """Authenticate the actual Go 1.26.3 synthetic test-main registry source.
    This metadata command does not execute any selected package test binary.
    """
    raw = go_root_capture("actual Go synthetic test-main source metadata",
                          ["go", "list", "-test", "-json", *pkgs], env, 300, cwd=root)
    rows = go_root_json_objects(raw)
    by_import = {}
    for row in rows:
        package = row.get("ImportPath")
        check(isinstance(package, str) and package and package not in by_import
              and not row.get("Error") and not row.get("DepsErrors") and not row.get("Incomplete"),
              "invalid/duplicate synthetic test package metadata")
        by_import[package] = row
    check(set(meta) <= set(by_import), "missing actual direct source rows")
    direct = [by_import[p] for p in sorted(meta)]
    direct_raw = json.dumps(direct[0]).encode() + b"".join(
        b"\n" + json.dumps(row).encode() for row in direct[1:])
    resolved_source = go_root_resolved_test_source(
        root, pkgs, plain_raw, direct_raw, (dirs, meta, source_sha), tracked_paths, q)
    docs, pins, consumed = {}, {}, set(meta)
    for p, no_tests in meta.items():
        generated = by_import.get(p + ".test")
        if no_tests:
            check(generated is None, "unexpected test main for no-test package")
            docs[p] = {"roots": [], "tests": [], "fuzz": [], "examples": [], "benchmarks": [], "custom": False}
            pins[p] = None
            continue
        check(generated is not None and generated.get("Name") == "main"
              and not generated.get("ForTest") and not generated.get("DepOnly")
              and generated.get("Dir") == by_import[p]["Dir"]
              and isinstance(generated.get("GoFiles"), list)
              and len(generated["GoFiles"]) == 1
              and isinstance(generated["GoFiles"][0], str),
              "invalid synthetic test-main selection")
        consumed.add(p + ".test")
        path = Path(generated["GoFiles"][0])
        check(path.is_absolute() and path.is_file() and not path.is_symlink()
              and path.resolve(strict=True) == path and cache in path.parents
              and path.stat().st_uid == os.getuid(), "synthetic source escaped owned registry cache")
        data = path.read_bytes()
        digest = hashlib.sha256(data).hexdigest()
        check(0 < len(data) <= 2 * 1024 * 1024
              and path == cache / digest[:2] / (digest + "-d"),
              "invalid content-addressed synthetic source")
        output = go_root_capture("inspect actual Go synthetic main source",
                                 [observer, path, p, dirs["."]], env, 30, cwd=root)
        doc = go_root_json_objects(output)
        check(len(doc) == 1 and path.read_bytes() == data, "synthetic source changed during inspection")
        docs[p] = doc[0]
        pins[p] = {"bytes": len(data), "sha256": digest}
    # go list -test may also report test-specific dependency variants; they
    # provide no root authority and must be explicitly tied to a selected owner.
    for package in set(by_import) - consumed:
        owner = by_import[package].get("ForTest")
        check(owner in meta and not meta[owner] and package.endswith(" [" + owner + ".test]"),
              "unrecognized test-specific package metadata")
    return q.source_registry(meta, docs, mode), pins, resolved_source


def go_root_real_fixture(root, observer, cache, env, q, tracked_paths, temp):
    """Small actual Go regression of the same source registry and shard gates.
    Only Core A runs it; the fixture lives outside first-party package census.
    """
    prefix = "tooling/ci/testdata/core_go_registry/"
    fixture_source = root / prefix
    fixture_tracked = {p[len(prefix):] for p in tracked_paths if p.startswith(prefix)}
    check(fixture_tracked == {
        "go.mod", "main.go", "internal/compiler/compiler.go",
        "internal/compiler/compiler_test.go", "internal/compiler/compiler_external_test.go",
        "internal/compiler/testdata/fixture.txt", "internal/compiler/testdata/external.txt",
        "custom/custom.go", "custom/custom_test.go"}, "wrong real registry fixture roster")

    def snapshot(directory):
        check(directory.is_dir() and not directory.is_symlink(), "missing real registry fixture")
        result = {}
        for path in sorted(directory.rglob("*")):
            check(not path.is_symlink(), "symlink in real registry fixture")
            if path.is_dir():
                continue
            check(path.is_file(), "nonregular real registry fixture input")
            data = path.read_bytes()
            result[path.relative_to(directory).as_posix()] = {
                "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest(),
                "mode": path.stat().st_mode & 0o777}
        check(set(result) == fixture_tracked, "real registry fixture physical roster differs")
        return result

    before = snapshot(fixture_source)
    fixture = temp / "registry-fixture"
    shutil.copytree(fixture_source, fixture)
    check(snapshot(fixture) == before, "real fixture copy differs")
    marker = temp / "registry-fixture-custom-entry"
    fixture_env = {**env, "RG_CORE_FIXTURE_MARKER": str(marker), "RG_CORE_FIXTURE_SKIP": "0"}
    custom = "example.invalid/go2rust/custom"
    other = "example.invalid/go2rust"
    normal = [".", "./internal/compiler"]
    whole_pkgs = packages(fixture_tracked)
    check(whole_pkgs == [".", "./custom", "./internal/compiler"], "wrong fixture Go package roster")
    names = sorted([q.CAPACITY, "TestMain", "TestCase2", "TestÉtat", "Test中2_١",
                    "TestNested", "Test外", "FuzzÉtat", "Example"])
    expected = {other: [], q.COMPILER: names}
    identity = {"commit": "0" * 40, "tree": "1" * 40, "compiler": "2" * 64}

    def no_marker():
        check(not marker.exists() and not marker.is_symlink(), "fixture custom TestMain unexpectedly executed")

    def registry(pkgs, mode):
        plain = go_root_capture("fixture actual plain Go source metadata", ["go", "list", "-json", *pkgs],
                                fixture_env, 90, cwd=fixture)
        dirs, meta, source = go_root_source_snapshot(fixture, pkgs, plain, q)
        roster, pins, resolved = go_root_registry_snapshot(
            fixture, pkgs, dirs, meta, source, plain, fixture_tracked,
            observer, cache, fixture_env, q, mode)
        check(resolved["source_sha256"] != source, "actual test-only fixture embeds not resolved")
        embeds = {p: {"TestEmbedFiles": [], "XTestEmbedFiles": []} for p in meta}
        embeds[q.COMPILER] = {"TestEmbedFiles": ["testdata/fixture.txt"],
                              "XTestEmbedFiles": ["testdata/external.txt"]}
        check(resolved["test_embed_files_sha256"] == q.sha(embeds), "actual resolved fixture embed roster differs")
        return roster, meta, q.sha({"selected": source, "resolved_test": resolved, "synthetic_main": pins})

    roster, meta, source = registry(normal, "split")
    check(roster["roots"] == expected, "real fixture root registry differs")
    no_marker()
    args = ["go", "test", "-buildvcs=false", "-count=1", "-p=1", "-timeout=60s", "-json"]
    listed = go_root_json_objects(go_root_capture("fixture actual compiled root list",
                                 args + ["-list", "^(Test|Example|Fuzz)", *normal],
                                 fixture_env, 90, cwd=fixture))
    check(q.discover_list(meta, listed) == roster, "real fixture compiled root registry differs")
    receipts = []
    for i, role in enumerate(q.ROLES):
        part = q.split(roster, "split")[i]
        rows = []
        if i == 0:
            rows.extend(go_root_json_objects(go_root_capture("fixture no-test package",
                        args + ["."], fixture_env, 90, cwd=fixture)))
        rows.extend(go_root_json_objects(go_root_capture("fixture exact assigned Go roots",
                    args + ["-run", q.exact_selector(part[q.COMPILER]), "./internal/compiler"],
                    fixture_env, 90, cwd=fixture)))
        receipts.append(q.receipt(roster, "split", role, identity, source, rows))
    split_result = q.gate(q.pack_roster(roster), receipts, "split", identity)
    check(split_result["roots"] == len(names), "fixture split receipt differs")
    no_marker()

    # Native go test exits zero for this intentional subtest skip. The real
    # same gate must nonetheless reject the full escaped package/test identity.
    skipped = go_root_json_objects(go_root_capture("fixture intentional Go subtest skip",
                  args + ["-run", q.exact_selector(["TestNested"]), "./internal/compiler"],
                  {**fixture_env, "RG_CORE_FIXTURE_SKIP": "1"}, 90, cwd=fixture))
    try:
        q.check_actual({q.COMPILER: ["TestNested"]}, set(), skipped)
    except ValueError as exc:
        check(str(exc) == f"unexpected skipped Go test package={q.COMPILER!r} test={'TestNested/child'!r} action=skip",
              "fixture skip rejection lost exact identity")
    else:
        raise RuntimeError("fixture skipped subtest was accepted")
    no_marker()

    # A real custom entrypoint must be rejected in split mode before any
    # test process. Source inventory in whole mode must also leave it untouched.
    try:
        registry(whole_pkgs, "split")
    except ValueError as exc:
        check(str(exc) == "custom TestMain requires whole-process source review",
              "fixture custom split rejection differs")
    else:
        raise RuntimeError("fixture accepted custom TestMain in split")
    no_marker()
    whole, _, whole_source = registry(whole_pkgs, "whole")
    check(whole["roots"] == {**expected, custom: ["TestNested", "TestÉtat"]},
          "fixture whole registry differs")
    no_marker()
    rows = go_root_json_objects(go_root_capture("fixture unfiltered whole Go suite",
                                   args + whole_pkgs, fixture_env, 90, cwd=fixture))
    check(marker.is_file() and not marker.is_symlink() and marker.read_bytes() == b"one\n"
          and marker.stat().st_mode & 0o777 == 0o600, "fixture custom TestMain did not execute exactly once")
    whole_receipts = [q.receipt(whole, "whole", role, identity, whole_source, rows if i == 0 else [])
                      for i, role in enumerate(q.ROLES)]
    whole_result = q.gate(q.pack_roster(whole), whole_receipts, "whole", identity)
    check(whole_result["roots"] == len(names) + 2, "fixture whole receipt differs")
    again, _, again_source = registry(whole_pkgs, "whole")
    check(again == whole and again_source == whole_source and marker.read_bytes() == b"one\n",
          "fixture whole source inverse differs")
    check(snapshot(fixture_source) == before and snapshot(fixture) == before,
          "fixture source/input bytes changed")
    print("Real Go registry fixture: resolved internal/external test-only embeds, "
          f"exact Unicode split {split_result['parts']}, whole {whole_result['parts']}, "
          "custom TestMain once, escaped test-level skip rejected.", flush=True)
    return {"split": split_result, "whole": whole_result,
            "skip_identity_rejected": True, "custom_entrypoint_once": True,
            "source_inverse": True}


def go_shard_checks(cli, role):
    q = core_go_roots_module()
    mode = q.event_mode(os.environ.get("GITHUB_EVENT_NAME"), os.environ.get("GITHUB_REF"))
    check(role in q.ROLES, "invalid Core role")
    tracked = run("git", "ls-files", "-z", capture=True).decode()
    pkgs = packages(filter(None, tracked.split("\0")))
    check("." in pkgs, "root CLI disappeared from first-party packages")
    print("First-party Go packages:", " ".join(pkgs), flush=True)
    base = {**os.environ, **PROFILE}
    check(run("go", "version", env=base, capture=True).strip() ==
          b"go version go1.26.3 linux/amd64", "wrong qualification Go toolchain")
    test_env = {**base, "RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST": "1"}
    listing_args = ["go", "list", "-json", *pkgs]
    plain_raw = go_root_capture("actual first-party Go package metadata", listing_args, test_env, 180)
    dirs, meta, source_sha = go_root_source_snapshot(ROOT, pkgs, plain_raw, q)
    tracked_paths = set(filter(None, tracked.split("\0")))
    # Build only the authored AST observer in an owned scratch directory.
    # A private Go cache owns and authenticates cmd/go's generated main source.
    with tempfile.TemporaryDirectory(prefix="core-go-source-registry-") as scratch:
        temp = Path(scratch).resolve(strict=True)
        cache = temp / "cache"
        cache.mkdir(mode=0o700)
        registry_env = {**test_env, "GOCACHE": str(cache)}
        observer_source = Path(__file__).with_name("core_go_registry.go.txt")
        check(observer_source.is_file() and not observer_source.is_symlink(),
              "missing authored registry observer source")
        observer_bytes = observer_source.read_bytes()
        copied_observer = temp / "registry.go"
        with copied_observer.open("xb") as f:
            f.write(observer_bytes)
        observer = temp / "registry-observer"
        go_root_capture("build authored Go test-main registry observer",
                        ["go", "build", "-mod=readonly", "-p=1", "-trimpath", "-buildvcs=false",
                         "-o", observer, copied_observer], registry_env, 300)
        check(observer.is_file() and not observer.is_symlink(), "missing registry observer executable")
        observer_sha = hashlib.sha256(observer.read_bytes()).hexdigest()
        if role == "core_a":
            go_root_real_fixture(ROOT, observer, cache, registry_env, q, tracked_paths, temp)
            run("go", "build", "-trimpath", "-buildvcs=false", "-o", cli, ".", env=base)
            run("go", "vet", *pkgs, env=base)
        check(cli.is_file() and not cli.is_symlink(), "missing exact Core compiler")
        def identity():
            def git(rev):
                return run("git", "--no-replace-objects", "rev-parse", "--verify", rev,
                           capture=True).decode().strip()
            commit, tree = git("HEAD"), git("HEAD^{tree}")
            check(commit == os.environ.get("GITHUB_SHA"), "Core did not check out current event SHA")
            return {"commit": commit, "tree": tree, "compiler": hashlib.sha256(cli.read_bytes()).hexdigest()}
        before = identity()
        args = ["go", "test", "-buildvcs=false", "-count=1", "-timeout=45m", "-json"]
        roster, registry_pins, resolved_source = go_root_registry_snapshot(
            ROOT, pkgs, dirs, meta, source_sha, plain_raw, tracked_paths,
            observer, cache, registry_env, q, mode)
        if mode == "split":
            # source_registry has refused any actual custom TestMain before the
            # compiled listing process may enter its package.
            list_rows = go_root_json_objects(go_root_capture(
                "actual compiled Go test, example and fuzz-root registry",
                args + ["-list", "^(Test|Example|Fuzz)", *pkgs], test_env, 300))
            check(q.discover_list(meta, list_rows) == roster,
                  "compiled listing disagrees with actual synthetic source registry")
        part = q.split(roster, mode)[q.ROLES.index(role)]
        observed = []
        def execute(label, flags, targets):
            check(targets, "empty Go test invocation")
            observed.extend(go_root_json_objects(go_root_capture(label, args + flags + targets, test_env, 3000)))
        if mode == "whole":
            if role == "core_a":
                execute("unfiltered whole first-party Go suite", [], pkgs)
            else:
                check(not part, "unexpected whole-mode non-A work")
        else:
            if role == "core_a":
                others = [p for p in pkgs if dirs[p] != q.COMPILER]
                execute("unfiltered other first-party Go packages", [], others)
            compiler_paths = [p for p in pkgs if dirs[p] == q.COMPILER]
            check(len(compiler_paths) == 1, "wrong actual compiler test package")
            execute("exact assigned compiler Go roots", ["-run", q.exact_selector(part[q.COMPILER])], compiler_paths)
        proof = q.receipt(roster, mode, role, before,
                          q.sha({"selected": source_sha, "resolved_test": resolved_source,
                                 "synthetic_main": registry_pins}), observed)
        check(run("git", "ls-files", "-z", capture=True).decode() == tracked,
              "first-party tracked source roster changed")
        final_plain_raw = go_root_capture("final first-party Go package metadata", listing_args, test_env, 180)
        check(go_root_source_snapshot(ROOT, pkgs, final_plain_raw, q)
              == (dirs, meta, source_sha), "actual selected Go source custody changed")
        check(go_root_registry_snapshot(ROOT, pkgs, dirs, meta, source_sha, final_plain_raw, tracked_paths,
                                        observer, cache, registry_env, q, mode)
              == (roster, registry_pins, resolved_source), "actual synthetic/test source registry custody changed")
        check(observer_source.read_bytes() == observer_bytes
              and copied_observer.read_bytes() == observer_bytes
              and hashlib.sha256(observer.read_bytes()).hexdigest() == observer_sha,
              "registry observer changed")
        check(identity() == before, "Core Git/compiler identity changed during Go qualification")
    output = Path(os.environ["GITHUB_OUTPUT"])
    check(output.is_file() and not output.is_symlink(), "missing Core output file")
    with output.open("a", encoding="ascii") as f:
        if role == "core_a":
            f.write("go_roster=" + q.pack_roster(roster) + "\n")
        f.write("go_receipt=" + q.canonical(proof).decode("ascii") + "\n")
    print(f"{role}: {proof['actual_count']} of {proof['count']} Go test roots passed; 0 skipped ({mode})",
          flush=True)


def rust_names(output):
    names = set()
    for name in re.findall(rb"^test (\S+) \.\.\. ok$", output, re.M):
        leaf = name.decode().split("::")[-1]
        name = leaf.removeprefix("g_").replace("_", "").lower()
        check(name not in names, "duplicate generated test name")
        names.add(name)
    check(not re.search(rb"\.\.\. ignored\b|\b[1-9][0-9]* ignored;", output),
          "skipped generated Rust tests")
    return names


def parity(cli):
    env = {**os.environ, **PROFILE}
    check(cli.is_file(), f"missing built CLI: {cli}")
    for exe in ("cargo", "rustc", "rustfmt"):
        v = run(exe, "--version", env=env, capture=True).decode().strip()
        print(v)
        if exe != "rustfmt":
            check(v.split()[1] == "1.93.1", f"wrong {exe} version: {v}")
    fixture = ROOT / "tooling/ci/testdata/private-main"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-parity-") as temp:
        w = Path(temp)
        src = w / "go-source"
        shutil.copytree(fixture, src)
        rows = [json.loads(l) for l in run("go", "test", "-json", "-count=1", ".",
                                           cwd=src, env=env, capture=True).splitlines()]
        got = [r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r]
        check(sorted(got) == sorted(TESTS), f"incomplete original Go tests: {got}")
        run("go", "build", "-buildvcs=false", "-o", w/"go-bin", ".", cwd=src, env=env)
        original = subprocess.run([w/"go-bin"], cwd=w, env=env, capture_output=True)
        want = original.returncode, original.stdout, original.stderr
        check(want == (0, b"native 42\n", b""), f"unexpected reference output: {want!r}")
        for name, args in (("legacy", []), ("readable", ["--rust-layout", "readable"])):
            out = w/name
            # Omit --postprocess entirely: exercise the contributor's actual default.
            run(cli, "translate", "--source", src, "--package", ".", "--tests", "include",
                *args, "--out", out, env=env)
            receipt = json.loads((out/"go2rust-postprocess.json").read_text())
            check(receipt["mode"] == "fix" and receipt["cargo"].startswith("cargo 1.93.1 ")
                  and receipt["rustc"].startswith("rustc 1.93.1 ")
                  and receipt["rustfmt"].startswith("rustfmt "), "cargo-fix/format not proven")
            manifest = json.loads((out/"go2rust-manifest.json").read_text())
            check({r["go"] for r in manifest["files"]} == {"main.go","main_test.go"},
                  "missing production/test counterpart")
        shutil.rmtree(src)  # only the temporary copy
        tools = w/"native-tools"
        tools.mkdir()
        sysroot = Path(run("rustc", "--print", "sysroot", env=env, capture=True).decode().strip())
        for name in ("cargo", "rustc", "rustdoc"):
            (tools/name).symlink_to(sysroot/"bin"/name)
        for name in ("cc","gcc","as","ld","ar"):
            if location := shutil.which(name):
                (tools/name).symlink_to(location)
        native = {**env, "PATH":str(tools), "RUSTC":str(tools/"rustc")}
        check(not shutil.which("go", path=native["PATH"]), "Go visible in Rust test environment")
        for name in ("legacy", "readable"):
            out = w/name
            for profile, flags in (("debug", []), ("release", ["--release"])):
                e = {**native, "CARGO_TARGET_DIR": str(w/f"target-{name}")}
                stdout = run(tools/"cargo", "test", "--locked", "--offline", *flags, "--",
                             "--test-threads=1", cwd=out, env=e, capture=True)
                observed = rust_names(stdout)
                check(observed == {t.lower() for t in TESTS},
                      f"{name}/{profile}: wrong generated test names {observed}")
                run(tools/"cargo", "build", "--locked", "--offline", "--bins", *flags, cwd=out, env=e)
                meta = json.loads(run(tools/"cargo", "metadata", "--format-version=1", "--no-deps",
                                      "--locked", "--offline", cwd=out, env=e, capture=True))
                (binary,) = [t["name"] for p in meta["packages"] for t in p["targets"] if "bin" in t["kind"]]
                r = subprocess.run([w/f"target-{name}"/profile/binary], cwd=out, env=e, capture_output=True)
                check((r.returncode, r.stdout, r.stderr) == want, f"{name}/{profile}: Go/Rust differ")
                print(f"{name}/{profile}: matched Go program and both named Go tests", flush=True)

        recursive_list_capsule(cli, env, native, tools/"cargo", w)
        recursive_list_capsule(cli, env, native, tools/"cargo", w, outer=True)
        initialized_library_cli_smoke(cli, env, native, tools/"cargo", w)
        initialized_library_cli_smoke(cli, env, native, tools/"cargo", w, owned=True)
        guide_work = w / "public-guide-work"
        guide_work.mkdir()
        guide_alias = w / "public-guide-work-link"
        guide_alias.symlink_to(guide_work, target_is_directory=True)
        check(guide_alias.is_symlink() and guide_alias.resolve(strict=True) == guide_work.resolve(strict=True),
              "public guide symlink work-root regression not exercised")
        initialized_library_public_guide_smoke(cli, env, native, tools/"cargo", guide_alias)
        native_join_tls_smoke(cli, env, native, tools/"rustc", w)
        generated_carrier_compile_only(cli, env, native, tools/"cargo", w)
        from runpy import run_path
        manual_smoke = run_path(str(ROOT / "tooling/ci/manual_imported_library_smoke.py"))["run_manual_imported_library_smoke"]
        manual_smoke(ROOT, cli, env, native, tools/"cargo", w, run, check)
        ordinary_parity = run_path(str(ROOT / "tooling/ci/ordinary_command_parity.py"))["run_ordinary_command_parity"]
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immediate-method-parity",
                        expected_stderr=b"11 9 16 12 11 6\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-dynamic-reference-parity",
                        expected_stderr=b"13 22 11 13 11 6\n",
                        markers=("crate::go_interface::BoxBuilder", ".bind_method::<", ".method::<",
                                 "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_interface.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-method-pointer-worker-parity",
                        expected_stderr=b"4 9 9 15 15\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_map::Map<i64, i64>",
                                 "crate::go_shared_memory::SharedPtr<",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-retained-method-snapshot-parity",
                        expected_stderr=b"9 12 12 20 9 6 9 6 40 6\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-parity",
                        expected_stderr=(
                            b"wide 0 1 0 1 161 178 0 221 221 221 221 221 221 221 221 221 195 212\n"
                            b"wide 127 1 127 1 161 178 127 221 221 221 221 221 221 221 221 221 195 212\n"
                            b"wide 128 2 128 2 161 178 128 1 221 221 221 221 221 221 221 221 195 212\n"
                            b"wide 300 2 300 2 161 178 172 2 221 221 221 221 221 221 221 221 195 212\n"
                            b"wide 16383 2 16383 2 161 178 255 127 221 221 221 221 221 221 221 221 195 212\n"
                            b"wide 16384 3 16384 3 161 178 128 128 1 221 221 221 221 221 221 221 195 212\n"
                            b"wide 18446744073709551615 10 18446744073709551615 10 161 178 255 255 255 255 255 255 255 255 255 1 195 212\n"
                            b"short 2 16383 2 91 92 93 255 127 94 95\n"
                            b"discard 91 92 93 255 5 94 95\n"
                        ),
                        markers=("let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7", "let mut __rg_acc = 0u64"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-nonoverlap-parity",
                        expected_stderr=(
                            b"counts 300 2 3\n"
                            b"buffer 201 172 2 213 214 215 216 217 218 219 220 202 129 128 1 203 117 204\n"
                            b"counts 18446744073709551615 10 3\n"
                            b"buffer 201 255 255 255 255 255 255 255 255 255 1 202 129 128 1 203 117 204\n"
                        ),
                        markers=("let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-whole-guard-parity",
                        expected_stderr=(
                            b"nil true -1\n"
                            b"empty false -1\n"
                            b"view 0 -1 17 34 201 202 203 204 205 206 207 208 209 210 211 68\n"
                            b"view 9 -1 17 34 201 202 203 204 205 206 207 208 209 210 211 68\n"
                            b"view 10 10 17 34 255 255 255 255 255 255 255 255 255 1 211 68\n"
                            b"view 11 3 17 34 129 128 1 204 205 206 207 208 209 210 211 68\n"
                        ),
                        markers=("let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-suffix-guard-parity",
                        expected_stderr=(
                            b"suffix -9223372036854775808 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix -1 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 0 2 128 1 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 2 3 11 22 129 128 1 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 4 10 11 22 33 44 255 255 255 255 255 255 255 255 255 1\n"
                            b"suffix 5 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 14 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 15 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                            b"suffix 9223372036854775807 -1 11 22 33 44 55 66 77 88 99 110 121 132 143 154\n"
                        ),
                        markers=("let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-appenduvarint-guard-parity",
                        expected_stderr=(
                            b"nil true true 0 0 0 0\n"
                            b"empty false false 0 0 0 0\n"
                            b"tight 4 4 4 4 11 22 33 44\n"
                            b"spare9 4 13 4 13 1 2 3 4 5 6 7 8 9 10 11 12 13\n"
                            b"exact10 2 12 12 12 11 22 255 255 255 255 255 255 255 255 255 1\n"
                            b"shared-after 77 88 77 88 255 255 255 255 255 255 255 255 255 1\n"
                            b"wide 2 14 5 14 15 25 35 129 128 1 75 85 95 105 115 125 135 145 155\n"
                        ),
                        markers=("let mut __rg_append_varint_buf =",
                                 "__rg_append_varint_buf.append_values(vec![",
                                 "__rg_append_varint_x >>= 7"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-exact-width-guard-parity",
                        expected_stderr=(
                            b"width 127 9 1 1 11 22 33 44 55 66 77 88 99 127\n"
                            b"width 128 9 2 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 16383 8 2 2 11 22 33 44 55 66 77 88 255 127\n"
                            b"width 16384 8 3 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 2097151 7 3 3 11 22 33 44 55 66 77 255 255 127\n"
                            b"width 2097152 7 4 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 268435455 6 4 4 11 22 33 44 55 66 255 255 255 127\n"
                            b"width 268435456 6 5 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 34359738367 5 5 5 11 22 33 44 55 255 255 255 255 127\n"
                            b"width 34359738368 5 6 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 4398046511103 4 6 6 11 22 33 44 255 255 255 255 255 127\n"
                            b"width 4398046511104 4 7 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 562949953421311 3 7 7 11 22 33 255 255 255 255 255 255 127\n"
                            b"width 562949953421312 3 8 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 72057594037927935 2 8 8 11 22 255 255 255 255 255 255 255 127\n"
                            b"width 72057594037927936 2 9 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 9223372036854775807 1 9 9 11 255 255 255 255 255 255 255 255 127\n"
                            b"width 9223372036854775808 1 10 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 18446744073709551615 0 10 10 255 255 255 255 255 255 255 255 255 1\n"
                            b"width 0 9 1 1 11 22 33 44 55 66 77 88 99 0\n"
                            b"width 1 -1 1 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 0 10 1 -1 11 22 33 44 55 66 77 88 99 110\n"
                            b"width 0 11 1 -1 11 22 33 44 55 66 77 88 99 110\n"
                        ),
                        markers=("let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7", "g_wirewidth(",
                                 "(128u64)", "(9223372036854775808u64)"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-putuvarint-fixed-array-parity",
                        expected_stderr=(
                            b"count 1 1 2 2 10\n"
                            b"full 128 2 10 10 128 1 13 14 15 16 17 18 19 20 128 1 13 14 15 16 17 18 19 20\n"
                            b"full-alias 128 88 88 77 77\n"
                            b"full 18446744073709551615 10 10 10 255 255 255 255 255 255 255 255 255 1 255 255 255 255 255 255 255 255 255 1\n"
                            b"full-alias 18446744073709551615 88 88 77 77\n"
                            b"prefix 0 1 11 11 2 0 12 13 14 15 16 17 18 19 20 2 0 12 13 14 15 16 17 18 19 20\n"
                            b"prefix-alias 0 77 77 88 88\n"
                            b"prefix 300 2 11 11 2 172 2 13 14 15 16 17 18 19 20 2 172 2 13 14 15 16 17 18 19 20\n"
                            b"prefix-alias 300 77 77 88 88\n"
                            b"prefix 18446744073709551615 10 11 11 2 255 255 255 255 255 255 255 255 255 1 2 255 255 255 255 255 255 255 255 255 1\n"
                            b"prefix-alias 18446744073709551615 77 77 88 88\n"
                            b"tiny 2 3 3 2 255 127 2 255 127\n"
                            b"tiny-alias 33 33 44 44\n"
                        ),
                        markers=("Slice::from_array(&(", "Array::index_place(&(",
                                 "let mut __rg_put_x =", "__rg_put_buf.set(__rg_put_i,",
                                 "__rg_put_x >>= 7"),
                        linked_runtime=("src/go_memory.rs", "src/typed_ir_runtime.rs"))

        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-direct-method-expression-parity",
                        expected_stderr=b"9 22 22 7 7 14 7 14 7 14 8\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-direct-method-origin-parity",
                        expected_stderr=b"0 -3 7 0 20 13 11 1 2 2 9\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-capture-free-immediate-closure-parity",
                        expected_stderr=b"17 8 38 8 38 83 48 8\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-capture-free-discarded-result-parity",
                        expected_stderr=b"32 18 8 32 7\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-private-immediate-capture-parity",
                        expected_stderr=b"12 18 9 15 22 6\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Place<",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-private-capture-pointer-worker-parity",
                        expected_stderr=b"10 21 7 7 10 16 21 15 15\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_memory::SharedPtr<",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-startup-immediate-literal-parity",
                        expected_stderr=b"7 21 23 5\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-retained-capturefree-literal-parity",
                        expected_stderr=b"5 8 9 24 11 25 11 25 11 25 11 25 11 25 6\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-startup-retained-literal-interaction-parity",
                        expected_stderr=b"8 16 20 26 29 7 29 9\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-copy-graph-parity",
                        expected_stderr=b"5 8 12 17 26 15 24 35 19 36 26 80 19 36 19 36 13\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-formal-transfer-parity",
                        expected_stderr=b"5 8 12 26 19 11 19 19 11 19 26 70 17\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-general-formal-position-parity",
                        expected_stderr=b"8 11 54 98 19 22 156 30 19 22 156 30 90 17\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Slice<i64>",
                                 "crate::go_map::Map<i64, i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-multiple-incoming-parity",
                        expected_stderr=b"11 22 96 185 33 15 288 14 33 15 288 14 70 23\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-structural-result-context-parity",
                        expected_stderr=b"73 63 26 8 12 15 11 63 26 90 23\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-noninvoking-adapter-parity",
                        expected_stderr=b"15 47 136 397 261 49 402 100 17 9\n",
                        markers=("crate::go_interface::BoxBuilder", ".bind_method::<", ".method::<",
                                 "crate::go_callable::Func<", "crate::go_map::Map<i64, i64>",
                                 "crate::go_memory::Slice<i64>", "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_interface.rs", "src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-callable-crossblock-argument-parity",
                        expected_stderr=b"7 15 1123 9 16 10 19 90 23\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_map::Map<i64, i64>", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-immutable-capturefree-literal-formal-parity",
                        expected_stderr=b"6 14 11 14 14 11 17\n",
                        markers=("crate::go_callable::Func<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-direct-capturefree-literal-formal-parity",
                        expected_stderr=b"15 12 15 12 19\n",
                        markers=("crate::go_callable::Func<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-receiver-capturefree-literal-formal-parity",
                        expected_stderr=b"16 13 16 13 80 21\n",
                        markers=("crate::go_callable::Func<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-projected-literal-formal-parity",
                        expected_stderr=b"90 90 6 90 21\n",
                        markers=("crate::go_callable::Func<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-computed-bound-receiver-binding-parity",
                        expected_stderr=b"6 9 38 13 5 16 17 18 43 44 7324 3 7324 0 2 21\n",
                        markers=("crate::go_callable::Func<", "crate::go_memory::Slice<i64>",
                                 "crate::go_map::Map<", "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs", "src/go_map.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-broad-bound-receiver-parity",
                        expected_stderr=b"-5 -4 7 1 16 17 26 27 38 39 13 13 20 21 9 99 55 60 1 7979 7979 21\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Slice<",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-receiver-captured-literal-formal-parity",
                        expected_stderr=b"37 13 9 24 11 21\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-instantiated-receiver-literal-formal-parity",
                        expected_stderr=b"9 21\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-workerless-repeated-caller-captured-error-parity",
                        expected_stderr=b"2 12 10 false\n9 16 23 true\n23\n",
                        markers=("crate::go_callable::Func<",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_interface.rs", "src/go_interface_std.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-captured-helper-reentered-terminal-parity",
                        expected_stderr=b"37 13 9 24 11 21\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-chained-concrete-method-receiver-parity",
                        expected_stderr=b"4 8 3 3478 7\n21\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="parent-recursive-boolean-receiver-parity",
                        expected_stderr=b"11 12 13 4 15 0 2 234 2346 2346 true true false 21\n",
                        markers=("crate::go_callable::Func<", "_g_receiver",
                                 "crate::go_memory::Place<", "crate::go_memory::Slice<i64>",
                                 "crate::go_shared_empty_interface::SharedInterface",
                                 "std::thread::spawn(move ||"),
                        linked_runtime=("src/go_callable.rs", "src/go_memory.rs",
                                        "src/go_shared_empty_interface.rs", "src/go_shared_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-named-runtime-error-recovery-parity",
                        expected_stderr=b"runtime error: integer divide by zero\ncontinued 1\n",
                        markers=("crate::go_recover::RecoveryError", ".assert_error()",
                                 ".error_text()", "observe_recovery(go_recovery)",
                                 "recover_integer_divide_by_zero()"),
                        linked_runtime=("src/go_recover.rs",))
        recovery_go = shutil.which("go", path=env.get("PATH"))
        check(recovery_go is not None, "missing actual fresh named recovery Go oracle")
        run("python3", "-IB", ROOT/"scripts/verify/verify-typed-ir-recover-fatal-history.py",
            "--compiler", cli, "--manifest", ROOT/"testdata/typed_ir/named-runtime-error-fatal-history/manifest.json",
            "--go", recovery_go, "--cargo", tools/"cargo", "--rustc", tools/"rustc",
            "--out", w/"named-runtime-error-fatal-proof", env=env)
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-finite-interface-trap-recovery-parity",
                        expected_stderr=b"17 true\n5\ninterface conversion: interface {} is int, not float32\nruntime error: comparing uncomparable type main.Packet\nruntime error: hash of unhashable type main.Packet\ncontinued 3\n",
                        markers=("crate::go_recover::recover_interface_assertion(",
                                 "crate::go_recover::recover_uncomparable_equality(",
                                 "crate::go_recover::recover_unhashable_map_key(",
                                 "crate::go_recover::RecoveryError", ".assert_error()",
                                 ".error_text()", "observe_recovery(go_recovery)"),
                        linked_runtime=("src/go_recover.rs", "src/go_interface.rs",
                                        "src/go_map.rs", "src/go_memory.rs"))
        ordinary_parity(ROOT, cli, env, native, tools/"cargo", w, check,
                        fixture="ordinary-contextual-canonical-interface-recovery-parity",
                        expected_stderr=b"8 true\n65 true\ninterface conversion: interface {} is int, not float32\ninterface conversion: interface {} is uint8, not int32\ninterface conversion: interface {} is int32, not uint8\ncontinued 3\n",
                        markers=('recover_interface_assertion("int", "float32")',
                                 'recover_interface_assertion("uint8", "int32")',
                                 'recover_interface_assertion("int32", "uint8")',
                                 ".assert_error()", ".error_text()", "observe_recovery(go_recovery)"),
                        linked_runtime=("src/go_recover.rs", "src/go_interface.rs"))
        sdk_parity = run_path(str(ROOT / "tooling/ci/official_source_ordinary_parity.py"))["run_pinned_sdk_ordinary_parity"]
        sdk_parity(ordinary_parity, cli, env, native, tools/"cargo", w, check,
                   fixture="official-recover2", sdk_relative="test/recover2.go",
                   source_sha256="f4e5ab71292999d98e8dc807f525770d4b531888fff1b06fab85a795b08c9848",
                   source_bytes=1251, expected_stderr=b"",
                   markers=("recover_slice_index_out_of_range(", "recover_slice_high_out_of_range(",
                            "recover_slice_low_out_of_range(", "recover_interface_assertion(",
                            "recover_uncomparable_equality(", "recover_unhashable_map_key(",
                            "recover_integer_divide_by_zero(", "verified Go slice view did not trap",
                            ".assert_error()", ".error_text()", "__rg_start+__rg_needle.len()"),
                   linked_runtime=("src/go_recover.rs", "src/go_interface.rs",
                                   "src/go_map.rs", "src/go_memory.rs"))


def initialized_library_public_guide_smoke(cli, go_env, rust_env, cargo, work):
    """Compile the new documented ordinary resource API as an external consumer."""
    original = ROOT / "tooling/ci/testdata/initialized-library-public-guide"
    pins = {
        "go.mod": "ac753ca1d5dd4a7ed28b45e02dfa88d547554695fed72ea87929317987286a6b",
        "mailbox.go": "0c0276e00980a01551271111e4979c59d9c772f40a76d2e25761a1dbf7d6a1a6",
        "cmd/reference/main.go": "4da48cbf82e8df4cff6376d707c52f3b157011dae0a63d5b316de5b2dca7591c",
        "consumer.rs": "00520d74cd2906cf79845606eff7b6404c11833d5bc54f6836e4b816e866c99a",
    }

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    dollar = chr(36)

    def depfile_words(text):
        words, word = [], []
        i = 0
        while i < len(text):
            ch = text[i]
            if ch == "\\":
                check(i + 1 < len(text), "dangling Cargo dependency escape")
                following = text[i + 1]
                if following.isspace() or following in "\\#:":
                    word.append(following)
                    i += 2
                    continue
            if ch == "#":
                break
            if ch == dollar:
                check(text[i:i + 2] == dollar * 2, "unescaped Cargo dependency Make variable")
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
        check(not pending, "unterminated Cargo dependency continuation")
        return rules

    escaped_control = "/tmp/with\\ space/bin: /tmp/with\\ space/source.rs " + "\\\n" + " /tmp/second\\ source.rs\n"
    escaped_control += "# ignored: /tmp/example\n/tmp/unrelated: /tmp/unrelated-source\n"
    escaped_control += "/tmp/with" + dollar * 2 + "dollar: /tmp/dep" + dollar * 2 + "file\n"
    check(depfile_rules(escaped_control) ==
          [(["/tmp/with space/bin"], ["/tmp/with space/source.rs", "/tmp/second source.rs"]),
           (["/tmp/unrelated"], ["/tmp/unrelated-source"]),
           (["/tmp/with" + dollar + "dollar"], ["/tmp/dep" + dollar + "file"])],
          "Cargo escaped target/prerequisite/continuation parser regression")
    # This actual build root deliberately contains a space so Cargo must
    # escape both the dependency target and the external/generated source paths.
    check(census(original) == pins, "different public guide source fixture")
    # Cargo canonicalizes source and manifest paths. Resolve the actual
    # work root before deriving all expected physical paths, including
    # the deliberately symlinked work argument used by the normal smoke.
    where = work.resolve(strict=True) / "initialized-library public-guide"
    where.mkdir()
    source, library, consumer, target, clean, empty = (where / name for name in
            ("go-source", "library", "consumer", "target", "clean", "empty-path"))
    shutil.copytree(original, source)
    check(census(source) == pins, "different public guide source copy")
    command = [cli, "translate", "--source", source, "--package", ".",
               "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
               "--initialized-library-resource-factory", "Open"]
    selected = ["--initialized-library-resource-method", "Version",
                "--initialized-library-resource-method", "Snapshot",
                "--initialized-library-resource-method", "Close",
                "--initialized-library-resource-byte-input-method", "Store",
                "--initialized-library-resource-byte-error-method", "Read"]
    run(*command, *selected, "--out", library, env=go_env)
    invalid = where / "refused-output"
    rejected = subprocess.run([str(x) for x in [*command, *selected,
                              "--initialized-library-resource-method", "Absent", "--out", invalid]],
                              cwd=source, env=go_env, capture_output=True, timeout=90)
    check(rejected.returncode == 2 and rejected.stdout == b"" and not invalid.exists() and
          "actual direct checked pointer receiver method Absent" in json.loads(rejected.stderr)["detail"],
          "public guide unknown selected receiver method was not refused")
    plan = json.loads((library / "go2rust-initialized-library.json").read_text())
    resource = json.loads((library / "go2rust-initialized-library-resource.json").read_text())
    check(plan["Schema"] == "go2rust-ordinary-initialized-library/v1" and
          plan["Package"] == "example.invalid/initialized-library-public-guide" and
          [row["Name"] for row in plan["Exports"]] ==
          ["Open", "Version", "Snapshot", "Close", "Store", "Read"] and
          plan["ResourceHandle"] is True and plan["PublicRawGeneratedFunctions"] is False and
          len(plan["InitPackages"]) == 1 and not (library / "src/main.rs").exists(),
          "wrong actual public guide selected library scope")
    check(resource["Schema"] == "go2rust-ordinary-initialized-library-resource/v2" and
          resource["Nominal"] == "Mailbox" and
          [resource["Factory"], *resource["Methods"]] == plan["Exports"] and
          [row.get("ByteInputParameters", []) for row in plan["Exports"]] == [[], [], [], [], [0], []] and
          [row.get("ByteSnapshot", False) for row in plan["Exports"]] == [False, False, True, False, False, False] and
          [row.get("ByteErrorTuple", False) for row in plan["Exports"]] == [False, False, False, False, False, True] and
          resource["PrivateGoPointerCarrier"] is True and resource["BorrowsInitializedSession"] is True and
          resource["IndependentByteInputCopies"] is True and resource["PreservesInputNilEmpty"] is True and
          resource["OwnedByteErrorPairs"] is True and resource["PublicRawGoPointer"] is False and
          resource["ImplicitCloseOnDrop"] is False and
          (library / "go2rust-initialized-library-resource-byte-error-results.json").is_file(),
          "wrong actual public guide resource ownership and error pair scope")
    emitted = census(library)
    check(not re.search(r"^pub mod ", (library / "src/lib.rs").read_text(), re.MULTILINE),
          "public guide exposed raw generated package modules")
    (consumer / "src").mkdir(parents=True)
    shutil.copyfile(source / "consumer.rs", consumer / "src/main.rs")
    (consumer / "Cargo.toml").write_text(
        '[package]\nname = "mailbox-consumer"\nversion = "0.0.0"\nedition = "2021"\n'
        '[dependencies]\ngo2rust-output = { path = "../library" }\n')
    e = {**rust_env, "CARGO_TARGET_DIR": str(target)}
    check(not shutil.which("go", path=e["PATH"]), "Go visible in public guide Rust build")
    run(cargo, "generate-lockfile", "--offline", cwd=consumer, env=e)
    meta = json.loads(run(cargo, "metadata", "--format-version=1", "--offline", "--locked",
                          cwd=consumer, env=e, capture=True))
    check({p["name"] for p in meta["packages"]} == {"go2rust-output", "mailbox-consumer"} and
          all(p["source"] is None for p in meta["packages"]), "unexpected guide crate dependency")
    frozen_consumer = census(consumer)
    build = run(cargo, "build", "--offline", "--locked", "--message-format=json",
                cwd=consumer, env=e, capture=True)
    events = [json.loads(line) for line in build.splitlines()]
    artifacts = [row for row in events if row.get("reason") == "compiler-artifact"]
    bins = [row for row in artifacts if row.get("manifest_path") == str(consumer / "Cargo.toml")]
    libs = [row for row in artifacts if row.get("manifest_path") == str(library / "Cargo.toml")]
    actual = target / "debug/mailbox-consumer"
    check(len(bins) == 1 and bins[0]["target"]["name"] == "mailbox-consumer" and
          bins[0]["target"]["kind"] == ["bin"] and bins[0]["target"]["src_path"] == str(consumer / "src/main.rs") and
          bins[0]["executable"] == str(actual) and bins[0]["fresh"] is False and
          len(libs) == 1 and libs[0]["target"]["kind"] == ["lib"] and
          libs[0]["target"]["src_path"] == str(library / "src/lib.rs") and libs[0]["fresh"] is False,
          "wrong fresh actual documented external binary and generated library targets")
    deps = (target / "debug/mailbox-consumer.d").read_text()
    check(" " in str(actual) and "\\ " in deps, "Cargo dependency escaped-space regression not exercised")
    rules = [sources for targets, sources in depfile_rules(deps) if targets == [str(actual)]]
    linked = {str(library / rel) for rel in emitted if rel.endswith(".rs")} | {str(consumer / "src/main.rs")}
    check(len(rules) == 1 and set(rules[0]) == linked,
          "different actual external and generated physical Rust source links")
    clean.mkdir()
    empty.mkdir()
    executable = clean / "consumer"
    shutil.copyfile(actual, executable)
    executable.chmod(0o500)
    native = where / "native"
    run("go", "build", "-mod=readonly", "-buildvcs=false", "-o", native,
        "./cmd/reference", cwd=source, env=go_env)
    go_run = subprocess.run([native], cwd=clean, env={**go_env, "PATH": str(empty)},
                            capture_output=True, timeout=60)
    rust_run = subprocess.run([executable], cwd=clean, env={**e, "PATH": str(empty)},
                              capture_output=True, timeout=60)
    expected = (b"nil factory true\nversion 11\ninitial true \nstore 3\nheld false 00ff35\n"
                b"caller 4dff35 held 001135 retained 00ff35\npartial false 00ff35 Missing\n"
                b"empty false \nok empty false  nil\nclose true false\nclosed true  Missing\n")
    check((go_run.returncode, go_run.stdout, go_run.stderr) == (0, expected, b""),
          "different independent fresh public guide native observations")
    check((rust_run.returncode, rust_run.stdout, rust_run.stderr) ==
          (go_run.returncode, go_run.stdout, go_run.stderr),
          "different actual external public guide consumer")
    check(census(source) == pins and census(original) == pins and census(library) == emitted and
          census(consumer) == frozen_consumer, "public guide smoke changed sources or generated crate")
    print("Initialized library production CLI: documented public Mailbox external consumer passed", flush=True)


def generated_carrier_compile_only(cli, go_env, rust_env, cargo, work):
    """Type-check the tracked ordinary carrier witnesses; never run an application."""
    work = work.resolve(strict=True)
    check(work.is_dir(), "different compile-only physical work root")
    fixtures = ROOT / "testdata/typed_ir"
    def census(root):
        paths = list(root.rglob("*"))
        check(all(not p.is_symlink() for p in paths), "symlink in compile-only witness")
        return {p.relative_to(root).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in paths if p.is_file()}

    for fixture in ("record-demotion-fresh-check", "local-channel-address-compile",
                    "parent-dynamic-method-compile"):
        original = fixtures / fixture
        check(original.is_dir() and not original.is_symlink(), "missing compile-only fixture")
        before = census(original)
        check(set(before) == {"go.mod.txt", "main.go.txt"}, "unexpected compile-only fixture roster")
        where = work / ("carrier-compile-only-" + fixture)
        where.mkdir()
        source, generated = where / "source", where / "generated"
        source.mkdir()
        for name in ("go.mod", "main.go"):
            shutil.copyfile(original / (name + ".txt"), source / name)
        copied = {name.removesuffix(".txt"): digest for name, digest in before.items()}
        check(census(source) == copied, "compile-only Go source copy changed")
        run(cli, "translate", "--backend", "typed-ir", "--source", source, "--package", ".",
            "--out", generated, "--tests", "omit", "--postprocess", "none", cwd=source, env=go_env)
        check(generated.is_dir() and not generated.is_symlink() and generated.resolve() == generated,
              "different actual generated compile-only crate root")
        emitted_before = census(generated)
        check({"Cargo.toml", "Cargo.lock", "src/go/main.rs"} <= set(emitted_before),
              "missing complete generated compile-only crate")
        check(all(p.name not in {"build.rs", ".cargo"} for p in generated.rglob("*")),
              "unexpected generated build script or Cargo config")
        program = (generated / "src/go/main.rs").read_text(encoding="utf-8")
        check("// Typed Go source counterpart: main.go" in program,
              "different actual compile-only counterpart")
        check("std::thread::spawn(move ||" in program, "independent worker emission missing")
        if fixture == "record-demotion-fresh-check":
            check("crate::go_memory::Slice<i64>" in program, "independent ordinary slice missing")
        elif fixture == "local-channel-address-compile":
            check(program.count(".address()") >= 2 and "crate::go_memory::Ptr<" in program,
                  "ordinary nested/whole local address emission missing")
        elif fixture == "parent-dynamic-method-compile":
            check(program.count(".method::<") >= 2 and ".bind_method::<" in program
                  and "crate::go_interface::BoxBuilder" in program,
                  "actual ordinary dynamic adapter targets or invocation missing")
            check("crate::go_map::Map<i64, i64>" in program
                  and "crate::go_memory::Slice<i64>" in program
                  and "crate::go_shared_empty_interface::SharedInterface" in program,
                  "independent ordinary map/slice and shared worker carriers missing")
        else:
            check(False, "unexpected compile-only carrier witness")

        # Cargo reads config files from its invocation cwd and ancestors,
        # not just the manifest directory. Keep this exact fresh cwd and
        # isolate HOME/CARGO_HOME/TMPDIR/target from checked-in inputs.
        for parent in (generated, *generated.parents):
            for config in (parent / ".cargo/config", parent / ".cargo/config.toml"):
                check(not config.exists() and not config.is_symlink(), "unexpected ancestor Cargo config")
        home, cargo_home, scratch, target = (where / name for name in ("home", "cargo-home", "scratch", "target"))
        for d in (home, cargo_home, scratch, target):
            d.mkdir()
        e = dict(HOME=str(home), CARGO_HOME=str(cargo_home), TMPDIR=str(scratch),
                 CARGO_TARGET_DIR=str(target), PATH=rust_env["PATH"], RUSTC=rust_env["RUSTC"],
                 CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_TERM_COLOR="never", LC_ALL="C")
        check(not shutil.which("go", path=e["PATH"]), "Go visible in compile-only Rust check")
        manifest = generated / "Cargo.toml"
        metadata = json.loads(run(cargo, "metadata", "--format-version=1", "--no-deps", "--locked", "--offline",
                                  "--manifest-path", manifest, cwd=generated, env=e, capture=True))
        packages = metadata["packages"]
        check(len(packages) == 1 and Path(metadata["workspace_root"]).resolve() == generated,
              "unexpected generated compile-only workspace")
        package = packages[0]
        check(not package["dependencies"] and package["source"] is None and
              Path(package["manifest_path"]).resolve() == manifest and metadata["workspace_members"] == [package["id"]],
              "unexpected generated compile-only dependency or manifest")
        check(all("custom-build" not in row["kind"] for row in package["targets"]),
              "unexpected generated compile-only build target")
        run(cargo, "check", "--locked", "--offline", "--jobs", "1", "--manifest-path", manifest,
            cwd=generated, env=e)
        check(census(original) == before and census(source) == copied and census(generated) == emitted_before,
              "compile-only check changed original/copied source or complete generated crate")
        print(f"{fixture}: complete crate checked; source SHA256 {before['main.go.txt']}; "
              f"Rust counterpart SHA256 {emitted_before['src/go/main.rs']}; no application executed", flush=True)


def native_join_tls_smoke(cli, go_env, rust_env, rustc, work):
    """Recurring current Linux runtime smoke, never the retained qualification."""
    check(os.uname().sysname == "Linux" and os.uname().machine == "x86_64",
          "current native Join TLS smoke requires the existing Linux qualification profile")
    original = ROOT / "tooling/ci/testdata/native-join-tls-smoke"

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    before = census(original)
    check(set(before) == {"go.mod", "main.go"}, "unexpected current Join TLS fixture roster")
    where = work / "native-join-tls-current-smoke"
    where.mkdir()
    source, emitted, harness, detached, clean = (where / n for n in
        ("go-source", "generated-current", "runtime-unit-source", "detached", "clean"))
    shutil.copytree(original, source)
    check(census(source) == before, "current Join TLS fixture copy changed")
    run(cli, "translate", "--source", source, "--package", ".", "--backend", "typed-ir",
        "--tests", "omit", "--postprocess", "none", "--out", emitted, env=go_env)
    current = census(emitted)
    runtime = ROOT / "internal/compiler/runtime"
    modules = ("go_interface.rs", "go_interface_std.rs", "go_memory.rs", "go_fmt_scalar.rs")
    raw_templates = {name: (runtime / name).read_bytes() for name in modules}
    harness.mkdir()
    for name in modules:
        actual = (emitted / "src" / name).read_bytes()
        template = raw_templates[name]
        if name == "go_fmt_scalar.rs":
            check(actual.startswith(template) and len(actual) > len(template)
                  and all(marker in actual[len(template):] for marker in
                          (b"GO_FMT_PRINT_RANGES", b"fn append_go_shortest_f32", b"fn append_go_shortest_f64")),
                  "current compiler did not materialize its genuine formatter continuation")
        else:
            check(actual == template, "current emitted runtime differs from tracked source: " + name)
        (harness / name).write_bytes(actual)
    (harness / "main.rs").write_text(
        "mod go_fmt_scalar;\nmod go_interface;\nmod go_memory;\nmod go_interface_std;\n", encoding="utf-8")
    linked = {str(harness / name) for name in (*modules, "main.rs")}
    harness_before = census(harness)
    check(not shutil.which("go", path=rust_env["PATH"]), "Go visible in current Rust smoke build")
    executable = where / "join-tls-unit"
    dep = where / "join-tls-unit.d"
    run(rustc, "--edition=2021", "--test", "--crate-name", "native_join_tls_current_smoke",
        "--emit=dep-info=" + str(dep) + ",link=" + str(executable),
        "-C", "opt-level=0", "-C", "debug-assertions=yes", "-C", "overflow-checks=yes",
        harness / "main.rs", cwd=where, env=rust_env)
    rules = [line for line in dep.read_text().splitlines() if line.startswith(str(executable) + ": ")]
    check(len(rules) == 1 and set(rules[0].split(": ", 1)[1].split()) == linked,
          "different current actual runtime smoke dependency roster")
    binary = executable.read_bytes()
    check(binary.startswith(b"\x7fELF"), "current Join TLS unit is not a Rust ELF")
    detached.mkdir()
    clean.mkdir()
    unit = detached / executable.name
    unit.write_bytes(binary)
    unit.chmod(0o500)
    home, tmp, cwd, empty = (clean / name for name in ("home", "tmp", "cwd", "path"))
    for path in (home, tmp, cwd, empty):
        path.mkdir()
    run_env = {"PATH": str(empty), "HOME": str(home), "TMPDIR": str(tmp), "LC_ALL": "C", "TZ": "UTC"}
    check(not shutil.which("go", path=run_env["PATH"]) and not shutil.which("cargo", path=run_env["PATH"]),
          "Go or Cargo visible in detached current runtime smoke")
    test = "go_interface_std::tests::native_join_recurring_late_alias_release_smoke"
    observed = subprocess.run([unit, test, "--exact", "--test-threads=1"], cwd=cwd, env=run_env,
                              capture_output=True, timeout=60)
    check(observed.returncode == 0 and observed.stderr == b"" and b"running 1 test" in observed.stdout
          and (b"test " + test.encode() + b" ... ok") in observed.stdout
          and b"test result: ok. 1 passed; 0 failed; 0 ignored;" in observed.stdout,
          "current distinct late TLS alias smoke failed: " + repr((observed.returncode, observed.stdout, observed.stderr)))
    check(unit.read_bytes() == binary and executable.read_bytes() == binary
          and census(original) == before and census(source) == before
          and census(emitted) == current and census(harness) == harness_before
          and all((runtime / name).read_bytes() == raw for name, raw in raw_templates.items()),
          "current Join TLS smoke changed source/runtime/binary inputs")
    print("Current native Join late TLS alias release: one exact Rust smoke passed; no Go application run", flush=True)


def recursive_list_capsule(cli, go_env, rust_env, cargo, work, *, outer=False):
    # Authored dependency-free fixtures. One external List Example and
    # one same-package Queue-shaped Example cover the complete prepared
    # outer-owner/List linkage without fetching either upstream donor.
    # The separate optional jobs still own the authentic donor results.
    fixture = "recursive-queue-capsule" if outer else "recursive-list-capsule"
    module = "example.invalid/" + fixture
    selected = "bucket" if outer else "chain"
    package = module + "/" + selected
    external = package if outer else package + "_test [" + package + ".test]"
    test_go = selected + "/" + selected + "_test.go"
    original = ROOT / "tooling/ci/testdata" / fixture
    expected_map = {"chain/chain.go": (module + "/chain", "production"),
                    test_go: (external, "test")}
    if outer:
        expected_map["bucket/bucket.go"] = (package, "production")
    paths = {"go.mod"} | set(expected_map)
    display = "Queue" if outer else "List"
    roots = [(external, test_go, "example", "Example", True)]
    if not outer:
        roots.append((external, test_go, "example", "ExampleHolder_Add", False))

    def sources(where):
        found = {p.relative_to(where).as_posix() for p in where.rglob("*") if p.is_file()}
        check(found == paths, "unexpected recursive owner capsule source inventory")
        return {rel: (where / rel).read_bytes() for rel in sorted(found)}

    def captured(args, cwd, env):
        result = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                                capture_output=True, timeout=90)
        if result.returncode:
            raise RuntimeError(f"recursive owner capsule command failed: {args!r}: "
                               f"{result.stdout[-8192:]!r} {result.stderr[-8192:]!r}")
        return result

    where = work / fixture
    where.mkdir()
    source, crate, clean, target = (where / name for name in ("go-source", "crate", "clean", "target"))
    original_bytes = sources(original)
    shutil.copytree(original, source)
    check(sources(source) == original_bytes, "recursive owner capsule snapshot changed bytes")
    native = captured(["go", "test", "-mod=readonly", "-json", "-count=1", "-run", "^Example$", "./" + selected],
                      source, go_env)
    events = [json.loads(line) for line in native.stdout.splitlines()]
    for action in ("run", "pass"):
        check([(e["Package"], e["Test"]) for e in events if e["Action"] == action and "Test" in e]
              == [(package, "Example")], f"wrong native recursive owner capsule roots: {action}")
    check(not native.stderr and not any(e["Action"] == "skip" and "Test" in e for e in events),
          "unexpected native recursive owner capsule stderr or skipped root")

    captured([cli, "translate", "--source", source, "--package", "./" + selected, "--tests", "examples",
              "--example-root", "Example", "--rust-layout", "legacy", "--postprocess", "none", "--out", crate],
             source, go_env)
    check(sources(source) == original_bytes, "original authored capsule source changed during translation")
    manifest = json.loads((crate / "go2rust-manifest.json").read_text())
    selection = json.loads((crate / "go2rust-test-selection.json").read_text())
    expected_leaves = {}
    aliases = {}
    facades = set()
    check(manifest["schema"] == "go2rust-manifest/v1" and len(manifest["files"]) == len(expected_map) and
          (not manifest.get("test_only_packages") if outer else manifest["test_only_packages"] == [external]), "wrong recursive owner capsule manifest graph")
    for item in manifest["files"]:
        go = item["go"]
        path = Path("src/ported", go.removesuffix(".go") + ".rs")
        check(go in expected_map and go not in expected_leaves and
              (item["package"], item["role"]) == expected_map[go] and
              item["sha256"] == hashlib.sha256(original_bytes[go]).hexdigest() and item["rust"] == path.as_posix(),
              "wrong physical recursive owner capsule producer/test mapping")
        group = "p_" + hashlib.sha256(item["package"].encode()).hexdigest()[:16]
        facade = Path("src/groups", group, "mod.rs")
        alias = "../../" + path.relative_to("src").as_posix()
        leaf = "f_" + hashlib.sha256(go.encode()).hexdigest()[:16]
        attr = "#[cfg(test)] " if item["role"] == "test" else ""
        group_attr = attr if not outer else ""
        facades.add(facade)
        check((crate / "src/lib.rs").read_bytes().splitlines().count(
              f'{group_attr}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1 and
              (crate / facade).read_bytes().splitlines().count(
              f'{attr}#[path="{alias}"] mod {leaf};'.encode()) == 1,
              "wrong physical recursive owner capsule module and test facade")
        aliases[(facade.parent / alias).as_posix()] = path
        expected_leaves[go] = path
        if item["role"] == "test":
            test_symbol = f"{group}::{leaf}::g_Example"
            if outer:
                raw = (crate / path).read_bytes()
                check(all(("::g_" + op + "(").encode() in raw for op in ("Add", "Visit")) and
                      b"crate::go_example::run(" in raw, "the Queue capsule did not invoke the actual translated owner")
    check(selection["schema"] == "go2rust-test-selection/v1" and selection["mode"] == "examples" and
          selection["package"] == package and
          [(r["package"], r["go"], r["kind"], r["name"], r["selected"]) for r in selection["roots"]]
          == roots,
          "recursive owner capsule must preserve selection of the authored root")
    rust_sources = {p.relative_to(crate): p.read_bytes() for p in sorted((crate / "src").rglob("*.rs"))
                    if p.is_file() and not p.is_symlink()}
    required = set(expected_leaves.values()) | {Path("src", name + ".rs") for name in
                                                ("lib", "go_example", "go_recursive_record", "go_ptr", "go_string")}
    if outer:
        required |= facades | {Path("src", name + ".rs") for name in ("go_slice", "go_typed_panic")}
        raw = rust_sources[expected_leaves["bucket/bucket.go"]]
        check(raw.count(b"pub fn g_") == 14 and b"g_size: i64" in raw and
              b"::go_ptr::Ptr<crate::p_" in raw and
              b".wrapping_add(1)" in raw and b".wrapping_sub(1)" in raw,
              "the Queue capsule has no complete translated retained-owner/count producer")
    # The independent Optional donor replay still runs both profiles and
    # observes exact pretrim bytes. This small authored required smoke
    # runs one fresh debug binary under normal Example semantics.
    shutil.rmtree(source)
    clean.mkdir()
    cargo_home = where / "cargo-home"
    cargo_home.mkdir()
    rust = {**rust_env, "CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(cargo_home)}
    for k in ("GO2RUST_EXAMPLE_PRETRIM_PATH", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        rust.pop(k, None)
    check(not shutil.which("go", path=rust["PATH"]), "Go is visible in recursive owner capsule Rust tool PATH")
    built = captured([cargo, "test", "--lib", "--no-run", "--locked", "--offline", "--message-format=json"],
                     crate, rust)
    records = [json.loads(line) for line in built.stdout.splitlines()]
    check([r["success"] for r in records if r["reason"] == "build-finished"] == [True],
          "recursive owner capsule built no fresh successful target")
    [artifact] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
                  and r["profile"]["test"] and r["target"]["kind"] == ["lib"]]
    exe = Path(artifact["executable"])
    check(not artifact["fresh"] and Path(artifact["manifest_path"]) == crate / "Cargo.toml" and
          Path(artifact["target"]["src_path"]) == crate / "src/lib.rs" and exe.parent == target / "debug/deps" and
          exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe,
          "wrong actual linked recursive owner capsule test executable")
    dep = exe.with_suffix(".d")
    check(dep.is_file() and not dep.is_symlink() and dep.stat().st_size < 65536, "bad recursive owner capsule dep-info")
    rule = str(exe).replace(chr(92), chr(92) * 2).replace(" ", chr(92) + " ") + ": "
    [words] = [line[len(rule):] for line in dep.read_text().splitlines() if line.startswith(rule)]
    spellings = {p.as_posix(): p for p in rust_sources} | aliases
    deps, end = set(), 0
    for match in re.finditer(r"(?:\\[ \\]|[^\\\s])+", words):
        gap = words[end:match.start()]
        check(not gap.strip(" \t") and (end == 0 or gap), "bad recursive owner capsule dep-info token")
        end = match.end()
        word = re.sub(r"\\([ \\])", r"\1", match.group()).removeprefix(crate.as_posix() + "/")
        check(word in spellings, "recursive owner capsule Rust binary depended on an unknown source")
        deps.add(spellings[word])
    check(not words[end:].strip(" \t") and required <= deps <= set(rust_sources),
          "recursive owner capsule physical producer and test are not both linked")
    no_go = {"HOME": str(clean), "PATH": "", "LC_ALL": "C", "TZ": "UTC"}
    listing = captured([exe, "--list", "--format", "terse"], clean, no_go)
    check(not listing.stderr and listing.stdout == (test_symbol + ": test\n").encode(),
          "unexpected recursive owner capsule Rust test roster")
    run = captured([exe, "--exact", test_symbol, "--test-threads", "1", "--nocapture"], clean, no_go)
    check(not run.stderr and rust_names(run.stdout) == {"example"} and
          b"1 passed; 0 failed; 0 ignored" in run.stdout, "original authored recursive owner capsule did not pass")
    check(sources(original) == original_bytes and not source.exists() and
          all((crate / p).read_bytes() == data for p, data in rust_sources.items()),
          "recursive owner capsule source custody changed")
    print(f"Authored recursive {display} capsule: native normalized + one linked Go-free Rust debug Example", flush=True)


def initialized_library_cli_smoke(cli, go_env, rust_env, cargo, work, *, owned=False):
    """Recurring small production CLI + external Rust session smoke.

    This is a distinct authored local library, not the retained isolated
    CLI/native/poison qualification and not another native parity claim.
    """
    fixture = "initialized-library-owned-cli-smoke" if owned else "initialized-library-cli-smoke"
    original = ROOT / "tooling/ci/testdata" / fixture
    expected = {"go.mod", "library.go", "consumer.rs"}

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    before = census(original)
    check(set(before) == expected, "unexpected initialized library smoke fixture roster")
    where = work / fixture
    where.mkdir()
    source, library, consumer, target, clean = (where / name for name in
        ("go-source", "generated-library", "external-consumer", "target", "clean"))
    shutil.copytree(original, source)
    check(census(source) == before, "initialized library smoke source copy changed")
    command = [cli, "translate", "--source", source, "--package", ".",
               "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none"]
    if owned:
        selected = ["--initialized-library-byte-snapshot-export", "Current",
                    "--initialized-library-byte-snapshot-export", "CurrentKey",
                    "--initialized-library-byte-input-export", "Remember",
                    "--initialized-library-byte-error-export", "Pair"]
        invalid = ["--initialized-library-byte-snapshot-export", "BadSnapshot"]
        invalid_detail = "explicit owned byte snapshot requires exactly one actual []byte result BadSnapshot"
    else:
        selected = ["--initialized-library-export", "Value"]
        invalid = ["--initialized-library-export", "Missing"]
        invalid_detail = "actual checked exported package function Missing"
    run(*command, *selected, "--out", library, env=go_env)
    refused = where / "invalid-output"
    bad = subprocess.run([str(x) for x in command + invalid + ["--out", refused]],
                        cwd=where, env=go_env, capture_output=True, timeout=90)
    check(bad.returncode == 2 and not bad.stdout and not refused.exists() and not refused.is_symlink(),
          "invalid initialized library export did not fail before output")
    failure = json.loads(bad.stderr)
    check(failure["code"] == "typed-ir-unsupported" and
          invalid_detail in failure["detail"],
          "wrong initialized library invalid export diagnostic")
    receipt = json.loads((library / "go2rust-initialized-library.json").read_text())
    check(receipt["Schema"] == "go2rust-ordinary-initialized-library/v1" and
          receipt["Package"] == "example.invalid/" + fixture and
          [row["Name"] for row in receipt["Exports"]] == (["Current", "CurrentKey", "Remember", "Pair"] if owned else ["Value"]) and
          receipt["PublicRawGeneratedFunctions"] is False and
          len(receipt["InitPackages"]) == 1 and
          not (library / "src/main.rs").exists(),
          "wrong actual selected initialized scalar library")
    rust_source = (library / "src/lib.rs").read_text()
    if owned:
        check("pub fn snapshot_Current(" in rust_source and "pub fn snapshot_CurrentKey(" in rust_source and
              "pub fn copy_in_snapshot_Remember(" in rust_source and
              "pub fn byte_error_Pair(" in rust_source and "pub fn call_BadSnapshot(" not in rust_source,
              "wrong actual public copied-input/owned-result API")
        snapshot = json.loads((library / "go2rust-initialized-library-byte-snapshots.json").read_text())
        incoming = json.loads((library / "go2rust-initialized-library-byte-input-copies.json").read_text())
        pair = json.loads((library / "go2rust-initialized-library-byte-error-results.json").read_text())
        check(snapshot["Schema"] == "go2rust-initialized-library-byte-snapshots/v1" and
              snapshot["Exports"] == ["Current", "CurrentKey", "Remember"] and snapshot["RustOwnedCopy"] is True and
              snapshot["PreservesNilEmpty"] is True and snapshot["GoMutationAliasPreserved"] is False,
              "wrong actual owned byte snapshot receipt")
        check(incoming["Schema"] == "go2rust-initialized-library-byte-input-copies/v2" and
              incoming["Exports"] == [{"Name":"Remember","Parameters":[0,1],"ByteSnapshotResult":True}] and
              incoming["DistinctGoInputCopies"] is True and incoming["GoCallerMutationAliasPreserved"] is False,
              "wrong actual independent input copies receipt")
        check(pair["Schema"] == "go2rust-initialized-library-byte-error-results/v1" and
              [row["Name"] for row in pair["Exports"]] == ["Pair"] and
              [(row["Package"],row["Variable"]) for row in pair["SingletonRoots"]] == [(receipt["Package"],"Missing")] and
              pair["PreservesSimultaneousValueAndError"] is True and pair["ActualErrorIdentity"] is True and
              pair["PublicRawGoErrors"] is False,"wrong actual owned byte/error result scope")
    else:
        check("pub fn call_Value(" in rust_source and "pub fn call_Unselected(" not in rust_source,
              "wrong actual selected scalar initialized library API")
    check(not re.search(r"^pub mod ", rust_source, re.MULTILINE),
          "initialized library exposed a raw package module")
    emitted = census(library)
    consumer.mkdir()
    (consumer / "src").mkdir()
    shutil.copyfile(source / "consumer.rs", consumer / "src/main.rs")
    (consumer / "Cargo.toml").write_text(
        f'[package]\nname = "{fixture}"\nversion = "0.0.0"\nedition = "2021"\n'
        '[dependencies]\ngo2rust-output = { path = "../generated-library" }\n')
    e = {**rust_env, "CARGO_TARGET_DIR": str(target)}
    check(not shutil.which("go", path=e["PATH"]), "Go visible in external initialized library smoke")
    run(cargo, "generate-lockfile", "--offline", cwd=consumer, env=e)
    meta = json.loads(run(cargo, "metadata", "--format-version=1", "--locked", "--offline",
                          cwd=consumer, env=e, capture=True))
    check({p["name"] for p in meta["packages"]} == {"go2rust-output", fixture} and
          all(p["source"] is None for p in meta["packages"]),
          "unexpected external Rust dependency in initialized library smoke")
    run(cargo, "build", "--locked", "--offline", cwd=consumer, env=e)
    clean.mkdir()
    binary = clean / "consumer"
    shutil.copyfile(target / "debug" / fixture, binary)
    binary.chmod(0o500)
    empty = where / "empty-path"
    empty.mkdir()
    result = subprocess.run([binary], cwd=clean, env={**e, "PATH": str(empty)},
                            capture_output=True, timeout=60)
    expected_output = b"owned byte/error smoke\n" if owned else b"initialized 23\n"
    check((result.returncode, result.stdout, result.stderr) == (0, expected_output, b""),
          f"external initialized library consumer failed: {result.returncode}, {result.stdout!r}, {result.stderr!r}")
    check(census(source) == before and census(original) == before and census(library) == emitted,
          "initialized library smoke changed original or generated source")
    kind = "owned byte/error copies" if owned else "scalar export"
    print(f"Initialized library production CLI: {kind} + invalid selection + external Rust session smoke passed",
          flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("go","parity","race","go-shard"))
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--role", choices=("core_a", "core_b", "core_c"))
    a = parser.parse_args()
    cli = a.compiler.resolve()
    if a.command == "go-shard":
        check(a.role is not None, "Core Go shard requires exact role")
        go_shard_checks(cli, a.role)
    elif a.command == "parity":
        check(a.role is None, "role is valid only for go-shard")
        parity(cli)
    else:
        check(a.role is None, "role is valid only for go-shard")
        go_checks(cli, race=a.command == "race")


if __name__ == "__main__":
    main()
