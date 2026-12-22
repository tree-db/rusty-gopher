#!/usr/bin/env python3
"""Run the exact typed startup probe over the unmodified GoJQ command graph."""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import stat
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
SUPPORT = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, record, pin, sha = (SUPPORT[k] for k in ("Capture", "write_json", "pin_input", "sha"))
DONOR = "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b"
DONOR_TREE = "3b476c5550aa956cbf63fcdca58a849c01fa45bb"
ROOT = "TestEagerLiteralOriginalGoJQRegistry"
PINS = {
    "LICENSE": "fe59004071d7bc2ad7bfc13e323d43206e3d0a59",
    "go.mod": "1f8fb609e8a5cdca6539f348b9ad6509df70f8e1",
    "go.sum": "011a7fd5d25d3852eb2170e66c2db8ed64faab0e",
    "builtin.go": "8ae4666cba1ccf1bbd2a3b81877b763816ee297f",
}


def blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def executable_digest(path):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        before = os.fstat(stream.fileno())
        identity = SUPPORT["identity"]
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1
        assert 0 < before.st_size <= 64 * 1024 * 1024
        assert identity(before) == identity(path.lstat())
        digest = hashlib.file_digest(stream, "sha256").hexdigest()
        assert identity(os.fstat(stream.fileno())) == identity(path.lstat()) == identity(before)
    return digest


def json_values(data):
    decoder = json.JSONDecoder()
    text = data.decode()
    white = re.compile(r"\s*")
    at = 0
    while (at := white.match(text, at).end()) < len(text):
        value, at = decoder.raw_decode(text, at)
        yield value


