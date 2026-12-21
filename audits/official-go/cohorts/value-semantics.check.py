#!/usr/bin/env python3
"""Gate two separate #393 value cohorts without changing #391's pass set."""
from hashlib import sha256
import json
from pathlib import Path
from runpy import run_path
import sys

HERE = Path(__file__).resolve().parent
check_manifest = run_path(str(HERE.parents[1] / "go-testdir-run" / "expect.py"))["check_manifest"]
GROUPS = {
    "primary": ("value-semantics.json", {"append.go", "range.go"}, ["mapclear.go"]),
    "function-values": ("value-semantics.function-values.json", {"closure4.go", "func6.go"}, []),
}


def check(group, report, digest, revision):
    filename, names, holdouts = GROUPS[group]
    # Consult independently versioned source and output pins, not the runner's copy.
    check_manifest((HERE / filename).read_bytes(), report)
    if (report["compiler_sha256"] != digest or report["compiler_source_revision"] != revision
            or report["unexecuted_holdout"] != holdouts
            or {r["name"] for r in report["results"]} != names):
        raise ValueError(f"{group}: unexpected compiler, original cohort or holdout")
    for row in report["results"]:
        if row["status"] == "translator_refused" and row["name"] != "func6.go":
            continue
        profiles = row.get("profiles", {})
        if (row["status"] != "pass" or row.get("source_mapping") != "pass"
                or set(profiles) != {"debug", "release"}
                or any(p.get("status") != "pass" or p.get("compiled_as_rust") != "proved"
                       or p.get("combined_output_equal") is not True
                       or p.get("streams_also_equal") is not True for p in profiles.values())):
            raise ValueError(f"{row['name']}: missing expected native Rust execution or output parity")


if __name__ == "__main__":
    out, cli, revision = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    digest = sha256(cli.read_bytes()).hexdigest()
    for group in GROUPS:
        check(group, json.loads((out / group / "summary.json").read_bytes()), digest, revision)
