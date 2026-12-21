"""Replay only complete, unchanged Go team pipelines; retain safe receipts."""

import argparse
import errno
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile


UPSTREAM = "eaf4e1aa02a736d035f64e9a0449cace03bc407f"
SOURCES = {
    "square.go": ("e558bae2e5118b9e984831857e30686eee96c7ec",
                  "4fbc9ee2847664aa3df2a21a8e26caee73056d363dc46e26359fd79faa5828f2",
                  {b"4\n9\n"}, 2),
    "square2.go": ("a4108ee6532f650672252259fed86e8dfed9de42",
                   "68d8b5e7eaf43b3105283a38f8f02d4afe2dc220b75056bf4ef64770dd029e66",
                   {b"16\n81\n"}, 3),
    "sqfan.go": ("be5138c1ceb965b4ced06c65d4774705ac1faaae",
                 "f7265dafcddc7484b66998c1257820fd69f270a0e34bd4dfcd1a754fd60dd41a",
                 {b"4\n9\n", b"9\n4\n"}, None),
}
PROJECT_FILES = ("Cargo.toml", "Cargo.lock", "go2rust-manifest.json")
DIR_FLAGS = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
FILE_FLAGS = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
SKIP_ENTRY = (errno.ENOENT, errno.ENOTDIR, errno.ELOOP)


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")


def split_logs(prefix, stdout, stderr, status):
    prefix.with_suffix(".stdout").write_bytes(stdout)
    prefix.with_suffix(".stderr").write_bytes(stderr)
    prefix.with_suffix(".status").write_text(str(status) + "\n", encoding="ascii")


def run(argv, cwd, env, prefix, *, timeout=90):
    try:
        result = subprocess.run(
            list(map(str, argv)), cwd=cwd, env=env, stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout,
        )
    except subprocess.TimeoutExpired as exc:
        split_logs(prefix, exc.stdout or b"", exc.stderr or b"", "timeout")
        raise
    except OSError:
        split_logs(prefix, b"", b"", "not-started")
        raise

    split_logs(prefix, result.stdout, result.stderr, result.returncode)
    if result.returncode != 0:
        raise RuntimeError(f"{prefix.name} exited {result.returncode}")
    return result


def check_output(result, allowed):
    assert result.returncode == 0 and not result.stderr and result.stdout in allowed, result
    return result.stdout.decode("ascii")


class ProjectEvidence:
    """Read only regular allowlisted crate files through non-following opens."""

    def __init__(self, destination):
        self.destination = destination
        self.files = []
        self.bytes = 0

    def add_file(self, parent, name, rel):
        try:
            old = os.stat(name, dir_fd=parent, follow_symlinks=False)
            if not stat.S_ISREG(old.st_mode) or old.st_nlink != 1:
                return
            fd = os.open(name, FILE_FLAGS, dir_fd=parent)
        except OSError as exc:
            if exc.errno in SKIP_ENTRY:
                return
            raise
        with os.fdopen(fd, "rb") as source:
            current = os.fstat(source.fileno())
            if not stat.S_ISREG(current.st_mode) or current.st_nlink != 1:
                return
            remaining = 32 * 1024 * 1024 - self.bytes
            cap = min(remaining, 4 * 1024 * 1024)
            if current.st_size > cap or len(self.files) >= 256:
                raise RuntimeError("generated evidence exceeds its file or byte budget")
            data = source.read(cap + 1)
            if len(data) > cap:
                raise RuntimeError("generated evidence exceeded its byte budget")

        destination = self.destination / rel
        destination.parent.mkdir(parents=True, exist_ok=True)
        with destination.open("xb") as target:
            target.write(data)
        self.files.append(rel.as_posix())
        self.bytes += len(data)

    def add_rust(self, parent, name, rel, depth=0):
        if depth >= 16:
            raise RuntimeError("generated Rust evidence directory budget exceeded")
        try:
            child = os.open(name, DIR_FLAGS, dir_fd=parent)
        except OSError as exc:
            if exc.errno in SKIP_ENTRY:
                return
            raise
        try:
            for entry in sorted(os.listdir(child)):
                if entry.startswith(".") or entry == "target":
                    continue
                info = os.stat(entry, dir_fd=child, follow_symlinks=False)
                if stat.S_ISDIR(info.st_mode):
                    self.add_rust(child, entry, rel / entry, depth + 1)
                elif stat.S_ISREG(info.st_mode) and entry.endswith(".rs"):
                    self.add_file(child, entry, rel / entry)
        finally:
            os.close(child)

    def snapshot(self, base, project_name="rust"):
        # The verifier created base in its disposable working directory.
        # Open both that final component and the generated project without
        # following links, then resolve each child relative to its fd.
        outer = os.open(base, DIR_FLAGS)
        try:
            try:
                project = os.open(project_name, DIR_FLAGS, dir_fd=outer)
            except OSError as exc:
                if exc.errno in SKIP_ENTRY:
                    return
                raise
            try:
                for name in PROJECT_FILES:
                    self.add_file(project, name, Path(name))
                self.add_rust(project, "src", Path("src"))
            finally:
                os.close(project)
        finally:
            os.close(outer)


