#!/usr/bin/env python3
"""Replay the intact pinned Timefmt formatting leaf, without claiming Rust parity."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
VERIFY = HERE.parent.parent / "scripts" / "verify"
VERSION = "v0.1.6"
COMMIT = "4a9e7d87eb34077aae0d4c6bfff48bb591f37425"
TREE = "53553612926520bda8b05ae3d73b9cbc839d61ca"
PACKAGE = "github.com/itchyny/timefmt-go"
PRODUCTION = ["format.go", "parse.go", "timefmt.go"]
TESTS = ["diff_test.go", "format_test.go", "parse_test.go"]
EXAMPLES = ("ExampleFormat", "ExampleAppendFormat")
NATIVE = (*EXAMPLES, "TestAppendFormat")
OTHER = ("ExampleParse", "ExampleParseInLocation", "TestFormat", "TestParse")
PINS = {
    ".github/workflows/ci.yaml": "d4ce751c68e4fa80b5342e4be693fdd747b44245",
    "CHANGELOG.md": "d863ac3bead2f596d3a7476e341b594cbb09e2aa",
    "LICENSE": "84d6cb03391546cddeff27c524d78741138981fe",
    "Makefile": "a87cb28644146472da357d90603c16e338cea552",
    "README.md": "9c028c746a5c94eaea9c7b0a1fc9bb21fe987b20",
    "diff_test.go": "b4206fce417ef065b95051454c24f0b75025767f",
    "format.go": "b38202dff0a9c2e7e1440866f44722b73ed0bbc0",
    "format_test.go": "452fe9d13562b6cd02962b3d24203aff6c4d8c05",
    "go.mod": "fb842af801fa34f30772a815b2b39865ff4dd679",
    "go.sum": "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391",
    "parse.go": "26ae0f0c25374e9b00d6bcf8df82990afb320bce",
    "parse_test.go": "4ecb5f8157a485e82d934cd39afca8ba460c5279",
    "timefmt.go": "45bf6ae9031fd3556bcfbc95d881bb6d4506f6c1",
}
HELPERS = {
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode("ascii") + b"\0" + data).hexdigest()


def put(root, name, data):
    f = root / name
    f.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with f.open("xb") as out:
        out.write(data)


def record(root, name, value):
    put(root, name, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode("ascii"))


def sources(donor, env, run):
    def git(*args):
        return run(["git", "--no-replace-objects", *args], donor, env, timeout=15)[1]

    assert git("rev-parse", "HEAD", "HEAD^{tree}").decode("ascii").splitlines() == [COMMIT, TREE]
    tree = git("ls-tree", "-rz", "HEAD")
    assert tree == b"".join(f"100644 blob {sha}\t{path}\0".encode("ascii") for path, sha in sorted(PINS.items()))
    data = {}
    for path, expected in PINS.items():
        raw = git("cat-file", "blob", expected)
        assert blob(raw) == expected and len(raw) <= 64 * 1024
        data[path] = raw
    assert b"\ngo 1.20\n" in data["go.mod"] and not data["go.sum"]
    return data


def roots(raw, names):
    found = [json.loads(row) for row in raw.splitlines() if row]
    for e in found:
        assert e.get("Package") == PACKAGE or e.get("ImportPath") == PACKAGE
        assert e["Action"] not in ("fail", "skip", "build-fail")
        if "Test" in e:
            assert e["Test"] in names
    assert sorted(e["Test"] for e in found if e["Action"] == "run" and "Test" in e) == sorted(names)
    assert sorted(e["Test"] for e in found if e["Action"] == "pass" and "Test" in e) == sorted(names)
    assert [e["Action"] for e in found if "Test" not in e and e["Action"] == "pass"] == ["pass"]


def replay(args):
    dest = args.evidence.absolute()
    dest.mkdir(mode=0o700)
    dest = dest.resolve(strict=True)
    state = {"scope": "intact original Timefmt leaf; native documented formatting roots, translator attempt for two examples",
             "upstream_version": VERSION, "upstream_commit": COMMIT, "upstream_tree": TREE,
             "native_roots": list(NATIVE), "attempted_example_roots": list(EXAMPLES),
             "not_native_selected": list(OTHER), "phase": "configuration"}
    try:
        for helper, expected in HELPERS.items():
            assert digest((VERIFY / helper).read_bytes()) == expected, helper
        run = runpy.run_path(str(VERIFY / "verify-zero-channel.py"))["run"]
        common = runpy.run_path(str(VERIFY / "verify-gbe-original-builtins.py"))
        compiler = args.compiler.resolve(strict=True)
        assert compiler.is_file() and os.access(compiler, os.X_OK)
        with compiler.open("rb") as src:
            assert hashlib.file_digest(src, "sha256").hexdigest() == args.compiler_sha256
        state["compiler_sha256"] = args.compiler_sha256
        with tempfile.TemporaryDirectory(prefix="rg-timefmt-leaf-") as temp:
            work = Path(temp).resolve()
            for sub in ("source", "home", "tmp", "go-cache", "go-modcache"):
                (work / sub).mkdir(mode=0o700)
            env = dict(PATH=os.environ["PATH"], HOME=str(work / "home"), TMPDIR=str(work / "tmp"),
                       GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                       GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                       GOSUMDB="off", GOVCS="*:off", GOTELEMETRY="off", GOMAXPROCS="2",
                       GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "go-modcache"),
                       LC_ALL="C", TZ="UTC")
            src = work / "source"
            donor = args.donor.resolve(strict=True)

            def call(label, argv, *, cwd=src, timeout=120, check=True):
                return run(argv, cwd, env, timeout=timeout, check=check, proof=dest / label)

            state["phase"] = "authenticate-full-source"
            assert call("go-version", ["go", "version"])[1] == b"go version go1.26.3 linux/amd64\n"
            commit, tree = call("compiler-checkout", ["git", "--no-replace-objects", "show", "-s",
                                               "--format=%H%n%T", "HEAD"], cwd=HERE)[1].decode("ascii").splitlines()
            assert re.fullmatch(r"[0-9a-f]{40}", commit) and re.fullmatch(r"[0-9a-f]{40}", tree)
            if os.environ.get("GITHUB_ACTIONS") == "true":
                assert commit == os.environ["GITHUB_SHA"]
            state["compiler_commit"], state["compiler_tree"] = commit, tree
            original = sources(donor, env, run)
            for name, data in original.items():
                put(src, name, data)
                if name in {*PRODUCTION, *TESTS, "LICENSE", "go.mod", "go.sum"}:
                    put(dest, "original/" + name, data)
            record(dest, "pins.json", {k: {"git_blob": PINS[k], "sha256": digest(b), "bytes": len(b)}
                                       for k, b in original.items()})
            state["phase"] = "native-originals"
            _, raw_graph, err = call(
                "go-deps", ["go", "list", "-mod=readonly", "-deps", "-test", "-f",
                            "{{.Standard}} {{.ImportPath}}", "."])
            assert not err
            rows = [line.split(" ", 1) for line in raw_graph.decode("ascii").splitlines()]
            assert rows and all(len(row) == 2 and row[0] in ("true", "false") for row in rows)
            actual = {name for standard, name in rows if standard == "false"}
            stamp = f" [{PACKAGE}.test]"
            required = {PACKAGE, PACKAGE + ".test", PACKAGE + "_test" + stamp}
            assert required <= actual <= required | {PACKAGE + stamp}
            _, meta, err = call("go-package", ["go", "list", "-mod=readonly", "-json", "."])
            assert not err
            meta = json.loads(meta)
            assert (meta["ImportPath"], meta["GoFiles"], meta["XTestGoFiles"]) == (PACKAGE, PRODUCTION, TESTS)
            assert not any(meta.get(key) for key in (
                "IgnoredGoFiles", "CgoFiles", "SFiles", "EmbedFiles", "XTestEmbedFiles", "TestGoFiles"))
            pattern = "^(" + "|".join(NATIVE) + ")$"
            _, native, stderr = call("go-native", ["go", "test", "-p=2", "-json", "-count=1", "-mod=readonly",
                                                  "-run", pattern, "."])
            assert not stderr
            roots(native, set(NATIVE))
            state["native_passed"] = list(NATIVE)

            state["phase"] = "translate-two-authentic-examples"
            output = work / "generated"
            selectors = [item for root in EXAMPLES for item in ("--example-root", root)]
            rc, _, err = call("translate", [compiler, "translate", "--source", src, "--package", ".",
                                           "--tests", "examples", *selectors, "--rust-layout", "legacy",
                                           "--postprocess", "none", "--out", output], check=False)
            state["translation_exit"] = rc
            assert {path: (src / path).read_bytes() for path in original} == original
            if rc == 2:
                assert err and not os.path.lexists(output)
                state["phase"] = "native-passed-compiler-refused"
            else:
                assert rc == 0, err
                frozen = common["readable_project_files"](output)
                assert len(frozen) <= 80 and 0 < sum(map(len, frozen.values())) <= 2 * 1024 * 1024
                common["archive_readable_project"](dest / "generated", frozen)
                record(dest, "generated-files.json", {"/".join(k): digest(v) for k, v in frozen.items()})
                selection = json.loads(frozen[("go2rust-test-selection.json",)])
                assert {row["name"] for row in selection["roots"] if row["selected"]} == set(EXAMPLES)
                state["phase"] = "translator-emitted-unqualified"
            state["rust_executed"] = False
        with compiler.open("rb") as current:
            assert hashlib.file_digest(current, "sha256").hexdigest() == args.compiler_sha256
        print(json.dumps(state, sort_keys=True))
    finally:
        record(dest, "status.json", state)


def main():
    if not __debug__:
        raise SystemExit("Timefmt replay requires assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    for path in ("donor", "compiler", "evidence"):
        parser.add_argument("--" + path, required=True, type=Path)
    parser.add_argument("--compiler-sha256", required=True)
    replay(parser.parse_args())


if __name__ == "__main__":
    main()
