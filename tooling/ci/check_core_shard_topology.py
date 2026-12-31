#!/usr/bin/env python3
"""Strict structural checker for the proposed #706 Core CI split.

Reads exact pinned baseline/candidate text. Never starts CI or changes a file.
This is a renderer lock, not a general YAML parser. Any baseline drift requires
explicit re-review. The gate subcommand reads Git checkout metadata only.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

BASE_SHA256 = "a12b9db942da5d7e10f6526c398c8bd04ae4522e4e5088dbe09c2b8e0bb8319e"
BASE_GIT_BLOB = "317b837325c8fa4f4e4f641a34479a9333f02134"
REQUIRED = "Compiler and generated Rust"
JOBS = {"core_a": (2, 67), "core_b": (68, 165), "core_c": (166, 274)}
STEP = re.compile(r"^      - (?:uses|name): .+$", re.M)
STEP_ID = re.compile(r"^        id: ([A-Za-z0-9_-]+)$", re.M)
REF = re.compile(r"\bsteps\.([A-Za-z0-9_-]+)\.")
OID = re.compile(r"[0-9a-f]{40}\Z")
SHA256 = re.compile(r"[0-9a-f]{64}\Z")
RESULT_FIELDS = ("result", "commit", "tree", "compiler_sha256")
TUTORIAL = ".ci-inputs/json-record-tutorial"
PLAN_FILE = "tooling/ci/core_shard_topology.json"
INSTALLED_WORKFLOW = ".github/workflows/ci.yml"
# Reviewed source-custody-only change for legacy paired-row steps 146 and 147.
# The original replay and archive remain, with six exact preparation steps before them.
PAIRED_CUSTODY_LEGACY = (
    ("146", "ff9055e3dfdab744183f1dd24fc50d4cdafd431a1635194f8c220b4c70488b4c"),
    ("147", "f09ead0c6bc4b50eb8bc507044caf192cacf50ca785df40fcc1289d17c8ef7bb"),
)
PAIRED_CUSTODY_STEPS = (
    "b3ccdf181fa6fe4623e133b71ac4c94a5a45783837a5acea4c50ba600b73ac48",
    "916bbd396b80182afe7030c1accb0387a86bd4fb36eb248b70daf6e3a568354b",
    "1945fabee23b5eca3c6f39db434ff4e3f031ec24df745cad95bec387d19e5281",
    "fdbbcf6b6a7e4b708942307560680fa8d61425db59c3b43a48b65d04683663eb",
    "f0c29ffdc0d92b031c0ab00fa693af8bc12645ebac17322d56888f3bef89c13a",
    "961dfae661a25eabcbdf9921cc468f04ec87e507de34816adcdab3f1e36f3526",
    "fd976d9064dca662e8a6814bc673827c543f16124aeacd319fb860d594cdee9f",
    "0b78316ad4225326ac157df106d2061501a342e04f224e8df6fb5be0423102e8",
)
# Reviewed source-custody-only replacements for the same existing
# original test steps and archives, including the Pascal original unit.
# Preserve exact original workloads, shards and required check; only
# pinned local inputs, the one prior explicit online owner and receipts change.
MIRROR_CUSTODY_REPLACEMENTS = (
    ("core_a", 32, "32", "04e6cdebccd8cc0042b3097f2db80520869a6a7c5548d84b8188c1e2d895dd0f", "6e5640d29cf59cebc3e203731f3ed51f01abe6d674ecc06a095ef8e8ab01dfc6"),
    ("core_a", 33, "33", "d59c6f5d305a7582841db83a39e2c49b8621163472bcae69c0708bbc282a3e45", "4ec83aa85bf56ef02b7d6d06ecfac40215d2456150438042f9fc93df69e8f268"),
    ("core_c", 28, "189", "91263a46915d9a3d6d8a6bf9654ced1b6b06fb8b947ce3890c94207d7c39b08b", "ac23aca3dd40c6ad5eb5c660f6dbf29b86a73a67530653efda452495e222ca2c"),
    ("core_c", 29, "190", "868b2ea4c923241f03e350fe298ed7306fdc5134545fe04dcfdae57edf414dc8", "a4bd289fc60d87223fe02fbc18875cd4b0950e958fb310376190252fbb4a9f7d"),
    ("core_b", 104, "162", "b870ed2606121626a47ec1d773654a7b8d4a43fc8b6375f64dcb4c6d3db5308d", "a7ce37dfeecd4511a10e26caaa2f56bd29835536781c68697a79ac27b1c4d508"),
    ("core_b", 105, "163", "70758f14a61a45830a4ce83660c03f2014897e2d6258bc779feb34eb33467068", "829c3fcb375bd5818e159ac6b31eeaed5f96c95229463bc684cfb8858385bfa1"),
)
# Reviewed installed-only first-party root migration. The sole legacy
# workload owner change is A's old combined Go check; its build/vet and
# all roots are retained by exact partition/whole-mode receipts. B/C
# insert one check after identity; the required gate verifies the union.
GO_ROOTS_LEGACY = ("5", "4e824c697f45fda87ae412bec2b06e0ef4cd8051aa877f591a54b0dc85e7ba95")
GO_ROOTS_HEADER = "9003e06074c2658fdf7360c5f41e26bec755fdc6f52b2308a9bb9c305e226760"
GO_ROOTS_OLD_GATE = "25ab014e90bf66e86bf705b957755a2c6a2c33641a5fb7bb426b6e8f80a9b49f"
GO_ROOTS_STEPS = (
    ("core_a", 4, "8c9cc0b4975649727004b60b346e5118f06c9625ec9f578d4df62e3a885df088"),
    ("core_b", 4, "24d6eaab8d45c2d82bc783bc61f80ce0dcf999ddaa68b2df9a39a3b27e73cff0"),
    ("core_c", 4, "7ea3141db6240b56a8036c9a90db04cd8c9daacd9f3c39d763be3c7f108dfd77"),
    ("required", 1, "6ef9e64daa737d5629ef9dce446825a982fb57001aab68a1af06b9ddefc747c5"),
)
GO_ROOTS_CONFIGURATION = {
    "core_a": ("1d38a94516ba2ba1db9b873a480dc50a78d77b6511cf56b10aed7c6006c3f53b", 69),
    "core_b": ("e84c2db2f2d081ea6b574982ebf0f357f33b9a4ffa276de77e3b0f2bc8a8bf27", 110),
    "core_c": ("da02c3e7c5635625aeb0a202958e4323e7abbbcb213e4b86ff00aea58a60ee8e", 117),
    "required": ("f7938bb9db8e7a9eb2e238662134ff0e2cfd79bb4db19b397c96a14a39278c3a", 3),
}
INSTALLED = """      - name: Check exact sharded Core test and archive inventory
        run: python3 -IB tooling/ci/check_core_shard_topology.py installed
