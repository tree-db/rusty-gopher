"""Replay only unchanged Go 1.26.3 valimp through the native and Rust graphs."""
import argparse
import importlib.util
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import sys
import tempfile


ROOT = Path(__file__).resolve().parents[3]
RUNDIR = ROOT / "audits/official-go/rundir"
LICENSE_SHA256 = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
FILES = {
    "valimp.go": "40df49f83bef07a3f4c5d8fd4000d97484c3f224",
    "valimp.dir/a.go": "2ed0063cfd6473855a71a27e3327130ae6c553a2",
    "valimp.dir/main.go": "e357af4615f1ab74c623d640bb236fddc5723f79",
}
GO_TYPES = ("int", "string")


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"missing verifier helper: {path}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def verified_run(h, evidence, label, args, cwd, env, timeout=90):
    proc = h.run_recorded(evidence, label, args, cwd, env, timeout=timeout)
    if proc is None:
        raise RuntimeError(f"{label} timed out")
    if proc.returncode:
        raise RuntimeError(f"{label} returned {proc.returncode}: {proc.stderr.decode(errors='replace')}")
    return proc


def mappings(h, snapshot, source):
    manifest = json.loads(snapshot[("go2rust-manifest.json",)])
    rows = manifest["files"]
    expected = {"valimp.dir/a.go": "test/a", "valimp.dir/main.go": "main"}
    assert len(rows) == 2 and {r["go"] for r in rows} == set(expected), rows
    mapped = {}
    for row in rows:
        name = row["go"]
        assert row["package"] == expected[name] and row["sha256"] == h.sha(source[name]), row
        rust = PurePosixPath(row["rust"])
        assert not rust.is_absolute() and ".." not in rust.parts and rust.parts[0] == "src", row
        assert rust.suffix == ".rs" and rust.parts in snapshot, row
        mapped[name] = Path(*rust.parts)
    assert len(set(mapped.values())) == 2, mapped
    records = json.loads(snapshot[("go2rust-generic-records.json",)])
    funcs = json.loads(snapshot[("go2rust-specializations.json",)])
    assert len(records) == 2 and all(r["package"] == "test/a" and r["type"] == "Value" and not r.get("test_only")
                                      for r in records), records
    assert {tuple(r["go_type_args"]) for r in records} == {(kind,) for kind in GO_TYPES}, records
    assert len(funcs) == 4 and all(r["package"] == "test/a" and not r.get("test_only") for r in funcs), funcs
    assert {(r["function"], tuple(r["go_type_args"])) for r in funcs} == {
        (fn, (kind,)) for fn in ("Get", "Set") for kind in GO_TYPES
    }, funcs
    a = snapshot[tuple(mapped["valimp.dir/a.go"].parts)].decode()
    decorated = re.findall(r"(?m)^\s*#\[inline\(never\)\]\n\s*(?:pub(?:\(crate\))?\s+)?fn\s+([A-Za-z_]\w*)\(", a)
    free = {r["rust_symbol"] for r in funcs}
    assert len(free) == 4 and len(decorated) == 8 and free.issubset(decorated), decorated
    assert sorted(name for name in decorated if name not in free) == ["g_Get", "g_Get", "g_Set", "g_Set"], decorated
    return mapped


def project_inventory(h, files):
    rows = {"/".join(parts): {"bytes": len(data), "sha256": h.sha(data)}
            for parts, data in sorted(files.items())}
    digest = h.sha(json.dumps(rows, sort_keys=True, separators=(",", ":")).encode("ascii"))
    return {"sha256": digest, "files": rows}


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n")


