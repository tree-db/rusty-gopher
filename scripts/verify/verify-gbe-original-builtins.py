#!/usr/bin/env python3
"""Verify unchanged Constants and Range over Built-in Types without claiming map order."""
import argparse
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
CASES = {
    "constants": ("99370e564cecfa790211ff6c9d2bb1bbf461995d",
                  "d3b6ade3b908390119d598380867844f91805992b2b8285ba52043ac8cecf050"),
    "range-over-built-in-types": ("6a55eb1488e53e8151c193f1cc57e02766ac91ff",
                                 "cf72a169a87925cedd2637e7025edcd691740271ef3b3510758a08360b604a41"),
}
def digest(data):
    return hashlib.sha256(data).hexdigest()

def canonical(name, data):
    if name == "constants":
        assert data == b"constant\n6e+11\n600000000000\n-0.28470407323754404\n", data
        return data
    a = data.splitlines(keepends=True)
    assert len(a) == 8 and a[:2] == [b"sum: 9\n", b"index: 1\n"], a
    assert set(a[2:4]) == {b"a -> apple\n", b"b -> banana\n"}, a
    assert set(a[4:6]) == {b"key: a\n", b"key: b\n"}, a
    assert a[6:] == [b"0 103\n", b"1 111\n"], a
    return b"".join(a[:2] + sorted(a[2:4]) + sorted(a[4:6]) + a[6:])

def run(args, env=None, cwd=None, evidence=None):
    def archive(stdout, stderr):
        if evidence is not None:
            Path(str(evidence) + ".stdout").write_bytes(stdout or b"")
            Path(str(evidence) + ".stderr").write_bytes(stderr or b"")
    try:
        p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=90)
    except subprocess.TimeoutExpired as err:
        archive(err.stdout, err.stderr)
        raise
    archive(p.stdout, p.stderr)
    assert p.returncode == 0, (args, p.returncode, p.stdout, p.stderr)
    return p

def readable_project_files(crate):
    """Read the bounded generated project subset without following file links."""
    dir_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    file_flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    max_file, max_bytes = 4 * 1024 * 1024, 16 * 1024 * 1024
    kept = visited = 0
    files = {}

    @contextmanager
    def directory(path, parent=None):
        fd = os.open(path, dir_flags, dir_fd=parent)
        try:
            yield fd
        finally:
            os.close(fd)

    def entries(fd):
        nonlocal visited
        names = []
        with os.scandir(fd) as listing:
            for entry in listing:
                visited += 1
                if visited > 256:
                    raise ValueError("readable project snapshot exceeds 256 entries")
                names.append(entry.name)
        return sorted(names)

    def single_regular(info):
        return stat.S_ISREG(info.st_mode) and info.st_nlink == 1

    def identity(info):
        return info.st_dev, info.st_ino, info.st_size, info.st_mtime_ns, info.st_ctime_ns

    def read_regular(parent, name):
        nonlocal kept
        before = os.stat(name, dir_fd=parent, follow_symlinks=False)
        if not single_regular(before) or not 0 <= before.st_size <= min(max_file, max_bytes - kept):
            raise ValueError(f"readable project input is not a bounded single-link regular file: {name!r}")
        with os.fdopen(os.open(name, file_flags, dir_fd=parent), "rb") as source:
            opened = os.fstat(source.fileno())
            if not single_regular(opened) or identity(opened) != identity(before):
                raise ValueError(f"readable project input changed before read: {name!r}")
            data = source.read(opened.st_size + 1)
            after = os.fstat(source.fileno())
            if not single_regular(after) or identity(after) != identity(opened) or len(data) != opened.st_size:
                raise ValueError(f"readable project input changed during read: {name!r}")
        kept += len(data)
        return data

    def rs_sources(parent, prefix):
        if len(prefix) > 12:
            raise ValueError("readable project source paths exceed 12 directory levels")
        for name in entries(parent):
            meta = os.stat(name, dir_fd=parent, follow_symlinks=False)
            if stat.S_ISDIR(meta.st_mode):
                with directory(name, parent) as child:
                    rs_sources(child, (*prefix, name))
            elif not single_regular(meta):
                raise ValueError(f"non-regular readable project source entry: {name!r}")
            elif name.endswith(".rs"):
                files[(*prefix, name)] = read_regular(parent, name)

    # The parent is verifier-owned scratch. Each child open is anchored to
    # its directory descriptor, including the project and source directories.
    with directory(crate.parent) as base, directory(crate.name, base) as root:
        for name in entries(root):
            if name in {"Cargo.toml", "Cargo.lock", "rustfmt.toml", "LICENSE-Go", "PATENTS-Go"} or (
                name.startswith("go2rust-") and name.endswith(".json")
            ):
                files[(name,)] = read_regular(root, name)
        with directory("src", root) as rust_sources:
            rs_sources(rust_sources, ("src",))
    return files