"""
BUILD = """      - name: Build the exact Core shard compiler
        id: build_go_compiler
        shell: bash
        run: |
          set -euo pipefail
          export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOTELEMETRY=off
          export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off
          export CARGO_NET_OFFLINE=true CARGO_INCREMENTAL=0 CARGO_TERM_COLOR=never
          test "$(go version)" = 'go version go1.26.3 linux/amd64'
          go build -trimpath -buildvcs=false -o "$RUNNER_TEMP/go2rust" .
"""
IDENTITY = r"""      - name: Record exact Core shard identity
        id: core_identity
        shell: bash
        run: |
          set -euo pipefail
          commit="$(git --no-replace-objects rev-parse --verify HEAD)"
          tree="$(git --no-replace-objects rev-parse --verify 'HEAD^{tree}')"
          test "$commit" = "$GITHUB_SHA"
          bin="$RUNNER_TEMP/go2rust"
          [[ -f "$bin" && ! -L "$bin" && -x "$bin" ]]
          digest="$(sha256sum -- "$bin" | cut -d ' ' -f 1)"
          printf 'commit=%s\ntree=%s\ncompiler_sha256=%s\n' "$commit" "$tree" "$digest" >> "$GITHUB_OUTPUT"
"""
VERIFY_IDENTITY = r"""      - name: Verify Core source and compiler did not change during replay
        shell: bash
        env:
          EXPECTED_COMMIT: __COMMIT__
          EXPECTED_TREE: __TREE__
          EXPECTED_COMPILER: __COMPILER__
        run: |
          set -euo pipefail
          test "$(git --no-replace-objects rev-parse --verify HEAD)" = "$EXPECTED_COMMIT"
          test "$(git --no-replace-objects rev-parse --verify 'HEAD^{tree}')" = "$EXPECTED_TREE"
          bin="$RUNNER_TEMP/go2rust"
          [[ -f "$bin" && ! -L "$bin" && -x "$bin" ]]
          test "$(sha256sum -- "$bin" | cut -d ' ' -f 1)" = "$EXPECTED_COMPILER"
