#!/usr/bin/env python3
"""Positive authored []string reflect.DeepEqual witness, not the stock mapimp command."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

SOURCE = "package main\n\nimport (\n\t\"fmt\"\n\tr \"reflect\"\n)\n\nfunc main() {\n\tvar absentA, absentB []string\n\tempty := []string{}\n\tnils := r.DeepEqual(absentA, absentB)\n\tnilEmpty := r.DeepEqual(absentA, empty)\n\tempties := r.DeepEqual(empty, empty)\n\tfmt.Println(nils, nilEmpty, empties)\n\n\tbacking := []string{\"head\", \"a\\x00b\", \"\\xff\", \"tail\"}\n\tview := backing[1:3:4]\n\talias := backing[1:3]\n\tcopied := []string{\"a\\x00b\", \"\\xff\"}\n\tother := []string{\"a\\x00b\", \"\\xfe\"}\n\tshort := copied[:1]\n\tsameBacking := r.DeepEqual(view, alias)\n\tsameBytes := r.DeepEqual(view, copied)\n\tinexactBytes := r.DeepEqual(view, other)\n\tinexactLength := r.DeepEqual(view, short)\n\tfmt.Println(sameBacking, sameBytes, inexactBytes, inexactLength, len(view), cap(view))\n\n\talias[1] = \"雪\"\n\trevised := []string{\"a\\x00b\", \"雪\"}\n\tlive := r.DeepEqual(view, alias)\n\toldCopy := r.DeepEqual(view, copied)\n\tnewCopy := r.DeepEqual(view, revised)\n\tfmt.Println(live, oldCopy, newCopy)\n}\n".encode()
EXPECTED = "true false true\ntrue true false false 2 3\ntrue false true\n".encode()


def record(dest, name, cmd, where, env):
    with (dest / (name + ".stdout")).open("xb") as out, (dest / (name + ".stderr")).open("xb") as err:
        p = subprocess.run(cmd, cwd=where, env=env, stdout=out, stderr=err, timeout=90)
    (dest / (name + ".exit-status")).write_text(f"{p.returncode}\n")
    assert p.returncode == 0, (name, p.returncode)
    return ((dest / (name + ".stdout")).read_bytes(), (dest / (name + ".stderr")).read_bytes())


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("--binary", required=True, type=Path)
    arg.add_argument("--evidence", required=True, type=Path)
    args = arg.parse_args()
    cli = args.binary.resolve(strict=True)
    evidence = args.evidence.resolve()
    evidence.mkdir(mode=0o700)
    source_hash = hashlib.sha256(SOURCE).hexdigest()
    (evidence / "witness.go.example").write_bytes(SOURCE)
    (evidence / "expected.stdout").write_bytes(EXPECTED)
    (evidence / "source.sha256").write_text(source_hash + "\n")
    (evidence / "compiler.sha256").write_text(hashlib.sha256(cli.read_bytes()).hexdigest() + "\n")

    native_env = os.environ | dict(
        GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOEXPERIMENT="", GOFLAGS="",
        GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
        GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off",
    )
    for name in ("GO111MODULE", "GODEBUG", "GOCOMPILEDEBUG", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        native_env.pop(name, None)
    cwd = Path.cwd()
    assert record(evidence, "go-version", ["go", "version"], cwd, native_env)[0] == b"go version go1.26.3 linux/amd64\n"
    sysbin = Path(record(evidence, "rust-sysroot", ["rustc", "--print", "sysroot"], cwd,
                         native_env)[0].decode().strip()) / "bin"
    assert record(evidence, "rust-version", [sysbin / "rustc", "-V"], cwd,
                  native_env)[0].split()[1] == b"1.93.1"

    with tempfile.TemporaryDirectory(prefix="rg-concrete-string-deq-") as temp:
        work = Path(temp)
        source, out = work / "source", work / "generated"
        source.mkdir()
        (source / "go.mod").write_text("module example.invalid/concrete-string-deep-equal\n\ngo 1.26.3\n")
        (source / "main.go").write_bytes(SOURCE)
        got = record(evidence, "go", ["go", "run", "-p", "1", "."], source, native_env)
        assert got == (EXPECTED, b"")
        record(evidence, "translate", [cli, "translate", "--source", source, "--package", ".",
               "--tests", "omit", "--rust-layout", "legacy", "--postprocess", "none", "--out", out],
               work, native_env)
        manifest = json.loads((out / "go2rust-manifest.json").read_bytes())
        [row] = [row for row in manifest["files"] if row["go"] == "main.go"]
        assert row["sha256"] == source_hash and row["role"] == "production"
        rel = Path(row["rust"])
        assert not rel.is_absolute() and ".." not in rel.parts and rel.parts[0] == "src" and rel.suffix == ".rs"
        path = out / rel
        assert not out.is_symlink() and not path.is_symlink() and path.is_file()
        assert path.resolve(strict=True) == out.resolve(strict=True) / rel and path.stat().st_size < 1048576
        generated = path.read_bytes()
        assert generated.count(b"_g_deq_a.is_nil() == _g_deq_b.is_nil()") == 10
        (evidence / "mapped-rust.sha256").write_text(hashlib.sha256(generated).hexdigest() + "\n")
        shutil.rmtree(source)

        tools, home, empty_path = work / "bin", work / "home", work / "empty-path"
        for folder in (tools, home, empty_path):
            folder.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            binary = shutil.which(name)
            assert binary is not None
            (tools / name).symlink_to(Path(binary).resolve(strict=True))
        assert not shutil.which("go", path=str(tools)) and not source.exists()
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        assert record(evidence, "cargo-version", ["cargo", "--version"], work, rust_env)[0].split()[1] == b"1.93.1"
        for mode, flags in (("debug", []), ("release", ["--release"])):
            target = work / ("target-" + mode)
            logs, _ = record(evidence, mode + "-build", ["cargo", "build", "--offline", "--locked",
                             "--message-format=json", *flags], out,
                             rust_env | {"CARGO_TARGET_DIR": str(target)})
            items = [json.loads(line) for line in logs.splitlines()]
            [exe] = [Path(item["executable"]) for item in items if item["reason"] == "compiler-artifact"
                     and item.get("executable") and item["target"]["kind"] == ["bin"]]
            assert exe.resolve(strict=True).is_relative_to(target.resolve(strict=True) / mode)
            runtime_env = {"HOME": str(home), "PATH": str(empty_path)}
            assert record(evidence, mode + "-runtime", [exe], work, runtime_env) == got
    print("PASS: authored exact local []string DeepEqual differences and aliases; not original mapimp")


if __name__ == "__main__":
    main()
