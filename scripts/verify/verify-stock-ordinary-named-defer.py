#!/usr/bin/env python3
"""Supplemental unchanged Go testdir returned-defer factory and normal-frame control."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import stat
import tempfile
import time

if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
HELPERS = {
    "scripts/verify/verify-stock-named-result-defer.py": "0f7c8948906aa6984a12d39b36cd5926996937f67366b41ccf1786de76c258ac",
    "scripts/verify/verify-stock-typeparam-issue47723.py": "9c07dfd1e7064cbaec2c714e3ed59558854febe4bbfadae7f8a901ce875d5570",
    "scripts/verify/verify-stock-immediate-fresh-receiver.py": "9507669c772c0201b00a08506b61579b58c9701664a4c416ebbed833394a5889",
    "audits/go-testdir-run/run.py": "1a969959dd529b29317eff9b2f28262f62c0496e9dea9ef4420e471d83d4615e",
    "scripts/verify/private-replay-sessions.py": "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6",
    "scripts/verify/verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
    "scripts/verify/verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "scripts/verify/verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
}
ORIGINAL = "fixedbugs/issue32175.go"
ORIGINAL_SHA = "750b2006c1f2a30510ddfb12935c03ed66cd30420ed310aaf3c39bf61febcb6e"
OUTPUT_SHA = "084c799cd551dd1d8d5c5f9a5d593b2e931f5e36122ee5c793c1d08a19839cc0"
CONTROL = b"""package main

func f(flag bool) (x int) {
	defer func() { x++ }()
	if flag {
		defer func() { x = 7 }()
		return 11
	}
	x = 3
	{
		defer func() { x++ }()
	}
	return
}

