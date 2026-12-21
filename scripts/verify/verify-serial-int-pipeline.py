"""Verify two unchanged serial pipelines and a previously supported fan-in.

Provide _content/blog/pipelines from golang/website at
eaf4e1aa02a736d035f64e9a0449cace03bc407f. This runner never fetches
dependencies, runs only finite successful examples, and preserves build tags.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

SOURCES = {
    "square.go": ("e558bae2e5118b9e984831857e30686eee96c7ec", {b"4\n9\n"}),
    "square2.go": ("a4108ee6532f650672252259fed86e8dfed9de42", {b"16\n81\n"}),
    "sqfan.go": ("be5138c1ceb965b4ced06c65d4774705ac1faaae", {b"4\n9\n", b"9\n4\n"}),
}


def run(argv, cwd, env, *, timeout=90, require_success=True):
    result = subprocess.run(
        list(map(str, argv)), cwd=cwd, env=env, stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout,
    )
    if require_success and result.returncode != 0:
        raise RuntimeError(f"{argv[0]} exited {result.returncode}: {result.stderr!r}")
    return result


def check_output(result, allowed):
    assert (
        result.returncode == 0 and result.stderr == b"" and result.stdout in allowed
    ), result
    return result.stdout.decode()


def original_bytes(path, pin):
    data = path.read_bytes()
    assert hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest() == pin, path
    return data


def rs_files(project):
    root = project / "src"
    return {str(f.relative_to(root)): f.read_bytes() for f in root.rglob("*.rs")}


def translate(compiler, src, name, output, env, *, prior=False):
    return run(
        [compiler, "translate", "--source", src, "--entry-file", name,
         "--tests", "omit", "--postprocess", "none", "--out", output],
        src, env, require_success=not prior,
    )


def verify(opt):
    if not __debug__:
        raise RuntimeError("Assertions must be enabled for this verifier")
    go, rb, compiler = opt.go.resolve(), opt.rust_bin.resolve(), opt.compiler.resolve()
    prior = opt.prior.resolve() if opt.prior else None
    digest = hashlib.sha256(compiler.read_bytes()).hexdigest()
    opt.tmp.mkdir(parents=True, exist_ok=True)
    go_env = dict(
        os.environ, PATH=f"{go.parent}:/usr/bin:/bin", GOENV="off", GOWORK="off",
        GOPROXY="off", GOSUMDB="off", GOFLAGS="-p=1", GOTOOLCHAIN="local",
        GOEXPERIMENT="", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
        CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off",
    )
    assert run([go, "version"], opt.tmp, go_env).stdout == b"go version go1.26.3 linux/amd64\n"
    result = []
    with tempfile.TemporaryDirectory(prefix="serial-pipeline-", dir=opt.tmp) as tmp:
        work = Path(tmp)
        linkers = work / "linkers"
        linkers.mkdir()
        for prog in ("cc", "gcc", "as", "ld", "ar", "ranlib"):
            if path := shutil.which(prog, path="/usr/bin:/bin"):
                (linkers / prog).symlink_to(path)
        rust_env = dict(
            os.environ, PATH=f"{rb}:{linkers}", CARGO_HOME=str(work / "cargo-home"),
            CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
            RUSTC=str(rb / "rustc"), RUSTFLAGS="-Awarnings",
        )
        assert shutil.which("go", path=rust_env["PATH"]) is None
        version = run([rb / "rustc", "--version"], work, rust_env).stdout
        assert version.startswith(b"rustc 1.93.1 ")
        for name, (blob, allowed) in SOURCES.items():
            base = work / Path(name).stem
            src = base / "source"
            src.mkdir(parents=True)
            data = original_bytes(opt.upstream / name, blob)
            (src / name).write_bytes(data)
            (src / "go.mod").write_text("module example.invalid/serial\n\ngo 1.26\n")
            run([go, "build", "-o", base / "native", name], src, go_env)
            go_trace = check_output(run([base / "native"], base, go_env, timeout=5), allowed)
            output = base / "rust"
            translate(compiler, src, name, output, go_env)
            emitted = rs_files(output)
            assert Path("ported", Path(name).stem + ".rs").as_posix() in emitted
            assert b"std::thread::scope" in b"\n".join(emitted.values())
            if prior:
                before = base / "previous"
                old = translate(prior, src, name, before, go_env, prior=True)
                if name == "sqfan.go":
                    assert old.returncode == 0 and rs_files(before) == emitted
                else:
                    assert old.returncode == 2 and not before.exists()
                    why = json.loads(old.stderr)
                    assert (
                        why["path"] == name and why["line"] == 8
                        and why["detail"] == "bounded channel proof: helpers may not return or accept variadic arguments"
                    ), why
            # Exclude Go from the Rust PATH and remove just this script's
            # temporary input before either Rust build.
            shutil.rmtree(src)
            profiles = {}
            for profile in ("debug", "release"):
                mode = ("--release",) if profile == "release" else ()
                built = run([rb / "cargo", "build", "--offline", "--message-format=json", *mode],
                            output, rust_env)
                executables = [exe for raw in built.stdout.splitlines()
                               if (exe := json.loads(raw).get("executable"))]
                assert len(executables) == 1, executables
                app = run(executables, base, rust_env, timeout=5)
                profiles[profile] = check_output(app, allowed)
            result.append({
                "source": name, "source_git_blob": blob,
                "source_sha256": hashlib.sha256(data).hexdigest(),
                "native_stdout": go_trace, "rust_stdout": profiles,
                "compiler_sha256": digest,
            })
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for arg in ("go", "rust-bin", "compiler", "upstream", "tmp"):
        parser.add_argument("--" + arg, type=Path, required=True)
    parser.add_argument("--prior", type=Path)
    print(json.dumps(verify(parser.parse_args()), indent=2))
