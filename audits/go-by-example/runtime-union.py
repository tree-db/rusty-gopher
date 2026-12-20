#!/usr/bin/env python3
"""Summarize exact current tutorial receipts without counting input variants twice."""
import argparse
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent


def require(ok, msg):
    if not ok:
        raise ValueError(msg)


def records(path):
    return [json.loads(line) for line in path.read_text().splitlines()]


def validate_stdin_archive(root, manifest, workloads):
    expected = {}
    for lesson, case, raw, record in workloads:
        expected.setdefault(lesson, {})[case] = record
        # Build paths from known cases, never from archive metadata.
        path = root/record["stdin_file"]
        require(path.resolve() == path.absolute() and path.is_file()
                and path.stat().st_size == len(raw) and path.read_bytes() == raw,
                f"{lesson}/{case}: missing or changed archived stdin")
    require(manifest == expected, "archived stdin workload manifest does not match the fixed cases")


def report_counts(root, causal_counts=None):
    root = root.resolve(strict=True)
    proof = runpy.run_path(str(HERE/"replay-inputs.py"))
    read_stream = runpy.run_path(str(HERE/"receipt-stream.py"))["read_verified_stream"]
    pin, profiles, input_cases = [proof[k] for k in ("PIN","PROFILES","CASES")]
    source_index = json.loads((HERE/"source-index.json").read_text())
    originals = {Path(row["path"]).parent.name: row["sha"] for row in source_index}
    require(len(originals) == 85, "the frozen tutorial denominator changed")
    compiler = (root/"compiler-sha256").read_text().strip()
    require(len(compiler) == 64 and all(c in "abcdef0123456789" for c in compiler), "missing compiler identity")
    (default, input_exact) = (root/"default", root/"input-exact")
    pure = json.loads((default/"summary.json").read_text())
    selected = {line.split()[1] for line in (HERE/"batch-safe-run.txt").read_text().splitlines()
                if line.startswith("default ")}
    require(pure["upstream_commit"] == pin and pure["compiler_sha256"] == compiler
            and pure["compiler_unchanged"] and pure["profile"] == "default"
            and len(pure["selected"]) == len(selected) and set(pure["selected"]) == selected,
            "pure default report is not the current complete pinned batch")
    exact = records(default/"results.jsonl")
    require(len(exact) == len(selected) and {r["id"] for r in exact} == selected,
            "invalid default tutorial receipt inventory")
    for r in exact:
        case = r["id"]
        n = r["native"]
        outcomes = n["outcomes"]
        require(r["profile"] == "default" and r["status"] == n["status"] == "verified"
                and n["git_blob"] == originals[case] and set(outcomes) == set(profiles)
                and outcomes["go"]["exit"] == 0 and all(o == outcomes["go"] for o in outcomes.values()),
                f"{case}: missing matched default Go and Rust profiles")
        for profile, receipt in outcomes.items():
            for suffix in ("stdout", "stderr"):
                read_stream(default/"transcripts"/case/profile, suffix, receipt)

    inputs = json.loads((input_exact/"summary.json").read_text())
    require(inputs["schema"] == proof["SCHEMA"] and inputs["upstream_commit"] == pin
            and inputs["compiler_sha256"] == compiler and inputs["profile"] == "default"
            and inputs["runtime_profiles"] == list(profiles) and set(inputs["lessons"]) == set(input_cases),
            "input-aware report is not the current complete pinned batch")
    workloads = inputs.get("stdin_workloads")
    validate_stdin_archive(input_exact, workloads, proof["stdin_workloads"]())
    expected = {(lesson,case,profile):(stdin,outputs) for lesson,cases in input_cases.items()
                for (case,stdin,outputs) in cases for profile in profiles}
    seen = set()
    for r in records(input_exact/"results.jsonl"):
        lesson,case,profile = key = (r["lesson"],r["case"],r["profile"])
        require(key in expected and key not in seen and r["status"] == "verified" and r["compiler_sha256"] == compiler,
                f"invalid or duplicate input-aware receipt {key}")
        seen.add(key)
        stdin, (exit_status, stdout, stderr) = expected[key]
        source = inputs["lessons"][lesson]["inputs"][proof["SOURCE"][lesson]]
        compare = dict(exit=exit_status,**workloads[lesson][case],stdout_sha256=proof["sha"](stdout),
                       stderr_sha256=proof["sha"](stderr),stdout_observed_before_stdin_eof=stdin is None,
                       source_sha256=source["sha256"])
        require(source["git_blob"] == originals[lesson] and all(r[k] == v for k,v in compare.items()),
                f"{key}: wrong source, bytes, status or streaming edge")
        for suffix, data in (("stdout",stdout),("stderr",stderr)):
            transcript = input_exact/"transcripts"/lesson/case/f"{profile}.{suffix}"
            require(transcript.is_file() and transcript.read_bytes() == data,
                    f"{key}: missing or changed verified {suffix}")
    require(seen == set(expected),"input-aware Go/Rust profile or case missing")
    cautious = set()
    if causal_counts is not None:
        # Called only after the separate causal artifact is validated by
        # cohort_report.py. Require its current trial receipts too; never
        # import historical counts from an unrelated execution.
        validated = json.loads(causal_counts.read_text())["runtime"]
        cautious = set(validated["default_three_way_causal"])
        require(cautious == {"channel-synchronization","waitgroups","worker-pools"},
                "wrong distinct causal bucket")
        causal = (root/"behavior/behavior.jsonl").read_bytes()
        require(validated.get("causal_receipts_sha256") == proof["sha"](causal),
                "causal timing receipts changed after validation")
        raw = [json.loads(line) for line in causal.splitlines()]
        by_trial = {(r["id"],r["profile"],r["trial"]):r for r in raw}
        exp = {(id_,p,i) for id_ in cautious for p in profiles for i in (0,1)}
        require(set(by_trial) == exp and len(raw) == len(exp) and all(
            r["compiler_sha256"] == compiler and r["upstream"] == pin
            and r["git_blob"] == originals[r["id"]] and r["outcome"] == "verified" for r in raw),
            "causal trials are incomplete or from another compiler")
        # counts.json certifies the timing rows, not the continued presence
        # of the original streams. Rejoin their bytes in this invocation.
        for (slug, profile, trial), receipt in by_trial.items():
            for suffix in ("stdout", "stderr"):
                read_stream(root/"behavior/transcripts"/slug/f"{profile}.{trial}", suffix, receipt)
    buckets = {"byte_exact_no_input":sorted(selected), "byte_exact_with_inputs":sorted(input_cases),
               "causal":sorted(cautious)}
    distinct = set().union(*buckets.values())
    require(distinct <= originals.keys(), "runtime claims outside pinned source index")
    return dict(schema="rg-gbe-runtime-union-v1",upstream_commit=pin,compiler_sha256=compiler,
                cohort=85,buckets=buckets, input_cases=sum(map(len,input_cases.values())),
                distinct_verified_lessons=len(distinct), causal_status="verified" if cautious else "not-in-this-report")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("report_root", type=Path)
    p.add_argument("--causal-counts", type=Path, help="separate already-validated same-run causal counts.json")
    a = p.parse_args()
    summary = report_counts(a.report_root, a.causal_counts)
    (a.report_root/"runtime-union.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
    print(f"{summary['distinct_verified_lessons']}/85 distinct current tutorials with verified runtime "
          f"({len(summary['buckets']['byte_exact_no_input'])} no-input byte-exact, "
          f"{len(summary['buckets']['byte_exact_with_inputs'])} input-aware byte-exact, "
          f"{len(summary['buckets']['causal'])} causal included).",flush=True)