def save_project(base, evidence):
    archive = ProjectEvidence(evidence / "generated")
    try:
        archive.snapshot(base)
    finally:
        write_json(evidence / "generated-files.json", archive.files)
    return evidence / "generated"


def verify_case(opt, name, pin, root, evidence, go, rb, compiler, go_env, rust_env):
    blob, sha, allowed, serial_stages = pin
    base = root / Path(name).stem
    src = base / "source"
    src.mkdir(parents=True)

    data = (opt.upstream / name).read_bytes()
    observed_blob = hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()
    observed_sha = hashlib.sha256(data).hexdigest()
    write_json(evidence / "source-provenance.json", {
        "source": name, "actual_blob": observed_blob, "expected_blob": blob,
        "actual_sha256": observed_sha, "expected_sha256": sha,
    })
    assert (observed_blob, observed_sha) == (blob, sha), name
    (src / name).write_bytes(data)
    (src / "go.mod").write_text("module example.invalid/serial\n\ngo 1.26\n", encoding="utf-8")

    native = base / "native"
    run([go, "build", "-o", native, name], src, go_env, evidence / "go-build")
    go_trace = check_output(run([native], base, go_env, evidence / "go-run", timeout=5), allowed)
    native.unlink()
    output = base / "rust"
    try:
        run([compiler, "translate", "--source", src, "--entry-file", name,
             "--tests", "omit", "--postprocess", "none", "--out", output],
            src, go_env, evidence / "translate")
    except Exception as proof_error:
        try:
            save_project(base, evidence)
        except Exception as copy_error:
            proof_error.add_note(f"could not retain all safe project files: {copy_error}")
        raise

    # Preserve the candidate crate before checking its manifest, topology
    # markers or output, so a failure there retains the faulty result.
    generated = save_project(base, evidence)
    app_rel = f"src/ported/{Path(name).stem}.rs"
    manifest = json.loads((generated / "go2rust-manifest.json").read_bytes())
    assert manifest["schema"] == "go2rust-manifest/v1", manifest
    row, = manifest["files"]
    assert (row["go"], row["rust"], row["sha256"], row["role"]) == (name, app_rel, sha, "production"), row
    app_source = (generated / app_rel).read_bytes()
    assert b"std::thread::scope" in app_source, name
    if serial_stages is not None:
        assert app_source.count(b"let receiver_") == serial_stages, name
        assert b"::std::mem::drop(tx);" in app_source, name
    for filename in ("Cargo.toml", "Cargo.lock"):
        assert (generated / filename).is_file(), filename

    # Neither this Go source nor its executable is present at Rust build or
    # runtime. Cache, binaries, and the checkout were never archive inputs.
    shutil.rmtree(src)
    crate = base / "go-free-crate"
    ProjectEvidence(crate).snapshot(evidence, generated.name)
    runtime = base / "runtime"
    runtime.mkdir()
    profiles = {}
    for profile in ("debug", "release"):
        mode = ("--release",) if profile == "release" else ()
        built = run([rb / "cargo", "build", "--offline", "--locked", "--message-format=json", *mode],
                    crate, rust_env, evidence / f"rust-{profile}-build")
        executables = [exe for raw in built.stdout.splitlines()
                       if (exe := json.loads(raw).get("executable"))]
        assert len(executables) == 1, executables
        app = run(executables, runtime, rust_env, evidence / f"rust-{profile}-run", timeout=5)
        profiles[profile] = check_output(app, allowed)
    return {"native_stdout": go_trace, "rust_stdout": profiles, "serial_stages": serial_stages}