def verify(cli, out):
    if not __debug__:
        raise RuntimeError("assertions must remain enabled")
    h = load("existing_go_testdir_tools", ROOT / "audits/go-testdir-run/run.py")
    snapshotter = load("bounded_rust_evidence", ROOT / "scripts/verify/verify-gbe-original-builtins.py")
    rundir = load("pinned_rundir_input", RUNDIR / "verify_rundir.py")
    out.mkdir()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOTELEMETRY="off",
               GOPROXY="off", GOSUMDB="off", GOMAXPROCS="2")
    for k in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GO_GCFLAGS", "RUSTFLAGS",
              "CARGO_ENCODED_RUSTFLAGS", "CARGO_TARGET_DIR"):
        env.pop(k, None)
    def run(label, args, cwd=ROOT, runenv=env, timeout=90):
        return verified_run(h, out, label, args, cwd, runenv, timeout)

    go = run("go-version", ["go", "version"])
    assert go.stdout == b"go version go1.26.3 linux/amd64\n", go.stdout
    go_root = Path(os.fsdecode(run("goroot", ["go", "env", "GOROOT"]).stdout.strip())).resolve(strict=True)
    source_root = go_root / "test/typeparam"
    license_bytes = (go_root / "LICENSE").read_bytes()
    assert h.sha(license_bytes) == LICENSE_SHA256
    (out / "GO-LICENSE").write_bytes(license_bytes)
    authentic = {relative: rundir.inspect(source_root / relative, blob) for relative, blob in FILES.items()}
    source = out / "original"
    for relative, data in authentic.items():
        dest = source / relative
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(data)
    commit, tree = run("checkout", ["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"]).stdout.decode().splitlines()
    (out / "PROVENANCE.json").write_text(json.dumps(dict(
        commit=commit, tree=tree, compiler_sha256=h.sha(cli.read_bytes()), inputs=FILES, license_sha256=LICENSE_SHA256,
        run_id=os.getenv("GITHUB_RUN_ID"), run_attempt=os.getenv("GITHUB_RUN_ATTEMPT")), indent=2) + "\n")
    sysroot = Path(os.fsdecode(run("rust-sysroot", ["rustc", "--print", "sysroot"]).stdout.strip())) / "bin"
    rv = run("rust-version", [sysroot / "rustc", "-vV"]).stdout.splitlines()
    assert b"release: 1.93.1" in rv and b"host: x86_64-unknown-linux-gnu" in rv

    with tempfile.TemporaryDirectory(prefix="rg-valimp-") as tmp:
        work = Path(tmp)
        staged, generated, tools, home, empty, run_dir = (work / n for n in
            ("native-stage", "generated", "tools", "home", "empty-path", "run"))
        for directory in (tools, home, empty, run_dir):
            directory.mkdir()
        # The existing unmodified runner uses the canonical test and separately
        # compiles/links the authentic graph to assert native streams and exit.
        run("native-driver", [sys.executable, "-IB", RUNDIR / "verify_rundir.py",
            "--catalog", RUNDIR / "package-graphs.json", "--goroot", go_root, "--out", staged,
            "--case", "valimp", "--native"], timeout=380)
        for filename in ("official-go.log", "rundir-graph.json", "valimp.stdout", "valimp.stderr"):
            assert (staged / filename).is_file() and not (staged / filename).is_symlink(), filename
            shutil.copyfile(staged / filename, out / filename)
        native = json.loads((out / "rundir-graph.json").read_bytes())
        assert list(native["cases"]) == ["valimp"] and native["native_status"] == "passed-official-testdir-and-byte-replay"
        assert (out / "valimp.stdout").read_bytes() == (out / "valimp.stderr").read_bytes() == b""
        for relative, expected in authentic.items():
            assert (staged / relative).read_bytes() == expected
        run("translate", [cli, "translate", "--source", source_root, "--official-rundir", "valimp",
                          "--postprocess", "none", "--out", generated])
        snapshot = snapshotter.readable_project_files
        archive = snapshotter.archive_readable_project
        emitted = snapshot(generated)
        archived = out / "generated"
        archive(archived, emitted)
        frozen = snapshot(archived)
        frozen_inventory = project_inventory(h, frozen)
        write_json(out / "generated-inventory.json", frozen_inventory)
        assert frozen == emitted, "retained Rust project differs from translation"
        mapped = mappings(h, frozen, authentic)
        shutil.rmtree(staged)
        assert not list(generated.rglob("*.go"))
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = sysroot / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            if not tool:
                raise RuntimeError(f"missing required tool: {name}")
            (tools / name).symlink_to(tool)
        assert shutil.which("go", path=str(tools)) is None
        runenv = {"PATH": str(empty), "HOME": str(home), "LC_ALL": "C"}
        buildenv = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                    "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1"}
        results = {}
        for profile in ("debug", "release"):
            target, clone = work / ("cargo-" + profile), work / ("clone-" + profile)
            assert not target.exists()
            archive(clone, frozen)
            before, archive_before = snapshot(clone), snapshot(archived)
            custody_path = out / (profile + ".source-custody.json")
            custody = dict(frozen_snapshot_sha256=frozen_inventory["sha256"],
                           before_sha256=project_inventory(h, before)["sha256"],
                           archive_before_sha256=project_inventory(h, archive_before)["sha256"])
            write_json(custody_path, custody)
            assert before == archive_before == frozen, profile
            args = ["cargo", "build", "--offline", "--locked", "--message-format=json"]
            if profile == "release":
                args.append("--release")
            try:
                build = run(profile + "-build", args, clone, buildenv | {"CARGO_TARGET_DIR": str(target)})
            finally:
                after, archive_after = snapshot(clone), snapshot(archived)
                custody.update(after_sha256=project_inventory(h, after)["sha256"],
                               archive_after_sha256=project_inventory(h, archive_after)["sha256"])
                write_json(custody_path, custody)
                assert after == before == archive_after == frozen, profile
            binary, deps = h.freshly_compiled_rust_binary(build.stdout.splitlines(), target, profile, clone,
                                                         clone / mapped["valimp.dir/main.go"])
            owner_binary, owner_deps = h.freshly_compiled_rust_binary(build.stdout.splitlines(), target, profile,
                                                                     clone, clone / mapped["valimp.dir/a.go"])
            assert binary == owner_binary and deps == owner_deps
            (out / (profile + ".rustc-dep-info")).write_bytes(deps)
            custody.update(rustc_dep_info_sha256=h.sha(deps), mapped_rust_dependencies={
                go: {"rust": rust.as_posix(), "sha256": h.sha(after[rust.parts])} for go, rust in mapped.items()})
            write_json(custody_path, custody)
            runtime = run(profile, [binary], run_dir, runenv)
            assert (runtime.stdout, runtime.stderr) == (b"", b""), profile
            assert snapshot(clone) == before == snapshot(archived) == frozen, profile
            results[profile] = dict(exit=0, stdout_bytes=0, stderr_bytes=0, rustc_dep_info_sha256=h.sha(deps))
        write_json(out / "receipt.json", dict(
            original="test/typeparam/valimp.go", native_status=native["native_status"], completed=results,
            frozen_snapshot_sha256=frozen_inventory["sha256"],
            mapped={go: rust.as_posix() for go, rust in mapped.items()}))
    print("PASS: canonical and direct native valimp and its two unchanged mapped files in Go-free Rust debug/release")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    arguments = parser.parse_args()
    verify(arguments.compiler.resolve(strict=True), arguments.evidence.resolve())