def active_source(donor, table):
    files = {}
    for row in table.rstrip(b"\0").split(b"\0"):
        header, raw_path = row.split(b"\t")
        mode, kind, oid = header.decode().split()
        assert kind == "blob" and mode in ("100644", "100755")
        name = raw_path.decode()
        p = Path(name)
        assert p.as_posix() == name and not p.is_absolute() and ".." not in p.parts
        file = donor / p
        assert file.resolve(strict=True) == file and stat.S_ISREG(file.lstat().st_mode)
        raw = pin(file)
        assert blob(raw) == oid and name not in files
        files[name] = {"blob": oid, "bytes": len(raw), "sha256": sha(raw)}
    assert len(files) == 101 and all(files[n]["blob"] == h for n, h in PINS.items())
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("donor", type=Path)
    parser.add_argument("proof", type=Path)
    args = parser.parse_args()
    donor, proof = args.donor.resolve(strict=True), args.proof.absolute()
    assert donor != REPO and not proof.is_relative_to(donor)
    assert not os.path.lexists(proof) and proof.parent.resolve(strict=True) == proof.parent
    proof.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-original-gojq-eager-") as d:
        work = Path(d).resolve()
        for name in ("tmp", "home", "cache", "modcache"):
            (work / name).mkdir(mode=0o700)
        env = {k: os.environ[k] for k in ("PATH", "SSL_CERT_FILE", "SSL_CERT_DIR") if k in os.environ}
        env |= {"HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "cache"),
                "GOMODCACHE": str(work / "modcache"), "GOENV": "off", "GOWORK": "off",
                "GOFLAGS": "", "GOEXPERIMENT": "", "GOTOOLCHAIN": "local", "GO111MODULE": "on",
                "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off",
                "GIT_CONFIG_NOSYSTEM": "1", "GOMAXPROCS": "2", "LC_ALL": "C", "TZ": "UTC"}
        cap = Capture(work)

        def run(label, argv, cwd=REPO, runner=None):
            return cap.run(argv, cwd, env if runner is None else runner, proof / label)

        def identity(label, repo):
            revision, err = run(label, ["git", "--no-replace-objects", "rev-parse", "HEAD", "HEAD^{tree}"], repo)
            assert not err
            commit, tree = revision.decode().splitlines()
            assert all(re.fullmatch("[0-9a-f]{40}", x) for x in (commit, tree))
            return commit, tree

        rev, tree = identity("compiler-checkout", REPO)
        assert rev == os.environ.get("GITHUB_SHA", rev)
        assert identity("donor-checkout", donor) == (DONOR, DONOR_TREE)
        record(proof / "provenance.json", {"compiler_git_commit": rev, "compiler_git_tree": tree,
               "donor_commit": DONOR, "donor_tree": DONOR_TREE,
               "scope": "native original command built and original builtin type/constructor/lookup/range probe only",
               "test": ROOT, "complete_generated_rust_app": False})
        assert run("go-version", ["go", "version"]) == (b"go version go1.26.3 linux/amd64\n", b"")
        listing, err = run("donor-files", ["git", "--no-replace-objects", "ls-tree", "-rz", "HEAD"], donor)
        assert not err
        source = active_source(donor, listing)
        record(proof / "physical-source.json", source)
        for name in PINS:
            raw = pin(donor / name)
            assert sha(raw) == source[name]["sha256"]
            cap.keep(proof / ("original-" + name), raw)
        status_command = ["git", "--no-replace-objects", "-c", "core.fsmonitor=false",
                          "status", "--porcelain=v1", "--untracked-files=normal"]
        assert run("donor-before", status_command, donor) == (b"", b"")

        sums = {}
        for line in pin(donor / "go.sum").decode().splitlines():
            module, version, h = line.split()
            assert (module, version) not in sums
            sums[module, version] = h
        modules = sorted(key for key in sums if not key[1].endswith("/go.mod"))
        assert len(modules) == 9
        acquisition = env | {"GOPROXY": "https://proxy.golang.org"}
        raw, err = run("module-download", ["go", "mod", "download", "-modcacherw", "-json",
                       *(name + "@" + version for name, version in modules)], donor, acquisition)
        rows = list(json_values(raw))
        assert not err and sorted((r["Path"], r["Version"]) for r in rows) == modules
        for m in rows:
            n, version = m["Path"], m["Version"]
            assert "Error" not in m and m["Sum"] == sums[n, version]
            assert m["GoModSum"] == sums[n, version + "/go.mod"]
            assert Path(m["Dir"]).resolve(strict=True).is_relative_to(work / "modcache")
        # Go's module graph inspects two older transitive go.mod files,
        # even though those versions are not selected as package code.
        mod_only = sorted((name, version.removesuffix("/go.mod")) for name, version in sums
                          if version.endswith("/go.mod") and (name, version.removesuffix("/go.mod")) not in modules)
        assert len(mod_only) == 2
        raw, err = run("module-only-metadata", ["go", "list", "-m", "-json", "-mod=readonly",
                       *(name + "@" + version for name, version in mod_only)], donor, acquisition)
        meta = list(json_values(raw))
        assert not err and sorted((m["Path"], m["Version"]) for m in meta) == mod_only
        for m in meta:
            name, version = m["Path"], m["Version"]
            assert "Error" not in m and not m.get("Dir")
            path = work / "modcache" / "cache" / "download" / name / "@v" / (version + ".mod")
            assert path.resolve(strict=True) == path and Path(m["GoMod"]) == path
            body = pin(path)
            # Go's documented h1 of a lone go.mod (not a module ZIP).
            digest_line = (sha(body) + "  go.mod\n").encode()
            checksum = "h1:" + base64.b64encode(hashlib.sha256(digest_line).digest()).decode()
            assert checksum == sums[name, version + "/go.mod"]
        assert run("module-verify", ["go", "mod", "verify"], donor) == (b"all modules verified\n", b"")
        assert active_source(donor, listing) == source
        dep_graph, err = run("typed-original-dependencies",
                             ["go", "list", "-deps", "-mod=readonly", "-f",
                              "{{.ImportPath}}\t{{.Name}}", "./cmd/gojq"], donor)
        assert not err
        deps = [tuple(row.split("\t")) for row in dep_graph.decode().splitlines()]
        assert all(len(row) == 2 and all(row) for row in deps)
        names = dict(deps)
        assert len(deps) == len(names)
        command_packages = {"github.com/itchyny/gojq": "gojq", "github.com/itchyny/gojq/cli": "cli",
                            "github.com/itchyny/gojq/cmd/gojq": "main"}
        assert all(names[path] == expected for path, expected in command_packages.items())
        record(proof / "dependency-boundary.json", {"typed_packages": len(deps),
               "command_packages": command_packages})

        exe = work / "exact-compiler-test"
        run("compiler-test-build", ["go", "test", "-c", "-p", "2", "-trimpath",
                                     "-tags=gojq_original_registry_qualification", "-o", exe, "./internal/compiler"])
        assert exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe
        exe_sha = executable_digest(exe)
        runner = env | {"RUSTY_GOPHER_EAGER_GOJQ_SOURCE": str(donor), "GOFLAGS": "-mod=readonly"}
        try:
            tested, err = run("exact-named-test", ["go", "tool", "test2json", "-t", "-p",
                              "example.invalid/go2rust/internal/compiler", exe,
                              "-test.v=test2json", "-test.count=1", "-test.run=^" + ROOT + "$"], runner=runner)
        finally:
            assert active_source(donor, listing) == source
            assert run("donor-after", status_command, donor) == (b"", b"")
        events = [json.loads(row) for row in tested.splitlines()]
        assert not err and all(x["Package"] == "example.invalid/go2rust/internal/compiler" and
                               x["Action"] not in ("skip", "fail") for x in events)
        assert [x.get("Test") for x in events if x["Action"] == "run"] == [ROOT]
        assert [x.get("Test") for x in events if x["Action"] == "pass"] == [ROOT, None]
        output = "".join(x.get("Output", "") for x in events if x.get("Test") == ROOT)
        expected = re.compile(r"native original GoJQ command built; original builtin\.go: 62 keys, "
                              r"25 recursively defined record types, ([1-9][0-9]*) fresh typed pointer allocations, "
                              r"([1-9][0-9]*) allocated empty slices; no complete generated Rust app proof")
        [witness] = expected.finditer(output)
        assert executable_digest(exe) == exe_sha
        record(proof / "receipt.json", {"test": ROOT, "status": 0, "compiler_test_binary_sha256": exe_sha,
               "raw_go_test_json_sha256": sha(tested), "original_builtin_blob": PINS["builtin.go"],
               "key_count": 62, "record_types": 25, "fresh_pointer_sites": int(witness[1]),
               "allocated_empty_slices": int(witness[2]), "typed_lookup_sites": 1, "typed_range_sites": 1,
               "complete_generated_rust_app": False})


if __name__ == "__main__":
    main()
