#!/usr/bin/env python3
"""Check the reviewed Official job split and aggregate the exact event checkout."""

import argparse
from collections import Counter
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[2]
WORKFLOW = ROOT / ".github/workflows/official-go-testdir.yml"
LEDGER = ROOT / "tooling/ci/official_shard_topology.json"
LABEL = "Official Go originals and generated Rust"
NORMAL = "(github.event_name != 'workflow_dispatch' || !inputs.escape3_probe)"
REPLAYS = ("official_fixed", "official_supplement", "official_selected")
JOBS = (*REPLAYS, "compare", "escape3-probe")
ROLES = ("FIXED", "SUPPLEMENT", "SELECTED")
KEYS = ("result", "commit", "tree", "compiler_sha256")
OID = re.compile("[a-f0-9]{40}")
DIGEST = re.compile("[a-f0-9]{64}")
JOB = re.compile(r"(?m)^  ([a-z][a-z0-9_-]*):\n")
STEP = re.compile(r"(?m)(?=^      - )")
STEP_ID = re.compile(r"(?m)^        id: ([a-z][a-z0-9_-]*)$")
STEP_REF = re.compile(r"\bsteps\.([a-z][a-z0-9_-]*)\.")
SELECT_IF = re.compile(r"(?m)^        if: \$\{\{ !cancelled\(\) && (.+) \}\}$")


def need(ok, message):
    if not ok:
        raise ValueError(message)


def digest(s):
    return sha256(s.encode("utf-8")).hexdigest()


def expr(s):
    return "$" + "{{ " + s + " }}"


def normalized(block):
    return block.rstrip("\n") + "\n"


def workflow_parts(raw):
    head, sign, tail = raw.partition("\njobs:\n")
    need(bool(sign), "missing workflow jobs")
    markers = list(JOB.finditer(tail))
    need(markers and markers[0].start() == 0, "unrecognized workflow jobs")
    jobs = {}
    for i, mark in enumerate(markers):
        end = markers[i + 1].start() if i + 1 < len(markers) else len(tail)
        need(mark[1] not in jobs, f"duplicate job: {mark[1]}")
        jobs[mark[1]] = normalized(tail[mark.start():end])
    return head + sign, jobs


def job_parts(job):
    header, sign, remaining = job.partition("    steps:\n")
    need(bool(sign) and remaining.startswith("      - "), "missing declared steps")
    return header + sign, [normalized(r) for r in STEP.split(remaining) if r]


def validate(raw, meta):
    need(meta.get("schema") == "rusty-gopher-official-shard-topology/v1",
         "unreviewed Official topology schema")
    head, jobs = workflow_parts(raw)
    need(tuple(jobs) == JOBS, "missing, unexpected, or reordered Official job")
    need(digest(head) == meta["prefix_sha256"], "Official events or permissions changed")
    legacy_head = head
    for p in ("tooling/ci/check_official_shard_topology.py", "tooling/ci/official_shard_topology.json"):
        line = f"      - {p!r}\n"
        need(legacy_head.count(line) == 1, f"missing or duplicated checker-only path trigger: {p}")
        legacy_head = legacy_head.replace(line, "", 1)
    need(digest(legacy_head) == meta["legacy_prefix_sha256"],
         "the two new checker inputs must be the only event changes")
    need(digest(jobs["escape3-probe"]) == meta["escape3_probe_sha256"],
         "independent manual escape3/scalar probe changed")
    expected = meta["installed"]
    actual = {}
    for j in (*REPLAYS, "compare"):
        header, steps = job_parts(jobs[j])
        need(digest(header) == expected["job_headers"][j], f"{j}: unchecked job settings")
        need([digest(s) for s in steps] == expected["step_sha256"][j],
             f"{j}: a checked setup, replay, archive, or gate step changed")
        seen = set()
        for s in steps:
            need(set(STEP_REF.findall(s)) <= seen, f"{j}: step output moved away from its producer")
            m = STEP_ID.search(s)
            if m:
                need(m[1] not in seen, f"{j}: duplicate step identity {m[1]}")
                seen.add(m[1])
        actual[j] = steps

    original = meta["original_steps"]
    need([r["n"] for r in original] == list(range(1, 63)), "incomplete 62-step legacy inventory")
    need(meta["source"]["original_declared_replay_and_infra_steps"] == len(original) and
         all(DIGEST.fullmatch(r["sha256"]) and r["owner"] in REPLAYS for r in original),
         "invalid legacy replay ledger")
    infrastructure = meta["added_infrastructure"]
    setup = [infrastructure["checkout"], infrastructure["toolchain"]]
    need([r["sha256"] for r in original[:2]] == setup, "legacy compiler setup identity changed")
    for j in REPLAYS:
        wanted = [r["sha256"] for r in original if r["owner"] == j]
        added = [infrastructure["identity"]]
        if j != "official_fixed":
            wanted = [*setup, infrastructure["build"], *wanted]
        need([digest(s) for s in actual[j]] == wanted + added,
             f"{j}: legacy replay custody or its order changed")
    need([digest(s) for s in actual["compare"]] == [setup[0], infrastructure["aggregate"]],
         "canonical check must only check out the exact event and aggregate")
    need(Counter(r["owner"] for r in original) ==
         Counter(official_fixed=4, official_supplement=43, official_selected=15),
         "legacy Official topology counts changed")

    selected = []
    ids = []
    for step in actual["official_selected"]:
        m = STEP_ID.search(step)
        if m and SELECT_IF.search(step):
            selector = SELECT_IF.search(step)[1]
            # Archive steps reference their producer; only initial selective
            # replay/checkout steps carry the legacy same-repository policy.
            if "github.event.pull_request.head.repo.full_name == github.repository" in selector:
                ids.append(m[1])
                selected.append(selector)
    need([{"id": i, "legacy_condition": s} for i, s in zip(ids, selected)]
         == meta["selected_proofs"] and len(selected) == 7, "missing exact stock branch/manual policy")
    disjunction = " || ".join("(" + x + ")" for x in selected)
    need(f"    if: {expr(NORMAL + ' && (' + disjunction + ')')}\n" in jobs["official_selected"],
         "selected job condition no longer equals the legacy opt-ins")
    need(f"    name: {LABEL}\n" in jobs["compare"] and
         f"    if: {expr('always() && ' + NORMAL)}\n" in jobs["compare"] and
         "    needs: [" + ", ".join(REPLAYS) + "]\n" in jobs["compare"],
         "existing Official check identity or fail-closed dependencies changed")
    need(f"          OFFICIAL_EXPECT_SELECTED: {expr(disjunction)}\n" in jobs["compare"],
         "canonical gate and selected scope disagree")
    return len(original)


