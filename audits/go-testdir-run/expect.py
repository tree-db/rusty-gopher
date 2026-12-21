#!/usr/bin/env python3
"""Check required original behavioral passes without changing either cohort."""
from collections import Counter
from hashlib import sha256
import json
from pathlib import Path
import sys

def check_manifest(manifest_bytes, report):
    """Bind a report to the independent, checked-in selection, not its own count."""
    if report.get("manifest_sha256") != sha256(manifest_bytes).hexdigest():
        raise ValueError("wrong official cohort manifest digest")
    cases = json.loads(manifest_bytes)["cases"]
    selected = {r["name"]: r for r in cases if r["role"] == "selected"}
    holdout = [r["name"] for r in cases if r["role"] == "holdout"]
    rows = report["results"]
    if (report["selected"] != len(selected) or len(rows) != len(selected)
            or {r["name"] for r in rows} != selected.keys()):
        raise ValueError("official selected IDs do not match the pinned cohort")
    if sorted(report["unexecuted_holdout"]) != sorted(holdout):
        raise ValueError("unexecuted holdout IDs do not match the pinned cohort")
    if report["counts"] != dict(Counter(r["status"] for r in rows)):
        raise ValueError("qualification counts do not match result rows")
    empty = sha256(b"").hexdigest()
    for row in rows:
        case = selected[row["name"]]
        if (row.get("role") != "selected" or row.get("official") != "pass"
                or row.get("source_sha256") != case["sha256"]
                or row.get("official_output_sha256") != (case["output_sha256"] or empty)):
            raise ValueError(f"wrong official source/expected-output receipt: {row['name']}")

def unmet_requirements(requirements, cohort, report):
    if requirements.get("schema") != "rusty-gopher-go-testdir-required-passes/v1":
        raise ValueError("bad required-passes schema")
    groups = requirements.get("cohorts")
    if not isinstance(groups, dict) or set(groups) != {"cohort", "supplement"}:
        raise ValueError("expected both pinned cohort entries")
    required = groups[cohort]
    if (not isinstance(required, list) or not all(isinstance(name, str) for name in required)
            or len(required) != len(set(required))):
        raise ValueError("bad required case list")
    rows = report["results"]
    by_name = {row["name"]: row for row in rows}
    if len(rows) != report["selected"] or len(by_name) != len(rows):
        raise ValueError("malformed qualification report")
    missing = []
    for name in required:
        row = by_name.get(name, {})
        profiles = row.get("profiles", {})
        if (row.get("role") != "selected" or row.get("status") != "pass"
                or set(profiles) != {"debug", "release"}
                or any(p.get("status") != "pass" or p.get("compiled_as_rust") != "proved"
                       or p.get("combined_output_equal") is not True or p.get("streams_also_equal") is not True
                       for p in profiles.values())):
            missing.append(name)
    return missing

def main():
    expect, cohort, report = sys.argv[1:]
    if cohort not in ("cohort", "supplement"):
        raise SystemExit("unknown official cohort")
    summary = json.loads(Path(report).read_bytes())
    check_manifest(Path(__file__).with_name(cohort + ".json").read_bytes(), summary)
    missing = unmet_requirements(json.loads(Path(expect).read_bytes()), cohort, summary)
    if missing:
        raise SystemExit("required original Go/Rust behavioral pass missing: " + ", ".join(missing))

if __name__ == "__main__":
    main()
