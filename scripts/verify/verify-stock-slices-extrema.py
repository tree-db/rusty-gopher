"""Qualify stock Go 1.26.3 slices.ExampleMin/ExampleMax and a separate []int control."""
import argparse
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import tempfile

REPO = Path(__file__).resolve().parents[2]
PIN = "2dc996f71b0ebafb77e64433e58333e049488a3c"
EXAMPLE_SHA = "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2"
SORT_SHA = "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df"
LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
EXAMPLES = {"ExampleMin": b"-10", "ExampleMax": b"42"}
CONTROL = r"""package main

import (
	"fmt"
	"slices"
)

func chooseWindow(base, calls []int) []int {
	calls[0] = calls[0] + 1
	return base[1:4]
}

func maximum(window []int) int {
	return slices.Max[[]int](window)
}

func main() {
	base := []int{-90, -7, 4, 4, 90}
	alias := base
	window := base[1:4]
	calls := []int{0}
	beforeMin := slices.Min(chooseWindow(base, calls))
	beforeMax := maximum(window)
	ncalls := calls[0]
	fmt.Println(beforeMin, beforeMax, ncalls)

	alias[2] = -12
	afterMin := slices.Min(window)
	afterMax := maximum(window)
	first, untouched := base[0], base[4]
	size, capacity := len(window), cap(window)
	fmt.Println(afterMin, afterMax, first, untouched, size, capacity)

	tie := []int{5}
	tieMin := slices.Min(tie)
	tieMax := slices.Max(tie)
	fmt.Println(tieMin, tieMax)

	edges := []int{-9223372036854775808, 0, 9223372036854775807}
	lower := slices.Min(edges)
	upper := slices.Max(edges)
	fmt.Println(lower, upper)
}
""".encode()
CONTROL_STDOUT = b"-7 4 1\n-12 4 -90 90 3 4\n5 5\n-9223372036854775808 9223372036854775807\n"
INT_ADAPTER = b"crate::go_slices::int_extremum("