def archive_readable_project(destination, files):
    destination.mkdir(mode=0o700)
    for parts, data in files.items():
        target = destination.joinpath(*parts)
        target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with target.open("xb") as copied:
            copied.write(data)


def run_case(name, pin, compiler, work, tools, env, clean, postprocess, repeat, readable_evidence=None):
    rel = f"examples/{name}/{name}.go"
    original = pin / rel
    blob, expected_hash = CASES[name]
    assert run(["git", "-C", pin, "rev-parse", f"{PIN}:{rel}"]).stdout.decode().strip() == blob
    assert digest(original.read_bytes()) == expected_hash
    scratch = work / name
    src = scratch / "source"
    src.mkdir(parents=True)
    (src / "go.mod").write_text("module example.invalid/gbebuiltins\ngo 1.26\n")
    (src / (name + ".go")).write_bytes(original.read_bytes())
    if readable_evidence is not None:
        shutil.copyfile(original, readable_evidence / "constants.go.source")
    native = scratch / "native"
    out = scratch / "rust"
    def proof(tag):
        return readable_evidence / tag if readable_evidence is not None else None
    run([tools["go"], "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."], env, src, proof("go-build"))
    layout = ["--rust-layout", "readable"] if readable_evidence is not None else []
    argv = [compiler, "translate", "--source", src, "--package", ".", "--postprocess", postprocess, *layout]
    run([*argv, "--out", out], env, evidence=proof("translate"))
    if readable_evidence is not None:
        first_project = readable_project_files(out)
        archive_readable_project(readable_evidence / "generated", first_project)
        repeat_dir = scratch / "readable-repeat"
        run([*argv, "--out", repeat_dir], env, evidence=proof("translate-repeat"))
        assert first_project == readable_project_files(repeat_dir), "nondeterministic readable project files"
    manifest = json.loads(first_project[("go2rust-manifest.json",)] if readable_evidence is not None
                          else (out / "go2rust-manifest.json").read_text())
    rows = [r for r in manifest["files"] if r["go"] == name + ".go"]
    assert len(rows) == 1 and rows[0]["sha256"] == expected_hash and rows[0]["role"] == "production"
    assert (out / rows[0]["rust"]).is_file()
    if readable_evidence is not None:
        sidecar = json.loads(first_project[("go2rust-rust-layout.json",)])
        assert sidecar["layout"] == "readable"
        assert any(x["go"] == name + ".go" and x["rust"] == rows[0]["rust"] for x in sidecar["files"])
        names = {(x["go_name"], x["rust_name"]) for x in sidecar["symbols"]}
        # All three constants are folded, including the unexported string.
        # The readable sidecar maps actual emitted Go bindings, not literals.
        assert names == {("main", "main")}, names
        leaf = first_project[Path(rows[0]["rust"]).parts]
        assert b'b"constant"' in leaf and b"f64::from_bits(0xbfd238976ee5f7a7u64)" in leaf, leaf
        float_profile = json.loads(first_project[("go2rust-float-profile.json",)])
        assert not float_profile.get("host_trig_not_go_bit_identical"), float_profile
        assert not any(out.rglob("*.go"))
    assert (src / (name + ".go")).read_bytes() == original.read_bytes()
    shutil.rmtree(src)
    def sample(binary, profile):
        outputs = []
        for i in range(repeat):
            p = run([binary], clean, scratch, proof(f"{profile}-{i}"))
            assert p.stderr == b"", p.stderr
            outputs.append(p.stdout)
        return {"raw": [x.decode("ascii") for x in outputs],
                "semantic_sha256": [digest(canonical(name, x)) for x in outputs]}
    results = {"go": sample(native, "go")}
    native.unlink()
    for profile in ["debug", "release"]:
        release = ["--release"] if profile == "release" else []
        run([tools["cargo"], "build", "--offline", "--locked", *release], clean, out, proof(profile + "-build"))
        results["rust_" + profile] = sample(out / "target" / profile / "go2rust-output", "rust-" + profile)
    comparisons = {d for val in results.values() for d in val["semantic_sha256"]}
    assert len(comparisons) == 1, comparisons
    assert digest(original.read_bytes()) == expected_hash
    return {"upstream_blob": blob, "source_sha256": expected_hash, "matched_runs_per_profile": repeat,
            "profiles": results, "generated_path": rows[0]["rust"],
            "comparison": "exact" if name == "constants" else "exact fixed lines; independent two-line map permutations"}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("receipt", type=Path)
    p.add_argument("--postprocess", choices=["none", "check"], default="check")
    p.add_argument("--repeat", type=int, default=12)
    p.add_argument("--case", action="append", choices=list(CASES))
    p.add_argument("--readable-evidence", type=Path, help="opt-in Constants-only readable Rust proof")
    a = p.parse_args()
    assert a.repeat > 0
    if a.readable_evidence is not None and a.case != ["constants"]:
        p.error("--readable-evidence requires exactly --case constants")
    tools = {k: Path(shutil.which(k)).resolve() for k in ("go", "cc", "ld", "as")}
    # rustup proxies can be symlinks or hard links and cannot run under
    # the fresh HOME used below. Ask the active compiler for its real bin.
    rust_bin = Path(run(["rustc", "--print", "sysroot"]).stdout.decode().strip()) / "bin"
    for tool in ("cargo", "rustc"):
        tools[tool] = (rust_bin / tool).resolve(strict=True)
        assert tools[tool].is_file() and os.access(tools[tool], os.X_OK), tools[tool]
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOCOMPILEDEBUG="", GOFLAGS="",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOEXPERIMENT="", GOMAXPROCS="1")
    assert "go1.26.3 linux/amd64" in run([tools["go"], "version"], env).stdout.decode()
    assert run([tools["rustc"], "--version"], env).stdout.split()[1] == b"1.93.1"
    assert run([tools["cargo"], "--version"], env).stdout.split()[1] == b"1.93.1"
    assert run(["git", "-C", a.checkout, "rev-parse", "HEAD"]).stdout.decode().strip() == PIN
    if a.readable_evidence is not None:
        a.readable_evidence = a.readable_evidence.resolve()
        a.readable_evidence.mkdir()
        notice = a.checkout / "README.md"
        assert run(["git", "hash-object", notice]).stdout.decode().strip() == "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
        shutil.copyfile(notice, a.readable_evidence / "upstream-README.md")
    with tempfile.TemporaryDirectory(prefix="rg-gbe-builtins-") as stage:
        work = Path(stage)
        for d in ("tools","home","tmp","cargo"): (work / d).mkdir()
        for tool in ("cargo","rustc","cc","ld","as"): (work / "tools" / tool).symlink_to(tools[tool])
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        cases = {name: run_case(name,a.checkout.resolve(),a.compiler.resolve(),work,tools,env,clean,
                                a.postprocess,a.repeat,a.readable_evidence) for name in (a.case or CASES)}
        receipt = {"schema":"rg-gbe-builtins-v1","upstream_commit":PIN,
                   "compiler_sha256":digest(a.compiler.read_bytes()),
                   "postprocess":a.postprocess,"cases":cases}
        if a.readable_evidence is not None:
            receipt.update(layout="readable", default_layout_credit=False)
        a.receipt.write_text(json.dumps(receipt, indent=2) + "\n")
        print("PASS:", ", ".join(cases))

if __name__ == "__main__":
    main()
