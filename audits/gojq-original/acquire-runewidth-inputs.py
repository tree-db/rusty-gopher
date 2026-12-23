#!/usr/bin/env python3
"""Warm the private replay cache only from the verified, unchanged GoJQ go.sum."""

import argparse
import hashlib
import importlib.util
import os
from pathlib import Path
import re


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
HELPER_SHA256 = "069786af55b002329106df8167549e49af479523342a00e6e89aa4364f784dfb"


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--donor", type=Path, required=True)
    p.add_argument("--go", type=Path, required=True)
    p.add_argument("--cache", type=Path, required=True)
    p.add_argument("--work", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    a = p.parse_args()
    assert __debug__
    donor, go = a.donor.resolve(strict=True), a.go.resolve(strict=True)
    cache, work, evidence = (x.absolute() for x in (a.cache, a.work, a.evidence))
    roots = (REPO, donor, cache, work, evidence)
    assert len(set(roots)) == len(roots)
    assert all(not x.is_relative_to(y) for x in roots for y in roots if x != y)
    for d in (cache, work, evidence):
        d.mkdir(mode=0o700)
        assert d.resolve(strict=True) == d
    for name in ("home", "tmp", "go-cache", "gopath"):
        (work / name).mkdir(mode=0o700)

    helper = HERE / "verify-baseline.py"
    assert hashlib.sha256(helper.read_bytes()).hexdigest() == HELPER_SHA256
    spec = importlib.util.spec_from_file_location("gojq_pinned_runner", helper)
    runner = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(runner)
    env = {k: os.environ[k] for k in ("PATH", "SSL_CERT_FILE", "SSL_CERT_DIR") if k in os.environ}
    env |= dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"), GOTMPDIR=str(work / "tmp"),
                GOCACHE=str(work / "go-cache"), GOMODCACHE=str(cache), GOPATH=str(work / "gopath"),
                GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOSUMDB="off",
                GOPROXY="off", GOTELEMETRY="off", GOVCS="*:off", LC_ALL="C", TZ="UTC",
                GOMAXPROCS="2")

    def run(label, argv, *, offline=True):
        local = env if offline else env | {"GOPROXY": runner.CORE}
        return runner.success(runner.command(label, argv, donor, local, work, evidence,
                                             timeout=120, limit=256 * 1024), label)

    assert run("acquisition-go-version", [go, "version"]) == (b"go version go1.26.3 linux/amd64\n", b"")
    original = runner.authentic_inputs(donor, env)
    rev, tree = runner.git(REPO, env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines()
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert os.environ["GITHUB_SHA"] == rev
    runner.record(evidence, "immutable-acquisition-scope.json", {
        "checkout_commit": rev, "checkout_tree": tree, "donor": runner.DONOR, "donor_tree": runner.TREE,
        "exact_go_mod": original["go.mod"], "exact_go_sum": original["go.sum"],
        "acquisition_is_metadata_and_module_bytes_only": True,
    })
    sums = {}
    for line in (donor / "go.sum").read_text().splitlines():
        name, version, h1 = line.split()
        assert (name, version) not in sums and re.fullmatch(r"h1:[A-Za-z0-9+/]{43}=", h1)
        sums[name, version] = h1
    pins = sorted((m, v) for m, v in sums if not v.endswith("/go.mod"))
    assert len(pins) == 9 and all((m, v + "/go.mod") in sums for m, v in pins)
    acquired, err = run("pinned-module-download", [go, "mod", "download", "-modcacherw", "-json",
                                                   *(f"{m}@{v}" for m, v in pins)], offline=False)
    assert not err
    modules = list(runner.json_records(acquired))
    assert sorted((m["Path"], m["Version"]) for m in modules) == pins
    for m in modules:
        name, version = m["Path"], m["Version"]
        assert "Error" not in m and m["Sum"] == sums[name, version] and m["GoModSum"] == sums[name, version + "/go.mod"]
        assert Path(m["Dir"]).resolve(strict=True).is_relative_to(cache)
    graph, err = run("pinned-module-graph", [go, "list", "-m", "-mod=readonly", "-json", "all"], offline=False)
    assert not err
    for m in runner.json_records(graph):
        assert ((m.get("Main") and m["Path"] == runner.PKG) or
                ((m["Path"], m["Version"] + "/go.mod") in sums and not m.get("Replace")))
    assert runner.authentic_inputs(donor, env) == original
    assert run("offline-module-verify", [go, "mod", "verify"]) == (b"all modules verified\n", b"")


if __name__ == "__main__":
    main()