def exact_test_dep_info(build, target, mode, clone, mapped, frozen):
    rows = [json.loads(line) for line in build.stdout.splitlines()]
    [artifact] = [row for row in rows if row["reason"] == "compiler-artifact"
                  and row.get("executable") and row["profile"]["test"]]
    assert [row["success"] for row in rows if row["reason"] == "build-finished"] == [True]
    assert artifact["fresh"] is False and artifact["manifest_path"] == str(clone / "Cargo.toml")
    exe = Path(artifact["executable"])
    assert exe.parent == target / mode / "deps" and exe.parent.resolve(strict=True) == exe.parent
    crate_name = artifact["target"]["name"].replace("-", "_")
    assert re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", exe.name)
    assert exe.is_file() and not exe.is_symlink()
    path = exe.with_suffix(".d")
    meta = path.lstat()
    assert stat.S_ISREG(meta.st_mode) and meta.st_nlink == 1 and 0 < meta.st_size <= 256 * 1024

    def identity(info):
        return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink,
                info.st_size, info.st_mtime_ns, info.st_ctime_ns)

    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
        opened = os.fstat(stream.fileno())
        assert identity(opened) == identity(meta)
        data = stream.read(opened.st_size + 1)
        assert len(data) == opened.st_size
        assert identity(os.fstat(stream.fileno())) == identity(opened) == identity(path.lstat())
    prefix = str(exe).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [sources] = [line[len(prefix):] for line in data.decode().splitlines() if line.startswith(prefix)]
    dependencies = {(clone / re.sub(r"\\(.)", r"\1", token)).resolve()
                    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", sources)}
    entry = Path(artifact["target"]["src_path"])
    assert entry.is_relative_to(clone / "src") and not entry.is_symlink()
    assert {entry.resolve(strict=True), (clone / mapped).resolve(strict=True),
            (clone / "src/go_slices.rs").resolve(strict=True)} <= dependencies
    assert {p for p in dependencies if p.suffix == ".rs"} <= {
        clone.joinpath(*part).resolve(strict=True) for part in frozen if part[-1].endswith(".rs")}
    return exe, data


def main(compiler, evidence):
    if not __debug__:
        raise RuntimeError("proof assertions must remain enabled")
    audit = runpy.run_path(REPO / "audits/go-testdir-run/run.py")
    shared = runpy.run_path(REPO / "scripts/verify/verify-gbe-original-builtins.py")
    sha, record = audit["sha"], audit["run_recorded"]
    snapshot, archive = shared["readable_project_files"], shared["archive_readable_project"]
    evidence.mkdir(mode=0o700)
    env = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOMAXPROCS="2", GOTOOLCHAIN="local",
                            GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GO_GCFLAGS", "RUSTFLAGS",
                "CARGO_ENCODED_RUSTFLAGS", "CARGO_TARGET_DIR"):
        env.pop(key, None)

    def run(label, cmd, cwd=REPO, e=env):
        process = record(evidence, label, cmd, cwd, e, timeout=90)
        assert process is not None and process.returncode == 0, label
        return process

    def write(path, value):
        (evidence / path).write_text(json.dumps(value, indent=2) + "\n")

    def inventory(files):
        rows = {"/".join(parts): {"bytes": len(data), "sha256": sha(data)}
                for parts, data in sorted(files.items())}
        return {"files": rows, "sha256": sha(json.dumps(rows, sort_keys=True, separators=(",", ":")).encode())}

    go_version = run("go-version", ["go", "version"]).stdout
    assert go_version == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(os.fsdecode(run("goroot", ["go", "env", "GOROOT"]).stdout.strip())).resolve(strict=True)
    original, sort, license = ((goroot / path).read_bytes() for path in
                               ("src/slices/example_test.go", "src/slices/sort.go", "LICENSE"))
    assert (sha(original), sha(sort), sha(license)) == (EXAMPLE_SHA, SORT_SHA, LICENSE_SHA)
    (evidence / "example_test.go.source").write_bytes(original)
    (evidence / "control.go.source").write_bytes(CONTROL)
    (evidence / "GO-LICENSE").write_bytes(license)
    for name, want in EXAMPLES.items():
        body = original.split(f"func {name}() {{".encode(), 1)[1].split(b"\n}\n", 1)[0]
        assert body.split(b"\t// Output:\n\t// ", 1)[1].strip() == want
    (evidence / "control.expected").write_bytes(CONTROL_STDOUT)
    revision, tree = run("checkout", ["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"]).stdout.decode().splitlines()
    write("provenance.json", dict(checkout=revision, tree=tree, compiler_sha256=sha(compiler.read_bytes()),
                                 go_source_revision=PIN, original_sha256=EXAMPLE_SHA, sort_sha256=SORT_SHA,
                                 go_license_sha256=LICENSE_SHA, control_sha256=sha(CONTROL), fixed_cohort_credit=False))

    sysroot = Path(os.fsdecode(run("rust-sysroot", ["rustc", "--print", "sysroot"]).stdout.strip())) / "bin"
    rust_version = run("rust-version", [sysroot / "rustc", "-vV"]).stdout.splitlines()
    assert b"release: 1.93.1" in rust_version and b"host: x86_64-unknown-linux-gnu" in rust_version

    with tempfile.TemporaryDirectory(prefix="rg-slice-extrema-") as name:
        work = Path(name).resolve()
        raw_go = run("stock-go", ["go", "test", "-p", "1", "-count=1", "-json", "-run", "^Example(Min|Max)$", "slices"], work)
        events = [json.loads(line) for line in raw_go.stdout.splitlines()]
        assert not raw_go.stderr
        assert sorted(row["Test"] for row in events if row["Action"] == "pass" and "Test" in row) == sorted(EXAMPLES)
        [package_pass] = [row for row in events if row["Action"] == "pass" and "Test" not in row]
        assert package_pass["Package"] == "slices"
        stages = {}
        for label, fixture, raw in (("stock", "example_test.go", original), ("control", "main.go", CONTROL)):
            source = work / (label + "-source")
            source.mkdir()
            (source / "go.mod").write_text(f"module example.invalid/int-extrema-{label}\n\ngo 1.26.3\n")
            (source / fixture).write_bytes(raw)
            if label == "stock":
                (source / "stock.go").write_text("package slices\n")
                flags = ["--tests", "examples", "--example-root", "ExampleMin", "--example-root", "ExampleMax"]
            else:
                flags = ["--tests", "omit"]
                exe = work / "native-control"
                run("control-go-build", ["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", exe, "."], source)
                native = run("control-go", [exe], work)
                assert native.stdout == CONTROL_STDOUT and not native.stderr
                exe.unlink()
            live, retained = work / (label + "-translated"), evidence / (label + "-generated")
            run(label + "-translate", [compiler, "translate", "--source", source, "--package", ".",
                                        "--postprocess", "none", *flags, "--out", live])
            fresh = snapshot(live)
            archive(retained, fresh)
            frozen = snapshot(retained)
            assert fresh == frozen, label
            write(label + "-inventory.json", inventory(frozen))
            manifest = json.loads(frozen[("go2rust-manifest.json",)])
            [row] = [item for item in manifest["files"] if item["go"] == fixture]
            assert row["sha256"] == sha(raw) and row["role"] == ("test" if label == "stock" else "production")
            rust = PurePosixPath(row["rust"])
            assert rust.parts[:1] == ("src",) and ".." not in rust.parts and rust.suffix == ".rs"
            leaf = frozen[rust.parts]
            assert b"pub(crate) fn int_extremum(" in frozen[("src", "go_slices.rs")]
            assert sha(frozen[("LICENSE-Go",)]) == LICENSE_SHA
            profile = json.loads(frozen[("go2rust-slices-sort-profile.json",)])
            assert profile["go_version"] == "go1.26.3" and profile["go_source_sha256"]["src/slices/sort.go"] == SORT_SHA
            if label == "stock":
                selection = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
                assert sorted((r["kind"], r["name"]) for r in selection if r["selected"]) == sorted(
                    ("example", test) for test in EXAMPLES)
                assert leaf.count(INT_ADAPTER) == 2
                for test, want in EXAMPLES.items():
                    pattern = (rb"\bfn g_" + test.encode() + rb"\(\)\s*\{\s*crate::go_example::run\(\|\|\s*\{"
                               rb"(.*?)\},\s*&\[([0-9,\s]+)\]\);")
                    [match] = re.finditer(pattern, leaf, re.S)
                    assert match[1].count(INT_ADAPTER) == 1
                    switch = rb"\btrue\b" if test == "ExampleMax" else rb"\bfalse\b"
                    assert re.search(rb",\s*" + switch + rb"\s*\)", match[1])
                    assert bytes(int(n) for n in match[2].split(b",") if n.strip()) == want
            else:
                assert leaf.count(INT_ADAPTER) == 7
            stages[label] = (retained, frozen, Path(*rust.parts))
            shutil.rmtree(source)
            shutil.rmtree(live)

        tools, home, empty = (work / part for part in ("rust-tools", "home", "empty-path"))
        for path in (tools, home, empty):
            path.mkdir(mode=0o700)
        for tool in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            path = sysroot / tool if tool in ("cargo", "rustc", "rustdoc") else Path(shutil.which(tool))
            (tools / tool).symlink_to(path.resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        cargo_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                         LC_ALL="C", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        direct = dict(PATH=str(empty), HOME=str(home), LC_ALL="C")
        assert run("cargo-version", ["cargo", "--version"], work, cargo_env).stdout.split()[1] == b"1.93.1"

        proof = {}
        for label, (retained, frozen, mapped) in stages.items():
            for mode in ("debug", "release"):
                tag = label + "-" + mode
                clone, target = work / (tag + "-crate"), work / (tag + "-target")
                archive(clone, frozen)
                assert not target.exists()
                plan = {"archive_sha256": inventory(frozen)["sha256"]}

                def check(phase):
                    copied, original_archive = snapshot(clone), snapshot(retained)
                    plan[phase] = dict(private_sha256=inventory(copied)["sha256"],
                                       archived_sha256=inventory(original_archive)["sha256"])
                    write(tag + "-custody.json", plan)
                    assert copied == original_archive == frozen, (tag, phase)

                check("before_build")
                args = ["cargo", "test", "--lib", "--no-run"] if label == "stock" else ["cargo", "build"]
                args += ["--offline", "--locked", "--message-format=json"]
                if mode == "release":
                    args.append("--release")
                try:
                    build = run(tag + "-build", args, clone, cargo_env | {"CARGO_TARGET_DIR": str(target)})
                finally:
                    check("after_build")
                if label == "stock":
                    exe, deps = exact_test_dep_info(build, target, mode, clone, mapped, frozen)
                    (evidence / (tag + ".rustc-dep-info")).write_bytes(deps)
                    listing = run(tag + "-list", [exe, "--list", "--format", "terse"], work, direct)
                    tests = [line[:-6] for line in listing.stdout.decode().splitlines() if line.endswith(": test")]
                    assert not listing.stderr and b": benchmark" not in listing.stdout
                    assert sorted(name.rsplit("::", 1)[-1] for name in tests) == sorted("g_" + root for root in EXAMPLES)
                    for name in tests:
                        leaf = name.rsplit("::", 1)[-1]
                        row = run(tag + "-" + leaf, [exe, "--exact", name, "--test-threads", "1", "--nocapture"], work, direct)
                        assert b"1 passed; 0 failed" in row.stdout and not row.stderr
                else:
                    exe, deps = audit["freshly_compiled_rust_binary"](
                        build.stdout.splitlines(), target, mode, clone, clone / mapped)
                    (evidence / (tag + ".rustc-dep-info")).write_bytes(deps)
                    control = run(tag + "-direct", [exe], work, direct)
                    assert control.stdout == CONTROL_STDOUT and not control.stderr
                plan.update(dependency_sha256=sha(deps), mapped_rust=mapped.as_posix(), mapped_sha256=sha(frozen[mapped.parts]))
                check("after_run")
                proof[tag] = plan
        write("receipt.json", dict(original_roots=sorted(EXAMPLES), control_rows=len(CONTROL_STDOUT.splitlines()), runs=proof))
    print("PASS: both unchanged stock slices extrema examples and a distinct ordered int witness in Go and Go-free Rust")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    main(args.compiler.resolve(strict=True), args.evidence.resolve())
