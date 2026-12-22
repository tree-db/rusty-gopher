#!/usr/bin/env python3
"""Retain bounded named evidence for the entire unchanged JSON lesson."""

import json
from pathlib import Path
import re
import runpy
import sys


def main(proof, driver, target, dynamic_only=False):
    here = Path(__file__).resolve().parent
    bounded = runpy.run_path(str(here / "retain-json-v2-record-decode.py"))
    replay = runpy.run_path(str(here / "verify-json-v2-whole-original.py"))
    shared = runpy.run_path(str(here / "verify-stock-slices-index.py"))
    read_named, sha = bounded["read_named"], bounded["sha"]
    max_file, max_total, max_count = (bounded[key] for key in ("MAX_FILE", "MAX_TOTAL", "MAX_COUNT"))
    files, indexed, problems, total = [], set(), [], 0

    def keep(path, contents):
        nonlocal total
        if path in indexed or len(files) >= max_count or len(contents) > max_file or total + len(contents) > max_total:
            raise ValueError("duplicate or out-of-bound named evidence")
        out = target / path
        out.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with out.open("xb") as stream:
            if stream.write(contents) != len(contents):
                raise ValueError("short named evidence write")
        total += len(contents)
        indexed.add(path)
        files.append({"path": path.as_posix(), "bytes": len(contents), "sha256": sha(contents)})

    def take(root, name, subdir=Path("."), *, required=False, pin=None):
        dest = subdir / name
        try:
            raw = read_named(root, name)
            if pin is not None and sha(raw) != pin:
                raise ValueError("input or notice pin differs")
            keep(dest, raw)
            return raw
        except FileNotFoundError:
            if required:
                problems.append("missing " + dest.as_posix())
        except (OSError, ValueError) as exc:
            problems.append(f"{dest.as_posix()}: {exc}")
        return None

    top = {key: take(driver, key, Path("driver"), required=True) for key in (
        "compiler.commit", "compiler.tree", "compiler.sha256",
        "verifier.stdout", "verifier.stderr", "verifier.status",
    )}
    verifier_status = top["verifier.status"]
    success = verifier_status == b"0\n"
    if verifier_status is not None and not re.fullmatch(rb"(?:0|[1-9][0-9]{0,2})\n", verifier_status):
        problems.append("invalid verifier exit status")
    for name in ("compiler.commit", "compiler.tree", "compiler.sha256"):
        width = 64 if name.endswith(".sha256") else 40
        raw = top[name]
        if raw is not None and not re.fullmatch(rb"[a-f0-9]{" + str(width).encode("ascii") + rb"}\n", raw):
            problems.append("invalid " + name)

    if dynamic_only:
        source = take(proof, "dynamic.go.source", required=success, pin=replay["DYNAMIC_SHA256"])
    else:
        source = take(proof, "json.go.source", required=success, pin=replay["ORIGINAL_SHA256"])
        take(proof, "gobyexample-upstream-README.md", required=success, pin=replay["NOTICE_SHA256"])
        take(proof, "ATTRIBUTION.txt", required=success)
    provenance = take(proof, "provenance.json", required=success)
    if provenance is not None:
        try:
            pin = json.loads(provenance)
            if dynamic_only:
                if (pin["scope"], pin["authored_source_path"], pin["authored_source_sha256"]) != (
                        replay["DYNAMIC_SCOPE"], "dynamic.go", replay["DYNAMIC_SHA256"]):
                    raise ValueError("authored dynamic-only identity differs")
            else:
                expected = (replay["PIN"], replay["ORIGINAL"], replay["ORIGINAL_BLOB"], replay["ORIGINAL_SHA256"],
                            replay["NOTICE_SHA256"])
                if tuple(pin[key] for key in ("original_commit", "original_path", "original_git_blob",
                                              "original_sha256", "notice_sha256")) != expected:
                    raise ValueError("unmodified upstream identity differs")
            for key, filename in (("compiler_commit", "compiler.commit"), ("compiler_tree", "compiler.tree"),
                                  ("compiler_sha256", "compiler.sha256")):
                if top[filename] is None or pin[key].encode("ascii") + b"\n" != top[filename]:
                    raise ValueError("invoked compiler identity differs from receipt")
        except (AttributeError, KeyError, TypeError, ValueError) as exc:
            problems.append(f"invalid proof provenance: {exc}")

    stages = ("go-build", "go", "translate", "debug-build", "debug", "release-build", "release")
    logs = {(tag, ext): take(proof, f"{tag}.{ext}", required=success)
            for tag in stages for ext in ("stdout", "stderr", "status")}
    for tag in ("debug", "release"):
        take(proof, f"{tag}.rustc-dep-info", required=success)
    accepted = take(proof, "acceptance.json", required=success)
    if success:
        try:
            if any(logs[tag, "status"] != b"0\n" for tag in stages):
                raise ValueError("successful record has failed or missing stages")
            normal = {}
            for mode in ("go", "debug", "release"):
                raw = logs[mode, "stdout"]
                if raw is None or logs[mode, "stderr"] != b"":
                    raise ValueError("missing direct output or nonempty actual runtime stderr")
                normal[mode] = sha(replay["normalized"](raw, mode, dynamic_only))
            if len(set(normal.values())) != 1 or accepted is None:
                raise ValueError("direct traces disagree beyond allowed map ordering")
            result = json.loads(accepted)
            if result != {
                "scope": replay["DYNAMIC_SCOPE"] if dynamic_only else "whole unchanged original",
                "exit_status": 0, "runtime_stderr_bytes": 0, "raw_stdout_compared": True,
                "legal_compact_map_permutation_lines": [] if dynamic_only else [6, 14],
                "normalized_stdout_sha256": normal,
            }:
                raise ValueError("acceptance summary differs from direct runtime streams")
        except (KeyError, TypeError, ValueError, SystemExit) as exc:
            problems.append(f"invalid exact replay receipts: {exc}")

    manifest = take(proof, "snapshot.json", required=success)
    entry = take(proof, "entry-chain.json", required=success)
    if source is not None and manifest is not None:
        try:
            snapshot = shared["read_project"](proof / "snapshot")
            replay["bounded_snapshot"](snapshot)
            if json.loads(manifest) != {"files": shared["snapshot_manifest"](snapshot)}:
                raise ValueError("inventory differs from the bounded frozen project")
            for parts, raw in sorted(snapshot.items()):
                keep(Path("snapshot", *parts), raw)
        except (KeyError, TypeError, OSError, ValueError, SystemExit) as exc:
            problems.append(f"invalid frozen project inventory: {exc}")
        else:
            # The inventory is the capture boundary. A variant that fails
            # entry acceptance has no chain receipt, but keeps its bytes.
            if entry is not None:
                try:
                    chain = replay["entry_chain"](snapshot, dynamic_only)
                    if json.loads(entry) != {"chain": [p.as_posix() for p in chain]}:
                        raise ValueError("entry receipt differs from the active chain")
                except (KeyError, TypeError, OSError, ValueError, SystemExit) as exc:
                    problems.append(f"invalid frozen entry chain: {exc}")

    (target / "RETENTION.json").write_text(json.dumps({
        "scope": replay["DYNAMIC_SCOPE"] if dynamic_only else
        "complete unchanged Go by Example JSON lesson; no projection or corpus-count claim",
        "files": files, "bytes": total, "problems": problems,
        "limits": {"count": max_count, "file_bytes": max_file, "total_bytes": max_total},
    }, sort_keys=True, indent=2) + "\n", encoding="ascii")
    return int(bool(problems))


if __name__ == "__main__":
    dynamic_only = len(sys.argv) == 5 and sys.argv[4] == "--authored-dynamic-only"
    if len(sys.argv) != 4 and not dynamic_only:
        raise SystemExit("usage: retain-json-v2-whole-original.py PROOF DRIVER FRESH_EVIDENCE [--authored-dynamic-only]")
    raise SystemExit(main(*(Path(p) for p in sys.argv[1:4]), dynamic_only=dynamic_only))