func main() { println(f(true), f(false)) }
"""


def verify_file(path, digest):
    st = path.lstat()
    assert stat.S_ISREG(st.st_mode) and st.st_nlink == 1 and 0 <= st.st_size <= 1024 * 1024
    with path.open("rb") as f:
        result = hashlib.file_digest(f, "sha256").hexdigest()
    assert result == digest


def qualify(opt, custody, shared, sessions):
    out, binary = opt.evidence, opt.binary
    assert binary == binary.resolve(strict=True)
    st = binary.lstat()
    assert stat.S_ISREG(st.st_mode) and st.st_nlink == 1 and os.access(binary, os.X_OK)
    with binary.open("rb") as stream:
        assert hashlib.file_digest(stream, "sha256").hexdigest() == opt.compiler_sha
    meta = out / "meta"
    meta.mkdir()
    def command(label, argv, cwd, env, cap, timeout):
        status, stdout, stderr = sessions.command(label, argv, cwd, env, meta, limit=cap, timeout=timeout)
        assert status == 0, (label, status)
        return stdout, stderr

    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LC_ALL": "C",
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTOOLCHAIN": "local",
            "GOARCH": "amd64", "GOAMD64": "v1", "GOOS": "linux", "GODEBUG": "", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "1"}
    go = shutil.which("go", path=host["PATH"])
    rustc = shutil.which("rustc", path=host["PATH"])
    assert go and rustc
    assert command("go-version", [go, "version"], ROOT, host, 8192, 10) == (
        b"go version go1.26.3 linux/amd64\n", b"")
    raw, err = command("go-root", [go, "env", "GOROOT"], ROOT, host, 8192, 10)
    assert not err
    goroot = Path(raw.decode().strip()).resolve(strict=True)
    provider = host | {k: os.environ[k] for k in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if k in os.environ}
    provider.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
    assert provider["RUSTUP_TOOLCHAIN"] == "1.93.1"
    raw, err = command("rust-sysroot", [rustc, "--print", "sysroot"], ROOT, provider, 8192, 10)
    assert not err
    sysbin = (Path(raw.decode().strip()) / "bin").resolve(strict=True)
    for tool, expected in (("rustc", b"rustc 1.93.1 "), ("cargo", b"cargo 1.93.1 ")):
        value, err = command(tool + "-version", [sysbin / tool, "--version"], ROOT, host, 8192, 10)
        assert value.startswith(expected) and not err
    fingerprints = {}
    for name, expression in (("commit", "HEAD"), ("tree", "HEAD^{tree}")):
        raw, err = command(name, ["git", "-C", ROOT, "--no-replace-objects", "rev-parse", expression],
                           ROOT, host, 8192, 10)
        assert not err
        fingerprints[name] = raw.decode().strip()
    assert os.environ.get("GITHUB_SHA", fingerprints["commit"]) == fingerprints["commit"]

    pin, write_json, replay = shared["pin_input"], shared["write_json"], shared["replay"]
    pin(goroot / shared["HARNESS"], shared["HARNESS_SHA"])
    source = pin(goroot / "test" / ORIGINAL, ORIGINAL_SHA)
    expected = pin(goroot / "test" / Path(ORIGINAL).with_suffix(".out"), OUTPUT_SHA)
    assert expected == b"42\n"
    write_json(out / "provenance.json", fingerprints | {
        "compiler_sha256": opt.compiler_sha, "helpers_sha256": HELPERS,
        "go_source_revision": shared["REVISION"], "go": "go1.26.3/linux/amd64/v1",
        "go_source_sha256": ORIGINAL_SHA, "go_expected_stdout_or_stderr_combined_sha256": OUTPUT_SHA,
        "scope": "one untouched fixedbug run case and a separate function-frame control; no fixed cohort credit",
    })
    class OwnedCapture(shared["Capture"]):
        def run(self, argv, cwd, env, stem):
            assert not stem.suffix and stem.parent.is_dir()
            cap = min(256 * 1024, max(0, self.remaining - 2048) // 2)
            rc, stdout, stderr = sessions.command(stem.name, argv, cwd, env, stem.parent, limit=cap, timeout=90)
            spent = len(stdout) + len(stderr) + stem.with_suffix(".receipt.json").stat().st_size
            assert spent <= self.remaining
            self.remaining -= spent
            self.keep(stem.with_suffix(".exit-status"), (str(rc) + "\n").encode())
            assert rc == 0, (stem.name, rc)
            return stdout, stderr

    with tempfile.TemporaryDirectory(prefix="rg-stock-ordinary-named-defer-") as tmp:
        work = Path(tmp).resolve()
        log = OwnedCapture(work)
        for notice in ("LICENSE", "PATENTS"):
            log.keep(out / (notice + "-Go"), pin(goroot / notice, shared["helper"]["PINS"][notice]))
        log.keep(out / "issue32175.out.original", expected)
        stdout, stderr = log.run(
            [go, "test", "-p", "1", "-parallel", "1", "-count=1", "-json",
             "-run", r"^Test$/^fixedbugs$/^issue32175\.go$", shared["official"]["TESTDIR_PACKAGE"]],
            goroot / "src", host, out / "official")
        assert stderr == b""
        shared["official"]["assert_official_admission"](stdout, {ORIGINAL: ORIGINAL_SHA})

        tools, home = work / "rust-tools", work / "rust-home"
        tools.mkdir()
        home.mkdir()
        for tool in ("cargo", "rustc", "rustdoc"):
            (tools / tool).symlink_to((sysbin / tool).resolve(strict=True))
        for tool in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(tool, path=host["PATH"])
            assert path
            (tools / tool).symlink_to(Path(path).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                "CARGO_PROFILE_DEV_DEBUG": "0", "RUSTFLAGS": "-Awarnings"}
        direct = {"PATH": "", "HOME": str(home)}
        replay(work, out / "issue32175", "issue32175", "issue32175.go", source,
               (b"", expected), binary, go, host, rust, direct, capture_factory=OwnedCapture)
        replay(work, out / "authored", "authored", "ordinary_named_result_control.go", CONTROL,
               (b"", b"8 5\n"), binary, go, host, rust, direct, capture_factory=OwnedCapture)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--compiler-sha", required=True)
    p.add_argument("--evidence", type=Path, required=True)
    p.add_argument("--cleanup-marker", type=Path, required=True)
    opt = p.parse_args()
    assert opt.evidence == opt.evidence.absolute() and not opt.evidence.exists()
    assert opt.cleanup_marker == opt.cleanup_marker.absolute()
    assert opt.cleanup_marker.parent.resolve(strict=True) == opt.cleanup_marker.parent
    assert opt.cleanup_marker.parent != opt.evidence and opt.evidence not in opt.cleanup_marker.parents
    assert not opt.cleanup_marker.exists() and not opt.cleanup_marker.is_symlink()
    for path, digest in HELPERS.items():
        verify_file(ROOT / path, digest)
    shared = runpy.run_path(str(HERE / "verify-stock-named-result-defer.py"))
    custody = runpy.run_path(str(HERE / "private-replay-sessions.py"))
    opt.evidence.mkdir(mode=0o700)
    def owned_qualify(opt, sessions):
        sessions.deadline = min(sessions.deadline, time.monotonic() + 330)
        try:
            qualify(opt, custody, shared, sessions)
        except BaseException:
            custody["record"](opt.evidence, "status.json", {"all_proofs_passed": False})
            raise
        else:
            custody["record"](opt.evidence, "status.json", {"all_proofs_passed": True})
    custody["replay_with_custody"](opt, owned_qualify)


if __name__ == "__main__":
    main()