def verify(opt):
    if not __debug__:
        raise RuntimeError("Assertions must be enabled for this verifier")
    go, rb, compiler = opt.go.resolve(), opt.rust_bin.resolve(), opt.compiler.resolve()
    digest = hashlib.sha256(compiler.read_bytes()).hexdigest()
    opt.tmp.mkdir(parents=True, exist_ok=True)
    opt.evidence.mkdir(parents=True, exist_ok=True)
    work_path, proof_path = opt.tmp.resolve(), opt.evidence.resolve()
    if work_path.is_relative_to(proof_path) or proof_path.is_relative_to(work_path):
        raise RuntimeError("working and evidence directories must be separate")
    pins = [
        {"source": name, "source_git_blob": blob, "source_sha256": sha}
        for name, (blob, sha, _, _) in SOURCES.items()
    ]
    write_json(proof_path / "source-pins.json", {"upstream": UPSTREAM, "sources": pins})

    process_env = {key: value for key, value in os.environ.items() if key != "SERIAL_EVIDENCE"}
    go_env = dict(
        process_env, PATH=f"{go.parent}:/usr/bin:/bin", GOENV="off", GOWORK="off",
        GOPROXY="off", GOSUMDB="off", GOFLAGS="-p=1", GOTOOLCHAIN="local",
        GOEXPERIMENT="", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
        CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off",
    )
    report = []
    failed = False
    with tempfile.TemporaryDirectory(prefix="serial-pipeline-", dir=work_path) as tmp:
        work = Path(tmp)
        linkers = work / "linkers"
        linkers.mkdir()
        for prog in ("cc", "gcc", "as", "ld", "ar", "ranlib"):
            if path := shutil.which(prog, path="/usr/bin:/bin"):
                (linkers / prog).symlink_to(path)
        rust_env = dict(
            process_env, PATH=f"{rb}:{linkers}", CARGO_HOME=str(work / "cargo-home"),
            CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
            RUSTC=str(rb / "rustc"), RUSTFLAGS="-Awarnings",
        )
        assert shutil.which("go", path=rust_env["PATH"]) is None
        assert run([go, "version"], work, go_env, proof_path / "go-version").stdout == \
            b"go version go1.26.3 linux/amd64\n"
        assert run([rb / "rustc", "--version"], work, rust_env, proof_path / "rust-version").stdout.startswith(b"rustc 1.93.1 ")
        for pin in pins:
            name = pin["source"]
            evidence = proof_path / Path(name).stem
            evidence.mkdir()
            result = {**pin, "compiler_sha256": digest,
                      "scope": "existing fan-in regression" if name == "sqfan.go" else "serial original"}
            try:
                result.update(verify_case(opt, name, SOURCES[name], work, evidence,
                                          go, rb, compiler, go_env, rust_env))
                result["outcome"] = "pass"
            except Exception as exc:
                failed = True
                result["outcome"] = "failure"
                result["error"] = f"{type(exc).__name__}: {exc}"
                result["notes"] = getattr(exc, "__notes__", [])
                print(f"{name}: {result['error']}", file=sys.stderr)
            write_json(evidence / "result.json", result)
            report.append(result)
    write_json(proof_path / "receipt.json", report)
    print(json.dumps(report, indent=2))
    return 1 if failed else 0


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for arg in ("go", "rust-bin", "compiler", "upstream", "tmp", "evidence"):
        parser.add_argument("--" + arg, type=Path, required=True)
    raise SystemExit(verify(parser.parse_args()))
