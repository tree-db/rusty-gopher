#!/usr/bin/env python3
"""Verify and optionally restore immutable historical Actions ZIP evidence."""
import argparse
import base64
import hashlib
import io
import json
from collections import Counter
from pathlib import Path
import zipfile

ROOT = Path(__file__).resolve().parent
PINS = {
    "tutorial-17605026533": (92816, "a0087ceccbf002257c5ec76bb607999d32e6182cbcd6e44ebf58c207414ba6d1", 280, 17605026533, 51194066497, 158120216967, "d8c5808f0e74289a974f4eecde2f58234c352f4f"),
    "fixed-27-17605900276": (15959, "784fe75a5b3c3724e44c27b613185478fd34b3844eb36791f1865306468c50d4", 19, 17605900276, 51194066497, 158120216064, "d8c5808f0e74289a974f4eecde2f58234c352f4f"),
    "selected-testdir-18019461394": (1334778, "c770e87d64f521ec1f4e2a6b877e2db865f57c35c5244034d763ac6286d83338", 3374, 18019461394, 52218341614, 161478132706, "9523a53c35360a4c16658a29f4bc2447b48239f5"),
}

WORKFLOW_METADATA = {
    "tutorial-17605026533": ("d8c5808f0e74289a974f4eecde2f58234c352f4f", "2027-01-05T23:10:35Z"),
    "fixed-27-17605900276": ("d8c5808f0e74289a974f4eecde2f58234c352f4f", "2027-01-05T23:14:17Z"),
    "selected-testdir-18019461394": ("27ce9a732c57f8c854b965f56169ef7d3617bb6c", "2027-01-11T03:43:06Z"),
}


def require(condition, label):
    if not condition:
        raise ValueError(label)


def read_json(archive, entry):
    return json.loads(archive.read(entry))


def verify_cohort(name, archive, revision):
    if name.startswith("tutorial-"):
        counts = read_json(archive, "counts.json")
        normal = read_json(archive, "default/summary.json")
        heap = read_json(archive, "heap/summary.json")
        require(counts["admission"] == {"admitted": 80, "refused": 5}, "tutorial census")
        require(normal["compiler_commit"] == revision == heap["compiler_commit"], "tutorial revision")
        require(normal["counts"] == {"verified": 43} and len(set(normal["selected"])) == 43, "tutorial default exact")
        require(heap["counts"] == {"verified": 2} and len(set(heap["selected"])) == 2 and set(heap["selected"]) <= set(normal["selected"]), "tutorial heap overlap")
        return "80/85 admitted; 43 exact default (2 heap overlaps)"
    if name.startswith("fixed-"):
        require(archive.read("compiler-commit").decode().strip() == revision, "fixed27 revision")
        counts = read_json(archive, "counts.json")
        require(counts["production_builds"] == 10 and counts["complete_original_suites"] == 5 and counts["paired_original_roots"] == 34, "fixed27 counts")
        return "10 production builds; 5 complete suites; 34 paired roots"
    summaries = ["cohort/summary.json", "supplement/summary.json", "value-semantics/primary/summary.json", "value-semantics/function-values/summary.json"]
    distinct = {}
    total = 0
    for entry in summaries:
        summary = read_json(archive, entry)
        require(summary["compiler_source_revision"] == revision, "testdir executed revision")
        for row in summary["results"]:
            if row["role"] != "selected":
                continue
            total += 1
            case, status = row["name"], row["status"]
            require(case not in distinct or distinct[case] == status, "duplicate case disagreement")
            distinct[case] = status
    require(total == 36 and Counter(distinct.values()) == {"pass": 21, "translator_refused": 14}, "testdir selected distinct census")
    return "36 selected attempts; 35 distinct; 21 pass, 14 refused"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--restore-dir", type=Path)
    args = parser.parse_args()
    if args.restore_dir is not None:
        args.restore_dir.mkdir(parents=True, exist_ok=True)
    for name, (size, sha, entries, artifact_id, run_id, job_id, revision) in PINS.items():
        doc = json.loads((ROOT / f"{name}.json").read_text())
        require(doc["schema"] == "rusty-gopher-immutable-actions-archive-v1" and doc["encoding"] == "base64-concatenated", name + " schema")
        require((doc["artifact_id"], doc["run_id"], doc["job_id"], doc["executed_compiler_revision"]) == (artifact_id, run_id, job_id, revision), name + " custody")
        require(doc["archive_format"] == "zip" and (doc["workflow_head"], doc["original_expiration_utc"]) == WORKFLOW_METADATA[name], name + " workflow metadata")
        raw = base64.b64decode("".join(doc["archive_base64_chunks"]), validate=True)
        require(len(raw) == size == doc["size_bytes"] and hashlib.sha256(raw).hexdigest() == sha == doc["sha256"], name + " bytes")
        with zipfile.ZipFile(io.BytesIO(raw)) as archive:
            require(archive.testzip() is None and len(archive.infolist()) == entries == doc["zip_entries"], name + " ZIP")
            result = verify_cohort(name, archive, revision)
        if args.restore_dir is not None:
            path = args.restore_dir / f"{artifact_id}.zip"
            with path.open("xb") as output:
                output.write(raw)
        print(f"{name}: {sha} ({size} bytes); {result}")


if __name__ == "__main__":
    main()