def decide(commit, tree, wants_selected, rows):
    need(bool(OID.fullmatch(commit) and OID.fullmatch(tree)), "invalid current Git identity")
    need(type(wants_selected) is bool and list(rows) == list(ROLES), "missing Official job result")
    agreed = None
    for name, row in rows.items():
        need(set(row) == set(KEYS), f"{name}: missing or unexpected report fields")
        expected = "skipped" if name == "SELECTED" and not wants_selected else "success"
        need(row["result"] == expected, f"{name}: expected {expected}, found {row['result']!r}")
        if expected == "skipped":
            need(all(not row[k] for k in KEYS if k != "result"),
                 "unselected job cannot contribute checkout or compiler identity")
            continue
        need((row["commit"], row["tree"]) == (commit, tree), f"{name}: stale or different checkout")
        check = row["compiler_sha256"]
        need(bool(DIGEST.fullmatch(check)) and (agreed is None or check == agreed),
             f"{name}: compiler differs from exact Official checkout builds")
        agreed = check
    need(agreed is not None, "no successful Official job")
    return agreed


def gate():
    def git(subject):
        return subprocess.check_output(
            ["git", "--no-replace-objects", "rev-parse", subject],
            cwd=ROOT, text=True, encoding="ascii", timeout=5).strip()

    commit, tree = git("HEAD"), git("HEAD^{tree}")
    need(commit == os.environ.get("GITHUB_SHA"), "gate did not check out current event SHA")
    selected = os.environ.get("OFFICIAL_EXPECT_SELECTED")
    need(selected in {"true", "false"}, "missing exact optional policy result")
    matrix = {role: {k: os.environ.get(f"OFFICIAL_{role}_{k.upper()}", "") for k in KEYS}
              for role in ROLES}
    compiler = decide(commit, tree, selected == "true", matrix)
    print(f"Official exact success for {commit} tree {tree} compiler {compiler}; selected={selected}")


def self_test(raw, meta):
    def fails(fun, label):
        try:
            fun()
        except ValueError:
            return
        raise ValueError(f"checker accepted {label}")

    for before, after in (
        ("name: Replay the fixed Go source manifests", "name: Removed fixed replay"),
        ("id: qualify_stock_deferprint", "id: renamed_stock_deferprint"),
        ("name: Archive bounded stock deferprint", "name: Incorrect archive"),
        ("coverage/stock-strconv-append-float", "coverage/another-branch"),
        ("name: Archive bounded unchanged strconv Example", "name: Removed original archive"),
        ("name: " + LABEL, "name: bypass"),
    ):
        bad = raw.replace(before, after, 1)
        need(bad != raw, "missing self-test mutation anchor: " + before)
        fails(lambda: validate(bad, meta), "mutated workflow: " + before)

    a, b, c = "a" * 40, "b" * 40, "c" * 64
    match = dict(result="success", commit=a, tree=b, compiler_sha256=c)
    skip = dict(result="skipped", commit="", tree="", compiler_sha256="")
    rows = {q: dict(match) for q in ROLES}
    need(decide(a, b, True, rows) == c, "selected success rejected")
    for role in ROLES:
        for field, value in (("result", "failure"), ("result", "cancelled"), ("result", "skipped"),
                             ("result", ""), ("tree", "1" * 40), ("commit", "2" * 40),
                             ("compiler_sha256", ""), ("compiler_sha256", "d" * 64)):
            changed = {p: dict(v) for p, v in rows.items()}
            changed[role][field] = value
            fails(lambda: decide(a, b, True, changed), f"{role}/{field}={value!r}")
    fails(lambda: decide(a, b, True, {"FIXED": match, "SUPPLEMENT": match}), "missing named job")
    fails(lambda: decide(a, b, False, rows), "unexpected optional execution")
    rows["SELECTED"] = skip
    need(decide(a, b, False, rows) == c, "expected nonselected skip rejected")
    rows["SELECTED"]["compiler_sha256"] = c
    fails(lambda: decide(a, b, False, rows), "unselected stale compiler receipt")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("check", "self-test", "gate"))
    args = parser.parse_args()
    raw = WORKFLOW.read_text(encoding="utf-8")
    meta = json.loads(LEDGER.read_text(encoding="utf-8"))
    count = validate(raw, meta)
    if args.mode == "gate":
        gate()
    elif args.mode == "self-test":
        self_test(raw, meta)
        print(f"Checked {count} unchanged legacy steps and rejected invalid required/optional outcomes")
    else:
        print(f"Checked {count} unchanged Official steps and their independent replay/archive custody")


if __name__ == "__main__":
    main()
