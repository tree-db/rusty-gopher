#!/usr/bin/env python3
"""Check required original behavioral passes without changing either cohort."""
import json
from pathlib import Path
import sys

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
                       for p in profiles.values())):
            missing.append(name)
    return missing

def main():
    expect, cohort, report = sys.argv[1:]
    missing = unmet_requirements(json.loads(Path(expect).read_bytes()), cohort,
                                 json.loads(Path(report).read_bytes()))
    if missing:
        raise SystemExit("required original Go/Rust behavioral pass missing: " + ", ".join(missing))

if __name__ == "__main__":
    main()