"""


def req(ok, message):
    if not ok:
        raise ValueError(message)


def expr(value):
    return "$" + "{{ " + value + " }}"


def read(path):
    return sys.stdin.buffer.read() if path == "-" else Path(path).read_bytes()


def baseline(raw):
    req(hashlib.sha256(raw).hexdigest() == BASE_SHA256, "unreviewed Core baseline")
    req(hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == BASE_GIT_BLOB, "baseline Git blob mismatch")
    text = raw.decode("utf-8")
    head, jobs = text.split("\njobs:\n", 1)
    req(head.startswith("name: Rusty Gopher CI\non:\n  pull_request:\n  push:\n    branches: [main]\n  merge_group:\n  workflow_dispatch:\n"),
        "required workflow event/name changed")
    req(jobs.startswith("  required:\n    name: " + REQUIRED + "\n"), "required check label changed")
    job_prefix, body = jobs.removeprefix("  required:\n").split("    steps:\n", 1)
    req(not re.search(r"^  \w+:", body, re.M), "unexpected adjacent baseline job")
    starts = [x.start() for x in STEP.finditer(body)]
    req(len(starts) == 274 and starts[0] == 0, "baseline no longer has 274 YAML steps")
    steps = {i + 2: body[start:end] for i, (start, end) in enumerate(zip(starts, starts[1:] + [len(body)]))}
    req("actions/checkout@" in steps[2] and "persist-credentials: false" in steps[2], "unexpected common checkout")
    req("./.github/actions/toolchain" in steps[4], "unexpected common toolchain")
    req('tooling/ci/check.py go "$RUNNER_TEMP/go2rust"' in steps[5] and STEP_ID.search(steps[5])[1] == "build_go_compiler",
        "wrong unchanged first-party check")
    req(STEP_ID.search(steps[81])[1] == "checkout_json_record_tutorial" and TUTORIAL in steps[81],
        "cross-shard pinned tutorial checkout changed")
    req(steps[275].lstrip().startswith("- name: Summarize\n"), "summary boundary changed")
    return head, job_prefix, steps


def owner(n):
    for job, (first, last) in JOBS.items():
        if first <= n <= last:
            return job
    raise ValueError(f"baseline step {n} has no shard")


def topology(steps):
    ids = {m[1]: n for n, value in steps.items() if (m := STEP_ID.search(value))}
    uses = {n: sorted(set(REF.findall(steps[n]))) for n in range(6, 275)}
    mirrored = {5, 81}
    for n, refs in uses.items():
        for ref in refs:
            req(ref in ids, f"unknown Core step reference {n}: {ref}")
            previous = ids[ref]
            req(previous < n and (owner(previous) == owner(n) or previous in mirrored),
                f"unaccounted cross-shard step reference {previous}->{n}")
    cross = [n for n in range(166, 275) if TUTORIAL in steps[n]]
    req(cross == [191, 198, 200, 204, 236, 240, 242, 255, 271], "tutorial source sharing changed")
    return {"windows": JOBS, "duplicate_endpoints": {"core_b": [2, 4], "core_c": [2, 4, 81]},
            "cross_shard_tutorial_consumers": cross, "old_configured_yaml_steps": len(steps),
            "step_sha256": {str(n): hashlib.sha256(s.encode()).hexdigest() for n, s in steps.items()}}


def render(raw):
    """Build exact proposed bytes in memory only, without installing a workflow."""
    header, attrs, steps = baseline(raw)
    topology(steps)
    out = [header, "\njobs:\n"]
    for job, (lo, hi) in JOBS.items():
        out.append(f"  {job}:\n" + attrs.replace(f"    name: {REQUIRED}\n", f"    name: Core qualification shard {job[-1].upper()}\n", 1))
        out.append("    outputs:\n")
        for key in RESULT_FIELDS[1:]:
            out.append(f"      {key}: " + expr(f"steps.core_identity.outputs.{key}") + "\n")
        out.append("    steps:\n")
        if job == "core_a":
            out.extend([steps[2], INSTALLED, steps[3], steps[4], steps[5]])
            lo = 6
        else:
            out.extend([steps[2], steps[4], BUILD])
        out.append(IDENTITY)
        if job == "core_c":
            out.append(steps[81])
        out.extend(steps[n] for n in range(lo, hi + 1))
        out.append(VERIFY_IDENTITY
                   .replace("__COMMIT__", expr("steps.core_identity.outputs.commit"))
                   .replace("__TREE__", expr("steps.core_identity.outputs.tree"))
                   .replace("__COMPILER__", expr("steps.core_identity.outputs.compiler_sha256")))
    out.extend([f"  required:\n    name: {REQUIRED}\n",
                "    if: " + expr("always()") + "\n",
                "    needs: [core_a, core_b, core_c]\n",
                "    runs-on: ubuntu-24.04\n    timeout-minutes: 2\n    steps:\n",
                steps[2], "      - name: Require all exact Core qualification shards\n        env:\n"])
    for job in JOBS:
        for key in RESULT_FIELDS:
            source = f"needs.{job}.result" if key == "result" else f"needs.{job}.outputs.{key}"
            out.append(f"          {job.upper()}_{key.upper()}: " + expr(source) + "\n")
    out.extend(["        run: python3 -IB tooling/ci/check_core_shard_topology.py gate\n", steps[275]])
    return "".join(out).encode("utf-8")


def validate(raw, candidate):
    expected = render(raw)
    if candidate != expected:
        differing = next((i for i, (a, b) in enumerate(zip(expected, candidate)) if a != b),
                         min(len(expected), len(candidate)))
        line = expected[:differing].count(b"\n") + 1
        raise ValueError(f"not exact audited Core topology; first differing expected line {line}")


def verify_gate(commit, tree, rows):
    req(bool(OID.fullmatch(commit) and OID.fullmatch(tree)), "missing current Git identity")
    req(set(rows) == set(JOBS), "missing or unexpected Core shard")
    digest = None
    for job in JOBS:
        row = rows[job]
        req(set(row) == set(RESULT_FIELDS), f"{job}: missing or unexpected evidence field")
        req(row["result"] == "success", f"{job}: status must be success, was {row['result']!r}")
        req(row["commit"] == commit and row["tree"] == tree, f"{job}: stale or different checked-out source")
        check = row["compiler_sha256"]
        req(bool(SHA256.fullmatch(check)) and (digest is None or check == digest),
            f"{job}: missing or different deterministic compiler build")
        digest = check
    return digest


def split_installed(candidate):
    header, tail = candidate.decode("utf-8").split("\njobs:\n", 1)
    positions = list(re.finditer(r"^  (core_a|core_b|core_c|required):\n", tail, re.M))
    required_jobs = [*JOBS, "required"]
    req([m[1] for m in positions] == required_jobs and positions[0].start() == 0, "wrong installed job inventory")
    jobs = {}
    for mark, end in zip(positions, [m.start() for m in positions[1:]] + [len(tail)]):
        head, body = tail[mark.end():end].split("    steps:\n", 1)
        starts = [x.start() for x in STEP.finditer(body)]
        req(starts and starts[0] == 0, f"{mark[1]} does not have checked steps")
        jobs[mark[1]] = (head, [body[a:b] for a, b in zip(starts, starts[1:] + [len(body)])])
    return header, jobs


def digest(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def installed_plan(raw):
    candidate = render(raw)
    header, jobs = split_installed(candidate)
    old = baseline(raw)[2]
    return {
        "schema": "rusty-gopher-core-shard-topology/v1",
        "legacy_sha256": BASE_SHA256,
        "legacy_git_blob": BASE_GIT_BLOB,
        "workflow_sha256": hashlib.sha256(candidate).hexdigest(),
        "header_sha256": digest(header),
        "legacy_step_sha256": {str(n): digest(s) for n, s in old.items()},
        "jobs_sha256": {job: {"configuration": digest(conf), "steps": [digest(s) for s in steps]}
                        for job, (conf, steps) in jobs.items()},
    }


def verify_installed(candidate, m, *, paired_custody=False, mirror_custody=False, go_root_custody=False):
    from collections import Counter
    req(m.get("schema") == "rusty-gopher-core-shard-topology/v1" and m.get("legacy_sha256") == BASE_SHA256
        and m.get("legacy_git_blob") == BASE_GIT_BLOB, "unreviewed installed Core manifest")
    req(hashlib.sha256(candidate).hexdigest() == m.get("workflow_sha256"), "installed Core YAML changed")
    header, jobs = split_installed(candidate)
    req(digest(header) == m["header_sha256"], "workflow events or permissions changed")
    required = jobs["required"][0]
    req(f"    name: {REQUIRED}\n" in required and "    needs: [core_a, core_b, core_c]\n" in required
        and f"    if: {expr('always()')}\n" in required, "required Core check no longer fails closed")
    got = {n: {"configuration": digest(h), "steps": [digest(s) for s in lines]} for n, (h, lines) in jobs.items()}
    req(got == m["jobs_sha256"], "installed Core jobs/test custody differ from reviewed manifest")
    old = m["legacy_step_sha256"]
    req(set(old) == {str(n) for n in range(2, 276)}, "legacy step manifest must cover all 274 steps")
    legacy = Counter(old.values())
    legacy.update([old["2"]] * 3 + [old["4"]] * 2 + [old["81"]])  # infrastructure only
    actual = Counter(s for job in got.values() for s in job["steps"])
    if paired_custody:
        # The two replaced legacy hashes are fixed in the checker, never provided by a manifest.
        offset = 1 if go_root_custody else 0
        req(got["core_b"]["steps"][82 + offset:90 + offset] == list(PAIRED_CUSTODY_STEPS),
            "exact ordered paired-row source custody and replay block missing")
        req(all(actual[h] == 1 for h in PAIRED_CUSTODY_STEPS),
            "paired-row source custody or replay step missing or duplicated")
        for n, h in PAIRED_CUSTODY_LEGACY:
            req(old[n] == h and legacy[h] == 1 and actual[h] == 0,
                "unreviewed or duplicated legacy paired-row step")
            del legacy[h]
        legacy.update(PAIRED_CUSTODY_STEPS[-2:])
    if mirror_custody:
        # Fixed old/new hashes and exact positions are checker-owned, not
        # accepted from an edited manifest. All other old workload steps
        # must still appear with their exact original multiplicity.
        for job, index, n, before, after in MIRROR_CUSTODY_REPLACEMENTS:
            shifted = index + int(go_root_custody and job in ("core_b", "core_c") and index >= 4)
            req(got[job]["steps"][shifted] == after and old[n] == before
                and legacy[before] == 1 and actual[before] == 0 and actual[after] == 1,
                "unreviewed original pinned input mirror change, missing or duplicate step")
            del legacy[before]
            legacy[after] += 1
    if go_root_custody:
        req(digest(header) == GO_ROOTS_HEADER, "unreviewed Core Go workflow events or permissions")
        n, before = GO_ROOTS_LEGACY
        req(old[n] == before and legacy[before] == 1 and actual[before] == 0
            and actual[GO_ROOTS_OLD_GATE] == 0, "unreviewed old Core Go check or aggregate gate")
        del legacy[before]
        for job, (configuration, count) in GO_ROOTS_CONFIGURATION.items():
            req(got[job]["configuration"] == configuration and len(got[job]["steps"]) == count,
                "unreviewed Core Go job configuration or extra/missing step")
        for job, index, after in GO_ROOTS_STEPS:
            req(got[job]["steps"][index] == after and actual[after] == 1,
                "wrong/missing/duplicated exact Core Go root step")
            legacy[after] += 1
    req(all(actual[h] == count for h, count in legacy.items()), "legacy Core steps missing, changed or duplicated")


def installed():
    verify_installed(Path(INSTALLED_WORKFLOW).read_bytes(), json.loads(Path(PLAN_FILE).read_text(encoding="utf-8")),
                     paired_custody=True, mirror_custody=True, go_root_custody=True)
    print("Installed Core preserves 274 legacy workload obligations, exact paired-row and ordinary pinned source custody, and exact Go root partition/whole-process topology")


def gate():
    installed()
    def git(rev):
        return subprocess.check_output(
            ["git", "--no-replace-objects", "rev-parse", "--verify", rev], text=True,
        ).strip()
    commit, tree = git("HEAD"), git("HEAD^{tree}")
    req(commit == os.environ.get("GITHUB_SHA"), "required job did not check out current event SHA")
    rows = {job: {key: os.environ.get(f"{job.upper()}_{key.upper()}", "")
                  for key in RESULT_FIELDS} for job in JOBS}
    digest_value = verify_gate(commit, tree, rows)
    # -I excludes the script directory from sys.path; load the exact sibling.
    import importlib.util
    spec = importlib.util.spec_from_file_location("core_go_roots", Path(__file__).with_name("core_go_roots.py"))
    q = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(q)
    mode = q.event_mode(os.environ.get("GITHUB_EVENT_NAME"), os.environ.get("GITHUB_REF"))
    receipts = [q.receipt_from_wire(os.environ.get(f"{job.upper()}_GO_RECEIPT", "")) for job in JOBS]
    result = q.gate(os.environ.get("CORE_A_GO_ROSTER", ""), receipts, mode,
                    {"commit": commit, "tree": tree, "compiler": digest_value})
    print(f"Core A/B/C successful for {commit} tree {tree} compiler {digest_value}; "
          f"{result['roots']} Go test roots passed, {result['skipped']} skipped; "
          f"partition {result['parts']} ({mode})")


def self_test(raw):
    reference = render(raw)
    validate(raw, reference)
    verify_installed(reference, installed_plan(raw))
    mutations = (
        (b"    needs: [core_a, core_b, core_c]", b"    needs: [core_a, core_b]"),
        (b"  merge_group:\n", b""),
        (b"    if: " + expr("always()").encode() + b"\n", b""),
        (b"      - name: Replay unchanged stock bufio Writer.ReadFrom example\n", b""),
        (b"      - name: Archive bounded io.LimitReader proof and separate witness\n", b""),
        (b"      - name: Check out original JSON tutorial for record projection\n",
         b"      - name: Unpinned tutorial substitution\n"),
        (f"    name: {REQUIRED}\n".encode(), b"    name: New check label\n"),
    )
    for old, new in mutations:
        changed = reference.replace(old, new, 1)
        req(changed != reference, "metadata test did not change content")
        try:
            validate(raw, changed)
        except ValueError:
            pass
        else:
            raise ValueError("structural metadata regression admitted")
        try:
            verify_installed(changed, installed_plan(raw))
        except ValueError:
            pass
        else:
            raise ValueError("installed inventory metadata would admit a structural change")
    commit, tree, digest = "a" * 40, "b" * 40, "c" * 64
    make_rows = lambda: {job: dict(result="success", commit=commit, tree=tree, compiler_sha256=digest) for job in JOBS}
    req(verify_gate(commit, tree, make_rows()) == digest, "aligned receipt refused")
    for key, value in [("result", x) for x in ("skipped", "cancelled", "failure", "")] + [
        ("commit", "c" * 40), ("tree", "a" * 40), ("compiler_sha256", "d" * 64), ("compiler_sha256", "")
    ]:
        rows = make_rows()
        rows["core_c"][key] = value
        try:
            verify_gate(commit, tree, rows)
        except ValueError:
            pass
        else:
            raise ValueError(f"aggregate accepted invalid {key}={value!r}")
    rows = make_rows()
    del rows["core_b"]
    try:
        verify_gate(commit, tree, rows)
    except ValueError:
        pass
    else:
        raise ValueError("aggregate accepted absent shard")
    print("Exact topology and installed inventory accepted; each rejected seven altered workflows; aligned gate accepted and nine invalid receipts rejected")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("inventory", "check", "self-test", "installed", "gate"))
    parser.add_argument("baseline", nargs="?")
    parser.add_argument("candidate", nargs="?")
    args = parser.parse_args()
    if args.mode == "gate":
        gate()
        return
    if args.mode == "installed":
        installed()
        return
    req(args.baseline is not None, "supply the exact baseline file")
    raw = read(args.baseline)
    if args.mode == "inventory":
        print(json.dumps(topology(baseline(raw)[2]), indent=2))
    elif args.mode == "check":
        req(args.candidate is not None, "supply prospective candidate file")
        validate(raw, read(args.candidate))
        print("exact reviewed Core topology and one required context preserved")
    else:
        self_test(raw)


if __name__ == "__main__":
    main()
