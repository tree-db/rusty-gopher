"""Stage only reproducible source and transcript evidence from successful iterx CI."""
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys


PIN = "6f3686660aeea92f6340fbebc4c99578334fa568"
REQUIRED = {
    "Cargo.lock",
    "Cargo.toml",
    "go2rust-append-profile.json",
    "go2rust-manifest.json",
    "go2rust-push-sequence-profile.json",
    "go2rust-test-selection.json",
}
OPTIONAL = {"go2rust-stdlib-adapters.json", "go2rust-specializations.json"}
RUST_PATH = re.compile(r"src/(?:[A-Za-z0-9_.-]+/)*[A-Za-z0-9_.-]+\.rs")
TAPE = re.compile(r"(?:lazy|early|stopped|replay|detached|live|nilseq|nilcb|caps|raw):[0-9a-frtuls:\[\] -]+")
ABSOLUTE = re.compile(r"""(?:["'](?:/[\w.-]+/|[A-Za-z]:[\\/])|/(?:home|tmp|workspace|private|mnt|__w|opt|var|root)/)""")


def require(condition, reason):
    if not condition:
        raise SystemExit(f"iterx evidence: {reason}")


def checked_text(path):
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_size <= 256 * 1024, "expected a small regular text file")
    data = path.read_bytes()
    text = data.decode("utf-8")
    require(not re.search(r"[\x00-\x08\x0b-\x1f\x7f]", text), "control characters in evidence")
    require(not ABSOLUTE.search(text), "absolute path in evidence")
    for variable in ("RUNNER_TEMP", "GITHUB_WORKSPACE", "HOME"):
        root = os.environ.get(variable, "")
        if os.path.isabs(root):
            require(root not in text, "runner path in evidence")
    return data


def stage(results, compiler, output):
    runner = Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
    require(output.is_absolute() and output.parent.resolve(strict=True) == runner, "use a fresh direct RUNNER_TEMP child")
    require(not os.path.lexists(output), "staging path already exists")
    src = results / "native"
    require(src.is_dir() and not src.is_symlink(), "missing generated crate")
    require((src / "src").is_dir() and not (src / "src").is_symlink(), "missing generated Rust source")
    output_files = {}
    roots = {p.name for p in src.iterdir()}
    require(REQUIRED <= roots, "missing generated Cargo or proof manifest")
    for name in sorted(REQUIRED | (OPTIONAL & roots)):
        output_files[f"native/{name}"] = checked_text(src / name)
    rust_paths = set()
    for path in (src / "src").rglob("*"):
        rel = path.relative_to(src).as_posix()
        require(not path.is_symlink(), "symlink in generated Rust source")
        if path.is_dir():
            continue
        require(RUST_PATH.fullmatch(rel), "unexpected file in generated Rust source")
        rust_paths.add(rel)
        output_files[f"native/{rel}"] = checked_text(path)
    manifest = json.loads(output_files["native/go2rust-manifest.json"])
    require({row["go"] for row in manifest["files"]} == {"iterx/iterx.go", "iterx/example_iterx_test.go"}, "wrong source scope")
    require({row["rust"] for row in manifest["files"]} | {"src/lib.rs", "src/go_push_seq.rs"} <= rust_paths, "incomplete Rust crate")
    for name in ("abi-go.log", "abi-rust-debug.log", "abi-rust-release.log"):
        data = checked_text(results / name)
        lines = data.decode("ascii").splitlines()
        require(len(lines) == 19 and data.endswith(b"\n") and all(TAPE.fullmatch(line) for line in lines), "unexpected ABI transcript")
        output_files[f"observations/{name}"] = data
    require(len({data for name, data in output_files.items() if name.startswith("observations/")}) == 1, "Go and Rust ABI transcripts differ")
    require(sum(map(len, output_files.values())) <= 2 * 1024 * 1024, "evidence size exceeds the archive budget")
    workflow = {key: os.environ[key] for key in ("GITHUB_SHA", "GITHUB_RUN_ID", "GITHUB_RUN_ATTEMPT")}
    require(re.fullmatch("[0-9a-f]{40}", workflow["GITHUB_SHA"]), "invalid workflow commit")
    require(all(re.fullmatch("[0-9]+", workflow[key]) for key in ("GITHUB_RUN_ID", "GITHUB_RUN_ATTEMPT")), "invalid workflow run")
    with compiler.open("rb") as contents:
        compiler_sha = hashlib.file_digest(contents, "sha256").hexdigest()
    output_files["PROVENANCE.json"] = (json.dumps({
        "upstream_repository": "min0625/go-exp",
        "upstream_commit": PIN,
        "compiler_sha256": compiler_sha,
        "workflow": workflow,
        "original_examples": ["ExampleFilter", "ExampleMap"],
        "original_rust_profiles": ["debug", "release"],
        "external_abi_rows_per_profile": 19,
    }, sort_keys=True, indent=2) + "\n").encode()
    output.mkdir()
    for rel, data in sorted(output_files.items()):
        target = output / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
    (output / "SHA256SUMS").write_text("".join(
        f"{hashlib.sha256(data).hexdigest()}  {rel}\n"
        for rel, data in sorted(output_files.items())
    ), encoding="ascii")


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: stage_iterx_evidence.py RESULTS COMPILER NEW_OUTPUT")
    stage(*map(Path, sys.argv[1:]))
