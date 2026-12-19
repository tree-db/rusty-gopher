"""Replay the stock #211 audit offline using a local checkout and existing compiler."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import resource
import shutil
import subprocess
import sys
import tempfile

# The replay and its pinned audit driver use assertions for validation.
if not __debug__:
    raise SystemExit("Replay requires Python assertions; do not use -O or -OO.")

HERE = Path(__file__).resolve().parent
BASE = HERE.parent
BASELINE = json.loads((HERE / "qualification.json").read_text())
INPUTS = BASELINE["inputs"]
STOCK = {
    "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
    "GOTOOLCHAIN": "local", "GOPROXY": "off", "GOSUMDB": "off",
    "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
    "GOMAXPROCS": "1", "CGO_ENABLED": "0", "GOTELEMETRY": "off",
    "RUSTUP_AUTO_INSTALL": "0",
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def rows(path):
    return {r["id"]: r for r in map(json.loads, path.read_text().splitlines())}


def replay_env():
    env = {**os.environ, **STOCK}
    # The inherited Go cache may be reused, but a user-supplied cache
    # program would execute as part of otherwise offline admission.
    for key in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    return env


def run_audit(out, cli, env, mode, *extra):
    # The pinned auditor owns each workload deadline and reaps its process
    # group, using separate sessions per workload. Wait for that cleanup:
    # a timeout here would kill the auditor but not its active child group.
    subprocess.run([sys.executable, "-I", out / "audit.py", mode, cli, "replay", *extra],
                   env=env, check=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("upstream", type=Path, help="local Go by Example Git checkout")
    p.add_argument("compiler", type=Path, help="existing #211 go2rust binary")
    p.add_argument("output", type=Path, help="new isolated scratch directory")
    p.add_argument("--allow-different-binary", action="store_true",
                   help="compare against archived results; not exact binary qualification")
    args = p.parse_args()
    repo = args.upstream.resolve(strict=True)
    cli = args.compiler.resolve(strict=True)
    out = args.output.parent.resolve(strict=True) / args.output.name
    if out.exists() or out.is_symlink() or any(out.is_relative_to(r) for r in (repo, HERE.parents[2])):
        p.error("output must be new and outside either checkout")
    if shutil.disk_usage(out.parent).free < 96 * 1024**2:
        p.error("at least 96 MiB of free scratch is required; use a warm Go build cache")
    if not sys.platform.startswith("linux"):
        p.error("this exact replay uses Linux/amd64")
    file_limit = 32 * 1024**2
    _, hard = resource.getrlimit(resource.RLIMIT_FSIZE)
    resource.setrlimit(resource.RLIMIT_FSIZE,
                       (file_limit if hard == resource.RLIM_INFINITY else min(file_limit, hard), hard))

    env = replay_env()
    assert subprocess.check_output(["go", "version"], env=env, timeout=10, text=True).strip() == INPUTS["tools"]["go"]
    assert subprocess.check_output(["rustc", "--version"], env=env, timeout=10, text=True).strip() == INPUTS["tools"]["rust"]
    actual = digest(cli.read_bytes())
    if actual != INPUTS["compiler_sha256"]:
        if not args.allow_different_binary:
            p.error("compiler digest differs from the measured #211 binary")
        print("Comparing a different executable against the archived observations.", file=sys.stderr)

    def git(*argv):
        return subprocess.check_output(
            ["git", "--no-replace-objects", "-C", repo, *argv],
            env={**env, "GIT_NO_LAZY_FETCH": "1"}, timeout=20)

    commit = INPUTS["gobyexample_commit"]
    assert git("rev-parse", commit + "^{commit}").decode().strip() == commit
    assert git("rev-parse", commit + "^{tree}").decode().strip() == INPUTS["replay_upstream_git_tree"]
    pins = {
        "audit.py": "replay_parent_auditor_sha256",
        "source-index.json": "pinned_source_inventory_sha256",
        "auxiliary-index.json": "replay_parent_auxiliary_inventory_sha256",
    }
    for name, key in pins.items():
        assert digest((BASE / name).read_bytes()) == INPUTS[key], name
    index = json.loads((BASE / "source-index.json").read_text())
    auxiliary = json.loads((BASE / "auxiliary-index.json").read_text())
    paths = {s for s in git("ls-tree", "-r", "--name-only", commit, "--", "examples").decode().splitlines()
             if s.endswith(".go")}
    assert paths == {r["path"] for r in index} and len(paths) == len(index) == 85
    expected_native = rows(HERE / "native.jsonl")
    safe_names = [s.split("#", 1)[0].strip() for s in (HERE / "safe-run.txt").read_text().splitlines()]
    safe_names = [s for s in safe_names if s]
    assert sorted(safe_names) == sorted(expected_native)
    assert set(safe_names) <= {PurePosixPath(s).parent.name for s in paths}

    out.mkdir()
    for item in index + auxiliary:
        rel = PurePosixPath(item["path"])
        assert not rel.is_absolute() and ".." not in rel.parts and rel.as_posix() == item["path"]
        data = git("show", commit + ":" + rel.as_posix())
        blob = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
        assert len(data) == item["size"] and blob == item["sha"], rel
        dest = out / "upstream" / rel
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(data)

    for name in ("audit.py", "source-index.json"):
        shutil.copyfile(BASE / name, out / name)
    shutil.copyfile(HERE / "safe-run.txt", out / "safe-run.txt")
    tools = out / "native-tools"
    tools.mkdir()
    for name in ("cc", "gcc", "ar", "as", "ld"):
        path = shutil.which(name)
        if path:
            (tools / name).symlink_to(Path(path).resolve())
    assert not shutil.which("go", path=str(tools))

    run_audit(out, cli, env, "admit")
    scratch = out / "replay-default"
    archived = rows(HERE / "admission.jsonl")
    measured = rows(scratch / "admission.jsonl")
    assert archived.keys() == measured.keys()
    goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True, env=env, timeout=10).strip()
    for slug, got in measured.items():
        expected = archived[slug]
        for field in ("status", "exit", "git_blob", "go_sha256"):
            assert expected[field] == got[field], (slug, field, got[field])
        if "diagnostic" in expected:
            diagnostic = dict(got["diagnostic"])
            diagnostic["detail"] = diagnostic["detail"].replace(goroot, "<GOROOT>")
            assert diagnostic == expected["diagnostic"], (slug, diagnostic)

    run_audit(out, cli, env, "verify", "--only", ",".join(safe_names))
    checked = rows(scratch / "native.jsonl")
    assert checked.keys() == expected_native.keys()
    for slug, got in checked.items():
        expected = expected_native[slug]
        for field in ("status", "go_exit", "rust_exit", "go_sha256"):
            assert got[field] == expected[field], (slug, field, got[field])
        fields = ("go_tests", "rust_tests") if slug == "testing-and-benchmarking" else ("go_stdout_sha256", "rust_stdout_sha256")
        for field in fields:
            assert got[field] == expected[field], (slug, field, got[field])
    test_ledger = "generated/testing-and-benchmarking/go2rust-test-selection.json"
    assert (scratch / test_ledger).read_bytes() == (HERE / "test-selection.json").read_bytes()

    constants = json.loads((HERE / "constants-opt-in.json").read_text())
    module = scratch / "modules/constants"
    assert digest((module / "constants.go").read_bytes()) == constants["go_sha256"]
    with tempfile.TemporaryDirectory(prefix="constants-", dir=out) as tmp:
        t = Path(tmp)
        rust = t / "rust"
        subprocess.run([cli, "translate", "--source", module, "--package", ".", "--tests", "omit", "--postprocess",
                        "none", "--allow-host-trig", "--out", rust], env=env, timeout=35, check=True)
        go_bin, rust_bin = t / "go-ref", t / "rust-ref"
        subprocess.run(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-ldflags=-s -w",
                        "-o", go_bin, "."], cwd=module, env=env, timeout=55, check=True)
        root = subprocess.check_output(["rustc", "--print", "sysroot"], text=True, env=env, timeout=10).strip()
        isolated = {"PATH": str(tools), "HOME": str(t), "TMPDIR": str(t), "TZ": "UTC", "LANG": "C.UTF-8"}
        subprocess.run([Path(root) / "bin/rustc", "--edition=2021", "-Awarnings", "-C", "strip=symbols",
                        "--crate-name", "go2rust_output", rust / "src/main.rs", "-o", rust_bin],
                       cwd=t, env=isolated, timeout=35, check=True)
        ref, port = (subprocess.run([exe], cwd=t, env=isolated, timeout=8, capture_output=True, check=True)
                     for exe in (go_bin, rust_bin))
        for stream in ("stdout", "stderr"):
            data = getattr(ref, stream)
            assert data == getattr(port, stream) and digest(data) == constants["opt_in"][f"go_rust_{stream}_sha256"], stream
    print("Verified 85 admissions/refusals, 13 unchanged program outputs and two named unit roots; Constants opt-in agrees.")


if __name__ == "__main__":
    main()
