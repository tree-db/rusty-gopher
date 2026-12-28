"""Exact local pinned SDK source parity via the existing ordinary command runner.

The selected actual SDK input is verified and mirrored byte-for-byte in
private work; no rewritten original, new code path, or repository fixture
is needed. The ordinary runner authenticates actual generated source/link
custody and uses one new native command reference only.
"""

import hashlib
from pathlib import Path
import re
import subprocess


def run_pinned_sdk_ordinary_parity(ordinary_parity, cli, go_env, rust_env, cargo,
                                   work, check, *, fixture, sdk_relative,
                                   source_sha256, source_bytes, expected_stderr,
                                   markers, linked_runtime):
    check(re.fullmatch(r"[a-z0-9-]+", fixture) is not None,
          "invalid pinned SDK ordinary fixture")
    relative = Path(sdk_relative)
    check(not relative.is_absolute() and len(relative.parts) >= 2
          and relative.parts[0] == "test"
          and all(part not in {"", ".", ".."} for part in relative.parts)
          and relative.suffix == ".go",
          "invalid pinned ordinary SDK source path")
    check(re.fullmatch(r"[0-9a-f]{64}", source_sha256) is not None and source_bytes > 0,
          "invalid pinned ordinary SDK source identity")
    version = subprocess.run(["go", "version"], env=go_env, capture_output=True,
                             check=True, timeout=30).stdout.strip()
    check(version == b"go version go1.26.3 linux/amd64", "different pinned SDK Go")
    goroot = subprocess.run(["go", "env", "GOROOT"], env=go_env, capture_output=True,
                            check=True, timeout=30).stdout.decode().strip()
    sdk = Path(goroot).resolve(strict=True)
    check(sdk.is_dir() and sdk.is_absolute(), "different actual pinned SDK root")
    original = sdk / relative
    check(original.is_file() and not original.is_symlink()
          and original.resolve(strict=True) == original,
          "different pinned regular SDK input")
    pinned = original.read_bytes()
    check(len(pinned) == source_bytes and hashlib.sha256(pinned).hexdigest() == source_sha256,
          "different exact untouched SDK source bytes")
    work = work.resolve(strict=True)
    mirror = work / ("ordinary-sdk-source-" + fixture)
    selected = mirror / "tooling/ci/testdata" / fixture
    selected.mkdir(parents=True)
    module = ("module example.test/" + fixture + "\n\ngo 1.23\n").encode()
    (selected / "go.mod").write_bytes(module)
    (selected / "main.go").write_bytes(pinned)
    check((selected / "main.go").read_bytes() == pinned, "different private exact SDK mirror")
    ordinary_parity(mirror, cli, go_env, rust_env, cargo, work, check,
                    fixture=fixture, expected_stderr=expected_stderr,
                    markers=markers, linked_runtime=linked_runtime)
    check(original.resolve(strict=True) == original and original.read_bytes() == pinned
          and (selected / "main.go").read_bytes() == pinned
          and (selected / "go.mod").read_bytes() == module,
          "pinned original or private mirror changed")
    print(f"{fixture}: actual SDK {sdk_relative} {source_sha256} unchanged", flush=True)
